// Package manifest implements the Radio 2.0 station manifest, live events and
// schedule document (SPECIFICATION.md sections 2, 5, 6, 7, 8 and 10), including
// the over-the-air description of section 2.6.
//
// The types mirror schema/*.schema.json. Parse and ParseEvent decode strictly;
// Validate checks a document against the embedded schemas and the rules a
// schema cannot express; Normalize applies the spec's defaults.
package manifest

import (
	"net/url"
	"strings"
	"time"
)

// SpecVersion is the value of the specVersion member this package implements.
const SpecVersion = "0.2"

// Size limits from sections 2.1, 5.1 and 10.2.
const (
	MaxManifestBytes = 256 << 10
	MaxEventBytes    = 64 << 10
	MaxScheduleBytes = 256 << 10
)

// Manifest is a station manifest (section 2.2).
type Manifest struct {
	SpecVersion  string         `json:"specVersion"`
	GUID         string         `json:"guid"`
	ManifestURL  string         `json:"manifestUrl"`
	Locked       bool           `json:"locked,omitempty"`
	Name         string         `json:"name"`
	Tagline      string         `json:"tagline,omitempty"`
	Description  string         `json:"description,omitempty"`
	Homepage     string         `json:"homepage"`
	Language     string         `json:"language"`
	Country      string         `json:"country,omitempty"`
	Location     *Location      `json:"location,omitempty"`
	Genres       []string       `json:"genres,omitempty"`
	Branding     *Branding      `json:"branding,omitempty"`
	Streams      []Stream       `json:"streams"`
	Broadcast    *Broadcast     `json:"broadcast,omitempty"`
	Events       *Events        `json:"events,omitempty"`
	Schedule     *ScheduleRef   `json:"schedule,omitempty"`
	Contact      *Contact       `json:"contact,omitempty"`
	Value        *Value         `json:"value,omitempty"`
	VideoStreams []VideoStream  `json:"videoStreams,omitempty"`
	Extensions   map[string]any `json:"extensions,omitempty"`
}

// Location is the optional city and region (section 2.2).
type Location struct {
	City   string `json:"city,omitempty"`
	Region string `json:"region,omitempty"`
}

// Branding is section 2.3.
type Branding struct {
	Logo       string `json:"logo,omitempty"`
	Icon       string `json:"icon,omitempty"`
	Banner     string `json:"banner,omitempty"`
	ThemeColor string `json:"themeColor,omitempty"`
}

// Stream is an audio stream (section 2.4).
type Stream struct {
	ID             string `json:"id"`
	URL            string `json:"url"`
	MimeType       string `json:"mimeType"`
	Protocol       string `json:"protocol,omitempty"`
	Bitrate        int    `json:"bitrate,omitempty"`
	SampleRate     int    `json:"sampleRate,omitempty"`
	Channels       int    `json:"channels,omitempty"`
	TypicalDelayMs *int   `json:"typicalDelayMs,omitempty"`
	Default        bool   `json:"default,omitempty"`
	// Carries names the transmissions this stream is the feed of, or is
	// []string{CarriesWeb} for an internet-only stream; nil is unspecified
	// (section 2.6).
	Carries []string `json:"carries,omitempty"`
}

// VideoStream is a visual-radio stream (section 9).
type VideoStream struct {
	ID             string `json:"id"`
	URL            string `json:"url"`
	MimeType       string `json:"mimeType"`
	Protocol       string `json:"protocol"`
	Kind           string `json:"kind,omitempty"`
	Width          int    `json:"width,omitempty"`
	Height         int    `json:"height,omitempty"`
	FrameRate      int    `json:"frameRate,omitempty"`
	SyncStreamID   string `json:"syncStreamId,omitempty"`
	TypicalDelayMs *int   `json:"typicalDelayMs,omitempty"`
	Default        bool   `json:"default,omitempty"`
}

// Events holds the live event addresses (section 5.1). PollInterval is in
// seconds; 0 means "not given" (the default is 15, see Normalize).
type Events struct {
	SSE          string `json:"sse"`
	Poll         string `json:"poll"`
	PollInterval int    `json:"pollInterval,omitempty"`
}

// ScheduleRef is the manifest's schedule member (section 6).
type ScheduleRef struct {
	TimeZone string `json:"timeZone"`
	JSON     string `json:"json,omitempty"`
	ICal     string `json:"ical,omitempty"`
}

// Contact is section 7.
type Contact struct {
	Email       string       `json:"email,omitempty"`
	Phone       string       `json:"phone,omitempty"`
	WhatsApp    string       `json:"whatsapp,omitempty"`
	RequestsURL string       `json:"requestsUrl,omitempty"`
	Address     *Address     `json:"address,omitempty"`
	Social      []SocialLink `json:"social,omitempty"`
}

