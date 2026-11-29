# Radio 2.0 station manifest (working draft 0.2)

Radio 2.0 lives at [radio2.org](https://radio2.org).

Radio 2.0 is a small open standard for live internet radio. A station publishes one JSON file, the **manifest**, that says who it is, how to hear it, where its live "now playing" events and schedule are, how to reach the studio and how listeners can support it. Players and directories find the manifest from a stream URL or a homepage, check that the station publishes it, and keep following the station by a permanent `guid` when its stream hosts, ports or formats change.

It sits next to what radio already uses. ICY metadata and Icecast or SHOUTcast streams keep working unchanged; the manifest adds identity, richer metadata, timing and discovery.

## What is here

| Path | What it is |
| --- | --- |
| [`SPECIFICATION.md`](SPECIFICATION.md) | The specification, version 0.2.4-draft. |
| [`schema/`](schema/) | JSON Schemas (2020-12) for the manifest, live events and the schedule document. |
| [`examples/`](examples/) | Manifests (minimal; FM + HD + web; DAB+ only; internet only), a schedule and one file per event type. All validate against the schemas; their guids are for documentation only. |
| [`appendix/directory-storage.md`](appendix/directory-storage.md) | One way a directory may store the manifests it reads (not part of the standard). |
| [`CHANGES-FROM-DRAFT.md`](CHANGES-FROM-DRAFT.md) | What changed from the earlier 1.1.0 draft, and why. |
| [`site/`](site/) | Source of the website at https://radio2.org, built from this repository. |
| [`CONTRIBUTING.md`](CONTRIBUTING.md), [`LICENSE`](LICENSE) | How to propose changes; MIT licence. |

## Reference implementation

A Go library and command line tool live at the root of this repository (module `github.com/Tend-Stack/radio2`, pure Go, no cgo). There are no SDKs in other languages yet.

| Package | What it does |
| --- | --- |
| [`manifest`](manifest/) | Types for the manifest, events and schedule; strict `Parse`, `ParseEvent`, `ParseSchedule` (and `ParseLenient` for consumers that must ignore unknown members); `Validate*` against the embedded JSON Schemas plus rules a schema cannot express (unique stream ids, split sums, https and the development-host exemptions, schedule order, time zones); `Normalize` (one default stream, defaults, security tier). |
| [`discover`](discover/) | Finds a manifest from a homepage (HTML link, then the well-known address) or a stream URL (HTTP `Link` header, never reading the stream body; `icy-url` as a fallback), applies the section 4 verification rule, and enforces the section 10.2 limits (10 s, 256 KiB, 5 redirects, no downgrade to `http`, development addresses refused unless configured). |
| [`cmd/radio2`](cmd/radio2/) | `radio2 validate <file\|url>` and `radio2 discover <homepage-or-stream-url>`. Exit codes: 0 pass, 1 fail, 2 usage or network error. |
| [`schema`](schema/) | The JSON Schemas, embedded with `go:embed`. |

Conformance: all examples must pass and every file in [`testdata/invalid/`](testdata/invalid/) must fail for the reason in its name; discovery is tested against local `httptest` servers. Run `go test -race ./...`.

```go
rep := manifest.Validate(data, manifest.Options{})
if !rep.OK() {
	for _, p := range rep.Errors() {
		fmt.Println(p) // "/streams/1/id: stream id "main" is used more than once [unique-id]"
	}
}
res, err := discover.New(discover.Config{}).Discover(ctx, "https://radio.example.org/")
// res.ManifestURL, res.Verified
```

## In one minute

- **One format:** JSON, with a published schema.
- **Discovery:** `/.well-known/radio-manifest.json`, an HTML `<link rel="alternate" type="application/radio-manifest+json">`, and a `Link: <...>; rel="radio-manifest"` header on stream responses, so a player that only has a stream URL can find the station.
- **Ownership:** a manifest counts only when the station's homepage origin serves or links it; `locked` stops directories from moving a station automatically.
- **Live events:** Server-Sent Events with typed events (`now_playing`, `show_change`, `live_start`, `live_end`, `schedule_change`, `value_change`), ids for resume, a heartbeat, a poll fallback with the same JSON, and air times so players show a title when the listener hears it.
- **Support:** a `value` block in the shape of Podcasting 2.0 `<podcast:value>`, paid wallet to wallet. Nobody in between holds money.
- **Visual radio:** optional fields only in this version.

## How it relates to Podcasting 2.0 `liveItem`

| | `podcast:liveItem` | Radio 2.0 manifest |
| --- | --- | --- |
| Unit | A live episode inside a podcast RSS feed, with `pending`, `live` or `ended` status | A station that is on continuously |
| Format | RSS/XML | JSON |
| What is playing | Not covered | Typed live events with air times |
| Finding it | Through the feed | From a stream URL or homepage |
| Support | `podcast:value` | The same model in JSON, plus live overrides until the next item |

The two work together: a station that also publishes a podcast feed can announce special broadcasts there with `liveItem`, and its manifest describes the station itself.

## Status

This is a working draft. Nothing is stable, and nothing here has been registered with IANA yet (see section 11 of the specification).

- **Home:** [radio2.org](https://radio2.org) hosts the specification, and the schemas at their `$id` addresses (`https://radio2.org/schema/v0.2/`).
- **Reference implementations are planned, not published.** There is no SDK, package or library for this standard yet. A Go library and validator are planned, as is publisher support in TendCast (radio automation software by TEND STACK LLC) and reader support in a station directory.

## Licence

MIT. See [LICENSE](LICENSE).
