package site

import (
	"strings"
)

var esc = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace

// highlightJSON turns JSON text into HTML with class-only spans. It never
// reformats the text and tolerates invalid JSON.
func highlightJSON(src string) string {
	var b strings.Builder
	span := func(cls, s string) {
		b.WriteString(`<span class="` + cls + `">` + esc(s) + `</span>`)
	}
	isWS := func(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '"':
			j := i + 1
			for j < len(src) {
				if src[j] == '\\' {
					j += 2
					continue
				}
				if src[j] == '"' {
					j++
					break
				}
				j++
			}
			if j > len(src) {
				j = len(src)
			}
			k := j
			for k < len(src) && isWS(src[k]) {
				k++
			}
			cls := "tok-s"
			if k < len(src) && src[k] == ':' {
				cls = "tok-k"
			}
			span(cls, src[i:j])
			i = j
		case c == '-' || (c >= '0' && c <= '9'):
			j := i + 1
			for j < len(src) && strings.IndexByte("0123456789+-.eE", src[j]) >= 0 {
				j++
			}
			span("tok-n", src[i:j])
			i = j
		case c >= 'a' && c <= 'z':
			j := i
			for j < len(src) && src[j] >= 'a' && src[j] <= 'z' {
				j++
			}
			w := src[i:j]
			if w == "true" || w == "false" || w == "null" {
				span("tok-l", w)
			} else {
				b.WriteString(esc(w))
			}
			i = j
		default:
			b.WriteString(esc(src[i : i+1]))
			i++
		}
	}
	return b.String()
}
