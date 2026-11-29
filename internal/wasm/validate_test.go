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
