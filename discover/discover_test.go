package discover

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Tend-Stack/radio2/manifest"
)

const guidA = "9b2f6c1e-4d3a-5b8e-9f10-2a6c7d8e9f01"
const guidB = "11111111-4d3a-5b8e-9f10-2a6c7d8e9f01"

func doc(guid, manifestURL, homepage string) string {
	return fmt.Sprintf(`{"specVersion":"0.2","guid":%q,"manifestUrl":%q,"name":"T","homepage":%q,"language":"en",
"streams":[{"id":"main","url":"https://stream.example.org/live","mimeType":"audio/mpeg"}]}`, guid, manifestURL, homepage)
}

func dev() *Client { return New(Config{Development: true, Timeout: 5 * time.Second}) }

func serveJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", ManifestType)
	fmt.Fprint(w, body)
}

// station serves a homepage (optionally with an HTML link) and a manifest.
func station(t *testing.T, htmlLink, manifestPath string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		head := ""
		if htmlLink != "" {
			head = fmt.Sprintf(`<link rel="alternate" type="application/radio-manifest+json" href=%q>`, htmlLink)
		}
		fmt.Fprintf(w, "<!doctype html><html><head><title>x</title>%s</head><body></body></html>", head)
	})
	mux.HandleFunc(manifestPath, func(w http.ResponseWriter, r *http.Request) {
		serveJSON(w, doc(guidA, srv.URL+manifestPath, srv.URL+"/"))
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestHomepageWellKnown(t *testing.T) {
	s := station(t, "", WellKnownPath)
	res, err := dev().FromHomepage(context.Background(), s.URL)
	if err != nil {
		t.Fatal(err)
	}
	if res.Via != ViaWellKnown || !res.OriginVerified || res.By != "well-known" {
		t.Errorf("%+v", res)
	}
	if res.Verified {
		t.Error("a development manifest must not be Verified")
	}
	if res.Manifest.GUID != guidA {
		t.Error("manifest not returned")
	}
}

func TestHomepageHTMLLinkRelative(t *testing.T) {
	s := station(t, "/m/radio.json", "/m/radio.json")
	res, err := dev().FromHomepage(context.Background(), s.URL)
	if err != nil {
		t.Fatal(err)
	}
	if res.Via != ViaHTMLLink || !res.OriginVerified || res.By != "html-link" {
		t.Errorf("%+v", res.Verdict)
	}
}

func TestHTMLLinkWinsOverWellKnown(t *testing.T) {
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><link rel="alternate" type="application/radio-manifest+json" href="/own.json"></head></html>`)
	})
	mux.HandleFunc("/own.json", func(w http.ResponseWriter, r *http.Request) {
		serveJSON(w, doc(guidA, srv.URL+"/own.json", srv.URL+"/"))
	})
	mux.HandleFunc(WellKnownPath, func(w http.ResponseWriter, r *http.Request) {
		serveJSON(w, doc(guidB, srv.URL+WellKnownPath, srv.URL+"/"))
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()
	res, err := dev().FromHomepage(context.Background(), srv.URL)
	if err != nil || res.Manifest.GUID != guidA || res.Via != ViaHTMLLink {
		t.Fatalf("%v %+v", err, res)
	}
}

func TestWellKnownRedirect(t *testing.T) {
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc(WellKnownPath, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/real.json", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/real.json", func(w http.ResponseWriter, r *http.Request) {
		serveJSON(w, doc(guidA, srv.URL+"/real.json", srv.URL+"/"))
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()
	res, err := dev().FromHomepage(context.Background(), srv.URL)
	if err != nil || res.ManifestURL != srv.URL+"/real.json" {
		t.Fatalf("%v %+v", err, res)
	}
	// Fetched from another address than manifestUrl: still the manifestUrl copy.
}

func TestVerificationFailsForForeignHomepage(t *testing.T) {
	other := station(t, "", "/nothing") // a homepage that does not link the manifest
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc(WellKnownPath, func(w http.ResponseWriter, r *http.Request) {
		serveJSON(w, doc(guidA, srv.URL+WellKnownPath, other.URL+"/"))
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()
	res, err := dev().FromHomepage(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if res.OriginVerified || res.Verified || len(res.Reasons) == 0 {
		t.Errorf("a manifest hosted off the homepage origin passed: %+v", res.Verdict)
	}
}

func TestGUIDMismatchBetweenCopies(t *testing.T) {
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc(WellKnownPath, func(w http.ResponseWriter, r *http.Request) {
		serveJSON(w, doc(guidA, srv.URL+"/canon.json", srv.URL+"/"))
	})
	mux.HandleFunc("/canon.json", func(w http.ResponseWriter, r *http.Request) {
		serveJSON(w, doc(guidB, srv.URL+"/canon.json", srv.URL+"/"))
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()
	if _, err := dev().FromHomepage(context.Background(), srv.URL); !errors.Is(err, ErrGUIDMismatch) {
		t.Fatalf("got %v", err)
	}
}

func TestStatusErrors(t *testing.T) {
	for code, want := range map[int]string{404: "no manifest", 503: "503"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(code)
		}))
		_, err := dev().FromHomepage(context.Background(), srv.URL)
		srv.Close()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%d: %v", code, err)
		}
		var se *StatusError
		if code == 503 && (!errors.As(err, &se) || se.RetryAfter != "120" || se.Removed()) {
			t.Errorf("503 must be a StatusError that is not removal: %v", err)
		}
		if code == 404 && !errors.Is(err, ErrNoManifest) {
			t.Errorf("404: %v", err)
		}
	}
}

// streamServer answers every request with a Link header. Its GET body never
// ends: a client that reads it would hang until the test fails.
func streamServer(t *testing.T, headOK bool, extra map[string]string) (*httptest.Server, *int32Counter) {
	t.Helper()
	n := &int32Counter{}
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/live", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead && !headOK {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		for k, v := range extra {
			w.Header().Set(k, v)
		}
		if extra["Link"] == "" && extra["Icy-Url"] == "" {
			w.Header().Set("Link", `</.well-known/radio-manifest.json>; rel="radio-manifest"; type="application/radio-manifest+json"`)
		}
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodHead {
			return
		}
		n.inc()
		w.(http.Flusher).Flush()
		select { // would be an endless audio body
		case <-r.Context().Done():
		case <-time.After(20 * time.Second):
		}
	})
	mux.HandleFunc(WellKnownPath, func(w http.ResponseWriter, r *http.Request) {
		serveJSON(w, doc(guidA, srv.URL+WellKnownPath, srv.URL+"/"))
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, n
}

func TestStreamLinkHeaderHEAD(t *testing.T) {
	s, gets := streamServer(t, true, nil)
	res, err := dev().FromStream(context.Background(), s.URL+"/live")
	if err != nil {
		t.Fatal(err)
	}
	if res.Via != ViaLinkHeader || res.ManifestURL != s.URL+WellKnownPath || !res.OriginVerified {
		t.Errorf("%+v", res)
	}
	if gets.get() != 0 {
		t.Error("HEAD sufficed but a GET was made")
	}
}

func TestStreamBodyNeverRead(t *testing.T) {
	s, gets := streamServer(t, false, nil) // HEAD refused: ranged GET against an endless body
	start := time.Now()
	res, err := dev().FromStream(context.Background(), s.URL+"/live")
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 3*time.Second {
		t.Error("discovery waited on the stream body")
	}
	if res.Via != ViaLinkHeader || gets.get() != 1 {
		t.Errorf("%+v gets=%d", res.Via, gets.get())
	}
}

func TestDiscoverAutoDetect(t *testing.T) {
	s, _ := streamServer(t, true, nil)
	res, err := dev().Discover(context.Background(), s.URL+"/live")
	if err != nil || res.Kind != "stream" {
		t.Fatalf("%v %+v", err, res)
	}
	h := station(t, "", WellKnownPath)
	res, err = dev().Discover(context.Background(), h.URL)
	if err != nil || res.Kind != "homepage" {
		t.Fatalf("%v %+v", err, res)
	}
}

func TestStreamICYURLFallback(t *testing.T) {
	h := station(t, "", WellKnownPath)
	mux := http.NewServeMux()
	mux.HandleFunc("/live", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Icy-Url", h.URL+"/")
		w.Header().Set("Content-Type", "audio/mpeg")
	})
	s2 := httptest.NewServer(mux)
	defer s2.Close()
	res, err := dev().FromStream(context.Background(), s2.URL+"/live")
	if err != nil || res.ICYHomepage == "" || res.Kind != "stream" {
		t.Fatalf("%v %+v", err, res)
	}
	// A stream with neither header yields ErrNoManifest.
	bare := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer bare.Close()
	if _, err := dev().FromStream(context.Background(), bare.URL); !errors.Is(err, ErrNoManifest) {
		t.Errorf("got %v", err)
	}
}

func TestSizeLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Chunked and endless past the limit.
		chunk := []byte(strings.Repeat("a", 4096))
		for i := 0; i < 200; i++ {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	defer srv.Close()
	_, err := dev().FromHomepage(context.Background(), srv.URL)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v", err)
	}
}

func TestTimeout(t *testing.T) {
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-done:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(done)
	c := New(Config{Development: true, Timeout: 300 * time.Millisecond})
	start := time.Now()
	_, err := c.FromHomepage(context.Background(), srv.URL)
	if err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("err=%v after %v", err, time.Since(start))
	}
}

func TestContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := dev().Discover(ctx, "http://127.0.0.1:1/"); err == nil {
		t.Fatal("cancelled context ignored")
	}
}

func TestRedirectLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Path+"x", http.StatusFound)
	}))
	defer srv.Close()
	if _, err := dev().FromHomepage(context.Background(), srv.URL+"/a"); !errors.Is(err, ErrTooManyRedirects) {
		t.Fatalf("got %v", err)
	}
}

func TestProductionRefusesDevelopmentAddresses(t *testing.T) {
	s := station(t, "", WellKnownPath)
	for _, c := range []*Client{New(Config{}), New(Config{Timeout: time.Second})} {
		if _, err := c.FromHomepage(context.Background(), s.URL); !errors.Is(err, ErrDevelopmentAddress) && !errors.Is(err, ErrInsecureURL) {
			t.Errorf("got %v", err)
		}
	}
	if _, err := New(Config{}).FromStream(context.Background(), s.URL+"/live"); !errors.Is(err, ErrDevelopmentAddress) {
		t.Errorf("stream: got %v", err)
	}
}

func TestProductionRefusesHTTPDocuments(t *testing.T) {
	s := station(t, "", WellKnownPath)
	c := New(Config{AllowPrivate: true}) // addresses allowed, https still required
	if _, err := c.FromHomepage(context.Background(), s.URL); !errors.Is(err, ErrInsecureURL) {
		t.Fatalf("got %v", err)
	}
}

func TestNoRedirectDowngradeToHTTP(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveJSON(w, doc(guidA, "https://x.example.org/", "https://x.example.org/"))
	}))
	defer plain.Close()
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL+"/m.json", http.StatusFound)
	}))
	defer tlsSrv.Close()
	hc := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	c := New(Config{HTTPClient: hc, AllowPrivate: true, Timeout: 5 * time.Second})
	_, err := c.FromHomepage(context.Background(), tlsSrv.URL)
	if !errors.Is(err, ErrInsecureRedirect) {
		t.Fatalf("got %v", err)
	}
}

func TestStreamsMayBeHTTPButNotDowngraded(t *testing.T) {
	s, _ := streamServer(t, true, nil)
	c := New(Config{AllowPrivate: true, Timeout: 5 * time.Second})
	// http stream URL is allowed in production; the manifest fetch then needs https.
	_, err := c.FromStream(context.Background(), s.URL+"/live")
	if !errors.Is(err, ErrInsecureURL) {
		t.Fatalf("got %v", err)
	}
}

func TestVerify(t *testing.T) {
	mk := func(manifestURL, homepage string) *manifest.Manifest {
		m, err := manifest.ParseLenient([]byte(doc(guidA, manifestURL, homepage)))
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	wk := "https://radio.example.org" + WellKnownPath
	cases := []struct {
		name string
		m    *manifest.Manifest
		link string
		want bool
		by   string
	}{
		{"well-known on homepage origin", mk(wk, "https://radio.example.org/home"), "", true, "well-known"},
		{"default port and host case", mk("https://Radio.Example.org:443"+WellKnownPath, "https://radio.example.org/"), "", true, "well-known"},
		{"html link names manifestUrl", mk("https://cdn.example.org/m.json", "https://radio.example.org/"), "https://cdn.example.org/m.json", true, "html-link"},
		{"html link names another url", mk("https://cdn.example.org/m.json", "https://radio.example.org/"), "https://cdn.example.org/other.json", false, ""},
		{"no link, other origin", mk("https://cdn.example.org"+WellKnownPath, "https://radio.example.org/"), "", false, ""},
		{"homepage on http", mk("http://radio.example.org"+WellKnownPath, "http://radio.example.org/"), "", false, ""},
		{"development host", mk("https://radio.localhost"+WellKnownPath, "https://radio.localhost/"), "", false, ""},
	}
	for _, c := range cases {
		v := Verify(c.m, c.link)
		if v.Verified != c.want || (c.want && v.By != c.by) {
			t.Errorf("%s: %+v", c.name, v)
		}
	}
}

func TestParseLinkHeader(t *testing.T) {
	ls := parseLinkHeader([]string{
		`<https://a.example/x,y>; rel="alternate", </m.json>; rel="preload radio-manifest"; type="application/radio-manifest+json"`,
		`junk, <https://b.example/>; rel=next`,
	})
	if len(ls) != 3 || ls[0].target != "https://a.example/x,y" || ls[1].params["rel"] != "preload radio-manifest" || ls[2].params["rel"] != "next" {
		t.Errorf("%+v", ls)
	}
}
