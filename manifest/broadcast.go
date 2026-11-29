package manifest

import (
	"fmt"
	"strconv"
	"strings"
)

// Broadcast modes (section 2.6).
const (
	ModeOnAir   = "on_air"
	ModeWebOnly = "web_only"
)

// CarriesWeb is the value of Stream.Carries for an internet-only stream.
const CarriesWeb = "web"

// Bands (section 2.6). BandAM is medium wave.
const (
	BandFM        = "fm"
	BandAM        = "am"
	BandLW        = "lw"
	BandSW        = "sw"
	BandHDFM      = "hd_fm"
	BandHDAM      = "hd_am"
	BandDAB       = "dab"
	BandDABPlus   = "dab_plus"
	BandDRM       = "drm"
	BandDRMPlus   = "drm_plus"
	BandSatellite = "satellite"
	BandCable     = "cable"
	BandDTV       = "dtv"
)

// Broadcast says whether and how the station is on the air (section 2.6).
type Broadcast struct {
	Mode          string         `json:"mode"`
	Transmissions []Transmission `json:"transmissions,omitempty"`
	RegulatorIDs  []RegulatorID  `json:"regulatorIds,omitempty"`
}

// Transmission is one over-the-air (or satellite, cable or TV) service.
type Transmission struct {
	ID           string        `json:"id"`
	Band         string        `json:"band"`
	FrequencyKhz int           `json:"frequencyKhz,omitempty"`
	FrequencyMhz float64       `json:"frequencyMhz,omitempty"`
	Subchannel   int           `json:"subchannel,omitempty"`
	Block        string        `json:"block,omitempty"`
	Channel      string        `json:"channel,omitempty"`
	Provider     string        `json:"provider,omitempty"`
	CallSign     string        `json:"callSign,omitempty"`
	LicensedName string        `json:"licensedName,omitempty"`
	ECC          string        `json:"ecc,omitempty"`
	RDS          *RDS          `json:"rds,omitempty"`
	ServiceID    string        `json:"serviceId,omitempty"`
	EnsembleID   string        `json:"ensembleId,omitempty"`
	Area         *ServedArea   `json:"area,omitempty"`
	Coverage     *Coverage     `json:"coverage,omitempty"`
	Site         *Site         `json:"site,omitempty"`
	RegulatorIDs []RegulatorID `json:"regulatorIds,omitempty"`
}

// RDS is the FM Radio Data System (RBDS in North America) identity.
type RDS struct {
	PI string `json:"pi,omitempty"`
	PS string `json:"ps,omitempty"`
}

// ServedArea is the place a transmission serves.
type ServedArea struct {
	City    string `json:"city,omitempty"`
	Region  string `json:"region,omitempty"`
	Country string `json:"country,omitempty"`
}

// Coverage describes reach in words or by a link to a map.
type Coverage struct {
	Note string `json:"note,omitempty"`
	URL  string `json:"url,omitempty"`
}

// Site is a transmitter location; always optional.
type Site struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// RegulatorID is an identifier issued by a broadcasting authority. Authority
// is "<country>.<authority>", for example "us.fcc" or "gb.ofcom".
type RegulatorID struct {
	Authority string `json:"authority"`
	Kind      string `json:"kind,omitempty"`
	ID        string `json:"id"`
}

// bandRule is what a band requires and allows.
type bandRule struct {
	khz, mhz             [2]float64 // allowed frequency range; zero when not used
	sub, block, channel  bool       // required members
	rds, dab, ecc, provd bool       // allowed members
}

var bandRules = map[string]bandRule{
	BandFM:        {mhz: [2]float64{64, 108}, rds: true, ecc: true},
	BandAM:        {khz: [2]float64{520, 1710}},
	BandLW:        {khz: [2]float64{148, 284}},
	BandSW:        {khz: [2]float64{2300, 26100}},
	BandHDFM:      {mhz: [2]float64{87.5, 108}, sub: true},
	BandHDAM:      {khz: [2]float64{520, 1710}, sub: true},
	BandDAB:       {block: true, dab: true, ecc: true},
	BandDABPlus:   {block: true, dab: true, ecc: true},
	BandDRM:       {khz: [2]float64{148, 30000}},
	BandDRMPlus:   {mhz: [2]float64{47, 230}},
	BandSatellite: {channel: true, provd: true},
	BandCable:     {channel: true, provd: true},
	BandDTV:       {channel: true, provd: true},
}

// checkBroadcast applies the rules of section 2.6 that the schema cannot.
func checkBroadcast(rep *Report, m *Manifest) {
	ids := map[string]bool{}
	if b := m.Broadcast; b != nil {
		switch {
		case b.Mode == ModeOnAir && len(b.Transmissions) == 0:
			rep.errorf("/broadcast/transmissions", "broadcast-mode", "on_air needs at least one transmission (section 2.6)")
		case b.Mode == ModeWebOnly && len(b.Transmissions) > 0:
			rep.errorf("/broadcast/transmissions", "broadcast-mode", "web_only must not list transmissions (section 2.6)")
		}
		for i, t := range b.Transmissions {
			p := fmt.Sprintf("/broadcast/transmissions/%d", i)
			if t.ID == CarriesWeb {
				rep.errorf(p+"/id", "unique-id", "%q is reserved for internet-only streams", CarriesWeb)
			} else if ids[t.ID] {
				rep.errorf(p+"/id", "unique-id", "transmission id %q is used more than once", t.ID)
			}
			ids[t.ID] = true
			checkTransmission(rep, p, t)
		}
	}
	for i, s := range m.Streams {
		if s.Carries == nil {
			continue
		}
		p := fmt.Sprintf("/streams/%d/carries", i)
		web := false
		for _, c := range s.Carries {
			if c == CarriesWeb {
				web = true
			}
		}
		if web && len(s.Carries) > 1 {
			rep.errorf(p, "carries", "%q must be the only value (section 2.6)", CarriesWeb)
			continue
		}
		if web {
			continue
		}
		for j, c := range s.Carries {
			if !ids[c] {
				rep.errorf(fmt.Sprintf("%s/%d", p, j), "carries", "no transmission has id %q", c)
			}
		}
	}
}

