package discover

import (
	"bytes"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

const (
	// ManifestRel is the link relation of the HTTP Link header (section 3, item 3).
	ManifestRel = "radio-manifest"
	// ManifestType is the media type of the HTML link (section 3, item 2).
	ManifestType = "application/radio-manifest+json"
	// WellKnownPath is the well-known address (section 3, item 1).
	WellKnownPath = "/.well-known/radio-manifest.json"
)

type link struct {
	target string
	params map[string]string
}

// parseLinkHeader parses RFC 8288 Link header values; it tolerates what it
// cannot read by skipping that link.
func parseLinkHeader(values []string) []link {
	var out []link
	for _, v := range values {
		for _, part := range splitTop(v, ',') {
			part = strings.TrimSpace(part)
			if !strings.HasPrefix(part, "<") {
				continue
			}
			end := strings.IndexByte(part, '>')
			if end < 0 {
				continue
			}
			l := link{target: strings.TrimSpace(part[1:end]), params: map[string]string{}}
			for _, p := range splitTop(part[end+1:], ';') {
				k, val, ok := strings.Cut(strings.TrimSpace(p), "=")
				if !ok {
					continue
				}
				val = strings.TrimSpace(val)
				if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
					val = strings.ReplaceAll(val[1:len(val)-1], `\"`, `"`)
				}
				k = strings.ToLower(strings.TrimSpace(k))
				if _, dup := l.params[k]; !dup { // the first occurrence counts
					l.params[k] = val
				}
			}
			out = append(out, l)
		}
	}
	return out
}

// splitTop splits on sep outside quotes and angle brackets.
func splitTop(s string, sep byte) []string {
	var parts []string
	depth, quote, start := 0, false, 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case quote:
			if c == '\\' {
				i++
			} else if c == '"' {
				quote = false
			}
		case c == '"':
			quote = true
		case c == '<':
			depth++
		case c == '>':
			if depth > 0 {
				depth--
			}
		case c == sep && depth == 0:
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	return append(parts, s[start:])
}

// manifestFromLinkHeader returns the first radio-manifest target, resolved
// against base (RFC 8288: relative references resolve against the stream URL).
func manifestFromLinkHeader(values []string, base *url.URL) (string, bool) {
	for _, l := range parseLinkHeader(values) {
		for _, tok := range strings.Fields(strings.ToLower(l.params["rel"])) {
			if tok == ManifestRel {
				if t, err := base.Parse(l.target); err == nil {
					return t.String(), true
				}
			}
		}
	}
	return "", false
}

// manifestFromHTML finds <link rel="alternate" type="application/radio-manifest+json"
// href="..."> in the document head and resolves it against base.
func manifestFromHTML(page []byte, base *url.URL) (string, bool) {
	z := html.NewTokenizer(bytes.NewReader(page))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return "", false
		case html.EndTagToken:
			if n, _ := z.TagName(); string(n) == "head" {
				return "", false
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := z.TagName()
			switch string(name) {
			case "body":
				return "", false
			case "link":
				if !hasAttr {
					continue
				}
				attrs := map[string]string{}
				for {
					k, v, more := z.TagAttr()
					if _, dup := attrs[string(k)]; !dup {
						attrs[string(k)] = string(v)
					}
					if !more {
						break
					}
				}
				isAlt := false
				for _, tok := range strings.Fields(strings.ToLower(attrs["rel"])) {
					if tok == "alternate" {
						isAlt = true
					}
				}
				typ := strings.ToLower(strings.TrimSpace(attrs["type"]))
				if isAlt && typ == ManifestType && attrs["href"] != "" {
					if t, err := base.Parse(strings.TrimSpace(attrs["href"])); err == nil {
						return t.String(), true
					}
				}
			}
		}
	}
}
