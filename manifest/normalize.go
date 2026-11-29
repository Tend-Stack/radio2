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

// Normalize applies the spec's normalisation rules in place:
//   - exactly one default stream (section 2.4): with none, the first stream is
//     the default; with several, the first keeps the flag and the others lose it;
//   - events.pollInterval defaults to 15 seconds (section 5.1);
//   - the security tier is determined (section 10.2).
func Normalize(m *Manifest) Info {
	var info Info
	first := -1
	for i := range m.Streams {
		if !m.Streams[i].Default {
			continue
		}
		if first < 0 {
			first = i
			continue
		}
		m.Streams[i].Default = false
		info.Changes = append(info.Changes, "stream "+m.Streams[i].ID+": default flag ignored, an earlier stream is the default")
	}
	if first < 0 && len(m.Streams) > 0 {
		m.Streams[0].Default = true
		first = 0
		info.Changes = append(info.Changes, "stream "+m.Streams[0].ID+": no default declared, first stream used")
	}
	if first >= 0 {
		info.DefaultStream = m.Streams[first].ID
	}
	if m.Events != nil && m.Events.PollInterval == 0 {
		m.Events.PollInterval = DefaultPollInterval
		info.Changes = append(info.Changes, "events.pollInterval defaulted to 15")
	}
	info.Tier = m.Tier()
	return info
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
