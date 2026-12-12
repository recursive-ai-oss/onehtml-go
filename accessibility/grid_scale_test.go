package accessibility

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"recursiveai.org/go/onehtml"
)

// A row that holds many rows of its own and then many cells must place its
// cells in time that grows with their number, not with rows times cells.
func TestGridPlacementNestedRowsLinear(t *testing.T) {
	const n = 45000
	var b strings.Builder
	b.WriteString(`<!doctype html><div role=grid><div role=row><div role=gridcell>`)
	for i := 0; i < n; i++ {
		b.WriteString(`<div role=row><div role=gridcell>x</div></div>`)
	}
	b.WriteString(`</div>`)
	for i := 0; i < n; i++ {
		b.WriteString(`<div role=gridcell>y</div>`)
	}
	b.WriteString(`</div></div>`)
	doc, err := onehtml.ParseBytes([]byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	tree, err := Tree(doc, WithMaxNameWork(1<<30))
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 1200*time.Millisecond {
		t.Fatalf("placing %d nested rows and cells took %v", n, d)
	}
	cells := 0
	for x := range tree.Nodes() {
		if _, ok := x.Grid(); ok && x.Role() == "gridcell" {
			cells++
		}
	}
	if cells == 0 {
		t.Fatal(fmt.Sprint("no cell has a position"))
	}
}