// Address is contact.address: a postal address for display and contact only,
// never for ranking or verification (section 7). Street lines are separated
// by "\n".
type Address struct {
	Label      string `json:"label,omitempty"`
	Street     string `json:"street,omitempty"`
	Locality   string `json:"locality,omitempty"`
	Region     string `json:"region,omitempty"`
	PostalCode string `json:"postalCode,omitempty"`
	Country    string `json:"country,omitempty"`
}

// SocialLink is one entry of contact.social. Platform is a token such as
// "instagram" (see Platforms); unknown tokens are allowed.
type SocialLink struct {
	Platform string `json:"platform,omitempty"`
	Label    string `json:"label,omitempty"`
	URL      string `json:"url"`
}

// Platforms are the RECOMMENDED contact.social platform tokens (section 7).
var Platforms = []string{"facebook", "instagram", "x", "threads", "tiktok", "youtube", "bluesky", "mastodon",
	"linkedin", "snapchat", "telegram", "whatsapp_channel", "discord", "twitch", "spotify", "apple_podcasts",
	"soundcloud", "mixcloud", "website", "other"}

// KnownPlatform reports whether token is one of Platforms.
func KnownPlatform(token string) bool {
	for _, p := range Platforms {
		if p == token {
			return true
		}
	}
	return false
}

// DisplayName is what a consumer shows for the link when it does not know the
// platform: the label, else the URL's host (section 7).
func (l SocialLink) DisplayName() string {
	if l.Label != "" {
		return l.Label
	}
	if u, err := url.Parse(l.URL); err == nil && u.Host != "" {
		return strings.TrimPrefix(u.Hostname(), "www.")
	}
	return l.URL
}

// Value is the listener-support block (section 8.1).
type Value struct {
	Type       string      `json:"type"`
	Method     string      `json:"method"`
	Suggested  string      `json:"suggested,omitempty"`
	Recipients []Recipient `json:"recipients"`
}

// Recipient is one payee of a Value block.
type Recipient struct {
	Name        string `json:"name,omitempty"`
	Type        string `json:"type"`
	Address     string `json:"address"`
	Split       int    `json:"split"`
	Fee         bool   `json:"fee,omitempty"`
	CustomKey   string `json:"customKey,omitempty"`
	CustomValue string `json:"customValue,omitempty"`
	Role        string `json:"role,omitempty"`
}

// Event types (section 5.2).
const (
	TypeNowPlaying     = "now_playing"
	TypeShowChange     = "show_change"
	TypeLiveStart      = "live_start"
	TypeLiveEnd        = "live_end"
	TypeScheduleChange = "schedule_change"
	TypeValueChange    = "value_change"
	TypeHeartbeat      = "heartbeat"
)

// Event is one live event (section 5). Which members are meaningful depends on
// Type; the schema rejects the rest. A nil Show or Value means JSON null (or
// absent where the member is optional).
type Event struct {
	Type      string    `json:"type"`
	ID        string    `json:"id,omitempty"`
	SentAt    time.Time `json:"sentAt"`
	Item      *Item     `json:"item,omitempty"`
	Live      *bool     `json:"live,omitempty"`
	OnAir     *bool     `json:"onAir,omitempty"`
	Show      *Show     `json:"show,omitempty"`
	Listeners *int      `json:"listeners,omitempty"`
	Value     *Value    `json:"value,omitempty"`
}

// Item is the current item of a now_playing event (section 5.3).
type Item struct {
	Kind       string    `json:"kind"`
	Title      string    `json:"title"`
	Artists    []string  `json:"artists,omitempty"`
	Album      string    `json:"album,omitempty"`
	Year       int       `json:"year,omitempty"`
	Artwork    string    `json:"artwork,omitempty"`
	ISRC       string    `json:"isrc,omitempty"`
	URL        string    `json:"url,omitempty"`
	StartedAt  time.Time `json:"startedAt"`
	DurationMs *int64    `json:"durationMs"`
}

// Show is a programme (section 5.3).
type Show struct {
	Title      string     `json:"title"`
	Presenters []string   `json:"presenters,omitempty"`
	StartsAt   *time.Time `json:"startsAt,omitempty"`
	EndsAt     *time.Time `json:"endsAt,omitempty"`
	URL        string     `json:"url,omitempty"`
}

// Schedule is the document at schedule.json (section 6).
type Schedule struct {
	TimeZone string         `json:"timeZone"`
	Items    []ScheduleItem `json:"items"`
}

// ScheduleItem is one programme of a Schedule.
type ScheduleItem struct {
	ID          string    `json:"id,omitempty"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Presenters  []string  `json:"presenters,omitempty"`
	Live        *bool     `json:"live,omitempty"`
	StartsAt    time.Time `json:"startsAt"`
	EndsAt      time.Time `json:"endsAt"`
	URL         string    `json:"url,omitempty"`
	Artwork     string    `json:"artwork,omitempty"`
}
