package onehtml_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
)

// A computed color cannot tell a system color keyword from a value that
// merely inherited the same color; Specified can.
func ExampleComputedStyle_Specified() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>#a{color:CanvasText} #b{color:inherit}</style><p id=a>x</p><p id=b>y</p>`))
	st := doc.Style()
	for _, id := range []string{"a", "b"} {
		n, _ := doc.SelectFirst("#" + id)
		sp := st.ComputedStyle(n).Specified("color")
		fmt.Printf("%s %v %q %q\n", id, sp.Kind == onehtml.SpecifiedSystemColor, sp.SystemColor, sp.Keyword)
	}
	// Output:
	// a true "canvastext" ""
	// b false "" "inherit"
}
