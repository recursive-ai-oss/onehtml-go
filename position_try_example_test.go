package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

func ExampleStyles_PositionTryFor() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>@position-try --f{position-area:right}</style>
<div id=a style="position-try-fallbacks:--f"></div>`))
	rule, ok := doc.Style().PositionTryFor(doc.ElementByID("a"), "--f")
	fmt.Println(ok, rule.Declarations[0].Property, rule.Declarations[0].Value)
	// Output:
	// true position-area right
}
