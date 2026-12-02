package encoding_test

import (
	"bytes"
	"errors"
	"io"
	"math/rand"
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf8"

	"recursiveai.org/go/onehtml/encoding"
)

// splitDecode runs the bytes through a decoding reader that hands them over in
// the given pieces.
func splitDecode(e encoding.Encoding, b []byte, cuts []int, opts ...encoding.DecodeOption) []byte {
	var out bytes.Buffer
	w := e.NewDecoder(opts...).Writer(&out)
	prev := 0
	for _, c := range cuts {
		w.Write(b[prev:c])
		prev = c
	}
	w.Write(b[prev:])
	w.Close()
	return out.Bytes()
}

func randomCuts(rng *rand.Rand, n int) []int {
	var cuts []int
	for p := 0; p < n; {
		p += rng.Intn(4)
		if p > n {
			break
		}
		cuts = append(cuts, p)
	}
	return cuts
}

// sample builds input that exercises every encoding: valid text through its
// encoder, plus raw random bytes biased towards lead and trail bytes.
var sampleRunes = []rune("aé€日本語한글ｱ\U0001F600 \n¥‾−\x1b")

func sample(rng *rand.Rand, e encoding.Encoding) []byte {
	var b []byte
	if rng.Intn(2) == 0 {
		var sb strings.Builder
		for i := 0; i < 20; i++ {
			sb.WriteRune(sampleRunes[rng.Intn(len(sampleRunes))])
		}
		b = e.Encode(sb.String())
	}
	for i, n := 0, rng.Intn(24); i < n; i++ {
		switch rng.Intn(3) {
		case 0:
			b = append(b, byte(rng.Intn(0x80)))
		case 1:
			b = append(b, byte(0x80+rng.Intn(0x80)))
		default:
			b = append(b, "\x8e\x8f\x30\x39\xd8\xdc\x1b"[rng.Intn(7)])
		}
	}
	return b
}

func TestSplitDecodeEqualsWhole(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for e := range encoding.All() {
		for i := 0; i < 400; i++ {
			b := sample(rng, e)
			whole, err := e.Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			cuts := randomCuts(rng, len(b))
			if got := splitDecode(e, b, cuts); string(got) != whole.Text {
				t.Fatalf("%s % x cuts %v: split %q, whole %q", e, b, cuts, got, whole.Text)
			}
			if got := e.NewDecoder().Bytes(b); string(got) != whole.Text {
				t.Fatalf("%s % x: Bytes %q, Decode %q", e, b, got, whole.Text)
			}
			// With a byte order mark in front, the stream must see it too.
			bm := append([]byte("\xef\xbb\xbf"), b...)
			wb, _ := e.Decode(bm)
			if got := splitDecode(e, bm, randomCuts(rng, len(bm))); string(got) != wb.Text {
				t.Fatalf("%s BOM % x: split %q, whole %q", e, bm, got, wb.Text)
			}
			// WithBOMSniffing(false) agrees with itself and keeps U+FEFF in UTF-8.
			wi, _ := e.Decode(bm, encoding.WithBOMSniffing(false))
			if got := splitDecode(e, bm, randomCuts(rng, len(bm)), encoding.WithBOMSniffing(false)); string(got) != wi.Text {
				t.Fatalf("%s WithBOMSniffing(false) % x: split %q, whole %q", e, bm, got, wi.Text)
			}
		}
	}
}

func TestSplitEncodeEqualsWhole(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	for e := range encoding.All() {
		for i := 0; i < 200; i++ {
			var sb strings.Builder
			for j, n := 0, rng.Intn(12); j < n; j++ {
				sb.WriteRune(sampleRunes[rng.Intn(len(sampleRunes))])
			}
			text := []byte(sb.String())
			if rng.Intn(4) == 0 {
				text = append(text, "\xe2\x82"...) // an unfinished sequence at the end
			}
			want := e.Encode(string(text))
			var out bytes.Buffer
			w := e.NewEncoder().Writer(&out)
			prev := 0
			for _, c := range randomCuts(rng, len(text)) {
				w.Write(text[prev:c])
				prev = c
			}
			w.Write(text[prev:])
			w.Close()
			if !bytes.Equal(out.Bytes(), want) {
				t.Fatalf("%s %q: split % x, whole % x", e, text, out.Bytes(), want)
			}
			r, _ := io.ReadAll(iotest.OneByteReader(e.NewEncoder().Reader(bytes.NewReader(text))))
			if !bytes.Equal(r, want) {
				t.Fatalf("%s %q: reader % x, whole % x", e, text, r, want)
			}
		}
	}
}

