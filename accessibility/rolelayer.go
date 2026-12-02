package accessibility

import (
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/internal/ariadata"
)

// RoleDiagnostic is one finding of the role layer about an element's role or
// ARIA attributes.
type RoleDiagnostic struct {
	// Kind is one of "invalid-role-token", "abstract-role",
	// "prohibited-attribute", "unsupported-attribute", "deprecated-attribute",
	// "unknown-attribute", "invalid-attribute-value", "broken-id-reference",
	// "missing-required-attribute" and "limit-exceeded".
	Kind string
	// Attribute is the attribute the finding is about ("role" for role
	// tokens); empty for "limit-exceeded".
	Attribute string
}

// ImplicitProperty is an ARIA state or property that an element's native
// markup states (HTML-AAM section 3.6), such as aria-required for an input
// with the required attribute.
type ImplicitProperty struct{ Name, Value string }

// RoleReport is the role layer's account of one element.
type RoleReport struct {
	// Role is the computed role. A native img is "image", as WAI-ARIA's
	// Graphics module spells the role; children of a role whose children are
	// presentational are "none".
	Role string
	// Origin says how the role was reached; [RoleChildrenPresentational] is
	// reported here and not by [Node.RoleOrigin].
	Origin RoleOrigin
	// Explicit is the first valid, non-abstract token of the role attribute,
	// and Implicit the role the element's markup alone gives it.
	Explicit, Implicit string
	// RoleWhenNamed is the role the element would have with an accessible
	// name, when that differs from Role (a section is a region only when it
	// has one).
	RoleWhenNamed string
	// Presentational is true when Role is "none".
	Presentational bool
	// Focusable, Disabled and Inert are the element's state by markup and
	// style: see [Focus]; a disabled attribute or aria-disabled; and an inert
	// ancestor-or-self.
	Focusable, Disabled, Inert bool
	Diagnostics                []RoleDiagnostic
	ImplicitProperties         []ImplicitProperty
}

// RoleChildrenPresentational: the element is inside a role whose children
// are presentational (a button's contents, say) and keeps no role of its own.
const RoleChildrenPresentational RoleOrigin = "children-presentational"

// RoleOption configures [AXTree.ElementRole].
type RoleOption func(*roleConfig)

type roleConfig struct {
	hasName   *bool
	maxTokens int
	maxDiags  int
	maxIDRefs int
}

// WithHasAccessibleName decides the roles that exist only for a named
// element (section, form, region) as if the element had or lacked a name,
// instead of asking the tree.
func WithHasAccessibleName(has bool) RoleOption { return func(c *roleConfig) { c.hasName = &has } }

// WithMaxRoleTokens bounds how many tokens of the role attribute are read
// (default 64); one more is a "limit-exceeded" diagnostic.
func WithMaxRoleTokens(n int) RoleOption { return func(c *roleConfig) { c.maxTokens = n } }

// WithMaxRoleDiagnostics bounds the diagnostics of one element (default 64);
// the last is then "limit-exceeded".
func WithMaxRoleDiagnostics(n int) RoleOption { return func(c *roleConfig) { c.maxDiags = n } }

// WithMaxRoleIDReferences bounds how many IDs of one attribute are looked up
// (default 4096).
func WithMaxRoleIDReferences(n int) RoleOption { return func(c *roleConfig) { c.maxIDRefs = n } }

