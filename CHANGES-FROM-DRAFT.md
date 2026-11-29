# Changes from the 1.1.0 draft

## v0.2.4-draft

- **Kosovo:** `XK` is accepted as a country code: it is user-assigned in ISO 3166-1, but it is the code in common use, and Kosovo has broadcasters.
- **Taken guids (4.1, 4.4):** publishers must create their own `guid` and never copy one; the examples' guids are listed as documentation-only and validators may warn on them (the reference validator does); a directory refusing a guid held by another station should say so plainly, with the API error code `guid_taken`; an informative note explains why random collisions are not a concern and why the guid is not a secret.
- **Real country codes (2.1):** every country code, including the country part of a regulator authority, must be an assigned ISO 3166-1 alpha-2 code; `UK` and `EU` fail, with a hint to `GB`.

## v0.2.3-draft

- **Postal address (7):** `contact.address` with `label`, `street`, `locality`, `region`, `postalCode` and `country`, opt-in like every contact member, needing at least one of street, locality or country; for display and contact only, never for ranking or verification.
- **Social platforms (7):** `contact.social[].platform`, a lower-case token with a RECOMMENDED list of 20 that stays open for new platforms, with a fallback to `label` and then the URL host; `social` now holds up to 30 links.

## v0.2.2-draft

- **Over the air (2.6):** an optional `broadcast` object with `mode` (`on_air` or `web_only`), stated explicitly so directories filter instead of inferring from absence.
- **Per-stream `carries` (2.4, 2.6):** each stream names the transmissions it is the feed of, or `["web"]`; it is the primary statement, and it wins over `mode` when they disagree. An array rather than "a string or an array", so every parser sees one shape.
- **Transmissions (2.6):** 13 bands (FM, AM, LW, SW, HD Radio on FM and AM, DAB, DAB+, DRM, DRM+, satellite, cable, TV audio), with the unit in the member name (`frequencyKhz`, `frequencyMhz`), DAB `block`, HD `subchannel`, provider `channel`, per-band ranges, and only the members each band uses.
- **Identity on the air (2.6):** a worldwide `callSign` pattern plus `licensedName` for countries without call signs; RDS `pi`/`ps`, DAB `serviceId`/`ensembleId`, `ecc`; served `area`, `coverage`; transmitter `site` optional for privacy.
- **Regulator identifiers (2.6):** `{authority, kind, id}` with an open `<country>.<regulator>` authority key such as `us.fcc` or `gb.ofcom`, on the station and on each facility; cross-checking against public records described as informative only.
- **Separate programming stays in separate manifests (2.4):** an AM and an FM with their own programming, or an HD2 with its own, are two stations, because one manifest has one set of events, one schedule and one value block.
- **Labels (2.6):** a recommended short label per band ("102.7 FM WXYZ", "DAB+ 12B", "SiriusXM 23").
- **Examples:** the full example is now an FM + HD1 + web station; new DAB+-only and internet-only examples.

## v0.2.1-draft

- **Streams of one programme (2.4):** all streams in a manifest carry the same programme in different formats or bitrates; a sister channel is a separate station. Publishers order streams by preference and consumers take the first they can play that suits their connection.
- **Sister channels (11):** listed as an open issue for the next draft.
- **Name and home:** "Radio 2.0" is the name of the standard (no longer a working name); radio2.org is live and serves the schemas at their `$id` addresses.
- **Header block of the specification as a list:** the version, status, licence and name lines ran together into one paragraph.
- **Validators strict, consumers lenient (2.1):** says outright that unknown members are an error to a validator and ignored by a consumer, for manifests, events and schedules.
- **Development-tier manifests never verified (4.3):** they may pass the origin check so publishers can test, but never count as verified.
- **Missing `syncStreamId` target (9):** an error to a validator; a consumer plays the video unsynchronised.
- **One default among video streams (9):** the stream rule of 2.4 now applies to `videoStreams` too.
- **Normalisation section added (2.5):** stored manifests carry one default stream, one default video stream and an explicit `pollInterval` of 15.
- **Discovery fallback (3):** when the HTML-linked manifest cannot be used, try the well-known address, except after a security refusal or a `guid` mismatch.
- **URL equality defined (4.2):** case-insensitive scheme and host, default ports, exact path and query, fragment ignored, compared after redirects.
- **No development hosts in production manifests (10.2):** any URL, streams included, naming one is a validation error, and consumers skip it; the development tier is defined by its addresses.
- **Stream probe order (3):** `HEAD` first, then a one-byte ranged `GET` with `Icy-Metadata: 0`, headers only; publishers send `Link` on both.
- **Schedule gaps and overlaps (6):** items must be ordered and end after they start; gaps mean nothing announced; overlaps are discouraged and the later-starting item wins.

