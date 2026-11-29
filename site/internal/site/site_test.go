package site

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/net/html"
)

const contentDir = "../../content"

var basePages = []string{
	"index.html", "specification/index.html", "schemas/index.html", "examples/index.html",
	"changes/index.html", "contributing/index.html", "publishers/index.html", "players/index.html", "faq/index.html",
	"create/index.html", "blog/index.html", "blog/one-repository/index.html", "blog/feed.xml",
	"sitemap.xml", "robots.txt", "404.html",
}

func buildInto(t *testing.T, spec string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "public")
	n, err := Build(Options{SpecDir: spec, ContentDir: contentDir, OutDir: out})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if n < len(basePages) {
		t.Fatalf("built %d pages, want at least %d", n, len(basePages))
	}
	return out
}

// TestFixtureSite always runs: it checks the generator against a small fixture.
func TestFixtureSite(t *testing.T) {
	out := buildInto(t, "testdata/spec")
	checkSite(t, out)
	for _, f := range []string{"appendix/directories/index.html", "schema/v0.2/manifest.schema.json", "examples/files/events/now-playing.json"} {
		mustExist(t, out, f)
	}
	spec := readFile(t, filepath.Join(out, "specification/index.html"))
	for _, want := range []string{`id="overview"`, `id="overview-1"`, `class="toc"`, `href="#details"`, `../schema/v0.2/manifest.schema.json`, `../examples/#station`, `../changes/#summary`} {
		if !strings.Contains(spec, want) {
			t.Errorf("specification page lacks %q", want)
		}
	}
	ex := readFile(t, filepath.Join(out, "examples/index.html"))
	if !strings.Contains(ex, `<span class="tok-k">"guid"</span>`) || !strings.Contains(ex, "Test &lt;FM&gt;") {
		t.Error("examples page lacks build-time highlighting or escaping")
	}
}

// TestRealSpec runs the same checks against the spec folder when it is complete.
func TestRealSpec(t *testing.T) {
	spec := os.Getenv("RADIO2_SPEC")
	if spec == "" {
		spec = "../../.."
	}
	if _, err := os.Stat(filepath.Join(spec, "SPECIFICATION.md")); err != nil {
		t.Skipf("spec folder %s is missing or incomplete (no SPECIFICATION.md); set RADIO2_SPEC to point at it", spec)
	}
	schemas, _ := filepath.Glob(filepath.Join(spec, "schema", "*.schema.json"))
	examples := jsonFiles(filepath.Join(spec, "examples"))
	if len(schemas) == 0 || len(examples) == 0 {
		t.Skipf("spec folder %s has %d schemas and %d examples; need at least one of each", spec, len(schemas), len(examples))
	}
	out := buildInto(t, spec)
	checkSite(t, out)
}

func TestMissingSpecFails(t *testing.T) {
	if _, err := Build(Options{SpecDir: t.TempDir(), ContentDir: contentDir, OutDir: filepath.Join(t.TempDir(), "o")}); err == nil {
		t.Fatal("expected an error for a spec folder without SPECIFICATION.md")
	}
}

func TestHighlightJSON(t *testing.T) {
	got := highlightJSON(`{"a": [1, true, null, "x<y"]}`)
	for _, want := range []string{`<span class="tok-k">"a"</span>`, `<span class="tok-n">1</span>`, `<span class="tok-l">true</span>`, `<span class="tok-s">"x&lt;y"</span>`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

func checkSite(t *testing.T, out string) {
	t.Helper()
	for _, p := range basePages {
		mustExist(t, out, p)
	}
	mustExist(t, out, "assets/style.css")
	checkCreator(t, out)
	pages := htmlFiles(t, out)
	checkWellFormed(t, out, pages)
	checkLinks(t, out, pages)
	checkExamples(t, out)
	for _, p := range pages {
		s := readFile(t, filepath.Join(out, p))
		if !strings.Contains(s, `http-equiv="Content-Security-Policy"`) || !strings.Contains(s, "default-src 'none'") {
			t.Errorf("%s: strict CSP meta missing", p)
		}
		for _, bad := range []string{"<script>", "style=\"", "onclick=", "https://fonts.", "googletagmanager"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s: contains %q", p, bad)
			}
		}
	}
}

func mustExist(t *testing.T, out, rel string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(rel))); err != nil {
		t.Errorf("missing output file %s", rel)
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func htmlFiles(t *testing.T, out string) []string {
	t.Helper()
	var files []string
	_ = filepath.WalkDir(out, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".html") {
			rel, _ := filepath.Rel(out, p)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	return files
}

func jsonFiles(root string) []string {
	var files []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".json") {
			files = append(files, p)
		}
		return nil
	})
	return files
}

