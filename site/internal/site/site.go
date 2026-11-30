// Package site builds the Radio 2.0 static website.
package site

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// DefaultBaseURL is the public address of the site.
const DefaultBaseURL = "https://radio2.org"

// SchemaVersion is the folder under schema/ the schemas are published in.
const SchemaVersion = "v0.2"

//go:embed assets
var assets embed.FS

// Options configures a build.
type Options struct {
	SpecDir    string
	ContentDir string
	OutDir     string
	BaseURL    string // absolute site URL for the Atom feed; DefaultBaseURL if empty
}

// TOCItem is one entry of a page's table of contents.
type TOCItem struct {
	Level int
	ID    string
	Text  string
}

// Page is the data the layout template renders.
type Page struct {
	Title, Description string
	Root               string // relative prefix to the site root, "./" or "../"...
	Nav                string // key of the active navigation entry
	Body               template.HTML
	TOC                []TOCItem
	Home               bool
	Wide               bool   // use the full content width
	Create             bool   // the manifest creator: wide layout, WebAssembly CSP, its own scripts
	Canonical          string // absolute URL of the page; empty on 404.html
}

// Schema describes one published JSON Schema file.
type Schema struct {
	File, Title, ID, Description string
}

// Example is one example document, highlighted at build time.
type Example struct {
	ID, Path, File string
	HTML           template.HTML
}

const repoURL = "https://github.com/Tend-Stack/radio2"

// navLink is one menu entry. Path is relative to the site root, or an
// absolute https URL when External is set.
type navLink struct {
	Key, Label, Path, Desc string
	External               bool
}

type navGroup struct {
	Key, Label string
	Links      []navLink
}

// Has reports whether the group contains the page with the given nav key.
func (g navGroup) Has(key string) bool {
	for _, l := range g.Links {
		if l.Key == key {
			return true
		}
	}
	return false
}

var navGroups = []navGroup{
	{"standard", "Standard", []navLink{
		{Key: "specification", Label: "Specification", Path: "specification/", Desc: "The full standard, section by section"},
		{Key: "schemas", Label: "Schemas", Path: "schemas/", Desc: "JSON Schemas for every document"},
		{Key: "examples", Label: "Examples", Path: "examples/", Desc: "Valid manifests, events and a schedule"},
		{Key: "changes", Label: "Changes", Path: "changes/", Desc: "What changed between drafts"},
	}},
	{"guides", "Guides", []navLink{
		{Key: "publishers", Label: "For publishers", Path: "publishers/", Desc: "Publish a manifest for your station"},
		{Key: "players", Label: "For players", Path: "players/", Desc: "Read manifests in a player or directory"},
		{Key: "create", Label: "Create a manifest", Path: "create/", Desc: "Build one in your browser, no JSON by hand"},
		{Key: "faq", Label: "FAQ", Path: "faq/", Desc: "Short answers to common questions"},
	}},
	{"community", "Community", []navLink{
		{Key: "contributing", Label: "Contributing", Path: "contributing/", Desc: "Propose changes and help shape the draft"},
		{Key: "discussions", Label: "Discussions", Path: repoURL + "/discussions", Desc: "Ask questions, share ideas", External: true},
		{Key: "wiki", Label: "Wiki", Path: repoURL + "/wiki", Desc: "Explainers, implementations, stations", External: true},
		{Key: "brand", Label: "Brand", Path: "brand/", Desc: "Logos and badges for stations and apps"},
	}},
}

type builder struct {
	opt   Options
	tmpl  *template.Template
	count int
	slugs []string // every slug written, for the sitemap
}

