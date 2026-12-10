package accessibility_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// A role-less div or span with aria-live is a node of its own that states its
// live setting, and the nodes inside it belong to its region.
func TestLiveRegionOnAnyElement(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<div id=r aria-live=assertive aria-relevant="additions removals"><p id=p>x <span id=s aria-atomic=true>y</span></p></div>
<span id=q aria-live=polite aria-busy=true>q</span><div id=off aria-live=off><div id=inner aria-live=polite>i</div><b id=ob>o</b></div><p id=none>n</p>
<div id=al role=alert><i id=ai>a</i></div><div id=lg role=log aria-atomic=false>l</div>`))
	tree, _ := accessibility.Tree(doc)
	at := func(id string) accessibility.Node {
		el, _ := doc.SelectFirst("#" + id)
		n, ok := tree.NodeFor(el)
		if !ok {
			t.Fatalf("#%s has no node", id)
		}
		return n
	}
	if r := at("r"); r.Ignored() || r.Role() != "generic" {
		t.Errorf("live div: role %q, ignored %v", r.Role(), r.Ignored())
	} else if p, ok := r.Property("live"); !ok || p.Str != "assertive" {
		t.Errorf("live div states live %v %v", p, ok)
	}
	if q := at("q"); q.Ignored() {
		t.Error("live span is ignored")
	}
	for _, c := range []struct {
		id       string
		live     string
		root     string
		atomic   bool
		relevant string
	}{
		{"r", "assertive", "r", false, "additions removals"},
		{"p", "assertive", "r", false, "additions removals"},
		{"s", "assertive", "r", true, "additions removals"},
		{"q", "polite", "q", false, "additions text"},
		{"inner", "polite", "inner", false, "additions text"},
		{"al", "assertive", "al", true, "additions text"},
		{"ai", "assertive", "al", true, "additions text"},
		{"lg", "polite", "lg", false, "additions text"},
	} {
		reg, ok := at(c.id).LiveRegion()
		if !ok {
			t.Errorf("#%s is in no live region", c.id)
			continue
		}
		if reg.Live != c.live || reg.Atomic != c.atomic || reg.Relevant != c.relevant || reg.Root != at(c.root) {
			t.Errorf("#%s: region %+v, want live %s atomic %v relevant %q root #%s", c.id, reg, c.live, c.atomic, c.relevant, c.root)
		}
	}
	for _, id := range []string{"none", "off", "ob"} {
		if _, ok := at(id).LiveRegion(); ok {
			t.Errorf("#%s is in a live region", id)
		}
	}
	if _, ok := (accessibility.Node{}).LiveRegion(); ok {
		t.Error("the zero Node is in a live region")
	}
	if !at("q").ContainerBusy() || at("r").ContainerBusy() || at("none").ContainerBusy() {
		t.Error("ContainerBusy: q busy, r and none not")
	}
}

func TestContainerBusyFromAncestor(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<div aria-busy=true><div id=in aria-live=polite><b id=b>x</b></div></div>`))
	tree, _ := accessibility.Tree(doc)
	b, _ := doc.SelectFirst("#b")
	n, _ := tree.NodeFor(b)
	if !n.ContainerBusy() {
		t.Error("ContainerBusy is false below aria-busy=true")
	}
	if _, ok := n.LiveRegion(); !ok {
		t.Error("b is not in the live region")
	}
}
