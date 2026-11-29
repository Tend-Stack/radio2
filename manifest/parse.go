package manifest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

// Errors returned by the Parse functions.
var (
	ErrTooLarge   = errors.New("document exceeds the size limit")
	ErrNotUTF8    = errors.New("document is not valid UTF-8")
	ErrNotObject  = errors.New("document is not a single JSON object")
	ErrTrailing   = errors.New("unexpected data after the JSON object")
	errEmptyInput = errors.New("empty document")
)

// ParseError wraps a decoding failure.
type ParseError struct{ Err error }

func (e *ParseError) Error() string { return "radio2: " + e.Err.Error() }
func (e *ParseError) Unwrap() error { return e.Err }

// Parse decodes a manifest strictly: the document must be one UTF-8 JSON object
// of at most 256 KiB, and a member the schema does not define (outside
// "extensions") is an error, as the manifest schema forbids it (section 2.1).
// Parse does not apply the schema's value rules; call Validate for that.
// A consumer that must tolerate later minor versions uses ParseLenient.
func Parse(data []byte) (*Manifest, error) {
	var m Manifest
	if err := decode(data, MaxManifestBytes, true, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// ParseLenient is Parse for consumers: members it does not know are ignored
// ("A consumer MUST ignore members it does not know", section 2.1).
func ParseLenient(data []byte) (*Manifest, error) {
	var m Manifest
	if err := decode(data, MaxManifestBytes, false, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// ParseEvent decodes one live event strictly (at most 64 KiB, section 5.1).
func ParseEvent(data []byte) (*Event, error) {
	var e Event
	if err := decode(data, MaxEventBytes, true, &e); err != nil {
		return nil, err
	}
	return &e, nil
}

// ParseSchedule decodes a schedule document strictly.
func ParseSchedule(data []byte) (*Schedule, error) {
	var s Schedule
	if err := decode(data, MaxScheduleBytes, true, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func decode(data []byte, limit int, strict bool, v any) error {
	if len(data) > limit {
		return &ParseError{fmt.Errorf("%w (%d > %d bytes)", ErrTooLarge, len(data), limit)}
	}
	if err := checkShape(data); err != nil {
		return &ParseError{err}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if strict {
		dec.DisallowUnknownFields()
	}
	if err := dec.Decode(v); err != nil {
		return &ParseError{err}
	}
	if _, err := dec.Token(); err != io.EOF {
		return &ParseError{ErrTrailing}
	}
	return nil
}

// checkShape rejects invalid UTF-8, a UTF-8 byte order mark (RFC 8259 forbids
// one) and anything that is not a single top-level object.
func checkShape(data []byte) error {
	if !utf8.Valid(data) {
		return ErrNotUTF8
	}
	t := bytes.TrimLeft(data, " \t\r\n")
	if len(t) == 0 {
		return errEmptyInput
	}
	if t[0] != '{' {
		return ErrNotObject
	}
	return nil
}