// ElementRole reports the role layer's view of an element of the document:
// its role and where it came from, state, native ARIA properties, and the
// problems with its role and aria-* attributes. Elements the tree leaves out
// are reported too. A node that is not an element of the tree's document gets
// the zero report.
func (t *AXTree) ElementRole(n onehtml.Node, options ...RoleOption) RoleReport {
	cfg := roleConfig{maxTokens: 64, maxDiags: 64, maxIDRefs: 4096}
	for _, o := range options {
		if o != nil {
			o(&cfg)
		}
	}
	var r RoleReport
	if !t.ok() || !n.IsElement() || n.Document() != t.doc || n.Index() >= len(t.roles) {
		return r
	}
	idx := n.Index()
	ri := t.roles[idx]
	if cfg.hasName != nil {
		has := *cfg.hasName
		ri = t.computeRole(n, func() bool { return has })
	} else if alt := t.computeRole(n, func() bool { return true }); alt.role != ri.role {
		r.RoleWhenNamed = spellRole(n, alt)
	}
	role := ri.role
	r.Origin, r.Implicit = ri.origin, ri.implicit
	r.Role = spellRole(n, ri)
	if t.childrenPresentationalUnder(n) && ri.origin != RoleExplicit {
		r.Role, r.Origin, role = "none", RoleChildrenPresentational, "none"
	}
	if r.Origin == RoleInheritedPresentational {
		r.Role = "none"
	}
	r.Presentational = r.Role == "none"
	r.Focusable = t.isFocusable(n)
	r.Inert = t.hid[idx]&hInert != 0
	if v, set := ariaBoolAttr(n, "aria-disabled"); set {
		r.Disabled = v
	} else {
		r.Disabled = t.isDisabledNative(n)
	}
	var toks []string
	if v, ok := n.Get("role"); ok {
		toks = fields(v)
	}
	r.Diagnostics = t.roleDiagnostics(n, role, toks, &r, cfg)
	if e := r.Explicit; e != "" && e != "region" && e != "form" && (r.Origin == RoleImplicit || r.Origin == RoleInheritedPresentational) {
		// The tree drops some explicit roles out of context (an option
		// outside a listbox); the role layer reports what the author wrote.
		r.Role, r.Origin, r.Presentational = e, RoleExplicit, e == "none" || e == "presentation"
	}
	r.ImplicitProperties = t.implicitProperties(n)
	return r
}

// spellRole gives the role the way the role layer names it: a native img is
// "image".
func spellRole(n onehtml.Node, ri roleInfo) string {
	if ri.role == "img" && !ri.explicit && n.Is("img") {
		return "image"
	}
	if ri.explicit && ri.role == "img" {
		for _, tok := range fields(attrOr(n, "role")) {
			if asciiLower(tok) == "image" {
				return "image"
			}
			if asciiLower(tok) == "img" {
				break
			}
		}
	}
	return ri.role
}

// childrenPresentationalUnder reports whether a non-focusable element lies
// inside a role whose children are presentational (WAI-ARIA 1.2 "Children
// Presentational").
func (t *AXTree) childrenPresentationalUnder(n onehtml.Node) bool {
	if t.focusableByMarkup(n) {
		return false
	}
	for p := n.Parent(); p.IsElement(); p = p.Parent() {
		if childrenPresentational[t.roles[p.Index()].role] {
			return true
		}
	}
	return false
}

func (t *AXTree) roleDiagnostics(n onehtml.Node, role string, toks []string, r *RoleReport, cfg roleConfig) []RoleDiagnostic {
	var out []RoleDiagnostic
	full := false
	add := func(kind, attr string) {
		if full {
			return
		}
		if len(out) >= cfg.maxDiags {
			out = append(out, RoleDiagnostic{Kind: "limit-exceeded"})
			full = true
			return
		}
		out = append(out, RoleDiagnostic{Kind: kind, Attribute: attr})
	}
	found := false
	for i, tok := range toks {
		if i >= cfg.maxTokens {
			add("limit-exceeded", "")
			break
		}
		switch {
		case ariadata.IsAbstract(tok):
			add("abstract-role", "role")
		case !ariadata.ValidRole(tok):
			add("invalid-role-token", "role")
		default:
			r.Explicit = asciiLower(tok)
			found = true
		}
		if found {
			break
		}
	}
	def := ariadata.Roles[role]
	if role == "image" {
		def = ariadata.Roles["img"]
	}
	for a := range n.Attrs() {
		name := asciiLower(a.Name())
		if !strings.HasPrefix(name, "aria-") {
			continue
		}
		val := trimSpace(a.Value())
		if val == "" {
			continue
		}
		ad, known := ariadata.Attrs[name]
		switch {
		case !known:
			add("unknown-attribute", name)
			continue
		case name == "aria-grabbed" || name == "aria-dropeffect":
			add("deprecated-attribute", name)
			continue
		}
		if ariadata.NameProhibited[role] && (name == "aria-label" || name == "aria-labelledby") {
			add("prohibited-attribute", name)
		} else if !ad.Global && (def == nil || !def.Supported[name]) {
			add("unsupported-attribute", name)
		}
		if !validAriaValue(name, ad, val) {
			add("invalid-attribute-value", name)
			continue
		}
		if ad.Kind == ariadata.KID || ad.Kind == ariadata.KIDs {
			for i, id := range fields(val) {
				if i >= cfg.maxIDRefs {
					break
				}
				if _, ok := t.ids[id]; !ok {
					add("broken-id-reference", name)
					break
				}
			}
		}
	}
	if def != nil && !t.nativeSupplies(n) {
		for _, req := range def.Required {
			if !n.Has(req) {
				add("missing-required-attribute", req)
			}
		}
	}
	return out
}

