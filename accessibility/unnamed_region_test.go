package accessibility

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// A region or form without a name is not one, so what is inside follows the
// element's own role: the items of a list stay list items.
func TestUnnamedRegionItems(t *testing.T) {
	for _, c := range []struct{ page, want string }{
		{`<ul role=region><li id=i>a</li></ul>`, "listitem"},
		{`<ol role=form><li id=i>a</li></ol>`, "listitem"},
		{`<ul role=region aria-label=x><li id=i>a</li></ul>`, "none"},
		{`<div role=list><div role=region><li id=i>a</li></div></div>`, "listitem"},
		{`<div role=list><section><li id=i>a</li></section></div>`, "listitem"},
		{`<ul role=region aria-owns=i></ul><li id=i>a</li>`, "listitem"},
		{`<ul role=region><li><ul role=region><li id=i>a</li></ul></li></ul>`, "listitem"},
		{`<div role=listbox><section><div role=option id=i>a</div></section></div>`, "option"},
		// The parts of a table follow the role the table ends up with.
		{`<table role="form grid"><tr><td id=i>a</td></tr></table>`, "gridcell"},
		{`<table role="region presentation"><tr><td id=i>a</td></tr></table>`, "none"},
	} {
		doc, err := onehtml.ParseBytes([]byte(c.page))
		if err != nil {
			t.Fatal(err)
		}
		tree, err := Tree(doc)
		if err != nil {
			t.Fatal(err)
		}
		if got := tree.ElementRole(doc.ElementByID("i")).Role; got != c.want {
			t.Errorf("%s: role %q, want %q", c.page, got, c.want)
		}
		n, ok := tree.NodeFor(doc.ElementByID("i"))
		if c.want != "none" && (!ok || n.Role() != c.want || n.Ignored()) {
			t.Errorf("%s: tree node %v, role %q", c.page, ok, n.Role())
		}
	}
}
