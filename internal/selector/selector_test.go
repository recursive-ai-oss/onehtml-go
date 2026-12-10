package selector

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSpecificity(t *testing.T) {
	for _, c := range []struct {
		in   string
		want Specificity
	}{
		{"*", Specificity{}},
		{"::view-transition-group(*)", Specificity{C: 1}},
		{"::view-transition-group(a)", Specificity{C: 2}},
		{"::view-transition-group(*.x.y)", Specificity{B: 2, C: 1}},
		{"::view-transition-old(a.x)", Specificity{B: 1, C: 2}},
		{"li", Specificity{C: 1}},
		{"ul li", Specificity{C: 2}},
		{"ul ol+li", Specificity{C: 3}},
		{"h1 + *[rel=up]", Specificity{B: 1, C: 1}},
		{"ul ol li.red", Specificity{B: 1, C: 3}},
		{"li.red.level", Specificity{B: 2, C: 1}},
		{"#x34y", Specificity{A: 1}},
		{"#s12:not(foo)", Specificity{A: 1, C: 1}},
		{"a::before", Specificity{C: 2}},
		{":where(#a, .b) .c", Specificity{B: 1}},
		{":is(#a, .b, c)", Specificity{A: 1}},
		{":not(.a, #b)", Specificity{A: 1}},
		{"a:has(> .b, div p)", Specificity{B: 1, C: 1}},
		{":nth-child(2n+1 of .a, #b)", Specificity{A: 1, B: 1}},
		{":nth-child(2n+1)", Specificity{B: 1}},
		{":is(.a, bad!)", Specificity{B: 1}},
		{":is()", Specificity{}},
		{":host(.a)", Specificity{B: 2}},
		{"::slotted(.a)", Specificity{B: 1, C: 1}},
		{"::part(x):hover", Specificity{B: 1, C: 1}},
		{":lang(en):dir(ltr):state(x)", Specificity{B: 3}},
	} {
		l, err := Parse(c.in, nil)
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if got := l.Items[0].Specificity; got != c.want {
			t.Errorf("%q: specificity %v, want %v", c.in, got, c.want)
		}
	}
}

