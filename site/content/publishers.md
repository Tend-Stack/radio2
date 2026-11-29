---
title: For publishers
description: How a station publishes a Radio 2.0 manifest and makes it discoverable.
---
# For publishers

A publisher is whoever runs a station: a broadcaster, a hobbyist, or the software that hosts the station for them. Publishing takes two steps: write the manifest, then make it easy to find.

This page is a friendly summary of the v0.2.4 draft. If it disagrees with the [specification](/specification/), the specification wins.

## 1. Write the manifest

The manifest is one JSON document. Start from an [example](/examples/) and check your file against the [schemas](/schemas/) with any JSON Schema validator. Fill in only what you want to share: fields about people, such as a studio phone number, should be left out unless you choose to publish them.

## 2. Serve it from your own domain

Serve the file over HTTPS from the same origin as your station's homepage. That is how readers can tell that the station itself, and not someone else, published it.

## 3. Make it discoverable

The draft describes three ways for a reader to find a manifest. You can use any of them, and using more than one is fine.

- **A well-known address.** Place the file at `/.well-known/radio-manifest.json` on your domain.
- **A link in your homepage.** Add a link element to the page head:

  ```html
  <link rel="alternate" type="application/radio-manifest+json" href="/.well-known/radio-manifest.json">
  ```

- **An HTTP header on your streams.** Send a `Link` header on stream responses, so a player that only has a stream URL can find the manifest:

  ```
  Link: <https://example.org/.well-known/radio-manifest.json>; rel="radio-manifest"; type="application/radio-manifest+json"
  ```

The exact names and rules are defined in the specification and may change while it is a draft.

## Keeping the station yours

Each station has a stable identifier, so players and directories can follow it when stream addresses change. The draft also describes a way to mark a manifest as locked, so directories refuse moves that the owner did not make. See the specification for the current wording.

## Software that publishes for you

If your station software can generate a manifest, you may not need to write one by hand. At the time of writing this site does not list any such software, because none is released for the draft.
