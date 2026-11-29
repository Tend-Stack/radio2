package wasm

import (
	"os"
	"path/filepath"
	"testing"
)

const specDir = "../../../spec"

func glob(t *testing.T, pattern string) []string {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(specDir, pattern))
	if len(files) == 0 {
		t.Skipf("no files match %s (is the spec checked out at %s?)", pattern, specDir)
	}
	return files
}

func TestExamplesAreValid(t *testing.T) {
	for _, f := range glob(t, "examples/manifest-*.json") {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if res := Validate(string(data)); !res.OK || len(res.Errors) != 0 {
			t.Errorf("%s: want valid, got %+v", filepath.Base(f), res.Errors)
		}
	}
}

func TestInvalidFixturesAreRejected(t *testing.T) {
	for _, f := range glob(t, "testdata/invalid/manifest--*.json") {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		res := Validate(string(data))
		if res.OK || len(res.Errors) == 0 {
			t.Errorf("%s: want rejected, got ok", filepath.Base(f))
			continue
		}
		for _, e := range res.Errors {
			if e.Message == "" || e.Severity != "error" {
				t.Errorf("%s: malformed issue %+v", filepath.Base(f), e)
			}
		}
	}
}

func TestPointersAndShape(t *testing.T) {
	res := Validate(`{"specVersion":"0.2","name":"x","streams":[]}`)
	if res.OK || res.Errors == nil || res.Warnings == nil {
		t.Fatalf("want errors and non-nil slices, got %+v", res)
	}
	res = Validate(`{"specVersion":"0.2","guid":"3f0c9a52-7e1b-5d24-8c6a-0b9e4f2d7a13","manifestUrl":"https://a.example/.well-known/radio-manifest.json","name":"A","homepage":"http://a.example/","language":"en","streams":[{"id":"a","url":"https://a.example/s","mimeType":"audio/mpeg"}]}`)
	if res.OK || res.Errors[0].Pointer != "/homepage" {
		t.Errorf("an http homepage in production should point at /homepage, got %+v", res.Errors)
	}
	if res := Validate(`not json`); res.OK || len(res.Errors) != 1 {
		t.Errorf("garbage must give one error, got %+v", res)
	}
}

func TestOnAirExamples(t *testing.T) {
	for _, name := range []string{"manifest-full.json", "manifest-dab.json", "manifest-web-only.json"} {
		data, err := os.ReadFile(filepath.Join(specDir, "examples", name))
		if err != nil {
			t.Skipf("%s: %v", name, err)
		}
		if res := Validate(string(data)); !res.OK {
			t.Errorf("%s: want valid, got %+v", name, res.Errors)
		}
	}
}

func TestOnAirFixturesPointAtTheField(t *testing.T) {
	want := map[string]string{
		"manifest--carries-web-mixed.json":            "/streams/0/carries",
		"manifest--on-air-without-transmissions.json": "/broadcast/transmissions",
		"manifest--dab-with-frequency.json":           "/broadcast/transmissions/0/frequencyMhz",
		"manifest--carries-unknown-id.json":           "/streams/0/carries/0",
	}
	for name, ptr := range want {
		data, err := os.ReadFile(filepath.Join(specDir, "testdata/invalid", name))
		if err != nil {
			t.Skipf("%s: %v", name, err)
		}
		res := Validate(string(data))
		if res.OK || res.Errors[0].Pointer != ptr {
			t.Errorf("%s: want first error at %s, got %+v", name, ptr, res.Errors)
		}
		seen := map[Issue]bool{}
		for _, e := range res.Errors {
			if seen[e] {
				t.Errorf("%s: duplicate issue %+v", name, e)
			}
			seen[e] = true
		}
	}
}

func TestContactFixtures(t *testing.T) {
	want := map[string]string{
		"manifest--address-empty.json":       "/contact/address",
		"manifest--social-platform-bad.json": "/contact/social/0/platform",
	}
	for name, ptr := range want {
		data, err := os.ReadFile(filepath.Join(specDir, "testdata/invalid", name))
		if err != nil {
			t.Skipf("%s: %v", name, err)
		}
		res := Validate(string(data))
		if res.OK || res.Errors[0].Pointer != ptr {
			t.Errorf("%s: want first error at %s, got %+v", name, ptr, res.Errors)
		}
	}
	// A full contact block with address and platforms is accepted.
	doc := `{"specVersion":"0.2","guid":"3f0c9a52-7e1b-5d24-8c6a-0b9e4f2d7a13","manifestUrl":"https://a.example/.well-known/radio-manifest.json","name":"A","homepage":"https://a.example/","language":"en","streams":[{"id":"a","url":"https://a.example/s","mimeType":"audio/mpeg"}],"contact":{"whatsapp":"+15550100","address":{"label":"Studio","street":"1 Main St\nSuite 4","locality":"Town","region":"OH","postalCode":"44077","country":"US"},"social":[{"platform":"instagram","url":"https://instagram.com/a"},{"platform":"mastodon","label":"Fedi","url":"https://social.example/@a"}]}}`
	if res := Validate(doc); !res.OK {
		t.Errorf("full contact block rejected: %+v", res.Errors)
	}
}
