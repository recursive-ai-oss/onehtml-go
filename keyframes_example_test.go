package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

func ExampleStyles_Keyframes() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>
@keyframes fade{from{opacity:0}50%,to{opacity:1;animation-timing-function:linear}}
</style>`))
	rule, _ := doc.Style().Keyframes("fade")
	for _, b := range rule.Blocks {
		fmt.Println(b.Offset, b.TimingFunction, b.Declarations)
	}
	// Output:
	// 0  [{opacity 0 false}]
	// 0.5 linear [{opacity 1 false}]
	// 1 linear [{opacity 1 false}]
}

func ExampleStyles_ResolveAnimations() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>
p{opacity:.5;animation:fade 1s ease-in}
@keyframes fade{to{opacity:1}}
</style><p id=a>`))
	styles := doc.Style()
	for _, a := range styles.ResolveAnimations(doc.ElementByID("a")) {
		for _, k := range a.Keyframes {
			fmt.Println(a.Name, k.Offset, k.Implicit, k.Values)
		}
	}
	// Output:
	// fade 0 true [{opacity 0.5 false}]
	// fade 1 false [{opacity 1 false}]
}

func ExampleStyles_ChangedKeyframes() {
	before, _ := onehtml.Parse(strings.NewReader(`<style>@keyframes a{to{opacity:1}}@keyframes b{to{opacity:1}}</style>`))
	after, _ := onehtml.Parse(strings.NewReader(`<style>@keyframes a{to{opacity:1}}@keyframes b{to{opacity:.5}}@keyframes c{to{opacity:1}}</style>`))
	fmt.Println(after.Style().ChangedKeyframes(before.Style()))
	// Output: [b c]
}
