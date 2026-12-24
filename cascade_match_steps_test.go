package onehtml_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// styleAll styles every element of a page under a limit on matching work.
func styleAll(t *testing.T, page string, steps int) (*onehtml.Document, *onehtml.Styles) {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	st := doc.Style(onehtml.WithStyleLimits(onehtml.StyleLimits{MaxMatchSteps: steps}))
	for n := range doc.Nodes() {
		if n.Kind() == onehtml.ElementNode {
			st.ComputedStyle(n)
		}
	}
	return doc, st
}

// The work of matching follows the size of the page: what an element finds
// above or before it serves the next one, rules with the same left part share
// it, and equal selectors in a row are answered once. Matching every element
// on its own would take thousands of times the steps allowed here.
func TestMatchingWorkIsShared(t *testing.T) {
	var classes strings.Builder
	for i := range 200 {
		classes.WriteString("x div div div p.c" + strings.Repeat("a", i%3+1) + "{color:red}")
	}
	var names strings.Builder
	for i := range 100 {
		fmt.Fprintf(&names, "@container n%d (width>1px){div{color:red}}", i)
	}
	for _, c := range []struct {
		name, page string
		steps      int
	}{
		{"sibling chain", "<style>p~p~b{color:red}</style>" + strings.Repeat("<p></p>", 4000) + strings.Repeat("<b></b>", 4000), 100_000},
		{"sibling chain that fails", "<style>x+a" + strings.Repeat("~a", 50) + "{color:red}</style>" + strings.Repeat("<a></a>", 2000), 1_000_000},
		{"descendant chain that fails", "<style>x" + strings.Repeat(" div", 8) + "{color:red}</style>" + strings.Repeat("<div>", 4000), 600_000},
		{"child and descendant chain", "<style>x" + strings.Repeat(" > div div", 20) + "{color:red}</style>" + strings.Repeat("<div>", 1000), 500_000},
		{"shared left part", "<style>" + classes.String() + "</style>" + strings.Repeat("<div>", 200) + strings.Repeat("<p class='ca caa caaa'></p>", 500), 1_500_000},
		{"nth-child of", "<style>" + strings.Repeat("a:nth-child(2n+1 of .c){color:red}", 50) + "</style>" + strings.Repeat("<a class=c></a>", 4000), 800_000},
		{"has a later sibling", "<style>a:has(~b~x){color:red}</style>" + strings.Repeat("<a></a><b></b>", 4000), 200_000},
		{"has a descendant", "<style>div:has(div div > x){color:red}</style>" + strings.Repeat("<div>", 2000), 200_000},
		{"containers no element names", "<style>" + names.String() + "</style>" + strings.Repeat("<div>", 1000), 400_000},
		{"long list of a nested parent", "<style>" + numbered(".n%d,", 3999) + ".z{& b{color:red}}</style>" + strings.Repeat("<p><b class=n7></b></p>", 1000), 100_000},
		{"long :is list", "<style>:is(" + numbered("#i%d,em.c%[1]d,", 2000) + "q){color:red}</style>" + strings.Repeat("<p class=c1 id=i2></p>", 2000), 100_000},
		{"list of one selector repeated", "<style>" + strings.Repeat("b,", 4000) + "b{& i{color:red}}</style>" + strings.Repeat("<b><i></i></b>", 1000), 100_000},
	} {
		_, st := styleAll(t, c.page, c.steps)
		if d := st.Diagnostics(); len(d) != 0 {
			t.Errorf("%s: more than %d steps: %v", c.name, c.steps, d)
		}
	}
}

func TestMaxMatchSteps(t *testing.T) {
	page := "<style>p{color:lime}p{margin-top:1px}</style><p id=a></p><p id=b></p><p id=c style=width:2px></p>"
	// Each p takes a rule tried, its compound tested, and a second rule with
	// the same selector tried.
	for _, c := range []struct {
		steps int
		full  string // the elements that keep the page's rules
	}{{0, "abc"}, {9, "abc"}, {8, "ab"}, {5, "a"}, {1, ""}} {
		doc, st := styleAll(t, page, c.steps)
		for _, id := range []string{"a", "b", "c"} {
			cs := st.ComputedStyle(byID(t, doc, id))
			full := strings.Contains(c.full, id)
			if (cs.Get("color") == "rgb(0, 255, 0)") != full || (cs.Get("margin-top") == "1px") != full {
				t.Errorf("limit %d, #%s: color %s margin-top %s", c.steps, id, cs.Get("color"), cs.Get("margin-top"))
			}
			// The user agent sheet and the style attribute still apply.
			if cs.Get("display") != "block" || id == "c" && cs.Get("width") != "2px" {
				t.Errorf("limit %d, #%s: display %s width %s", c.steps, id, cs.Get("display"), cs.Get("width"))
			}
		}
		if got := len(st.Diagnostics()) == 1; got != (c.full != "abc") {
			t.Errorf("limit %d: diagnostics %v", c.steps, st.Diagnostics())
		}
	}
}

