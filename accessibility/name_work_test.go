package accessibility

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

func nameTree(t *testing.T, html string, opts ...Option) *AXTree {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	tr, err := Tree(doc, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// readNames reads every name and returns their total length.
func readNames(tr *AXTree) (total int) {
	for n := range tr.Nodes() {
		total += len(n.Name()) + len(n.Description())
	}
	return total
}

// Names that nest, and many references to one element, are worked out once
// per element: the work follows the size of the page, not depth times size.
func TestNameWorkOnce(t *testing.T) {
	fan := `<div id=t>` + strings.Repeat(`<i>x</i>`, 2000) + `</div>`
	for name, c := range map[string]struct {
		html string
		name string
	}{
		"nested":      {strings.Repeat(`<div role=button>`, 2000) + strings.Repeat(`<i>x</i>`, 2000), strings.Repeat("x", 2000)},
		"labelledby":  {fan + strings.Repeat(`<button aria-labelledby=t></button>`, 1000), strings.Repeat("x", 2000)},
		"describedby": {fan + strings.Repeat(`<button aria-describedby=t>b</button>`, 1000), "b"},
	} {
		tr := nameTree(t, c.html, WithLazyBuild(-1))
		var last Node
		for n := range tr.Nodes() {
			if n.Role() == "button" {
				last = n
			}
		}
		if got := last.Name(); got != c.name {
			t.Errorf("%s: name of %d bytes, want %d", name, len(got), len(c.name))
		}
		// A string passed up a chain of blocks is one string, kept once.
		if tr.work > 100_000 || tr.memoBytes > 1<<16 || tr.LimitReached() {
			t.Errorf("%s: work %d, %d bytes kept, limit reached %v", name, tr.work, tr.memoBytes, tr.LimitReached())
		}
	}
}

// The names of a lazy tree share one work limit, as those of a whole build
// do. A reference inside keeps each level from using the one below.
func TestLazyNameWorkIsOneLimit(t *testing.T) {
	html := `<p id=z>z</p>` + strings.Repeat(`<div role=button>`, 300) +
		`<span aria-labelledby=z></span>` + strings.Repeat(`<i>x</i>`, 300)
	const limit = 40_000
	tr := nameTree(t, html, WithLazyBuild(0), WithMaxNameWork(limit))
	if !tr.lazy {
		t.Fatal("the tree was built whole")
	}
	readNames(tr)
	if used := tr.spentBefore + tr.work; used > limit+2000 || !tr.LimitReached() {
		t.Errorf("work %d of %d, limit reached %v", used, limit, tr.LimitReached())
	}
}

// The text node of the label holds its own 1,000 bytes beside the total.
func TestTotalNameLength(t *testing.T) {
	html := `<div id=t>` + strings.Repeat("x", 1000) + `</div>` + strings.Repeat(`<button aria-labelledby=t></button>`, 100)
	for _, lazy := range []int{-1, 0} {
		tr := nameTree(t, html, WithLazyBuild(lazy), WithMaxTotalNameLength(10_000))
		if total := readNames(tr); total > 11_000 || total < 9000 || !tr.LimitReached() {
			t.Errorf("lazy %d: %d bytes held, limit reached %v", lazy, total, tr.LimitReached())
		}
	}
	if tr := nameTree(t, html); readNames(tr) < 100_000 || tr.LimitReached() {
		t.Errorf("under the default every button keeps its name")
	}
}
