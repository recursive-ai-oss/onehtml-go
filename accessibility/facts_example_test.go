package accessibility_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// Layout facts are a Chrome DOMSnapshot capture of the same page. They let the
// tree make choices that depend on layout: here the capture has no box for the
// empty div, so the tree leaves it out. A capture of another document is an
// error.
func ExampleParseFacts() {
	const snapshot = `{"documents":[{
	  "nodes":{"parentIndex":[-1,0,1,1,3],"nodeType":[9,1,1,1,1],"nodeName":[0,1,2,3,4],"nodeValue":[-1,-1,-1,-1,-1],"backendNodeId":[1,2,3,4,5]},
	  "layout":{"nodeIndex":[1,3],"styles":[[],[]],"bounds":[[0,0,100,100],[0,0,100,100]],"text":[-1,-1]},
	  "textBoxes":{"layoutIndex":[]}}],
	  "strings":["#document","HTML","HEAD","BODY","DIV"]}`
	facts, err := accessibility.ParseFacts([]byte(snapshot), nil)
	if err != nil {
		panic(err)
	}
	doc, _ := onehtml.ParseBytes([]byte(`<div></div>`))
	plain, _ := accessibility.Tree(doc)
	withFacts, err := accessibility.Tree(doc, accessibility.WithFacts(facts))
	fmt.Println(plain.Len(), withFacts.Len(), err)

	other, _ := onehtml.ParseBytes([]byte(`<p>not the captured page</p>`))
	_, err = accessibility.Tree(other, accessibility.WithFacts(facts))
	fmt.Println(err != nil)
	// Output:
	// 4 3 <nil>
	// true
}
