package site

import (
	"archive/zip"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// BrandAsset is one downloadable file of the brand kit. Path is relative to
// assets/brand (and to /brand/ on the site). W and H are the pixel size of a
// PNG; SVG files have W = H = 0.
type BrandAsset struct {
	Path string
	W, H int
}

// IsPNG reports whether the asset is a PNG file.
func (a BrandAsset) IsPNG() bool { return strings.HasSuffix(a.Path, ".png") }

// BrandZip is the name of the generated archive, written to /brand/.
const BrandZip = "radio2-brand-kit.zip"

var (
	markSizes    = []int{64, 128, 256, 512}
	markVariants = []struct{ Key, Label string }{
		{"color", "Colour"}, {"color-dark", "Colour, for dark backgrounds"},
		{"black", "One colour, black"}, {"white", "One colour, white"},
	}
	lockupDefs = []struct {
		Key, Label string
		W, H       int
	}{
		{"horizontal-light", "Horizontal, for light backgrounds", 360, 100},
		{"horizontal-dark", "Horizontal, for dark backgrounds", 360, 100},
		{"stacked-light", "Stacked, for light backgrounds", 240, 240},
		{"stacked-dark", "Stacked, for dark backgrounds", 240, 240},
	}
	badgeFamilies = []struct{ Key, Title, Alt string }{
		{"station", "Radio 2.0 (for stations)", "Radio 2.0"},
		{"works", "Works with Radio 2.0", "Works with Radio 2.0"},
	}
	badgeStyles = []struct{ Key, Label string }{{"light", "Light"}, {"dark", "Dark"}, {"orange", "Brand orange"}}
	badgeSizes  = []struct{ W, H int }{{160, 48}, {240, 72}}
	bannerDefs  = []struct {
		File, Label string
		W, H        int
	}{
		{"radio2-og-1200x630.png", "Link share image", 1200, 630},
		{"radio2-og-template-1200x630.png", "Link share template: add your station", 1200, 630},
		{"radio2-banner-728x90.png", "Web banner, leaderboard", 728, 90},
		{"radio2-banner-300x250.png", "Web banner, medium rectangle", 300, 250},
		{"radio2-banner-160x600.png", "Web banner, skyscraper", 160, 600},
		{"radio2-social-header-1500x500.png", "Social header", 1500, 500},
		{"radio2-avatar-400x400.png", "Square avatar", 400, 400},
		{"radio2-story-1080x1920.png", "Story", 1080, 1920},
	}
)

func markFile(key string, size int) string {
	return fmt.Sprintf("mark/radio2-mark-%s-%d.png", key, size)
}
func badgeFile(fam, style string, w int, x2 bool) string {
	s := ""
	if x2 {
		s = "@2x"
	}
	return fmt.Sprintf("badges/radio2-badge-%s-%s-%d%s.png", fam, style, w, s)
}
func lockupFile(key string, x2 bool) string {
	if x2 {
		return "lockups/radio2-lockup-" + key + "@2x.png"
	}
	return "lockups/radio2-lockup-" + key + ".png"
}

// BrandAssets lists every file of the kit, with declared PNG sizes.
func BrandAssets() []BrandAsset {
	var l []BrandAsset
	for _, v := range markVariants {
		l = append(l, BrandAsset{Path: "mark/radio2-mark-" + v.Key + ".svg"})
		for _, s := range markSizes {
			l = append(l, BrandAsset{markFile(v.Key, s), s, s})
		}
	}
	l = append(l, BrandAsset{Path: "mark/radio2-app-icon.svg"})
	for _, s := range markSizes {
		l = append(l, BrandAsset{fmt.Sprintf("mark/radio2-app-icon-%d.png", s), s, s})
	}
	for _, d := range lockupDefs {
		l = append(l, BrandAsset{lockupFile(d.Key, false), d.W, d.H}, BrandAsset{lockupFile(d.Key, true), d.W * 2, d.H * 2})
	}
	for _, f := range badgeFamilies {
		for _, s := range badgeStyles {
			for _, z := range badgeSizes {
				l = append(l, BrandAsset{badgeFile(f.Key, s.Key, z.W, false), z.W, z.H}, BrandAsset{badgeFile(f.Key, s.Key, z.W, true), z.W * 2, z.H * 2})
			}
		}
	}
	for _, b := range bannerDefs {
		l = append(l, BrandAsset{"banners/" + b.File, b.W, b.H})
	}
	return l
}

const brandReadme = `Radio 2.0 brand kit
===================

Logos, badges, banners and social images for stations, apps and directories
that use Radio 2.0. Guidelines and embed code: https://radio2.org/brand/

Use them unaltered, to show that a station publishes a valid Radio 2.0
manifest, or that an app or directory reads them. Do not suggest that the
Radio 2.0 maintainers endorse you. The mark is not covered by the MIT licence
of the code and specification.

mark/     the mark: colour, black, white, app icon (SVG, PNG 64 to 512)
lockups/  mark and name, horizontal and stacked (PNG, 1x and 2x)
badges/   "Radio 2.0" (a station that publishes a valid station file) and "Works with Radio 2.0" (PNG, 1x and 2x)
banners/  link share, web banners, social header, avatar, story (PNG)
`

func (b *builder) brandPage() error {
	dst := filepath.Join(b.opt.OutDir, "brand")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	var files []string
	err := fs.WalkDir(assets, "assets/brand", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(p, "assets/brand/")
		data, err := assets.ReadFile(p)
		if err != nil {
			return err
		}
		files = append(files, rel)
		out := filepath.Join(dst, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		return os.WriteFile(out, data, 0o644)
	})
	if err != nil {
		return err
	}
	if err := writeBrandZip(filepath.Join(dst, BrandZip), files); err != nil {
		return err
	}
	return b.write("brand/", Page{
		Title:       "Brand kit",
		Description: "Radio 2.0 logos, badges, banners and social images, with guidelines, for stations, apps and directories.",
		Nav:         "brand", Wide: true, Body: template.HTML(brandBody()),
	})
}

func writeBrandZip(file string, rel []string) error {
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	stamp := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	add := func(name string, data []byte) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: "radio2-brand-kit/" + name, Method: zip.Deflate, Modified: stamp})
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	if err := add("README.txt", []byte(brandReadme)); err != nil {
		return err
	}
	for _, r := range rel {
		data, err := assets.ReadFile("assets/brand/" + r)
		if err != nil {
			return err
		}
		if err := add(r, data); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return f.Close()
}

