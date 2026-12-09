package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// FuzzShadow parses arbitrary markup with declarative shadow roots, then walks
// the flat tree, slot assignment and the cascade: nothing may panic or loop,
// and every assigned node names the slot that lists it.
func FuzzShadow(f *testing.F) {
	f.Add([]byte(shadowExamplePage))
	f.Add([]byte(`<div><template shadowrootmode=open><slot></slot><template shadowrootmode=closed><slot name=a></slot></template></template><p slot=a>x</p></div>`))
	f.Add([]byte(`<x-a><template shadowrootmode=open><style>:host(:has(b)){color:red}::part(x)::before{content:"a"}</style><x-b exportparts=x part=x><template shadowrootmode=open><slot name=a></slot></template><i slot=a></i></x-b></template></x-a>`))
	f.Fuzz(func(t *testing.T, b []byte) {
		doc, err := onehtml.ParseBytes(b, onehtml.WithLimits(onehtml.Limits{MaxDepth: 64, MaxNodes: 1 << 14, MaxAttributes: 32}))
		if err != nil || !doc.HasShadowRoots() {
			return
		}
		root := doc.Root()
		count := 0
		for n := range root.FlatDescendants() {
			count++
			if n.Kind() != onehtml.ElementNode {
				continue
			}
			if n.IsSlot() {
				for a := range n.AssignedNodes(false) {
					if a.AssignedSlot() != n {
						t.Fatalf("assigned node %s does not name its slot", a.Name())
					}
				}
				for range n.AssignedNodes(true) {
				}
			}
			n.FlatParent()
		}
		_ = count
		st := doc.Style()
		for n := range root.FlatDescendants() {
			if n.Kind() == onehtml.ElementNode {
				st.ComputedStyle(n).Get("color")
				st.PseudoStyle(n, "before")
			}
		}
	})
}