func checkTransmission(rep *Report, p string, t Transmission) {
	r, ok := bandRules[t.Band]
	if !ok {
		return // the schema reports an unknown band
	}
	freq := func(name string, have bool, v float64, rng [2]float64, unit string) {
		switch {
		case rng[1] == 0 && have:
			rep.errorf(p+"/"+name, "band-fields", "%s is not used on band %s", name, t.Band)
		case rng[1] != 0 && !have:
			rep.errorf(p, "band-fields", "band %s needs %s", t.Band, name)
		case rng[1] != 0 && (v < rng[0] || v > rng[1]):
			rep.errorf(p+"/"+name, "frequency-range", "%s %s is outside %s to %s %s for band %s", name,
				num(v), num(rng[0]), num(rng[1]), unit, t.Band)
		}
	}
	freq("frequencyKhz", t.FrequencyKhz != 0, float64(t.FrequencyKhz), r.khz, "kHz")
	freq("frequencyMhz", t.FrequencyMhz != 0, t.FrequencyMhz, r.mhz, "MHz")
	need := func(name string, required, have bool) {
		if required && !have {
			rep.errorf(p, "band-fields", "band %s needs %s", t.Band, name)
		}
		if !required && have {
			rep.errorf(p+"/"+name, "band-fields", "%s is not used on band %s", name, t.Band)
		}
	}
	need("subchannel", r.sub, t.Subchannel != 0)
	need("block", r.block, t.Block != "")
	need("channel", r.channel, t.Channel != "")
	allow := func(name string, allowed, have bool) {
		if !allowed && have {
			rep.errorf(p+"/"+name, "band-fields", "%s is not used on band %s", name, t.Band)
		}
	}
	allow("provider", r.provd, t.Provider != "")
	allow("rds", r.rds, t.RDS != nil)
	allow("serviceId", r.dab, t.ServiceID != "")
	allow("ensembleId", r.dab, t.EnsembleID != "")
	allow("ecc", r.ecc, t.ECC != "")
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// Label is the short text a directory shows for a transmission (section 2.6),
// for example "102.7 FM WXYZ", "102.7 HD2 WXYZ", "DAB+ 11B Harbourside Radio"
// or "SiriusXM 23".
func (t Transmission) Label() string {
	var parts []string
	mhz := func() string {
		s := num(t.FrequencyMhz)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}
	khz := strconv.Itoa(t.FrequencyKhz)
	sub := "HD" + strconv.Itoa(t.Subchannel)
	switch t.Band {
	case BandFM:
		parts = append(parts, mhz(), "FM")
	case BandAM:
		parts = append(parts, khz, "AM")
	case BandLW:
		parts = append(parts, khz, "kHz LW")
	case BandSW:
		parts = append(parts, khz, "kHz SW")
	case BandHDFM:
		parts = append(parts, mhz(), sub)
	case BandHDAM:
		parts = append(parts, khz, sub)
	case BandDAB:
		parts = append(parts, "DAB", t.Block)
	case BandDABPlus:
		parts = append(parts, "DAB+", t.Block)
	case BandDRM:
		parts = append(parts, "DRM", khz, "kHz")
	case BandDRMPlus:
		parts = append(parts, "DRM+", mhz(), "MHz")
	case BandSatellite, BandCable, BandDTV:
		name := t.Provider
		if name == "" {
			name = map[string]string{BandSatellite: "Satellite", BandCable: "Cable", BandDTV: "TV"}[t.Band]
		}
		parts = append(parts, name, t.Channel)
	}
	switch {
	case t.CallSign != "":
		parts = append(parts, t.CallSign)
	case t.LicensedName != "":
		parts = append(parts, t.LicensedName)
	}
	return strings.Join(parts, " ")
}

// Transmission returns the transmission with id, or nil.
func (m *Manifest) Transmission(id string) *Transmission {
	if m.Broadcast == nil {
		return nil
	}
	for i := range m.Broadcast.Transmissions {
		if m.Broadcast.Transmissions[i].ID == id {
			return &m.Broadcast.Transmissions[i]
		}
	}
	return nil
}

// StreamCarries reports what stream s carries: the transmissions it is the
// feed of, or web true for an internet-only stream. Both empty means
// unspecified. Ids that name no transmission are skipped, as a consumer does.
func (m *Manifest) StreamCarries(s *Stream) (txs []*Transmission, web bool) {
	if len(s.Carries) == 1 && s.Carries[0] == CarriesWeb {
		return nil, true
	}
	for _, id := range s.Carries {
		if id == CarriesWeb {
			return nil, false // "web" mixed with ids: unspecified
		}
		if t := m.Transmission(id); t != nil {
			txs = append(txs, t)
		}
	}
	return txs, false
}

// OnAir derives the station-level summary of section 2.6. known is false when
// the manifest says nothing. The streams win over broadcast.mode: a stream
// that carries a listed transmission makes the station on the air.
func (m *Manifest) OnAir() (onAir, known bool) {
	for i := range m.Streams {
		if txs, _ := m.StreamCarries(&m.Streams[i]); len(txs) > 0 {
			return true, true
		}
	}
	if m.Broadcast == nil {
		return false, false
	}
	switch m.Broadcast.Mode {
	case ModeOnAir:
		return len(m.Broadcast.Transmissions) > 0, true
	case ModeWebOnly:
		return false, true
	}
	return false, false
}
