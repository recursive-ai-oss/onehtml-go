package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

// Gap decoration lists are read as typed lists and assigned to the gaps of a
// layout: the list before repeat(auto, ...) takes the first gaps, the one after
// it the last, and the auto entries alternate between.
func ExampleComputedStyle_GapRules() {
	doc, _ := onehtml.Parse(strings.NewReader(`<div id=g style="display: grid;
	  column-rule: 2px solid gray, repeat(auto, 1px dashed red, 1px dotted blue), 4px double black">`))
	cs := doc.Style().ComputedStyle(doc.ElementByID("g"))
	fmt.Println(cs.Get("column-rule-width"))
	for i, r := range cs.GapRules(onehtml.GapColumn, 5) {
		fmt.Println(i, r.Width, r.Style, r.Color)
	}
	// Output:
	// 2px, repeat(auto, 1px, 1px), 4px
	// 0 2 solid rgb(128, 128, 128)
	// 1 1 dashed rgb(255, 0, 0)
	// 2 1 dotted rgb(0, 0, 255)
	// 3 1 dashed rgb(255, 0, 0)
	// 4 4 double rgb(0, 0, 0)
}

// Rule insets come as the four longhands of an axis.
func ExampleComputedStyle_GapRuleInsets() {
	doc, _ := onehtml.Parse(strings.NewReader(`<div id=g style="rule-inset: 4px 25% / overlap-join">`))
	in := doc.Style().ComputedStyle(doc.ElementByID("g")).GapRuleInsets(onehtml.GapRow)
	fmt.Println(in.CapStart.Px, in.CapEnd.Percent, in.JunctionStart.Join)
	// Output: 4 25 true
}
