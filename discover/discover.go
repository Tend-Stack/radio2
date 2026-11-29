package discover

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Tend-Stack/radio2/manifest"
)

// Via names how the manifest address was found.
type Via string

const (
	ViaLinkHeader Via = "link-header" // HTTP Link header of a stream
	ViaHTMLLink   Via = "html-link"   // <link rel="alternate"> of the homepage
	ViaWellKnown  Via = "well-known"  // /.well-known/radio-manifest.json
)

// Result is the outcome of a discovery.
type Result struct {
	Input       string
	Kind        string // "homepage" or "stream"
	ManifestURL string // the manifest's own manifestUrl once fetched
	FoundAt     string // where the manifest address was first found
	Via         Via
	// ICYHomepage is the homepage taken from an icy-url header, when used.
	ICYHomepage string
	Manifest    *manifest.Manifest
	// Problems are validation findings on the fetched manifest (informational:
	// a consumer ignores unknown members, so they do not stop discovery).
	Problems []manifest.Problem
	Verdict
}

// Verdict is the outcome of the verification rule of section 4.3.
type Verdict struct {
	// OriginVerified: manifestUrl is the well-known address on the homepage
	// origin, or the homepage's HTML link names exactly manifestUrl.
	OriginVerified bool
	// Verified: OriginVerified, https for homepage and manifestUrl, and a
	// production-tier manifest. Only a verified manifest may be listed publicly.
	Verified bool
	// By is "well-known" or "html-link" when OriginVerified.
	By string
	// Reasons explain why a manifest is not verified.
	Reasons []string
}

// Discover accepts a homepage or a stream URL. It probes the URL with HEAD: a
// stream-like answer (audio or playlist content type, icy headers, or a
// radio-manifest Link header) takes the stream path, anything else the
// homepage path. The call is bounded by Config.Timeout.
func (c *Client) Discover(ctx context.Context, raw string) (*Result, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	resp, err := c.do(ctx, http.MethodHead, raw, roleStream, nil, bodyNone)
	if err == nil && looksLikeStream(resp) {
		return c.fromStream(ctx, raw, resp)
	}
	return c.fromHomepage(ctx, raw)
}

// FromHomepage discovers a manifest from a homepage URL: the HTML link first
// (it wins when the two disagree, section 3), then the well-known address.
func (c *Client) FromHomepage(ctx context.Context, homepage string) (*Result, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	return c.fromHomepage(ctx, homepage)
}

// FromStream discovers a manifest from a stream URL: the HTTP Link header
// (HEAD, then a one-byte ranged GET whose body is never read), then an icy-url
// header taken as a homepage. The stream body is never downloaded.
func (c *Client) FromStream(ctx context.Context, streamURL string) (*Result, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	resp, err := c.do(ctx, http.MethodHead, streamURL, roleStream, nil, bodyNone)
	return c.streamFlow(ctx, streamURL, resp, err)
}

func looksLikeStream(r *response) bool {
	if _, ok := manifestFromLinkHeader(r.Header.Values("Link"), r.URL); ok {
		return true
	}
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	for _, p := range []string{"audio/", "application/ogg", "application/vnd.apple.mpegurl", "application/x-mpegurl", "video/"} {
		if strings.HasPrefix(ct, p) {
			return true
		}
	}
	for k := range r.Header {
		if strings.HasPrefix(strings.ToLower(k), "icy-") {
			return true
		}
	}
	return false
}

func (c *Client) fromStream(ctx context.Context, raw string, head *response) (*Result, error) {
	return c.streamFlow(ctx, raw, head, nil)
}

