package accessibility_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

func ExampleNode_Grid() {
	doc, _ := onehtml.ParseBytes([]byte(`<table><tr><th>Name<th colspan=2>Contact<tr><td id=c>Ann<td>a@x<td>555</table>`))
	tree, _ := accessibility.Tree(doc)
	for n := range doc.Root().Descendants() {
		if v, _ := n.Get("id"); v == "c" {
			ax, _ := tree.NodeFor(n)
			g, _ := ax.Grid()
			fmt.Println(g.RowIndex, g.ColIndex, g.RowSpan, g.ColSpan)
		}
	}
	// Output: 2 1 1 1
}
