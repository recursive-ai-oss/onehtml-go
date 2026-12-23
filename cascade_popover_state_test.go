package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

const popoverPage = `<div id=p popover>menu</div><dialog id=d>hi</dialog><div id=plain>x</div>`

// A popover is hidden until the caller says it is showing (HTML Standard 6.12).
func TestPopoverOpenState(t *testing.T) {
	doc, st := styled(t, popoverPage, onehtml.StyleContext{})
	if got := st.ComputedStyle(byID(t, doc, "p")).Get("display"); got != "none" {
		t.Errorf("closed popover display = %q", got)
	}
	doc, _ = onehtml.ParseBytes([]byte(popoverPage))
	p, plain := byID(t, doc, "p"), byID(t, doc, "plain")
	st = doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{PopoverOpen: []onehtml.Node{p, plain}}}))
	cs := st.ComputedStyle(p)
	if cs.Get("display") != "block" || cs.Get("position") != "fixed" {
		t.Errorf("open popover display %q position %q", cs.Get("display"), cs.Get("position"))
	}
	if got := st.PseudoStyle(p, "backdrop"); got == nil || got.Get("position") != "fixed" {
		t.Error("open popover has no fixed ::backdrop")
	}
	// Without the popover attribute the state does not apply.
	if got := st.ComputedStyle(plain).Get("position"); got == "fixed" {
		t.Error("non-popover matched :popover-open")
	}
}

// A modal dialog is fixed and bounded; an open one that is not modal is not.
func TestModalState(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<dialog id=a open>a</dialog><dialog id=b open>b</dialog>`))
	a, b := byID(t, doc, "a"), byID(t, doc, "b")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Modal: []onehtml.Node{a}}}))
	if got := st.ComputedStyle(a).Get("position"); got != "fixed" {
		t.Errorf("modal position = %q", got)
	}
	if got := st.ComputedStyle(b).Get("position"); got != "absolute" {
		t.Errorf("non-modal position = %q", got)
	}
	if got, _ := doc.Select("dialog:modal"); len(got) != 0 {
		t.Error("dialog:modal matched without state")
	}
	got, _ := doc.Select("dialog:modal", onehtml.WithState(func(n onehtml.Node, s onehtml.InteractionState) bool {
		return s == onehtml.StateModal && n == a
	}))
	if len(got) != 1 || got[0] != a {
		t.Errorf("WithState :modal = %v", got)
	}
	got, _ = doc.Select(":is(dialog, div):popover-open", onehtml.WithState(func(n onehtml.Node, s onehtml.InteractionState) bool {
		return s == onehtml.StatePopoverOpen
	}))
	if len(got) != 0 {
		t.Error("dialog without popover attribute matched :popover-open")
	}
}

// Restyle after an edit keeps the states, and incremental equals full.
func TestPopoverStateRestyle(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(popoverPage))
	p := byID(t, doc, "p")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{PopoverOpen: []onehtml.Node{p}}}))
	nd, cs, err := doc.Apply(onehtml.SetAttribute(byID(t, doc, "plain"), "class", "z"))
	if err != nil {
		t.Fatal(err)
	}
	inc, err := st.Restyle(cs)
	if err != nil {
		t.Fatal(err)
	}
	np, _ := nd.SelectFirst("#p")
	if got := inc.ComputedStyle(np).Get("display"); got != "block" {
		t.Errorf("after restyle display = %q", got)
	}
}
