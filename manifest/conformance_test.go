package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t testing.TB, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestExamples: all 14 examples of the standard pass.
func TestExamples(t *testing.T) {
	n := 0
	for _, f := range []string{"manifest-minimal", "manifest-full", "manifest-dab", "manifest-web-only"} {
		n++
		rep := Validate(read(t, "../examples/"+f+".json"), Options{})
		if !rep.OK() {
			t.Errorf("%s: %v", f, rep.Problems)
		}
		if _, err := Parse(read(t, "../examples/"+f+".json")); err != nil {
			t.Errorf("%s: Parse: %v", f, err)
		}
	}
	n++
	if rep := ValidateSchedule(read(t, "../examples/schedule.json")); !rep.OK() {
		t.Errorf("schedule: %v", rep.Problems)
	}
	evs, _ := filepath.Glob("../examples/events/*.json")
	for _, f := range evs {
		n++
		b := read(t, f)
		if rep := ValidateEvent(b); !rep.OK() {
			t.Errorf("%s: %v", f, rep.Problems)
		}
		if _, err := ParseEvent(b); err != nil {
			t.Errorf("%s: ParseEvent: %v", f, err)
		}
	}
	if n != 14 {
		t.Fatalf("expected 14 examples, found %d", n)
	}
}

// invalid maps each testdata/invalid file to the pointer and rule it must be
// reported at. The file name names the reason.
var invalid = map[string]struct{ ptr, rule string }{
	"manifest--missing-name":                 {"", "schema"},
	"manifest--spec-version-wrong":           {"/specVersion", "schema"},
	"manifest--guid-uppercase":               {"/guid", "schema"},
	"manifest--unknown-member":               {"", "schema"},
	"manifest--no-streams":                   {"/streams", "schema"},
	"manifest--duplicate-stream-ids":         {"/streams/1/id", "unique-id"},
	"manifest--homepage-http-production":     {"/homepage", "https"},
	"manifest--manifesturl-http-production":  {"/manifestUrl", "https"},
	"manifest--split-sum-zero":               {"/value/recipients", "split-sum"},
	"manifest--country-lowercase":            {"/country", "schema"},
	"manifest--name-too-long":                {"/name", "schema"},
	"manifest--stream-protocol-unknown":      {"/streams/0/protocol", "schema"},
	"manifest--schedule-without-source":      {"/schedule", "schedule-source"},
	"manifest--schedule-bad-timezone":        {"/schedule/timeZone", "time-zone"},
	"manifest--events-missing-poll":          {"/events", "schema"},
	"manifest--video-sync-stream-missing":    {"/videoStreams/0/syncStreamId", "sync-stream"},
	"manifest--genres-duplicate":             {"/genres", "schema"},
	"manifest--truncated-json":               {"", "syntax"},
	"manifest--fm-frequency-out-of-range":    {"/broadcast/transmissions/0/frequencyMhz", "frequency-range"},
	"manifest--am-frequency-out-of-range":    {"/broadcast/transmissions/0/frequencyKhz", "frequency-range"},
	"manifest--fm-frequency-in-khz":          {"/broadcast/transmissions/0/frequencyKhz", "band-fields"},
	"manifest--hd-without-subchannel":        {"/broadcast/transmissions/0", "band-fields"},
	"manifest--dab-with-frequency":           {"/broadcast/transmissions/0/frequencyMhz", "band-fields"},
	"manifest--rds-on-dab":                   {"/broadcast/transmissions/0/rds", "band-fields"},
	"manifest--rds-pi-lowercase":             {"/broadcast/transmissions/0/rds/pi", "schema"},
	"manifest--callsign-lowercase":           {"/broadcast/transmissions/0/callSign", "schema"},
	"manifest--regulator-authority-bad":      {"/broadcast/regulatorIds/0/authority", "schema"},
	"manifest--carries-unknown-id":           {"/streams/0/carries/0", "carries"},
	"manifest--carries-web-mixed":            {"/streams/0/carries", "carries"},
	"manifest--web-only-with-transmissions":  {"/broadcast/transmissions", "broadcast-mode"},
	"manifest--on-air-without-transmissions": {"/broadcast/transmissions", "broadcast-mode"},
	"manifest--transmission-id-web":          {"/broadcast/transmissions/0/id", "unique-id"},
	"manifest--address-country-bad":          {"/contact/address/country", "schema"},
	"manifest--address-empty":                {"/contact/address", "address-empty"},
	"manifest--social-platform-bad":          {"/contact/social/0/platform", "schema"},
	"manifest--country-uk":                   {"/country", "country"},
	"manifest--country-eu":                   {"/country", "country"},
	"manifest--address-country-unassigned":   {"/contact/address/country", "country"},
	"manifest--area-country-uk":              {"/broadcast/transmissions/0/area/country", "country"},
	"manifest--authority-country-uk":         {"/broadcast/regulatorIds/0/authority", "country"},
	"event--heartbeat-with-id":               {"", "schema"},
	"event--now-playing-missing-item":        {"", "schema"},
	"event--unknown-type":                    {"/type", "schema"},
	"event--value-split-sum-zero":            {"/value/recipients", "split-sum"},
	"event--isrc-malformed":                  {"/item/isrc", "schema"},
	"manifest--stream-dev-host-production":   {"/streams/0/url", "dev-host"},
	"schedule--end-before-start":             {"/items/0/endsAt", "schedule-order"},
	"schedule--items-out-of-order":           {"/items/1/startsAt", "schedule-order"},
}

