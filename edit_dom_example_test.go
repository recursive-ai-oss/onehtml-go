package onehtml_test

import (
	"errors"
	"fmt"

	"recursiveai.org/go/onehtml"
)

// A fragment holds nodes until it is inserted; inserting it moves its
// children and leaves it empty. A refusal says why, in the DOM's terms.
func ExampleEditor_AppendChild() {
	doc, _ := onehtml.ParseBytes([]byte(`<ul id=u><li>one</li></ul>`))
	ed := doc.Edit()
	ul := doc.Body().FirstChild()
	frag, _ := ed.CreateFragment()
	for _, name := range []string{"li", "li"} {
		li, _ := ed.CreateElement(name, onehtml.HTML)
		_ = ed.AppendChild(frag, li)
	}
	if err := ed.AppendChild(ul, frag); err != nil {
		panic(err)
	}
	fmt.Println(ed.Pending().Body().InnerHTML())

	// A node cannot go into its own descendant.
	err := ed.AppendChild(ul.FirstChild(), ul)
	var ee *onehtml.EditError
	fmt.Println(errors.As(err, &ee), ee.Kind)
	// Output:
	// <ul id="u"><li>one</li><li></li><li></li></ul>
	// true hierarchy-request
}

// ReplaceChildren swaps all the children in one step, or changes nothing.
func ExampleEditor_ReplaceChildren() {
	doc, _ := onehtml.ParseBytes([]byte(`<div><p>a</p><p>b</p></div>`))
	ed := doc.Edit()
	div := doc.Body().FirstChild()
	text, _ := ed.CreateText("new")
	fmt.Println(ed.ReplaceChildren(div, text))
	fmt.Println(ed.Pending().Body().InnerHTML())

	// The document element is an ancestor of div: refused, nothing moves.
	err := ed.ReplaceChildren(div, doc.DocumentElement())
	fmt.Println(err != nil, ed.Pending().Body().InnerHTML())
	// Output:
	// <nil>
	// <div>new</div>
	// true <div>new</div>
}

// SetInnerHTML parses markup in the element's context, as the DOM's
// innerHTML setter does; ParseFragment gives the nodes without placing them.
func ExampleEditor_SetInnerHTML() {
	doc, _ := onehtml.ParseBytes([]byte(`<table><tr></tr></table><div>old</div>`))
	ed := doc.Edit()
	_ = ed.SetInnerHTML(doc.Body().LastChild(), `<b>new</b> text`)
	tr := doc.Body().FirstChild().FirstChild().FirstChild()
	cells, _ := ed.ParseFragment(`<td>1<td>2`, tr)
	_ = ed.AppendChild(tr, cells)
	fmt.Println(ed.Pending().Body().InnerHTML())
	// Output:
	// <table><tbody><tr><td>1</td><td>2</td></tr></tbody></table><div><b>new</b> text</div>
}

// Class helpers follow the DOM's classList; the attribute is rewritten only
// when the set of tokens changes.
func ExampleEditor_ToggleClass() {
	doc, _ := onehtml.ParseBytes([]byte(`<p class="a">x</p>`))
	ed := doc.Edit()
	p := doc.Body().FirstChild()
	_ = ed.AddClass(p, "b", "c")
	on, _ := ed.ToggleClass(p, "a")
	_, _ = ed.ToggleClass(p, "d", true)
	fmt.Println(on, ed.Pending().Body().InnerHTML())
	// Output:
	// false <p class="b c d">x</p>
}

// ToggleAttribute adds an empty attribute or removes it, or forces either.
func ExampleEditor_ToggleAttribute() {
	doc, _ := onehtml.ParseBytes([]byte(`<input>`))
	ed := doc.Edit()
	in := doc.Body().FirstChild()
	_, _ = ed.ToggleAttribute(in, "disabled")
	fmt.Println(ed.Pending().Body().InnerHTML())
	_, _ = ed.ToggleAttribute(in, "disabled", false)
	_, _ = ed.ToggleAttribute(in, "hidden", false)
	fmt.Println(ed.Pending().Body().InnerHTML())
	// Output:
	// <input disabled="">
	// <input>
}

// A limit refusal is an EditError of kind EditKindLimit that also matches
// ErrLimit.
func ExampleWithEditorLimits() {
	doc, _ := onehtml.ParseBytes([]byte(`<p>a</p>`))
	ed := doc.Edit(onehtml.WithEditorLimits(onehtml.EditorLimits{MaxAttributes: 1}))
	p := doc.Body().FirstChild()
	fmt.Println(ed.SetAttribute(p, "a", "1"))
	err := ed.SetAttribute(p, "b", "2")
	fmt.Println(errors.Is(err, onehtml.ErrLimit), err)
	// Output:
	// <nil>
	// true onehtml: setAttribute: too many attributes: onehtml: attributes limit of 1 exceeded
}

// Merge joins consecutive commits into their net effect: the attribute
// changed twice is one change, from its first value to its last.
func ExampleChangeSet_Merge() {
	doc, _ := onehtml.ParseBytes([]byte(`<p class="a" title="x">t</p>`))
	ed := doc.Edit()
	p := doc.Body().FirstChild()
	_ = ed.AddClass(p, "b")
	_ = ed.SetAttribute(p, "title", "y")
	first := ed.Commit()
	p = ed.Document().NodeAt(p.Index())
	_ = ed.SetAttribute(p, "title", "z")
	_ = ed.RemoveClass(p, "a")
	second := ed.Commit()

	net, _ := first.Merge(second)
	for _, c := range net.Changes {
		added, removed := c.Classes()
		fmt.Println("classes +", added, "-", removed)
		for _, a := range c.Attrs {
			if a.Name == "title" {
				fmt.Printf("title %q -> %q\n", a.Old, a.New)
			}
		}
	}
	fmt.Println(net.Impact())
	// Output:
	// classes + [b] - [a]
	// title "x" -> "z"
	// attributes
}

// InlineStyle lists the properties of a style attribute whose value changed.
func ExampleChange_InlineStyle() {
	doc, _ := onehtml.ParseBytes([]byte(`<p style="color: red; width: 1px">t</p>`))
	ed := doc.Edit()
	p := doc.Body().FirstChild()
	_ = ed.SetStyle(p, "color", "blue", false)
	_ = ed.RemoveStyle(p, "width")
	for _, c := range ed.Commit().Changes {
		for _, d := range c.InlineStyle() {
			fmt.Printf("%s: %q -> %q\n", d.Property, d.Old, d.New)
		}
	}
	// Output:
	// color: "red" -> "blue"
	// width: "1px" -> ""
}
