package validation

import "recursiveai.org/go/onehtml"

func init() {
	register(spec{id: "td-headers-attr", act: "a25f45", axe: true, crit: "1.3.1", impact: Serious, tags: "cat.tables",
		desc: "Every cell that has a headers attribute refers only to other cells of the same table.",
		help: "Make each id in headers name a header or data cell of the same table.", noFix: "which cell should be referenced is a structural choice"},
		ruleTDHeaders)
}

func isCellEl(n onehtml.Node) bool {
	if n.Is("td") || n.Is("th") {
		return true
	}
	switch explicitRole(n) {
	case "cell", "gridcell", "columnheader", "rowheader":
		return true
	}
	return false
}

// tableOf returns the nearest table element above n.
func tableOf(n onehtml.Node) onehtml.Node {
	for a := range n.Ancestors() {
		if a.Is("table") {
			return a
		}
	}
	return onehtml.Node{}
}

func ruleTDHeaders(p *Page, r *Reporter) {
	// axe judges each data table as a whole; the ACT rule judges the cells
	// that have a headers attribute. Table results carry the aspect "axe".
	tables := map[onehtml.Node]bool{} // table -> has a failing cell
	var order []onehtml.Node
	for _, n := range p.ElementList() {
		if !(n.Is("td") || n.Is("th")) {
			continue
		}
		tbl := tableOf(n)
		if !tbl.Valid() || !p.Rendered(tbl) || offScreen(p, tbl) {
			continue
		}
		if er := explicitRole(tbl); er == "presentation" || er == "none" {
			continue
		}
		if _, seen := tables[tbl]; !seen {
			tables[tbl] = false
			order = append(order, tbl)
		}
		v, ok := n.Get("headers")
		toks := fields(v)
		if !ok || len(toks) == 0 {
			continue
		}
		var fs []Finding
		for _, tok := range toks {
			good := false
			for _, t := range p.ByID(tok) {
				if t != n && isCellEl(t) && tableOf(t) == tbl {
					good = true
					break
				}
			}
			if !good {
				fs = append(fs, Finding{Attribute: "headers", Value: tok, Message: "is not another cell of this table"})
			}
		}
		if len(fs) > 0 {
			tables[tbl] = true
			r.Failed(n, "The headers attribute refers to something that is not a cell of the same table.", fs...)
		} else {
			r.Passed(n, "The headers attribute refers to cells of the same table.")
		}
	}
	for _, tbl := range order {
		if tables[tbl] {
			r.Failed(tbl, "A cell of the table has a headers attribute that refers outside the table.").InAspect("axe")
		} else {
			r.Passed(tbl, "The headers attributes of the table are consistent.").InAspect("axe")
		}
	}
}