func TestInvalid(t *testing.T) {
	files, _ := filepath.Glob("../testdata/invalid/*.json")
	if len(files) < 12 || len(files) != len(invalid) {
		t.Fatalf("%d files, %d expectations", len(files), len(invalid))
	}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".json")
		want, ok := invalid[name]
		if !ok {
			t.Errorf("%s: no expectation", name)
			continue
		}
		b := read(t, f)
		var rep Report
		switch {
		case strings.HasPrefix(name, "manifest--"):
			rep = Validate(b, Options{})
		case strings.HasPrefix(name, "event--"):
			rep = ValidateEvent(b)
		default:
			rep = ValidateSchedule(b)
		}
		if rep.OK() {
			t.Errorf("%s: passed validation", name)
			continue
		}
		found := false
		for _, p := range rep.Errors() {
			if p.Rule == want.rule && (want.ptr == "" || p.Pointer == want.ptr) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: want %s at %q, got %v", name, want.rule, want.ptr, rep.Problems)
		}
	}
}

func TestDevelopmentTier(t *testing.T) {
	doc := []byte(`{"specVersion":"0.2","guid":"9b2f6c1e-4d3a-5b8e-9f10-2a6c7d8e9f01",
"manifestUrl":"http://radio.localhost:8080/.well-known/radio-manifest.json","name":"Dev","homepage":"http://radio.localhost:8080/",
"language":"en","streams":[{"id":"a","url":"http://192.168.1.5/live","mimeType":"audio/mpeg"}]}`)
	if Validate(doc, Options{}).OK() {
		t.Error("http manifest accepted in production")
	}
	if rep := Validate(doc, Options{Tier: Development}); !rep.OK() {
		t.Errorf("development tier: %v", rep.Problems)
	}
	pub := []byte(strings.ReplaceAll(string(doc), "radio.localhost:8080", "radio.example.org"))
	if rep := Validate(pub, Options{Tier: Development}); rep.OK() {
		t.Error("http on a public host accepted in development tier")
	}
	m, _ := Parse(doc)
	if m.Tier() != Development {
		t.Error("Tier() should be Development")
	}
}

func TestIsDevelopmentHost(t *testing.T) {
	for h, want := range map[string]bool{
		"localhost": true, "a.localhost": true, "x.local": true, "db.internal": true, "a.test": true,
		"127.0.0.1": true, "10.1.2.3": true, "172.16.0.1": true, "172.32.0.1": false, "192.168.0.9": true,
		"fd00::1": true, "[::1]": true, "8.8.8.8": false, "example.com": false, "localhost.example.com": false,
		"::ffff:10.0.0.1": true,
	} {
		if got := IsDevelopmentHost(h); got != want {
			t.Errorf("%s: got %v", h, got)
		}
	}
}

