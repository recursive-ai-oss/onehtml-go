package accessibility

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

func dump(t *AXTree) string {
	var b strings.Builder
	for n := range t.Nodes() {
		fmt.Fprintf(&b, "%d %s %q %q %v %v %v\n", n.Depth(), n.Role(), n.Name(), n.Description(), n.Ignored(), n.IgnoredReasons(), n.Properties())
	}
	return b.String()
}

func byID(t *testing.T, d *onehtml.Document, id string) onehtml.Node {
	t.Helper()
	for n := range d.Root().Descendants() {
		if v, ok := n.Get("id"); ok && v == id {
			return n
		}
	}
	t.Fatalf("no #%s", id)
	return onehtml.Node{}
}

// An updated tree equals a fresh build, and its diff names what changed.
func TestUpdateEqualsFresh(t *testing.T) {
	cases := []struct {
		name, src string
		edit      func(*testing.T, *onehtml.Document) onehtml.Edit
		wantProp  string // a "name" change expected in the diff, or ""
	}{
		{"label", `<button id=b>Go</button>`, func(t *testing.T, d *onehtml.Document) onehtml.Edit {
			return onehtml.SetAttribute(byID(t, d, "b"), "aria-label", "Stop")
		}, "name"},
		{"labelledby text", `<input id=i aria-labelledby=l><span id=l>Old</span>`, func(t *testing.T, d *onehtml.Document) onehtml.Edit {
			return onehtml.ReplaceText(byID(t, d, "l"), "New")
		}, "name"},
		{"remove item", `<ul><li>a</li><li id=m>b</li><li>c</li></ul>`, func(t *testing.T, d *onehtml.Document) onehtml.Edit {
			return onehtml.RemoveNode(byID(t, d, "m"))
		}, ""},
		{"hide", `<p id=p>x</p><p>y</p>`, func(t *testing.T, d *onehtml.Document) onehtml.Edit {
			return onehtml.SetAttribute(byID(t, d, "p"), "hidden", "")
		}, ""},
		{"style rule", `<style>.x{display:none}</style><div id=d>t</div>`, func(t *testing.T, d *onehtml.Document) onehtml.Edit {
			return onehtml.SetAttribute(byID(t, d, "d"), "class", "x")
		}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, err := onehtml.ParseBytes([]byte(c.src))
			if err != nil {
				t.Fatal(err)
			}
			old, err := Tree(doc)
			if err != nil {
				t.Fatal(err)
			}
			nd, cs, err := doc.Apply(c.edit(t, doc))
			if err != nil {
				t.Fatal(err)
			}
			up, err := old.Update(cs, nil)
			if err != nil {
				t.Fatal(err)
			}
			fresh, _ := Tree(nd)
			if got, want := dump(up), dump(fresh); got != want {
				t.Fatalf("updated tree differs from a fresh build:\n%s\nwant:\n%s", got, want)
			}
			if i := up.UpdateInfo(); !i.Incremental && (i.Reason == "" || i.PatchDeclined == "") {
				t.Errorf("UpdateInfo = %+v, want a patch, or a rebuild with reasons", i)
			}
			d := old.Diff(up, cs)
			if d.IsEmpty() {
				t.Fatal("the diff is empty")
			}
			if c.wantProp != "" {
				found := false
				for _, ch := range d.Changed {
					for _, p := range ch.Properties {
						found = found || p.Name == c.wantProp
					}
				}
				if !found {
					t.Errorf("no %s change in %+v", c.wantProp, d.Changed)
				}
			}
			if old.Diff(old, nil).IsEmpty() != true {
				t.Error("a tree differs from itself")
			}
		})
	}
}

func TestUpdateStaleAndContext(t *testing.T) {
	a, _ := onehtml.ParseBytes([]byte(`<button id=a>Go</button>`))
	b, _ := onehtml.ParseBytes([]byte(`<button id=a>Go</button>`))
	ta, _ := Tree(a)
	_, cs, _ := b.Apply(onehtml.SetAttribute(byID(t, b, "a"), "title", "x"))
	if _, err := ta.Update(cs, nil); !errors.Is(err, onehtml.ErrStaleChanges) {
		t.Errorf("Update with a foreign change set: %v", err)
	}
	if _, err := ta.Update(nil, nil); !errors.Is(err, onehtml.ErrStaleChanges) {
		t.Errorf("Update(nil): %v", err)
	}
	var zero *AXTree
	if _, err := zero.Update(cs, nil); !errors.Is(err, ErrNoDocument) {
		t.Errorf("nil tree Update: %v", err)
	}
	if zero.WithContext(onehtml.StyleContext{}) != nil {
		t.Error("nil tree WithContext is not nil")
	}

	doc, _ := onehtml.ParseBytes([]byte(`<style>@media (max-width:500px){#a{display:none}}</style><button id=a>x</button>`))
	wide, _ := Tree(doc)
	narrow := wide.WithContext(onehtml.StyleContext{ViewportWidth: 400, ViewportHeight: 800})
	fresh, _ := Tree(doc, WithStyleContext(onehtml.StyleContext{ViewportWidth: 400, ViewportHeight: 800}))
	if dump(narrow) != dump(fresh) {
		t.Error("WithContext differs from a fresh build")
	}
	d := wide.Diff(narrow, nil)
	if len(d.Removed) != 2 || len(d.Added) != 0 {
		t.Errorf("diff: %d removed, %d added; want the button and its text removed", len(d.Removed), len(d.Added))
	}
	rd := wide.ReadingView().Diff(narrow.ReadingView(), nil)
	if rd.IsEmpty() {
		t.Error("the reading view did not change")
	}
}

func TestReadingDiffRenumbers(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<ul><li>a</li><li id=m>b</li><li>c</li></ul>`))
	old, _ := Tree(doc)
	nd, cs, err := doc.Apply(onehtml.RemoveNode(byID(t, doc, "m")))
	if err != nil {
		t.Fatal(err)
	}
	nt, _ := Tree(nd)
	d := old.ReadingView().Diff(nt.ReadingView(), cs)
	var removed, changed []string
	for _, it := range d.Removed {
		removed = append(removed, it.Text)
	}
	for _, c := range d.Changed {
		changed = append(changed, c.Before.Text+" -> "+c.After.Text)
	}
	if got := strings.Join(removed, "|"); got != "item 2 of 3|b" {
		t.Errorf("removed = %q", got)
	}
	if got := strings.Join(changed, "|"); got != "list with 3 items -> list with 2 items|item 1 of 3 -> item 1 of 2|item 3 of 3 -> item 2 of 2" {
		t.Errorf("changed = %q", got)
	}
}
