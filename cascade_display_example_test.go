package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

// A float computes to a block-level display, so Get("display") has lost the
// inner display type; SpecifiedDisplay keeps it.
func ExampleComputedStyle_SpecifiedDisplay() {
	doc, _ := onehtml.Parse(strings.NewReader(
		`<style>#f{float:left;display:inline-flex}</style><div id=f></div>`))
	f, _ := doc.SelectFirst("#f")
	cs := doc.Style().ComputedStyle(f)
	fmt.Println(cs.Get("display"), cs.SpecifiedDisplay())
	// Output: flex inline-flex
}