func TestNormalize(t *testing.T) {
	m, _ := Parse([]byte(`{"streams":[{"id":"a","url":"u","mimeType":"m"},{"id":"b","url":"u","mimeType":"m"}],"events":{"sse":"s","poll":"p"}}`))
	info := Normalize(m)
	if info.DefaultStream != "a" || !m.Streams[0].Default || m.Events.PollInterval != 15 {
		t.Errorf("%+v %+v", info, m)
	}
	m.Streams[0].Default, m.Streams[1].Default = true, true
	Normalize(m)
	if !m.Streams[0].Default || m.Streams[1].Default {
		t.Error("several defaults: first must win")
	}
}

func TestNormalizeVideoDefault(t *testing.T) {
	m, _ := Parse([]byte(`{"streams":[{"id":"a","url":"u","mimeType":"m"}],"videoStreams":[{"id":"v1","url":"u","mimeType":"m","protocol":"hls"},{"id":"v2","url":"u","mimeType":"m","protocol":"hls","default":true},{"id":"v3","url":"u","mimeType":"m","protocol":"hls","default":true}]}`))
	Normalize(m)
	if m.VideoStreams[0].Default || !m.VideoStreams[1].Default || m.VideoStreams[2].Default {
		t.Errorf("several video defaults: first set must win: %+v", m.VideoStreams)
	}
	m.VideoStreams[1].Default = false
	Normalize(m)
	if !m.VideoStreams[0].Default {
		t.Error("no video default: first must become the default")
	}
}

func TestVideoDefaultsWarning(t *testing.T) {
	doc := read(t, "../examples/manifest-full.json")
	var v map[string]any
	if err := json.Unmarshal(doc, &v); err != nil {
		t.Fatal(err)
	}
	vs := v["videoStreams"].([]any)
	second := map[string]any{}
	for k, x := range vs[0].(map[string]any) {
		second[k] = x
	}
	second["id"] = "studio2"
	v["videoStreams"] = append(vs, second)
	b, _ := json.Marshal(v)
	rep := Validate(b, Options{})
	n := 0
	for _, w := range rep.Warnings() {
		if w.Rule == "default-stream" {
			n++
		}
	}
	if !rep.OK() || n != 1 {
		t.Errorf("want one default-stream warning: %v", rep.Problems)
	}
}

func TestProductionDevHost(t *testing.T) {
	doc := read(t, "../testdata/invalid/manifest--stream-dev-host-production.json")
	if rep := Validate(doc, Options{Tier: Development}); !rep.OK() {
		t.Errorf("development tier must allow a development stream host: %v", rep.Problems)
	}
}

func TestParseStrictness(t *testing.T) {
	if _, err := Parse([]byte(`{"name":"x","bogus":1}`)); err == nil {
		t.Error("strict Parse accepted an unknown member")
	}
	if m, err := ParseLenient([]byte(`{"name":"x","bogus":1}`)); err != nil || m.Name != "x" {
		t.Errorf("lenient: %v", err)
	}
	if _, err := Parse([]byte(`{"name":"x"} {}`)); err == nil {
		t.Error("trailing value accepted")
	}
	if _, err := Parse([]byte(`[1]`)); err == nil {
		t.Error("array accepted")
	}
	if _, err := Parse([]byte("{\"name\":\"\xff\"}")); err == nil {
		t.Error("invalid UTF-8 accepted")
	}
	big := []byte(`{"name":"` + strings.Repeat("a", MaxManifestBytes) + `"}`)
	if _, err := Parse(big); err == nil {
		t.Error("oversize manifest accepted")
	}
	if rep := Validate(big, Options{}); rep.OK() || rep.Problems[0].Rule != "size" {
		t.Error("oversize not reported as size")
	}
	bigEv := []byte(`{"type":"heartbeat","sentAt":"2026-01-01T00:00:00Z","x":"` + strings.Repeat("a", MaxEventBytes) + `"}`)
	if _, err := ParseEvent(bigEv); err == nil {
		t.Error("oversize event accepted")
	}
}

