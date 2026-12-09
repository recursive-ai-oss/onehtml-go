package onehtml_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
)

// A @keyframes rule in a shadow tree's style sheet belongs to that tree: the
// document does not see it, and an element inside finds its own tree's rule
// before the document's.
func ExampleStyles_KeyframesFor() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>@keyframes k{to{color:red}}</style>
<x-a><template shadowrootmode=open>
<style>@keyframes k{to{color:blue}} #a{animation-name:k}</style><i id=a></i>
</template></x-a>`))
	st := doc.Style()
	var in onehtml.Node
	for r := range doc.ShadowRoots() {
		for n := range r.Descendants() {
			if n.Is("i") {
				in = n
			}
		}
	}
	inner, _ := st.KeyframesFor(in, "k")
	outer, _ := st.Keyframes("k")
	fmt.Println(inner.Blocks[0].Declarations[0].Value, outer.Blocks[0].Declarations[0].Value)
	// Output: blue red
}

// ::before::marker styles the marker of a ::before; it inherits from the
// ::before.
func ExampleStyles_PseudoStyle_chained() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
p::before{content:"x";display:list-item;color:green}
p::before::marker{font-weight:bold}
</style><p id=p></p>`))
	st := doc.Style()
	m := st.PseudoStyle(doc.ElementByID("p"), "before::marker")
	fmt.Println(m.Get("color"), m.Get("font-weight"))
	// Output: rgb(0, 128, 0) 700
}
