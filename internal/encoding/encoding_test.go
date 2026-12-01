package encoding

import (
	"strings"
	"testing"
)

func TestForLabel(t *testing.T) {
	for label, want := range map[string]Encoding{
		"utf-8": Utf8, " UTF8 ": Utf8, "latin1": Windows1252, "ISO-8859-1": Windows1252, "shift_jis": ShiftJis,
		"x-user-defined": XUserDefined, "ascii": Windows1252, "unicode": Utf16le, "gb2312": Gbk,
	} {
		got, ok := ForLabel(label)
		if !ok || got != want {
			t.Errorf("ForLabel(%q) = %v, %v; want %v", label, got, ok, want)
		}
	}
	if _, ok := ForLabel("nonsense"); ok {
		t.Error("nonsense label accepted")
	}
}

func TestSniff(t *testing.T) {
	cases := []struct {
		in   string
		want Encoding
	}{
		{"\xEF\xBB\xBF<meta charset=windows-1251>", Utf8},
		{`<meta charset="koi8-r">`, Koi8R},
		{`<meta http-equiv="Content-Type" content="text/html; charset=ISO-8859-2">`, Iso88592},
		{`<meta content="text/html; charset=ISO-8859-2">`, Windows1252},
		{`<!-- <meta charset=koi8-r> --><p>`, Windows1252},
		{`<meta charset=utf-16>`, Utf8},
		{`<p>hello`, Windows1252},
	}
	for _, c := range cases {
		got, _ := Sniff([]byte(c.in), "")
		if got != c.want {
			t.Errorf("Sniff(%q) = %v, want %v", c.in, got, c.want)
		}
	}
	if e, conf := Sniff([]byte(`<meta charset=koi8-r>`), "utf-8"); e != Utf8 || conf != Certain {
		t.Errorf("transport label lost: %v %v", e, conf)
	}
}

func TestDecodeUTF8Invalid(t *testing.T) {
	// Truncated three-byte sequence is one replacement character.
	got, m := Decode(Utf8, []byte("a\xE2\x82b\xFFc"))
	if string(got) != "a\uFFFDb\uFFFDc" {
		t.Fatalf("got %q", got)
	}
	if m.Source(0) != 0 || m.Source(1) != 1 || m.Source(4) != 3 || m.Source(5) != 4 || m.Source(8) != 5 {
		t.Errorf("offset map wrong: %d %d %d %d %d", m.Source(0), m.Source(1), m.Source(4), m.Source(5), m.Source(8))
	}
}

func TestDecodeBOM(t *testing.T) {
	got, m := Decode(Windows1252, []byte("\xEF\xBB\xBFhi"))
	if string(got) != "hi" || m.Source(0) != 3 || m.Source(2) != 5 {
		t.Errorf("got %q, map %v", got, m)
	}
	got, _ = Decode(Windows1252, []byte("\xFF\xFEh\x00i\x00"))
	if string(got) != "hi" {
		t.Errorf("utf-16le: %q", got)
	}
}

func TestDecodeLegacy(t *testing.T) {
	cases := []struct {
		enc  Encoding
		in   string
		want string
	}{
		{Windows1252, "\x80\x93a\x94", "€“a”"},
		{Koi8R, "\xC1\xC2", "аб"},
		{ShiftJis, "\x82\xA0\xB1", "あｱ"},
		{EucJp, "\xA4\xA2\x8E\xB1", "あｱ"},
		{Iso2022Jp, "\x1B$B$\"\x1B(Bx", "あx"},
		{EucKr, "\xB0\xA1", "가"},
		{Gbk, "\xC4\xE3\xBA\xC3", "你好"},
		{Gb18030, "\x81\x30\x81\x30", "\u0080"},
		{Big5, "\xA4\x40", "一"},
		{XUserDefined, "a\x80", "a\uF780"},
		{Utf16be, "\x00h\xD8\x3D\xDE\x00", "h😀"},
		{Replacement, "abc", "\uFFFD"},
	}
	for _, c := range cases {
		got, _ := Decode(c.enc, []byte(c.in))
		if string(got) != c.want {
			t.Errorf("%v %q: got %q want %q", c.enc, c.in, got, c.want)
		}
	}
}

func TestOffsetMapAffine(t *testing.T) {
	in := strings.Repeat("a", 100) + "\xE9" + strings.Repeat("b", 100)
	got, m := Decode(Windows1252, []byte(in))
	if len(got) != 202 {
		t.Fatal(len(got))
	}
	if m.Source(50) != 50 || m.Source(100) != 100 || m.Source(102) != 101 || m.Source(201) != 200 {
		t.Errorf("%d %d %d %d", m.Source(50), m.Source(100), m.Source(102), m.Source(201))
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte("\xE3\x81\x82abc\x1B$B$\"\x1B(B"), uint8(3))
	f.Add([]byte("\x81\x30\x81\x30\xFF"), uint8(30))
	f.Fuzz(func(t *testing.T, b []byte, e uint8) {
		enc := Encoding(int(e) % len(encodingNames))
		out, m := Decode(enc, b)
		prev := -1
		for i := 0; i <= len(out); i++ {
			s := m.Source(i)
			if s < prev || s > len(b)+3 {
				t.Fatalf("offset map not monotone or out of range at %d: %d (prev %d, len %d)", i, s, prev, len(b))
			}
			prev = s
		}
		Prescan(b)
	})
}
