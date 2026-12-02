package encoding

import (
	"bytes"
	"testing"
)

func lookup(t *testing.T, label string) Encoding {
	t.Helper()
	e, ok := ForLabel(label)
	if !ok {
		t.Fatalf("no encoding for %q", label)
	}
	return e
}

func TestDecodeFullCountsOnlyDecoderErrors(t *testing.T) {
	for _, c := range []struct {
		label string
		in    []byte
		text  string
		errs  int
	}{
		{"utf-8", []byte("a\xff\xef\xbf\xbd"), "a\uFFFD\uFFFD", 1}, // a real U+FFFD is not an error
		{"windows-1253", []byte{0xAA, 'a'}, "\uFFFDa", 1},          // 0xAA is undefined
		{"gb18030", []byte{0x81, 0x30, 0x81}, "\uFFFD", 1},         // cut inside a four-byte sequence: one error
		{"gb18030", []byte{0x81, 0x30, 'a'}, "\uFFFD0a", 1},        // a byte that does not fit is read again
		{"iso-2022-jp", []byte("A\x1b$"), "A\uFFFD$", 1},           // EOF inside an escape rereads the byte after ESC
		{"iso-2022-jp", []byte("\x1b(I\x31\x32"), "\uFF71\uFF72", 0},
		{"replacement", []byte("x"), "\uFFFD", 1},
	} {
		r := DecodeFull(lookup(t, c.label), c.in, -1)
		if string(r.Text) != c.text || r.Errors != c.errs {
			t.Errorf("%s % x: %q (%d errors), want %q (%d)", c.label, c.in, r.Text, r.Errors, c.text, c.errs)
		}
	}
	if r := DecodeFull(Windows1252, []byte("\xef\xbb\xbfa"), -1); r.Encoding != Utf8 || r.BOM != 3 || string(r.Text) != "a" {
		t.Errorf("BOM: %+v", r)
	}
}

func TestEncodeHTML(t *testing.T) {
	for _, c := range []struct {
		label, text, want string
	}{
		{"windows-1252", "a\u0100\u20ac", "a&#256;\x80"},
		{"windows-1252", "\U0001F600", "&#128512;"},
		{"x-user-defined", "\uF780\u00e9", "\x80&#233;"},
		{"shift_jis", "\u00a5\u203e\uff71\u2212", "\\~\xb1\x81\x7c"},
		{"euc-jp", "\u00a5\uff71\u02d8", "\\\x8e\xb1&#728;"},
		{"big5", "\u5341\uac00", "\xa4\x51&#44032;"},
		{"gbk", "\u20ac\u0080\ue81e", "\x80&#128;\xfe\x59"},
		{"gb18030", "\u0080\ue7c7\ue5e5", "\x81\x30\x81\x30\x81\x35\xf4\x37&#58853;"},
		{"iso-2022-jp", "A\u4e9c\u00a5b", "A\x1b$B0!\x1b(J\\b\x1b(B"},
		{"iso-2022-jp", "\u4e9c\U0001F600\u4e9c", "\x1b$B0!\x1b(B&#128512;\x1b$B0!\x1b(B"},
		{"utf-16le", "\u00e9", "\xc3\xa9"},
	} {
		if got := EncodeHTML(lookup(t, c.label), []byte(c.text)); !bytes.Equal(got, []byte(c.want)) {
			t.Errorf("%s %q: % q, want % q", c.label, c.text, got, c.want)
		}
	}
}

func TestDecodeLimitStopsGrowth(t *testing.T) {
	in := bytes.Repeat([]byte("a\xe9"), 1000)
	if _, _, over := DecodeLimit(Windows1252, in, 10); !over {
		t.Error("alternating widths within 10 runs")
	}
	if _, _, over := DecodeLimit(Windows1252, in, -1); over {
		t.Error("unlimited")
	}
}

func FuzzDecodeEncode(f *testing.F) {
	f.Add([]byte("a\xe9\x81\x30\x81\x30\x1b$B0!"), uint8(0))
	f.Fuzz(func(t *testing.T, in []byte, which uint8) {
		e := Encoding(int(which)%int(XUserDefined) + 1)
		r := DecodeFull(e, in, 1<<20)
		if r.Over {
			return
		}
		if r.Errors < 0 || r.BOM > len(in) {
			t.Fatalf("result %+v", r)
		}
		for i := 0; i < len(r.Text); i++ {
			if s := r.Map.Source(i); s < r.BOM || s > len(in) {
				t.Fatalf("offset %d maps to %d", i, s)
			}
		}
		// Whatever the decoder produced can be encoded without panicking.
		_ = EncodeHTML(e, r.Text)
	})
}
