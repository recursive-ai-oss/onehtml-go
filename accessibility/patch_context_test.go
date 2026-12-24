package accessibility

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// patchedEqualsFresh applies the edits one at a time, updating the tree each
// time, and reports the first tree that differs from a fresh build.
func patchedEqualsFresh(t *testing.T, name, page string, edits ...func(*onehtml.Document) []onehtml.Edit) {
	t.Helper()
	for _, lazy := range []int{-1, 0} {
		doc, err := onehtml.ParseBytes([]byte(page))
		if err != nil {
			t.Fatal(err)
		}
		tree, err := Tree(doc, WithLazyBuild(lazy))
		if err != nil {
			t.Fatal(err)
		}
		for i, e := range edits {
			fullDump(tree)
			nd, cs, err := doc.Apply(e(doc)...)
			if err != nil {
				t.Fatalf("%s edit %d: %v", name, i, err)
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
				t.Errorf("%s, lazy %d, edit %d (%+v):\n%s", name, lazy, i, up.UpdateInfo(), firstDiff(got, want))
				return
			}
			doc, tree = nd, up
		}
	}
}

// The role of a list item, an option or a table part depends on the elements
// around it, so a role set, changed or removed on those, or an item added
// inside them, must update the tree as a fresh build would.
func TestPatchedContextRolesEqualFresh(t *testing.T) {
	type edits = func(*onehtml.Document) []onehtml.Edit
	role := func(v string) edits {
		return func(d *onehtml.Document) []onehtml.Edit {
			if v == "-" {
				return []onehtml.Edit{onehtml.RemoveAttribute(d.ElementByID("c"), "role")}
			}
			return []onehtml.Edit{onehtml.SetAttribute(d.ElementByID("c"), "role", v)}
		}
	}
	add := func(html string) edits {
		return func(d *onehtml.Document) []onehtml.Edit {
			return []onehtml.Edit{onehtml.AppendHTML(d.ElementByID("a"), html)}
		}
	}
	touch := func(d *onehtml.Document) []onehtml.Edit {
		return []onehtml.Edit{onehtml.SetAttribute(d.ElementByID("i"), "title", "t")}
	}
	containers := []struct{ name, page, item string }{
		{"ul", `<ul id=c><li id=i>a</li><li><a href=#>b</a></li></ul>`, ""},
		{"ol", `<ol id=c><li id=i>a</li></ol>`, ""},
		{"menu", `<menu id=c><li id=i>a</li></menu>`, ""},
		{"div around items", `<div id=c><div id=a><li id=i>a</li></div></div>`, `<li>n</li>`},
		{"section around items", `<section id=c><div id=a><li id=i>a</li></div></section>`, `<li>n</li>`},
		{"dl", `<dl id=c><dt id=i>t</dt><dd>d</dd></dl>`, `<dt>n</dt><dd>m</dd><li>l</li>`},
		{"select", `<div id=c><div id=a><div role=option id=i>a</div></div></div>`, `<div role=option>n</div>`},
		{"list box", `<div id=c role=listbox><section id=a><div role=option id=i>a</div></section></div>`, `<div role=option>n</div>`},
		{"table", `<table id=c><thead><tr><th>h</th></tr></thead><tbody id=a><tr><th>r</th><td id=i>a</td></tr></tbody></table>`, `<tr><th>n</th><td>m</td></tr>`},
		{"aside in section", `<section id=c><div id=a><aside id=i>x<li>a</li></aside></div></section>`, `<li>n</li>`},
	}
	roles := []string{"region", "form", "region none", "list", "none", "presentation", "menu", "menubar", "menuitem",
		"tablist", "tab", "tree", "treeitem", "listbox", "grid", "treegrid", "table", "group", "generic", "article", "region presentation", "bogus"}
	for _, c := range containers {
		page := c.page
		item := c.item
		if item == "" {
			item = `<li>n</li>`
		}
		if !strings.Contains(page, "id=a>") {
			page = strings.Replace(page, "id=c>", "id=c><span></span>", 1)
		}
		// The items are added to the container itself where it has no inner box.
		added := add(item)
		if !strings.Contains(page, "id=a>") && !strings.Contains(page, "id=a ") {
			added = func(d *onehtml.Document) []onehtml.Edit {
				return []onehtml.Edit{onehtml.AppendHTML(d.ElementByID("c"), item)}
			}
		}
		for _, r := range roles {
			patchedEqualsFresh(t, c.name+" role="+r, page, role(r), added, touch, role("list"), role(r), role("-"), added)
			with := strings.Replace(page, "id=c", `id=c role="`+r+`"`, 1)
			if c.name == "list box" {
				continue
			}
			patchedEqualsFresh(t, c.name+" starting as "+r, with, added, touch, role("-"), added)
		}
	}
}

