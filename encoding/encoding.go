// Package encoding implements the character encodings of the WHATWG Encoding
// Standard: finding an encoding by label, decoding bytes to text and encoding
// text to bytes, one-shot or streaming.
//
// The shape follows what Go programmers know from text-encoding packages: an
// [Encoding] value hands out a [Decoder] and an [Encoder], which convert
// whole slices and strings or wrap an [io.Reader] or [io.Writer]. Streaming
// is safe on any chunk boundary: splitting the input anywhere gives the same
// output as converting it whole.
//
// Decoding never fails. Following the standard, a byte sequence the encoding
// cannot represent becomes U+FFFD and is counted in [Result.Errors]. Encoding
// uses the standard's "html" error mode: a character the encoding cannot hold
// is written as a decimal character reference such as "&#8364;", which is what
// HTML needs.
//
// To find the encoding of an HTML document (byte order mark, transport label,
// <meta> prescan) use onehtml.SniffEncoding and look the answer up with
// [Lookup]; [FromContentType] reads a charset out of a Content-Type or <meta>
// content value on its own.
//
// The package is pure Go and reads nothing but its arguments.
package encoding

import (
	"fmt"
	"iter"

	std "recursiveai.org/go/onehtml/internal/encoding"
	"recursiveai.org/go/onehtml/internal/limit"
)

// Encoding is one of the encodings of the Encoding Standard. Values are
// comparable and cheap to copy; the zero value is UTF-8.
type Encoding struct{ id std.Encoding }

// The encodings most programs name directly. Every other encoding is reached
// through [Lookup] with any of its labels, or [All].
var (
	// UTF8 is "UTF-8".
	UTF8 = Encoding{std.Utf8}
	// UTF16LE is "UTF-16LE".
	UTF16LE = Encoding{std.Utf16le}
	// UTF16BE is "UTF-16BE".
	UTF16BE = Encoding{std.Utf16be}
	// Windows1252 is "windows-1252", the label HTML falls back to and the
	// one the labels "latin1" and "ascii" name.
	Windows1252 = Encoding{std.Windows1252}
)

// Lookup returns the encoding a label names, as the standard's "get an
// encoding" does: leading and trailing ASCII whitespace is ignored and ASCII
// case is folded. ok is false for a label no encoding has, including the
// empty label.
func Lookup(label string) (e Encoding, ok bool) {
	id, ok := std.ForLabel(label)
	if !ok {
		return Encoding{}, false
	}
	return Encoding{id}, true
}

// FromContentType returns the encoding named by the charset parameter of a
// Content-Type value, or by a <meta http-equiv="content-type"> content
// attribute, as the HTML standard's "extracting a character encoding from a
// meta element" reads it. For example "text/html; charset=Shift_JIS" gives
// Shift_JIS. ok is false when there is no charset or its label is unknown.
func FromContentType(value string) (e Encoding, ok bool) {
	id, ok := std.ExtractFromContent(value)
	if !ok {
		return Encoding{}, false
	}
	return Encoding{id}, true
}

// All yields every encoding of the standard, in the standard's own order
// (UTF-8, the legacy single-byte encodings, the multi-byte ones, then
// replacement, UTF-16BE, UTF-16LE and x-user-defined).
func All() iter.Seq[Encoding] {
	return func(yield func(Encoding) bool) {
		for id := std.Utf8; id <= std.XUserDefined; id++ {
			if !yield(Encoding{id}) {
				return
			}
		}
	}
}

// Name returns the standard name of the encoding, for example "windows-1252"
// or "Shift_JIS". It is also what [Lookup] accepts back.
func (e Encoding) Name() string { return e.id.Name() }

// String returns [Encoding.Name].
func (e Encoding) String() string { return e.id.Name() }

// ErrLimit is matched by errors.Is for every [LimitError]. It is the same
// value as onehtml.ErrLimit and css.ErrLimit.
var ErrLimit = limit.Err

// The names a [LimitError.Limit] can hold.
const (
	// LimitOffsetRuns is the size of the offset map ([WithMaxOffsetRuns]).
	LimitOffsetRuns = "offset map runs"
)

// LimitError reports that decoding would have needed more than a configured
// bound allowed. It matches [ErrLimit].
type LimitError struct {
	// Limit names the bound: [LimitOffsetRuns].
	Limit string
	// Max is the bound that was exceeded.
	Max int
}

// Error implements error.
func (e *LimitError) Error() string {
	return fmt.Sprintf("encoding: more than %d %s", e.Max, e.Limit)
}

// Is reports whether target is [ErrLimit].
func (e *LimitError) Is(target error) bool { return target == ErrLimit }

// DefaultMaxOffsetRuns is the number of offset-map runs [Encoding.Decode]
// allows unless [WithMaxOffsetRuns] says otherwise. A run is a stretch of
// text whose bytes map one-to-one onto source bytes, so only input that keeps
// changing between widths makes many.
const DefaultMaxOffsetRuns = 16 << 20

