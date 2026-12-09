package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

func shadowStyled(t *testing.T, src string) (*onehtml.Document, *onehtml.Styles) {
	t.Helper()
	doc := parseStr(t, src)
	return doc, doc.Style()
}

// find returns the element with the id anywhere, shadow trees included.
func find(t *testing.T, doc *onehtml.Document, id string) onehtml.Node {
	t.Helper()
	if n := doc.ElementByID(id); n.Valid() {
		return n
	}
	for r := range doc.ShadowRoots() {
		if n := byIDIn(r, id); n.Valid() {
			return n
		}
	}
	t.Fatalf("no element %q", id)
	return onehtml.Node{}
}

func colorOf(t *testing.T, doc *onehtml.Document, st *onehtml.Styles, id string) string {
	t.Helper()
	return st.ComputedStyle(find(t, doc, id)).Get("color")
}

const (
	sRed   = "rgb(255, 0, 0)"
	sBlue  = "rgb(0, 0, 255)"
	sGreen = "rgb(0, 128, 0)"
	sBlack = "rgb(0, 0, 0)"
)

func TestShadowStylesAreScoped(t *testing.T) {
	doc, st := shadowStyled(t, `<style>p{color:red} #in{color:green}</style>
<div id=h><template shadowrootmode=open><style>p{color:blue}</style><p id=in>x</p><p id=in2>y</p></template><p id=light>z</p></div>`)
	// The document's p rule does not reach into the tree; the tree's own does.
	if got := colorOf(t, doc, st, "in2"); got != sBlue {
		t.Errorf("inner p: %s", got)
	}
	// An id rule of the document cannot see the shadow element either.
	if got := colorOf(t, doc, st, "in"); got != sBlue {
		t.Errorf("inner #in: %s", got)
	}
	// The tree's p rule does not reach the light child of the host.
	if got := colorOf(t, doc, st, "light"); got != sRed {
		t.Errorf("light p: %s", got)
	}
}

func TestHostSelectors(t *testing.T) {
	doc, st := shadowStyled(t, `<div id=outer class=ctx><x-a id=h1 class=a><template shadowrootmode=open>
<style>
:host{color:red}
:host(.a){border-top-color:green}
.a:host{background-color:blue}
:host-context(.ctx){outline-color:blue}
:host > b{color:green}
:host b{background-color:green}
:host:not(.zzz){margin-top:3px}
</style><b id=ib>b</b></template></x-a>
<x-a id=h2><template shadowrootmode=open><style>:host(.a){color:green}:host-context(.nope){color:blue}</style></template></x-a></div>`)
	h1 := st.ComputedStyle(find(t, doc, "h1"))
	if h1.Get("color") != sRed || h1.Get("border-top-color") != "rgb(0, 128, 0)" {
		t.Errorf("host: color %s border %s", h1.Get("color"), h1.Get("border-top-color"))
	}
	if h1.Get("background-color") != "rgba(0, 0, 0, 0)" {
		t.Errorf(".a:host must not match, got %s", h1.Get("background-color"))
	}
	if h1.Get("outline-color") != sBlue {
		t.Errorf(":host-context: %s", h1.Get("outline-color"))
	}
	// The host is featureless: :not() beside :host has no host form in it, so it
	// does not match.
	if h1.Get("margin-top") != "0px" {
		t.Errorf(":host:not(): %s", h1.Get("margin-top"))
	}
	ib := st.ComputedStyle(find(t, doc, "ib"))
	if ib.Get("color") != sGreen || ib.Get("background-color") != sGreen {
		t.Errorf("host ancestors: %s %s", ib.Get("color"), ib.Get("background-color"))
	}
	// :host() needs the host to match its argument; :host-context() an ancestor.
	if got := colorOf(t, doc, st, "h2"); got != sBlack {
		t.Errorf("h2 color %s", got)
	}
}

func TestSlottedAndContextOrder(t *testing.T) {
	doc, st := shadowStyled(t, `<style>#l1{color:red} #l3{color:red !important} x-s > i{margin-top:1px}</style>
<x-s id=h><template shadowrootmode=open><style>
::slotted(*){color:blue;margin-top:9px}
::slotted(#l3){color:blue !important}
::slotted(b){background-color:green}
slot{color:green}
</style><slot></slot></template>
<i id=l1>a</i><b id=l2>b</b><u id=l3>c</u></x-s>`)
	// Normal declarations: the document beats the shadow tree (6.1).
	if got := colorOf(t, doc, st, "l1"); got != sRed {
		t.Errorf("normal: document must win, got %s", got)
	}
	// Important: the shadow tree beats the document.
	if got := colorOf(t, doc, st, "l3"); got != sBlue {
		t.Errorf("important: shadow tree must win, got %s", got)
	}
	// l2 has no document rule: ::slotted(*) applies.
	if got := colorOf(t, doc, st, "l2"); got != sBlue {
		t.Errorf("slotted: %s", got)
	}
	if got := st.ComputedStyle(find(t, doc, "l2")).Get("background-color"); got != "rgb(0, 128, 0)" {
		t.Errorf("::slotted(b) background: %s", got)
	}
	if got := st.ComputedStyle(find(t, doc, "l1")).Get("background-color"); got == "rgb(0, 128, 0)" {
		t.Errorf("::slotted(b) matched an i")
	}
	// The document rule wins on margin for the i (normal, outer context).
	if got := st.ComputedStyle(find(t, doc, "l1")).Get("margin-top"); got != "1px" {
		t.Errorf("margin: %s", got)
	}
}

