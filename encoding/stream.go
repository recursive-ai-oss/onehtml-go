package encoding

import (
	"io"

	std "recursiveai.org/go/onehtml/internal/encoding"
)

// A Decoder converts bytes in one encoding to UTF-8 text. It holds only
// configuration, so one Decoder may be used by many goroutines; the state of
// a stream lives in the [io.Reader] or [io.WriteCloser] it makes.
//
// Decoding never fails: undecodable bytes become U+FFFD. Use
// [Encoding.Decode] when the count of such bytes or the offset map matters.
// ISO-2022-JP, whose meaning depends on escape sequences that can sit
// anywhere, is decoded when the stream ends rather than as it goes.
type Decoder struct {
	id  std.Encoding
	cfg decodeConfig
}

// NewDecoder returns a decoder for e. It runs the standard's "decode"
// unless [WithBOMSniffing] is false.
func (e Encoding) NewDecoder(opts ...DecodeOption) *Decoder {
	return &Decoder{id: e.id, cfg: newDecodeConfig(opts)}
}

// Bytes decodes b to UTF-8 and returns the text.
func (d *Decoder) Bytes(b []byte) []byte {
	s := d.state()
	return s.push(nil, b, true)
}

// String decodes s, taken as bytes, and returns the text.
func (d *Decoder) String(s string) string { return string(d.Bytes([]byte(s))) }

// Reader returns a reader of the text r's bytes decode to. Bytes may arrive
// in any pieces; a character split between two reads is joined, and the
// output is the same as for one read of everything. The underlying error, if
// any, is returned after all the text before it.
func (d *Decoder) Reader(r io.Reader) io.Reader {
	return newConvReader(r, d.state().push)
}

// Writer returns a writer that decodes the bytes written to it and writes the
// text to w. Close finishes the stream, writing whatever an incomplete
// ending decodes to; it does not close w. A Writer is not safe for
// concurrent use.
func (d *Decoder) Writer(w io.Writer) io.WriteCloser {
	return &convWriter{w: w, push: d.state().push}
}

func (d *Decoder) state() *decState {
	return &decState{id: d.id, sniff: !d.cfg.noBOM, started: d.cfg.noBOM}
}

// decState decodes a stream chunk by chunk. Bytes that might be the start of
// a longer sequence wait in pend; everything before them is decoded at once,
// and because decoding restarts from the same state after any complete
// sequence, the pieces join into exactly what one pass would give.
type decState struct {
	id      std.Encoding
	sniff   bool // a byte order mark is still to be looked for
	started bool
	repl    bool // the replacement decoder has written its one error
	pend    []byte
}

func (s *decState) push(dst, src []byte, eof bool) []byte {
	data := src
	if len(s.pend) > 0 {
		s.pend = append(s.pend, src...)
		data = s.pend
	}
	if !s.started {
		// A byte order mark may be cut by the chunk; wait for the rest of it.
		if !eof && len(data) < 3 && bomPrefix(data) {
			s.hold(data)
			return dst
		}
		if e, n := std.BOM(data); n > 0 {
			s.id, data = e, data[n:]
		}
		s.started = true
	}
	if s.id == std.Replacement {
		if len(data) > 0 && !s.repl {
			s.repl = true
			dst = append(dst, "\uFFFD"...)
		}
		s.hold(nil)
		return dst
	}
	cut := len(data)
	if !eof {
		cut = decodeCut(s.id, data)
	}
	if cut > 0 {
		dst = append(dst, std.DecodeRaw(s.id, data[:cut], -1).Text...)
	}
	s.hold(data[cut:])
	return dst
}

// hold keeps b, which may alias pend, as the pending bytes.
func (s *decState) hold(b []byte) {
	s.pend = append(s.pend[:0], b...)
}

