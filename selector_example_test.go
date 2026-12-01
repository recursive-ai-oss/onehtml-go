package onehtml_test

import (
	"errors"
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

const exampleHTML = `<ul id=menu><li class=on><a href=/a>A</a><li><a href=/b>B</a><li class=on><a>C</a></ul>`

// The happy path: select with a selector string.
func ExampleDocument_Select() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleHTML))
	links, err := doc.Select("li.on > a[href]")
	if err != nil {
		panic(err)
	}
	for _, a := range links {
		href, _ := a.Get("href")
		fmt.Println(a.TextContent(), href)
	}
	// Output:
	// A /a
}

// Compile once, query many times; the selector is immutable and shareable.
func ExampleSelector_All() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleHTML))
	sel := onehtml.MustCompileSelector("li:nth-child(odd) a")
	for a := range sel.All(doc.Root()) {
		fmt.Println(a.TextContent())
	}
	// Output:
	// A
	// C
}

func ExampleNode_Closest() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleHTML))
	a, _ := doc.SelectFirst("a:not([href])")
	li, _ := a.Closest("li")
	menu, _ := a.Closest("ul#menu")
	fmt.Println(li.Name(), li.Has("class"), menu.Name())
	// Output:
	// li true ul
}

func ExampleNode_Matches() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleHTML))
	li, _ := doc.SelectFirst("li")
	ok, _ := li.Matches(":is(.on, .off):has(> a[href])")
	fmt.Println(ok)
	// Output: true
}

// :scope is the element the query starts from.
func ExampleNode_Select() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleHTML))
	menu, _ := doc.SelectFirst("#menu")
	items, _ := menu.Select(":scope > li")
	fmt.Println(len(items))
	// Output: 3
}

// Selectors that do not parse are errors, never silent mismatches.
func ExampleCompileSelector() {
	_, err := onehtml.CompileSelector("li >")
	fmt.Println(errors.Is(err, onehtml.ErrSelectorSyntax))
	sel, _ := onehtml.CompileSelector("A#x > .y:not(b)")
	fmt.Println(sel, sel.Specificity(0))
	// Output:
	// true
	// A#x > .y:not(b) {1 1 2}
}

// The hover, focus and active states come from the caller.
func ExampleWithState() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleHTML))
	second, _ := doc.SelectFirst("li:nth-child(2)")
	hovered, _ := doc.Select("li:hover", onehtml.WithState(func(n onehtml.Node, s onehtml.InteractionState) bool {
		return n == second && s == onehtml.StateHover
	}))
	fmt.Println(len(hovered))
	// Output: 1
}

func ExampleWithTargetFragment() {
	doc, _ := onehtml.Parse(strings.NewReader(`<h2 id=intro>Intro</h2><h2 id=usage>Usage</h2>`))
	t, _ := doc.SelectFirst(":target", onehtml.WithTargetFragment("usage"))
	fmt.Println(t.TextContent())
	// Output: Usage
}

// The cascade drives a Matcher: one complex selector at a time, with its
// specificity, and the pseudo-element it ends in.
func ExampleMatcher() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleHTML))
	sel := onehtml.MustCompileSelector("li.on::marker, li")
	li, _ := doc.SelectFirst("li")
	m := onehtml.NewMatcher()
	for i := 0; i < sel.Len(); i++ {
		fmt.Printf("%q matches=%v specificity=%v\n", sel.PseudoElement(i), m.MatchesItem(sel, i, li), sel.Specificity(i))
	}
	// Output:
	// "marker" matches=true specificity={0 1 2}
	// "" matches=true specificity={0 0 1}
}