var voidTags = map[string]bool{"meta": true, "link": true, "br": true, "hr": true, "img": true, "input": true, "area": true, "base": true, "col": true, "source": true, "wbr": true}

// checkWellFormed tokenizes every page and requires balanced, non-erroring markup.
func checkWellFormed(t *testing.T, out string, pages []string) {
	t.Helper()
	for _, p := range pages {
		z := html.NewTokenizer(bytes.NewReader([]byte(readFile(t, filepath.Join(out, p)))))
		var stack []string
	loop:
		for {
			switch z.Next() {
			case html.ErrorToken:
				if z.Err() != io.EOF {
					t.Errorf("%s: tokenizer error %v", p, z.Err())
				}
				break loop
			case html.StartTagToken:
				name, _ := z.TagName()
				if n := string(name); !voidTags[n] {
					stack = append(stack, n)
				}
			case html.EndTagToken:
				name, _ := z.TagName()
				n := string(name)
				if len(stack) == 0 || stack[len(stack)-1] != n {
					t.Errorf("%s: unexpected </%s> (open: %v)", p, n, stack)
					break loop
				}
				stack = stack[:len(stack)-1]
			}
		}
		if len(stack) != 0 {
			t.Errorf("%s: unclosed elements %v", p, stack)
		}
	}
}

type refs struct {
	links []string
	ids   map[string]bool
}

func parseRefs(t *testing.T, file string) refs {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(readFile(t, file)))
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	r := refs{ids: map[string]bool{}}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				switch {
				case a.Key == "id":
					r.ids[a.Val] = true
				case a.Key == "href" || a.Key == "src":
					r.links = append(r.links, a.Val)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return r
}

func checkLinks(t *testing.T, out string, pages []string) {
	t.Helper()
	cache := map[string]refs{}
	get := func(rel string) refs {
		if r, ok := cache[rel]; ok {
			return r
		}
		r := parseRefs(t, filepath.Join(out, filepath.FromSlash(rel)))
		cache[rel] = r
		return r
	}
	for _, p := range pages {
		for _, l := range get(p).links {
			u, err := url.Parse(l)
			if err != nil {
				t.Errorf("%s: bad link %q", p, l)
				continue
			}
			if u.Scheme != "" || u.Host != "" {
				if u.Scheme != "https" && u.Scheme != "data" {
					t.Errorf("%s: unexpected link scheme in %q", p, l)
				}
				continue
			}
			target := p
			if strings.HasPrefix(u.Path, "/") {
				target = strings.TrimPrefix(path.Clean(u.Path), "/")
				if strings.HasSuffix(u.Path, "/") {
					target = path.Join(target, "index.html")
				}
			} else if u.Path != "" {
				target = path.Join(path.Dir(p), u.Path)
				if strings.HasSuffix(u.Path, "/") || u.Path == "." || u.Path == "./" {
					target = path.Join(target, "index.html")
				}
			}
			st, err := os.Stat(filepath.Join(out, filepath.FromSlash(target)))
			if err != nil {
				t.Errorf("%s: broken link %q (-> %s)", p, l, target)
				continue
			}
			if st.IsDir() {
				t.Errorf("%s: link %q points at a directory", p, l)
				continue
			}
			if u.Fragment != "" && strings.HasSuffix(target, ".html") && !get(target).ids[u.Fragment] {
				t.Errorf("%s: link %q: no id %q in %s", p, l, u.Fragment, target)
			}
		}
	}
}

