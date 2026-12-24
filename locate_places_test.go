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
