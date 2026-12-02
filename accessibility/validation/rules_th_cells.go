package validation

import "recursiveai.org/go/onehtml"

// th-has-data-cells (ACT d0f69e): every header cell of a table is assigned to
// at least one cell. The grid follows the HTML table model (colspan, rowspan)
// for native tables and aria-colspan / aria-rowspan for ARIA tables. A column
// header describes the cells below it, a row header the cells to its right,
// and a cell with a headers attribute is described by the cells that attribute
// lists and by nothing else.

func init() {
	register(spec{id: "th-has-data-cells", act: "d0f69e", axe: true, crit: "1.3.1", impact: Serious, tags: "cat.tables",
		desc:  "Every header cell of a table is assigned to at least one cell.",
		help:  "Add the cells the header describes, or make it a data cell.",
		noFix: "which cells a header describes is a structural choice"}, ruleThHasDataCells)
}

const (
	maxGridSlots = 1 << 22 // slots (cells times the area they span) one page may place
	maxGridSpan  = 1000
	maxRowSpan   = 4096 // rowspan counted against the slot limit; HTML allows 65534
)

type gridCell struct {
	el     onehtml.Node
	role   string
	r0, r1 int // rows [r0, r1)
	c0, c1 int // columns [c0, c1)
	// headerIDs holds the ids of a headers attribute; the cell has no other
	// headers.
	headerIDs []string
}

type tableGrid struct {
	root     onehtml.Node
	cells    []*gridCell
	rows     int
	nextRow  int
	nextCol  int
	occupied map[int64]bool
}

func isTableRole(r string) bool { return r == "table" || r == "grid" || r == "treegrid" }

func isGridCellRole(r string) bool {
	return r == "cell" || r == "gridcell" || r == "columnheader" || r == "rowheader"
}

func slotKey(r, c int) int64 { return int64(r)<<32 | int64(c) }

// gridCtx is what an element inherits from its parent: the table it is in and
// the row it is in.
type gridCtx struct {
	g   *tableGrid
	row int
}

// gridRole is the role of a cell for grid purposes. A th with no scope and
// no role attribute is a row header when its row holds a data cell, else a
// column header (the "auto" scope of the HTML table model).
func gridRole(n onehtml.Node) string {
	role := roleOf(n)
	if !n.Is("th") || explicitRole(n) != "" {
		return role
	}
	s, _ := n.Get("scope")
	switch lower(trim(s)) {
	case "row", "rowgroup":
		return "rowheader"
	case "col", "column", "colgroup", "columngroup":
		return "columnheader"
	}
	if tr := n.Parent(); tr.Valid() && tr.Is("tr") {
		for c := range tr.Children() {
			if c.Is("td") {
				return "rowheader"
			}
		}
	}
	return "columnheader"
}

