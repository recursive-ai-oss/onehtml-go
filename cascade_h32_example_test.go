package onehtml_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
)

// The starting style holds the rules inside @starting-style, which a
// renderer transitions from when an element first appears.
func ExampleStyles_StartingStyle() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
#card { opacity: 1; transition: opacity 1s }
@starting-style { #card { opacity: 0 } }
</style><div id=card></div>`))
	st := doc.Style()
	card, _ := doc.SelectFirst("#card")
	fmt.Println(st.ComputedStyle(card).Get("opacity"), st.StartingStyle(card).Get("opacity"))
	// Output: 1 0
}

// A view transition pseudo-element is styled by name and class.
func ExampleStyles_PseudoStyle_viewTransition() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
::view-transition-group(*.card) { animation-duration: 2s }
</style>`))
	st := doc.Style()
	root, _ := doc.SelectFirst(":root")
	fmt.Println(st.PseudoStyle(root, "view-transition-group(hero.card)").Get("animation-duration"))
	fmt.Println(st.PseudoStyle(root, "view-transition-group(hero)").Get("animation-duration"))
	// Output:
	// 2s
	// 0s
}
