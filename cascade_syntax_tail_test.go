package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// An @import still counts after rules the parser throws away: they were never
// rules, so nothing precedes it (CSS Cascade 4 section 2).
func TestImportAfterDroppedRules(t *testing.T) {
	for _, c := range []struct {
		name, before string
		want         bool
	}{
		{"nothing", "", true},
		{"charset", `@charset "utf-8";`, true},
		{"layer statement", "@layer a;", true},
		{"unknown at-rule", "@foo bar;", true},
		{"unknown at-rule with a block", "@foo { p { color: red } }", true},
		{"media without a block", "@media;", true},
		{"page without a block", "@page;", true},
		{"keyframes without a block", "@keyframes k;", true},
		{"invalid selector", "p! { color: red }", true},
		{"style rule", "b { color: red }", false},
		{"media block", "@media print { b { color: red } }", false},
		{"font-face", "@font-face { font-family: x }", false},
		{"layer block", "@layer a { b { color: red } }", false},
	} {
		doc, _ := onehtml.ParseBytes([]byte(`<style>` + c.before + `@import "a.css";</style><p id=p>x</p>`))
		var asked []string
		st := doc.Style(onehtml.WithStylesheetResolver(func(u string) ([]byte, bool) {
			asked = append(asked, u)
			return []byte("p{color:green}"), true
		}))
		got := st.ComputedStyle(byID(t, doc, "p")).Get("color") == "rgb(0, 128, 0)"
		if got != c.want || (len(asked) > 0) != c.want {
			t.Errorf("%s: import honoured %v, asked %v; want %v", c.name, got, asked, c.want)
		}
	}
}

// A url( left open at the end of the sheet closes at the end, so it still
// imports.
func TestImportUnterminatedURL(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>@import url(a.css</style><p id=p>x</p>`))
	st := doc.Style(onehtml.WithStylesheets(map[string]string{"a.css": "p{color:green}"}))
	if got := st.ComputedStyle(byID(t, doc, "p")).Get("color"); got != "rgb(0, 128, 0)" {
		t.Errorf("color %q", got)
	}
}

// counter() and counters() take a counter style name or symbols(): none, a
// string, a number, a CSS-wide keyword, default, a malformed symbols() and a
// trailing comma make the declaration invalid, so the earlier one stands.
func TestCounterFunctionStyleArgument(t *testing.T) {
	for _, c := range []struct {
		value string
		valid bool
	}{
		{"counter(x)", true},
		{"counter(x, upper-roman)", true},
		{`counter(x, symbols("a" "b"))`, true},
		{`counters(x, ".", lower-alpha)`, true},
		{`counters(x, ".")`, true},
		{"counter(x, none)", false},
		{`counter(x, "s")`, false},
		{"counter(x, 3)", false},
		{"counter(x, inherit)", false},
		{"counter(x, unset)", false},
		{"counter(x, default)", false},
		{"counter(x, decimal,)", false},
		{"counter(x, symbols(cyclic))", false},
		{"counter(x, symbols())", false},
		{`counters(x, ".", none)`, false},
		{`counters(x, ".",)`, false},
	} {
		doc, _ := onehtml.ParseBytes([]byte(`<style>p { content: "A"; content: ` + c.value + ` }</style><p id=p>x</p>`))
		got := doc.Style().ComputedStyle(byID(t, doc, "p")).Get("content") != `"A"`
		if got != c.valid {
			t.Errorf("content: %s: accepted %v, want %v", c.value, got, c.valid)
		}
	}
}

// overflow: overlay is accepted and computes as auto, in every overflow
// property.
func TestOverflowOverlay(t *testing.T) {
	for _, c := range []struct{ decl, x, y string }{
		{"overflow: overlay", "auto", "auto"},
		{"overflow: overlay hidden", "auto", "hidden"},
		{"overflow-x: overlay", "auto", "auto"},
		{"overflow-y: overlay", "auto", "auto"},
		{"overflow-block: overlay", "auto", "auto"},
		{"overflow-inline: overlay", "auto", "auto"},
		{"overflow: hidden; overflow-x: overlay", "auto", "hidden"},
	} {
		doc, _ := onehtml.ParseBytes([]byte(`<p id=p style="` + c.decl + `">x</p>`))
		st := doc.Style().ComputedStyle(byID(t, doc, "p"))
		if x, y := st.Get("overflow-x"), st.Get("overflow-y"); x != c.x || y != c.y {
			t.Errorf("%s: x %q y %q, want %q %q", c.decl, x, y, c.x, c.y)
		}
	}
}

// scroll-marker-group is none or a placement and a kind, in either order.
func TestScrollMarkerGroupGrammar(t *testing.T) {
	for _, c := range []struct{ value, want string }{
		{"none", "none"},
		{"before", "before"},
		{"links", "links"},
		{"tabs after", "after tabs"},
		{"before links", "before links"},
		{"before before", "none"},
		{"links tabs", "none"},
		{"before none", "none"},
		{"auto", "none"},
	} {
		doc, _ := onehtml.ParseBytes([]byte(`<div id=d style="scroll-marker-group: ` + c.value + `">x</div>`))
		if got := doc.Style().ComputedStyle(byID(t, doc, "d")).Get("scroll-marker-group"); got != c.want {
			t.Errorf("scroll-marker-group: %s = %q, want %q", c.value, got, c.want)
		}
	}
}

// A nested rule with an empty selector is dropped; it does not act as a rule
// for its parent.
func TestNestedRuleWithEmptySelector(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>div { { color: red } } p { color: blue; { color: red } }</style><div id=d>x</div><p id=p>y</p>`))
	st := doc.Style()
	if got := st.ComputedStyle(byID(t, doc, "d")).Get("color"); got != "rgb(0, 0, 0)" {
		t.Errorf("div color %q", got)
	}
	if got := st.ComputedStyle(byID(t, doc, "p")).Get("color"); got != "rgb(0, 0, 255)" {
		t.Errorf("p color %q", got)
	}
}

// A details or dialog element is open by its attribute and also when the host
// says so.
func TestOpenStateOfDetails(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>:open { color: green }</style><details id=a open></details><details id=b></details><details id=c></details>`))
	b := byID(t, doc, "b")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Open: []onehtml.Node{b}}}))
	for id, want := range map[string]string{"a": "rgb(0, 128, 0)", "b": "rgb(0, 128, 0)", "c": "rgb(0, 0, 0)"} {
		if got := st.ComputedStyle(byID(t, doc, id)).Get("color"); got != want {
			t.Errorf("#%s color %q, want %q", id, got, want)
		}
	}
}