func checkExamples(t *testing.T, out string) {
	t.Helper()
	dir := filepath.Join(out, "schema", SchemaVersion)
	files, _ := filepath.Glob(filepath.Join(dir, "*.schema.json"))
	c := jsonschema.NewCompiler()
	byName := map[string]*jsonschema.Schema{}
	ids := map[string]string{}
	for _, f := range files {
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(readFile(t, f))))
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		var meta struct {
			ID string `json:"$id"`
		}
		_ = json.Unmarshal([]byte(readFile(t, f)), &meta)
		if meta.ID == "" {
			t.Fatalf("%s has no $id", f)
		}
		if err := c.AddResource(meta.ID, doc); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		ids[filepath.Base(f)] = meta.ID
	}
	for name, id := range ids {
		s, err := c.Compile(id)
		if err != nil {
			t.Fatalf("schema %s does not compile: %v", name, err)
		}
		byName[name] = s
	}
	pick := func(rel string) *jsonschema.Schema {
		stem := "manifest"
		base := path.Base(rel)
		switch {
		case strings.HasPrefix(rel, "events/"):
			stem = "event"
		default:
			for name := range byName {
				if n := strings.TrimSuffix(name, ".schema.json"); strings.HasPrefix(base, n) {
					stem = n
				}
			}
		}
		return byName[stem+".schema.json"]
	}
	exFiles := jsonFiles(filepath.Join(out, "examples", "files"))
	if len(exFiles) == 0 {
		t.Error("no examples in output")
	}
	for _, f := range exFiles {
		rel, _ := filepath.Rel(filepath.Join(out, "examples", "files"), f)
		s := pick(filepath.ToSlash(rel))
		if s == nil {
			t.Errorf("no matching schema for example %s", rel)
			continue
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(readFile(t, f))))
		if err != nil {
			t.Errorf("example %s is not JSON: %v", rel, err)
			continue
		}
		if err := s.Validate(doc); err != nil {
			t.Errorf("example %s fails its schema: %v", rel, err)
		}
	}
}

// checkCreator covers the manifest creator: its assets, a CSP that adds only
// what WebAssembly needs, and no WebAssembly permission on any other page.
func checkCreator(t *testing.T, out string) {
	t.Helper()
	for _, f := range []string{"assets/create.js", "assets/wasm_exec.js", "assets/validate.wasm"} {
		mustExist(t, out, f)
	}
	wasm := readFile(t, filepath.Join(out, "assets/validate.wasm"))
	if !strings.HasPrefix(wasm, "\x00asm") || len(wasm) < 1<<20 {
		t.Errorf("validate.wasm is not a WebAssembly module of plausible size (%d bytes)", len(wasm))
	}
	page := readFile(t, filepath.Join(out, "create/index.html"))
	for _, want := range []string{"script-src 'self' 'wasm-unsafe-eval'", "connect-src 'self'", `src="../assets/create.js"`, `src="../assets/wasm_exec.js"`, `data-wasm="../assets/validate.wasm"`, `id="btn-download"`, `id="publish"`, `id="f-mode-air"`, `role="tablist"`, `role="tab" id="tab-id"`, `aria-controls="panel-id"`, `role="tabpanel" aria-labelledby="tab-id"`, `id="id-check"`, `id="btn-id-new"`, `id="f-addr-street"`, `id="f-whatsapp"`, `data-sub="platform"`, `id="tpl-trans"`, `id="transmissions"`, "<noscript>", `href="../examples/files/manifest-full.json"`, `aria-current="page"`} {
		if !strings.Contains(page, want) {
			t.Errorf("create page lacks %q", want)
		}
	}
	for _, p := range htmlFiles(t, out) {
		if p != "create/index.html" && strings.Contains(readFile(t, filepath.Join(out, p)), "wasm-unsafe-eval") {
			t.Errorf("%s allows WebAssembly", p)
		}
	}
}
