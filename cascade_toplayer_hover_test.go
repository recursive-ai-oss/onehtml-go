package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

const topLayerPage = `<style>div,p,body,html{color:black}:hover{color:red}:active{color:blue}</style>
<div id=outer><div id=pop popover><p id=inner>x</p></div>
<dialog id=dlg open><p id=indlg>y</p></dialog><p id=other>z</p></div>`

// The chain of :hover and :active ends at the first element in the top layer,
// that element included (HTML Standard, the top layer; Selectors 4, section 11).
func TestHoverStopsAtTopLayer(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte(topLayerPage))
	if err != nil {
		t.Fatal(err)
	}
	id := func(s string) onehtml.Node { return byID(t, doc, s) }
	color := func(st *onehtml.Styles, s string) string { return st.ComputedStyle(id(s)).Get("color") }
	red := color(doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Hover: id("other")})), "other")

	// A showing popover and a modal dialog end the chain; the page behind does not match.
	ctx := onehtml.StyleContext{Hover: id("inner"), Lists: &onehtml.ContextLists{PopoverOpen: []onehtml.Node{id("pop")}}}
	st := doc.Style(onehtml.WithStyleContext(ctx))
	for name, want := range map[string]bool{"inner": true, "pop": true, "outer": false} {
		if got := color(st, name) == red; got != want {
			t.Errorf("popover chain: #%s hovered = %v, want %v", name, got, want)
		}
	}
	ctx = onehtml.StyleContext{Hover: id("indlg"), Lists: &onehtml.ContextLists{Modal: []onehtml.Node{id("dlg")}}}
	st = doc.Style(onehtml.WithStyleContext(ctx))
	for name, want := range map[string]bool{"indlg": true, "dlg": true, "outer": false} {
		if got := color(st, name) == red; got != want {
			t.Errorf("modal chain: #%s hovered = %v, want %v", name, got, want)
		}
	}
	// Not in the top layer (no state given): the whole chain matches.
	st = doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Hover: id("indlg")}))
	if color(st, "outer") != red {
		t.Error("a dialog outside the top layer ended the chain")
	}
	// :active stops there too.
	ctx = onehtml.StyleContext{Active: id("inner"), Lists: &onehtml.ContextLists{PopoverOpen: []onehtml.Node{id("pop")}}}
	st = doc.Style(onehtml.WithStyleContext(ctx))
	if color(st, "pop") == color(st, "outer") {
		t.Error(":active reached past the popover")
	}

	// A change that only opens the popover moves the chain, in step with a fresh build.
	base := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Hover: id("inner")}))
	base.ComputedStyle(id("outer"))
	next := onehtml.StyleContext{Hover: id("inner"), Lists: &onehtml.ContextLists{PopoverOpen: []onehtml.Node{id("pop")}}}
	inc := base.WithContext(next)
	fresh := doc.Style(onehtml.WithStyleContext(next))
	for _, name := range []string{"outer", "pop", "inner", "other"} {
		if a, b := color(inc, name), color(fresh, name); a != b {
			t.Errorf("carried #%s = %s, fresh %s", name, a, b)
		}
	}
	if color(inc, "outer") == red {
		t.Error("opening the popover left its ancestor hovered")
	}
}

// A form-state change after a hover move styles against the hover now in
// force, not the one before the move.
func TestFormChangeAfterHoverMove(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte(`<style>input{color:black}input:hover:checked{color:red}</style><input id=a type=checkbox><input id=b type=checkbox>`))
	if err != nil {
		t.Fatal(err)
	}
	a, b := byID(t, doc, "a"), byID(t, doc, "b")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Hover: a}))
	st.ComputedStyle(a)
	st.ComputedStyle(b)
	moved := st.WithContext(onehtml.StyleContext{Hover: b})
	moved.ComputedStyle(b)
	next := onehtml.StyleContext{Hover: b, Forms: (onehtml.FormStates{}).WithChecked(b, true)}
	inc := moved.WithContext(next)
	fresh := doc.Style(onehtml.WithStyleContext(next))
	for _, n := range []onehtml.Node{a, b} {
		if x, y := inc.ComputedStyle(n).Get("color"), fresh.ComputedStyle(n).Get("color"); x != y {
			t.Errorf("#%s: carried %s, fresh %s", n.ID(), x, y)
		}
	}
	if inc.ComputedStyle(b).Get("color") == inc.ComputedStyle(a).Get("color") {
		t.Error("checked hovered input not styled apart")
	}
}