// Build writes the whole site and returns the number of HTML pages.
func Build(opt Options) (int, error) {
	specPath := filepath.Join(opt.SpecDir, "SPECIFICATION.md")
	if _, err := os.Stat(specPath); err != nil {
		return 0, fmt.Errorf("specification not found at %s: %w", specPath, err)
	}
	if err := os.RemoveAll(opt.OutDir); err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Join(opt.OutDir, "assets"), 0o755); err != nil {
		return 0, err
	}
	layout, err := assets.ReadFile("assets/layout.html")
	if err != nil {
		return 0, err
	}
	b := &builder{opt: opt}
	funcs := template.FuncMap{
		"navGroups": func() []navGroup { return navGroups },
		"repo":      func() string { return repoURL },
	}
	if b.tmpl, err = template.New("layout").Funcs(funcs).Parse(string(layout)); err != nil {
		return 0, err
	}
	for _, f := range []string{"style.css", "copy.js", "nav.js", "theme.js", "icon.svg", "icon-32.png", "icon-512.png", "apple-touch-icon.png", "og.png", "create.js"} {
		data, _ := assets.ReadFile("assets/" + f)
		if err := os.WriteFile(filepath.Join(opt.OutDir, "assets", f), data, 0o644); err != nil {
			return 0, err
		}
	}
	steps := []func() error{b.contentPages, b.blogPages, b.specPage, b.changesPage, b.appendixPages, b.schemaPages, b.examplePages, b.brandPage, b.createPage, b.wasmAssets, b.notFoundPage, b.sitemapAndRobots}
	for _, s := range steps {
		if err := s(); err != nil {
			return 0, err
		}
	}
	return b.count, nil
}

func rootFor(slug string) string {
	if slug == "" {
		return "./"
	}
	return strings.Repeat("../", strings.Count(strings.Trim(slug, "/"), "/")+1)
}

func (b *builder) write(slug string, p Page) error {
	p.Root = rootFor(slug)
	p.Canonical = b.baseURL() + "/" + slug
	b.slugs = append(b.slugs, slug)
	dir := filepath.Join(b.opt.OutDir, filepath.FromSlash(slug))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(dir, "index.html"))
	if err != nil {
		return err
	}
	defer f.Close()
	b.count++
	return b.tmpl.Execute(f, p)
}

// markdownPage renders markdown and adds an h1 if the document has none.
func (b *builder) markdownPage(slug, navKey, title, desc string, src []byte, rewrite func(string) string, withTOC bool) error {
	body, toc, hasH1, err := renderMarkdown(src, rewrite)
	if err != nil {
		return err
	}
	if !hasH1 {
		body = "<h1>" + template.HTMLEscapeString(title) + "</h1>\n" + body
	}
	p := Page{Title: title, Description: desc, Nav: navKey, Body: template.HTML(body)}
	if withTOC {
		p.TOC = toc
	}
	return b.write(slug, p)
}