// An image that fills its figure is named by the figure's caption, so what
// else the figure holds decides the image's name.
func TestPatchedFigureNamesEqualFresh(t *testing.T) {
	type edits = func(*onehtml.Document) []onehtml.Edit
	app := func(id, html string) edits {
		return func(d *onehtml.Document) []onehtml.Edit {
			return []onehtml.Edit{onehtml.AppendHTML(d.ElementByID(id), html)}
		}
	}
	before := func(id, html string) edits {
		return func(d *onehtml.Document) []onehtml.Edit {
			return []onehtml.Edit{onehtml.InsertHTMLBefore(d.ElementByID(id), html)}
		}
	}
	remove := func(id string) edits {
		return func(d *onehtml.Document) []onehtml.Edit {
			return []onehtml.Edit{onehtml.RemoveNode(d.ElementByID(id))}
		}
	}
	text := func(id, s string) edits {
		return func(d *onehtml.Document) []onehtml.Edit {
			return []onehtml.Edit{onehtml.ReplaceText(d.ElementByID(id).FirstChild(), s)}
		}
	}
	const page = `<div id=w><figure id=f><img id=m src=a.png><figcaption id=c><b id=b>Cap</b></figcaption></figure></div>`
	cases := []struct {
		name  string
		page  string
		edits []edits
	}{
		{"element added and removed", page, []edits{app("f", `<p id=p>more</p>`), remove("p"), before("m", `<br id=br>`), remove("br")}},
		{"text added", page, []edits{app("f", `more`)}},
		{"text filled and emptied", `<figure id=f><img src=a.png> <figcaption>Cap</figcaption><span id=s> </span></figure>`,
			[]edits{remove("s"), app("f", " tail")}},
		{"caption removed and added", page, []edits{remove("c"), app("f", `<figcaption id=c2>Two</figcaption>`), app("f", `<figcaption id=c3>Three</figcaption>`), remove("c3"), before("m", `<figcaption id=c4>Four</figcaption>`), remove("c2")}},
		{"caption emptied and filled", page, []edits{remove("b"), app("c", `<i id=i>New</i>`), text("i", "")}},
		{"caption text changed", page, []edits{text("b", "Other"), app("b", " and more")}},
		{"image added", page, []edits{app("f", `<img id=m2 src=b.png>`), remove("m2")}},
		{"caption moved out and in", page, []edits{func(d *onehtml.Document) []onehtml.Edit {
			return []onehtml.Edit{onehtml.RemoveNode(d.ElementByID("c")), onehtml.AppendHTML(d.ElementByID("w"), `<figcaption id=c>Cap</figcaption>`)}
		}, func(d *onehtml.Document) []onehtml.Edit {
			return []onehtml.Edit{onehtml.RemoveNode(d.ElementByID("c")), onehtml.AppendHTML(d.ElementByID("f"), `<figcaption id=c>Cap</figcaption>`)}
		}}},
		{"image in a link", `<a href=#><figure id=f><img src=a.png><figcaption id=c>Cap</figcaption></figure></a>`, []edits{app("f", `<p id=p>x</p>`), remove("p"), remove("c")}},
		{"hidden caption text changed", `<figure id=f><img src=a.png><figcaption style="display:none" id=c><b id=b>Cap</b></figcaption></figure>`, []edits{text("b", "Other")}},
		{"caption restyled", page, []edits{func(d *onehtml.Document) []onehtml.Edit {
			return []onehtml.Edit{onehtml.SetAttribute(d.ElementByID("b"), "style", "display:block;text-transform:uppercase")}
		}}},
	}
	for _, tc := range cases {
		patchedEqualsFresh(t, tc.name, tc.page, tc.edits...)
	}
}