func TestFlatTreeInheritance(t *testing.T) {
	doc, st := shadowStyled(t, `<style>#h{color:red}</style>
<div id=h><template shadowrootmode=open><style>slot{color:green} #s2{display:block}</style><p id=top>t</p><slot id=s></slot><slot name=n id=s2></slot></template>
<i id=l1>a</i><b id=l2 slot=nomatch>b</b></div>`)
	// An assigned node inherits from its slot, not from the host.
	if got := colorOf(t, doc, st, "l1"); got != sGreen {
		t.Errorf("slotted inherits from slot: %s", got)
	}
	// The shadow tree's top level inherits from the host.
	if got := colorOf(t, doc, st, "top"); got != sRed {
		t.Errorf("root child inherits from host: %s", got)
	}
	// A node no slot takes is outside the flat tree: initial values.
	if got := colorOf(t, doc, st, "l2"); got != sBlack {
		t.Errorf("unassigned: %s", got)
	}
}

func TestHasSlotted(t *testing.T) {
	doc, st := shadowStyled(t, `<div id=h><template shadowrootmode=open><style>slot:has-slotted{color:red} slot{color:blue}</style><slot id=a></slot><slot name=n id=b>fb</slot></template><i>x</i></div>`)
	if got := colorOf(t, doc, st, "a"); got != sRed {
		t.Errorf("slot with nodes: %s", got)
	}
	if got := colorOf(t, doc, st, "b"); got != sBlue {
		t.Errorf("slot with fallback only: %s", got)
	}
}

func TestPartsAndExportParts(t *testing.T) {
	doc, st := shadowStyled(t, `<style>
x-o::part(a){color:red}
x-o::part(c){background-color:blue}
x-o::part(a b){margin-top:5px}
x-o::part(never){margin-top:7px}
</style>
<x-o id=ho><template shadowrootmode=open>
<style>:host::part(a){margin-left:2px} i{color:green}</style>
<i id=pa part="a b">1</i><i id=pn>2</i>
<x-i id=hi exportparts="x:c, y"><template shadowrootmode=open><u id=px part=x>3</u><u id=py part=y>4</u></template></x-i>
</template></x-o>`)
	pa := st.ComputedStyle(find(t, doc, "pa"))
	if pa.Get("color") != sRed || pa.Get("margin-top") != "5px" || pa.Get("margin-left") != "2px" {
		t.Errorf("part a b: color %s mt %s ml %s", pa.Get("color"), pa.Get("margin-top"), pa.Get("margin-left"))
	}
	if got := colorOf(t, doc, st, "pn"); got != sGreen {
		t.Errorf("unnamed element: %s", got)
	}
	// The outer sheet cannot reach into the inner tree's parts unless they are
	// forwarded: x is forwarded as c, y as y.
	if got := st.ComputedStyle(find(t, doc, "px")).Get("background-color"); got != sBlue {
		t.Errorf("forwarded part: %s", got)
	}
	if got := st.ComputedStyle(find(t, doc, "py")).Get("background-color"); got == sBlue {
		t.Errorf("y was forwarded under its own name, not c")
	}
	// Parts reached from the document only as the host's own tree exposes them.
	if got := st.ComputedStyle(find(t, doc, "pa")).Get("margin-top"); got == "7px" {
		t.Errorf("unknown part matched")
	}
}

// @scope (:host) inside a shadow root: the host is the scoping root, so
// ":scope" styles the host and ".a" styles the tree's descendants of it.
func TestScopeHostInShadowRoot(t *testing.T) {
	doc, st := shadowStyled(t, `<div id=h><template shadowrootmode=open><style>
@scope (:host) { :scope { z-index: 1 } .a { color: red } }
@scope (:host(span)) { .b { color: blue } }
</style><div class=a id=a></div><div class=b id=b></div></template></div>`)
	if got := st.ComputedStyle(find(t, doc, "h")).Get("z-index"); got != "1" {
		t.Errorf("host z-index = %q", got)
	}
	if got := colorOf(t, doc, st, "a"); got != sRed {
		t.Errorf(".a color = %s", got)
	}
	if got := colorOf(t, doc, st, "b"); got != sBlack {
		t.Errorf(".b color = %s (the :host(span) scope must not match a div host)", got)
	}
}
