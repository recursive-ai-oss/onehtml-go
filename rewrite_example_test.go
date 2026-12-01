package onehtml_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
)

// Rewrite changes only the bytes an edit touches: the odd quoting, case and
// entities elsewhere in the page come back exactly as they were.
func ExampleRewrite() {
	src := `<P  CLASS = 'a'>caf&eacute;</P><p id=x>old</p>`
	doc, _ := onehtml.ParseBytes([]byte(src))
	p, _ := doc.SelectFirst("#x")
	res := onehtml.Rewrite(doc, []onehtml.Edit{
		onehtml.ReplaceText(p, "new"),
		onehtml.SetAttribute(p, "lang", "en"),
	})
	fmt.Println(res.Applied())
	fmt.Println(string(res.Document))
	// Output:
	// true
	// <P  CLASS = 'a'>caf&eacute;</P><p id=x lang='en'>new</p>
}

// A transaction applies all of its edits or none. An edit that does not fit
// its target is invalid, and the others are not attempted.
func ExampleRewrite_outcomes() {
	doc, _ := onehtml.ParseBytes([]byte(`<p id=a>x</p><br id=b>`))
	a, _ := doc.SelectFirst("#a")
	b, _ := doc.SelectFirst("#b")
	res := onehtml.Rewrite(doc, []onehtml.Edit{
		onehtml.SetAttribute(a, "title", "t"),
		onehtml.AppendHTML(b, "<i>no</i>"), // a void element has no content
	})
	fmt.Println(res.Outcomes, res.Document == nil)
	// Output:
	// [notAttempted invalid] true
}

// ReadEditFile reads the family's JSON edit format and Replay applies it,
// finding each target again by its locator and fingerprint.
func ExampleReplay() {
	const saved = `{"format":"onehtml-edits","version":1,"edits":[
	  {"op":"setAttribute","target":{"locator":"#a","fingerprint":{"tag":"p","attrs":{"id":"a"}}},"name":"class","value":"done"},
	  {"op":"remove","target":{"locator":"#gone","fingerprint":{"tag":"p"}}}]}`
	file, err := onehtml.ReadEditFile([]byte(saved))
	if err != nil {
		panic(err)
	}
	doc, _ := onehtml.ParseBytes([]byte(`<p id=a>x</p>`))
	res := onehtml.Replay(doc, file)
	fmt.Println(res.Outcomes)
	fmt.Println(res.Reasons[1])
	// Output:
	// [notAttempted stale]
	// the locator selects nothing
}

// A saved edit that finds its target applies; the envelope is written back
// as it was read.
func ExampleReadEditFile() {
	file, _ := onehtml.ReadEditFile([]byte(`{"format":"onehtml-edits","version":1,"edits":[{"op":"unwrap","target":{"locator":"b","fingerprint":{"tag":"b"}}}]}`))
	doc, _ := onehtml.ParseBytes([]byte(`<p><b>bold</b> text</p>`))
	res := onehtml.Replay(doc, file)
	fmt.Println(res.Outcomes[0], string(res.Document))
	_, err := onehtml.ReadEditFile([]byte(`{"format":"onehtml-edits","version":2}`))
	fmt.Println(err)
	// Output:
	// applied <p>bold text</p>
	// onehtml: edit file: "version" must be the number 1
}

// A stylesheet is edited as text: rules are addressed, declarations set, and
// the new bytes differ from the old ones only where the edit is.
func ExampleParseStylesheet() {
	css := "a { color: red }\n/* keep */\nb { margin: 0 }\n"
	sheet, _ := onehtml.ParseStylesheet([]byte(css), onehtml.WithSheetName("site.css"))
	var a onehtml.Rule
	for r := range sheet.Rules() {
		a = r
		break
	}
	res := onehtml.Rewrite(nil, []onehtml.Edit{onehtml.SetDeclaration(a, "color", "blue", true)})
	fmt.Print(string(res.Sheets[sheet]))
	// Output:
	// a { color: blue !important }
	// /* keep */
	// b { margin: 0 }
}

// SetStyle edits an element's style attribute declaration by declaration.
func ExampleSetStyle() {
	doc, _ := onehtml.ParseBytes([]byte(`<p style="color:red; margin:0">x</p>`))
	p, _ := doc.SelectFirst("p")
	res := onehtml.Rewrite(doc, []onehtml.Edit{
		onehtml.SetStyle(p, "color", "blue", false),
		onehtml.RemoveStyle(p, "margin"),
	})
	fmt.Println(string(res.Document))
	// Output:
	// <p style="color:blue;">x</p>
}
