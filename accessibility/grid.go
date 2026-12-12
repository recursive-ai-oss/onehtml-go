package accessibility

import "sort"

// Row and column positions of tables, grids and tree grids: the six facts
// aria-rowindex, aria-rowcount, aria-colindex, aria-colcount, aria-rowspan
// and aria-colspan carry, worked out from the HTML table model (HTML
// Standard, section 4.9.12, "processing model") where the author gave none.

const (
	// gridWorkLimit bounds the slots one grid looks at while placing cells, so
	// crafted spans cannot make placement quadratic.
	gridWorkLimit = 1 << 24
	gridMaxCols   = 1000
	gridMaxRows   = 65534
	gridMaxCells  = 100000
)

// GridPosition is the place of a row, cell or grid in its table, grid or
// tree grid. Indexes and spans count from 1; a zero field is not stated.
type GridPosition struct {
	// RowIndex and ColIndex are 1-based positions. A row without its own
	// aria-rowindex counts on from the row before it, and a cell likewise
	// from the cell before it in the row.
	RowIndex, ColIndex int
	// RowCount and ColCount are the size of the whole grid, -1 when
	// aria-rowcount or aria-colcount says it is not known. They are stated
	// on the grid itself.
	RowCount, ColCount int
	// RowSpan and ColSpan are the rows and columns a cell covers.
	RowSpan, ColSpan int
}

// Grid returns the node's row and column facts. ok is false when the node
// states none of them. A given aria-rowindex, aria-colindex, aria-rowcount,
// aria-colcount, aria-rowspan or aria-colspan wins over the computed value; a
// value below the lower bound the ARIA specification sets counts as absent.
func (n Node) Grid() (g GridPosition, ok bool) {
	for _, p := range n.rec().props {
		v := int(p.Num)
		switch p.Name {
		case "rowindex":
			g.RowIndex = v
		case "colindex":
			g.ColIndex = v
		case "rowcount":
			g.RowCount = v
		case "colcount":
			g.ColCount = v
		case "rowspan":
			g.RowSpan = v
		case "colspan":
			g.ColSpan = v
		default:
			continue
		}
		ok = true
	}
	return
}

type gridFact struct {
	set                    uint8
	ri, rc, ci, cc, rs, cs int32
}

const (
	gfRI uint8 = 1 << iota
	gfRC
	gfCI
	gfCC
	gfRS
	gfCS
)

func isGridRole(r string) bool { return r == "table" || r == "grid" || r == "treegrid" }

// passGrid fills the row and column facts of every table, grid and tree grid
// and of the rows and cells in them.
func (t *AXTree) passGrid() {
	var facts []gridFact
	var tables []int32
	for i := range t.nodes {
		ax := &t.nodes[i]
		if ax.kind != kElement || ax.ignored {
			continue
		}
		table := isGridRole(ax.role)
		if !table && ax.role != "row" && !isCellRole(ax.role) {
			continue
		}
		if table {
			tables = append(tables, int32(i))
		}
		n := t.doc.NodeAt(int(ax.dom))
		for _, a := range [...]struct {
			attr string
			bit  uint8
			min  int
		}{{"aria-rowindex", gfRI, 1}, {"aria-rowcount", gfRC, -1}, {"aria-colindex", gfCI, 1}, {"aria-colcount", gfCC, -1}, {"aria-rowspan", gfRS, 1}, {"aria-colspan", gfCS, 1}} {
			v, has := n.Get(a.attr)
			if !has {
				continue
			}
			x, ok := parseInt(v)
			if !ok || x < a.min {
				continue
			}
			if facts == nil {
				facts = make([]gridFact, len(t.nodes))
			}
			f := &facts[i]
			f.set |= a.bit
			switch a.bit {
			case gfRI:
				f.ri = int32(x)
			case gfRC:
				f.rc = int32(x)
			case gfCI:
				f.ci = int32(x)
			case gfCC:
				f.cc = int32(x)
			case gfRS:
				f.rs = int32(x)
			case gfCS:
				f.cs = int32(x)
			}
		}
	}
	if len(tables) > 0 {
		if facts == nil {
			facts = make([]gridFact, len(t.nodes))
		}
		ends := t.subtreeEnds()
		for _, id := range tables {
			t.placeGrid(id, ends, facts)
		}
	}
	for i := range facts {
		f := &facts[i]
		if f.set == 0 {
			continue
		}
		ax := &t.nodes[i]
		for _, e := range [...]struct {
			name string
			bit  uint8
			v    int32
		}{{"rowindex", gfRI, f.ri}, {"rowcount", gfRC, f.rc}, {"colindex", gfCI, f.ci}, {"colcount", gfCC, f.cc}, {"rowspan", gfRS, f.rs}, {"colspan", gfCS, f.cs}} {
			if f.set&e.bit != 0 {
				ax.props = append(ax.props, pInt(e.name, int(e.v)))
			}
		}
	}
}

// subtreeEnds gives, per node, the index just past its subtree.
func (t *AXTree) subtreeEnds() []int32 {
	ends := make([]int32, len(t.nodes))
	var open []int32
	for i := range t.nodes {
		for len(open) > 0 && t.nodes[open[len(open)-1]].depth >= t.nodes[i].depth {
			ends[open[len(open)-1]] = int32(i)
			open = open[:len(open)-1]
		}
		open = append(open, int32(i))
	}
	for _, o := range open {
		ends[o] = int32(len(t.nodes))
	}
	return ends
}

