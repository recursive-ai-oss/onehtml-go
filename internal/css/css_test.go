package css

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// checkInvariants verifies the structural promises of a parse: tokens tile the
// source apart from comments, brackets pair consistently, and nodes nest inside
// their parents in source order.
func checkInvariants(t testing.TB, s *Sheet) {
	t.Helper()
	src := s.Src
	pos := 0
	for i := range s.Toks {
		tok := &s.Toks[i]
		if int(tok.Start) < pos || tok.End <= tok.Start && tok.Kind != EOF {
			t.Fatalf("token %d (%v) span [%d,%d) after %d", i, tok.Kind, tok.Start, tok.End, pos)
		}
		// The gap before a token is made of comments only.
		gap := src[pos:tok.Start]
		for gap != "" {
			if !strings.HasPrefix(gap, "/*") {
				t.Fatalf("gap %q before token %d is not a comment", gap, i)
			}
			end := strings.Index(gap[2:], "*/")
			if end < 0 {
				gap = ""
			} else {
				gap = gap[2+end+2:]
			}
		}
		pos = int(tok.End)
		if tok.Kind.Opens() {
			if int(tok.B) <= i || int(tok.B) > len(s.Toks) {
				t.Fatalf("token %d block end %d", i, tok.B)
			}
			if tok.Flags&FlagClosed != 0 && s.Toks[tok.B-1].Kind == EOF {
				t.Fatalf("closed block ends at EOF")
			}
		}
	}
	var walk func(n int)
	walk = func(n int) {
		nd := &s.Nodes[n]
		prevEnd := nd.Start
		for c := nd.FirstChild; c != None; c = s.Nodes[c].NextSib {
			ch := &s.Nodes[c]
			if ch.Parent != int32(n) {
				t.Fatalf("node %d parent %d, want %d", c, ch.Parent, n)
			}
			if ch.Start < prevEnd || ch.End < ch.Start || ch.End > nd.End {
				t.Fatalf("node %d span [%d,%d) outside parent [%d,%d) or overlapping (prev end %d)", c, ch.Start, ch.End, nd.Start, nd.End, prevEnd)
			}
			prevEnd = ch.End
			walk(int(c))
		}
	}
	walk(Root)
}

func TestNodeSpans(t *testing.T) {
	type want struct {
		kind NodeKind
		text string
	}
	cases := []struct {
		in   string
		mode parseMode
		want []want
	}{
		{"a{b:c;d:e}", modeSheet, []want{{NodeQualifiedRule, "a{b:c;d:e}"}, {NodeDeclaration, "b:c;"}, {NodeDeclaration, "d:e"}}},
		{" /*x*/ @media screen { p { color : red !important ; } } /*y*/ ", modeSheet,
			[]want{{NodeAtRule, "@media screen { p { color : red !important ; } }"}, {NodeQualifiedRule, "p { color : red !important ; }"},
				{NodeDeclaration, "color : red !important ;"}}},
		{"@import 'a.css';x", modeSheet, []want{{NodeAtRule, "@import 'a.css';"}, {NodeInvalid, "x"}}},
		{"a{b:c", modeSheet, []want{{NodeQualifiedRule, "a{b:c"}, {NodeDeclaration, "b:c"}}},
		{"color:red;; bad; x:y", modeBlock, []want{{NodeDeclaration, "color:red;"}, {NodeInvalid, "bad;"}, {NodeDeclaration, "x:y"}}},
		{"a:b; &:hover{c:d}", modeBlock, []want{{NodeDeclaration, "a:b;"}, {NodeQualifiedRule, "&:hover{c:d}"}, {NodeDeclaration, "c:d"}}},
		{"--x: { a } b; y:z", modeBlock, []want{{NodeDeclaration, "--x: { a } b;"}, {NodeDeclaration, "y:z"}}},
		{"a:{}; b:c{}", modeBlock, []want{{NodeDeclaration, "a:{};"}, {NodeQualifiedRule, "b:c{}"}}},
		{"--x:hover{a:b}; c:d", modeBlock, []want{{NodeDeclaration, "--x:hover{a:b};"}, {NodeDeclaration, "c:d"}}},
	}
	for _, c := range cases {
		s, err := parseAll(c.in, nil, c.mode)
		if err != nil {
			t.Fatal(err)
		}
		checkInvariants(t, s)
		var got []string
		var walk func(n int)
		walk = func(n int) {
			for ch := range s.Children(n) {
				nd := &s.Nodes[ch]
				got = append(got, fmt.Sprintf("%d %s", nd.Kind, c.in[nd.Start:nd.End]))
				walk(ch)
			}
		}
		walk(Root)
		var w []string
		for _, x := range c.want {
			w = append(w, fmt.Sprintf("%d %s", x.kind, x.text))
		}
		if strings.Join(got, "|") != strings.Join(w, "|") {
			t.Errorf("%q:\n got  %q\n want %q", c.in, got, w)
		}
	}
}

