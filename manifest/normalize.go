package manifest

// DefaultPollInterval is the events.pollInterval default (section 5.1), seconds.
const DefaultPollInterval = 15

// Info reports what Normalize decided.
type Info struct {
	// Tier is the security tier the manifest's addresses fall in.
	Tier Tier
	// DefaultStream is the id of the stream a player opens first.
	DefaultStream string
	// Changes describes each adjustment made, for display.
	Changes []string
}

// Normalize applies the spec's normalisation rules in place (section 2.5):
//   - exactly one default stream (section 2.4): with none, the first stream is
//     the default; with several, the first keeps the flag and the others lose it;
//   - the same rule among the video streams (section 9);
//   - events.pollInterval defaults to 15 seconds (section 5.1);
//   - the security tier is determined (section 10.2).
func Normalize(m *Manifest) Info {
	var info Info
	ids := make([]string, len(m.Streams))
	flags := make([]*bool, len(m.Streams))
	for i := range m.Streams {
		ids[i], flags[i] = m.Streams[i].ID, &m.Streams[i].Default
	}
	if first := oneDefault("stream", ids, flags, &info); first >= 0 {
		info.DefaultStream = m.Streams[first].ID
	}
	ids = make([]string, len(m.VideoStreams))
	flags = make([]*bool, len(m.VideoStreams))
	for i := range m.VideoStreams {
		ids[i], flags[i] = m.VideoStreams[i].ID, &m.VideoStreams[i].Default
	}
	oneDefault("video stream", ids, flags, &info)
	if m.Events != nil && m.Events.PollInterval == 0 {
		m.Events.PollInterval = DefaultPollInterval
		info.Changes = append(info.Changes, "events.pollInterval defaulted to 15")
	}
	info.Tier = m.Tier()
	return info
}

// oneDefault leaves exactly one of flags set: the first set one, or the first
// when none is. It returns that index, or -1 for an empty list.
func oneDefault(what string, ids []string, flags []*bool, info *Info) int {
	first := -1
	for i, f := range flags {
		if !*f {
			continue
		}
		if first < 0 {
			first = i
			continue
		}
		*f = false
		info.Changes = append(info.Changes, what+" "+ids[i]+": default flag ignored, an earlier "+what+" is the default")
	}
	if first < 0 && len(flags) > 0 {
		*flags[0] = true
		first = 0
		info.Changes = append(info.Changes, what+" "+ids[0]+": no default declared, first "+what+" used")
	}
	return first
}

// DefaultStream returns the stream a player opens first without changing m.
func (m *Manifest) DefaultStream() *Stream {
	for i := range m.Streams {
		if m.Streams[i].Default {
			return &m.Streams[i]
		}
	}
	if len(m.Streams) > 0 {
		return &m.Streams[0]
	}
	return nil
}
