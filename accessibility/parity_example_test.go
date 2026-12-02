package accessibility_test

import (
	"bytes"
	"fmt"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// The relations of an element name other elements by ID; an ID that names
// nothing is listed as broken.
func ExampleNode_Relations() {
	doc, _ := onehtml.ParseBytes([]byte(`<input id=a aria-describedby="hint nope"><p id=hint>Six digits</p>`))
	tree, _ := accessibility.Tree(doc)
	input := doc.Root().Descendants()
	for n := range input {
		if n.Is("input") {
			ax, _ := tree.NodeFor(n)
			for _, r := range ax.Relations() {
				for _, target := range r.Targets {
					fmt.Println(r.Kind, "->", target.Name(), target.TextContent())
				}
				fmt.Println("broken:", r.Broken)
			}
		}
	}
	// Output:
	// describedby -> p Six digits
	// broken: [nope]
}

// Keyboard focus: a positive tabindex goes first, then document order.
func ExampleAXTree_FocusOrder() {
	doc, _ := onehtml.ParseBytes([]byte(`<a href=1>one</a><button>two</button><div tabindex=1>three</div>`))
	tree, _ := accessibility.Tree(doc)
	for el := range tree.FocusOrder() {
		fmt.Println(el.Name(), el.TextContent())
	}
	// Output:
	// div three
	// a one
	// button two
}

// The role layer reports how a role was reached and what is wrong with the
// role and aria attributes.
func ExampleAXTree_ElementRole() {
	doc, _ := onehtml.ParseBytes([]byte(`<div role="bogus button" aria-checked=true>x</div>`))
	tree, _ := accessibility.Tree(doc)
	for el := range doc.Root().Descendants() {
		if el.Is("div") {
			r := tree.ElementRole(el)
			fmt.Println(r.Role, r.Origin, r.Explicit)
			for _, d := range r.Diagnostics {
				fmt.Println(d.Kind, d.Attribute)
			}
		}
	}
	// Output:
	// button explicit button
	// invalid-role-token role
	// unsupported-attribute aria-checked
}

// The export has Chrome's getFullAXTree shape under a schema name.
func ExampleAXTree_WriteChromeJSON() {
	doc, _ := onehtml.ParseBytes([]byte(`<button>Go</button>`))
	tree, _ := accessibility.Tree(doc)
	var buf bytes.Buffer
	_ = tree.WriteChromeJSON(&buf)
	fmt.Println(buf.Len() > 0, bytes.HasPrefix(buf.Bytes(), []byte(`{"schema":"onehtml-ax/1"`)))
	// Output: true true
}

// Mapping a snapshot onto the page gives the layout box of each element.
func ExampleFacts_Map() {
	facts, err := accessibility.ParseFacts([]byte(factsSnap), nil)
	if err != nil {
		panic(err)
	}
	doc, _ := onehtml.ParseBytes([]byte(`<body id=x>hi`))
	m, err := facts.Map(doc)
	if err != nil {
		panic(err)
	}
	for el := range doc.Root().Descendants() {
		if el.Is("body") {
			nf, _ := m.Node(el)
			fmt.Println(nf.HasLayout, nf.BorderBox)
		}
	}
	fmt.Println(m.Accounting().IsComplete)

	// A page that is not the captured one is refused, with a reason.
	other, _ := onehtml.ParseBytes([]byte(`<body id=x>ho`))
	_, err = facts.Map(other)
	fmt.Println(err)
	// Output:
	// true [1 2 30 40]
	// true
	// accessibility: a text node differs from the snapshot's
}

// Background samples attach measured colours to elements by node id.
func ExampleParseBackgroundSamples() {
	facts, _ := accessibility.ParseFacts([]byte(factsSnap), nil)
	doc, _ := onehtml.ParseBytes([]byte(`<body id=x>hi`))
	m, _ := facts.Map(doc)
	bs, err := accessibility.ParseBackgroundSamples([]byte(`{"format":"onehtml-background-samples","version":1,
	  "samples":[{"backendNodeId":4,"median":"#003366"}]}`))
	if err != nil {
		panic(err)
	}
	m, applied, unmatched, _ := m.WithBackgroundSamples(bs)
	for el := range doc.Root().Descendants() {
		if el.Is("body") {
			nf, _ := m.Node(el)
			fmt.Println(applied, unmatched, nf.Background.Median)
		}
	}
	// Output: 1 0 {0 51 102 1}
}
