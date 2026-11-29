// Package schema embeds the Radio 2.0 JSON Schemas so that Go programs can
// validate documents without reading files at run time.
package schema

import _ "embed"

// Manifest is schema/manifest.schema.json.
//
//go:embed manifest.schema.json
var Manifest []byte

// Event is schema/event.schema.json.
//
//go:embed event.schema.json
var Event []byte

// Schedule is schema/schedule.schema.json.
//
//go:embed schedule.schema.json
var Schedule []byte
