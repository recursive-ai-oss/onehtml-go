package onehtml_test

import (
	"runtime"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

func nestLimited(st *onehtml.Styles) bool {
	for _, d := range st.Diagnostics() {
		if d.Kind == onehtml.DiagLimit {
			return true
		}
	}
	return false
}

// Nested rules refer to their parent's selector list, so what is built and
// matched for them follows the text written, not the text it stands for, which
// doubles at every level here or repeats a long list for every rule.
func TestNestedSelectorsAreShared(t *testing.T) {
	var list []string
	for i := range 2000 {
		list = append(list, "x"+strings.Repeat("q", i%7))
	}
	for _, c := range []struct {
		name, css string
		limited   bool
	}{
		{"doubling", strings.Repeat(".a,.b{& .a,& .b{color:red;", 12) + strings.Repeat("}}", 12), false},
		{"doubling past the cap of a rule", strings.Repeat(".a,.b{& .a,& .b{color:red;", 16) + strings.Repeat("}}", 16), false},
		{"three in one compound", strings.Repeat("i{& & &{", 16) + "color:red" + strings.Repeat("}}", 16), false},
		{"long list, many rules", strings.Join(list, ",") + "{" + strings.Repeat("& i{color:red}", 4000) + "}", true},
		{"long list with a pseudo-element", "a::before," + strings.Join(list, ",") + "{" + strings.Repeat("& i{color:red}", 4000) + "}", true},
	} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		doc, st := styled(t, "<style>p{& i{color:lime}}"+c.css+"</style><div class=a><div class=b><i></i></div></div><p><i id=i>", onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "i")).Get("color"); got != "rgb(0, 255, 0)" {
			t.Errorf("%s: an ordinary nested rule gives color %q", c.name, got)
		}
		for n := range doc.Nodes() {
			if n.Kind() == onehtml.ElementNode {
				st.ComputedStyle(n)
			}
		}
		runtime.ReadMemStats(&after)
		if mb := (after.TotalAlloc - before.TotalAlloc) >> 20; mb > 100 {
			t.Errorf("%s: %d MB allocated", c.name, mb)
		}
		if nestLimited(st) != c.limited {
			t.Errorf("%s: limit diagnostic %v, want %v", c.name, !c.limited, c.limited)
		}
	}
}

// The sum is over the user and author sheets in the order they apply; the rule
// that goes over it and every nested rule after it are dropped.
func TestMaxNestedSelectorLength(t *testing.T) {
	// A parent of 4,001 units with a few rules under it, which come to far more
	// than four times the text. "& i" counts 3 + 4,001, "& b" under that
	// 3 + 4,004, and the user sheet's rule 3 + 1.
	parent := "#" + strings.Repeat("a", 4000)
	const user = "p{& i{margin-top:1px}}"
	page := "<style>" + parent + "{" + strings.Repeat("& u{}", 8) + "& i{color:lime}& i{padding-top:2px; & b{color:red}}& i{width:3px}}</style><div id=" + parent[1:] + "><i id=i><b id=b></b></i></div>"
	const first, rule, inner = 4, 4004, 4007
	for _, c := range []struct {
		limit                 int
		color, padding, width string
		inner, limited        bool
	}{
		{first + 11*rule + inner, "rgb(0, 255, 0)", "2px", "3px", true, false},
		{first + 11*rule + inner - 1, "rgb(0, 255, 0)", "2px", "auto", true, true},
		{first + 10*rule, "rgb(0, 255, 0)", "2px", "auto", false, true},
		{first + 9*rule - 1, "rgb(0, 0, 0)", "0px", "auto", false, true},
	} {
		doc, err := onehtml.ParseBytes([]byte(page))
		if err != nil {
			t.Fatal(err)
		}
		st := doc.Style(onehtml.WithUserStylesheet(user), onehtml.WithStyleLimits(onehtml.StyleLimits{MaxNestedSelectorLength: c.limit}))
		i := st.ComputedStyle(byID(t, doc, "i"))
		if i.Get("color") != c.color || i.Get("padding-top") != c.padding || i.Get("width") != c.width {
			t.Errorf("limit %d: color %s padding %s width %s", c.limit, i.Get("color"), i.Get("padding-top"), i.Get("width"))
		}
		if got := st.ComputedStyle(byID(t, doc, "b")).Get("color") == "rgb(255, 0, 0)"; got != c.inner {
			t.Errorf("limit %d: inner rule applies %v", c.limit, got)
		}
		if nestLimited(st) != c.limited {
			t.Errorf("limit %d: diagnostics %v", c.limit, st.Diagnostics())
		}
	}
}

// A limit under four times the CSS read does not apply, so that a large sheet
// of ordinary nesting is whole.
func TestNestedSelectorLimitGrowsWithTheSheet(t *testing.T) {
	css := "#a{" + strings.Repeat("& i{color:red}", 100) + "& i{color:lime}}"
	doc, err := onehtml.ParseBytes([]byte("<style>" + css + "</style><div id=a><i id=i></i></div>"))
	if err != nil {
		t.Fatal(err)
	}
	st := doc.Style(onehtml.WithStyleLimits(onehtml.StyleLimits{MaxNestedSelectorLength: 1}))
	if got := st.ComputedStyle(byID(t, doc, "i")).Get("color"); got != "rgb(0, 255, 0)" || nestLimited(st) {
		t.Errorf("color %q, diagnostics %v", got, st.Diagnostics())
	}
}