func (b *builder) contentPages() error {
	files, err := filepath.Glob(filepath.Join(b.opt.ContentDir, "*.md"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no pages found in %s", b.opt.ContentDir)
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		fm, body := splitFrontMatter(src)
		name := strings.TrimSuffix(filepath.Base(f), ".md")
		slug := name + "/"
		if name == "index" {
			slug = ""
		}
		title := fm["title"]
		if title == "" {
			title = name
		}
		body2, toc, hasH1, err := renderMarkdown(body, siteLinks(rootFor(slug)))
		if err != nil {
			return err
		}
		if !hasH1 {
			body2 = "<h1>" + template.HTMLEscapeString(title) + "</h1>\n" + body2
		}
		p := Page{Title: title, Description: fm["description"], Nav: name, Body: template.HTML(body2), Home: name == "index"}
		if fm["toc"] == "true" {
			p.TOC = toc
		}
		if err := b.write(slug, p); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) specPage() error {
	src, err := os.ReadFile(filepath.Join(b.opt.SpecDir, "SPECIFICATION.md"))
	if err != nil {
		return err
	}
	body, toc, hasH1, err := renderMarkdown(src, specLinks(rootFor("specification/"), ""))
	if err != nil {
		return err
	}
	if !hasH1 {
		body = "<h1>Specification</h1>\n" + body
	}
	if apx, _ := filepath.Glob(filepath.Join(b.opt.SpecDir, "appendix", "*.md")); len(apx) > 0 {
		sort.Strings(apx)
		body += "\n<h2 id=\"appendices\">Appendices <a class=\"anchor\" href=\"#appendices\" aria-label=\"Link to this section\">#</a></h2>\n<ul>\n"
		toc = append(toc, TOCItem{Level: 2, ID: "appendices", Text: "Appendices"})
		for _, f := range apx {
			n := strings.TrimSuffix(filepath.Base(f), ".md")
			body += fmt.Sprintf("<li><a href=\"../appendix/%s/\">%s</a></li>\n", template.HTMLEscapeString(n), template.HTMLEscapeString(n))
		}
		body += "</ul>\n"
	}
	return b.write("specification/", Page{Title: "Specification", Description: "The Radio 2.0 specification, v0.2.4 draft, request for comments.", Nav: "specification", Body: template.HTML(body), TOC: toc})
}

func (b *builder) changesPage() error {
	src, err := os.ReadFile(filepath.Join(b.opt.SpecDir, "CHANGES-FROM-DRAFT.md"))
	if os.IsNotExist(err) {
		src = []byte("# Changes\n\nThe list of changes from the earlier draft has not been published yet.\n")
	} else if err != nil {
		return err
	}
	return b.markdownPage("changes/", "changes", "Changes",
		"What changed between the earlier Radio 2.0 draft and v0.2.4.", src, specLinks(rootFor("changes/"), ""), true)
}

func (b *builder) appendixPages() error {
	files, _ := filepath.Glob(filepath.Join(b.opt.SpecDir, "appendix", "*.md"))
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(filepath.Base(f), ".md")
		slug := "appendix/" + name + "/"
		if err := b.markdownPage(slug, "specification", "Appendix: "+name, "Appendix to the Radio 2.0 specification.", src, specLinks(rootFor(slug), "appendix"), true); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) schemaPages() error {
	files, _ := filepath.Glob(filepath.Join(b.opt.SpecDir, "schema", "*.schema.json"))
	sort.Strings(files)
	dst := filepath.Join(b.opt.OutDir, "schema", SchemaVersion)
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	var list []Schema
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var meta struct {
			ID          string `json:"$id"`
			Title       string `json:"title"`
			Description string `json:"description"`
		}
		if err := json.Unmarshal(data, &meta); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		if err := os.WriteFile(filepath.Join(dst, filepath.Base(f)), data, 0o644); err != nil {
			return err
		}
		list = append(list, Schema{File: filepath.Base(f), Title: meta.Title, ID: meta.ID, Description: meta.Description})
	}
	body := func(prefix string) string {
		var sb strings.Builder
		sb.WriteString("<h1>Schemas</h1>\n<p>The JSON Schema files for Radio 2.0 v0.2.4 (draft). Their <code>$id</code> URLs resolve to the copies on this site.</p>\n")
		if len(list) == 0 {
			sb.WriteString("<p>No schema files have been published yet.</p>\n")
		} else {
			sb.WriteString("<ul class=\"cards\">\n")
			for _, s := range list {
				title := s.Title
				if title == "" {
					title = s.File
				}
				fmt.Fprintf(&sb, "<li><h2><a href=\"%s%s\">%s</a></h2>\n", prefix, template.HTMLEscapeString(s.File), template.HTMLEscapeString(title))
				fmt.Fprintf(&sb, "<p><code>%s</code></p>\n", template.HTMLEscapeString(s.File))
				if s.Description != "" {
					fmt.Fprintf(&sb, "<p>%s</p>\n", template.HTMLEscapeString(s.Description))
				}
				if s.ID != "" {
					fmt.Fprintf(&sb, "<p class=\"meta\"><span>$id</span> <code>%s</code></p>\n", template.HTMLEscapeString(s.ID))
				}
				sb.WriteString("</li>\n")
			}
			sb.WriteString("</ul>\n")
		}
		return sb.String()
	}
	desc := "JSON Schema files for Radio 2.0 v0.2.4 draft."
	for _, pg := range []struct{ path, prefix string }{
		{"schemas/", "../schema/" + SchemaVersion + "/"},
		{"schema/" + SchemaVersion + "/", ""},
		{"schema/", SchemaVersion + "/"},
	} {
		if err := b.write(pg.path, Page{Title: "Schemas", Description: desc, Nav: "schemas", Body: template.HTML(body(pg.prefix))}); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) examplePages() error {
	root := filepath.Join(b.opt.SpecDir, "examples")
	var list []Example
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".json") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		list = append(list, Example{ID: exampleID(rel), Path: rel, File: "files/" + rel, HTML: template.HTML(highlightJSON(string(data)))})
		dst := filepath.Join(b.opt.OutDir, "examples", "files", filepath.FromSlash(rel))
		if os.MkdirAll(filepath.Dir(dst), 0o755) == nil {
			_ = os.WriteFile(dst, data, 0o644)
		}
		return nil
	})
	sort.Slice(list, func(i, j int) bool { return list[i].Path < list[j].Path })
	var sb strings.Builder
	sb.WriteString("<h1>Examples</h1>\n<p>Example documents from the v0.2.4 draft. Each one is checked against the schemas when this site is built.</p>\n")
	if len(list) == 0 {
		sb.WriteString("<p>No examples have been published yet.</p>\n")
	}
	var toc []TOCItem
	for _, e := range list {
		toc = append(toc, TOCItem{Level: 2, ID: e.ID, Text: e.Path})
		fmt.Fprintf(&sb, "<section class=\"example\">\n<h2 id=\"%s\">%s <a class=\"anchor\" href=\"#%s\" aria-label=\"Link to this example\">#</a></h2>\n", e.ID, template.HTMLEscapeString(e.Path), e.ID)
		fmt.Fprintf(&sb, "<p><a href=\"%s\">Raw file</a></p>\n<pre class=\"code\"><code>%s</code></pre>\n</section>\n", template.HTMLEscapeString(e.File), e.HTML)
	}
	return b.write("examples/", Page{Title: "Examples", Description: "Example Radio 2.0 documents.", Nav: "examples", Body: template.HTML(sb.String()), TOC: toc})
}

