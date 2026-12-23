package onehtml_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
)

// A page cannot tell which links were visited, so the ordinary style never
// shows it; a renderer asks for the visited style of a link and paints only
// the colours from it.
func ExampleStyles_VisitedStyle() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>a:link { color: blue } a:visited { color: purple }</style>
<a id=seen href="/a">a</a>`))
	seen, _ := doc.SelectFirst("#seen")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Visited: []onehtml.Node{seen}}}))
	fmt.Println(st.ComputedStyle(seen).Get("color"))
	fmt.Println(st.VisitedStyle(seen).Get("color"))
	// Output:
	// rgb(0, 0, 255)
	// rgb(128, 0, 128)
}

// The host feeds the scroll targets that are current and the scroll buttons
// that cannot scroll.
func ExampleScrollButton() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
div::scroll-button(*) { content: "v" }
div::scroll-button(*):disabled { opacity: 0.4 }
a:target-current::scroll-marker { color: red }
</style><div id=box><a id=one>1</a></div>`))
	box, _ := doc.SelectFirst("#box")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{DisabledScrollButtons: []onehtml.ScrollButton{{Element: box, Direction: "up"}}}}))
	fmt.Println(st.PseudoStyle(box, "scroll-button(up)").Get("opacity"))
	fmt.Println(st.PseudoStyle(box, "scroll-button(down)").Get("opacity"))
	// Output:
	// 0.4
	// 1
}

// Several elements can be the current scroll target at once, one for each
// scroll marker group.
func ExampleStyleContext_targetCurrent() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>a:target-current { font-weight: bold }</style><a id=a>1</a><a id=b>2</a>`))
	a, _ := doc.SelectFirst("#a")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{TargetCurrent: []onehtml.Node{a}}}))
	b, _ := doc.SelectFirst("#b")
	fmt.Println(st.ComputedStyle(a).Get("font-weight"), st.ComputedStyle(b).Get("font-weight"))
	// Output: 700 400
}

// :optimum, :suboptimum and :even-less-good tell the region of a meter.
func ExampleNode_Matches_meter() {
	doc, _ := onehtml.ParseBytes([]byte(`<meter id=m min=0 max=100 low=30 high=70 optimum=10 value=90></meter>`))
	m, _ := doc.SelectFirst("#m")
	for _, sel := range []string{":optimum", ":suboptimum", ":even-less-good"} {
		ok, _ := m.Matches(sel)
		fmt.Println(sel, ok)
	}
	// Output:
	// :optimum false
	// :suboptimum false
	// :even-less-good true
}
