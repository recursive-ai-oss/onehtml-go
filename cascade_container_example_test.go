package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

const exampleContainers = `<style>
  .card { container-type: inline-size }
  .title { font-size: 10cqw; font-weight: 300 }
  @container (min-width: 300px) { .title { font-weight: 600 } }
</style>
<div class=card id=card><h2 class=title id=t>Title</h2></div>`

// A layout loop measures the containers, gives the sizes to the cascade, and
// lays out again the elements it reports as restyled.
func ExampleStyles_WithContainerSizes() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleContainers))
	title, _ := doc.SelectFirst("#t")
	styles := doc.Style()
	fmt.Println("unmeasured:", styles.ComputedStyle(title).Get("font-weight"), styles.ComputedStyle(title).Get("font-size"))

	sizer := onehtml.ContainerSizes(func(n onehtml.Node) (width, height float64, ok bool) {
		if id, _ := n.Get("id"); id == "card" {
			return 400, 200, true
		}
		return 0, 0, false
	})
	styles, changed := styles.WithContainerSizes(sizer)
	fmt.Println("restyled:", len(changed))
	fmt.Println("measured:", styles.ComputedStyle(title).Get("font-weight"), styles.ComputedStyle(title).Get("font-size"))
	_, changed = styles.WithContainerSizes(sizer)
	fmt.Println("restyled again:", len(changed))
	// Output:
	// unmeasured: 300 128px
	// restyled: 1
	// measured: 600 40px
	// restyled again: 0
}

// The sizes can also be present from the start, through the StyleContext.
func ExampleContainerSizes() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleContainers))
	title, _ := doc.SelectFirst("#t")
	sizer := onehtml.ContainerSizes(func(n onehtml.Node) (width, height float64, ok bool) {
		id, _ := n.Get("id")
		return 200, 100, id == "card"
	})
	styles := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Containers: sizer}))
	fmt.Println(styles.ComputedStyle(title).Get("font-weight"), styles.ComputedStyle(title).Get("font-size"))
	// Output: 300 20px
}

// attr() reads an attribute at computed-value time, converted to a type.
func ExampleDocument_Style_attr() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>
  p { width: attr(data-w type(<length>), 50px); background-color: attr(data-bg type(<color>)) }
</style>
<p id=a data-w="120px" data-bg="green"></p><p id=b data-w="wide"></p>`))
	styles := doc.Style()
	for _, id := range []string{"#a", "#b"} {
		p, _ := doc.SelectFirst(id)
		cs := styles.ComputedStyle(p)
		fmt.Println(cs.Get("width"), cs.Get("background-color"))
	}
	// Output:
	// 120px rgb(0, 128, 0)
	// 50px rgba(0, 0, 0, 0)
}