func TestSerialize(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"A  >  b", "A > b"},
		{"a\n>\tb  ~ c +d", "a > b ~ c + d"},
		{"*|*", "*"},
		{"*|a", "*|a"},
		{"|a", "|a"},
		{"[ a = 'x\"y' ]", `[a="x\"y"]`},
		{"[A=b s]", `[A="b" s]`},
		{"[*|a|=b]", `[*|a|="b"]`},
		{".\\31 0", `.\31 0`},
		{"#\\#", `#\#`},
		{":BEFORE", "::before"},
		{"a:Hover", "a:hover"},
		{":nth-child(EVEN)", ":nth-child(2n)"},
		{":nth-child(odd)", ":nth-child(2n+1)"},
		{":nth-last-of-type(-3n - 4)", ":nth-last-of-type(-3n-4)"},
		{":nth-child(5)", ":nth-child(5)"},
		{":lang(en, 'fr-CA', *-DE)", `:lang(en, "fr-CA", *-DE)`},
		{":dir(RTL)", ":dir(rtl)"},
		{":not(a b, c)", ":not(a b, c)"},
		{":has(+ a, > b c)", ":has(+ a, > b c)"},
		{":is( a , b )", ":is(a, b)"},
		{":is(a, !!!, b)", ":is(a, !!!, b)"},
		{"::part( a  b )", "::part(a b)"},
		{"&.a > &", "&.a > &"},
		{"a /* c */ b", "a b"},
		{"a||b", "a || b"},
		{"::cue", "::cue"},
		{"::cue(.x)", "::cue(.x)"},
		{"::view-transition-group(*)", "::view-transition-group(*)"},
		{"::view-transition-group(*.card)", "::view-transition-group(*.card)"},
		{"::view-transition-old(hero.card.wide)", "::view-transition-old(hero.card.wide)"},
		{"::view-transition-new(.card)", "::view-transition-new(*.card)"},
		{":root:active-view-transition", ":root:active-view-transition"},
		{":ACTIVE-VIEW-TRANSITION-TYPE(slide ,fade)", ":active-view-transition-type(slide, fade)"},
		{":heading", ":heading"},
	} {
		l, err := Parse(c.in, nil)
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		got := l.String()
		if got != c.want {
			t.Errorf("%q: serialized %q, want %q", c.in, got, c.want)
		}
		// Serialization parses back to the same text.
		l2, err := Parse(got, nil)
		if err != nil || l2.String() != got {
			t.Errorf("%q: re-parse of %q: %v, %q", c.in, got, err, l2)
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, in := range []string{
		"", " ", "a b,", ",a", "a >> b", "a ~~ b", "a >", "a + + b", "a b >", ".a.", "a.1", "#", "a#1",
		"a[", "a[b=]", "a[b=1]", "a[b i]", "a[b=c d]", "a[b=c i j]", "a[b!=c]", "a[=c]", "a[b|c|=d]",
		"a:", "a::", ":::before", "a: hover", "a :hover(", ":not", ":not(", ":nth-child(odd of)", ":nth-child(1 of)",
		":nth-child(of a)", ":nth-of-type(2n of a)", ":lang()", ":lang(1.5)", ":lang(a b)", ":dir(up)", ":dir()", ":state(a b)",
		"::before::after", "::before a", "::before + a", "::before:first-child", "::part()", "::part(a)::part(b)",
		"::slotted(a b)", "::slotted(a, b)", ":host(a b)", ":host(:not(.a .b))", ":host(:not(.a + .b))", ":host-context(:not(.a .b))", ":host()", ":host(a, b)", ":not(::before)", ":has(::before)",
		":has(:has(a))", ":is(a) b ::slotted", "a|b", "ns|*", "x|", "|", "a||", "|| a", "a * *b", "a*", "*a", "a&b", "& &c",
		"a:hover::part(x):first-child", "@a", "a;", "a{", "a)", "(a)", "[a]b", ".a b:c", "a:hover:unknown",
		":nth-child(1n+)", ":nth-child(n- 1 2)", ":heading(1,)", ":heading(,1)", "a\x00b c d,",
		"::view-transition-group()", "::view-transition-group(a b)", "::view-transition-old(a.)", "::view-transition-new(a .b)", ":active-view-transition-type()", ":active-view-transition-type(a,)", ":active-view-transition-type(1)",
	} {
		l, err := Parse(in, nil)
		if err == nil {
			// A few of these are valid for good reasons; the test lists only invalid ones.
			t.Errorf("%q parsed as %q", in, l)
			continue
		}
		var se *SyntaxError
		if !errors.As(err, &se) || !errors.Is(err, ErrSyntax) || se.Pos < 0 || se.Pos > len(in) {
			t.Errorf("%q: error %v is not a positioned syntax error", in, err)
		}
	}
}

func TestStructure(t *testing.T) {
	l, err := Parse("ul > li.a#b[c~=d i]:nth-child(2n+1 of .x):not(p)::before, a", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Items) != 2 {
		t.Fatalf("items %d", len(l.Items))
	}
	c := &l.Items[0]
	if len(c.Compounds) != 2 || c.Compounds[0].Comb != CombNone || c.Compounds[1].Comb != CombChild {
		t.Fatalf("compounds %+v", c.Compounds)
	}
	var kinds []SimpleKind
	for _, s := range c.Compounds[1].Simples {
		kinds = append(kinds, s.Kind)
	}
	want := []SimpleKind{KindType, KindClass, KindID, KindAttribute, KindPseudoClass, KindPseudoClass, KindPseudoElement}
	if len(kinds) != len(want) {
		t.Fatalf("kinds %v", kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("kinds %v want %v", kinds, want)
		}
	}
	attr := c.Compounds[1].Simples[3]
	if attr.Name != "c" || attr.AttrOp != AttrIncludes || attr.Value != "d" || attr.Case != CaseInsensitive {
		t.Errorf("attribute %+v", attr)
	}
	nth := c.Compounds[1].Simples[4]
	if nth.Class != PseudoNthChild || nth.A != 2 || nth.B != 1 || nth.Sub == nil || nth.Sub.String() != ".x" {
		t.Errorf("nth %+v", nth)
	}
	if pe := c.PseudoElement(); pe == nil || pe.Element != ElementBefore {
		t.Errorf("pseudo-element %v", pe)
	}
}

func TestForgivingList(t *testing.T) {
	l, err := Parse(":is(a, !, , b:nosuch, c)", nil)
	if err != nil {
		t.Fatal(err)
	}
	is := l.Items[0].Compounds[0].Simples[0].Sub
	var got []string
	for i := range is.Items {
		got = append(got, is.Items[i].String())
		if is.Items[i].Invalid != (i == 1 || i == 2 || i == 3) {
			t.Errorf("item %d invalid=%v", i, is.Items[i].Invalid)
		}
	}
	if strings.Join(got, "|") != "a|!||b:nosuch|c" {
		t.Errorf("items %q", got)
	}
	if l.String() != ":is(a, !, , b:nosuch, c)" {
		t.Errorf("serialized %q", l)
	}
	// Anything that is not an <any-value> invalidates the whole pseudo-class.
	for _, in := range []string{":is(a, b))", ":is(a, [b)", ":is(\"x\n)", ":is(url(a b))"} {
		if _, err := Parse(in, nil); err == nil {
			t.Errorf("%q parsed", in)
		}
	}
}

// A dropped item is written back as it was, unless that would swallow the
// closing parenthesis; found by fuzzing (":is(A\"00" re-parsed differently).
func TestForgivingRawStaysClosed(t *testing.T) {
	for _, in := range []string{`:is(A"00`, ":is(a, b[c", `:is(a, !\)`, ":is(a, !url(x", ":is(!{a"} {
		l, err := Parse(in, nil)
		if err != nil {
			t.Errorf("%q: %v", in, err)
			continue
		}
		got := l.String()
		l2, err := Parse(got, nil)
		if err != nil || l2.String() != got {
			t.Errorf("%q: %q is not stable (%v)", in, got, err)
		}
	}
}

func TestNamespaces(t *testing.T) {
	o := &Options{Namespaces: map[string]string{"": "urn:d", "s": "urn:svg"}}
	l, err := Parse("s|a, a, *|a, |a, [s|x], [x], [*|x]", o)
	if err != nil {
		t.Fatal(err)
	}
	type nsw struct {
		k  NSKind
		ns string
	}
	var got []nsw
	for i := range l.Items {
		s := l.Items[i].Compounds[0].Simples[0]
		got = append(got, nsw{s.NSKind, s.NS})
	}
	want := []nsw{{NSNamed, "urn:svg"}, {NSDefault, "urn:d"}, {NSAny, ""}, {NSNone, ""}, {NSNamed, "urn:svg"}, {NSDefault, "urn:d"}, {NSAny, ""}}
	// An attribute without a prefix is in no namespace, never the default one.
	want[5] = nsw{NSDefault, ""}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("item %d: %v, want %v", i, got[i], want[i])
		}
	}
	if _, err := Parse("t|a", o); err == nil {
		t.Error("undeclared prefix accepted")
	}
}

