package cssdump

import (
	"fmt"
	"strconv"
	"unicode/utf8"

	"recursiveai.org/go/onehtml/internal/encoding"
)

// EncodingName answers the Encoding Standard's "get an encoding" for a label:
// the encoding's name, or false for a label no encoding has.
func EncodingName(label string) (string, bool) {
	e, ok := encoding.ForLabel(label)
	if !ok {
		return "", false
	}
	return e.Name(), true
}

// DecodeResult is the outcome of [DecodeBytes].
type DecodeResult struct {
	// Encoding is the encoding finally used (a byte order mark can change it).
	Encoding string
	// Text is the decoded text.
	Text string
	// Errors counts the U+FFFD characters the decoder made for undecodable bytes.
	Errors int
	// BOMLength is the number of bytes of byte order mark removed.
	BOMLength int
	// ByteOffsets, when asked for, has an entry for each UTF-16 code unit of
	// Text plus one: the offset in the input of the bytes it came from, the
	// last entry being the input length.
	ByteOffsets []int
}

// DecodeBytes decodes input the way the Encoding Standard's "decode" does.
func DecodeBytes(label string, input []byte, offsets bool) (DecodeResult, error) {
	e, ok := encoding.ForLabel(label)
	if !ok {
		return DecodeResult{}, fmt.Errorf("unknown encoding label %q", label)
	}
	r := encoding.DecodeFull(e, input, -1)
	out := DecodeResult{Encoding: r.Encoding.Name(), Errors: r.Errors, BOMLength: r.BOM}
	// Newlines are normalised as the HTML input stream does: CR LF and a
	// lone CR become LF, and the LF stands for the whole pair in the offsets.
	text := make([]byte, 0, len(r.Text))
	for i := 0; i < len(r.Text); {
		c, n := utf8.DecodeRune(r.Text[i:])
		src := r.Map.Source(i)
		if c == '\r' {
			c = '\n'
			if i+1 < len(r.Text) && r.Text[i+1] == '\n' {
				n = 2
			}
		}
		text = utf8.AppendRune(text, c)
		if offsets {
			out.ByteOffsets = append(out.ByteOffsets, src)
			if c >= 0x10000 {
				out.ByteOffsets = append(out.ByteOffsets, src)
			}
		}
		i += n
	}
	out.Text = string(text)
	if offsets {
		out.ByteOffsets = append(out.ByteOffsets, len(input))
	}
	return out, nil
}

// EncodeText encodes UTF-8 text in the encoding the label names, in the
// standard's "html" error mode: a character the encoding cannot hold becomes
// a decimal character reference.
func EncodeText(label string, text []byte) ([]byte, error) {
	e, ok := encoding.ForLabel(label)
	if !ok {
		return nil, fmt.Errorf("unknown encoding label %q", label)
	}
	return encoding.EncodeHTML(e, text), nil
}

var _ = strconv.Itoa