func bomPrefix(b []byte) bool {
	switch len(b) {
	case 0:
		return true
	case 1:
		return b[0] == 0xEF || b[0] == 0xFE || b[0] == 0xFF
	case 2:
		return b[0] == 0xEF && b[1] == 0xBB
	}
	return false
}

// decodeCut returns how much of b can be decoded now: the length up to the
// start of a sequence that more bytes could still change. The rules mirror
// the decoders' own, byte for byte, because a cut anywhere else would split a
// sequence the decoder reads as one.
func decodeCut(id std.Encoding, b []byte) int {
	switch id {
	case std.Utf8:
		return len(b) - incompleteUTF8Tail(b)
	case std.Utf16le, std.Utf16be:
		n := len(b) &^ 1
		if n >= 2 {
			hi := b[n-2] // the high byte of the last unit
			if id == std.Utf16le {
				hi = b[n-1]
			}
			if hi >= 0xD8 && hi <= 0xDB { // a high surrogate waits for its pair
				n -= 2
			}
		}
		return n
	case std.Iso2022Jp:
		return 0
	case std.Gbk, std.Gb18030, std.Big5, std.EucKr, std.EucJp, std.ShiftJis:
		return multiByteCut(id, b)
	}
	return len(b) // single-byte encodings: every byte stands alone
}

// multiByteCut walks b as the legacy multi-byte decoders do and stops at the
// first sequence that runs past the end. A second byte that fails the
// decoder's check is read again as the start of something new when it is
// ASCII, and the walk steps over it either way: an ASCII byte is its own
// sequence, so both reads agree on where the next one starts.
func multiByteCut(id std.Encoding, b []byte) int {
	i := 0
	for i < len(b) {
		c := b[i]
		if c < 0x80 {
			i++
			continue
		}
		n := 1
		switch id {
		case std.Gbk, std.Gb18030:
			if c >= 0x81 && c <= 0xFE {
				n = 2
				if i+1 < len(b) && b[i+1] >= 0x30 && b[i+1] <= 0x39 {
					// Four-byte form; a third or fourth byte that does not fit
					// leaves the first two as their own sequence.
					if i+2 >= len(b) {
						return i
					}
					if b[i+2] >= 0x81 && b[i+2] <= 0xFE {
						if i+3 >= len(b) {
							return i
						}
						if b[i+3] >= 0x30 && b[i+3] <= 0x39 {
							n = 4
						}
					}
				}
			}
		case std.Big5, std.EucKr:
			if c >= 0x81 && c <= 0xFE {
				n = 2
			}
		case std.EucJp:
			switch {
			case c == 0x8E:
				n = 2
			case c == 0x8F:
				n = 2
				if i+1 < len(b) && b[i+1] >= 0xA1 && b[i+1] <= 0xFE {
					n = 3
				}
			case c >= 0xA1 && c <= 0xFE:
				n = 2
			}
		case std.ShiftJis:
			if (c >= 0x81 && c <= 0x9F) || (c >= 0xE0 && c <= 0xFC) {
				n = 2
			}
		}
		if i+n > len(b) {
			return i
		}
		i += n
	}
	return len(b)
}

// incompleteUTF8Tail returns how many bytes at the end of b start a UTF-8
// sequence that is not finished yet (0 to 3). Only a lead byte followed by
// continuation bytes counts, so an ending that is invalid anyway is decoded
// at once.
func incompleteUTF8Tail(b []byte) int {
	for k := 1; k <= 3 && k <= len(b); k++ {
		c := b[len(b)-k]
		if c&0xC0 == 0x80 {
			continue // a continuation byte: its lead is further back
		}
		n := 0
		switch {
		case c >= 0xC2 && c <= 0xDF:
			n = 2
		case c >= 0xE0 && c <= 0xEF:
			n = 3
		case c >= 0xF0 && c <= 0xF4:
			n = 4
		}
		if n > k {
			return k
		}
		return 0
	}
	return 0
}