func TestRelative(t *testing.T) {
	l, err := ParseRelative("> a b, + c, d", nil)
	if err != nil {
		t.Fatal(err)
	}
	if l.String() != "> a b, + c, d" || l.Items[0].Compounds[0].Comb != CombChild || l.Items[2].Compounds[0].Comb != CombDescendant {
		t.Errorf("relative list %q", l)
	}
	if _, err := Parse("> a", nil); err == nil {
		t.Error("leading combinator accepted in an absolute selector")
	}
}

func TestLimits(t *testing.T) {
	var le *LimitError
	check := func(name, in string, o *Options) {
		t.Helper()
		_, err := Parse(in, o)
		if !errors.As(err, &le) || !errors.Is(err, ErrLimit) {
			t.Errorf("%s: error %v, want a limit error", name, err)
		}
	}
	check("input", strings.Repeat("a", 100), &Options{MaxInput: 99})
	check("nesting", strings.Repeat(":is(", 17)+"a"+strings.Repeat(")", 17), nil)
	check("nesting not", strings.Repeat(":not(", 17)+"a"+strings.Repeat(")", 17), nil)
	check("compounds", strings.Repeat("a ", 129), nil)
	check("selectors", strings.Repeat("a,", 4097)+"a", nil)
	check("simples", strings.Repeat(".a", 16385), nil)
	check("forgiving does not hide limits", ":is("+strings.Repeat(":is(", 20)+"a"+strings.Repeat(")", 20)+")", nil)
	if _, err := Parse(strings.Repeat(":is(", 16)+"a"+strings.Repeat(")", 16), nil); err != nil {
		t.Errorf("nesting of 16: %v", err)
	}
}

