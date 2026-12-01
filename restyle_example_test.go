package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

// Follow edits: an edit gives a new snapshot and a change set, and Restyle
// turns the styles of the old snapshot into the styles of the new one,
// computing again only what the edit can have reached. The result equals a
// fresh Document.Style. A class change reaches the element, and from there
// only as far as some selector of the page looks.
func ExampleStyles_Restyle() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleStyled))
	styles := doc.Style(onehtml.StyleContext{})
	note, _ := doc.SelectFirst("#n")
	fmt.Println(styles.ComputedStyle(note).Get("color"))

	next, changes, _ := doc.Apply(onehtml.SetAttribute(note, "class", ""))
	styles, _ = styles.Restyle(changes)
	note = next.NodeAt(note.Index()) // a node keeps its index in later snapshots
	fmt.Println(styles.ComputedStyle(note).Get("color"))
	// Output:
	// rgb(0, 0, 0)
	// rgb(51, 51, 51)
}
