package onehtml_test

import "testing"

// pseudoColor is the colour of a pseudo-element of the element with the id, or
// "" when it has no style.
func pseudoColor(t *testing.T, src, id, kind string) string {
	t.Helper()
	doc, st := shadowStyled(t, src)
	ps := st.PseudoStyle(find(t, doc, id), kind)
	if ps == nil {
		return ""
	}
	return ps.Get("color")
}

// TestChainedMarker: CSS Pseudo-Elements 4, section 4.1: ::before::marker and
// ::after::marker are valid, style only the marker of that pseudo-element, and
// inherit from it.
func TestChainedMarker(t *testing.T) {
	const page = `<style>
#a::before{content:"x";display:list-item;color:blue}
#a::before::marker{background-color:green}
#a::after::marker{color:green}
#b::before::marker{color:green}
</style><div id=a></div><div id=b></div>`
	if got := pseudoColor(t, page, "a", "before::marker"); got != sBlue {
		t.Errorf("before::marker inherits the ::before color: %q", got)
	}
	if got := pseudoColor(t, page, "a", "::after::marker"); got != sGreen {
		t.Errorf("after::marker: %q", got)
	}
	if got := pseudoColor(t, page, "b", "after::marker"); got != "" {
		t.Errorf("b has no after::marker rule: %q", got)
	}
	if got := pseudoColor(t, page, "b", "before::marker"); got != sGreen {
		t.Errorf("b before::marker without a ::before rule: %q", got)
	}
	// The plain pseudo-elements do not pick up the chained rules.
	doc, st := shadowStyled(t, page)
	if ps := st.PseudoStyle(find(t, doc, "b"), "before"); ps != nil {
		t.Error("::before of b must have no style")
	}
	if ps := st.PseudoStyle(find(t, doc, "a"), "marker"); ps != nil {
		t.Error("::marker of a div with no rule has no style")
	}
	// Only before and after chain with ::marker.
	doc, st = shadowStyled(t, `<style>#a::first-line::marker{color:red}#a::marker::before{color:red}</style><div id=a></div>`)
	if ps := st.PseudoStyle(find(t, doc, "a"), "first-line::marker"); ps != nil {
		t.Error("first-line::marker is not a valid selector")
	}
}

// TestSlottedAndPartPseudo: ::slotted(x)::before and ::part(p)::after style the
// pseudo-element of the elements they select, from the tree they are written in.
func TestSlottedAndPartPseudo(t *testing.T) {
	const page = `<div id=h><template shadowrootmode=open><style>
::slotted(b)::before{color:green;content:"s"}
::slotted(i)::after::marker{color:blue}
inner-x::part(p)::after{color:green}
</style><slot></slot><div id=w><span id=sp part=p></span></div></template><b id=b></b><u id=u></u><i id=i></i></div>`
	if got := pseudoColor(t, page, "b", "before"); got != sGreen {
		t.Errorf("slotted b ::before: %q", got)
	}
	if got := pseudoColor(t, page, "u", "before"); got != "" {
		t.Errorf("slotted u is not b: %q", got)
	}
	if got := pseudoColor(t, page, "b", "after"); got != "" {
		t.Errorf("b ::after: %q", got)
	}
	if got := pseudoColor(t, page, "i", "after::marker"); got != sBlue {
		t.Errorf("slotted i ::after::marker: %q", got)
	}
	// The element itself is not styled by the pseudo-element rule.
	doc, st := shadowStyled(t, page)
	if c := st.ComputedStyle(find(t, doc, "b")).Get("color"); c == sGreen {
		t.Error("::slotted(b)::before must not style b itself")
	}

	const outer = `<style>x-a::part(p)::before{color:green}</style><x-a id=h><template shadowrootmode=open><span id=sp part=p></span></template></x-a>`
	if got := pseudoColor(t, outer, "sp", "before"); got != sGreen {
		t.Errorf("part ::before from the document: %q", got)
	}
	if got := pseudoColor(t, outer, "h", "before"); got != "" {
		t.Errorf("the host has no ::before: %q", got)
	}
}
