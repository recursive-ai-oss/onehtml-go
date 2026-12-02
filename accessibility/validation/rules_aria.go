package validation

import (
	"strings"

	"recursiveai.org/go/onehtml"
)

func init() {
	register(spec{id: "aria-valid-attr", act: "5f99a7", axe: true, crit: "4.1.2", impact: Critical, tags: "cat.aria",
		desc: "Every aria- attribute names a state or property WAI-ARIA defines.", help: "Remove or correct the misspelled aria- attribute.",
		fixText: "remove the attribute"}, ruleAriaValidAttr)
	register(spec{id: "aria-roles", act: "674b10", axe: true, crit: "4.1.2", impact: Critical, tags: "cat.aria",
		desc: "A role attribute holds at least one valid, non-abstract role.", help: "Use a role WAI-ARIA defines.",
		noFix: "the intended role of a misspelled token is unknown"}, ruleAriaRoles)
	register(spec{id: "aria-valid-attr-value", act: "6a7281", axe: true, crit: "4.1.2", impact: Critical, tags: "cat.aria",
		desc: "Every aria- attribute has a value of its type, and required references name elements that exist.",
		help: "Give the attribute a value its type allows.", noFix: "the correct value depends on what the author meant"}, ruleAriaValidValue)
	register(spec{id: "aria-allowed-attr", act: "5c01ea", axe: true, crit: "4.1.2", impact: Critical, tags: "cat.aria",
		desc: "Every aria- attribute is supported by the element's role.", help: "Remove the attribute or use a role that supports it.",
		noFix: "an unsupported attribute may mean the role is wrong, not the attribute"}, ruleAriaAllowed)
	register(spec{id: "aria-prohibited-attr", act: "5c01ea", axe: true, crit: "4.1.2", impact: Serious, tags: "cat.aria",
		desc:  "No aria- attribute is one that the element's role prohibits, such as aria-label on a generic element.",
		help:  "Remove the attribute, move it to an element with a role that is named, or give the element a role.",
		noFix: "the attribute may be meant for another element or role"}, ruleAriaProhibited)
	register(spec{id: "aria-global-prohibited", act: "kb1m8s", crit: "1.3.1", impact: Serious, tags: "cat.aria",
		desc:  "No global aria- state or property is one that the element's semantic role prohibits.",
		help:  "Remove the attribute, or give the element a role that allows it.",
		noFix: "the attribute may be meant for another element or role"}, ruleAriaGlobalProhibited)
	register(spec{id: "aria-conditional-attr", axe: true, crit: "4.1.2", impact: Serious, tags: "cat.aria",
		desc: "aria-checked on a native checkbox agrees with its checked state.", help: "Remove aria-checked, or make it match the checked attribute.",
		fixText: "remove aria-checked"}, ruleAriaConditional)
	register(spec{id: "aria-required-attr", act: "4e8ab6", axe: true, crit: "4.1.2", impact: Critical, tags: "cat.aria",
		desc: "An element with an explicit role sets every state and property the role requires.", help: "Add the required aria- attributes.",
		noFix: "the value is the page's own data"}, ruleAriaRequired)
	register(spec{id: "aria-deprecated-role", axe: true, crit: "4.1.2", impact: Minor, tags: "cat.aria",
		desc: "No element uses a deprecated role.", help: "Use the role that replaced it.", fixText: "replace the role directory with list",
		noFix: "the replacement of a deprecated DPUB role is a choice"}, ruleAriaDeprecated)
	register(spec{id: "aria-hidden-body", axe: true, crit: "1.3.1 4.1.2", impact: Critical, tags: "cat.aria",
		desc: "The body element is not aria-hidden.", help: "Remove aria-hidden from the body.", fixText: "remove aria-hidden"}, ruleAriaHiddenBody)
	register(spec{id: "aria-hidden-focus", act: "6cfa84", axe: true, crit: "4.1.2", impact: Serious, tags: "cat.name-role-value",
		desc: "Content hidden from assistive technology with aria-hidden has no focusable element.", help: "Make the content unfocusable, or do not hide it.",
		noFix: "hiding, making unfocusable and showing are different outcomes"}, ruleAriaHiddenFocus)
}