type gridRow struct {
	id    int32
	group int32 // row group node, or the grid itself
	rank  int8  // thead 0, other 1, tfoot 2: the footer's rows come last
	cells []int32
}

// placeGrid numbers the rows of one grid in table order, places its cells in
// slots the way the table processing model does and states what the author
// did not.
func (t *AXTree) placeGrid(id int32, ends []int32, facts []gridFact) {
	var rows []*gridRow
	var openRows, openGroups []int32
	cells := 0
	for j := id + 1; j < ends[id]; j++ {
		n := &t.nodes[j]
		for len(openRows) > 0 && ends[openRows[len(openRows)-1]] <= j {
			openRows = openRows[:len(openRows)-1]
		}
		for len(openGroups) > 0 && ends[openGroups[len(openGroups)-1]] <= j {
			openGroups = openGroups[:len(openGroups)-1]
		}
		if n.kind != kElement || n.ignored {
			continue
		}
		switch {
		case isGridRole(n.role):
			j = ends[j] - 1 // a nested grid's parts are its own
		case n.role == "rowgroup":
			openGroups = append(openGroups, j)
		case n.role == "row":
			g := gridRow{id: j, group: id, rank: 1}
			if len(openGroups) > 0 {
				g.group = openGroups[len(openGroups)-1]
				switch gn := t.doc.NodeAt(int(t.nodes[g.group].dom)); {
				case gn.Is("thead"):
					g.rank = 0
				case gn.Is("tfoot"):
					g.rank = 2
				}
			}
			rows = append(rows, &g)
			openRows = append(openRows, j)
		case isCellRole(n.role) && len(openRows) > 0 && cells < gridMaxCells:
			cells++
			r := rows[len(rows)-1]
			if r.id != openRows[len(openRows)-1] {
				for k := len(rows) - 1; k >= 0; k-- {
					if rows[k].id == openRows[len(openRows)-1] {
						r = rows[k]
						break
					}
				}
			}
			r.cells = append(r.cells, j)
		}
	}
	sort.SliceStable(rows, func(a, b int) bool { return rows[a].rank < rows[b].rank })

	// The last row of each group, where a span that reaches the group's end stops.
	groupEnd := map[int32]int{}
	for p, r := range rows {
		groupEnd[r.group] = p + 1
	}

	set := func(i int32, bit uint8, p *int32, v int) {
		if facts[i].set&bit == 0 {
			facts[i].set |= bit
			*p = int32(v)
		}
	}

	busy := make([]int, gridMaxCols+1) // first row each column is free again
	work, cols := 0, 0
	rowOff := 0
	for p, r := range rows {
		f := &facts[r.id]
		if f.set&gfRI != 0 {
			rowOff = int(f.ri) - 1 - p
		} else {
			set(r.id, gfRI, &f.ri, p+1+rowOff)
		}
		ri := int(facts[r.id].ri)
		colOff := 0
		c := 0
		for _, cid := range r.cells {
			cf := &facts[cid]
			cn := t.doc.NodeAt(int(t.nodes[cid].dom))
			native := cn.Is("td") || cn.Is("th")
			cs, rs := 1, 1
			if cf.set&gfCS != 0 {
				cs = int(cf.cs)
			} else if native {
				if v, ok := cn.Get("colspan"); ok {
					if x, ok := parseInt(v); ok && x >= 1 {
						cs = x
					}
				}
			}
			rsZero := false
			if cf.set&gfRS != 0 {
				rs = int(cf.rs)
			} else if v, ok := cn.Get("aria-rowspan"); ok && !native && isZeroInt(v) {
				rsZero = true
			} else if native {
				if v, ok := cn.Get("rowspan"); ok {
					if x, ok := parseInt(v); ok && x >= 0 {
						rs, rsZero = x, x == 0
					}
				}
			}
			if cs > gridMaxCols {
				cs = gridMaxCols
			}
			if rs > gridMaxRows {
				rs = gridMaxRows
			}
			end := groupEnd[r.group]
			span := rs
			if rsZero || p+span > end {
				span = end - p
			}
			// Find the first column that is free in this row.
			for c < gridMaxCols && busy[c] > p {
				c++
				work++
			}
			work += cs
			if work > gridWorkLimit {
				return
			}
			if cf.set&gfCI != 0 {
				colOff = int(cf.ci) - 1 - c
			} else {
				set(cid, gfCI, &cf.ci, c+1+colOff)
			}
			if cf.set&gfRI == 0 {
				set(cid, gfRI, &cf.ri, ri)
			}
			set(cid, gfCS, &cf.cs, cs)
			if rsZero || cf.set&gfRS == 0 {
				cf.set |= gfRS
				cf.rs = int32(span)
			}
			for cc := c; cc < c+cs && cc < gridMaxCols; cc++ {
				busy[cc] = p + span
			}
			c += cs
			if c > cols {
				cols = c
			}
		}
	}
	gf := &facts[id]
	set(id, gfRC, &gf.rc, len(rows))
	set(id, gfCC, &gf.cc, cols)
}

func isZeroInt(s string) bool {
	x, ok := parseInt(s)
	return ok && x == 0
}
