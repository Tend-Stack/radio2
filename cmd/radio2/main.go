// Command radio2 validates Radio 2.0 documents and discovers station manifests.
//
//	radio2 validate [-dev] [-type manifest|event|schedule] <file|url>
//	radio2 discover [-dev] <homepage-or-stream-url>
//	radio2 version
//
// Exit codes: 0 pass, 1 fail, 2 usage or network error.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime/debug"
	"strings"

	"github.com/Tend-Stack/radio2/discover"
	"github.com/Tend-Stack/radio2/manifest"
)

const (
	exitPass  = 0
	exitFail  = 1
	exitUsage = 2
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func versionString() string {
	v := version
	if v == "dev" {
		if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			v = bi.Main.Version
		}
	}
	return fmt.Sprintf("radio2 %s (spec %s)", v, manifest.SpecVersion)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func usage(w io.Writer) {
	fmt.Fprint(w, `usage:
  radio2 validate [-dev] [-type manifest|event|schedule] <file|url>
  radio2 discover [-dev] <homepage-or-stream-url>
  radio2 version

exit codes: 0 pass, 1 fail, 2 usage or network error
`)
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return exitUsage
	}
	switch args[0] {
	case "validate":
		return validate(args[1:], stdout, stderr)
	case "discover":
		return discoverCmd(args[1:], stdout, stderr)
	case "version", "-version", "--version":
		fmt.Fprintln(stdout, versionString())
		return exitPass
	case "-h", "-help", "--help", "help":
		usage(stdout)
		return exitPass
	}
	fmt.Fprintf(stderr, "radio2: unknown command %q\n", args[0])
	usage(stderr)
	return exitUsage
}

func validate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dev := fs.Bool("dev", false, "development tier: allow http for development hosts")
	typ := fs.String("type", "manifest", "document type: manifest, event or schedule")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		usage(stderr)
		return exitUsage
	}
	target := fs.Arg(0)
	ctx, cancel := context.WithTimeout(context.Background(), discover.DefaultTimeout)
	defer cancel()
	data, err := load(ctx, target, int64(manifest.MaxManifestBytes))
	if err != nil {
		fmt.Fprintf(stderr, "radio2: %v\n", err)
		return exitUsage
	}
	var rep manifest.Report
	switch *typ {
	case "manifest":
		opt := manifest.Options{}
		if *dev {
			opt.Tier = manifest.Development
		}
		rep = manifest.Validate(data, opt)
	case "event":
		rep = manifest.ValidateEvent(data)
	case "schedule":
		rep = manifest.ValidateSchedule(data)
	default:
		fmt.Fprintf(stderr, "radio2: unknown -type %q\n", *typ)
		return exitUsage
	}
	for _, p := range rep.Problems {
		fmt.Fprintf(stdout, "  %s %s\n", strings.ToUpper(string(p.Severity)), p)
	}
	if rep.OK() {
		fmt.Fprintf(stdout, "PASS %s\n", target)
		return exitPass
	}
	fmt.Fprintf(stdout, "FAIL %s (%d errors)\n", target, len(rep.Errors()))
	return exitFail
}

// load reads a file, or fetches an https (or, with development hosts, http)
// URL with the limits of section 10.2.
func load(ctx context.Context, target string, limit int64) ([]byte, error) {
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		f, err := os.Open(target)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return readLimited(f, limit)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", discover.ManifestType+", application/json")
	hc := &http.Client{CheckRedirect: func(_ *http.Request, via []*http.Request) error {
		if len(via) > discover.DefaultMaxRedirects {
			return discover.ErrTooManyRedirects
		}
		return nil
	}}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &discover.StatusError{URL: target, Code: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")}
	}
	return readLimited(resp.Body, limit)
}

// readLimited reads at most limit bytes and returns one more byte than the
// limit when the source is larger, so the validator reports "size".
func readLimited(r io.Reader, limit int64) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, limit+1))
}

func discoverCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("discover", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dev := fs.Bool("dev", false, "development tier: allow http and private addresses")
	timeout := fs.Duration("timeout", discover.DefaultTimeout, "overall time limit")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		usage(stderr)
		return exitUsage
	}
	c := discover.New(discover.Config{Development: *dev, Timeout: *timeout})
	res, err := c.Discover(context.Background(), fs.Arg(0))
	if err != nil {
		var se *discover.StatusError
		switch {
		case errors.Is(err, discover.ErrNoManifest):
			fmt.Fprintf(stdout, "NOT FOUND %s: %v\n", fs.Arg(0), err)
			return exitFail
		case errors.Is(err, discover.ErrGUIDMismatch), errors.As(err, &se) && se.Removed():
			fmt.Fprintf(stdout, "FAIL %s: %v\n", fs.Arg(0), err)
			return exitFail
		}
		fmt.Fprintf(stderr, "radio2: %v\n", err)
		return exitUsage
	}
	fmt.Fprintf(stdout, "manifest: %s\n", res.ManifestURL)
	fmt.Fprintf(stdout, "found via: %s (%s)\n", res.Via, res.FoundAt)
	if res.Manifest != nil {
		fmt.Fprintf(stdout, "station: %s (guid %s)\n", res.Manifest.Name, res.Manifest.GUID)
	}
	if res.Verified {
		fmt.Fprintln(stdout, "verified: yes")
		return exitPass
	}
	fmt.Fprintln(stdout, "verified: no")
	for _, r := range res.Reasons {
		fmt.Fprintf(stdout, "  - %s\n", r)
	}
	return exitFail
}