func (c *Client) streamFlow(ctx context.Context, raw string, head *response, headErr error) (*Result, error) {
	if headErr != nil && (errors.Is(headErr, ErrDevelopmentAddress) || errors.Is(headErr, ErrBadScheme) ||
		errors.Is(headErr, ErrInsecureRedirect) || errors.Is(headErr, ErrTooManyRedirects) || ctx.Err() != nil) {
		return nil, headErr
	}
	look := func(r *response) (*Result, error) {
		if m, ok := manifestFromLinkHeader(r.Header.Values("Link"), r.URL); ok {
			return c.fetchAndVerify(ctx, &Result{Input: raw, Kind: "stream", FoundAt: m, Via: ViaLinkHeader}, m)
		}
		return nil, nil
	}
	var icy string
	if headErr == nil && head != nil {
		if res, err := look(head); res != nil || err != nil {
			return res, err
		}
		icy = icyURL(head)
	}
	// Some servers answer HEAD badly or without the header: ask for one byte.
	get, err := c.do(ctx, http.MethodGet, raw, roleStream, http.Header{"Range": {"bytes=0-0"}, "Icy-Metadata": {"0"}}, bodyNone)
	if err != nil {
		if headErr != nil {
			return nil, err
		}
	} else {
		if res, err := look(get); res != nil || err != nil {
			return res, err
		}
		if icy == "" {
			icy = icyURL(get)
		}
	}
	if icy != "" {
		res, err := c.fromHomepage(ctx, icy)
		if res != nil {
			res.Input, res.Kind, res.ICYHomepage = raw, "stream", icy
		}
		return res, err
	}
	return nil, fmt.Errorf("%w: %s sends no Link header with rel=%q", ErrNoManifest, raw, ManifestRel)
}

// icyURL returns the icy-url header when it is an http or https URL (section 3).
func icyURL(r *response) string {
	v := strings.TrimSpace(r.Header.Get("Icy-Url"))
	if u, err := url.Parse(v); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return v
	}
	return ""
}

func (c *Client) fromHomepage(ctx context.Context, homepage string) (*Result, error) {
	hu, err := url.Parse(homepage)
	if err != nil || hu.Host == "" {
		return nil, fmt.Errorf("%w: %q", ErrBadScheme, homepage)
	}
	res := &Result{Input: homepage, Kind: "homepage"}
	var firstErr error
	if page, err := c.do(ctx, http.MethodGet, homepage, roleDocument, htmlAccept, bodyTruncate); err != nil {
		if errors.Is(err, ErrDevelopmentAddress) || errors.Is(err, ErrInsecureURL) || errors.Is(err, ErrInsecureRedirect) || ctx.Err() != nil {
			return nil, err
		}
		firstErr = err
	} else if page.Status == http.StatusOK {
		if href, ok := manifestFromHTML(page.Body, page.URL); ok {
			res.FoundAt, res.Via = href, ViaHTMLLink
			if r, err := c.fetchAndVerify(ctx, res, href); err == nil || ctx.Err() != nil {
				return r, err
			} else if firstErr = err; errors.Is(err, ErrDevelopmentAddress) || errors.Is(err, ErrGUIDMismatch) {
				return nil, err
			}
		}
	} else {
		firstErr = statusErr(page)
	}
	wk := (&url.URL{Scheme: hu.Scheme, Host: hu.Host, Path: WellKnownPath}).String()
	res = &Result{Input: homepage, Kind: "homepage", FoundAt: wk, Via: ViaWellKnown}
	r, err := c.fetchAndVerify(ctx, res, wk)
	if err != nil && firstErr != nil && !errors.As(err, new(*StatusError)) {
		return nil, err
	}
	if err != nil && isNotFound(err) {
		return nil, fmt.Errorf("%w: no HTML link and %s answered %v", ErrNoManifest, wk, err)
	}
	return r, err
}

var htmlAccept = http.Header{"Accept": {"text/html,application/xhtml+xml;q=0.9,*/*;q=0.5"}}

func isNotFound(err error) bool {
	var se *StatusError
	return errors.As(err, &se) && se.Code != 503
}

var jsonAccept = http.Header{"Accept": {ManifestType + ", application/json"}}

