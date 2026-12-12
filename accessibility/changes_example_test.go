package accessibility_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// An edit gives the next tree and the records a bridge to an assistive
// technology service applies: here one list item arrives, its siblings'
// positions in the set change, and nothing else is read again.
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
	// Output:
	// incremental: true
	// added: 1 removed: 0
	// child lists changed: 1
	// nodes with new properties: 2
}
