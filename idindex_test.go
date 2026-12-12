package onehtml

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// scanByID is the definition: the first element in tree order with the id.
func scanByID(d *Document, id string) Node {
	if id == "" {
		return Node{}
	}
	for e := range d.Root().DescendantElements() {
		if v, ok := e.Get("id"); ok && v == id {
			return e
		}
	}
	return Node{}
}

func checkIDs(t *testing.T, d *Document, pool []string, where string) {
	t.Helper()
	for _, id := range pool {
		got, want := d.ElementByID(id), scanByID(d, id)
		if got != want {
			t.Fatalf("%s: ElementByID(%q) = %v, scan = %v", where, id, got.Index(), want.Index())
		}
	}
}

func TestElementByIDBasics(t *testing.T) {
	d, err := ParseBytes([]byte(`<!doctype html><div id=a><p id=b></p><p id=b></p></div><template><i id=t></i></template><p id=""></p>`))
	if err != nil {
		t.Fatal(err)
	}
	if n := d.ElementByID("b"); !n.Valid() || n.Parent().ID() != "a" || n.PrevSibling().Valid() {
		t.Fatalf("first match in tree order expected, got %v", n.Index())
	}
	for _, id := range []string{"", "t", "missing"} {
		if d.ElementByID(id).Valid() {
			t.Fatalf("ElementByID(%q) should find nothing", id)
		}
	}
	var nilDoc *Document
	if nilDoc.ElementByID("a").Valid() {
		t.Fatal("nil document")
	}
}

// An edit that adds an element with an ID is seen by the snapshot's index,
// and the index of the old snapshot is not disturbed.
func TestElementByIDAcrossEdit(t *testing.T) {
	d, _ := ParseBytes([]byte(`<div id=a></div><div id=b></div>`))
	if !d.ElementByID("a").Valid() {
		t.Fatal("a")
	}
	nd, _, err := d.Apply(AppendHTML(d.ElementByID("a"), `<i id=c></i>`), SetAttribute(d.ElementByID("b"), "id", "d"))
	if err != nil {
		t.Fatal(err)
	}
	if !nd.ElementByID("c").Valid() || !nd.ElementByID("d").Valid() || nd.ElementByID("b").Valid() {
		t.Fatal("new snapshot does not see the edit")
	}
	if d.ElementByID("c").Valid() || !d.ElementByID("b").Valid() || d.ElementByID("d").Valid() {
		t.Fatal("old snapshot changed")
	}
	if !nd.ids.built.Load() || nd.ids.tab.depth != 1 {
		t.Fatalf("the edit should have derived the table (built %v)", nd.ids.built.Load())
	}
}

// Pending reads while editing never freeze a stale table.
func TestElementByIDPending(t *testing.T) {
	d, _ := ParseBytes([]byte(`<div id=a></div>`))
	ed := d.Edit()
	if err := ed.SetAttribute(d.ElementByID("a"), "id", "x"); err != nil {
		t.Fatal(err)
	}
	p := ed.Pending()
	if !p.ElementByID("x").Valid() || p.ElementByID("a").Valid() {
		t.Fatal("pending snapshot")
	}
	if err := ed.SetAttribute(p.ElementByID("x"), "id", "y"); err != nil {
		t.Fatal(err)
	}
	cs := ed.Commit()
	if cs.New.ElementByID("x").Valid() || !cs.New.ElementByID("y").Valid() {
		t.Fatal("committed snapshot kept a stale answer")
	}
}

