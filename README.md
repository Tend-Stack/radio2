<p align="center">
  <a href="https://radio2.org">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="site/internal/site/assets/brand/mark/radio2-mark-color-dark.svg">
      <img src="site/internal/site/assets/brand/mark/radio2-mark-color.svg" alt="Radio 2.0" width="112" height="112">
    </picture>
  </a>
</p>

<p align="center">
  <a href="https://github.com/Tend-Stack/radio2/actions/workflows/ci.yml"><img src="https://github.com/Tend-Stack/radio2/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://pkg.go.dev/github.com/Tend-Stack/radio2"><img src="https://pkg.go.dev/badge/github.com/Tend-Stack/radio2.svg" alt="Go Reference"></a>
  <a href="https://scorecard.dev/viewer/?uri=github.com/Tend-Stack/radio2"><img src="https://api.securityscorecards.dev/projects/github.com/Tend-Stack/radio2/badge" alt="OpenSSF Scorecard"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT"></a>
  <a href="https://github.com/Tend-Stack/radio2/releases"><img src="https://img.shields.io/github/v/release/Tend-Stack/radio2?include_prereleases" alt="Latest release"></a>
</p>

# Radio 2.0 station manifest (working draft 0.2)

Radio 2.0 lives at [radio2.org](https://radio2.org).

**A small open standard for live internet radio that fixes a big problem.**

Every radio app and directory keeps its own copy of every station, and plenty of those copies are wrong. When a station moves its stream, its listings break one at a time, and it has to ask each app to fix them. Meanwhile "now playing" is still a single line of text.

Radio 2.0 flips that around. A station publishes a single JSON **manifest** on its own website that tells players and directories:

- Who the station is and how to tune in
- Where to find live "now playing" events and schedules
- How to reach the studio and support the station

Players discover the manifest from a stream URL or homepage, verify that it belongs to the station, and follow it by a permanent `guid` even when stream hosts, ports or formats change. One copy, and the station owns it.

It sits alongside existing infrastructure: ICY metadata and Icecast or SHOUTcast streams keep working unchanged, while the manifest adds identity, richer metadata, timing and discovery.

## Read it on the site

The website renders everything in this repository with a table of contents, linked headings and highlighted examples, and adds guides that are not in the repository files.

| If you want to | Start here |
| --- | --- |
| Get the idea in two minutes | [Home](https://radio2.org/#the-quick-idea), then the [FAQ](https://radio2.org/faq/) |
| Publish a manifest for your station | [Guide for publishers](https://radio2.org/publishers/): [write it](https://radio2.org/publishers/#1-write-the-manifest), [serve it](https://radio2.org/publishers/#2-serve-it-from-your-own-domain), [make it discoverable](https://radio2.org/publishers/#3-make-it-discoverable) |
| Build one without writing JSON by hand | [Create a manifest](https://radio2.org/create/) (runs the reference validator in your browser) |
| Read manifests in a player or directory | [Guide for players](https://radio2.org/players/): [find it](https://radio2.org/players/#find-the-manifest), [read it](https://radio2.org/players/#read-it), [live information](https://radio2.org/players/#live-information) |
| Read the full standard | [Specification](https://radio2.org/specification/) and its [conformance checklist](https://radio2.org/specification/#12-conformance-checklist) |
| Look up a schema or an example | [Schemas](https://radio2.org/schemas/), [examples](https://radio2.org/examples/) |
| See what changed between drafts | [Changes](https://radio2.org/changes/) |
| Help shape the draft | [Contributing](https://radio2.org/contributing/#ways-to-help) |

## What is here

| Path | What it is | On the site |
| --- | --- | --- |
| [`SPECIFICATION.md`](SPECIFICATION.md) | The specification, version 0.2.4-draft. | [Specification](https://radio2.org/specification/) |
| [`schema/`](schema/) | JSON Schemas (2020-12) for the manifest, live events and the schedule document. | [Schemas](https://radio2.org/schemas/) |
| [`examples/`](examples/) | Manifests (minimal; FM + HD + web; DAB+ only; internet only), a schedule and one file per event type. All validate against the schemas; their guids are for documentation only. | [Examples](https://radio2.org/examples/) |
| [`appendix/directory-storage.md`](appendix/directory-storage.md) | One way a directory may store the manifests it reads (not part of the standard). | [Directory storage](https://radio2.org/appendix/directory-storage/) |
| [`CHANGES-FROM-DRAFT.md`](CHANGES-FROM-DRAFT.md) | What changed from the earlier 1.1.0 draft, and why. | [Changes](https://radio2.org/changes/) |
| [`site/`](site/) | Source of the website at https://radio2.org, built from this repository. | [radio2.org](https://radio2.org) |
| [`CONTRIBUTING.md`](CONTRIBUTING.md), [`LICENSE`](LICENSE) | How to propose changes; MIT licence. | [Contributing](https://radio2.org/contributing/) |
| [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md), [`SECURITY.md`](SECURITY.md), [`SUPPORT.md`](SUPPORT.md) | Community rules, how to report a vulnerability, where to ask questions. | |

## Reference implementation

A Go library and command line tool live at the root of this repository (module `github.com/Tend-Stack/radio2`, pure Go, no cgo). There are no SDKs in other languages yet.

| Package | What it does |
| --- | --- |
| [`manifest`](manifest/) | Types for the manifest, events and schedule; strict `Parse`, `ParseEvent`, `ParseSchedule` (and `ParseLenient` for consumers that must ignore unknown members); `Validate*` against the embedded JSON Schemas plus rules a schema cannot express (unique stream ids, split sums, https and the development-host exemptions, schedule order, time zones); `Normalize` (one default stream, defaults, security tier). |
| [`discover`](discover/) | Finds a manifest from a homepage (HTML link, then the well-known address) or a stream URL (HTTP `Link` header, never reading the stream body; `icy-url` as a fallback), applies the section 4 verification rule, and enforces the section 10.2 limits (10 s, 256 KiB, 5 redirects, no downgrade to `http`, development addresses refused unless configured). |
| [`cmd/radio2`](cmd/radio2/) | `radio2 validate <file\|url>` and `radio2 discover <homepage-or-stream-url>`. Exit codes: 0 pass, 1 fail, 2 usage or network error. |
| [`schema`](schema/) | The JSON Schemas, embedded with `go:embed`. |

### Install

```sh
go install github.com/Tend-Stack/radio2/cmd/radio2@latest
radio2 version
# radio2 v0.2.4-draft (spec 0.2)
```

Or download a prebuilt binary for Linux, macOS or Windows from [Releases](https://github.com/Tend-Stack/radio2/releases). Each release lists `SHA256SUMS` and carries build provenance; verify an archive with `gh attestation verify <archive> --repo Tend-Stack/radio2`.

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

- **One format:** JSON, with a published schema ([section 2](https://radio2.org/specification/#2-the-manifest), [schemas](https://radio2.org/schemas/)).
- **Discovery:** `/.well-known/radio-manifest.json`, an HTML `<link rel="alternate" type="application/radio-manifest+json">`, and a `Link: <...>; rel="radio-manifest"` header on stream responses, so a player that only has a stream URL can find the station ([section 3](https://radio2.org/specification/#3-discovery)).
- **Ownership:** a manifest counts only when the station's homepage origin serves or links it; `locked` stops directories from moving a station automatically ([section 4](https://radio2.org/specification/#4-identity-ownership-and-moves)).
- **Live events:** Server-Sent Events with typed events (`now_playing`, `show_change`, `live_start`, `live_end`, `schedule_change`, `value_change`), ids for resume, a heartbeat, a poll fallback with the same JSON, and air times so players show a title when the listener hears it ([section 5](https://radio2.org/specification/#5-live-events)).
- **Support:** a `value` block in the shape of Podcasting 2.0 `<podcast:value>`, paid wallet to wallet. Nobody in between holds money ([section 8](https://radio2.org/specification/#8-listener-support-value-for-value)).
- **Visual radio:** optional fields only in this version ([section 9](https://radio2.org/specification/#9-visual-radio-optional-delivery-deferred)).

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

This is a working draft. Nothing is stable, and nothing here has been registered with IANA yet (see [section 11](https://radio2.org/specification/#11-open-issues-for-this-draft) of the specification).

- **Community:** questions and ideas go to [Discussions](https://github.com/Tend-Stack/radio2/discussions); the [wiki](https://github.com/Tend-Stack/radio2/wiki) lists implementations.
- **Home:** [radio2.org](https://radio2.org) hosts the specification, and the schemas at their `$id` addresses (`https://radio2.org/schema/v0.2/`).
- **Reference implementation:** the Go library and `radio2` command line tool described above are in this repository; each specification draft is published as a [release](https://github.com/Tend-Stack/radio2/releases) with prebuilt binaries; there are no SDKs in other languages yet. Publisher support in TendCast (radio automation software by TEND STACK LLC) and reader support in a station directory are planned.

## Licence

MIT. See [LICENSE](LICENSE).