// Styles computed past the limit lack rules, so a restyle keeps none of them.
func TestMaxMatchStepsRestyle(t *testing.T) {
	doc, st := styleAll(t, "<style>p{color:lime}</style><p id=a></p><p id=b></p>", 3)
	if got := st.ComputedStyle(byID(t, doc, "b")).Get("color"); got == "rgb(0, 255, 0)" || len(st.Diagnostics()) != 1 {
		t.Fatalf("color %s, diagnostics %v", got, st.Diagnostics())
	}
	hover := st.WithContext(onehtml.StyleContext{Hover: byID(t, doc, "b")})
	if got := hover.ComputedStyle(byID(t, doc, "b")).Get("color"); got != "rgb(0, 255, 0)" || len(hover.Diagnostics()) != 0 {
		t.Errorf("restyled: color %s, diagnostics %v", got, hover.Diagnostics())
	}
}

// A cancelled context stops the page's rules at once, says so, and can be
// replaced for the styles that follow.
func TestStyleCancel(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte("<style>p{color:lime}</style><p id=a></p><p id=b></p>"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	st := doc.Style(onehtml.WithStyleCancel(ctx))
	a := st.ComputedStyle(byID(t, doc, "a"))
	if a.Get("color") == "rgb(0, 255, 0)" || a.Get("display") != "block" {
		t.Errorf("color %s display %s", a.Get("color"), a.Get("display"))
	}
	if d := st.Diagnostics(); len(d) != 1 || d[0].Kind != onehtml.DiagLimit || !strings.Contains(d[0].Message, "cancelled") {
		t.Errorf("diagnostics %v", d)
	}
	st.SetCancel(context.Background())
	next := st.WithContext(onehtml.StyleContext{Hover: byID(t, doc, "b")})
	if got := next.ComputedStyle(byID(t, doc, "a")).Get("color"); got != "rgb(0, 255, 0)" || len(next.Diagnostics()) != 0 {
		t.Errorf("after SetCancel: color %s, diagnostics %v", got, next.Diagnostics())
	}
}

// A pseudo-element of a selector with an invalid item in a forgiving list is
// read without it (Selectors 4, section 18.1).
func TestInvalidItemBeforePseudoElement(t *testing.T) {
	doc, st := styled(t, "<style>div:hover:is(.n, ::nope)::before{content:'x'} div:is(.n, ::nope)::after{content:'y'}</style><div id=d class=n></div>", onehtml.StyleContext{})
	d := byID(t, doc, "d")
	if got := st.PseudoStyle(d, "before"); got != nil && got.Get("content") == `"x"` {
		t.Error("::before applies without hover")
	}
	if got := st.PseudoStyle(d, "after"); got == nil || got.Get("content") != `"y"` {
		t.Errorf("::after: %v", got)
	}
	hover := st.WithContext(onehtml.StyleContext{Hover: d})
	if got := hover.PseudoStyle(d, "before"); got == nil || got.Get("content") != `"x"` {
		t.Errorf("::before under hover: %v", got)
	}
}

// A container is found wherever it is declared, also one that appears after
// other elements have asked for its name.
func TestContainerNameFoundLater(t *testing.T) {
	doc, st := styled(t, `<style>@container side (width>1px){p{color:lime}} .s{container: side / inline-size}</style><div><p id=a></p></div><div class=s><div><p id=b></p></div></div>`,
		onehtml.StyleContext{Containers: allContainers(100)})
	if got := st.ComputedStyle(byID(t, doc, "a")).Get("color"); got == "rgb(0, 255, 0)" {
		t.Errorf("#a: %s", got)
	}
	if got := st.ComputedStyle(byID(t, doc, "b")).Get("color"); got != "rgb(0, 255, 0)" {
		t.Errorf("#b: %s", got)
	}
}

type allContainers float64

func (a allContainers) ContainerSize(onehtml.Node) (float64, float64, bool) {
	return float64(a), float64(a), true
}

func numbered(format string, n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, format, i)
	}
	return b.String()
}
