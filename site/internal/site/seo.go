package site

import (
	"encoding/xml"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// baseURL is the absolute site URL without a trailing slash.
func (b *builder) baseURL() string {
	base := strings.TrimRight(b.opt.BaseURL, "/")
	if base == "" {
		return DefaultBaseURL
	}
	return base
}

// notFoundPage writes 404.html. GitHub Pages serves it for any missing path,
// so it links from the site root ("/") and has no canonical URL.
func (b *builder) notFoundPage() error {
	body := `<h1>Page not found</h1>
<p>There is no page at this address. Try one of these instead.</p>
<ul>
<li><a href="/">Home</a></li>
<li><a href="/specification/">Specification</a></li>
<li><a href="/blog/">Blog</a></li>
</ul>
`
	p := Page{Title: "Page not found", Description: "This page does not exist.", Root: "/", Body: template.HTML(body)}
	f, err := os.Create(filepath.Join(b.opt.OutDir, "404.html"))
	if err != nil {
		return err
	}
	defer f.Close()
	b.count++
	return b.tmpl.Execute(f, p)
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

type sitemapSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

// sitemapAndRobots writes sitemap.xml (every page except 404.html; lastmod
// only for blog posts, from their date) and robots.txt.
func (b *builder) sitemapAndRobots() error {
	base := b.baseURL()
	posts, err := b.loadPosts()
	if err != nil {
		return err
	}
	dates := map[string]string{}
	for _, p := range posts {
		dates["blog/"+p.Slug+"/"] = p.dateISO()
	}
	slugs := append([]string(nil), b.slugs...)
	sort.Strings(slugs)
	set := sitemapSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, s := range slugs {
		set.URLs = append(set.URLs, sitemapURL{Loc: base + "/" + s, LastMod: dates[s]})
	}
	out, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return err
	}
	data := append([]byte(xml.Header), out...)
	if err := os.WriteFile(filepath.Join(b.opt.OutDir, "sitemap.xml"), append(data, '\n'), 0o644); err != nil {
		return err
	}
	robots := "User-agent: *\nAllow: /\nSitemap: " + base + "/sitemap.xml\n"
	return os.WriteFile(filepath.Join(b.opt.OutDir, "robots.txt"), []byte(robots), 0o644)
}
