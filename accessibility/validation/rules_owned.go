package validation

import (
	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// Required owned elements and required context roles (WAI-ARIA 1.2, "Required
// Owned Elements" and "Required Context Role"). Both read the accessibility
// tree, so aria-owns and the nodes the tree ignores are already resolved:
// a plain div between a list and its items is looked through, a div with
// aria-live is not.

func init() {
	register(spec{id: "aria-required-children", act: "bc4a75", axe: true, crit: "1.3.1", impact: Critical, tags: "cat.aria",
		desc:  "An element with a role that needs owned elements (a list, a menu, a grid, ...) owns at least one, and owns only elements of the required roles.",
		help:  "Give the element the children its role requires, or use a role that needs none.",
		noFix: "adding items is content and wrapping changes structure"}, ruleRequiredChildren)
	register(spec{id: "aria-required-parent", act: "ff89c9", axe: true, crit: "1.3.1", impact: Critical, tags: "cat.aria",
		desc:  "An element whose role needs a context (a list item in a list, a tab in a tab list, ...) has a parent of that role.",
		help:  "Put the element inside an element with the role it needs.",
		noFix: "the right container is a layout decision"}, ruleRequiredParent)
}

// ownedRoles lists, per role, the roles its children must have. Roles with
// an entry in groupLike may hold those wrapper roles between themselves and
// the required children.
var ownedRoles = map[string][]string{
	"feed":       {"article"},
	"grid":       {"row", "rowgroup"},
	"list":       {"listitem"},
	"listbox":    {"option"},
	"menu":       {"menuitem", "menuitemcheckbox", "menuitemradio"},
	"menubar":    {"menuitem", "menuitemcheckbox", "menuitemradio"},
	"radiogroup": {"radio"},
	"row":        {"cell", "columnheader", "gridcell", "rowheader"},
	"rowgroup":   {"row"},
	"table":      {"row", "rowgroup"},
	"tablist":    {"tab"},
	"tree":       {"treeitem"},
	"treegrid":   {"row", "rowgroup"},
}

// wrapperRole is the role a container may have between itself and the
// required children: a group inside a list, menu, listbox or tree, a row
// group inside a table or grid.
func wrapperRole(container, child string) bool {
	switch container {
	case "list", "listbox", "menu", "menubar", "tree":
		return child == "group"
	case "grid", "table", "treegrid":
		return child == "rowgroup"
	}
	return false
}

// contextRoles lists, per role, the roles that may be its parent.
var contextRoles = map[string][]string{
	"cell":             {"row"},
	"columnheader":     {"row"},
	"gridcell":         {"row"},
	"rowheader":        {"row"},
	"row":              {"grid", "rowgroup", "table", "treegrid"},
	"rowgroup":         {"grid", "table", "treegrid"},
	"listitem":         {"list", "directory"},
	"menuitem":         {"group", "menu", "menubar"},
	"menuitemcheckbox": {"group", "menu", "menubar"},
	"menuitemradio":    {"group", "menu", "menubar"},
	"option":           {"listbox"},
	"tab":              {"tablist"},
	"treeitem":         {"group", "tree"},
	"doc-biblioentry":  {"doc-bibliography"},
	"doc-endnote":      {"doc-endnotes"},
}

// A group may sit between an item and its context for these roles.
func throughGroup(role string) bool {
	switch role {
	case "listitem", "option":
		return true
	}
	return false
}

// busy reports, for every element, whether it or an ancestor has
// aria-busy="true"; content that is still loading is exempt from the
// owned-elements check.
func busyMap(p *Page) map[onehtml.Node]bool {
	m := map[onehtml.Node]bool{}
	for _, n := range p.ElementList() {
		b := false
		if v, ok := n.Get("aria-busy"); ok && lower(trim(v)) == "true" {
			b = true
		}
		if !b {
			if par := n.Parent(); par.Valid() && m[par] {
				b = true
			}
		}
		if b {
			m[n] = true
		}
	}
	return m
}

func inRoles(list []string, role string) bool {
	for _, r := range list {
		if r == role {
			return true
		}
	}
	return false
}

func ruleRequiredChildren(p *Page, r *Reporter) {
	var busy map[onehtml.Node]bool
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) {
			continue
		}
		role := explicitRole(n)
		if role == "" || role == nativeRole(n) {
			continue
		}
		req := ownedRoles[role]
		if req == nil || !p.Exposed(n) {
			continue
		}
		if busy == nil {
			busy = busyMap(p)
		}
		if busy[n] {
			continue
		}
		ax, ok := p.AX(n)
		if !ok {
			continue
		}
		found, bad := 0, ""
		stack := [][]accessibility.Node{childrenOf(ax)}
		visited := 0
		for len(stack) > 0 && bad == "" {
			top := stack[len(stack)-1]
			if len(top) == 0 {
				stack = stack[:len(stack)-1]
				continue
			}
			x := top[0]
			stack[len(stack)-1] = top[1:]
			if visited++; visited > 1<<20 {
				break
			}
			if x.IsText() || x.IsGenerated() {
				continue
			}
			xr := x.Role()
			switch {
			case inRoles(req, xr):
				found++
			case wrapperRole(role, xr):
				stack = append(stack, childrenOf(x))
			default:
				bad = xr
			}
		}
		switch {
		case bad != "":
			r.Failed(n, "The element owns an element whose role its own role does not allow.",
				Finding{Attribute: "role", Value: role, Message: "owns an element with the role " + bad})
		case found == 0:
			r.Failed(n, "The element owns none of the elements its role requires.",
				Finding{Attribute: "role", Value: role, Message: "requires owned " + joinRoles(req)})
		default:
			r.Passed(n, "The element owns elements of the roles it requires.")
		}
	}
}

func childrenOf(n accessibility.Node) []accessibility.Node {
	var out []accessibility.Node
	for c := range n.Exposed() {
		out = append(out, c)
	}
	return out
}

func joinRoles(l []string) string {
	s := ""
	for i, r := range l {
		if i > 0 {
			s += ", "
		}
		s += r
	}
	return s
}

func ruleRequiredParent(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) {
			continue
		}
		role := explicitRole(n)
		if role == "" || role == nativeRole(n) {
			continue
		}
		ctx := contextRoles[role]
		if ctx == nil || !p.Exposed(n) {
			continue
		}
		ax, ok := p.AX(n)
		if !ok {
			continue
		}
		good := false
		for q := ax.Parent(); q.Valid(); q = q.Parent() {
			if q.Ignored() {
				continue
			}
			qr := q.Role()
			if inRoles(ctx, qr) {
				good = true
				break
			}
			if qr == "group" && throughGroup(role) {
				continue
			}
			break
		}
		if good {
			r.Passed(n, "The element is inside an element of the role it needs.")
		} else {
			r.Failed(n, "The element is not inside an element of the role it needs.",
				Finding{Attribute: "role", Value: role, Message: "requires a parent with the role " + joinRoles(ctx)})
		}
	}
}