// An Encoder converts UTF-8 text to bytes in one encoding, in the standard's
// "html" error mode (see [Encoding.Encode]). It holds no state, so one
// Encoder may be used by many goroutines; stream state lives in the reader or
// writer it makes.
//
// Text may arrive in any pieces, even with a character cut in two. ISO-2022-JP
// output, whose escape sequences depend on what came before, is produced when
// the stream ends rather than as it goes.
type Encoder struct{ id std.Encoding }

// NewEncoder returns an encoder for e.
func (e Encoding) NewEncoder() *Encoder { return &Encoder{id: e.id} }

// Bytes encodes the UTF-8 text b.
func (en *Encoder) Bytes(b []byte) []byte { return std.EncodeHTML(en.id, b) }

// String encodes the UTF-8 text s and returns the bytes as a string.
func (en *Encoder) String(s string) string { return string(std.EncodeHTML(en.id, []byte(s))) }

// Reader returns a reader of the bytes the text read from r encodes to. The
// underlying error, if any, is returned after everything before it.
func (en *Encoder) Reader(r io.Reader) io.Reader {
	return newConvReader(r, (&encState{id: en.id}).push)
}

// Writer returns a writer that encodes the text written to it and writes the
// bytes to w. Close finishes the stream (an incomplete UTF-8 ending is
// written as U+FFFD, and ISO-2022-JP output returns to ASCII); it does not
// close w. A Writer is not safe for concurrent use.
func (en *Encoder) Writer(w io.Writer) io.WriteCloser {
	return &convWriter{w: w, push: (&encState{id: en.id}).push}
}

type encState struct {
	id   std.Encoding
	pend []byte
}

func (s *encState) push(dst, src []byte, eof bool) []byte {
	data := src
	if len(s.pend) > 0 {
		s.pend = append(s.pend, src...)
		data = s.pend
	}
	cut := len(data)
	switch {
	case eof:
	case s.id == std.Iso2022Jp:
		cut = 0
	default:
		cut -= incompleteUTF8Tail(data)
	}
	if cut > 0 {
		dst = append(dst, std.EncodeHTML(s.id, data[:cut])...)
	}
	s.pend = append(s.pend[:0], data[cut:]...)
	return dst
}

// pushFunc converts one chunk of a stream, appending the result to dst. eof
// marks the last call.
type pushFunc func(dst, src []byte, eof bool) []byte

type convReader struct {
	r    io.Reader
	push pushFunc
	in   []byte
	out  []byte // converted bytes not yet returned
	off  int
	err  error // the error that ended r; sticky
}

func newConvReader(r io.Reader, push pushFunc) *convReader {
	return &convReader{r: r, push: push, in: make([]byte, 4096)}
}

func (c *convReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for c.off == len(c.out) {
		if c.err != nil {
			return 0, c.err
		}
		c.out, c.off = c.out[:0], 0
		n, err := c.r.Read(c.in)
		if err != nil {
			c.err = err
		}
		c.out = c.push(c.out, c.in[:n], err == io.EOF)
	}
	n := copy(p, c.out[c.off:])
	c.off += n
	return n, nil
}

type convWriter struct {
	w      io.Writer
	push   pushFunc
	out    []byte
	err    error // sticky: a failed write leaves the stream unusable
	closed bool
}

func (c *convWriter) Write(p []byte) (int, error) {
	if c.err != nil {
		return 0, c.err
	}
	if c.closed {
		return 0, io.ErrClosedPipe
	}
	c.out = c.push(c.out[:0], p, false)
	if err := c.flush(); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (c *convWriter) Close() error {
	if c.err != nil {
		return c.err
	}
	if c.closed {
		return nil
	}
	c.closed = true
	c.out = c.push(c.out[:0], nil, true)
	return c.flush()
}

func (c *convWriter) flush() error {
	if len(c.out) == 0 {
		return nil
	}
	if _, err := c.w.Write(c.out); err != nil {
		c.err = err
		return err
	}
	return nil
}
