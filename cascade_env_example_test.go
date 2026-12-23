package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

// A host passes the safe area of a notched screen through the style context,
// and later changes it (a keyboard opens) without computing the whole
// document again.
func ExampleStyles_WithEnvironment() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>
  #bar { padding-bottom: env(safe-area-inset-bottom, 0px) }
  #body { color: green }
</style><div id=bar></div><div id=body></div>`))
	bar, _ := doc.SelectFirst("#bar")
	styles := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Environment: map[string]string{"safe-area-inset-bottom": "34px"}}}))
	fmt.Println(styles.ComputedStyle(bar).Get("padding-bottom"))

	styles, changed := styles.WithEnvironment(map[string]string{"safe-area-inset-bottom": "0px"})
	fmt.Println(styles.ComputedStyle(bar).Get("padding-bottom"), len(changed))
	// Output:
	// 34px
	// 0px 1
}
