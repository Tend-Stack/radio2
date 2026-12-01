---
title: Radio 2.0
description: A small open standard for live internet radio that fixes a big problem. Stations publish one file; every app reads it. Draft v0.2.4, request for comments.
---
# Radio 2.0

**A small open standard for live internet radio that fixes a big problem.**

Every radio app and directory keeps its own copy of every station, and plenty of those copies are wrong. When a station moves its stream, its listings break one at a time, and it has to ask each app to fix them. Meanwhile "now playing" is still a single line of text.

Radio 2.0 flips that around. A station publishes a single JSON manifest on its own website that tells players and directories:

- Who the station is and how to tune in
- Where to find live "now playing" events and schedules
- How to reach the studio and support the station

Players discover the manifest from a stream URL or homepage, verify that it belongs to the station, and follow it by a permanent `guid` even when stream hosts, ports or formats change. One copy, and the station owns it.

It sits alongside existing infrastructure: ICY metadata and Icecast or SHOUTcast streams keep working unchanged, while the manifest adds identity, richer metadata, timing and discovery.

The specification is at **v0.2.4 draft, request for comments**. It is not final, and nothing here should be read as a finished standard.

## The quick idea

1. The station owns a manifest, one JSON document served from its own domain.
2. A player or directory finds it from a stream URL, the station's homepage, or a well-known address, and follows the station's stable identifier if streams move.
3. Live details such as the current track and show are described in the same format, so every listener app can show them the same way.

## Why

Internet radio today depends on stream URLs, plain-text metadata and directory records that each service maintains separately. When a station changes host, port or format, links break and every directory has to be fixed by hand. Rich information (artwork, shows, hosts, schedules, ways to support the station) has no common place to live.

Radio 2.0 puts the station in charge of that information and gives readers one documented way to find and read it.

## Where to go next

- [Read the specification](/specification/)
- [For publishers](/publishers/): how a station publishes a manifest
- [For players and directories](/players/): how to find and read one
- [Schemas](/schemas/) and [examples](/examples/)
- [What changed from the earlier draft](/changes/)
- [Contributing](/contributing/): comments and corrections are the point of a request for comments
- [FAQ](/faq/)