## v0.2.0-draft

- **Version number reset to 0.2.0-draft:** nothing has been implemented against 1.1.0, and a 1.x number promised stability that did not exist.
- **Working name kept, public name open:** "Radio 2" is an existing broadcaster's brand and "Radio 2.0" is generic; a distinct name is still to be chosen.
- **JSON only (XML, YAML and TOML dropped):** four formats meant four parsers and four conformance suites for no listener benefit; an RSS embedding may come later for podcast feeds.
- **JSON Schemas added:** the data model is now machine-checkable, and every example validates.
- **Discovery added (well-known address, HTML link, HTTP `Link` header on streams):** without it a player with only a stream URL could not find the manifest, so link rot was not solved.
- **`manifestUrl`, verification and `locked` added:** anyone could publish a manifest claiming a station; ownership now rests on the homepage origin, with move rules for directories.
- **`latencyTargetMs` replaced by `typicalDelayMs`, and every item carries `startedAt`:** players can show a title when it is heard instead of seconds early.
- **`liveEvents` replaced by `events` with `sse` and `poll`:** WebSocket dropped; SSE plus polling covers every client, and both must serve the same JSON.
- **Event types defined (`now_playing`, `show_change`, `live_start`, `live_end`, `schedule_change`, `value_change`, `heartbeat`) with ids and resume:** the single `track_change` shape could not express show or live changes or reconnects.
- **No upcoming items in events:** stations often must not reveal coming songs, and a "next" field invites it.
- **`listeners` optional and only where already public:** a count a station hides must not leak through the standard.
- **`value` aligned with Podcasting 2.0 (recipient `type` `node` or `lnaddress`, `customKey`, `customValue`, `suggested`; method `lnurl` dropped):** existing value-enabled apps can pay stations unchanged.
- **`dynamic` recipient flag replaced by whole-block overrides valid until the next `now_playing`:** matches the Podcasting 2.0 item-over-channel rule and needs no partial merging.
- **Non-custodial statement added:** the publisher only lists addresses; nobody in between receives or forwards payments.
- **Contact fields made explicitly opt-in; `socials` map replaced by a `social` list of label and URL:** no personal data by default, and any network can be listed.
- **`schedule.epgUrl` replaced by `schedule.json` (with its own schema) and `schedule.ical`:** a pointer to an unspecified format was not interoperable.
- **`isDefault` renamed `default` and made optional, with a consumer rule for none or several:** follows Podcasting 2.0 `alternateEnclosure` and avoids rejecting otherwise good manifests.
- **`whep` removed from audio stream protocols; visual radio kept as optional fields with delivery rules deferred:** nothing in this version depends on video, and WHEP is still an IETF draft.
- **`resolution` and `aspectRatio` replaced by `width` and `height`; video `type` renamed `kind`:** numbers are unambiguous and `type` was overloaded.
- **Security tiers kept, with IPv6 private ranges and rules for servers fetching on others' behalf:** directories fetching manifest URLs are an SSRF target.
- **Caching kept (ETag, `max-age=300`), with 503 for temporary outages:** directories must not drop a station during a short outage.
- **Normaliser and SDK sections removed from the specification:** they described software that does not exist; reference implementations are now listed as planned.
- **Claim that ICY "breaks decoders" removed, along with "say goodbye to ICY":** ICY works for what it does; the manifest supplements it.
- **Directory frontmatter moved to an appendix:** how a directory stores stations is its own business, not part of the standard.
