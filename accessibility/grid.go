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
	for _, p := range n.full().props {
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

// gridCtx holds the facts and subtree ends of the nodes from base on, indexed
// from there, so that one table can be placed without touching the others.
type gridCtx struct {
	base  int32
	ends  []int32 // absolute index just past each node's subtree
	facts []gridFact
}

func (g *gridCtx) end(i int32) int32      { return g.ends[i-g.base] }
func (g *gridCtx) fact(i int32) *gridFact { return &g.facts[i-g.base] }

// gridAttrs are the attributes that state the six facts, each with the lowest
// value the ARIA specification allows.
var gridAttrs = [...]struct {
	attr string
	bit  uint8
	min  int
}{{"aria-rowindex", gfRI, 1}, {"aria-rowcount", gfRC, -1}, {"aria-colindex", gfCI, 1}, {"aria-colcount", gfCC, -1}, {"aria-rowspan", gfRS, 1}, {"aria-colspan", gfCS, 1}}

// gridPropNames are the names of the properties passGrid writes.
var gridPropNames = setOf(`rowindex rowcount colindex colcount rowspan colspan`)

// passGrid fills the row and column facts of every table, grid and tree grid
// and of the rows and cells in them.
func (t *AXTree) passGrid() { t.passGridRange(0, int32(len(t.nodes))) }

// passGridRange is passGrid for the nodes from lo up to hi, which must end
// where a subtree does.
func (t *AXTree) passGridRange(lo, hi int32) {
	var g gridCtx
	var tables []int32
	for i := lo; i < hi; i++ {
		ax := &t.nodes[i]
		if ax.kind != kElement || ax.ignored {
			continue
		}
		table := isGridRole(ax.role)
		if !table && ax.role != "row" && !isCellRole(ax.role) {
			continue
		}
		if table {
			tables = append(tables, i)
		}
		n := t.doc.NodeAt(int(ax.dom))
		for _, a := range gridAttrs {
			v, has := n.Get(a.attr)
			if !has {
				continue
			}
			x, ok := parseInt(v)
			if !ok || x < a.min {
				continue
			}
			if g.facts == nil {
				g = gridCtx{base: lo, facts: make([]gridFact, hi-lo)}
			}
			f := g.fact(i)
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
		if g.facts == nil {
			g = gridCtx{base: lo, facts: make([]gridFact, hi-lo)}
		}
		g.ends = t.subtreeEnds(lo, hi)
		for _, id := range tables {
			t.placeGrid(id, &g)
		}
	}
	for k := range g.facts {
		f := &g.facts[k]
		if f.set == 0 {
			continue
		}
		ax := &t.nodes[lo+int32(k)]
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

// subtreeEnds gives, per node from lo up to hi, the index just past its
// subtree (never beyond hi).
func (t *AXTree) subtreeEnds(lo, hi int32) []int32 {
	ends := make([]int32, hi-lo)
	var open []int32
	for i := lo; i < hi; i++ {
		for len(open) > 0 && t.nodes[open[len(open)-1]].depth >= t.nodes[i].depth {
			ends[open[len(open)-1]-lo] = i
			open = open[:len(open)-1]
		}
		open = append(open, i)
	}
	for _, o := range open {
		ends[o-lo] = hi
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
func (t *AXTree) placeGrid(id int32, g *gridCtx) {
	var rows []*gridRow
	var openRows, openGroups []int32
	var openPos []int // position in rows of each open row
	cells := 0
	for j := id + 1; j < g.end(id); j++ {
		n := &t.nodes[j]
		for len(openRows) > 0 && g.end(openRows[len(openRows)-1]) <= j {
			openRows = openRows[:len(openRows)-1]
			openPos = openPos[:len(openPos)-1]
		}
		for len(openGroups) > 0 && g.end(openGroups[len(openGroups)-1]) <= j {
			openGroups = openGroups[:len(openGroups)-1]
		}
		if n.kind != kElement || n.ignored {
			continue
		}
		switch {
		case isGridRole(n.role):
			j = g.end(j) - 1 // a nested grid's parts are its own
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
			openPos = append(openPos, len(rows)-1)
		case isCellRole(n.role) && len(openRows) > 0 && cells < gridMaxCells:
			cells++
			// The cell belongs to the innermost open row, which is not the
			// last one made when rows nest.
			r := rows[openPos[len(openPos)-1]]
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
		if g.fact(i).set&bit == 0 {
			g.fact(i).set |= bit
			*p = int32(v)
		}
	}

	busy := make([]int, gridMaxCols+1) // first row each column is free again
	work, cols := 0, 0
	rowOff := 0
	for p, r := range rows {
		f := g.fact(r.id)
		if f.set&gfRI != 0 {
			rowOff = int(f.ri) - 1 - p
		} else {
			set(r.id, gfRI, &f.ri, p+1+rowOff)
		}
		ri := int(g.fact(r.id).ri)
		colOff := 0
		c := 0
		for _, cid := range r.cells {
			cf := g.fact(cid)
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
	gf := g.fact(id)
	set(id, gfRC, &gf.rc, len(rows))
	set(id, gfCC, &gf.cc, cols)
}

func isZeroInt(s string) bool {
	x, ok := parseInt(s)
	return ok && x == 0
}
