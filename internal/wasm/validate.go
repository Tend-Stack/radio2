// Package wasm holds the validation logic the browser calls through
// WebAssembly. It is plain Go so it can be tested natively; the thin
// js/wasm entry point lives in cmd/validate-wasm.
package wasm

import "github.com/Tend-Stack/radio2/manifest"

// Issue is one finding, located by a JSON pointer.
type Issue struct {
	Pointer  string `json:"pointer"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

// Result is what radio2Validate returns to the page.
type Result struct {
	OK       bool    `json:"ok"`
	Errors   []Issue `json:"errors"`
	Warnings []Issue `json:"warnings"`
}

// Validate checks a manifest document with the reference library, in the
// production tier, so the page applies exactly the rules a player would.
func Validate(doc string) Result {
	rep := manifest.Validate([]byte(doc), manifest.Options{})
	res := Result{OK: rep.OK(), Errors: []Issue{}, Warnings: []Issue{}}
	seen := map[Issue]bool{}
	for _, p := range rep.Problems {
		i := Issue{Pointer: p.Pointer, Message: p.Message, Severity: string(p.Severity)}
		if seen[i] {
			continue // the library can report one finding through two rules
		}
		seen[i] = true
		if p.Severity == manifest.SeverityError {
			res.Errors = append(res.Errors, i)
		} else {
			res.Warnings = append(res.Warnings, i)
		}
	}
	return res
}
