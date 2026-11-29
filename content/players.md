---
title: For players and directories
description: How a player or directory finds and reads a Radio 2.0 manifest.
---
# For players and directories

A reader is any program that wants station details: a listening app, a smart speaker, a directory, a crawler. This page summarises the v0.2.1 draft. The [specification](/specification/) is the reference.

## Find the manifest

Given what you already have, try these in order.

1. **You have a stream URL.** Request it and look for a `Link` response header with `rel="radio-manifest"`.
2. **You have a station homepage.** Look in the page head for `<link rel="alternate" type="application/radio-manifest+json">`.
3. **You have a domain.** Request `/.well-known/radio-manifest.json`.

## Read it

1. Fetch the manifest over HTTPS and parse it as JSON.
2. Validate it against the [JSON Schema files](/schemas/). Reject or flag documents that fail.
3. Check that it is served from the origin of the station's homepage, or that this origin links to it. A manifest that is not should not be trusted as the station's own.
4. Keep the station's stable identifier, so that if the manifest address changes you can follow the station instead of creating a duplicate.
5. Respect the `locked` flag if present: do not accept a move of a station that was not made by its owner.

## Live information

Manifests can point to a live event stream and a polling fallback with the same JSON shape. Events carry the air time, and each stream declares its typical delay, so a player can show a title when the listener actually hears the song. See the specification for event types and resuming.

## Old players

Plain stream URLs and ICY metadata keep working. The manifest adds information next to them; it does not replace them.

## Examples to test against

Use the [examples](/examples/) as test input. A formal conformance checklist is part of the draft and may still change.