func TestElementByIDRandomEdits(t *testing.T) {
	seeds := 40
	if testing.Short() {
		seeds = 12
	}
	pool := []string{"a0", "a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8", "a9", "none", ""}
	derived, rebuilt := 0, 0
	for seed := 0; seed < seeds; seed++ {
		rng := rand.New(rand.NewSource(int64(seed)))
		var b strings.Builder
		b.WriteString("<!doctype html><body>")
		for i := 0; i < 30; i++ {
			fmt.Fprintf(&b, `<div id=a%d><p id=a%d>x</p><span>y</span></div>`, rng.Intn(10), rng.Intn(10))
		}
		d, err := ParseBytes([]byte(b.String()))
		if err != nil {
			t.Fatal(err)
		}
		checkIDs(t, d, pool, "parsed")
		for step := 0; step < 60; step++ {
			ed := d.Edit()
			for k := 1 + rng.Intn(3); k > 0; k-- {
				els := collectElements(d)
				if len(els) < 4 {
					break
				}
				pick := func() Node { return els[1+rng.Intn(len(els)-1)] }
				id := pool[rng.Intn(10)]
				var err error
				switch rng.Intn(8) {
				case 0:
					err = ed.SetAttribute(pick(), "id", id)
				case 1:
					err = ed.RemoveAttribute(pick(), "id")
				case 2:
					err = ed.Remove(pick())
				case 3:
					err = ed.AppendHTML(pick(), fmt.Sprintf(`<b id=%s><i id=%s></i></b>`, id, pool[rng.Intn(10)]))
				case 4:
					err = ed.InsertHTMLBefore(pick(), fmt.Sprintf(`<u id=%s></u>`, id))
				case 5:
					err = ed.InsertBefore(pick().Parent(), pick(), pick())
				case 6:
					err = ed.Unwrap(pick())
				case 7:
					err = ed.ReplaceWithHTML(pick(), fmt.Sprintf(`<s id=%s>t</s>`, id))
				}
				_ = err // refused edits (hierarchy, the root) are fine
				// Reading the pending snapshot must not poison the commit.
				if rng.Intn(4) == 0 {
					checkIDs(t, ed.Pending(), pool, "pending")
				}
			}
			cs := ed.Commit()
			if cs.New != d && d.ids.built.Load() && cs.New.ids.built.Load() {
				derived++
			} else if cs.New != d {
				rebuilt++
			}
			d = cs.New
			checkIDs(t, d, pool, fmt.Sprintf("seed %d step %d", seed, step))
		}
	}
	if derived == 0 {
		t.Fatalf("no edit derived its table (rebuilt %d)", rebuilt)
	}
}

func collectElements(d *Document) []Node {
	var out []Node
	for e := range d.Root().DescendantElements() {
		out = append(out, e)
	}
	return out
}

func idPage(n int) *Document {
	var b strings.Builder
	b.WriteString("<!doctype html><body>")
	for i := 0; i < n/5; i++ {
		fmt.Fprintf(&b, `<div id=d%d><p id=p%d>text <b>x</b></p></div>`, i, i)
	}
	d, err := ParseBytes([]byte(b.String()))
	if err != nil {
		panic(err)
	}
	return d
}

// BenchmarkElementByID looks up an element near the end of a page of about
// 50,000 nodes: through the index, by the walk the index replaces, and after
// each of a run of edits that add a row.
func BenchmarkElementByID(b *testing.B) {
	d := idPage(50000)
	last := fmt.Sprintf("p%d", 50000/5-1)
	if !d.ElementByID(last).Valid() {
		b.Fatal("missing element")
	}
	b.Run("index", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if !d.ElementByID(last).Valid() {
				b.Fatal("missing")
			}
		}
	})
	b.Run("walk", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if !scanByID(d, last).Valid() {
				b.Fatal("missing")
			}
		}
	})
	b.Run("edit-then-lookup", func(b *testing.B) {
		b.ReportAllocs()
		cur := d
		i := 0
		for b.Loop() {
			i++
			nd, _, err := cur.Apply(AppendHTML(cur.ElementByID("d1"), fmt.Sprintf(`<i id=n%d></i>`, i)), SetAttribute(cur.ElementByID("d2"), "title", "t"))
			if err != nil {
				b.Fatal(err)
			}
			cur = nd
			if !cur.ElementByID(last).Valid() {
				b.Fatal("missing")
			}
		}
	})
}
