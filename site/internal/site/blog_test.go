package site

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// contentWithPosts copies the real pages into a temp dir and adds the given posts.
func contentWithPosts(t *testing.T, posts map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	pages, _ := filepath.Glob(filepath.Join(contentDir, "*.md"))
	for _, p := range pages {
		writeFile(t, filepath.Join(dir, filepath.Base(p)), readFile(t, p))
	}
	for name, src := range posts {
		writeFile(t, filepath.Join(dir, "blog", name+".md"), src)
	}
	return dir
}

func TestBlog(t *testing.T) {
	content := contentWithPosts(t, map[string]string{
		"old":   "---\ntitle: Old post\ndate: 2026-01-05\ndescription: The old one.\n---\n\nOld body with [faq](/faq/).\n",
		"newer": "---\ntitle: Newer post\ndate: 2026-03-09\nauthor: Ada\n---\n\nNewer body.\n",
		"wip":   "---\ntitle: Unfinished\ndate: 2026-04-01\ndraft: true\n---\n\nNot yet.\n",
	})
	out := filepath.Join(t.TempDir(), "public")
	if _, err := Build(Options{SpecDir: "testdata/spec", ContentDir: content, OutDir: out, BaseURL: "https://example.test/"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "blog", "wip", "index.html")); err == nil {
		t.Error("draft page was built")
	}
	idx := readFile(t, filepath.Join(out, "blog", "index.html"))
	in, io := strings.Index(idx, "Newer post"), strings.Index(idx, "Old post")
	if in < 0 || io < 0 || in > io {
		t.Errorf("index order wrong: newer at %d, old at %d", in, io)
	}
	if strings.Contains(idx, "Unfinished") || strings.Contains(idx, "No posts yet") {
		t.Error("index lists the draft or the empty notice")
	}
	if !strings.Contains(idx, "The old one.") {
		t.Error("index lacks the description")
	}
	post := readFile(t, filepath.Join(out, "blog", "newer", "index.html"))
	for _, want := range []string{`<time datetime="2026-03-09">9 March 2026</time> by Ada`, "<h1>Newer post</h1>", `href="../"`} {
		if !strings.Contains(post, want) {
			t.Errorf("post page lacks %q", want)
		}
	}
	if !strings.Contains(readFile(t, filepath.Join(out, "blog", "old", "index.html")), `href="../../faq/"`) {
		t.Error("site link in post not made relative")
	}

	var feed struct {
		XMLName xml.Name `xml:"http://www.w3.org/2005/Atom feed"`
		ID      string   `xml:"id"`
		Updated string   `xml:"updated"`
		Links   []struct {
			Rel  string `xml:"rel,attr"`
			Href string `xml:"href,attr"`
		} `xml:"link"`
		Entries []struct {
			ID        string `xml:"id"`
			Title     string `xml:"title"`
			Published string `xml:"published"`
			Content   struct {
				Type string `xml:"type,attr"`
				Text string `xml:",chardata"`
			} `xml:"content"`
		} `xml:"entry"`
	}
	if err := xml.Unmarshal([]byte(readFile(t, filepath.Join(out, "blog", "feed.xml"))), &feed); err != nil {
		t.Fatalf("feed does not parse: %v", err)
	}
	if feed.Updated != "2026-03-09T00:00:00Z" || len(feed.Links) != 2 || feed.Links[0].Href != "https://example.test/blog/feed.xml" {
		t.Errorf("feed header wrong: %+v", feed)
	}
	if len(feed.Entries) != 2 {
		t.Fatalf("feed has %d entries, want 2", len(feed.Entries))
	}
	if feed.Entries[0].ID != "https://example.test/blog/newer/" || feed.Entries[1].ID != "https://example.test/blog/old/" {
		t.Errorf("feed ids/order wrong: %q, %q", feed.Entries[0].ID, feed.Entries[1].ID)
	}
	if feed.Entries[1].Published != "2026-01-05T00:00:00Z" || feed.Entries[1].Content.Type != "html" ||
		!strings.Contains(feed.Entries[1].Content.Text, `href="https://example.test/faq/"`) {
		t.Errorf("feed entry wrong: %+v", feed.Entries[1])
	}
	if strings.Contains(readFile(t, filepath.Join(out, "blog", "feed.xml")), "Unfinished") {
		t.Error("draft in feed")
	}
}

func TestBlogEmpty(t *testing.T) {
	content := contentWithPosts(t, nil)
	out := filepath.Join(t.TempDir(), "public")
	if _, err := Build(Options{SpecDir: "testdata/spec", ContentDir: content, OutDir: out}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readFile(t, filepath.Join(out, "blog", "index.html")), "No posts yet.") {
		t.Error("empty index lacks notice")
	}
	if !strings.Contains(readFile(t, filepath.Join(out, "blog", "feed.xml")), "https://radio2.org/blog/feed.xml") {
		t.Error("default base URL not used")
	}
}

func TestBlogBadDate(t *testing.T) {
	for name, fm := range map[string]string{"nodate": "title: A\n", "baddate": "title: A\ndate: 29/11/2026\n"} {
		content := contentWithPosts(t, map[string]string{name: "---\n" + fm + "---\n\nBody.\n"})
		_, err := Build(Options{SpecDir: "testdata/spec", ContentDir: content, OutDir: filepath.Join(t.TempDir(), "o")})
		if err == nil || !strings.Contains(err.Error(), name+".md") {
			t.Errorf("%s: want an error naming the file, got %v", name, err)
		}
	}
}