// createPage writes /create/, the manifest creator. Its form is plain HTML in
// assets/create.html; assets/create.js brings it to life.
func (b *builder) createPage() error {
	body, err := assets.ReadFile("assets/create.html")
	if err != nil {
		return err
	}
	return b.write("create/", Page{
		Title:       "Create a manifest",
		Description: "Fill in a form, get a valid Radio 2.0 manifest, and see how to publish it on your own site. Everything stays in your browser.",
		Nav:         "create", Body: template.HTML(body), Create: true,
	})
}

// wasmAssets compiles the reference validator to WebAssembly and copies the Go
// runtime shim next to it. A failure fails the build, so the page never ships
// without the real validator.
func (b *builder) wasmAssets() error {
	dst := filepath.Join(b.opt.OutDir, "assets")
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return fmt.Errorf("go env GOROOT: %w", err)
	}
	root := strings.TrimSpace(string(goroot))
	var shim []byte
	for _, rel := range []string{"lib/wasm/wasm_exec.js", "misc/wasm/wasm_exec.js"} {
		if shim, err = os.ReadFile(filepath.Join(root, rel)); err == nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("wasm_exec.js not found under %s: %w", root, err)
	}
	if err := os.WriteFile(filepath.Join(dst, "wasm_exec.js"), shim, 0o644); err != nil {
		return err
	}
	out, err := filepath.Abs(filepath.Join(dst, "validate.wasm"))
	if err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", out, "github.com/Tend-Stack/radio2/site/cmd/validate-wasm")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if msg, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("compiling the validator to WebAssembly: %w\n%s", err, msg)
	}
	return nil
}
