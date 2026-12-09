// Package amino implements strict, depth-bounded decoding and reference
// extraction for Gno Amino JSON responses (vm/qpkg_json, vm/qobject_json,
// vm/qtype_json).
//
// It enforces explicit @type discriminator handling, rejects malformed payloads
// and trailing JSON, validates base64 numeric/data fields, and never silently
// omits unknown types or values.
package amino

import (
	"errors"
	"fmt"
)

// ErrorKind classifies Amino decoding failures.
type ErrorKind string

const (
	KindMalformedJSON   ErrorKind = "malformed_json"
	KindTrailingData    ErrorKind = "trailing_data"
	KindNullRoot        ErrorKind = "null_root"
	KindMissingField    ErrorKind = "missing_field"
	KindInvalidField    ErrorKind = "invalid_field"
	KindMissingType     ErrorKind = "missing_discriminator"
	KindUnknownType     ErrorKind = "unknown_type"
	KindInvalidBase64   ErrorKind = "invalid_base64"
	KindInvalidObjectID ErrorKind = "invalid_object_id"
	KindDepthExceeded   ErrorKind = "depth_exceeded"
	KindLengthMismatch  ErrorKind = "length_mismatch"
)

var (
	ErrMalformedJSON   = errors.New("malformed Amino JSON")
	ErrUnknownType     = errors.New("unknown Amino @type discriminator")
	ErrDepthExceeded   = errors.New("Amino recursion depth exceeded")
	ErrInvalidObjectID = errors.New("invalid Gno ObjectID")
)

// DecodeError is a structured error returned by Amino decoders.
type DecodeError struct {
	Kind          ErrorKind
	Path          string
	Discriminator string
	Message       string
	Err           error
}

func (e *DecodeError) Error() string {
	loc := e.Path
	if loc == "" {
		loc = "$"
	}
	if e.Discriminator != "" {
		return fmt.Sprintf("amino decode error (%s) at %s [%s]: %s", e.Kind, loc, e.Discriminator, e.Message)
	}
	return fmt.Sprintf("amino decode error (%s) at %s: %s", e.Kind, loc, e.Message)
}

func (e *DecodeError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	switch e.Kind {
	case KindMalformedJSON, KindTrailingData, KindNullRoot:
		return ErrMalformedJSON
	case KindUnknownType:
		return ErrUnknownType
	case KindDepthExceeded:
		return ErrDepthExceeded
	case KindInvalidObjectID:
		return ErrInvalidObjectID
	default:
		return nil
	}
}