// ariaCandidate reports whether the element takes part in the ARIA attribute
// rules: an HTML or SVG element.
func ariaCandidate(n onehtml.Node) bool {
	return n.Namespace() == onehtml.HTML || n.Namespace() == onehtml.SVG
}

// ariaAttrs lists the element's attributes whose names start with "aria-".
func ariaAttrs(n onehtml.Node) []onehtml.Attr {
	var out []onehtml.Attr
	for a := range n.Attrs() {
		if hasPrefixFold(a.Name(), "aria-") {
			out = append(out, a)
		}
	}
	return out
}

func ruleAriaValidAttr(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) {
			continue
		}
		attrs := ariaAttrs(n)
		if len(attrs) == 0 {
			continue
		}
		var fs []Finding
		var bad []string
		for _, a := range attrs {
			if _, ok := attrDefs[lower(a.Name())]; !ok {
				fs = append(fs, Finding{Attribute: a.Name(), Value: a.Value(), Message: "not defined in WAI-ARIA"})
				bad = append(bad, a.Name())
			}
		}
		if len(fs) == 0 {
			r.Passed(n, "Every aria- attribute is defined.")
			continue
		}
		res := r.Failed(n, "The element has an aria- attribute that WAI-ARIA does not define.", fs...)
		for _, name := range bad {
			res.Suggest("Remove the undefined attribute "+name+".", onehtml.RemoveAttribute(n, name))
		}
	}
}

func ruleAriaRoles(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) {
			continue
		}
		v, ok := n.Get("role")
		if !ok || trim(v) == "" || !p.Exposed(n) {
			continue
		}
		valid := false
		for _, t := range fields(v) {
			valid = valid || validRole(t)
		}
		if valid {
			r.Passed(n, "The role attribute holds a valid role.")
		} else {
			r.Failed(n, "The role attribute holds no valid role.", Finding{Attribute: "role", Value: v})
		}
	}
}

func isInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	i := 0
	if s[0] == '-' || s[0] == '+' {
		i = 1
	}
	if i >= len(s) {
		return 0, false
	}
	for j := i; j < len(s); j++ {
		if !isDigit(s[j]) {
			return 0, false
		}
	}
	v, _ := parseInt(s)
	return v, true
}

// isNumber accepts the CSS/HTML decimal number syntax with an optional
// exponent: nothing but the number may be in the string.
func isNumber(s string) bool {
	i := 0
	if i < len(s) && (s[i] == '-' || s[i] == '+') {
		i++
	}
	d := 0
	for i < len(s) && isDigit(s[i]) {
		i++
		d++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && isDigit(s[i]) {
			i++
			d++
		}
	}
	if d == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '-' || s[i] == '+') {
			i++
		}
		e := 0
		for i < len(s) && isDigit(s[i]) {
			i++
			e++
		}
		if e == 0 {
			return false
		}
	}
	return i == len(s)
}

// attrValueProblem checks a value against the attribute's type and returns a
// sentence about the problem, or "".
func attrValueProblem(name string, d *attrDef, v string) string {
	t := trim(v)
	switch d.kind {
	case kBool, kBoolU, kTri, kToken:
		lv := lower(t)
		allowed := d.values
		switch d.kind {
		case kBool:
			allowed = []string{"true", "false"}
		case kBoolU:
			allowed = []string{"true", "false", "undefined"}
		case kTri:
			allowed = []string{"true", "false", "mixed", "undefined"}
		}
		for _, a := range allowed {
			if a == lv {
				return ""
			}
		}
		return "not one of " + strings.Join(allowed, ", ")
	case kTokens:
		toks := fields(lower(t))
		if len(toks) == 0 {
			return "no value"
		}
		for _, tok := range toks {
			ok := false
			for _, a := range d.values {
				ok = ok || a == tok
			}
			if !ok {
				return tok + " is not one of " + strings.Join(d.values, ", ")
			}
		}
	case kInt:
		n, ok := isInt(t)
		if !ok {
			return "not an integer"
		}
		min := 0
		switch name {
		case "aria-colcount", "aria-rowcount", "aria-setsize":
			min = -1
		case "aria-colindex", "aria-rowindex", "aria-posinset", "aria-level", "aria-colspan":
			min = 1
		}
		if n < min {
			return "below the minimum of " + itoa(min)
		}
	case kNum:
		if !isNumber(t) {
			return "not a number"
		}
	case kID:
		if len(fields(t)) != 1 {
			return "not a single ID reference"
		}
	case kIDs:
		if len(fields(t)) == 0 {
			return "no ID reference"
		}
	}
	return ""
}

