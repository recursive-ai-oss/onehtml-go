package css

import "testing"

func TestStdEncodings(t *testing.T) {
	cases := []struct {
		b            []byte
		protocol     string
		want, wantEn string
	}{
		{[]byte("a{content:\"\xe9\"}"), "windows-1252", "a{content:\"é\"}", "windows-1252"},
		{[]byte("@charset \"iso-8859-5\";a{content:\"\xd0\"}"), "", "@charset \"iso-8859-5\";a{content:\"а\"}", "iso-8859-5"},
		{[]byte("a{content:\"\x82\xa0\"}"), "Shift_JIS", "a{content:\"あ\"}", "shift_jis"},
		{[]byte("a{content:\"\xe9\"}"), "no-such-label", "a{content:\"\uFFFD\"}", "utf-8"},
		// "replacement" is not a usable encoding for a stylesheet.
		{[]byte("a{}"), "iso-2022-kr", "a{}", "utf-8"},
	}
	for _, c := range cases {
		got, enc := DecodeStylesheet(c.b, c.protocol, "", StdEncodings)
		if got != c.want || enc != c.wantEn {
			t.Errorf("%q with %q: got %q (%s), want %q (%s)", c.b, c.protocol, got, enc, c.want, c.wantEn)
		}
	}
}
