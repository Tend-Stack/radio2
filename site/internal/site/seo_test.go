package site

import (
	"encoding/xml"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestSitemapRobots404Canonical(t *testing.T) {
	out := buildInto(t, "testdata/spec")
	checkSite(t, out)

	if got, want := readFile(t, filepath.Join(out, "robots.txt")), "User-agent: *\nAllow: /\nSitemap: https://radio2.org/sitemap.xml\n"; got != want {
		t.Errorf("robots.txt = %q, want %q", got, want)
	}

	var set struct {
		URLs []struct {
			Loc     string `xml:"loc"`
			LastMod string `xml:"lastmod"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal([]byte(readFile(t, filepath.Join(out, "sitemap.xml"))), &set); err != nil {
		t.Fatalf("sitemap.xml: %v", err)
	}
	var locs, want []string
	postMod := ""
	for _, u := range set.URLs {
		locs = append(locs, u.Loc)
		if !strings.HasPrefix(u.Loc, "https://radio2.org/") {
			t.Errorf("sitemap URL not absolute: %q", u.Loc)
		}
		if u.LastMod != "" && !strings.HasPrefix(u.Loc, "https://radio2.org/blog/") {
			t.Errorf("lastmod on non-blog URL %q", u.Loc)
		}
		if u.Loc == "https://radio2.org/blog/one-repository/" {
			postMod = u.LastMod
		}
	}
	if !sort.StringsAreSorted(locs) {
		t.Error("sitemap URLs are not sorted")
	}
	for _, p := range htmlFiles(t, out) {
		if p == "404.html" {
			continue
		}
		want = append(want, "https://radio2.org/"+strings.TrimSuffix(p, "index.html"))
	}
	sort.Strings(want)
	if strings.Join(locs, "\n") != strings.Join(want, "\n") {
		t.Errorf("sitemap lists\n%s\nbuilt pages are\n%s", strings.Join(locs, "\n"), strings.Join(want, "\n"))
	}
	if postMod == "" {
		t.Error("blog post has no lastmod")
	}

	for page, url := range map[string]string{
		"index.html":                      "https://radio2.org/",
		"specification/index.html":        "https://radio2.org/specification/",
		"appendix/directories/index.html": "https://radio2.org/appendix/directories/",
		"blog/one-repository/index.html":  "https://radio2.org/blog/one-repository/",
	} {
		s := readFile(t, filepath.Join(out, page))
		for _, w := range []string{`<link rel="canonical" href="` + url + `">`, `<meta property="og:url" content="` + url + `">`} {
			if !strings.Contains(s, w) {
				t.Errorf("%s lacks %s", page, w)
			}
		}
	}

	nf := readFile(t, filepath.Join(out, "404.html"))
	for _, w := range []string{"Page not found", `href="/"`, `href="/specification/"`, `href="/blog/"`, `href="/assets/style.css"`} {
		if !strings.Contains(nf, w) {
			t.Errorf("404.html lacks %q", w)
		}
	}
	if strings.Contains(nf, "canonical") {
		t.Error("404.html must not have a canonical link")
	}
}
