package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// The environment encoding is the last resort before UTF-8, and the
// Content-Type charset and a @charset rule come before it (CSS Syntax 3.2).
func TestSheetEnvironmentCharset(t *testing.T) {
	b := []byte("a::before{content:\"\xe9\"}")
	s, err := onehtml.ParseStylesheet(b, onehtml.WithSheetEnvironmentCharset("iso-8859-2"))
	if err != nil || s.Encoding() != "ISO-8859-2" || s.Text() != "a::before{content:\"\u00e9\"}" {
		t.Fatalf("env: %v %q %q", err, s.Encoding(), s.Text())
	}
	s, _ = onehtml.ParseStylesheet(b, onehtml.WithSheetEnvironmentCharset("iso-8859-2"), onehtml.WithSheetCharset("windows-1252"))
	if s.Encoding() != "windows-1252" {
		t.Fatalf("protocol should win: %q", s.Encoding())
	}
	s, _ = onehtml.ParseStylesheet(b)
	if s.Encoding() != "UTF-8" {
		t.Fatalf("default: %q", s.Encoding())
	}
}