func FuzzDecodeSplit(f *testing.F) {
	f.Add([]byte("a\x81\x30\x81\x30"), uint8(0), uint8(3))
	f.Add([]byte("\xef\xbb\xbf\xe2\x82\xac"), uint8(0), uint8(2))
	f.Add([]byte("\x1b$B\x30\x21\x1b(B"), uint8(33), uint8(4))
	f.Add([]byte("\xd8\x00\xdc\x00"), uint8(37), uint8(2))
	f.Fuzz(func(t *testing.T, b []byte, enc, step uint8) {
		var e encoding.Encoding
		i := 0
		for c := range encoding.All() {
			if i == int(enc)%40 {
				e = c
			}
			i++
		}
		whole, err := e.Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		if !utf8.ValidString(whole.Text) {
			t.Fatalf("decoded text is not UTF-8: %q", whole.Text)
		}
		var cuts []int
		for p := int(step%7) + 1; p < len(b); p += int(step%7) + 1 {
			cuts = append(cuts, p)
		}
		if got := splitDecode(e, b, cuts); string(got) != whole.Text {
			t.Fatalf("%s % x step %d: split %q, whole %q", e, b, step, got, whole.Text)
		}
		enc2 := e.Encode(whole.Text)
		again, _ := e.Decode(enc2, encoding.WithBOMSniffing(false))
		_ = again
	})
}

func TestLookup(t *testing.T) {
	for _, c := range []struct{ label, name string }{
		{"utf8", "UTF-8"}, {" LATIN1\n", "windows-1252"}, {"sjis", "Shift_JIS"},
		{"x-user-defined", "x-user-defined"}, {"unicodefffe", "UTF-16BE"},
	} {
		e, ok := encoding.Lookup(c.label)
		if !ok || e.Name() != c.name {
			t.Errorf("Lookup(%q) = %v, %v; want %s", c.label, e, ok, c.name)
		}
		if back, ok := encoding.Lookup(e.Name()); !ok || back != e {
			t.Errorf("name %q does not look up to itself", e.Name())
		}
	}
	for _, l := range []string{"", "  ", "utf-9", "utf-8\x00"} {
		if _, ok := encoding.Lookup(l); ok {
			t.Errorf("Lookup(%q) found an encoding", l)
		}
	}
	n := 0
	for e := range encoding.All() {
		if _, ok := encoding.Lookup(e.Name()); !ok {
			t.Errorf("%s has no label of its own name", e)
		}
		n++
	}
	if n != 40 {
		t.Errorf("All yields %d encodings, want 40", n)
	}
	if e, ok := encoding.FromContentType("text/html; charset=\"EUC-JP\""); !ok || e.Name() != "EUC-JP" {
		t.Errorf("FromContentType: %v %v", e, ok)
	}
	if _, ok := encoding.FromContentType("text/html"); ok {
		t.Error("FromContentType found a charset in none")
	}
}

func TestDecodeDetails(t *testing.T) {
	r, err := encoding.Windows1252.Decode([]byte("\xef\xbb\xbfa\xffb"))
	if err != nil || r.Encoding != encoding.UTF8 || r.BOMLength != 3 || r.Text != "a\uFFFDb" || r.Errors != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	r, _ = encoding.Windows1252.Decode([]byte("\xef\xbb\xbfa"), encoding.WithBOMSniffing(false))
	if r.Encoding != encoding.Windows1252 || r.BOMLength != 0 || r.Text != "ï»¿a" {
		t.Fatalf("WithBOMSniffing(false): %+v", r)
	}
	// Offsets: "é€" in UTF-8 after a BOM.
	in := []byte("\xef\xbb\xbfx\xc3\xa9\xe2\x82\xacy")
	r, _ = encoding.UTF8.Decode(in)
	m := r.Offsets
	if m.TextLen() != len(r.Text) || m.ByteLen() != len(in) {
		t.Fatalf("lengths %d %d", m.TextLen(), m.ByteLen())
	}
	for ti := 0; ti <= len(r.Text); ti++ {
		bi := m.ByteOffset(ti)
		if back := m.TextOffset(bi); utf8.RuneStart(r.Text[min(ti, len(r.Text)-1)]) && back != ti {
			t.Errorf("text %d -> byte %d -> text %d", ti, bi, back)
		}
	}
	if m.TextOffset(0) != 0 || m.TextOffset(3) != 0 || m.TextOffset(4) != 1 || m.TextOffset(5) != 2 || m.TextOffset(len(in)) != len(r.Text) {
		t.Errorf("TextOffset wrong: %d %d %d %d %d", m.TextOffset(0), m.TextOffset(3), m.TextOffset(4), m.TextOffset(5), m.TextOffset(len(in)))
	}
	// A plain slice is its own map.
	r, _ = encoding.UTF8.Decode([]byte("abc"))
	if r.Offsets.ByteOffset(2) != 2 || r.Offsets.TextOffset(2) != 2 {
		t.Error("identity map")
	}
	var nilMap *encoding.OffsetMap
	if nilMap.ByteOffset(3) != 3 || nilMap.TextOffset(3) != 3 {
		t.Error("nil map is not the identity")
	}
	// ISO-2022-JP escapes produce no text.
	in = []byte("a\x1b$B\x30\x21\x1b(Bz")
	r, _ = mustLookup(t, "iso-2022-jp").Decode(in)
	if r.Text != "a亜z" || r.Offsets.TextOffset(1) != 1 || r.Offsets.TextOffset(4) != 1 || r.Offsets.TextOffset(len(in)-1) != len("a亜") {
		t.Errorf("iso-2022-jp %q: %d %d %d", r.Text, r.Offsets.TextOffset(1), r.Offsets.TextOffset(4), r.Offsets.TextOffset(len(in)-1))
	}
}

