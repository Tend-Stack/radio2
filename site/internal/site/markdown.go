package site

import (
	"bytes"
	"fmt"
	"html"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

var md = goldmark.New(
	goldmark.WithExtensions(extension.Table, extension.Strikethrough),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(gmhtml.WithXHTML()),
)

// splitFrontMatter reads a leading "---" block of "key: value" lines.
func splitFrontMatter(src []byte) (map[string]string, []byte) {
	fm := map[string]string{}
	s := string(src)
	if !strings.HasPrefix(s, "---\n") {
		return fm, src
	}
	rest := s[4:]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return fm, src
	}
	for _, line := range strings.Split(rest[:end], "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok {
			fm[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return fm, []byte(rest[end+5:])
}

var (
	headingRe = regexp.MustCompile(`(?s)<h([1-6]) id="([^"]*)">(.*?)</h[1-6]>`)
	tagRe     = regexp.MustCompile(`<[^>]*>`)
	hrefRe    = regexp.MustCompile(`href="([^"]*)"`)
)

// renderMarkdown renders src and post-processes it: heading anchors, a table
// of contents (h2 and h3) and link rewriting. rewrite may be nil.
func renderMarkdown(src []byte, rewrite func(string) string) (body string, toc []TOCItem, hasH1 bool, err error) {
	var buf bytes.Buffer
	if err = md.Convert(src, &buf); err != nil {
		return "", nil, false, err
	}
	out := headingRe.ReplaceAllStringFunc(buf.String(), func(m string) string {
		g := headingRe.FindStringSubmatch(m)
		level, id, inner := g[1], g[2], g[3]
		if level == "1" {
			hasH1 = true
		}
		if level == "2" || level == "3" {
			toc = append(toc, TOCItem{Level: int(level[0] - '0'), ID: id, Text: html.UnescapeString(tagRe.ReplaceAllString(inner, ""))})
		}
		anchor := fmt.Sprintf(` <a class="anchor" href="#%s" aria-label="Link to this section">#</a>`, id)
		return fmt.Sprintf(`<h%s id="%s">%s%s</h%s>`, level, id, inner, anchor, level)
	})
	if rewrite != nil {
		out = hrefRe.ReplaceAllStringFunc(out, func(m string) string {
			g := hrefRe.FindStringSubmatch(m)
			return `href="` + rewrite(html.UnescapeString(g[1])) + `"`
		})
	}
	return out, toc, hasH1, nil
}

// siteLinks rewrites root-absolute links ("/specification/") to relative ones.
func siteLinks(root string) func(string) string {
	return func(h string) string {
		if strings.HasPrefix(h, "/") && !strings.HasPrefix(h, "//") {
			if h == "/" {
				return html.EscapeString(root)
			}
			return html.EscapeString(root + h[1:])
		}
		return html.EscapeString(h)
	}
}

// specLinks rewrites relative links found in spec markdown files. srcDir is
// the folder of the markdown file inside the spec tree ("" or "appendix").
func specLinks(root, srcDir string) func(string) string {
	return func(h string) string {
		keep := html.EscapeString(h)
		if h == "" || strings.HasPrefix(h, "#") || strings.HasPrefix(h, "/") {
			return keep
		}
		if u, err := url.Parse(h); err != nil || u.Scheme != "" || u.Host != "" {
			return keep
		}
		p, frag, _ := strings.Cut(h, "#")
		if frag != "" {
			frag = "#" + frag
		}
		rel := path.Clean(path.Join(srcDir, p))
		var out string
		switch {
		case rel == "SPECIFICATION.md":
			out = root + "specification/"
		case rel == "CHANGES-FROM-DRAFT.md":
			out = root + "changes/"
		case rel == "README.md" || rel == ".":
			out = root
		case strings.HasPrefix(rel, "appendix/") && strings.HasSuffix(rel, ".md"):
			out = root + "appendix/" + strings.TrimSuffix(path.Base(rel), ".md") + "/"
		case strings.HasPrefix(rel, "schema/") && strings.HasSuffix(rel, ".json"):
			out = root + "schema/" + SchemaVersion + "/" + path.Base(rel)
		case strings.HasPrefix(rel, "examples/") && strings.HasSuffix(rel, ".json"):
			out = root + "examples/"
			frag = "#" + exampleID(strings.TrimPrefix(rel, "examples/"))
		default:
			return keep
		}
		return html.EscapeString(out + frag)
	}
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// exampleID makes a stable anchor from an example's path below examples/.
func exampleID(rel string) string {
	rel = strings.TrimSuffix(rel, ".json")
	return strings.Trim(nonAlnum.ReplaceAllString(strings.ToLower(rel), "-"), "-")
}
