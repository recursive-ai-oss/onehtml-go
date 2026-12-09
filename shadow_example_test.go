package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

const shadowExamplePage = `<div id=host><template shadowrootmode=open>` +
	`<style>p{color:red}::slotted(b){color:blue}</style>` +
	`<p id=in>shadow</p><slot name=s><i>fallback</i></slot><slot></slot>` +
	`</template><b slot=s id=named>named</b><u id=default>default</u></div>`

// A template with shadowrootmode becomes the shadow root of its parent while
// parsing; the template element itself does not appear in the tree.
func ExampleNode_ShadowRoot() {
	doc, _ := onehtml.Parse(strings.NewReader(shadowExamplePage))
	host, _ := doc.SelectFirst("#host")
	root := host.ShadowRoot()
	info, _ := root.ShadowRootInfo()
	fmt.Println(root.Valid(), info.Mode, root.Host() == host)
	for c := range root.Children() {
		fmt.Println(c.Kind(), c.Name())
	}
	// Output:
	// true open true
	// element style
	// element p
	// element slot
	// element slot
}

// FlatChildren is the flat tree (DOM Standard section 4.2.2.2): a host shows
// its shadow root's children, and a slot shows the nodes assigned to it, or
// its own children when nothing is.
func ExampleNode_FlatChildren() {
	doc, _ := onehtml.Parse(strings.NewReader(shadowExamplePage))
	host, _ := doc.SelectFirst("#host")
	for c := range host.FlatChildren() {
		fmt.Println(c.Name())
	}
	slot := host.ShadowRoot().FirstChild().NextSibling().NextSibling()
	for c := range slot.FlatChildren() {
		fmt.Println("in slot:", c.Name())
	}
	// Output:
	// style
	// p
	// slot
	// slot
	// in slot: b
}

// FlatDescendants walks the flat tree in order.
func ExampleNode_FlatDescendants() {
	doc, _ := onehtml.Parse(strings.NewReader(shadowExamplePage))
	host, _ := doc.SelectFirst("#host")
	var out []string
	for n := range host.FlatDescendants() {
		if n.Kind() == onehtml.ElementNode {
			out = append(out, n.Name())
		}
	}
	fmt.Println(strings.Join(out, " "))
	// Output: style p slot b slot u
}

// AssignedNodes lists what a slot takes from its host's light children; with
// flatten, an empty slot gives its fallback content.
func ExampleNode_AssignedNodes() {
	doc, _ := onehtml.Parse(strings.NewReader(
		`<div id=h><template shadowrootmode=open><slot name=a><i>fb</i></slot><slot></slot></template>` +
			`<b slot=a>one</b><u>two</u></div>`))
	h, _ := doc.SelectFirst("#h")
	named := h.ShadowRoot().FirstChild()
	for n := range named.AssignedNodes(false) {
		fmt.Println(n.Name(), n.AssignedSlot() == named)
	}
	other := named.NextSibling()
	for n := range other.AssignedNodes(true) {
		fmt.Println(n.Name())
	}
	// Output:
	// b true
	// u
}

// Styles inside a shadow tree cascade from the root's own style sheets, and
// ::slotted() reaches assigned light nodes.
func ExampleStyles_ComputedStyle_shadow() {
	doc, _ := onehtml.Parse(strings.NewReader(shadowExamplePage))
	st := doc.Style()
	host, _ := doc.SelectFirst("#host")
	p := host.ShadowRoot().FirstChild().NextSibling()
	named, _ := doc.SelectFirst("#named")
	fmt.Println(st.ComputedStyle(p).Get("color"), st.ComputedStyle(named).Get("color"))
	// Output: rgb(255, 0, 0) rgb(0, 0, 255)
}

// FirstLineStyle gives an inline descendant the style it has when it sits on
// the first line of a block with a ::first-line rule: em lengths resolve
// against the first line's font.
func ExampleStyles_FirstLineStyle() {
	doc, _ := onehtml.Parse(strings.NewReader(
		`<style>div{font-size:10px}div::first-line{font-size:20px}span{margin-left:1em}</style>` +
			`<div>a<span id=s>b</span></div>`))
	st := doc.Style()
	s, _ := doc.SelectFirst("#s")
	fmt.Println(st.ComputedStyle(s).Get("margin-left"), st.FirstLineStyle(s).Get("margin-left"))
	// Output: 10px 20px
}
