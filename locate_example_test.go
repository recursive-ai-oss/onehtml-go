package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

// Saved edits name their targets by locator, fingerprint and anchor. A
// LocatorIndex makes the locator of an element that is unique in the document;
// MarshalEditFile writes the envelope, always with the same bytes for the same
// edits.
func ExampleLocatorIndex() {
	doc, _ := onehtml.ParseBytes([]byte(`<ul><li id=a>one</li><li>two</li></ul>`))
	ix := onehtml.NewLocatorIndex(doc)
	second := doc.Body().FirstChild().LastChild()
	loc, ok := ix.Locator(second)
	fmt.Println(loc, ok)
	target, _ := ix.Target(second)

	edit := onehtml.SavedEdit{Op: "setAttribute", Target: target, Name: "class", Value: "last"}
	edit.Set(onehtml.MemberName | onehtml.MemberValue)
	file := &onehtml.EditFile{Edits: []onehtml.SavedEdit{edit}}
	saved := onehtml.MarshalEditFile(file)
	fmt.Println(strings.HasPrefix(string(saved), `{"format":"onehtml-edits","version":1,"edits":[{"op":"setAttribute"`))

	// The envelope finds its target again on a copy of the page.
	again, _ := onehtml.ReadEditFile(saved)
	res := onehtml.Replay(doc, again)
	fmt.Println(res.Outcomes[0], string(res.Document))
	// Output:
	// ul > li:nth-of-type(2) true
	// true
	// applied <ul><li id=a>one</li><li class="last">two</li></ul>
}

// MarshalEditFile and ReadEditFile are inverses: what was read is written back
// as compact JSON in the format's fixed member order.
func ExampleMarshalEditFile() {
	file, _ := onehtml.ReadEditFile([]byte(`{ "version": 1, "format": "onehtml-edits",
	  "edits": [ {"op": "remove", "target": {"locator": "#gone"}} ] }`))
	fmt.Println(string(onehtml.MarshalEditFile(file)))
	// Output:
	// {"format":"onehtml-edits","version":1,"edits":[{"op":"remove","target":{"locator":"#gone"}}]}
}

// A resolver answers for every linked or imported sheet by its absolute URL,
// and can serve them from anywhere the caller has them: a map, a cache, a
// bundle. The library calls it and never fetches.
func ExampleWithStylesheetResolver() {
	doc, _ := onehtml.ParseBytes([]byte(`<link rel=stylesheet href=/a.css><p id=p>x</p>`))
	var asked []string
	styles := doc.Style(
		onehtml.WithBaseURL("https://example.com/"),
		onehtml.WithStylesheetResolver(func(url string) ([]byte, bool) {
			asked = append(asked, url)
			if strings.HasSuffix(url, "/a.css") {
				return []byte(`@import "b.css"; p { color: green }`), true
			}
			return []byte(`p { background-color: yellow }`), true
		}))
	p, _ := doc.SelectFirst("#p")
	cs := styles.ComputedStyle(p)
	fmt.Println(cs.Get("color"), cs.Get("background-color"))
	fmt.Println(asked)
	// Output:
	// rgb(0, 128, 0) rgb(255, 255, 0)
	// [https://example.com/a.css https://example.com/b.css]
}
