package manifest

import (
	"net/netip"
	"net/url"
	"strings"
)

// Tier is a security tier (section 10.2).
type Tier int

const (
	// Production is the default tier: https everywhere it is required.
	Production Tier = iota
	// Development permits http, for development hosts only.
	Development
)

func (t Tier) String() string {
	if t == Development {
		return "development"
	}
	return "production"
}

// IsDevelopmentHost reports whether host (a host name or IP literal, without
// port) is one of the development-tier hosts of section 10.2: localhost,
// *.localhost, *.local, *.internal, *.test, loopback addresses, 10.0.0.0/8,
// 172.16.0.0/12, 192.168.0.0/16 and fc00::/7.
func IsDevelopmentHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.Trim(host, "[]"), "."))
	if h == "" {
		return false
	}
	if h == "localhost" {
		return true
	}
	for _, suf := range []string{".localhost", ".local", ".internal", ".test"} {
		if strings.HasSuffix(h, suf) {
			return true
		}
	}
	if i := strings.IndexByte(h, '%'); i >= 0 { // IPv6 zone
		h = h[:i]
	}
	ip, err := netip.ParseAddr(h)
	if err != nil {
		return false
	}
	return IsDevelopmentAddr(ip)
}

var devPrefixes = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("fc00::/7"),
}

// IsDevelopmentAddr reports whether ip is a loopback or private address of
// the development tier.
func IsDevelopmentAddr(ip netip.Addr) bool {
	ip = ip.Unmap()
	if ip.IsLoopback() {
		return true
	}
	for _, p := range devPrefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// IsDevelopmentURL reports whether the URL's host is a development host.
func IsDevelopmentURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && IsDevelopmentHost(u.Hostname())
}

// Tier returns Development when any of manifestUrl, homepage, events or
// schedule addresses is plain http or names a development host, else
// Production. A development manifest is never verified for a public listing.
func (m *Manifest) Tier() Tier {
	for _, u := range m.securedURLs() {
		p, err := url.Parse(u.value)
		if err != nil {
			continue
		}
		if p.Scheme == "http" || IsDevelopmentHost(p.Hostname()) {
			return Development
		}
	}
	return Production
}

type pointedURL struct{ pointer, value string }

// securedURLs lists the addresses that section 10.2 requires to be https in
// the production tier.
func (m *Manifest) securedURLs() []pointedURL {
	out := []pointedURL{{"/manifestUrl", m.ManifestURL}, {"/homepage", m.Homepage}}
	if m.Events != nil {
		out = append(out, pointedURL{"/events/sse", m.Events.SSE}, pointedURL{"/events/poll", m.Events.Poll})
	}
	if m.Schedule != nil {
		if m.Schedule.JSON != "" {
			out = append(out, pointedURL{"/schedule/json", m.Schedule.JSON})
		}
		if m.Schedule.ICal != "" {
			out = append(out, pointedURL{"/schedule/ical", m.Schedule.ICal})
		}
	}
	return out
}
