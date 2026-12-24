package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// Locating every element of a wide page does not walk the siblings of each,
// and a long attribute above them is neither repeated nor read each time.
func TestLocatorWideAndLongID(t *testing.T) {
	html := `<div id=` + strings.Repeat("i", 100_000) + `>` + strings.Repeat(`<img><br>`, 2000) + `<p></p>`
	doc, err := onehtml.ParseBytes([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	ix := onehtml.NewLocatorIndex(doc)
	var imgs []onehtml.Node
	for n := range doc.Nodes() {
		if n.Is("img") {
			imgs = append(imgs, n)
		}
	}
	last, ok := ix.Locator(imgs[len(imgs)-1])
	if !ok || last != "div > img:nth-of-type(2000)" || !ix.Verify(imgs[len(imgs)-1], last) {
		t.Fatalf("locator %.80q, %v", last, ok)
	}
	// The candidates of the elements above are made once: a call costs a few
	// small allocations, not a copy of the long ID.
	if n := testing.AllocsPerRun(100, func() { ix.Locator(imgs[1000]) }); n > 40 {
		t.Errorf("%v allocations for one locator", n)
	}
	if b := testing.Benchmark(func(b *testing.B) {
		for range b.N {
			ix.Locator(imgs[1000])
		}
	}).AllocedBytesPerOp(); b > 4096 {
		t.Errorf("%d bytes allocated for one locator", b)
	}
}

// Locators of elements deep in a page are the same as those made one at a
// time, up to the step limit.
func TestLocatorDeepSharesTheWayUp(t *testing.T) {
	for _, depth := range []int{3, 117, 118, 119, 120, 121, 130} {
		doc, err := onehtml.ParseBytes([]byte(`<div id=a>` + strings.Repeat(`<div>`, depth) + `<b></b><b></b>`))
		if err != nil {
			t.Fatal(err)
		}
		shared := onehtml.NewLocatorIndex(doc)
		for n := range doc.Nodes() {
			if n.Kind() != onehtml.ElementNode {
				continue
			}
			fresh, ok := onehtml.NewLocatorIndex(doc).Locator(n)
			got, gok := shared.Locator(n)
			if got != fresh || gok != ok || ok && !shared.Verify(n, got) {
				t.Fatalf("depth %d, %s: %.60q %v, want %.60q %v", depth, n.Name(), got, gok, fresh, ok)
			}
			if n.Is("b") && ok != (depth < 120) {
				t.Fatalf("depth %d: found %v", depth, ok)
			}
		}
	}
}

// A very long tag name is not written into the locators below it.
func TestLocatorLongTag(t *testing.T) {
	for name, want := range map[string]string{
		"x-" + strings.Repeat("a", 126): "b",
		"x-" + strings.Repeat("a", 127): "*:nth-child(1) > b",
	} {
		doc, err := onehtml.ParseBytes([]byte("<body><" + name + "><b></b><b></b></" + name + ">"))
		if err != nil {
			t.Fatal(err)
		}
		ix := onehtml.NewLocatorIndex(doc)
		for n := range doc.Nodes() {
			if n.Kind() != onehtml.ElementNode {
				continue
			}
			loc, ok := ix.Locator(n)
			if !ok || !ix.Verify(n, loc) || len(name) > 128 && strings.Contains(loc, name) || n.Is("b") && !strings.Contains(loc, want) {
				t.Fatalf("%d: %s: %.200q %v", len(name), n.Name()[:1], loc, ok)
			}
		}
	}
}