func mustLookup(t *testing.T, l string) encoding.Encoding {
	e, ok := encoding.Lookup(l)
	if !ok {
		t.Fatal(l)
	}
	return e
}

func TestOffsetMapAgreesWithInverse(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	for e := range encoding.All() {
		for i := 0; i < 100; i++ {
			b := sample(rng, e)
			r, _ := e.Decode(b)
			m := r.Offsets
			prev := -1
			for ti := 0; ti < len(r.Text); ti++ {
				if !utf8.RuneStart(r.Text[ti]) {
					continue
				}
				bi := m.ByteOffset(ti)
				if bi < prev {
					t.Fatalf("%s % x: byte offsets go backwards", e, b)
				}
				prev = bi
				if bi < 0 || bi > len(b) {
					t.Fatalf("%s % x: byte offset %d out of range", e, b, bi)
				}
				// Characters that share source bytes (a pair from one Big5 sequence,
				// an error that rereads a byte) may share one answer.
				if back := m.TextOffset(bi); m.ByteOffset(back) != bi {
					t.Fatalf("%s % x: text %d -> byte %d -> text %d", e, b, ti, bi, back)
				}
			}
		}
	}
}

func TestEncode(t *testing.T) {
	if got := mustLookup(t, "windows-1252").Encode("a\u0100\u20ac"); string(got) != "a&#256;\x80" {
		t.Errorf("%q", got)
	}
	if got := encoding.UTF16LE.Encode("é"); string(got) != "\xc3\xa9" {
		t.Errorf("UTF-16 encodes as UTF-8: %q", got)
	}
	if got := encoding.UTF8.NewEncoder().String("a\xffb"); got != "a\uFFFDb" {
		t.Errorf("%q", got)
	}
}

func TestReaderErrorsAfterText(t *testing.T) {
	boom := errors.New("boom")
	r := encoding.UTF8.NewDecoder().Reader(io.MultiReader(strings.NewReader("ab\xe2\x82"), errReader{boom}))
	got, err := io.ReadAll(r)
	if string(got) != "ab" || err != boom {
		t.Errorf("%q %v", got, err)
	}
}

type errReader struct{ err error }

func (e errReader) Read([]byte) (int, error) { return 0, e.err }

func TestWriterAfterClose(t *testing.T) {
	var out bytes.Buffer
	w := encoding.UTF8.NewDecoder().Writer(&out)
	w.Write([]byte("a\xe2"))
	if err := w.Close(); err != nil || out.String() != "a\uFFFD" {
		t.Fatalf("%q %v", out.String(), err)
	}
	if _, err := w.Write([]byte("x")); err != io.ErrClosedPipe {
		t.Errorf("write after close: %v", err)
	}
}

func TestOffsetRunLimit(t *testing.T) {
	// Alternating widths: each switch ends a run.
	in := bytes.Repeat([]byte("a\xe9"), 1000)
	_, err := encoding.Windows1252.Decode(in, encoding.WithMaxOffsetRuns(50))
	var le *encoding.LimitError
	if !errors.Is(err, encoding.ErrLimit) || !errors.As(err, &le) {
		t.Fatalf("got %v", err)
	}
	if _, err := encoding.Windows1252.Decode(in, encoding.WithMaxOffsetRuns(-1)); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkStreamDecode(b *testing.B) {
	for _, label := range []string{"utf-8", "windows-1252", "shift_jis", "gb18030"} {
		e := mustLookup(&testing.T{}, label)
		data := e.Encode(strings.Repeat("caf\u00e9 \u65e5\u672c\u8a9e text ", 4000))
		b.Run(label, func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			for b.Loop() {
				io.Copy(io.Discard, e.NewDecoder().Reader(bytes.NewReader(data)))
			}
		})
	}
}
