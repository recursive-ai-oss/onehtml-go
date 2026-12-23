package onehtml_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
)

// A popover stays hidden until the host says it is showing.
func ExampleStyleContext_popoverOpen() {
	doc, _ := onehtml.ParseBytes([]byte(`<div id=menu popover>Menu</div>`))
	menu, _ := doc.SelectFirst("#menu")
	fmt.Println(doc.Style().ComputedStyle(menu).Get("display"))
	showing := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{PopoverOpen: []onehtml.Node{menu}}}))
	fmt.Println(showing.ComputedStyle(menu).Get("display"))
	// Output:
	// none
	// block
}
