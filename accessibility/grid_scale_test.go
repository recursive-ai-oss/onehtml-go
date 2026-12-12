package accessibility

import (
	"strings"
	"testing"
	"time"

	"recursiveai.org/go/onehtml"
)

// nestedGridPage is a grid whose first row holds n empty rows of its own and
// n cells. With the cells last, each one must find its row among the rows
// opened after it; with the cells first none has to.
func nestedGridPage(n int, cellsLast bool) string {
	cells := strings.Repeat(`<div role=gridcell>y</div>`, n)
	rows := strings.Repeat(`<div role=row></div>`, n)
	if cellsLast {
		return `<!doctype html><div role=grid><div role=row>` + rows + cells + `</div></div>`
	}
	return `<!doctype html><div role=grid><div role=row>` + cells + rows + `</div></div>`
}

func buildNested(t *testing.T, n int, cellsLast bool) time.Duration {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(nestedGridPage(n, cellsLast)))
	if err != nil {
		t.Fatal(err)
	}
	best := time.Duration(1 << 62)
	for i := 0; i < 3; i++ {
		start := time.Now()
		if _, err := Tree(doc, WithLazyBuild(-1)); err != nil {
			t.Fatal(err)
		}
		best = min(best, time.Since(start))
	}
	return best
}

// Placing the cells of a row that holds rows takes no longer than placing the
// same cells before them: the cell's row is found without a search.
func TestGridPlacementNestedRowsLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("timing")
	}
	const n = 40000
	flat, nested := buildNested(t, n, false), buildNested(t, n, true)
	if nested > 2*flat+50*time.Millisecond {
		t.Fatalf("cells after %d nested rows took %v, before them %v", n, nested, flat)
	}
}
