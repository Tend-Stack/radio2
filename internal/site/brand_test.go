package site

import (
	"archive/zip"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pngSize(t *testing.T, file string) (int, int) {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h := make([]byte, 24)
	if _, err := f.Read(h); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	if string(h[1:4]) != "PNG" || string(h[12:16]) != "IHDR" {
		t.Fatalf("%s: not a PNG", file)
	}
	return int(binary.BigEndian.Uint32(h[16:])), int(binary.BigEndian.Uint32(h[20:]))
}

func TestBrandKit(t *testing.T) {
	out := buildInto(t, "testdata/spec")
	mustExist(t, out, "brand/index.html")
	mustExist(t, out, "brand/"+BrandZip)

	assets := BrandAssets()
	if len(assets) < 60 {
		t.Fatalf("only %d brand assets declared", len(assets))
	}
	zr, err := zip.OpenReader(filepath.Join(out, "brand", BrandZip))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	inZip := map[string]bool{}
	for _, f := range zr.File {
		inZip[strings.TrimPrefix(f.Name, "radio2-brand-kit/")] = true
	}
	page := readFile(t, filepath.Join(out, "brand/index.html"))
	for _, a := range assets {
		p := filepath.Join(out, "brand", filepath.FromSlash(a.Path))
		if _, err := os.Stat(p); err != nil {
			t.Errorf("missing %s", a.Path)
			continue
		}
		if !inZip[a.Path] {
			t.Errorf("zip lacks %s", a.Path)
		}
		if a.IsPNG() {
			if w, h := pngSize(t, p); w != a.W || h != a.H {
				t.Errorf("%s is %dx%d, declared %dx%d", a.Path, w, h, a.W, a.H)
			}
		}
		// Every badge and download must be reachable from the page.
		if !strings.Contains(page, `"`+a.Path+`"`) {
			t.Errorf("page does not link %s", a.Path)
		}
	}
	if !inZip["README.txt"] {
		t.Error("zip lacks README.txt")
	}
	for _, want := range []string{"Show your station is on Radio 2.0", "Download the whole kit (zip)", `id="guidelines"`, "#c4471a", "#f08a5d", `id="permission"`} {
		if !strings.Contains(page, want) {
			t.Errorf("brand page lacks %q", want)
		}
	}
	if !strings.Contains(readFile(t, filepath.Join(out, "index.html")), `href="./brand/"`) {
		t.Error("main nav lacks Brand")
	}
}
