package css

import (
	"errors"
	"fmt"
)

// ErrLimit matches (with errors.Is) every error that reports input beyond a
// configured limit; the concrete error is a *[LimitError].
var ErrLimit = errors.New("css: limit exceeded")

// The outcomes of the single-item parsers ([ParseRule], [ParseDeclaration],
// [ParseValue]) other than success. They follow CSS Syntax 5.4.
var (
	// ErrEmpty means the input holds nothing but whitespace and comments.
	ErrEmpty = errors.New("css: empty input")
	// ErrInvalid means the input is not the item asked for.
	ErrInvalid = errors.New("css: invalid input")
	// ErrExtraInput means the item is followed by more input.
	ErrExtraInput = errors.New("css: extra input after the item")
)

// LimitError reports input that exceeds a limit set with [WithMaxInput] or
// [WithMaxTokens], or the default input limit. It matches [ErrLimit].
type LimitError struct {
	What  string // the limit that was hit: "input size" or "token count"
	Limit int    // its value
}

// Error implements error.
func (e *LimitError) Error() string {
	return fmt.Sprintf("css: %s exceeds the limit of %d", e.What, e.Limit)
}

// Is reports whether target is [ErrLimit].
func (e *LimitError) Is(target error) bool { return target == ErrLimit }