func TestDeclarationParts(t *testing.T) {
	s, err := ParseBlockContents("  Color : Red  ! IMPORTANT ; --Custom: a /* c */ b ;", nil)
	if err != nil {
		t.Fatal(err)
	}
	var names, values []string
	var flags []NodeFlags
	for c := range s.Children(Root) {
		names = append(names, s.NodeName(c))
		values = append(values, s.ValueText(c))
		flags = append(flags, s.Nodes[c].Flags)
	}
	if strings.Join(names, ",") != "Color,--Custom" {
		t.Errorf("names %q", names)
	}
	// The value is trimmed and loses !important; a custom value is verbatim.
	if values[0] != "Red" || values[1] != "a /* c */ b" {
		t.Errorf("values %q", values)
	}
	if flags[0]&NodeImportant == 0 || flags[1]&NodeCustom == 0 || flags[1]&NodeImportant != 0 {
		t.Errorf("flags %v", flags)
	}
}

func TestUnicodeRangeDescriptor(t *testing.T) {
	s, err := ParseBlockContents("unicode-range: U+0025-00FF, u+4??, U+1F600;", nil)
	if err != nil {
		t.Fatal(err)
	}
	u := s.UnicodeRangeValue(int(s.Nodes[Root].FirstChild))
	var got []string
	for _, tok := range u.Toks {
		if tok.Kind == UnicodeRange {
			got = append(got, fmt.Sprintf("%X-%X", tok.A, tok.B))
		}
	}
	if strings.Join(got, " ") != "25-FF 400-4FF 1F600-1F600" {
		t.Errorf("ranges %v", got)
	}
}

