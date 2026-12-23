package accessibility

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// A row, cell or grid states its row and column facts wherever it stands, so
// a patched tree must work them out outside a table too, and in a table
// however the edit reaches it.
func TestPatchedGridFactsEqualFresh(t *testing.T) {
	set := func(id, name, value string) func(*testing.T, *onehtml.Document) onehtml.Edit {
		return func(t *testing.T, d *onehtml.Document) onehtml.Edit {
			return onehtml.SetAttribute(domByID(t, d, id), name, value)
		}
	}
	unset := func(id, name string) func(*testing.T, *onehtml.Document) onehtml.Edit {
		return func(t *testing.T, d *onehtml.Document) onehtml.Edit {
			return onehtml.RemoveAttribute(domByID(t, d, id), name)
		}
	}
	appendTo := func(id, html string) func(*testing.T, *onehtml.Document) onehtml.Edit {
		return func(t *testing.T, d *onehtml.Document) onehtml.Edit {
			return onehtml.AppendHTML(domByID(t, d, id), html)
		}
	}
	type edit = func(*testing.T, *onehtml.Document) onehtml.Edit
	const orphan = `<div id=w><div role=cell id=c>c</div><div role=row id=r>r</div></div>`
	cases := []struct {
		name  string
		page  string
		edits []edit
	}{
		{"cell and row outside a table", orphan, []edit{
			set("c", "aria-rowindex", "2"), set("c", "aria-rowindex", "3"), unset("c", "aria-rowindex"),
			set("c", "aria-colindex", "2"), set("c", "aria-rowspan", "2"), set("c", "aria-colspan", "2"),
			unset("c", "aria-colspan"), set("r", "aria-rowindex", "4"), set("r", "aria-rowcount", "5"),
			set("r", "aria-colcount", "6"), unset("r", "aria-colcount"),
		}},
		{"cell outside a table that keeps its facts", `<div id=w><div role=cell id=c aria-colindex=3>c</div></div>`, []edit{
			set("c", "aria-label", "x"),
		}},
		{"shown outside a table", `<div id=w style="display:none"><div role=cell aria-colindex=3>c</div></div>`, []edit{
			unset("w", "style"),
		}},
		{"table shown", `<div id=w style="display:none"><table><caption>T</caption><tr><th>h</th></tr><tr><td>c</td></tr></table></div>`, []edit{
			unset("w", "style"),
		}},
		{"empty grid shown", `<div id=w style="display:none"><div role=grid></div></div>`, []edit{
			unset("w", "style"),
		}},
		{"empty grid made visible", `<div role=grid id=g style="visibility:hidden"></div>`, []edit{
			unset("g", "style"),
		}},
		{"table around visible cells hidden and shown", `<div role=grid id=g><div role=row><div role=gridcell style="visibility:visible">c</div></div></div>`, []edit{
			set("g", "style", "visibility:hidden"), unset("g", "style"),
		}},
		{"cell added under a box with no node", `<table><tr id=r><td>a</td><x-w id=w style="display:contents"></x-w></tr></table>`, []edit{
			appendTo("w", `<div role=cell>c</div>`),
		}},
		{"box with no node added to a row", `<table><tr id=r><td>a</td></tr></table>`, []edit{
			appendTo("r", `<x-w style="display:contents"><div role=cell>c</div></x-w>`),
		}},
		{"cell of a table inside a hidden grid", `<div role=grid><div role=row><div role=grid style="visibility:hidden"><div role=gridcell id=c style="visibility:visible">c</div></div></div></div>`, []edit{
			set("c", "aria-colindex", "4"),
		}},
	}
	for _, tc := range cases {
		for _, lazy := range []int{-1, 0} {
			doc, err := onehtml.ParseBytes([]byte(tc.page))
			if err != nil {
				t.Fatal(err)
			}
			tree, err := Tree(doc, WithLazyBuild(lazy))
			if err != nil {
				t.Fatal(err)
			}
			for i, e := range tc.edits {
				fullDump(tree) // the facts are made before the edit
				nd, cs, err := doc.Apply(e(t, doc))
				if err != nil {
					t.Fatal(err)
				}
				up, _, err := tree.UpdateWithChanges(cs, nil)
				if err != nil {
					t.Fatal(err)
				}
				fresh, err := Tree(nd, WithLazyBuild(-1))
				if err != nil {
					t.Fatal(err)
				}
				if got, want := fullDump(up), fullDump(fresh); got != want {
					t.Errorf("%s, lazy %d, edit %d (%+v):\n%s", tc.name, lazy, i, up.UpdateInfo(), firstDiff(got, want))
					break
				}
				doc, tree = nd, up
			}
		}
	}
}