// fetchManifest GETs and leniently parses a manifest document.
func (c *Client) fetchManifest(ctx context.Context, addr string) (*manifest.Manifest, *response, error) {
	r, err := c.do(ctx, http.MethodGet, addr, roleDocument, jsonAccept, bodyStrict)
	if err != nil {
		return nil, nil, err
	}
	if err := statusErr(r); err != nil {
		return nil, r, err
	}
	m, err := manifest.ParseLenient(r.Body)
	if err != nil {
		return nil, r, fmt.Errorf("%s: %w", addr, err)
	}
	return m, r, nil
}

// fetchAndVerify fetches the manifest found at addr, applies section 4.2 (use
// the manifestUrl copy) and section 4.3 (verification).
func (c *Client) fetchAndVerify(ctx context.Context, res *Result, addr string) (*Result, error) {
	m, r, err := c.fetchManifest(ctx, addr)
	if err != nil {
		return nil, err
	}
	if !sameURL(r.URL.String(), m.ManifestURL) {
		canon, _, err := c.fetchManifest(ctx, m.ManifestURL)
		if err != nil {
			return nil, fmt.Errorf("fetching manifestUrl: %w", err)
		}
		if canon.GUID != m.GUID {
			return nil, ErrGUIDMismatch
		}
		m = canon
	}
	res.Manifest, res.ManifestURL = m, m.ManifestURL
	tier := manifest.Production
	if c.cfg.Development {
		tier = manifest.Development
	}
	// Re-encode is not needed: validation findings are advisory, from the typed copy.
	res.Problems = manifest.ValidateManifest(m, manifest.Options{Tier: tier}).Problems

	// The homepage document of the manifest, for the HTML-link rule.
	link := ""
	if !isWellKnownOnHomepage(m) {
		if page, err := c.do(ctx, http.MethodGet, m.Homepage, roleDocument, htmlAccept, bodyTruncate); err == nil && page.Status == http.StatusOK {
			link, _ = manifestFromHTML(page.Body, page.URL)
		}
	}
	res.Verdict = Verify(m, link)
	return res, nil
}

func isWellKnownOnHomepage(m *manifest.Manifest) bool {
	h, err := url.Parse(m.Homepage)
	if err != nil {
		return false
	}
	return sameURL(m.ManifestURL, (&url.URL{Scheme: h.Scheme, Host: h.Host, Path: WellKnownPath}).String())
}

// Verify applies section 4.3 to a manifest. homepageLink is the href of the
// radio-manifest link in the manifest's homepage document, resolved to an
// absolute URL, or "" when the page has none (or was not read).
func Verify(m *manifest.Manifest, homepageLink string) Verdict {
	var v Verdict
	switch {
	case isWellKnownOnHomepage(m):
		v.OriginVerified, v.By = true, "well-known"
	case homepageLink != "" && sameURL(homepageLink, m.ManifestURL):
		v.OriginVerified, v.By = true, "html-link"
	default:
		v.Reasons = append(v.Reasons, "manifestUrl is neither the well-known address on the homepage origin nor the homepage's HTML link")
	}
	for _, f := range []struct{ n, u string }{{"homepage", m.Homepage}, {"manifestUrl", m.ManifestURL}} {
		if u, err := url.Parse(f.u); err != nil || u.Scheme != "https" {
			v.Reasons = append(v.Reasons, f.n+" does not use https")
		}
	}
	if m.Tier() == manifest.Development {
		v.Reasons = append(v.Reasons, "development-tier manifest (section 10.2): never verified for a public listing")
	}
	v.Verified = v.OriginVerified && len(v.Reasons) == 0
	return v
}

// sameURL compares two URLs by scheme, host (case-insensitive, default port
// dropped), path and query; fragments are ignored.
func sameURL(a, b string) bool {
	return canon(a) != "" && canon(a) == canon(b)
}

func canon(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if (u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80") {
		port = ""
	}
	if port != "" {
		host += ":" + port
	}
	p := u.EscapedPath()
	if p == "" {
		p = "/"
	}
	return strings.ToLower(u.Scheme) + "://" + host + p + "?" + u.RawQuery
}
