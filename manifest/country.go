package manifest

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed iso3166.txt
var iso3166 string

var countries = func() map[string]bool {
	m := map[string]bool{}
	for _, l := range strings.Split(iso3166, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			m[l] = true
		}
	}
	return m
}()

// countryHints are codes people use that ISO 3166-1 does not assign.
var countryHints = map[string]string{"UK": "GB", "EL": "GR"}

// IsCountry reports whether code is an officially assigned ISO 3166-1 alpha-2
// code, in upper case. Reserved codes such as EU and UK are not.
func IsCountry(code string) bool { return countries[code] }

// checkCountry reports a code that is not an assigned ISO 3166-1 alpha-2 code.
func checkCountry(rep *Report, ptr, code string) {
	if code == "" || IsCountry(code) {
		return
	}
	if h, ok := countryHints[code]; ok {
		rep.errorf(ptr, "country", "%q is not an ISO 3166-1 alpha-2 code; use %q", code, h)
		return
	}
	rep.errorf(ptr, "country", "%q is not an assigned ISO 3166-1 alpha-2 country code", code)
}

// checkAuthority checks the prefix of a regulator authority: an assigned
// country code in lower case, or "int" for an international body.
func checkAuthority(rep *Report, ptr, authority string) {
	prefix, _, ok := strings.Cut(authority, ".")
	if !ok || prefix == "int" {
		return
	}
	if len(prefix) != 2 {
		rep.errorf(ptr, "country", "authority %q must start with a country code or \"int\" (section 2.6)", authority)
		return
	}
	up := strings.ToUpper(prefix)
	if IsCountry(up) {
		return
	}
	hint := ""
	if h, ok := countryHints[up]; ok {
		hint = fmt.Sprintf("; use %q", strings.ToLower(h)+"."+strings.SplitN(authority, ".", 2)[1])
	}
	rep.errorf(ptr, "country", "authority %q does not start with an ISO 3166-1 alpha-2 country code%s", authority, hint)
}

// ExampleGUIDs are the guids of the specification's examples. They are for
// documentation only; a manifest that uses one gets a warning (section 4.1).
var ExampleGUIDs = []string{
	"9b2f6c1e-4d3a-5b8e-9f10-2a6c7d8e9f01",
	"3f0c9a52-7e1b-5d24-8c6a-0b9e4f2d7a13",
	"6d1e2f30-8a4b-5c6d-9e7f-1a2b3c4d5e6f",
	"0e9d8c7b-6a5f-4e3d-8c2b-1a0f9e8d7c6b",
}

// checkIDs applies the country and example-guid rules to a manifest.
func checkIDs(rep *Report, m *Manifest) {
	for _, g := range ExampleGUIDs {
		if m.GUID == g {
			rep.warnf("/guid", "example-guid", "this guid belongs to an example of the specification; a station must create its own (section 4.1)")
		}
	}
	checkCountry(rep, "/country", m.Country)
	if m.Contact != nil && m.Contact.Address != nil {
		checkCountry(rep, "/contact/address/country", m.Contact.Address.Country)
	}
	if b := m.Broadcast; b != nil {
		for i, r := range b.RegulatorIDs {
			checkAuthority(rep, fmt.Sprintf("/broadcast/regulatorIds/%d/authority", i), r.Authority)
		}
		for i, t := range b.Transmissions {
			p := fmt.Sprintf("/broadcast/transmissions/%d", i)
			if t.Area != nil {
				checkCountry(rep, p+"/area/country", t.Area.Country)
			}
			for j, r := range t.RegulatorIDs {
				checkAuthority(rep, fmt.Sprintf("%s/regulatorIds/%d/authority", p, j), r.Authority)
			}
		}
	}
}
