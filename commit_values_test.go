package onehtml

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// A commit that changes only text or attribute values, or inserts or removes
// one subtree, hands the next snapshot the earlier one's ID table, text,
// source map and attribute storage: nothing is walked or rebuilt, so the
// cost follows the edit.
func TestValueAndSubtreeCommitsShareWhatTheyLeaveAlone(t *testing.T) {
	cases := map[string]func(*Editor, *Document) error{
		"text": func(ed *Editor, d *Document) error {
			return ed.ReplaceText(d.ElementByID("r7").FirstChild().FirstChild(), "changed")
		},
		"attribute": func(ed *Editor, d *Document) error {
			return ed.SetAttribute(d.ElementByID("r7"), "class", "other")
		},
		"insert": func(ed *Editor, d *Document) error {
			return ed.InsertHTMLBefore(d.ElementByID("r7"), `<li id=fresh><span>new</span></li>`)
		},
		"remove": func(ed *Editor, d *Document) error {
			return ed.Remove(d.ElementByID("r7"))
		},
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			// Each case starts from the newest snapshot of its own page: an older
			// snapshot edited again copies its attribute records.
			d := mustParse(t, listPage(2000))
			d.ElementByID("r5") // build the ID index
			tab := d.idTab()
			ed := d.Edit()
			if err := edit(ed, d); err != nil {
				t.Fatal(err)
			}
			cs := ed.Commit()
			nd := cs.New
			if nd == d {
				t.Fatal("no new snapshot")
			}
			if &nd.text[0] != &d.text[0] || nd.omap != d.omap || &nd.source[0] != &d.source[0] {
				t.Error("the text or source map was copied")
			}
			if &nd.attrs[0] != &d.attrs[0] {
				t.Error("the attribute records were copied")
			}
			if !nd.ids.built.Load() {
				t.Fatal("the ID table was left to be rebuilt by a walk")
			}
			if name != "insert" && name != "remove" && nd.idTab() != tab {
				t.Error("a commit that changes no ID made a new ID table")
			}
			if name == "insert" && !nd.ElementByID("fresh").Valid() {
				t.Error("the inserted row is not in the ID table")
			}
			if name == "remove" && nd.ElementByID("r7").Valid() {
				t.Error("the removed row is still in the ID table")
			}
		})
	}
}

// A commit's allocations do not follow the size of the document: the node
// records are copied with one allocation and the rest is the edit's.
func TestValueCommitAllocationsDoNotGrow(t *testing.T) {
	allocs := func(n int, edit func(*Editor, *Document) error) float64 {
		d := mustParse(t, listPage(n))
		d.ElementByID("r5")
		return testing.AllocsPerRun(20, func() {
			ed := d.Edit()
			_ = edit(ed, d)
			ed.Commit()
		})
	}
	text := func(ed *Editor, d *Document) error {
		return ed.ReplaceText(d.ElementByID("r3").FirstChild().FirstChild(), "x")
	}
	attr := func(ed *Editor, d *Document) error { return ed.SetAttribute(d.ElementByID("r3"), "class", "y") }
	row := func(ed *Editor, d *Document) error {
		return ed.InsertHTMLBefore(d.ElementByID("r3"), `<li id=fresh><span>new</span></li>`)
	}
	for name, edit := range map[string]func(*Editor, *Document) error{"text": text, "attribute": attr, "row": row} {
		small, large := allocs(50, edit), allocs(20000, edit)
		t.Logf("%s: %.0f allocations at 50 rows, %.0f at 20000", name, small, large)
		if large > small+4 {
			t.Errorf("%s: allocations grow with the document: %.0f vs %.0f", name, large, small)
		}
	}
}

// Snapshots made by commits of value changes and of one inserted or removed
// row equal a fresh parse of the same markup in structure, attributes, text
// and ID lookups, over random edit sequences.
func TestValueCommitsEqualFreshParse(t *testing.T) {
	seeds := 30
	if testing.Short() {
		seeds = 10
	}
	for seed := 0; seed < seeds; seed++ {
		rng := rand.New(rand.NewSource(int64(seed)))
		d := mustParse(t, listPage(12))
		d.ElementByID("r1")
		next := 100
		for step := 0; step < 40; step++ {
			ed := d.Edit()
			rows := collectRows(d)
			row := rows[rng.Intn(len(rows))]
			var err error
			switch k := rng.Intn(6); {
			case k == 0 && len(rows) > 3:
				err = ed.Remove(row)
			case k == 1:
				next++
				err = ed.InsertHTMLBefore(row, fmt.Sprintf(`<li id=n%d class=row><span>n %d</span></li>`, next, next))
			case k == 2:
				err = ed.SetAttribute(row, "class", fmt.Sprintf("c%d", rng.Intn(4)))
			case k == 3:
				err = ed.SetAttribute(row, "data-v", fmt.Sprint(rng.Intn(100)))
			case k == 4:
				err = ed.ReplaceText(row.FirstChild().FirstChild(), fmt.Sprintf("t%d", rng.Intn(100)))
			default:
				err = ed.RemoveAttribute(row, "data-v")
			}
			if err != nil {
				t.Fatalf("seed %d step %d: %v", seed, step, err)
			}
			nd := ed.Commit().New
			fresh := mustParse(t, nd.Root().InnerHTML())
			if got, want := structureDump(nd), structureDump(fresh); got != want {
				t.Fatalf("seed %d step %d: snapshot differs from a fresh parse\n%s", seed, step, firstLineDiff(got, want))
			}
			for _, r := range collectRows(nd) {
				id, _ := r.Get("id")
				if got := nd.ElementByID(id); !got.Valid() || got.Index() != r.Index() {
					t.Fatalf("seed %d step %d: ElementByID(%q) wrong", seed, step, id)
				}
			}
			if nd.ElementByID("gone").Valid() {
				t.Fatal("found an element that is not there")
			}
			d = nd
		}
	}
}

func collectRows(d *Document) []Node {
	var rows []Node
	for e := range d.Root().DescendantElements() {
		if e.Is("li") {
			rows = append(rows, e)
		}
	}
	return rows
}

// structureDump lists the tree by name, attributes and text.
func structureDump(d *Document) string {
	var b strings.Builder
	for n := range d.Root().Descendants() {
		depth := 0
		for p := n.Parent(); p.Valid(); p = p.Parent() {
			depth++
		}
		fmt.Fprintf(&b, "%d %d %s %q", depth, n.Kind(), n.Name(), n.Data())
		for a := range n.Attrs() {
			fmt.Fprintf(&b, " %s=%q", a.Name(), a.Value())
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func firstLineDiff(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(g) && i < len(w); i++ {
		if g[i] != w[i] {
			return fmt.Sprintf("line %d\n got  %s\n want %s", i, g[i], w[i])
		}
	}
	return fmt.Sprintf("lengths %d and %d", len(g), len(w))
}