// scanGrids finds the tables of the page and places their cells. It never
// recurses: elements come in document order, so an element's context is its
// parent's, already known. Tables that would need more than maxGridSlots
// slots are left out.
func scanGrids(p *Page) []*tableGrid {
	var grids []*tableGrid
	ctxs := map[onehtml.Node]gridCtx{}
	slots := 0
	for _, n := range p.ElementList() {
		c := ctxs[n.Parent()]
		role := roleOf(n)
		switch {
		case isTableRole(role):
			g := &tableGrid{root: n, occupied: map[int64]bool{}}
			grids = append(grids, g)
			c = gridCtx{g, -1}
		case role == "row" && c.g != nil:
			c.row = c.g.nextRow
			c.g.nextRow++
			c.g.nextCol = 0
			c.g.rows = max(c.g.rows, c.row+1)
		case c.g != nil && c.row >= 0 && isGridCellRole(gridRole(n)):
			g := c.g
			native := n.Is("td") || n.Is("th")
			ca, ra := "aria-colspan", "aria-rowspan"
			if native {
				ca, ra = "colspan", "rowspan"
			}
			cs, rs := 1, 1
			if v, ok := n.Get(ca); ok {
				if k, ok := parseInt(trim(v)); ok && k >= 1 {
					cs = min(k, maxGridSpan)
				}
			}
			if v, ok := n.Get(ra); ok {
				if k, ok := parseInt(trim(v)); ok && k >= 0 {
					rs = min(k, maxRowSpan)
				}
			}
			cost := cs * max(rs, 1)
			if slots += cost; slots > maxGridSlots {
				g.cells = nil
				g.occupied = nil
				break
			}
			if g.occupied == nil {
				break
			}
			col := g.nextCol
			for g.occupied[slotKey(c.row, col)] {
				col++
			}
			cell := &gridCell{el: n, role: gridRole(n), r0: c.row, r1: c.row + rs, c0: col, c1: col + cs}
			if rs == 0 {
				cell.r1 = -1 // to the end of the table, fixed up once the rows are known
			}
			if native {
				if v, ok := n.Get("headers"); ok {
					cell.headerIDs = fields(v)
				}
			}
			g.cells = append(g.cells, cell)
			for rr := c.row; rr < max(cell.r1, c.row+1); rr++ {
				for cc := col; cc < col+cs; cc++ {
					g.occupied[slotKey(rr, cc)] = true
				}
			}
			g.nextCol = col + cs
			g.rows = max(g.rows, c.row+rs)
		}
		if c.g != nil {
			ctxs[n] = c
		}
	}
	for _, g := range grids {
		for _, c := range g.cells {
			if c.r1 < 0 {
				c.r1 = g.rows
			}
		}
		g.occupied = nil
	}
	return grids
}

func ruleThHasDataCells(p *Page, r *Reporter) {
	for _, g := range scanGrids(p) {
		if len(g.cells) == 0 {
			continue
		}
		// The deepest row (column) that holds a cell without a headers
		// attribute in each column (row): a column header is assigned when
		// one lies below it, a row header when one lies to its right.
		lastRow := map[int]int{}
		lastCol := map[int]int{}
		ids := map[string]*gridCell{}
		for _, c := range g.cells {
			if id, ok := c.el.Get("id"); ok && id != "" && ids[id] == nil {
				ids[id] = c
			}
			if len(c.headerIDs) > 0 {
				continue
			}
			for col := c.c0; col < c.c1; col++ {
				lastRow[col] = max(lastRow[col], c.r1-1)
			}
			for row := c.r0; row < c.r1; row++ {
				lastCol[row] = max(lastCol[row], c.c1-1)
			}
		}
		named := map[*gridCell]bool{}
		for _, c := range g.cells {
			for _, id := range c.headerIDs {
				if t := ids[id]; t != nil && t != c {
					named[t] = true
				}
			}
		}
		unassigned := false
		for _, c := range g.cells {
			if c.role != "columnheader" && c.role != "rowheader" {
				continue
			}
			if !p.Exposed(c.el) {
				continue
			}
			assigned := named[c]
			if !assigned && c.role == "columnheader" {
				for col := c.c0; col < c.c1 && !assigned; col++ {
					assigned = lastRow[col] >= c.r1
				}
			}
			if !assigned && c.role == "rowheader" {
				for row := c.r0; row < c.r1 && !assigned; row++ {
					assigned = lastCol[row] >= c.c1
				}
			}
			if assigned {
				r.Passed(c.el, "The header cell describes at least one cell.")
			} else {
				unassigned = true
				r.Failed(c.el, "The header cell is not assigned to any cell.")
			}
		}
		// axe judges the table as a whole and can only ask for a review
		// (ACT's verdict on each header is the one above).
		if g.root.IsElement() && p.Exposed(g.root) {
			if unassigned {
				r.CantTell(g.root, "A header of the table is not assigned to any cell; check the table.").InAspect("axe")
			} else {
				r.Passed(g.root, "Every header of the table is assigned to a cell.").InAspect("axe")
			}
		}
	}
}
