package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

// Apply makes a list of edits atomically and returns a new snapshot; the
// document it started from is unchanged.
func ExampleDocument_Apply() {
	doc, _ := onehtml.ParseBytes([]byte(`<p id=a class=x>Hi</p>`))
	p := doc.Body().FirstChild()
	next, changes, err := doc.Apply(
		onehtml.SetAttribute(p, "class", "y"),
		onehtml.AppendHTML(p, "<b>there</b>"),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.Body().InnerHTML())
	fmt.Println(next.Body().InnerHTML())
	for c := range changes.With(onehtml.ChangeAttributes | onehtml.ChangeAdded) {
		fmt.Println(c.Node.Name(), c.Kind&onehtml.ChangeAttributes != 0, c.Kind&onehtml.ChangeAdded != 0)
	}
	// Output:
	// <p id="a" class="x">Hi</p>
	// <p id="a" class="y">Hi<b>there</b></p>
	// p true false
	// b false true
}

// An Editor builds up edits, node by node or from markup, and commits them
// as one snapshot. The change set says what a cascade or an accessibility
// tree has to refresh.
func ExampleEditor() {
	doc, _ := onehtml.ParseBytes([]byte(`<ul><li>one</li></ul>`))
	ed := doc.Edit()
	li, _ := ed.CreateElement("li", onehtml.HTML)
	txt, _ := ed.CreateText("two")
	_ = ed.AppendChild(li, txt)
	_ = ed.SetAttribute(li, "class", "new")
	_ = ed.AppendChild(doc.Body().FirstChild(), li)
	changes := ed.Commit()

	fmt.Println(ed.Document().Body().InnerHTML())
	for _, c := range changes.Changes {
		var kinds []string
		if c.Has(onehtml.ChangeChildren) {
			kinds = append(kinds, "children")
		}
		if c.Has(onehtml.ChangeAdded) {
			kinds = append(kinds, "added")
		}
		fmt.Println(c.Node.Name(), strings.Join(kinds, ","))
	}
	// Surviving nodes keep their index across snapshots.
	ul := ed.Document().NodeAt(doc.Body().FirstChild().Index())
	fmt.Println(ul.Name(), ul.Document() == ed.Document())
	// Output:
	// <ul><li>one</li><li class="new">two</li></ul>
	// ul children
	// li added
	// ul true
}

// Edited nodes keep the source ranges of the original text, so a lossless
// writer can tell what to rewrite.
func ExampleChangeSet_Affected() {
	src := `<p class=a>one</p><p>two</p>`
	doc, _ := onehtml.ParseBytes([]byte(src))
	_, cs, _ := doc.Apply(
		onehtml.SetAttribute(doc.Body().FirstChild(), "class", "b"),
		onehtml.RemoveNode(doc.Body().LastChild()),
	)
	for _, s := range cs.Affected {
		fmt.Printf("%q\n", src[s.Start:s.End])
	}
	// Output:
	// "<p class=a>"
	// "<p>two</p>"
}

// NewEditFile saves in-memory edits as an envelope whose targets are durable;
// Replay finds them again, here in a copy that has changed, and says how.
func ExampleNewEditFile() {
	page := `<div id="a">Hello</div><p>Para</p>`
	doc, _ := onehtml.ParseBytes([]byte(page))
	div := doc.Body().FirstChild()
	file, err := onehtml.NewEditFile(doc, []onehtml.Edit{
		onehtml.SetAttribute(div, "title", "t").WithMeta([]byte(`{"why": "demo"}`)),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(file.Edits[0].Target.Locator)

	// The same page with a paragraph added in front: the anchor no longer
	// holds, the locator and fingerprint still name the one element.
	later, _ := onehtml.ParseBytes([]byte(`<h1>New</h1>` + page))
	res := onehtml.Replay(later, file)
	fmt.Println(res.Outcomes, string(res.Document))
	d := res.Details[0]
	fmt.Println(d.UsedAnchor, d.PathMatched, d.Node.Name(), string(d.Meta))
	// Output:
	// #a
	// [applied] <h1>New</h1><div id="a" title="t">Hello</div><p>Para</p>
	// false false div {"why":"demo"}
}

// Locators name one element durably; Verify checks a selector names exactly
// one, and fingerprints compare what an element looked like.
func ExampleLocatorIndex_Verify() {
	doc, _ := onehtml.ParseBytes([]byte(`<div id="a"><p>x</p><p>y</p></div>`))
	p := doc.Body().FirstChild().FirstChild()
	ix := onehtml.NewLocatorIndex(doc)
	loc, _ := ix.Locator(p)
	fmt.Println(loc, ix.Verify(p, loc), ix.Verify(p, "p"))
	m := onehtml.ElementFingerprint(p).Compare(onehtml.ElementFingerprint(p.NextSibling()))
	fmt.Println(m.TagAndAttributes, m.Text, m.Path)
	fmt.Println(onehtml.IsGeneratedName("css-1x2y3z"), onehtml.IsGeneratedName("nav-link"))
	// Output:
	// #a > p:nth-of-type(1) true false
	// true false false
	// true false
}
