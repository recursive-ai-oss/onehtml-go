package accessibility_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// A button that invokes a popover states whether it shows (from the host-fed
// state), whatever aria-expanded says, and points at the popover while it
// shows.
func TestPopoverInvokerExpanded(t *testing.T) {
	const page = `<button id=a popovertarget=p aria-expanded=false>a</button>
<input id=b type=button popovertarget=p>
<button id=c command=toggle-popover commandfor=p>c</button>
<button id=d command=show-popover commandfor=q>d</button>
<button id=e popovertarget=p disabled>e</button>
<button id=f popovertarget=none>f</button>
<button id=g command=close commandfor=p>g</button>
<button id=h popovertarget=p aria-details=q>h</button>
<div id=p popover>x</div><div id=q>y</div>`
	doc, err := onehtml.ParseBytes([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	p, _ := doc.SelectFirst("#p")
	for _, c := range []struct {
		open bool
		id   string
		want string // "" means no expanded state
	}{
		{false, "a", "false"}, {true, "a", "true"}, {true, "b", "true"}, {false, "b", "false"},
		{true, "c", "true"}, {true, "d", "false"}, {true, "e", ""}, {true, "f", ""}, {true, "g", ""},
	} {
		var ctx onehtml.StyleContext
		if c.open {
			ctx.Lists = &onehtml.ContextLists{PopoverOpen: []onehtml.Node{p}}
		}
		tr, err := accessibility.Tree(doc, accessibility.WithStyleContext(ctx))
		if err != nil {
			t.Fatal(err)
		}
		pr, ok := byID(t, tr, c.id).Property("expanded")
		if c.want == "" {
			if ok && c.id != "a" {
				t.Errorf("#%s open=%v: expanded = %q, want none", c.id, c.open, pr.String())
			}
			continue
		}
		if !ok || pr.String() != c.want {
			t.Errorf("#%s open=%v: expanded = %q (present %v), want %s", c.id, c.open, pr.String(), ok, c.want)
		}
	}

	rel := func(open bool, id string) []onehtml.Node {
		var ctx onehtml.StyleContext
		if open {
			ctx.Lists = &onehtml.ContextLists{PopoverOpen: []onehtml.Node{p}}
		}
		tr, _ := accessibility.Tree(doc, accessibility.WithStyleContext(ctx))
		for _, r := range byID(t, tr, id).Relations() {
			if r.Kind == "details" {
				return r.Targets
			}
		}
		return nil
	}
	if got := rel(true, "a"); len(got) != 1 || !got[0].Is("div") {
		t.Errorf("showing: details targets = %v, want the popover", got)
	}
	if got := rel(false, "a"); got != nil {
		t.Errorf("hidden: details targets = %v, want none", got)
	}
	if got := rel(true, "h"); len(got) != 1 {
		t.Errorf("aria-details kept: %v", got)
	} else if v, _ := got[0].Get("id"); v != "q" {
		t.Errorf("aria-details overridden: points at #%s", v)
	}
}
