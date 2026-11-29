package manifest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"
	_ "time/tzdata" // IANA zone names must resolve on every platform

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Severity of a Problem.
type Severity string

const (
	// SeverityError means the document does not conform (a MUST).
	SeverityError Severity = "error"
	// SeverityWarning marks a SHOULD that the document does not follow.
	SeverityWarning Severity = "warning"
)

// Problem is one finding, located by an RFC 6901 JSON pointer.
type Problem struct {
	Pointer  string   `json:"pointer"`
	Message  string   `json:"message"`
	Rule     string   `json:"rule"` // "schema", "syntax", "size" or a semantic rule name
	Severity Severity `json:"severity"`
}

func (p Problem) String() string {
	ptr := p.Pointer
	if ptr == "" {
		ptr = "/"
	}
	return fmt.Sprintf("%s: %s [%s]", ptr, p.Message, p.Rule)
}

// Report is the outcome of a validation.
type Report struct {
	Problems []Problem
}

// OK is true when there is no error-severity problem.
func (r Report) OK() bool {
	for _, p := range r.Problems {
		if p.Severity == SeverityError {
			return false
		}
	}
	return true
}

// Errors returns the error-severity problems.
func (r Report) Errors() []Problem { return r.filter(SeverityError) }

// Warnings returns the warning-severity problems.
func (r Report) Warnings() []Problem { return r.filter(SeverityWarning) }

func (r Report) filter(s Severity) []Problem {
	var out []Problem
	for _, p := range r.Problems {
		if p.Severity == s {
			out = append(out, p)
		}
	}
	return out
}

func (r *Report) errorf(ptr, rule, f string, a ...any) {
	r.Problems = append(r.Problems, Problem{ptr, fmt.Sprintf(f, a...), rule, SeverityError})
}

func (r *Report) warnf(ptr, rule, f string, a ...any) {
	r.Problems = append(r.Problems, Problem{ptr, fmt.Sprintf(f, a...), rule, SeverityWarning})
}

// Options select the security tier checks of section 10.2.
type Options struct {
	// Tier Production (the zero value) requires https wherever the spec says
	// MUST. Development also allows http for development hosts.
	Tier Tier
}

// Validate checks a manifest document against the embedded JSON Schema and the
// rules a schema cannot express: unique stream ids, a positive split sum,
// https requirements with the development exemptions, a usable schedule and
// time zone. Semantic rules run only when the schema check passes.
func Validate(data []byte, opt Options) Report {
	var rep Report
	doc, ok := preflight(&rep, data, MaxManifestBytes)
	if !ok {
		return rep
	}
	sch, err := schemaFor(manifestSchemaURL)
	if err != nil {
		rep.errorf("", "internal", "%v", err)
		return rep
	}
	if !schemaCheck(&rep, sch, doc) {
		return rep
	}
	m, err := ParseLenient(data)
	if err != nil {
		rep.errorf("", "syntax", "%v", err)
		return rep
	}
	rep.Problems = append(rep.Problems, ValidateManifest(m, opt).Problems...)
	return rep
}

