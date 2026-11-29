package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func runCmd(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	c := run(args, &o, &e)
	return c, o.String(), e.String()
}

func TestValidateExitCodes(t *testing.T) {
	if c, out, _ := runCmd("validate", "../../examples/manifest-minimal.json"); c != 0 || !strings.Contains(out, "PASS") {
		t.Errorf("pass: %d %s", c, out)
	}
	c, out, _ := runCmd("validate", "../../testdata/invalid/manifest--split-sum-zero.json")
	if c != 1 || !strings.Contains(out, "FAIL") || !strings.Contains(out, "/value/recipients") {
		t.Errorf("fail: %d %s", c, out)
	}
	if c, _, _ := runCmd("validate", "-type", "event", "../../examples/events/heartbeat.json"); c != 0 {
		t.Errorf("event: %d", c)
	}
	if c, _, _ := runCmd("validate", "/no/such/file"); c != 2 {
		t.Errorf("missing file: %d", c)
	}
	if c, _, _ := runCmd(); c != 2 {
		t.Errorf("usage: %d", c)
	}
	if c, _, _ := runCmd("validate"); c != 2 {
		t.Errorf("usage: %d", c)
	}
}

func TestValidateURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"specVersion":"0.2"}`)
	}))
	defer srv.Close()
	if c, out, _ := runCmd("validate", srv.URL); c != 1 || !strings.Contains(out, "FAIL") {
		t.Errorf("%d %s", c, out)
	}
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer down.Close()
	if c, _, _ := runCmd("validate", down.URL); c != 2 {
		t.Errorf("network/status failure must exit 2, got %d", c)
	}
}

func TestDiscoverExitCodes(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/radio-manifest.json" {
			fmt.Fprintf(w, `{"specVersion":"0.2","guid":"9b2f6c1e-4d3a-5b8e-9f10-2a6c7d8e9f01","manifestUrl":%q,"name":"T","homepage":%q,"language":"en","streams":[{"id":"a","url":"https://s.example.org/x","mimeType":"audio/mpeg"}]}`,
				srv.URL+r.URL.Path, srv.URL+"/")
			return
		}
		if r.URL.Path == "/" {
			fmt.Fprint(w, "<html><head></head></html>")
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	// Development manifest: found but never "verified" for a public listing.
	c, out, _ := runCmd("discover", "-dev", srv.URL)
	if c != 1 || !strings.Contains(out, "manifest: "+srv.URL+"/.well-known/radio-manifest.json") || !strings.Contains(out, "verified: no") {
		t.Errorf("%d %s", c, out)
	}
	// Production client refuses the loopback address: exit 2.
	if c, _, _ := runCmd("discover", srv.URL); c != 2 {
		t.Errorf("production on loopback: %d", c)
	}
	empty := httptest.NewServer(http.NotFoundHandler())
	defer empty.Close()
	if c, out, _ := runCmd("discover", "-dev", empty.URL); c != 1 || !strings.Contains(out, "NOT FOUND") {
		t.Errorf("%d %s", c, out)
	}
}

func TestVersion(t *testing.T) {
	for _, a := range []string{"version", "-version", "--version"} {
		c, out, _ := runCmd(a)
		if c != 0 || !strings.HasPrefix(out, "radio2 ") || !strings.Contains(out, "(spec 0.2)") {
			t.Errorf("%s: %d %q", a, c, out)
		}
	}
	old := version
	defer func() { version = old }()
	version = "v1.2.3"
	if _, out, _ := runCmd("version"); out != "radio2 v1.2.3 (spec 0.2)\n" {
		t.Errorf("got %q", out)
	}
	if _, out, _ := runCmd("help"); !strings.Contains(out, "radio2 version") {
		t.Errorf("help lacks version: %q", out)
	}
}