// nativeSupplies reports whether the element's own markup states the
// required ARIA attributes of its role (a checkbox input has its checked
// state, a range its value, a heading its level).
func (t *AXTree) nativeSupplies(n onehtml.Node) bool {
	if n.Namespace() != onehtml.HTML {
		return false
	}
	switch n.Name() {
	case "input", "select", "textarea", "progress", "meter", "option", "h1", "h2", "h3", "h4", "h5", "h6":
		return true
	}
	return false
}

// intMinimum is the smallest integer each integer attribute accepts
// (WAI-ARIA 1.2): level, posinset, colindex, colspan and rowindex start at 1,
// rowspan at 0, and the counts and set size may be -1 for "unknown".
var intMinimum = map[string]int{
	"aria-level": 1, "aria-posinset": 1, "aria-colindex": 1, "aria-colspan": 1, "aria-rowindex": 1,
	"aria-rowspan": 0, "aria-setsize": -1, "aria-colcount": -1, "aria-rowcount": -1,
}

func validAriaValue(name string, d *ariadata.Attr, v string) bool {
	lv := asciiLower(v)
	switch d.Kind {
	case ariadata.KBool:
		return lv == "true" || lv == "false"
	case ariadata.KBoolU:
		return lv == "true" || lv == "false" || lv == "undefined"
	case ariadata.KTri:
		return lv == "true" || lv == "false" || lv == "mixed" || lv == "undefined"
	case ariadata.KToken:
		for _, x := range d.Values {
			if lv == x {
				return true
			}
		}
		return false
	case ariadata.KTokens:
		for _, tok := range fields(lv) {
			ok := false
			for _, x := range d.Values {
				if tok == x {
					ok = true
				}
			}
			if !ok {
				return false
			}
		}
		return true
	case ariadata.KInt:
		i, err := strconv.Atoi(v)
		return err == nil && i >= intMinimum[name]
	case ariadata.KNum:
		_, err := strconv.ParseFloat(v, 64)
		return err == nil
	case ariadata.KID:
		return len(fields(v)) == 1
	}
	return true
}

// implicitProperties lists the ARIA properties native markup states, in a
// fixed order (HTML-AAM section 3.6).
func (t *AXTree) implicitProperties(n onehtml.Node) []ImplicitProperty {
	var out []ImplicitProperty
	if n.Namespace() != onehtml.HTML {
		return out
	}
	add := func(name string) { out = append(out, ImplicitProperty{name, "true"}) }
	name := n.Name()
	switch name {
	case "input", "select", "textarea":
		if n.Has("required") {
			add("aria-required")
		}
	}
	if t.isDisabledNative(n) {
		add("aria-disabled")
	}
	switch name {
	case "input", "textarea":
		if n.Has("readonly") {
			add("aria-readonly")
		}
	}
	if name == "select" && n.Has("multiple") {
		add("aria-multiselectable")
	}
	if name == "textarea" {
		add("aria-multiline")
	}
	if name == "input" {
		switch asciiLower(trimSpace(attrOr(n, "type"))) {
		case "checkbox", "radio":
			if n.Has("checked") {
				add("aria-checked")
			}
		}
	}
	return out
}
