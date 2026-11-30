package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHeaderFooterNav(t *testing.T) {
	spec := os.Getenv("RADIO2_SPEC")
	if spec == "" {
		spec = "../../.."
	}
	if _, err := os.Stat(filepath.Join(spec, "SPECIFICATION.md")); err != nil {
		t.Skip("real spec not found")
	}
	out := buildInto(t, spec)
	has := func(page string, subs ...string) {
		t.Helper()
		h := readFile(t, filepath.Join(out, page))
		for _, s := range subs {
			if !strings.Contains(h, s) {
				t.Errorf("%s: missing %q", page, s)
			}
		}
	}
	has("index.html", ">Standard</summary>", ">Guides</summary>", ">Community</summary>", `href="./brand/"`,
		repoURL, `aria-label="Radio 2.0 on GitHub"`, `src="./assets/nav.js"`,
		"blog/feed.xml", "/security/policy", `id="top"`, `href="#top"`)
	if strings.Contains(readFile(t, filepath.Join(out, "index.html")), `class="status"`) {
		t.Error("old status bar still present")
	}
	has("specification/index.html", `<summary class="current">Standard`, `href="../specification/" aria-current="page"`)
	has("blog/index.html", `href="../blog/" aria-current="page"`)
	has("create/index.html", `assets/nav.js`)
	mustExist(t, out, "assets/nav.js")
}

func TestThemeSwitch(t *testing.T) {
	spec := os.Getenv("RADIO2_SPEC")
	if spec == "" {
		spec = "../../.."
	}
	if _, err := os.Stat(filepath.Join(spec, "SPECIFICATION.md")); err != nil {
		t.Skip("real spec not found")
	}
	out := buildInto(t, spec)
	for page, src := range map[string]string{"index.html": `src="./assets/theme.js"`, "create/index.html": `src="../assets/theme.js"`} {
		h := readFile(t, filepath.Join(out, page))
		i, j := strings.Index(h, src), strings.Index(h, `rel="stylesheet"`)
		if i < 0 || j < 0 || i > j || i > strings.Index(h, "</head>") {
			t.Errorf("%s: theme.js must be in head before the stylesheet", page)
		}
		if strings.Contains(h, src+" defer") || strings.Contains(h, src+" async") {
			t.Errorf("%s: theme.js must be blocking", page)
		}
		if !strings.Contains(h, `class="theme-toggle" hidden`) {
			t.Errorf("%s: missing hidden theme-toggle button", page)
		}
	}
	mustExist(t, out, "assets/theme.js")
	css := readFile(t, filepath.Join(out, "assets/style.css"))
	for _, s := range []string{`[data-theme="dark"]`, `:not([data-theme="light"])`} {
		if !strings.Contains(css, s) {
			t.Errorf("style.css missing %q", s)
		}
	}
}
