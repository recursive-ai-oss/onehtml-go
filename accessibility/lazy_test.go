package accessibility

import (
	"math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"recursiveai.org/go/onehtml"
)

// partialLook reads a few nodes of a tree the way a first look does.
func partialLook(t *AXTree, r *rand.Rand) {
	n := t.Len()
	if n == 0 {
		return
	}
	for k := 0; k < 1+r.Intn(6); k++ {
		x := Node{t, int32(r.Intn(n))}
		switch r.Intn(5) {
		case 0:
			_ = x.Name()
		case 1:
			_ = x.Properties()
		case 2:
			_, _, _ = x.Position()
		case 3:
			_, _ = x.Grid()
		case 4:
			_, _ = x.Value()
		}
	}
}

// madeCount is how many nodes of a lazy tree have their details.
func madeCount(t *AXTree) int {
	n := 0
	for i := range t.nodes {
		if atomic.LoadUint32(&t.nodes[i].det) != 0 {
			n++
		}
	}
	return n
}

func lazyPages() map[string]string {
	return map[string]string{"patch": patchPage, "bench": benchPage(2500), "table": tablePage(300)}
}

// A lazy tree makes nothing it is not asked for, and what it makes equals a
// whole build, whatever the order of the reads.
func TestLazyEqualsWhole(t *testing.T) {
	for name, page := range lazyPages() {
		doc, err := onehtml.ParseBytes([]byte(page))
		if err != nil {
			t.Fatal(err)
		}
		want, err := Tree(doc, WithLazyBuild(-1))
		if err != nil {
			t.Fatal(err)
		}
		wantDump := fullDump(want)
		for seed := 0; seed < 6; seed++ {
			lz, err := Tree(doc, WithLazyBuild(0))
			if err != nil {
				t.Fatal(err)
			}
			if !lz.lazy || want.lazy {
				t.Fatalf("%s: lazy flags %v %v", name, lz.lazy, want.lazy)
			}
			if m := madeCount(lz); m != 0 {
				t.Fatalf("%s: %d nodes have details before any read", name, m)
			}
			r := rand.New(rand.NewSource(int64(seed)))
			for k := 0; k < 20; k++ {
				partialLook(lz, r)
			}
			if m := madeCount(lz); m == 0 || m > lz.Len()/2+60 {
				t.Fatalf("%s: %d of %d nodes made after a few reads", name, m, lz.Len())
			}
			if got := fullDump(lz); got != wantDump {
				t.Fatalf("%s seed %d: lazy tree differs from the whole build\n%s", name, seed, firstDiff(got, wantDump))
			}
		}
	}
}

// Reads from many goroutines in any order give the same answers (run with
// -race for the locking).
func TestLazyConcurrentReads(t *testing.T) {
	page := patchPage + strings.Repeat(`<ul><li>a</li><li>b <a href=x>c</a></li></ul>`, 20)
	doc, err := onehtml.ParseBytes([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	want, _ := Tree(doc, WithLazyBuild(-1))
	wantDump := fullDump(want)
	lz, _ := Tree(doc, WithLazyBuild(0))
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(seed int64) {
			defer wg.Done()
			r := rand.New(rand.NewSource(seed))
			for k := 0; k < 300; k++ {
				partialLook(lz, r)
			}
		}(int64(g))
	}
	wg.Wait()
	if got := fullDump(lz); got != wantDump {
		t.Fatalf("lazy tree differs after concurrent reads\n%s", firstDiff(got, wantDump))
	}
}

func lazyPatchSeeds() (int, int) {
	if testing.Short() {
		return 40, 8
	}
	return 200, 12
}

// Updates of lazy trees, patched while only part of the details are made,
// equal whole builds.
func TestLazyPatchedEqualsFresh(t *testing.T) {
	seeds, steps := lazyPatchSeeds()
	runPatchSeedsMode(t, patchPage, nil, seeds, steps, true)
}

func TestLazyPatchedTablesEqualFresh(t *testing.T) {
	seeds, steps := lazyPatchSeeds()
	inGrid := func(n onehtml.Node) bool {
		for a := n; a.IsElement(); a = a.Parent() {
			if a.Is("table") || a.Is("tr") || a.Is("td") || a.Is("th") || a.Is("tbody") || a.Is("thead") || a.Is("tfoot") || a.Is("caption") {
				return true
			}
			if r, ok := a.Get("role"); ok && (r == "grid" || r == "row" || r == "gridcell" || r == "rowgroup" || r == "columnheader") {
				return true
			}
		}
		return false
	}
	runPatchSeedsMode(t, patchPage, inGrid, seeds, steps, true)
}

func TestLazyPatchedOwnsEqualFresh(t *testing.T) {
	seeds, steps := lazyPatchSeeds()
	page := strings.Replace(patchPage, "<div id=live", `<div id=own1 aria-owns="ow1 ow2"><span>owner</span></div><ul id=ow1><li>o1</li></ul><div id=ow2>owned <b>b</b></div><div id=live`, 1)
	runPatchSeedsMode(t, page, nil, seeds, steps, true)
}

// The first edit after a first look leaves the nodes nobody read alone.
func TestLazyPatchKeepsLaziness(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte(benchPage(5000)))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := Tree(doc, WithLazyBuild(0))
	if err != nil {
		t.Fatal(err)
	}
	firstLook(tree)
	_, cs, err := doc.Apply(onehtml.SetAttribute(benchID2(t, doc, "box"), "aria-label", "changed"))
	if err != nil {
		t.Fatal(err)
	}
	up, err := tree.Update(cs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !up.UpdateInfo().Incremental {
		t.Fatalf("not patched: %+v", up.UpdateInfo())
	}
	if m := madeCount(up); m > 100 || m == 0 {
		t.Fatalf("%d of %d nodes have details after the patch", m, up.Len())
	}
	box, _ := up.NodeFor(benchID2(t, cs.New, "box"))
	if box.Name() != "changed" {
		t.Fatalf("name %q", box.Name())
	}
}

func benchID2(t *testing.T, d *onehtml.Document, id string) onehtml.Node {
	t.Helper()
	n := d.ElementByID(id)
	if !n.Valid() {
		t.Fatalf("no #%s", id)
	}
	return n
}
