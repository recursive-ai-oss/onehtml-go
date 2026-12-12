package accessibility_test

import (
	"testing"

	"recursiveai.org/go/onehtml/accessibility"
)

func gridOf(t *testing.T, tr *accessibility.AXTree, id string) accessibility.GridPosition {
	t.Helper()
	g, _ := byID(t, tr, id).Grid()
	return g
}

func TestGridNativeTable(t *testing.T) {
	tr := build(t, `<table id=t><thead><tr id=r1><th id=a>a<th id=b colspan=2>b</thead>
<tfoot><tr id=rf><td id=f>f</tfoot>
<tbody><tr id=r2><td id=c rowspan=0>c<td id=d>d<td>e<td id=g>g<tr id=r3><td id=h>h<td id=i>i</table>`)
	cases := []struct {
		id   string
		want accessibility.GridPosition
	}{
		{"t", accessibility.GridPosition{RowCount: 4, ColCount: 4}},
		{"r1", accessibility.GridPosition{RowIndex: 1}},
		{"a", accessibility.GridPosition{RowIndex: 1, ColIndex: 1, RowSpan: 1, ColSpan: 1}},
		{"b", accessibility.GridPosition{RowIndex: 1, ColIndex: 2, RowSpan: 1, ColSpan: 2}},
		{"r2", accessibility.GridPosition{RowIndex: 2}},
		// rowspan=0 reaches the end of the row group; the footer comes last.
		{"c", accessibility.GridPosition{RowIndex: 2, ColIndex: 1, RowSpan: 2, ColSpan: 1}},
		{"h", accessibility.GridPosition{RowIndex: 3, ColIndex: 2, RowSpan: 1, ColSpan: 1}},
		{"rf", accessibility.GridPosition{RowIndex: 4}},
		{"f", accessibility.GridPosition{RowIndex: 4, ColIndex: 1, RowSpan: 1, ColSpan: 1}},
	}
	for _, c := range cases {
		if got := gridOf(t, tr, c.id); got != c.want {
			t.Errorf("#%s: %+v, want %+v", c.id, got, c.want)
		}
	}
}

func TestGridGivenValuesWin(t *testing.T) {
	tr := build(t, `<div role=grid id=g aria-rowcount=-1 aria-colcount=50>
<div role=row id=r1 aria-rowindex=10><div role=gridcell id=a aria-colindex=5>a</div><div role=gridcell id=b>b</div><div role=gridcell id=c aria-colspan=3 aria-rowindex=12>c</div></div>
<div role=row id=r2><div role=gridcell id=d aria-colindex=0 aria-rowspan=2>d</div></div></div>`)
	cases := []struct {
		id   string
		want accessibility.GridPosition
	}{
		{"g", accessibility.GridPosition{RowCount: -1, ColCount: 50}},
		{"r1", accessibility.GridPosition{RowIndex: 10}},
		{"a", accessibility.GridPosition{RowIndex: 10, ColIndex: 5, RowSpan: 1, ColSpan: 1}},
		{"b", accessibility.GridPosition{RowIndex: 10, ColIndex: 6, RowSpan: 1, ColSpan: 1}},
		{"c", accessibility.GridPosition{RowIndex: 12, ColIndex: 7, RowSpan: 1, ColSpan: 3}},
		// aria-colindex below 1 counts as absent; the row counts on from the one before.
		{"r2", accessibility.GridPosition{RowIndex: 11}},
		{"d", accessibility.GridPosition{RowIndex: 11, ColIndex: 1, RowSpan: 2, ColSpan: 1}},
	}
	for _, c := range cases {
		if got := gridOf(t, tr, c.id); got != c.want {
			t.Errorf("#%s: %+v, want %+v", c.id, got, c.want)
		}
	}
}

func TestGridOwnedRowAndNesting(t *testing.T) {
	tr := build(t, `<div role=grid id=g aria-owns=late><div role=row id=r1><div role=gridcell id=a><table id=n><tr><td id=x>x<td id=y>y</table></div></div></div>
<div role=row id=late><div role=gridcell id=z>z</div></div><p id=p>plain`)
	if g := gridOf(t, tr, "late"); g.RowIndex != 2 {
		t.Errorf("owned row: %+v", g)
	}
	if g := gridOf(t, tr, "g"); g.RowCount != 2 || g.ColCount != 1 {
		t.Errorf("grid: %+v", g)
	}
	if g := gridOf(t, tr, "y"); g.ColIndex != 2 || g.RowIndex != 1 {
		t.Errorf("nested table counts apart: %+v", g)
	}
	if _, ok := byID(t, tr, "p").Grid(); ok {
		t.Error("paragraph has grid facts")
	}
}

// Crafted spans must not make placement slow.
func TestGridHugeSpans(t *testing.T) {
	s := "<table>"
	for range 3000 {
		s += `<tr><td colspan=1000 rowspan=65534>x<td colspan=1000>y`
	}
	build(t, s+"</table>")
}
