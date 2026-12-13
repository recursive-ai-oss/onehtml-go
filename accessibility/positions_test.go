package accessibility

import (
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// positionNames are the facts that say where a node is among its siblings.
func isPositionName(name string) bool {
	return name == "posinset" || name == "setsize" || gridPropNames[name]
}

// changedText lists the changed nodes of change records, one line each.
func changedText(c *Changes) string {
	var b strings.Builder
	for _, ch := range c.Changed {
		fmt.Fprintf(&b, "changed d%d %v\n", ch.New.rec().dom, ch.Properties)
	}
	return b.String()
}

// changedMinusPositions lists the changed nodes of a full comparison, leaving
// out the nodes that differ in position alone.
func changedMinusPositions(d *TreeDiff) string {
	var b strings.Builder
	for _, ch := range d.Changed {
		other := false
		for _, p := range ch.Properties {
			if !isPositionName(p.Name) {
				other = true
			}
		}
		if other {
			fmt.Fprintf(&b, "changed d%d %v\n", ch.New.rec().dom, ch.Properties)
		}
	}
	return b.String()
}

func longList(n int) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><title>t</title><ul id=u>`)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, `<li id=i%d>item %d</li>`, i, i)
	}
	b.WriteString(`</ul>`)
	return b.String()
}

func domByID(t *testing.T, d *onehtml.Document, id string) onehtml.Node {
	t.Helper()
	n := d.ElementByID(id)
	if !n.Valid() {
		t.Fatalf("no #%s", id)
	}
	return n
}

// A row added to a long list or table reports the row, its parent's children
// and nothing about the members whose place moved; the members' positions
// read from the updated tree equal a fresh tree's.
func TestRecordsLeavePositionsOut(t *testing.T) {
	for _, lazy := range []bool{false, true} {
		for name, tc := range map[string]struct{ page, anchor, snippet string }{
			"list":  {longList(300), "i150", `<li id=new>new</li>`},
			"table": {tablePage(300), "r150", `<tr id=new><td>n</td><td>m</td><td>o</td></tr>`},
		} {
			t.Run(fmt.Sprintf("%s/lazy=%v", name, lazy), func(t *testing.T) {
				doc, err := onehtml.ParseBytes([]byte(tc.page))
				if err != nil {
					t.Fatal(err)
				}
				opt := WithLazyBuild(-1)
				if lazy {
					opt = WithLazyBuild(0)
				}
				tree, err := Tree(doc, opt)
				if err != nil {
					t.Fatal(err)
				}
				tree.ensureSets() // positions made before the edit, as after a first look
				tree.ensureGrid()
				nd, cs, err := doc.Apply(onehtml.InsertHTMLBefore(domByID(t, doc, tc.anchor), tc.snippet))
				if err != nil {
					t.Fatal(err)
				}
				up, ch, err := tree.UpdateWithChanges(cs, nil)
				if err != nil {
					t.Fatal(err)
				}
				if !up.UpdateInfo().Incremental {
					t.Fatalf("not patched: %+v", up.UpdateInfo())
				}
				if len(ch.Changed) != 0 {
					t.Errorf("%d nodes reported as changed, want none: %s", len(ch.Changed), changedText(ch))
				}
				if len(ch.AddedRoots) != 1 || len(ch.ChildLists) != 1 {
					t.Errorf("added roots %d, child lists %d, want 1 and 1", len(ch.AddedRoots), len(ch.ChildLists))
				}
				if ch.Examined > 40 {
					t.Errorf("records made from %d nodes, want a handful", ch.Examined)
				}
				// The numbers are worked out on the first read and equal a fresh tree's.
				if !up.pend.Load() {
					t.Errorf("positions were worked out before anything read them")
				}
				fresh, err := Tree(nd, WithLazyBuild(-1))
				if err != nil {
					t.Fatal(err)
				}
				if got, want := fullDump(up), fullDump(fresh); got != want {
					t.Fatalf("updated tree differs from a fresh build\n%s", firstDiff(got, want))
				}
				if up.pend.Load() {
					t.Errorf("positions still waiting after a whole read")
				}
			})
		}
	}
}

// A node the edit also changed in another way is reported with every
// difference, its new position included.
func TestRecordsKeepPositionsOfChangedNodes(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte(longList(20)))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := Tree(doc, WithLazyBuild(-1))
	if err != nil {
		t.Fatal(err)
	}
	nd, cs, err := doc.Apply(
		onehtml.InsertHTMLBefore(domByID(t, doc, "i3"), `<li>new</li>`),
		onehtml.SetAttribute(domByID(t, doc, "i10"), "aria-label", "ten"),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, ch, err := tree.UpdateWithChanges(cs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ch.Changed) != 1 {
		t.Fatalf("changed %d nodes, want the one with the new label: %s", len(ch.Changed), changedText(ch))
	}
	if ch.Changed[0].New.rec().dom != int32(nd.ElementByID("i10").Index()) {
		t.Fatalf("wrong node: %s", changedText(ch))
	}
	has := map[string]bool{}
	for _, p := range ch.Changed[0].Properties {
		has[p.Name] = true
	}
	if !has["name"] || !has["posinset"] || !has["setsize"] {
		t.Errorf("want name, posinset and setsize among the properties, got %v", ch.Changed[0].Properties)
	}
}

// The full comparison still lists every difference, positions included.
func TestDiffStillListsPositions(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte(longList(5)))
	if err != nil {
		t.Fatal(err)
	}
	tree, _ := Tree(doc, WithLazyBuild(-1))
	nd, cs, err := doc.Apply(onehtml.InsertHTMLBefore(domByID(t, doc, "i0"), `<li>new</li>`))
	if err != nil {
		t.Fatal(err)
	}
	fresh, _ := Tree(nd, WithLazyBuild(-1))
	if d := tree.Diff(fresh, cs); len(d.Changed) != 5 {
		t.Fatalf("Diff lists %d changed nodes, want the 5 whose place moved", len(d.Changed))
	}
}

// An item added to or removed from a list of 20,000 is patched into the tree:
// the text around it is looked at only as far as the blocks beside it, not
// the whole list.
func TestLongListEditsArePatched(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte(longList(20000)))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := Tree(doc)
	if err != nil {
		t.Fatal(err)
	}
	for i, edit := range []func(*onehtml.Document) onehtml.Edit{
		func(d *onehtml.Document) onehtml.Edit {
			return onehtml.InsertHTMLBefore(domByID(t, d, "i10000"), `<li id=new>new</li>`)
		},
		func(d *onehtml.Document) onehtml.Edit { return onehtml.RemoveNode(domByID(t, d, "i5")) },
		func(d *onehtml.Document) onehtml.Edit { return onehtml.SetAttribute(domByID(t, d, "i7"), "class", "x") },
	} {
		nd, cs, err := doc.Apply(edit(doc))
		if err != nil {
			t.Fatal(err)
		}
		up, ch, err := tree.UpdateWithChanges(cs, nil)
		if err != nil {
			t.Fatal(err)
		}
		if info := up.UpdateInfo(); !info.Incremental {
			t.Fatalf("edit %d: built afresh: %s", i, info.PatchDeclined)
		}
		if len(ch.Changed) != 0 || ch.Examined > 40 {
			t.Errorf("edit %d: %d changed, examined %d", i, len(ch.Changed), ch.Examined)
		}
		doc, tree = nd, up
	}
	fresh, err := Tree(doc)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fullDump(tree), fullDump(fresh); got != want {
		t.Fatalf("patched tree differs from a fresh build\n%s", firstDiff(got, want))
	}
}

// Pages whose blocks, inline text, floats and inline blocks are mixed, so the
// whitespace at the edges of lines depends on the neighbours an edit changes.
const runPage = `<!doctype html><html><head><title>Runs</title><style>.fl{float:left}.ib{display:inline-block}.hide{display:none}</style></head><body>
<div id=box>one <span id=sp> two </span> <b id=bd>three</b><div id=blk>block</div> <i> four </i> five <span class=ib id=ib> six </span> <span class=fl id=fl> seven </span> eight </div>
<p id=p1>  alpha <em> beta </em>  <br>  gamma <a href="#x" id=lk> delta </a> </p>
<ul id=ol><li> a </li> <li> <b>b</b> c </li> text between <li id=i1>d <span>e</span> </li> </ul>
<div id=p2><p> para </p> loose <p> para2 </p>  <span> tail </span> </div>
<section id=nw>  <span id=sa>x</span>  <span id=sb>y</span>  </section>
</body></html>`

func TestPatchedRunsEqualFresh(t *testing.T) {
	seeds, steps := 200, 12
	if testing.Short() {
		seeds, steps = 60, 8
	}
	runPatchSeedsMode(t, runPage, nil, seeds, steps, false)
	runPatchSeedsMode(t, runPage, nil, seeds, steps, true)
}