func itoa(n int) string {
	if n < 0 {
		return "-" + itoa(-n)
	}
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

func ruleAriaValidValue(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) {
			continue
		}
		role := roleOf(n)
		var req map[string]bool
		if d := roles[role]; d != nil {
			req = map[string]bool{}
			for _, a := range d.required {
				req[a] = true
			}
		}
		judged, emptyOnly := false, false
		var fs, review []Finding
		for _, a := range ariaAttrs(n) {
			name := lower(a.Name())
			d, ok := attrDefs[name]
			if !ok {
				continue
			}
			if trim(a.Value()) == "" {
				emptyOnly = true
				continue
			}
			judged = true
			if msg := attrValueProblem(name, d, a.Value()); msg != "" {
				fs = append(fs, Finding{Attribute: a.Name(), Value: a.Value(), Message: msg})
				continue
			}
			if d.kind != kID && d.kind != kIDs {
				continue
			}
			found := false
			for _, id := range fields(a.Value()) {
				if len(p.ByID(id)) > 0 {
					found = true
				}
			}
			if found {
				continue
			}
			f := Finding{Attribute: a.Name(), Value: a.Value(), Message: "names no element in the page"}
			switch {
			case name == "aria-controls" && eqFold(trim(attrOr(n, "aria-expanded")), "false") && !req[name]:
				// A collapsed widget may not have its controlled element yet.
			case name == "aria-controls" && !req[name] && hasPopup(n):
				review = append(review, f)
			case req[name] || name == "aria-controls" || name == "aria-owns" || name == "aria-flowto" ||
				name == "aria-activedescendant" || name == "aria-details":
				fs = append(fs, f)
			case name == "aria-labelledby" || name == "aria-describedby":
				// The name or description may come from elsewhere; a person decides.
				review = append(review, f)
			case name == "aria-errormessage" && eqFold(trim(attrOr(n, "aria-invalid")), "true"):
				review = append(review, f)
			}
		}
		switch {
		case len(fs) > 0:
			r.Failed(n, "An aria- attribute has an invalid value.", fs...)
		case len(review) > 0:
			r.CantTell(n, "An aria- attribute refers to an id that does not exist; the element may be named some other way.").Findings = review
		case judged:
			r.Passed(n, "Every aria- attribute has a valid value.")
		case emptyOnly:
			// axe judges empty values; the ACT rule does not apply to them.
			r.Passed(n, "The aria- attributes are empty.").InAspect("axe")
		}
	}
}

// effectiveRole is the role an element has for attribute support: the explicit
// role, except that a presentational role is dropped on a focusable element or
// one with a global ARIA attribute (WAI-ARIA 1.2 presentational role conflict
// resolution), when the native role applies instead.
func effectiveRole(p *Page, n onehtml.Node) string {
	r := explicitRole(n)
	if r == "none" || r == "presentation" {
		if p.Focusable(n) || hasGlobalAria(n) {
			return nativeRole(n)
		}
		return r
	}
	if r != "" {
		return r
	}
	return nativeRole(n)
}

func hasGlobalAria(n onehtml.Node) bool {
	for _, a := range ariaAttrs(n) {
		if globalAttr(lower(a.Name())) {
			return true
		}
	}
	return false
}

func controlAllows(n onehtml.Node, attr string) bool {
	switch n.Name() {
	case "input", "select", "textarea":
		return attr == "aria-required"
	}
	return false
}

func ruleAriaAllowed(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) || !p.Rendered(n) {
			continue
		}
		role := effectiveRole(p, n)
		def := roles[role]
		judged := false
		var fs []Finding
		for _, a := range ariaAttrs(n) {
			name := lower(a.Name())
			if _, ok := attrDefs[name]; !ok {
				continue
			}
			judged = true
			if globalAttr(name) || (def != nil && def.supported[name]) || controlAllows(n, name) {
				continue
			}
			fs = append(fs, Finding{Attribute: a.Name(), Value: a.Value(), Message: "not supported by the role " + roleName(role)})
		}
		switch {
		case !judged:
		case len(fs) > 0:
			r.Failed(n, "An aria- attribute is not supported by the element's role.", fs...)
		default:
			r.Passed(n, "Every aria- attribute is supported by the element's role.")
		}
	}
}

