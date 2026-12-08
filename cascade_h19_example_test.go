package onehtml_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
)

// An anchor function stays in the computed value as text, ready for a layout
// engine that knows where the anchors are.
func ExampleComputedStyle_Get_anchor() {
	doc, _ := onehtml.ParseBytes([]byte(`<div id=tip style="position:absolute; top:calc(anchor(--btn bottom) + 4px); min-width:anchor-size(--btn width)"></div>`))
	tip, _ := doc.SelectFirst("#tip")
	cs := doc.Style().ComputedStyle(tip)
	fmt.Println(cs.Get("top"))
	fmt.Println(cs.Get("min-width"))
	// Output:
	// calc(anchor(--btn bottom) + 4px)
	// anchor-size(--btn width)
}

// A @position-try rule is read by name; its declarations come with shorthands
// split into longhands.
func ExampleStyles_PositionTry() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>@position-try --above { bottom: anchor(top); margin-inline: 1px; color: red }</style><p id=p>`))
	rule, _ := doc.Style().PositionTry("--above")
	for _, d := range rule.Declarations {
		fmt.Println(d.Property + ": " + d.Value)
	}
	// Output:
	// bottom: anchor(top)
	// margin-inline-start: 1px
	// margin-inline-end: 1px
}

// line-clamp and -webkit-line-clamp set the same longhands, so the later one wins.
func ExampleComputedStyle_Get_lineClamp() {
	doc, _ := onehtml.ParseBytes([]byte(`<p id=p style="line-clamp: 2; -webkit-line-clamp: 4">`))
	p, _ := doc.SelectFirst("#p")
	cs := doc.Style().ComputedStyle(p)
	fmt.Println(cs.Get("max-lines"), cs.Get("continue"))
	// Output:
	// 4 -webkit-legacy
}
