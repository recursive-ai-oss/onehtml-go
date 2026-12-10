package onehtml_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
)

// The caller owns what the user typed, so it tells the cascade which controls
// show their placeholder and which are valid.
func ExampleFormStates_WithValid() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
input:invalid { color: red }
input:placeholder-shown { background-color: yellow }
</style><input id=a required placeholder=name>`))
	a, _ := doc.SelectFirst("#a")
	show := func(fs onehtml.FormStates) {
		cs := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Forms: fs})).ComputedStyle(a)
		fmt.Println(cs.Get("color"), cs.Get("background-color"))
	}
	show(onehtml.FormStates{})
	show(onehtml.FormStates{}.WithValid(a, true).WithPlaceholderShown(a, false))
	// Output:
	// rgb(255, 0, 0) rgb(255, 255, 0)
	// rgb(0, 0, 0) rgba(0, 0, 0, 0)
}

// A pseudo-element that appears starts its transition from the style the
// @starting-style rules give it.
func ExampleStyles_StartingPseudoStyle() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
div::before { content: "x"; opacity: 1 }
@starting-style { div::before { opacity: 0 } }
</style><div id=d></div>`))
	d, _ := doc.SelectFirst("#d")
	st := doc.Style()
	fmt.Println(st.PseudoStyle(d, "before").Get("opacity"), st.StartingPseudoStyle(d, "before").Get("opacity"))
	// Output: 1 0
}