func FuzzParse(f *testing.F) {
	for _, p := range []string{"../examples/manifest-minimal.json", "../examples/manifest-full.json", "../examples/events/now_playing.json"} {
		f.Add(read(f, p))
	}
	f.Add([]byte(`{"streams":[{}],"value":{"recipients":[{"split":-1}]}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		if m, err := Parse(b); err == nil {
			Normalize(m)
			_ = m.Tier()
		}
		_, _ = ParseLenient(b)
		_, _ = ParseEvent(b)
		_, _ = ParseSchedule(b)
		// Validate must never panic either.
		_ = Validate(b, Options{})
		_ = ValidateEvent(b)
	})
}

func TestBroadcastLabelsAndSummary(t *testing.T) {
	want := map[string][]string{
		"manifest-full":     {"102.7 FM WDNE-FM", "102.7 HD1 WDNE-FM"},
		"manifest-dab":      {"DAB+ 11B Harbourside Radio"},
		"manifest-web-only": nil,
	}
	for f, labels := range want {
		m, err := Parse(read(t, "../examples/"+f+".json"))
		if err != nil {
			t.Fatal(err)
		}
		txs, web := m.StreamCarries(&m.Streams[0])
		var got []string
		for _, tx := range txs {
			got = append(got, tx.Label())
		}
		if strings.Join(got, "|") != strings.Join(labels, "|") || web != (labels == nil) {
			t.Errorf("%s: labels %q web %v", f, got, web)
		}
		onAir, known := m.OnAir()
		if !known || onAir != (labels != nil) {
			t.Errorf("%s: OnAir %v %v", f, onAir, known)
		}
	}
	for _, c := range []struct {
		tx   Transmission
		want string
	}{
		{Transmission{Band: BandAM, FrequencyKhz: 1060, CallSign: "KYW"}, "1060 AM KYW"},
		{Transmission{Band: BandFM, FrequencyMhz: 100, CallSign: "CJAD"}, "100.0 FM CJAD"},
		{Transmission{Band: BandFM, FrequencyMhz: 99.85}, "99.85 FM"},
		{Transmission{Band: BandHDFM, FrequencyMhz: 102.7, Subchannel: 2, CallSign: "WXYZ-FM"}, "102.7 HD2 WXYZ-FM"},
		{Transmission{Band: BandSW, FrequencyKhz: 9410}, "9410 kHz SW"},
		{Transmission{Band: BandDRMPlus, FrequencyMhz: 87.6}, "DRM+ 87.6 MHz"},
		{Transmission{Band: BandSatellite, Channel: "23", Provider: "SiriusXM"}, "SiriusXM 23"},
		{Transmission{Band: BandDTV, Channel: "7.3"}, "TV 7.3"},
	} {
		if got := c.tx.Label(); got != c.want {
			t.Errorf("Label() = %q, want %q", got, c.want)
		}
	}
}

func TestOnAirStreamsWin(t *testing.T) {
	m := &Manifest{
		Streams:   []Stream{{ID: "a", Carries: []string{"fm"}}},
		Broadcast: &Broadcast{Mode: ModeWebOnly, Transmissions: []Transmission{{ID: "fm", Band: BandFM, FrequencyMhz: 101.1}}},
	}
	if onAir, known := m.OnAir(); !onAir || !known {
		t.Error("a stream carrying a transmission must make the station on the air")
	}
	m = &Manifest{Streams: []Stream{{ID: "a", Carries: []string{"web"}}}}
	if _, known := m.OnAir(); known {
		t.Error("without broadcast the station-level summary is unknown")
	}
	if _, web := m.StreamCarries(&m.Streams[0]); !web {
		t.Error("carries [web] is internet-only")
	}
}

func TestContactAddressAndPlatforms(t *testing.T) {
	m, err := Parse(read(t, "../examples/manifest-full.json"))
	if err != nil {
		t.Fatal(err)
	}
	a := m.Contact.Address
	if a == nil || a.Label != "Studio" || a.Street != "100 Harbor Street\nSuite 2" || a.Country != "US" {
		t.Errorf("address: %+v", a)
	}
	if len(m.Contact.Social) != 4 || m.Contact.Social[1].Platform != "instagram" || !KnownPlatform("instagram") {
		t.Errorf("social: %+v", m.Contact.Social)
	}
	// An unknown, well-formed token is allowed for forward compatibility.
	doc := strings.Replace(string(read(t, "../examples/manifest-full.json")), `"platform": "mixcloud"`, `"platform": "newnet_2030"`, 1)
	if rep := Validate([]byte(doc), Options{}); !rep.OK() {
		t.Errorf("unknown platform token refused: %v", rep.Problems)
	}
	if KnownPlatform("newnet_2030") {
		t.Error("newnet_2030 is not a recommended token")
	}
	for _, c := range []struct {
		l    SocialLink
		want string
	}{
		{SocialLink{Label: "Fediverse", URL: "https://social.example.net/@x"}, "Fediverse"},
		{SocialLink{URL: "https://www.newnet.example/radio"}, "newnet.example"},
	} {
		if got := c.l.DisplayName(); got != c.want {
			t.Errorf("DisplayName() = %q, want %q", got, c.want)
		}
	}
}

func TestExampleGUIDWarns(t *testing.T) {
	for _, f := range []string{"manifest-minimal", "manifest-full", "manifest-dab", "manifest-web-only"} {
		rep := Validate(read(t, "../examples/"+f+".json"), Options{})
		found := false
		for _, w := range rep.Warnings() {
			found = found || (w.Rule == "example-guid" && w.Pointer == "/guid")
		}
		if !rep.OK() || !found {
			t.Errorf("%s: want an example-guid warning and no error: %v", f, rep.Problems)
		}
	}
	doc := strings.Replace(string(read(t, "../examples/manifest-minimal.json")), ExampleGUIDs[0], "1d4c7a2e-9b3f-4e6a-8c5d-2f1e0b9a8c7d", 1)
	for _, p := range Validate([]byte(doc), Options{}).Problems {
		if p.Rule == "example-guid" {
			t.Error("a fresh guid must not warn")
		}
	}
}

func TestCountries(t *testing.T) {
	if len(countries) != 249 {
		t.Fatalf("%d country codes, want 249", len(countries))
	}
	for _, c := range []string{"GB", "US", "DO", "AQ", "SS", "BQ"} {
		if !IsCountry(c) {
			t.Errorf("%s should be a country", c)
		}
	}
	for _, c := range []string{"UK", "EU", "EL", "XK", "ZZ", "gb", "AN"} {
		if IsCountry(c) {
			t.Errorf("%s should not be a country", c)
		}
	}
	var rep Report
	checkCountry(&rep, "/country", "UK")
	if len(rep.Problems) != 1 || !strings.Contains(rep.Problems[0].Message, `"GB"`) {
		t.Errorf("UK needs a hint to GB: %v", rep.Problems)
	}
	rep = Report{}
	for _, a := range []string{"us.fcc", "int.itu", "gb.ofcom"} {
		checkAuthority(&rep, "/a", a)
	}
	checkAuthority(&rep, "/b", "eu.bereg")
	if len(rep.Problems) != 1 || rep.Problems[0].Pointer != "/b" {
		t.Errorf("authorities: %v", rep.Problems)
	}
}

// TestProblemsReportedOnce guards against a rule running twice.
func TestProblemsReportedOnce(t *testing.T) {
	rep := Validate(read(t, "../testdata/invalid/manifest--carries-unknown-id.json"), Options{})
	if len(rep.Errors()) != 1 {
		t.Errorf("want exactly one error: %v", rep.Errors())
	}
}
