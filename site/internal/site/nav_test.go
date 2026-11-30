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
