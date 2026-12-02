package onehtml_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"recursiveai.org/go/onehtml"
)

func ids(ns []onehtml.Node) []string {
	var out []string
	for _, n := range ns {
		id, _ := n.Get("id")
		out = append(out, id)
	}
	return out
}

func mustParse(t testing.TB, src string) *onehtml.Document {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

const page = `<!DOCTYPE html><html lang="en-US"><body>
<div id=a class="x y"><p id=p1>one</p><p id=p2 class=y>two</p><span id=s1></span><p id=p3>three</p></div>
<ul id=l><li id=i1>1<li id=i2 class=m>2<li id=i3>3<li id=i4 class=m>4<li id=i5>5</ul>
<form id=f><input id=c1 type=checkbox checked><input id=c2 type=checkbox>
<input id=t1 required><input id=t2 disabled><input id=t3 readonly value=x>
<select id=sel><option id=o1>a<option id=o2 selected>b</select>
<fieldset id=fs disabled><legend><input id=lg></legend><input id=in-fs></fieldset></form>
<p id=fr lang=fr-CA dir=rtl>x</p><a id=lk href=/x>l</a><a id=nolk>n</a>
</body></html>`

func TestSelect(t *testing.T) {
	doc := mustParse(t, page)
	cases := []struct {
		sel  string
		want string
	}{
		{"p", "p1 p2 p3 fr"},
		{"div > p.y", "p2"},
		{"#a p:not(.y)", "p1 p3"},
		{"p + span", "s1"},
		{"p ~ span", "s1"},
		{"p:nth-child(2n+1)", "p1"},
		{"li:nth-child(2n of .m)", "i4"},
		{"li:nth-last-child(2)", "i4"},
		{"li:nth-of-type(odd)", "i1 i3 i5"},
		{"p:first-of-type, p:last-of-type", "p1 p3 fr"},
		{"span:only-child", ""},
		{"div:has(> span)", "a"},
		{"div:has(p + span)", "a"},
		{"p:has(~ span)", "p1 p2"},
		{"li:has(+ .m)", "i1 i3"},
		{":is(ul, form) > :is(li, input)", "i1 i2 i3 i4 i5 c1 c2 t1 t2 t3"},
		{"[class~=y]", "a p2"},
		{"[class='x y' i]", "a"},
		{"[id^=i][id$='3']", "i3"},
		{"[id*='-']", "in-fs"},
		{"[lang|=fr]", "fr"},
		{"input:checked, option:checked", "c1 o2"},
		{":disabled", "t2 fs in-fs"},
		{"input:enabled", "c1 c2 t1 t3 lg"},
		{"input:required", "t1"},
		{"input:read-only", "c1 c2 t2 t3 in-fs"},
		{"p:lang(fr)", "fr"},
		{"p:lang(en)", "p1 p2 p3"},
		{"p:lang(en-US)", "p1 p2 p3"},
		{"p:lang(*-CA)", "fr"},
		{"p:dir(rtl)", "fr"},
		{"p:dir(ltr)", "p1 p2 p3"},
		{"a:link", "lk"},
		{"a:not(:link)", "nolk"},
		{":root", ""}, // the document element is html, not a descendant of itself
		{"html:root", ""},
		{"p:hover", ""},
		{"a::before", ""},
		{"input:invalid", "t1"},
		{"input:default", "c1"},
	}
	for _, c := range cases {
		got, err := doc.Select(c.sel)
		if err != nil {
			t.Errorf("%s: %v", c.sel, err)
			continue
		}
		if g := strings.Join(ids(got), " "); g != c.want {
			t.Errorf("%s: got %q want %q", c.sel, g, c.want)
		}
	}
}

func TestRootAndScope(t *testing.T) {
	doc := mustParse(t, page)
	if n, _ := doc.SelectFirst(":root"); n.Name() != "html" {
		t.Errorf(":root = %v", n.Name())
	}
	if n, _ := doc.SelectFirst(":scope"); n.Name() != "html" {
		t.Errorf("document :scope = %v", n.Name())
	}
	div, _ := doc.SelectFirst("#a")
	got, _ := div.Select(":scope > p")
	if g := strings.Join(ids(got), " "); g != "p1 p2 p3" {
		t.Errorf("scoped: %q", g)
	}
	// Selecting from an element still matches against the whole tree.
	got, _ = div.Select("body p")
	if len(got) != 3 {
		t.Errorf("ancestors outside the scope must match: %d", len(got))
	}
	if ok, _ := div.Matches(":scope"); !ok {
		t.Error("matches(:scope) on itself")
	}
	if c, _ := div.Closest("body"); c.Name() != "body" {
		t.Error("closest body")
	}
	p1, _ := doc.SelectFirst("#p1")
	if c, _ := p1.Closest("p"); c != p1 {
		t.Error("closest includes the element itself")
	}
}

func TestStateAndTarget(t *testing.T) {
	doc := mustParse(t, page)
	hot, _ := doc.SelectFirst("#p2")
	got, err := doc.Select("p:hover", onehtml.WithState(func(n onehtml.Node, s onehtml.InteractionState) bool {
		return n == hot && s == onehtml.StateHover
	}))
	if err != nil || len(got) != 1 || got[0] != hot {
		t.Errorf("hover hook: %v %v", got, err)
	}
	got, _ = doc.Select(":target", onehtml.WithTargetFragment("i3"))
	if g := strings.Join(ids(got), " "); g != "i3" {
		t.Errorf("target: %q", g)
	}
	got, _ = doc.Select(":target")
	if len(got) != 0 {
		t.Error("no fragment, no target")
	}
}

func TestSelectorErrors(t *testing.T) {
	for _, s := range []string{"", "p >", "[", ":nope", "a:not()", "ns|p", "p::before::after"} {
		_, err := onehtml.CompileSelector(s)
		if !errors.Is(err, onehtml.ErrSelectorSyntax) {
			t.Errorf("%q: %v", s, err)
		}
	}
	_, err := onehtml.CompileSelector(strings.Repeat(":is(", 40) + "a" + strings.Repeat(")", 40))
	if !errors.Is(err, onehtml.ErrSelectorLimit) {
		t.Errorf("nesting limit: %v", err)
	}
	var se *onehtml.SelectorSyntaxError
	_, err = onehtml.CompileSelector("a >")
	if !errors.As(err, &se) {
		t.Error("errors.As SelectorSyntaxError")
	}
}

func TestNamespaces(t *testing.T) {
	doc := mustParse(t, `<!DOCTYPE html><svg id=s><a id=x></a></svg><a id=y></a>`)
	sel, err := onehtml.CompileSelector("svg|a", onehtml.WithNamespaces(map[string]string{"svg": onehtml.SVG.URI()}))
	if err != nil {
		t.Fatal(err)
	}
	var got []onehtml.Node
	for n := range sel.All(doc.Root()) {
		got = append(got, n)
	}
	if g := strings.Join(ids(got), " "); g != "x" {
		t.Errorf("svg|a: %q", g)
	}
	got, _ = doc.Select("*|a")
	if len(got) != 2 {
		t.Errorf("*|a: %d", len(got))
	}
}

func TestSpecificityAndPseudoElement(t *testing.T) {
	s := onehtml.MustCompileSelector("a#x.c, p::first-line")
	if s.Len() != 2 || s.Specificity(0) != (onehtml.Specificity{A: 1, B: 1, C: 1}) {
		t.Errorf("specificity %v", s.Specificity(0))
	}
	if s.PseudoElement(0) != "" || s.PseudoElement(1) != "first-line" {
		t.Errorf("pseudo-element %q %q", s.PseudoElement(0), s.PseudoElement(1))
	}
	doc := mustParse(t, `<p id=p>x</p><a id=x class=c>y</a>`)
	m := onehtml.NewMatcher()
	p, _ := doc.SelectFirst("p")
	if m.Matches(s, p) {
		t.Error("a selector ending in a pseudo-element must not match the element")
	}
	if !m.MatchesItem(s, 1, p) {
		t.Error("MatchesItem finds the originating element")
	}
}

// Nothing may recurse on document depth or go exponential on pathological
// combinator chains.
func TestHostileDocuments(t *testing.T) {
	const depth = 20000
	src := strings.Repeat("<div>", depth) + "<span id=x></span>"
	doc, err := onehtml.ParseBytes([]byte(src), onehtml.WithLimits(onehtml.Limits{MaxDepth: -1}))
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	for _, sel := range []string{
		"div div div div div div div div div div span",
		"div:has(span)",
		"div:has(> div > span)",
		"div ~ div ~ span",
		"div:nth-child(1):has(div div div div span)",
		strings.Repeat("div ", 40) + "em",
	} {
		got, err := doc.Select(sel)
		if err != nil {
			t.Fatalf("%s: %v", sel, err)
		}
		_ = got
	}
	if d := time.Since(start); d > 20*raceScale*time.Second {
		t.Errorf("took %v", d)
	}
	got, _ := doc.Select("div:has(span)")
	if len(got) != depth {
		t.Errorf("has: %d", len(got))
	}

	// Wide: a long run of siblings with sibling combinators and nth-child.
	var sb strings.Builder
	for i := 0; i < 50000; i++ {
		fmt.Fprintf(&sb, "<i class=c%d></i>", i%7)
	}
	wide := mustParse(t, sb.String())
	for _, sel := range []string{"i:nth-child(2n+1)", "i:nth-last-child(3)", "i:has(~ .c3)", "i.c1 ~ i.c2 ~ i.c3 ~ em", "i:nth-of-type(7n)"} {
		if _, err := wide.Select(sel); err != nil {
			t.Fatal(err)
		}
	}
}

// Select over a document big enough to switch the matcher to its cached modes
// must agree with matching each element on its own.
func TestCachedModesAgree(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 400; i++ {
		fmt.Fprintf(&sb, "<div id=d%d class=c%d><p class=k%d>x</p><span></span><p></p><em></em></div>", i, i%5, i%3)
	}
	doc := mustParse(t, sb.String())
	for _, src := range []string{
		"p:nth-child(2)", "p:nth-last-child(1)", "p:nth-of-type(2)", "div:has(.k1)", "div:has(~ .c2)", "span:has(+ p)",
		"div.c1 p ~ em", "div:not(:has(span)) p", ":is(div, p):nth-last-of-type(1)", "div:has(> p.k2 ~ em)",
	} {
		sel := onehtml.MustCompileSelector(src)
		var all []onehtml.Node
		for n := range sel.All(doc.Root()) {
			all = append(all, n)
		}
		var each []onehtml.Node
		for n := range doc.Root().Descendants() {
			if n.IsElement() && sel.Matches(n, onehtml.WithScope(doc.Root())) {
				each = append(each, n)
			}
		}
		if !slices.Equal(all, each) {
			t.Errorf("%s: All gives %d elements, per-element matching %d", src, len(all), len(each))
		}
	}
}
