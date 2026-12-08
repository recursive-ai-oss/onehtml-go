package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

// WithXML marks XHTML read by the HTML algorithm: attribute names keep their
// case and are matched exactly, attr() included.
func ExampleWithXML() {
	const page = `<style>#x{width: attr(data-W px, 1px)}</style><div id=x data-w="10">`
	for _, xml := range []bool{false, true} {
		doc, _ := onehtml.Parse(strings.NewReader(page), onehtml.WithXML(xml))
		x := doc.ElementByID("x")
		fmt.Println(doc.XML(), doc.Style().ComputedStyle(x).Get("width"))
	}
	// Output:
	// false 10px
	// true 1px
}

// ::scroll-button() styles are read by direction; '*' styles all four, and a
// physical direction reaches the flow-relative one it stands for.
func ExampleStyles_PseudoStyle_scrollButton() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>
	  div::scroll-button(*) { content: "o"; color: gray }
	  div::scroll-button(block-end) { color: red }
	</style><div id=d>`))
	d := doc.ElementByID("d")
	st := doc.Style()
	for _, dir := range []string{"down", "block-start"} {
		fmt.Println(dir, st.PseudoStyle(d, "scroll-button("+dir+")").Get("color"))
	}
	// Output:
	// down rgb(255, 0, 0)
	// block-start rgb(128, 128, 128)
}

// light-dark() chooses between images by the colour scheme in use.
func ExampleStyleContext_darkImages() {
	const page = `<div id=d style="color-scheme: light dark; background-image: light-dark(url(day.png), url(night.png))">`
	for _, dark := range []bool{false, true} {
		doc, _ := onehtml.Parse(strings.NewReader(page))
		d := doc.ElementByID("d")
		st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{DarkScheme: dark}))
		fmt.Println(st.ComputedStyle(d).Get("background-image"))
	}
	// Output:
	// url("day.png")
	// url("night.png")
}