func roleName(r string) string {
	if r == "" {
		return "(none)"
	}
	return r
}

func ruleAriaProhibited(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) || !p.Rendered(n) {
			continue
		}
		role := effectiveRole(p, n)
		judged := false
		var fs []Finding
		for _, a := range ariaAttrs(n) {
			name := lower(a.Name())
			if _, ok := attrDefs[name]; !ok || trim(a.Value()) == "" {
				continue
			}
			judged = true
			if nameProhibited[role] && (name == "aria-label" || name == "aria-labelledby") {
				fs = append(fs, Finding{Attribute: a.Name(), Value: a.Value(), Message: "the role " + role + " does not allow naming"})
			}
		}
		switch {
		case !judged:
		case len(fs) > 0:
			r.Failed(n, "An aria- attribute is prohibited on the element's role.", fs...)
		default:
			r.Passed(n, "No aria- attribute is prohibited.")
		}
	}
}

// semanticRole is the role ACT's "semantic role" names: the explicit role, or
// the implicit one when the element is marked decorative (role none or
// presentation) yet focusable, which presentational conflict resolution
// overrides. An element that only carries a global ARIA attribute keeps the
// decorative role here: the rule is about what the author declared.
func semanticRole(p *Page, n onehtml.Node) string {
	r := explicitRole(n)
	if (r == "none" || r == "presentation") && p.Focusable(n) {
		return nativeRole(n)
	}
	if r != "" {
		return r
	}
	return nativeRole(n)
}

// ruleAriaGlobalProhibited is ACT rule kb1m8s: a global state or property on an
// element in the accessibility tree is not one the element's semantic role
// prohibits (WAI-ARIA 1.2, 5.2.5). The prohibited sets come from the generated
// taxonomy. A role that is none or presentation also cannot carry a role
// description: there is no role to describe.
func ruleAriaGlobalProhibited(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) || !p.Exposed(n) {
			continue
		}
		role := semanticRole(p, n)
		decorative := role == "none" || role == "presentation"
		judged := false
		var fs []Finding
		for _, a := range ariaAttrs(n) {
			name := lower(a.Name())
			d, ok := attrDefs[name]
			if !ok || !d.global || trim(a.Value()) == "" {
				continue
			}
			judged = true
			if prohibited[role][name] || (decorative && (name == "aria-roledescription" || name == "aria-brailleroledescription")) {
				fs = append(fs, Finding{Attribute: a.Name(), Value: a.Value(), Message: "the role " + role + " prohibits this attribute"})
			}
		}
		switch {
		case !judged:
		case len(fs) > 0:
			r.Failed(n, "A global aria- attribute is prohibited on the element's role.", fs...)
		default:
			r.Passed(n, "No global aria- attribute is prohibited on the element's role.")
		}
	}
}

func ruleAriaConditional(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("input") || inputType(n) != "checkbox" {
			continue
		}
		v, ok := n.Get("aria-checked")
		if !ok || trim(v) == "" || explicitRole(n) != "" {
			continue
		}
		switch lower(trim(v)) {
		case "mixed":
			r.CantTell(n, "aria-checked is mixed; the indeterminate state is set by script, which is not visible here.")
		case "true", "false":
			if (lower(trim(v)) == "true") == n.Has("checked") {
				r.Passed(n, "aria-checked agrees with the checked attribute.")
			} else {
				r.Failed(n, "aria-checked disagrees with the checked attribute.", Finding{Attribute: "aria-checked", Value: v}).
					Suggest("Remove aria-checked; the native state is the one assistive technology reports.", onehtml.RemoveAttribute(n, "aria-checked"))
			}
		}
	}
}

