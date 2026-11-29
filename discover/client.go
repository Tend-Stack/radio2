// Package discover finds a station's manifest from a homepage or a stream URL
// (SPECIFICATION.md section 3) and applies the verification rule of section 4.3,
// with the fetching limits of section 10.2.
package discover

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"

	"github.com/Tend-Stack/radio2/manifest"
)

// Defaults from section 10.2.
const (
	DefaultTimeout      = 10 * time.Second
	DefaultMaxBody      = manifest.MaxManifestBytes
	DefaultMaxRedirects = 5
)

// Errors returned by discovery.
var (
	ErrNoManifest         = errors.New("no manifest found")
	ErrTooLarge           = errors.New("response body exceeds the size limit")
	ErrTooManyRedirects   = errors.New("too many redirects")
	ErrInsecureRedirect   = errors.New("redirect to http is not allowed in the production tier")
	ErrInsecureURL        = errors.New("address must use https in the production tier")
	ErrDevelopmentAddress = errors.New("development-tier address refused (section 10.2)")
	ErrGUIDMismatch       = errors.New("guid differs between the fetched copy and the manifestUrl copy (section 4.2)")
	ErrBadScheme          = errors.New("only http and https addresses are supported")
)

// StatusError is returned for a non-200 answer. A 503 or a network failure is
// not removal (section 4.4); 404 and 410 are.
type StatusError struct {
	URL        string
	Code       int
	RetryAfter string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s answered HTTP %d", e.URL, e.Code)
}

// Removed reports whether the status means the station no longer publishes at
// that address (404 or 410).
func (e *StatusError) Removed() bool { return e.Code == 404 || e.Code == 410 }

// Config controls a Client. The zero value is the production tier with the
// limits of section 10.2.
type Config struct {
	// HTTPClient is optional; its Transport is used, its CheckRedirect and
	// Timeout are replaced. When nil a client with a guarded dialer is built.
	HTTPClient *http.Client
	// Timeout bounds one whole discovery call (default 10 s).
	Timeout time.Duration
	// MaxBody is the largest body read (default 256 KiB).
	MaxBody int64
	// MaxRedirects is the most redirects followed (default 5).
	MaxRedirects int
	// Development configures the client for development: http is allowed for
	// development hosts and development addresses may be contacted.
	Development bool
	// AllowPrivate lets the client contact development-tier addresses without
	// relaxing the https rules; intended for tests with TLS servers on loopback.
	AllowPrivate bool
	// UserAgent defaults to "radio2-discover".
	UserAgent string
}

// Client performs discovery.
type Client struct {
	cfg  Config
	http *http.Client
}

// New returns a Client for cfg.
func New(cfg Config) *Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}
	if cfg.MaxBody <= 0 {
		cfg.MaxBody = DefaultMaxBody
	}
	if cfg.MaxRedirects <= 0 {
		cfg.MaxRedirects = DefaultMaxRedirects
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = "radio2-discover"
	}
	c := &Client{cfg: cfg}
	var hc http.Client
	if cfg.HTTPClient != nil {
		hc = *cfg.HTTPClient
	} else {
		hc.Transport = &http.Transport{
			Proxy: nil,
			DialContext: (&net.Dialer{
				Timeout: cfg.Timeout,
				Control: c.guardDial,
			}).DialContext,
			TLSHandshakeTimeout:   cfg.Timeout,
			ResponseHeaderTimeout: cfg.Timeout,
			DisableKeepAlives:     true,
		}
	}
	hc.Timeout = 0 // the context carries the deadline
	hc.CheckRedirect = c.checkRedirect
	c.http = &hc
	return c
}

func (c *Client) allowPrivate() bool { return c.cfg.AllowPrivate || c.cfg.Development }

// guardDial refuses to connect to a development-tier (or otherwise non-public)
// address after name resolution.
func (c *Client) guardDial(_, address string, _ syscall.RawConn) error {
	if c.allowPrivate() {
		return nil
	}
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return err
	}
	ip = ip.Unmap()
	if manifest.IsDevelopmentAddr(ip) || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsMulticast() {
		return ErrDevelopmentAddress
	}
	return nil
}

type role int

const (
	roleDocument role = iota // homepage or manifest: https in production
	roleStream               // a stream: http is allowed
)

type roleKey struct{}

// allow applies the scheme and address policy to a request target. prev is the
// URL that redirected here, or nil for the first request.
func (c *Client) allow(u, prev *url.URL, r role) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: %s", ErrBadScheme, u.Scheme)
	}
	dev := manifest.IsDevelopmentHost(u.Hostname())
	if dev && !c.allowPrivate() {
		return fmt.Errorf("%w: %s", ErrDevelopmentAddress, u.Host)
	}
	if u.Scheme == "http" {
		if c.cfg.Development && dev {
			return nil
		}
		if r == roleStream && (prev == nil || prev.Scheme == "http") {
			return nil
		}
		if prev != nil && prev.Scheme == "https" {
			return fmt.Errorf("%w: %s", ErrInsecureRedirect, u)
		}
		return fmt.Errorf("%w: %s", ErrInsecureURL, u)
	}
	return nil
}

func (c *Client) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > c.cfg.MaxRedirects {
		return ErrTooManyRedirects
	}
	r, _ := req.Context().Value(roleKey{}).(role)
	return c.allow(req.URL, via[len(via)-1].URL, r)
}

type response struct {
	URL    *url.URL // final address after redirects
	Status int
	Header http.Header
	Body   []byte
}

type bodyMode int

const (
	bodyNone     bodyMode = iota // never read: stream URLs may never end
	bodyStrict                   // larger than the limit is an error
	bodyTruncate                 // larger than the limit is cut (HTML pages)
)

// do sends one request. With bodyNone the body is never read: the connection
// is closed as soon as the headers arrive.
func (c *Client) do(ctx context.Context, method, raw string, r role, hdr http.Header, mode bodyMode) (*response, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if err := c.allow(u, nil, r); err != nil {
		return nil, err
	}
	ctx = context.WithValue(ctx, roleKey{}, r)
	req, err := http.NewRequestWithContext(ctx, method, u.String(), nil)
	if err != nil {
		return nil, err
	}
	for k, v := range hdr {
		req.Header[k] = v
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	out := &response{URL: resp.Request.URL, Status: resp.StatusCode, Header: resp.Header}
	if mode == bodyNone {
		return out, nil
	}
	if mode == bodyStrict && resp.ContentLength > c.cfg.MaxBody {
		return nil, ErrTooLarge
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, c.cfg.MaxBody+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > c.cfg.MaxBody {
		if mode == bodyStrict {
			return nil, ErrTooLarge
		}
		b = b[:c.cfg.MaxBody]
	}
	out.Body = b
	return out, nil
}

func statusErr(r *response) error {
	if r.Status == http.StatusOK {
		return nil
	}
	return &StatusError{URL: r.URL.String(), Code: r.Status, RetryAfter: r.Header.Get("Retry-After")}
}
