package accessibility_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// Any element can be a live region, and what is inside it belongs to it.
func ExampleNode_LiveRegion() {
	doc, _ := onehtml.ParseBytes([]byte(`<div aria-live=polite aria-busy=true><span id=msg>Saved</span></div>`))
	tree, _ := accessibility.Tree(doc)
	msg, _ := doc.SelectFirst("#msg")
	n, _ := tree.NodeFor(msg)
	r, ok := n.LiveRegion()
	fmt.Println(ok, r.Live, r.Atomic, r.Relevant, n.ContainerBusy())
	// Output: true polite false additions text true
}