// nativeSupplies reports whether the native element already provides the
// state or property a role requires (HTML-AAM).
func nativeSupplies(n onehtml.Node, attr string) bool {
	switch n.Name() {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return attr == "aria-level"
	case "input":
		switch inputType(n) {
		case "checkbox", "radio":
			return attr == "aria-checked"
		case "range":
			return attr == "aria-valuenow"
		}
	case "option":
		return attr == "aria-selected"
	case "progress", "meter":
		return attr == "aria-valuenow"
	}
	return false
}

func ruleAriaRequired(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) {
			continue
		}
		role := explicitRole(n)
		if role == "" || role == nativeRole(n) || !p.Exposed(n) {
			continue
		}
		def := roles[role]
		if def == nil {
			continue
		}
		req := def.required
		if role == "separator" && !p.Focusable(n) {
			req = nil
		}
		if role == "separator" && p.Focusable(n) {
			req = []string{"aria-valuenow"}
		}
		var fs []Finding
		for _, a := range req {
			if nativeSupplies(n, a) {
				continue
			}
			if role == "combobox" && a == "aria-controls" && lower(trim(attrOr(n, "aria-expanded"))) != "true" {
				continue
			}
			if v, ok := n.Get(a); !ok || trim(v) == "" {
				fs = append(fs, Finding{Attribute: a, Message: "required by the role " + role})
			}
		}
		if len(fs) > 0 {
			r.Failed(n, "The element lacks attributes its role requires.", fs...)
		} else {
			r.Passed(n, "The element has the attributes its role requires.")
		}
	}
}

func ruleAriaDeprecated(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		role := explicitRole(n)
		if role == "" || !ariaCandidate(n) {
			continue
		}
		switch role {
		case "directory":
			res := r.Failed(n, "The role directory is deprecated; WAI-ARIA 1.2 names list as its replacement.", Finding{Attribute: "role", Value: attrOr(n, "role")})
			if fl := fields(attrOr(n, "role")); len(fl) == 1 {
				res.Suggest("Replace the role directory with list.", onehtml.SetAttribute(n, "role", "list"))
			}
		case "doc-biblioentry", "doc-endnote":
			r.Failed(n, "The role "+role+" is deprecated.", Finding{Attribute: "role", Value: attrOr(n, "role")})
		default:
			r.Passed(n, "The role is not deprecated.")
		}
	}
}

func ruleAriaHiddenBody(p *Page, r *Reporter) {
	b := p.Doc.Body()
	if !b.Valid() || !b.Is("body") {
		return
	}
	if v, ok := b.Get("aria-hidden"); ok && eqFold(trim(v), "true") {
		r.Failed(b, "The body element is aria-hidden.", Finding{Attribute: "aria-hidden", Value: v}).
			Suggest("Remove aria-hidden from the body.", onehtml.RemoveAttribute(b, "aria-hidden"))
		return
	}
	r.Passed(b, "The body is not aria-hidden.")
}

func ruleAriaHiddenFocus(p *Page, r *Reporter) {
	// One reverse pass over the elements finds, for each, the first element at
	// or below it that is in the sequential focus order, so nested hidden
	// containers cost nothing extra.
	list := p.ElementList()
	first := make([]onehtml.Node, p.Doc.Len()+1)
	for i := len(list) - 1; i >= 0; i-- {
		e := list[i]
		idx := e.Index()
		if idx < 0 || idx >= len(first) {
			continue
		}
		if p.TabStop(e) {
			first[idx] = e
		}
		if f := first[idx]; f.Valid() {
			if par := e.Parent(); par.IsElement() && par.Index() < len(first) {
				first[par.Index()] = f
			}
		}
	}
	for _, n := range list {
		v, ok := n.Get("aria-hidden")
		if !ok || !eqFold(trim(v), "true") {
			continue
		}
		if bad := first[n.Index()]; bad.Valid() {
			r.Failed(n, "Content hidden with aria-hidden can take focus.", Finding{Attribute: "aria-hidden", Value: v, Message: "focusable: <" + bad.Name() + ">"})
		} else {
			r.Passed(n, "Nothing inside the hidden content can take focus.")
		}
	}
}

// hasPopup reports a non-false aria-haspopup, whose popup may be created on demand.
func hasPopup(n onehtml.Node) bool {
	v, ok := n.Get("aria-haspopup")
	v = lower(trim(v))
	return ok && v != "" && v != "false"
}
