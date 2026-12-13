package accessibility_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// An edit gives the next tree and the records a bridge to an assistive
// technology service applies: here one list item arrives. The positions of
// its siblings in the set changed too, but a change of position alone is not
// recorded; the bridge reads positions from the nodes.
func ExampleAXTree_UpdateWithChanges() {
	doc, _ := onehtml.Parse(strings.NewReader(`<ul id=u><li>a</li><li>b</li></ul>`))
	tree, _ := accessibility.Tree(doc)
	li, _ := doc.SelectFirst("li")

	_, cs, _ := doc.Apply(onehtml.InsertHTMLBefore(li, "<li>new</li>"))
	updated, changes, _ := tree.UpdateWithChanges(cs, nil)
	fmt.Println("incremental:", updated.UpdateInfo().Incremental)
	fmt.Println("added:", len(changes.AddedRoots), "removed:", len(changes.Removed))
	fmt.Println("child lists changed:", len(changes.ChildLists))
	fmt.Println("nodes with new properties:", len(changes.Changed))
	old, _ := updated.NodeFor(cs.New.NodeAt(li.Index()))
	pos, size, _ := old.Position()
	fmt.Println("first old item is now", pos, "of", size)
	// Output:
	// incremental: true
	// added: 1 removed: 0
	// child lists changed: 1
	// nodes with new properties: 0
	// first old item is now 2 of 3
}