func TestTokenValues(t *testing.T) {
	tk, _ := Tokenize(`\66 oo\ bar #\31 23 "a\
b\22 c" url( \61 b ) 1e3 -.5E+2px +5% \`, nil)
	var vals []string
	for i, tok := range tk.Toks {
		switch tok.Kind {
		case Whitespace:
		case Number, Dimension, Percentage:
			vals = append(vals, fmt.Sprintf("%s:%s:%g:%s", tok.Kind, tk.Repr(i), tk.Number(i), tk.Unit(i)))
		default:
			vals = append(vals, fmt.Sprintf("%s:%s", tok.Kind, tk.Value(i)))
		}
	}
	want := `ident:foo bar|hash:123|string:ab"c|url:ab|number:1e3:1000:|dimension:-.5E+2:-50:px|percentage:+5:5:%|ident:` + "\uFFFD"
	if got := strings.Join(vals, "|"); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestInvalidUTF8AndNUL(t *testing.T) {
	tk, _ := Tokenize("a\x00b \xff\xfe \"x\x00\xc3\"", nil)
	var vals []string
	for i, tok := range tk.Toks {
		if tok.Kind == Ident || tok.Kind == String {
			vals = append(vals, tk.Value(i))
		}
	}
	want := []string{"a\uFFFDb", "\uFFFD\uFFFD", "x\uFFFD\uFFFD"}
	if fmt.Sprint(vals) != fmt.Sprint(want) {
		t.Errorf("got %q want %q", vals, want)
	}
}

func TestSerializeIdentAndString(t *testing.T) {
	for _, c := range []struct{ in, ident string }{
		{"foo", "foo"}, {"1a", `\31 a`}, {"-1a", `-\31 a`}, {"-", `\-`}, {"a b", `a\ b`}, {"a:b", `a\:b`},
		{"\x01x", `\1 x`}, {"é", "é"}, {"a\x00", "a\uFFFD"}, {"--x", "--x"}, {"\u0080", "\\80 "},
	} {
		if got := SerializeIdent(c.in); got != c.ident {
			t.Errorf("SerializeIdent(%q) = %q, want %q", c.in, got, c.ident)
		}
	}
	if got := SerializeString("a\"b\\c\n\x7f"); got != `"a\"b\\c\a \7f "` {
		t.Errorf("SerializeString = %s", got)
	}
}

func TestSerializeTokensKeepsTokensApart(t *testing.T) {
	for _, in := range []string{
		"a/**/b", "1/**/px", "-/**/-", "#a/**/b", "@a/**/-b", "+/**/1", "1/**/%", "a/**/(", "/**/", "1e3 e3", "1 e3px",
		"a(b[c{d", "\"x", "url(a b)", "\\\n", "a\\ b", "U+5", "12px 1e-2 1E3e", `1\65 3`,
	} {
		tk, _ := Tokenize(in, nil)
		out := tk.SerializeTokens(0, len(tk.Toks))
		tk2, _ := Tokenize(out, nil)
		out2 := tk2.SerializeTokens(0, len(tk2.Toks))
		if out != out2 {
			t.Errorf("%q: not stable: %q then %q", in, out, out2)
		}
		// Closing what was left open adds tokens, so only closed input keeps its tokens.
		if k1, k2 := kindsNoWS(tk), kindsNoWS(tk2); k1 != k2 && !strings.ContainsAny(in, "\"\\") && allClosed(tk) {
			t.Errorf("%q -> %q changed tokens: %s vs %s", in, out, k1, k2)
		}
	}
}

func allClosed(t *Tokens) bool {
	for _, tok := range t.Toks {
		if tok.Kind.Opens() && tok.Flags&FlagClosed == 0 {
			return false
		}
	}
	return true
}

func kindsNoWS(t *Tokens) string {
	var b strings.Builder
	for i, tok := range t.Toks {
		if tok.Kind != Whitespace {
			fmt.Fprintf(&b, "%v(%s) ", tok.Kind, t.Value(i))
		}
	}
	return b.String()
}

func TestLimits(t *testing.T) {
	if _, err := Tokenize(strings.Repeat("a", 100), &Options{MaxInput: 99}); err == nil {
		t.Error("input over the limit was accepted")
	} else if _, ok := err.(*LimitError); !ok {
		t.Errorf("error type %T", err)
	}
	start := time.Now()
	for _, open := range []string{"(", "{", "[", "a(", "a{", "@m{a{"} {
		in := strings.Repeat(open, 200000)
		s, err := ParseStylesheet(in, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !s.NestingLimit {
			t.Errorf("%q: nesting limit not reported", open)
		}
		checkInvariants(t, s)
	}
	// Closers in excess, and alternating brackets, stay linear too.
	for _, in := range []string{strings.Repeat("}", 300000), strings.Repeat("({[", 100000) + strings.Repeat(")}]", 100000),
		strings.Repeat("a:b{", 100000), strings.Repeat("a:{}", 100000), strings.Repeat("a{b:c;}", 50000)} {
		for _, m := range []parseMode{modeSheet, modeBlock, modeDecls} {
			if _, err := parseAll(in, nil, m); err != nil {
				t.Fatal(err)
			}
		}
	}
	if d := time.Since(start); d > 20*raceScale*time.Second {
		t.Errorf("hostile inputs took %v", d)
	}
}

func TestDepthBelowLimitIsExact(t *testing.T) {
	in := strings.Repeat("a{", 200) + "b:c" + strings.Repeat("}", 200)
	s, err := ParseStylesheet(in, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.NestingLimit {
		t.Error("limit reported for depth 200")
	}
	n := 0
	for _, nd := range s.Nodes {
		if nd.Kind == NodeDeclaration {
			n++
		}
	}
	if n != 1 {
		t.Errorf("declarations: %d", n)
	}
}

func TestDecodeStylesheet(t *testing.T) {
	for _, c := range []struct {
		in       string
		protocol string
		env      string
		text     string
		enc      string
	}{
		{"\xEF\xBB\xBFa", "iso-8859-2", "", "a", "utf-8"},
		{"\xFF\xFE@\x00", "", "", "@", "utf-16le"},
		{"@charset \"utf-16\"; \xC3\xA9", "", "", "@charset \"utf-16\"; é", "utf-8"},
		{"\xE2\x82", "", "", "\uFFFD", "utf-8"},
		{"a\xF0\x9F", "", "", "a\uFFFD", "utf-8"},
		{"a\xED\xA0\x80", "", "", "a\uFFFD\uFFFD\uFFFD", "utf-8"},
	} {
		text, enc := DecodeStylesheet([]byte(c.in), c.protocol, c.env, nil)
		if text != c.text || enc != c.enc {
			t.Errorf("%q: got %q %s, want %q %s", c.in, text, enc, c.text, c.enc)
		}
	}
}

func FuzzCSS(f *testing.F) {
	for _, s := range []string{"a{b:c}", "@media x{a{b:c}}", "a:b !important;c:d", "url(  x ) \"y\\\nz\" 1e3px #a\\31 -->", "(([{", "}))]]", "@a{", "--x:{a};", "U+1-2 u+4??", "a/**/b/*", "\\", "\xff\x00"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		o := &Options{MaxInput: 1 << 16, MaxDepth: 32}
		if len(in) > 1<<16 {
			return
		}
		for _, m := range []parseMode{modeSheet, modeBlock, modeDecls} {
			s, err := parseAll(in, o, m)
			if err != nil {
				t.Fatal(err)
			}
			checkInvariants(t, s)
			for c := range s.Children(Root) {
				_ = s.NodeName(c)
				_ = s.ValueText(c)
				if lo, hi, ok := s.BlockRange(c); ok {
					_ = s.SerializeTokens(lo, hi)
				}
			}
		}
		ParseRule(in, o)
		ParseDeclaration(in, o)
		tk, _ := Tokenize(in, o)
		tk.ParseANB(0, len(tk.Toks))
		out := tk.SerializeTokens(0, len(tk.Toks))
		tk2, _ := Tokenize(out, o)
		if out2 := tk2.SerializeTokens(0, len(tk2.Toks)); out2 != out && !tk.NestingLimit && !hasBad(tk) {
			t.Fatalf("serialization not stable: %q -> %q -> %q", in, out, out2)
		}
		DecodeStylesheet([]byte(in), "", "", nil)
	})
}

// hasBad reports tokens whose serialization is the raw source, which does not
// survive the whitespace collapse a serialization does.
func hasBad(t *Tokens) bool {
	for i := range t.Toks {
		switch t.Toks[i].Kind {
		case BadString, BadURL, RBrace, RBracket, RParen:
			return true
		case Delim:
			if t.IsDelim(i, '\\') {
				return true
			}
		}
	}
	return false
}

func BenchmarkTokenize(b *testing.B) {
	src := strings.Repeat(`.card > a:hover, #main li:nth-child(2n+1) { color: #123abc; margin: 0 auto !important; background: url(x.png) no-repeat; width: calc(100% - 2em) } /* c */
`, 400)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Tokenize(src, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseStylesheet(b *testing.B) {
	src := strings.Repeat(`.card > a:hover, #main li:nth-child(2n+1) { color: #123abc; margin: 0 auto !important; background: url(x.png) no-repeat; width: calc(100% - 2em) } /* c */
@media (min-width: 600px) { .x { padding: 1px 2px } }
`, 400)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := ParseStylesheet(src, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseDeclarations(b *testing.B) {
	src := "color: red; margin: 0 auto; background: url(x.png) no-repeat #fff; font: 12px/1.5 'Helvetica Neue', sans-serif !important"
	b.ReportAllocs()
	for b.Loop() {
		if _, err := ParseDeclarationList(src, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func TestMaxTokens(t *testing.T) {
	if _, err := Tokenize("a b c", &Options{MaxTokens: 5}); err != nil {
		t.Fatal(err)
	}
	_, err := Tokenize("a b c d", &Options{MaxTokens: 5})
	if le, ok := err.(*LimitError); !ok || le.What != "token count" || le.Limit != 5 {
		t.Fatalf("got %v", err)
	}
}