type decodeConfig struct {
	maxRuns int
	noBOM   bool
}

// DecodeOption configures [Encoding.Decode] and [Encoding.NewDecoder].
type DecodeOption func(*decodeConfig)

// WithMaxOffsetRuns bounds the offset map [Encoding.Decode] builds. Zero
// means [DefaultMaxOffsetRuns] and a negative n means no bound. When the
// bound is hit Decode returns a *[LimitError]. Streaming decoders keep no
// offset map and ignore it.
func WithMaxOffsetRuns(n int) DecodeOption {
	return func(c *decodeConfig) { c.maxRuns = n }
}

// WithBOMSniffing says whether a byte order mark is looked for. It is by
// default: the standard's "decode" runs, and a UTF-8, UTF-16BE or UTF-16LE
// byte order mark overrides the encoding and is removed. With false the
// decoder takes the encoding as given and decodes a byte order mark like any
// other bytes (U+FEFF in the Unicode encodings).
func WithBOMSniffing(on bool) DecodeOption {
	return func(c *decodeConfig) { c.noBOM = !on }
}

func newDecodeConfig(opts []DecodeOption) decodeConfig {
	var c decodeConfig
	for _, o := range opts {
		if o != nil {
			o(&c)
		}
	}
	return c
}

// Result is the outcome of [Encoding.Decode].
type Result struct {
	// Encoding is the encoding the bytes were decoded with, which a byte
	// order mark can change from the one asked for.
	Encoding Encoding
	// Text is the decoded text, always valid UTF-8.
	Text string
	// Errors counts the U+FFFD characters the decoder wrote for bytes it
	// could not decode. A U+FFFD that was in the input is not counted.
	Errors int
	// BOMLength is the number of bytes of byte order mark removed from the
	// start of the input, 0 for none.
	BOMLength int
	// Offsets maps offsets in Text to offsets in the input and back.
	Offsets *OffsetMap
}

// Decode converts b to text with the standard's "decode": a byte order mark
// overrides e and is removed (see [WithBOMSniffing]), and bytes that are not valid
// in the encoding become U+FFFD. It returns the offset map with the text, so
// a position found in the text can be pointed at in the original bytes.
// Decode returns an error only for a *[LimitError]; the result is then the
// zero [Result].
func (e Encoding) Decode(b []byte, opts ...DecodeOption) (Result, error) {
	c := newDecodeConfig(opts)
	runs := c.maxRuns
	if runs == 0 {
		runs = DefaultMaxOffsetRuns
	}
	var r std.Result
	if c.noBOM {
		r = std.DecodeRaw(e.id, b, runs)
	} else {
		r = std.DecodeFull(e.id, b, runs)
	}
	if r.Over {
		return Result{}, &LimitError{Limit: LimitOffsetRuns, Max: runs}
	}
	return Result{
		Encoding:  Encoding{r.Encoding},
		Text:      string(r.Text),
		Errors:    r.Errors,
		BOMLength: r.BOM,
		Offsets:   &OffsetMap{m: r.Map, text: len(r.Text), src: len(b)},
	}, nil
}

// Encode converts UTF-8 text to bytes in e, in the standard's "html" error
// mode: a character e cannot hold is written as a decimal character
// reference, "&#NNN;". Invalid UTF-8 in text is taken as U+FFFD. As the
// standard says, replacement and the UTF-16 encodings have no encoder of
// their own and write UTF-8. ISO-2022-JP output starts in ASCII and returns
// to it at the end.
func (e Encoding) Encode(text string) []byte {
	return std.EncodeHTML(e.id, []byte(text))
}

// OffsetMap relates offsets in decoded text to offsets in the bytes it was
// decoded from. A nil *OffsetMap is the identity map.
type OffsetMap struct {
	m         *std.OffsetMap // nil: identity
	text, src int
}

// ByteOffset returns the offset in the original bytes of the character at
// offset t of the decoded text. Inside a character whose bytes changed length
// it is where the character begins; an offset at or past the end of the text
// keeps its distance from the end of the bytes.
func (m *OffsetMap) ByteOffset(t int) int {
	if m == nil || m.m == nil {
		return t
	}
	return m.m.Source(t)
}

// TextOffset is the inverse of [OffsetMap.ByteOffset]: the offset in the
// decoded text of the character that byte offset b lies in. Bytes that
// produced no text, such as a byte order mark or an ISO-2022-JP escape
// sequence, map to the start of the character after them.
func (m *OffsetMap) TextOffset(b int) int {
	if m == nil {
		return b
	}
	if m.m == nil {
		return b
	}
	return m.m.Text(b)
}

// TextLen is the length in bytes of the decoded text.
func (m *OffsetMap) TextLen() int {
	if m == nil {
		return 0
	}
	return m.text
}

// ByteLen is the length of the original bytes.
func (m *OffsetMap) ByteLen() int {
	if m == nil {
		return 0
	}
	return m.src
}
