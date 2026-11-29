---
title: Radio 2.0
description: Radio 2.0 is an open, publisher-hosted manifest for internet radio stations. Draft specification v0.2.0, request for comments.
---
# Radio 2.0

**An open, publisher-hosted manifest for internet radio stations.**

A station publishes one JSON file on its own domain. It says who the station is, how to hear it, what is playing, and how to reach or support it. Players and directories read that file instead of each keeping their own copy of the station.

The specification is at **v0.2.0 draft, request for comments**. It is not final, and nothing here should be read as a finished standard. radio2.org is the planned home of this site and may not be live yet.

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
