package onehtml_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
)

// The caller tells the cascade which media element is playing.
func ExampleStyleContext_playing() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>video:playing{outline:1px solid}</style><video id=v></video>`))
	v, _ := doc.SelectFirst("#v")
	idle := doc.Style().ComputedStyle(v)
	playing := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Playing: []onehtml.Node{v}}})).ComputedStyle(v)
	fmt.Println(idle.Get("outline-style"), playing.Get("outline-style"))
	// Output: none solid
}

// In forced colors mode the page's colours give way to system colors; the
// caller can supply the palette.
func ExampleStyleContext_forcedColors() {
	doc, _ := onehtml.ParseBytes([]byte(`<p id=p style="color:red;background:blue;box-shadow:0 0 4px red">x</p>`))
	p, _ := doc.SelectFirst("#p")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true, Lists: &onehtml.ContextLists{SystemColors: map[string]string{"CanvasText": "#ffffff", "Canvas": "#000000"}}})).ComputedStyle(p)
	fmt.Println(st.Get("color"), st.Get("background-color"), st.Get("box-shadow"))
	// Output: rgb(255, 255, 255) rgb(0, 0, 0) none
}
