# Appendix: how a directory may store manifests

*Informative, not part of the standard.* A directory can keep its listings in any form. This is one layout for directories built on a static site generator or a Git-based CMS, where each station is a Markdown file with front matter, for example `content/stations/{slug}.md`. A station directory from the same authors (OndaCast) is expected to be the first reader of manifests and may use this layout.

```yaml
---
slug: "dune-fm"                  # the directory's own address for the page
guid: "3f0c9a52-7e1b-5d24-8c6a-0b9e4f2d7a13"   # from the manifest; the key
manifestUrl: "https://dune.example.com/.well-known/radio-manifest.json"
homepageOrigin: "https://dune.example.com"     # as last accepted (section 4.4)
verified: true                   # section 4.3, at lastChecked
locked: true                     # copied from the manifest
lastChecked: "2026-12-01T12:00:00Z"
etag: "\"a1b2c3\""               # for If-None-Match on the next fetch
unavailableSince: null           # first 404 or 410, for the 30-day move rule
# Copied from the manifest for listing pages; the manifest stays the source.
name: "Dune FM"
genres: ["electronic", "chill"]
country: "US"
logo: "https://dune.example.com/img/logo-512.png"
defaultStream: "https://stream.dune.example.com/live.opus"
# The directory's own fields.
featured: true
status: "active"                 # active | offline | removed
---

The directory's own description of the station, in Markdown.
```

Notes:
- `guid` is the key; `slug` may change without losing the station.
- Copied fields are refreshed from the manifest on every successful fetch; the directory's own fields are never written back to the station.
- A station without a manifest can still be listed, with only the directory's fields and a stream URL. On each check, look for a `Link` header on that stream (section 3) so the station can be picked up when it starts publishing.