// ValidateManifest applies only the semantic rules to an already decoded
// manifest. Validate calls it after the schema passes.
func ValidateManifest(m *Manifest, opt Options) Report {
	var rep Report
	checkURL := func(ptr, raw string, mustSecure bool) {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			rep.errorf(ptr, "url", "must be an absolute http or https URL")
			return
		}
		if opt.Tier == Production && IsDevelopmentHost(u.Hostname()) {
			rep.errorf(ptr, "dev-host", "names a development host, which a production manifest must not (section 10.2)")
			return
		}
		if u.Scheme == "http" && mustSecure && !(opt.Tier == Development && IsDevelopmentHost(u.Hostname())) {
			if opt.Tier == Development {
				rep.errorf(ptr, "https", "http is allowed only for development hosts (section 10.2)")
			} else {
				rep.errorf(ptr, "https", "must use https in the production tier (section 10.2)")
			}
		}
	}
	for _, u := range m.securedURLs() {
		checkURL(u.pointer, u.value, true)
	}
	if m.Branding != nil {
		for _, f := range []struct{ n, v string }{{"logo", m.Branding.Logo}, {"icon", m.Branding.Icon}, {"banner", m.Branding.Banner}} {
			if f.v != "" {
				checkURL("/branding/"+f.n, f.v, false)
			}
		}
	}
	ids := map[string]bool{}
	defaults := 0
	for i, s := range m.Streams {
		p := fmt.Sprintf("/streams/%d", i)
		checkURL(p+"/url", s.URL, false)
		if ids[s.ID] {
			rep.errorf(p+"/id", "unique-id", "stream id %q is used more than once", s.ID)
		}
		ids[s.ID] = true
		if s.Default {
			defaults++
		}
	}
	if defaults > 1 {
		rep.warnf("/streams", "default-stream", "%d streams set default; only the first counts (section 2.4)", defaults)
	}
	vids := map[string]bool{}
	vdefaults := 0
	for i, v := range m.VideoStreams {
		if v.Default {
			vdefaults++
		}
		p := fmt.Sprintf("/videoStreams/%d", i)
		checkURL(p+"/url", v.URL, false)
		if vids[v.ID] {
			rep.errorf(p+"/id", "unique-id", "video stream id %q is used more than once", v.ID)
		}
		vids[v.ID] = true
		if v.SyncStreamID != "" && !ids[v.SyncStreamID] {
			rep.errorf(p+"/syncStreamId", "sync-stream", "no audio stream has id %q", v.SyncStreamID)
		}
	}
	if vdefaults > 1 {
		rep.warnf("/videoStreams", "default-stream", "%d video streams set default; only the first counts (sections 2.4 and 9)", vdefaults)
	}
	checkBroadcast(&rep, m)
	if m.Broadcast != nil {
		for i, t := range m.Broadcast.Transmissions {
			if t.Coverage != nil && t.Coverage.URL != "" {
				checkURL(fmt.Sprintf("/broadcast/transmissions/%d/coverage/url", i), t.Coverage.URL, false)
			}
		}
	}
	checkBroadcast(&rep, m)
	if m.Broadcast != nil {
		for i, t := range m.Broadcast.Transmissions {
			if t.Coverage != nil && t.Coverage.URL != "" {
				checkURL(fmt.Sprintf("/broadcast/transmissions/%d/coverage/url", i), t.Coverage.URL, false)
			}
		}
	}
	if m.Schedule != nil {
		if m.Schedule.JSON == "" && m.Schedule.ICal == "" {
			rep.errorf("/schedule", "schedule-source", "needs schedule.json or schedule.ical (section 6)")
		}
		checkZone(&rep, "/schedule/timeZone", m.Schedule.TimeZone)
	}
	if m.Value != nil {
		checkValue(&rep, "/value", m.Value)
	}
	if m.Contact != nil {
		if a := m.Contact.Address; a != nil && a.Street == "" && a.Locality == "" && a.Country == "" {
			rep.errorf("/contact/address", "address-empty", "needs at least one of street, locality or country (section 7)")
		}
		for i, s := range m.Contact.Social {
			checkURL(fmt.Sprintf("/contact/social/%d/url", i), s.URL, false)
		}
		if m.Contact.RequestsURL != "" {
			checkURL("/contact/requestsUrl", m.Contact.RequestsURL, false)
		}
	}
	return rep
}

// ValidateEvent checks one event document against event.schema.json, selecting
// the definition by the event's type, then the semantic rules.
func ValidateEvent(data []byte) Report {
	var rep Report
	doc, ok := preflight(&rep, data, MaxEventBytes)
	if !ok {
		return rep
	}
	obj, _ := doc.(map[string]any)
	typ, _ := obj["type"].(string)
	switch typ {
	case TypeNowPlaying, TypeShowChange, TypeLiveStart, TypeLiveEnd, TypeScheduleChange, TypeValueChange, TypeHeartbeat:
	default:
		rep.errorf("/type", "schema", "unknown event type %q", typ)
		return rep
	}
	sch, err := schemaFor(eventSchemaURL + "#/$defs/" + typ)
	if err != nil {
		rep.errorf("", "internal", "%v", err)
		return rep
	}
	if !schemaCheck(&rep, sch, doc) {
		return rep
	}
	e, err := ParseEvent(data)
	if err != nil {
		rep.errorf("", "syntax", "%v", err)
		return rep
	}
	if e.Value != nil {
		checkValue(&rep, "/value", e.Value)
	}
	return rep
}