func hesc(s string) string { return html.EscapeString(s) }

func dl(p, label string) string {
	return fmt.Sprintf(`<a href="%s" download>%s</a>`, hesc(p), hesc(label))
}

func brandBody() string {
	var sb strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&sb, format, a...) }
	w(`<svg class="defs" width="0" height="0" aria-hidden="true" focusable="false"><defs>
<symbol id="r2mark" viewBox="0 0 64 64"><g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><path d="M22 30a10 10 0 1 1 18 6L22 54h22" stroke-width="7"/><path d="M17.3 21.5A17 17 0 0 1 46.7 21.5" stroke-width="4.5" opacity=".65"/><path d="M11.2 18A24 24 0 0 1 52.8 18" stroke-width="4" opacity=".35"/></g></symbol>
<filter id="r2shadow" x="-30%%" y="-30%%" width="160%%" height="170%%"><feDropShadow dx="3" dy="5" stdDeviation="2.5" flood-color="#000" flood-opacity=".55"/></filter>
</defs></svg>
`)
	// Hero
	w(`<section class="brand-hero">
<h1>Show your station is on Radio 2.0</h1>
<p class="lead">Logos, badges and banners for stations, apps and directories that use Radio 2.0. Free to use, ready to download, and easy to add to your site.</p>
<p class="hero-badges"><img src="%s" width="240" height="72" alt="Radio 2.0"> <img src="%s" width="240" height="72" alt="Works with Radio 2.0"></p>
<p class="hero-links"><a class="button" href="%s" download>Download the whole kit (zip)</a> <a href="#badges">Get a badge</a> <a href="#guidelines">Read the guidelines</a></p>
</section>
`, hesc(badgeFile("station", "orange", 240, true)), hesc(badgeFile("works", "dark", 240, true)), BrandZip)

	// Badges
	w(`<h2 id="badges">Badges <a class="anchor" href="#badges" aria-label="Link to this section">#</a></h2>
<p>Two badges, three styles each, in two sizes. Choose the style that looks best on your page. Every badge comes as a PNG at 1x and 2x; the 2x file is the one to embed, because it stays sharp on high-density screens.</p>
<ul class="toolbar"><li><strong>Radio 2.0</strong>: the badge that says a station publishes a valid Radio 2.0 station file.</li><li><strong>Works with Radio 2.0</strong>: for apps and directories that read manifests.</li></ul>
`)
	for _, f := range badgeFamilies {
		w("<h3 id=\"badge-%s\">%s</h3>\n<div class=\"badge-grid\">\n", f.Key, hesc(f.Title))
		for _, s := range badgeStyles {
			big := badgeFile(f.Key, s.Key, 240, true)
			w("<article class=\"badge-card\" aria-labelledby=\"bc-%s-%s\">\n<h4 id=\"bc-%s-%s\">%s</h4>\n<div class=\"previews\">\n", f.Key, s.Key, f.Key, s.Key, hesc(s.Label))
			w("<div class=\"pv pv-light\"><img src=\"%s\" width=\"240\" height=\"72\" alt=\"%s badge, %s style, on a light background\"></div>\n", hesc(big), hesc(f.Alt), strings.ToLower(s.Label))
			w("<div class=\"pv pv-dark\"><img src=\"%s\" width=\"240\" height=\"72\" alt=\"%s badge, %s style, on a dark background\"></div>\n</div>\n", hesc(big), hesc(f.Alt), strings.ToLower(s.Label))
			w("<p class=\"dls\">")
			for i, z := range badgeSizes {
				if i > 0 {
					w(" <span aria-hidden=\"true\">·</span> ")
				}
				w("%dx%d: %s %s", z.W, z.H, dl(badgeFile(f.Key, s.Key, z.W, false), "PNG 1x"), dl(badgeFile(f.Key, s.Key, z.W, true), "PNG 2x"))
			}
			w("</p>\n<details><summary>Embed code</summary>\n")
			for _, z := range badgeSizes {
				src := "https://radio2.org/brand/" + badgeFile(f.Key, s.Key, z.W, true)
				href1, href2, cap2 := "https://radio2.org", "https://your-station.example/.well-known/radio-manifest.json", "Links to your own manifest"
				if f.Key == "works" {
					href2, cap2 = "https://your-app.example/radio2", "Links to your own Radio 2.0 page"
				}
				img := fmt.Sprintf(`<img src="%s" alt="%s" width="%d" height="%d">`, src, f.Alt, z.W, z.H)
				w("<p class=\"cap\">%dx%d, links to radio2.org</p>\n<pre><code>%s</code></pre>\n", z.W, z.H, hesc(fmt.Sprintf(`<a href="%s">%s</a>`, href1, img)))
				w("<p class=\"cap\">%dx%d. %s</p>\n<pre><code>%s</code></pre>\n", z.W, z.H, cap2, hesc(fmt.Sprintf(`<a href="%s">%s</a>`, href2, img)))
			}
			w("</details>\n</article>\n")
		}
		w("</div>\n")
	}
	w("<p>You can host the badge yourself instead of hot-linking it: download the PNG and point <code>src</code> at your own copy. Keep the <code>alt</code> text, and always set <code>width</code> and <code>height</code> to the 1x size.</p>\n")

	// Logo files
	w("<h2 id=\"logo\">The mark <a class=\"anchor\" href=\"#logo\" aria-label=\"Link to this section\">#</a></h2>\n<p>The mark is a numeral 2 with two radio waves above it. Use the colour version where you can, and a one-colour version where you cannot. The one-colour versions use solid strokes with no transparency, and the waves are thinner than the 2, so they work for print, embroidery and engraving. Each comes as an SVG and as PNGs at 64, 128, 256 and 512 pixels.</p>\n<ul class=\"tiles\">\n")
	tile := func(thumb, bg, title, links string) {
		w("<li class=\"tile\"><div class=\"thumb %s\"><img src=\"%s\" alt=\"%s\" loading=\"lazy\"></div><h4>%s</h4><p class=\"dls\">%s</p></li>\n", bg, hesc(thumb), hesc(title), hesc(title), links)
	}
	for _, v := range markVariants {
		bg := "pv-light"
		if v.Key == "white" || v.Key == "color-dark" {
			bg = "pv-dark"
		}
		links := dl("mark/radio2-mark-"+v.Key+".svg", "SVG")
		for _, s := range markSizes {
			links += " " + dl(markFile(v.Key, s), fmt.Sprintf("%d", s))
		}
		tile(markFile(v.Key, 256), bg, "Mark: "+v.Label, links)
	}
	links := dl("mark/radio2-app-icon.svg", "SVG")
	for _, s := range markSizes {
		links += " " + dl(fmt.Sprintf("mark/radio2-app-icon-%d.png", s), fmt.Sprintf("%d", s))
	}
	tile("mark/radio2-app-icon-256.png", "pv-light", "Mark: app icon tile", links)
	w("</ul>\n")

	w("<h2 id=\"lockups\">Lockups <a class=\"anchor\" href=\"#lockups\" aria-label=\"Link to this section\">#</a></h2>\n<p>The mark with the name, horizontal or stacked. These are PNG files, at 1x and 2x, so the lettering looks the same everywhere.</p>\n<ul class=\"tiles\">\n")
	for _, d := range lockupDefsForPage() {
		bg := "pv-light"
		if strings.HasSuffix(d.Key, "dark") {
			bg = "pv-dark"
		}
		tile(lockupFile(d.Key, true), bg, "Lockup: "+d.Label, dl(lockupFile(d.Key, false), "PNG 1x")+" "+dl(lockupFile(d.Key, true), "PNG 2x"))
	}
	w("</ul>\n")

	w("<h2 id=\"banners\">Banners and social images <a class=\"anchor\" href=\"#banners\" aria-label=\"Link to this section\">#</a></h2>\n<p>Ready-made images for your site and your social profiles. The link share template leaves a blank panel for your own station name and logo.</p>\n<ul class=\"tiles tiles-wide\">\n")
	for _, bn := range bannerDefs {
		tile("banners/"+bn.File, "pv-plain", fmt.Sprintf("%s (%d×%d)", bn.Label, bn.W, bn.H), dl("banners/"+bn.File, "PNG"))
	}
	w("</ul>\n")

	w("<h2 id=\"zip\">Everything in one file <a class=\"anchor\" href=\"#zip\" aria-label=\"Link to this section\">#</a></h2>\n<p><a class=\"button\" href=\"%s\" download>Download the whole kit (zip)</a></p>\n<p>Every file on this page, plus a short readme.</p>\n", BrandZip)

	// Colours
	w("<h2 id=\"colours\">Colours <a class=\"anchor\" href=\"#colours\" aria-label=\"Link to this section\">#</a></h2>\n<ul class=\"swatches\">\n")
	for _, c := range []struct{ Cls, Name, Hex, Use string }{
		{"sw-orange", "Brand orange", "#c4471a", "The mark on light backgrounds"},
		{"sw-orange-dk", "Brand orange, dark", "#f08a5d", "The mark on dark backgrounds"},
		{"sw-paper", "Paper", "#fbfaf7", "Light background"},
		{"sw-ink", "Ink", "#1d1c1a", "Text on light backgrounds"},
		{"sw-muted", "Muted", "#5d5a54", "Secondary text"},
		{"sw-night", "Night", "#131211", "Dark background"},
	} {
		w("<li><span class=\"sw %s\"></span><strong>%s</strong><code>%s</code><span class=\"use\">%s</span></li>\n", c.Cls, c.Name, c.Hex, c.Use)
	}
	w("</ul>\n")

	// Guidelines
	w(`<h2 id="guidelines">Guidelines <a class="anchor" href="#guidelines" aria-label="Link to this section">#</a></h2>
<div class="guides">
<section><h3>Clear space</h3>
<svg class="gfig" viewBox="0 0 100 106" role="img" aria-label="The mark inside a dashed box, with a margin around it equal to the height of the 2's bowl"><rect x="6" y="6" width="88" height="93.5" rx="3" fill="none" stroke="currentColor" stroke-dasharray="3 3" opacity=".6"/><use class="brandcol" href="#r2mark" x="18" y="22" width="64" height="64"/></svg>
<p>Keep a margin around the mark at least as high as the bowl of the 2. Nothing else goes inside it.</p></section>
<section><h3>Minimum size</h3>
<p class="mins"><img src="mark/radio2-mark-color-64.png" width="16" height="16" alt="The mark at 16 pixels"> <img src="%s" width="120" height="36" alt="The 120 pixel wide badge"></p>
<p>The mark is never smaller than 16 px high. A badge is never narrower than 120 px.</p></section>
<section><h3>Backgrounds</h3>
<p class="mins"><img class="bgchip bgchip-light" src="mark/radio2-mark-color-128.png" width="48" height="48" alt="Colour mark on paper"> <img class="bgchip bgchip-dark" src="mark/radio2-mark-color-dark-128.png" width="48" height="48" alt="Dark-background colour mark on night"> <img class="bgchip bgchip-orange" src="mark/radio2-mark-white-128.png" width="48" height="48" alt="White mark on brand orange"></p>
<p>Use the colour mark on paper or white, the dark-background version on night, and the white mark on brand orange. Keep the background plain and the contrast strong.</p></section>
</div>
<h3 id="donts">Please don't</h3>
<ul class="donts">
<li><svg class="gfig" viewBox="0 0 100 80" role="img" aria-label="The mark drawn in green"><use href="#r2mark" x="18" y="8" width="64" height="64" color="#2a9d4a"/></svg><p><strong>Recolour.</strong> Stay inside the palette above.</p></li>
<li><svg class="gfig" viewBox="0 0 100 80" role="img" aria-label="The mark stretched wide and flat"><g transform="translate(5 22) scale(1.45 .55)"><use class="brandcol" href="#r2mark" width="64" height="64"/></g></svg><p><strong>Stretch.</strong> Scale it evenly.</p></li>
<li><svg class="gfig" viewBox="0 0 100 80" role="img" aria-label="The mark with a heavy drop shadow"><use class="brandcol" href="#r2mark" x="18" y="8" width="64" height="64" filter="url(#r2shadow)"/></svg><p><strong>Add effects.</strong> No shadows, glows or gradients.</p></li>
<li><svg class="gfig" viewBox="0 0 100 80" role="img" aria-label="The two radio waves moved away from the 2"><g class="brandcol" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" transform="translate(18 8)"><path d="M22 30a10 10 0 1 1 18 6L22 54h22" stroke-width="7" transform="translate(0 8)"/><path d="M17.3 21.5A17 17 0 0 1 46.7 21.5" stroke-width="4.5" opacity=".65" transform="translate(30 38) rotate(180 32 20)"/><path d="M11.2 18A24 24 0 0 1 52.8 18" stroke-width="4" opacity=".35" transform="translate(-14 30) rotate(-30 32 18)"/></g></svg><p><strong>Rearrange.</strong> Keep the waves above the 2.</p></li>
<li><svg class="gfig" viewBox="0 0 100 80" role="img" aria-label="The mark with a label reading Endorsed by Radio 2.0"><use class="brandcol" href="#r2mark" x="30" y="2" width="40" height="40"/><rect x="4" y="50" width="92" height="20" rx="10" fill="currentColor" class="brandcol"/><text x="50" y="64" text-anchor="middle" font-size="7.5" font-weight="700" fill="#fff" font-family="sans-serif">Endorsed by Radio 2.0</text></svg><p><strong>Imply endorsement.</strong> Don't present it as an approval by the maintainers.</p></li>
</ul>
`, hesc(badgeFile("station", "light", 160, false)))

	// Permission
	w(`<h2 id="permission">Usage permission <a class="anchor" href="#permission" aria-label="Link to this section">#</a></h2>
<ul>
<li>Anyone may use the Radio 2.0 name, mark and badges to show that a station publishes a valid Radio 2.0 manifest, or that an app or directory reads them.</li>
<li>Use them unaltered, as supplied in this kit.</li>
<li>Do not suggest that the Radio 2.0 maintainers endorse, sponsor or certify you or your product.</li>
<li>The Radio 2.0 mark is not covered by the MIT licence that applies to the code and the specification.</li>
</ul>
<p class="note">This is working text and may change.</p>
`)
	return sb.String()
}

// lockupDefsForPage keeps the page and the asset list on one table.
func lockupDefsForPage() []struct {
	Key, Label string
	W, H       int
} {
	return lockupDefs
}
