package accessibility

import (
	"strings"
)

// Table layout for the reading view: the grid with colspan and rowspan (or
// aria-colspan and aria-rowspan), and the headers that apply to each cell.

const (
	maxSpanCols  = 1000
	maxSpanRows  = 65534
	maxTableCell = 100000
	maxCellHeads = 16
	// maxHeaderScan bounds the header comparisons of one reading view.
	maxHeaderScan = 1 << 24
)

type rvCell struct {
	id           int32
	row, col     int
	rspan, cspan int
}

type rvTable struct {
	rows, cols int
	cells      map[int32]*rvCell
	colHeads   []*rvCell
	rowHeads   []*rvCell
}

func isCellRole(r string) bool {
	switch r {
	case "cell", "gridcell", "columnheader", "rowheader":
		return true
	}
	return false
}

func (b *rvBuilder) spanOf(id int32, attr, aria string, max, min int) int {
	ax := &b.t.nodes[id]
	if ax.dom < 0 {
		return 1
	}
	dn := b.t.doc.NodeAt(int(ax.dom))
	v, ok := dn.Get(attr)
	if !ok {
		v, ok = dn.Get(aria)
	}
	if !ok {
		return 1
	}
	n, ok := parseInt(v)
	if !ok || n < min {
		return 1
	}
	if n > max {
		n = max
	}
	if n < 1 {
		n = 1
	}
	return n
}

// subtreeEnd gives, per node, the index just past its subtree. Nested tables
// are skipped with it: scanning each nested subtree instead is quadratic in
// the nesting depth.
func (b *rvBuilder) subtreeEnd() []int32 {
	if b.ends != nil {
		return b.ends
	}
	nodes := b.t.nodes
	b.ends = make([]int32, len(nodes))
	var open []int32
	for i := range nodes {
		for len(open) > 0 && nodes[open[len(open)-1]].depth >= nodes[i].depth {
			b.ends[open[len(open)-1]] = int32(i)
			open = open[:len(open)-1]
		}
		open = append(open, int32(i))
	}
	for _, o := range open {
		b.ends[o] = int32(len(nodes))
	}
	return b.ends
}

// table lays out the table node id.
func (b *rvBuilder) table(id int32) *rvTable {
	if tb, ok := b.tables[id]; ok {
		return tb
	}
	t := b.t
	tb := &rvTable{cells: map[int32]*rvCell{}}
	b.tables[id] = tb
	base := t.nodes[id].depth
	var rows [][]int32 // cells per row
	curRow := -1
	count := 0
	for j := int(id) + 1; j < len(t.nodes); j++ {
		n := &t.nodes[j]
		if n.depth <= base {
			break
		}
		if n.kind != kElement || n.ignored {
			continue
		}
		switch {
		case n.role == "table" || n.role == "grid" || n.role == "treegrid":
			// A nested table's parts belong to it: skip its subtree.
			j = int(b.subtreeEnd()[j]) - 1
		case n.role == "row":
			rows = append(rows, nil)
			curRow = len(rows) - 1
		case isCellRole(n.role) && curRow >= 0:
			count++
			if count > maxTableCell {
				j = len(t.nodes)
				break
			}
			rows[curRow] = append(rows[curRow], int32(j))
		}
	}
	tb.rows = len(rows)
	// until[c] is the row before which column c is taken by a cell above or in
	// this row. A cell is placed past a taken column only below maxSpanCols, so
	// no column at or past it is kept.
	var until [maxSpanCols]int
	for r, cells := range rows {
		c := 0
		for _, cid := range cells {
			for c < maxSpanCols && until[c] > r {
				c++
			}
			cs := b.spanOf(cid, "colspan", "aria-colspan", maxSpanCols, 1)
			rs := b.spanOf(cid, "rowspan", "aria-rowspan", maxSpanRows, 0)
			cell := &rvCell{id: cid, row: r, col: c, rspan: rs, cspan: cs}
			tb.cells[cid] = cell
			for cc := c; cc < c+cs && cc < maxSpanCols; cc++ {
				until[cc] = max(until[cc], r+rs)
			}
			switch t.nodes[cid].role {
			case "columnheader":
				tb.colHeads = append(tb.colHeads, cell)
			case "rowheader":
				tb.rowHeads = append(tb.rowHeads, cell)
			}
			if c+cs > tb.cols {
				tb.cols = c + cs
			}
			c += cs
		}
	}
	return tb
}

func intersects(a0, a1, b0, b1 int) bool { return a0 < b1 && b0 < a1 }

// headersOf lists the names of the column and row headers that apply to a cell.
//
// Each cell looks at every header of its table, so a table of many headers and
// cells would be quadratic: after maxHeaderScan looks in one reading view the
// cells state no more headers.
func (b *rvBuilder) headersOf(tb *rvTable, cell *rvCell) (cols, rows []string) {
	b.headScan += len(tb.colHeads) + len(tb.rowHeads)
	if b.headScan > maxHeaderScan {
		return nil, nil
	}
	for _, h := range tb.colHeads {
		if h.row+0 < cell.row && intersects(h.col, h.col+h.cspan, cell.col, cell.col+cell.cspan) && len(cols) < maxCellHeads {
			cols = append(cols, b.t.nodes[h.id].name)
		}
	}
	for _, h := range tb.rowHeads {
		if h.col < cell.col && intersects(h.row, h.row+h.rspan, cell.row, cell.row+cell.rspan) && len(rows) < maxCellHeads {
			rows = append(rows, b.t.nodes[h.id].name)
		}
	}
	return
}

func (b *rvBuilder) tableOf(id int32) (int32, bool) {
	for p := b.t.nodes[id].parent; p > 0; p = b.t.nodes[p].parent {
		n := &b.t.nodes[p]
		if n.kind == kElement && !n.ignored && (n.role == "table" || n.role == "grid" || n.role == "treegrid") {
			return p, true
		}
	}
	return 0, false
}

func (b *rvBuilder) enterCell(f *rvFrame) bool {
	id := f.id
	ax := &b.t.nodes[id]
	switch ax.role {
	case "columnheader", "rowheader":
		phrase := "column header"
		if ax.role == "rowheader" {
			phrase = "row header"
		}
		leaf := !b.below[id]
		name := ""
		if leaf && ax.name != "" || ax.name != "" && !ax.nameSrc.fromContents {
			name = ax.name
		}
		b.emit(ReadingElement, joinStep(b.phrase(id, phrase), b.states(id), name), id)
		return !(leaf && ax.nameSrc.fromContents)
	}
	text := b.phrase(id, "cell")
	if tid, ok := b.tableOf(id); ok {
		tb := b.table(tid)
		if cell := tb.cells[id]; cell != nil {
			cols, rows := b.headersOf(tb, cell)
			var parts []string
			if len(cols) > 0 {
				parts = append(parts, "column header "+strings.Join(cols, " / "))
			}
			if len(rows) > 0 {
				parts = append(parts, "row header "+strings.Join(rows, " / "))
			}
			if len(parts) > 0 {
				text += ": " + strings.Join(parts, ", ")
			}
		}
	}
	b.emit(ReadingElement, text, id)
	return true
}