// ValidateSchedule checks a schedule document (section 6).
func ValidateSchedule(data []byte) Report {
	var rep Report
	doc, ok := preflight(&rep, data, MaxScheduleBytes)
	if !ok {
		return rep
	}
	sch, err := schemaFor(scheduleSchemaURL)
	if err != nil {
		rep.errorf("", "internal", "%v", err)
		return rep
	}
	if !schemaCheck(&rep, sch, doc) {
		return rep
	}
	s, err := ParseSchedule(data)
	if err != nil {
		rep.errorf("", "syntax", "%v", err)
		return rep
	}
	checkZone(&rep, "/timeZone", s.TimeZone)
	for i, it := range s.Items {
		if !it.EndsAt.After(it.StartsAt) {
			rep.errorf(fmt.Sprintf("/items/%d/endsAt", i), "schedule-order", "endsAt must be after startsAt")
		}
		if i > 0 && it.StartsAt.Before(s.Items[i-1].StartsAt) {
			rep.errorf(fmt.Sprintf("/items/%d/startsAt", i), "schedule-order", "items must be listed earliest first (section 6)")
		}
	}
	return rep
}

func checkZone(rep *Report, ptr, zone string) {
	if zone == "Local" || zone == "" {
		rep.errorf(ptr, "time-zone", "%q is not an IANA zone name", zone)
		return
	}
	if _, err := time.LoadLocation(zone); err != nil {
		rep.errorf(ptr, "time-zone", "%q is not an IANA zone name", zone)
	}
}

func checkValue(rep *Report, ptr string, v *Value) {
	sum := 0
	for _, r := range v.Recipients {
		sum += r.Split
	}
	if sum <= 0 {
		rep.errorf(ptr+"/recipients", "split-sum", "the sum of split over recipients must be greater than 0 (section 8.1)")
	}
}

// preflight checks size, UTF-8 and JSON syntax, and decodes the generic document.
func preflight(rep *Report, data []byte, limit int) (any, bool) {
	if len(data) > limit {
		rep.errorf("", "size", "document is %d bytes; the limit is %d", len(data), limit)
		return nil, false
	}
	if err := checkShape(data); err != nil {
		rule := "syntax"
		rep.errorf("", rule, "%v", err)
		return nil, false
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		rep.errorf("", "syntax", "invalid JSON: %v", err)
		return nil, false
	}
	// A second value after the object is not a single document.
	dec := json.NewDecoder(bytes.NewReader(data))
	var skip json.RawMessage
	_ = dec.Decode(&skip)
	if dec.More() {
		rep.errorf("", "syntax", "%v", ErrTrailing)
		return nil, false
	}
	return doc, true
}

func schemaCheck(rep *Report, sch *jsonschema.Schema, doc any) bool {
	err := sch.Validate(doc)
	if err == nil {
		return true
	}
	var ve *jsonschema.ValidationError
	if !errors.As(err, &ve) {
		rep.errorf("", "schema", "%v", err)
		return false
	}
	seen := map[string]bool{}
	for _, u := range ve.BasicOutput().Errors {
		if u.Error == nil {
			continue
		}
		var msg string
		if b, err := json.Marshal(u.Error); err != nil || json.Unmarshal(b, &msg) != nil {
			msg = "does not match the schema"
		}
		if k := u.InstanceLocation + "\x00" + msg; !seen[k] {
			seen[k] = true
			rep.errorf(u.InstanceLocation, "schema", "%s", msg)
		}
	}
	if len(rep.Problems) == 0 {
		rep.errorf("", "schema", "%v", ve)
	}
	return false
}
