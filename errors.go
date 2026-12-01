package onehtml

import (
	"errors"
	"fmt"
)

// ParseError is a parse error the standard defines. Parse errors never stop
// parsing: the parser recovers as the standard says and records them.
type ParseError struct {
	// Code is the standard's name of the error, for example
	// "unexpected-null-character". Tree construction errors, which the
	// standard does not name individually, use the codes "unexpected-token",
	// "unexpected-start-tag", "unexpected-end-tag", "unexpected-eof",
	// "unexpected-character", "foster-parenting" and "misnested-tag".
	Code string
	// Offset is the byte offset in [Document.Source] of the character being
	// read when the error was detected, or the end of input.
	Offset int
	// TextOffset is the same position as an offset in [Document.Text].
	TextOffset int
}

// String returns the error code and the byte offset, for example
// "unexpected-null-character at byte 12".
func (e ParseError) String() string { return fmt.Sprintf("%s at byte %d", e.Code, e.Offset) }

// Error implements error, so a parse error can be reported as one.
func (e ParseError) Error() string { return e.String() }

// ErrLimit is matched by [errors.Is] for every [LimitError].
var ErrLimit = errors.New("onehtml: limit exceeded")

// LimitError reports that the input exceeded one of the [Limits]. No
// document is returned.
type LimitError struct {
	// Limit names the limit: "input size", "depth", "attributes" or "nodes".
	Limit string
	// Max is the value that was exceeded.
	Max int
}

// Error describes the limit that was exceeded.
func (e *LimitError) Error() string {
	return fmt.Sprintf("onehtml: %s limit of %d exceeded", e.Limit, e.Max)
}

// Is reports a match with [ErrLimit].
func (e *LimitError) Is(target error) bool { return target == ErrLimit }

// InternalError reports a bug in this package: the parser panicked. Input,
// however hostile, must never cause it; if you see one, please report the
// input that did.
type InternalError struct {
	// Value is the value the parser panicked with.
	Value any
}

// Error describes the panic value.
func (e *InternalError) Error() string { return fmt.Sprintf("onehtml: internal error: %v", e.Value) }