func TestHostile(t *testing.T) {
	start := time.Now()
	for _, in := range []string{
		strings.Repeat("(", 100000), strings.Repeat("[", 100000), strings.Repeat(":is(", 60000),
		strings.Repeat(":not(", 60000), strings.Repeat("a:", 30000), strings.Repeat(",", 60000),
		strings.Repeat(":is(", 15) + strings.Repeat("a,", 20000) + strings.Repeat(")", 15),
		strings.Repeat("a b ", 16000), strings.Repeat(":has(", 15) + strings.Repeat("a>", 100) + "a" + strings.Repeat(")", 15),
		strings.Repeat("\x00", 60000), strings.Repeat("\\", 60000), strings.Repeat("a|", 30000),
	} {
		Parse(in, nil)
		ParseRelative(in, nil)
	}
	if d := time.Since(start); d > 20*raceScale*time.Second {
		t.Errorf("hostile inputs took %v", d)
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"a > b", ":is(a, !)", ":nth-child(2n+1 of .a)", "[a|=b i]", "::part(a):hover", ":has(> a)", "*|a|b", "&", ":not(:has(a))", "a||b", ":lang(en, 'x')", ":heading(1,2)", "\xff[", "a:\\"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		o := &Options{MaxInput: 4096, Namespaces: map[string]string{"x": "u"}}
		for _, rel := range []bool{false, true} {
			l, err := parse(in, o, rel)
			if err != nil {
				if !errors.Is(err, ErrSyntax) && !errors.Is(err, ErrLimit) {
					t.Fatalf("%q: untyped error %v", in, err)
				}
				continue
			}
			// What serializes parses again, to the same text.
			s := l.String()
			var l2 *List
			l2, err = parse(s, o, rel)
			if errors.Is(err, ErrLimit) {
				continue // invalid UTF-8 grows when written as U+FFFD
			}
			if err != nil {
				t.Fatalf("%q serialized as %q, which does not parse: %v", in, s, err)
			}
			if s2 := l2.String(); s2 != s {
				t.Fatalf("%q: serialization not stable: %q then %q", in, s, s2)
			}
		}
	})
}

func BenchmarkParse(b *testing.B) {
	const sel = "nav.main > ul li:not(.hidden):nth-child(2n+1) a[href^='http'], #content .card:is(.a, .b) > h2::before, :where(p, div) span"
	b.SetBytes(int64(len(sel)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Parse(sel, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseSimple(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Parse("div.a > p", nil); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSerialize(b *testing.B) {
	l, _ := Parse("nav.main > ul li:not(.hidden):nth-child(2n+1) a[href^='http'], #content .card:is(.a, .b) > h2::before", nil)
	b.ReportAllocs()
	for b.Loop() {
		_ = l.String()
	}
}

// :host() takes a compound selector, so a forgiving :is() or :where() inside
// it keeps an entry with a combinator as written instead of reading it as a
// complex selector.
func TestHostForgivingKeepsEntryAsWritten(t *testing.T) {
	for _, in := range []string{":host(:is(.a, .b+.c, .d))", ":host(:where(.a, .b+.c, .d))"} {
		l, err := Parse(in, nil)
		if err != nil {
			t.Errorf("%q: %v", in, err)
			continue
		}
		if got := l.String(); got != in {
			t.Errorf("%q serialized as %q", in, got)
		}
	}
}
