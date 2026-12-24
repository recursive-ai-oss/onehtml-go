package accessibility

import (
	"math"
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml"
)

func fmtFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// f32 narrows to single precision as Chrome stores range values, and widens
// back.
func f32(f float64) float64 { return float64(float32(f)) }

func parseFloat(s string) (float64, bool) {
	s = trimSpace(s)
	if s == "" {
		return 0, false
	}
	// HTML "rules for parsing floating-point number values" accept a subset of
	// what ParseFloat takes; reject the extras (hex, Inf, NaN, underscores).
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !('0' <= c && c <= '9' || c == '.' || c == '-' || c == '+' || c == 'e' || c == 'E') {
			return 0, false
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		return 0, false
	}
	return f, true
}

// passDetails fills name, description, value and properties of every node,
// then the set positions.
func (t *AXTree) passDetails() {
	for i := range t.nodes {
		t.detailsOf(i)
	}
	t.passSets(0, len(t.nodes))
	t.passGrid()
}

// detailsOf fills the name, description, value and properties of node i.
func (t *AXTree) detailsOf(i int) {
	t.poll()
	ax := &t.nodes[i]
	switch ax.kind {
	case kDocument:
		if title := t.documentTitle(); title != "" {
			ax.name = title
		}
	case kElement:
		n := t.doc.NodeAt(int(ax.dom))
		if !ax.ignored && !t.textFull {
			ax.nameSrc = t.computeName(n)
			ax.name = ax.nameSrc.text
			ax.desc = t.computeDescription(n, ax.nameSrc)
			t.hold(ax)
		}
		t.fillProps(ax, n)
	case kText:
		t.fillTextProps(ax)
	}
}

func (t *AXTree) documentTitle() string {
	for n := range t.doc.Nodes() {
		if n.Is("title") {
			return collapse(n.TextContent())
		}
	}
	return ""
}

// editableState gives "plaintext" or "richtext" inside an editing host (profile
// editable-inherited), or "".
func (t *AXTree) editableState(n onehtml.Node) string {
	if !n.IsElement() {
		return ""
	}
	if t.editMemo == nil {
		t.editMemo = make([]uint8, t.doc.Len())
	}
	// Walk up to the first element with an answer, then give every element on
	// the way the same one: without that, a deep page costs its depth per
	// element.
	var path []int
	state := uint8(1)
	for p := n; p.IsElement(); p = parentOf(p) {
		if m := t.editMemo[p.Index()]; m != 0 {
			state = m
			break
		}
		path = append(path, p.Index())
		decided := false
		if v, ok := p.Get("contenteditable"); ok {
			switch asciiLower(trimSpace(v)) {
			case "", "true":
				state, decided = 2, true
			case "plaintext-only":
				state, decided = 3, true
			case "false":
				state, decided = 1, true
			}
		}
		if decided || p.Is("input") || p.Is("textarea") {
			break
		}
	}
	for _, i := range path {
		t.editMemo[i] = state
	}
	switch state {
	case 2:
		return "richtext"
	case 3:
		return "plaintext"
	}
	return ""
}

func (t *AXTree) fillTextProps(ax *axNode) {
	n := t.doc.NodeAt(int(ax.dom))
	if e := t.editableState(parentOf(n)); e != "" {
		ax.props = append(ax.props, pStr("editable", e))
	}
}

// ariaBoolAttr reads a true/false attribute: set says it has one of those values.
func ariaBoolAttr(n onehtml.Node, name string) (val, set bool) {
	v, ok := n.Get(name)
	if !ok {
		return false, false
	}
	switch asciiLower(trimSpace(v)) {
	case "true":
		return true, true
	case "false":
		return false, true
	}
	return false, false
}

func ariaTri(n onehtml.Node, name string) (string, bool) {
	v, ok := n.Get(name)
	if !ok {
		return "", false
	}
	switch s := asciiLower(trimSpace(v)); s {
	case "true", "false", "mixed":
		return s, true
	}
	return "", false
}

func (t *AXTree) fillProps(ax *axNode, n onehtml.Node) {
	role := ax.role
	var ps []Property
	add := func(p Property) { ps = append(ps, p) }
	native := n.Namespace() == onehtml.HTML
	name := ""
	if native {
		name = n.Name()
	}
	typ := ""
	if name == "input" {
		typ = asciiLower(trimSpace(attrOr(n, "type")))
	}
	ignored := ax.ignored

	if !ignored {
		if t.focusableByMarkup(n) || (name == "option" && t.insideSelect(n) && !n.Has("disabled")) {
			add(pBool("focusable", true))
		}
	}
	// editable
	if ed := t.editableState(n); ed != "" && !t.insideDisabledField(n) {
		add(pStr("editable", ed))
	} else if t.isNativeTextField(n, typ) && t.isTextField(n, role) {
		add(pStr("editable", "plaintext"))
	}
	if ignored {
		ax.props = ps
		return
	}
	if t.isDisabledState(n, role) {
		add(pBool("disabled", true))
	}
	// invalid
	if inv := t.invalidState(n, role); inv != "" {
		add(pStr("invalid", inv))
	}
	if ks := t.keyshortcuts(n); ks != "" {
		add(pStr("keyshortcuts", ks))
	}
	if rd := attrOr(n, "aria-roledescription"); trimSpace(rd) != "" && role != "generic" && role != "none" && role != "" {
		add(pStr("roledescription", latin1Bytes(rd)))
	}
	// live regions
	if live, atomic, relevant, ok := t.liveRegion(n, role); ok {
		add(pStr("live", live))
		add(pBool("atomic", atomic))
		add(pStr("relevant", relevant))
	}
	if v, set := ariaBoolAttr(n, "aria-busy"); set && v {
		add(pBool("busy", true))
	}
	// autocomplete and popups
	if ac := t.autocompleteOf(n, role); ac != "" {
		add(pStr("autocomplete", ac))
	}
	if hp := t.hasPopupOf(n, role); hp != "" {
		add(pStr("hasPopup", hp))
	}
	// level
	if lvl, ok := t.levelOf(n, role); ok {
		add(pInt("level", lvl))
	}
	if multiselectableRole(role) {
		ms := n.Is("select") && n.Has("multiple")
		if v, set := ariaBoolAttr(n, "aria-multiselectable"); set && !n.Is("select") {
			ms = v
		}
		add(pBool("multiselectable", ms))
	}
	if or := t.orientationOf(n, role); or != "" {
		add(pStr("orientation", or))
	}
	if role == "textbox" || role == "searchbox" || role == "combobox" && name == "input" {
		ml := name == "textarea"
		if role == "textbox" {
			if v, set := ariaBoolAttr(n, "aria-multiline"); set && !native {
				ml = v
			}
			if !n.Is("input") && !n.Is("textarea") && isEditingHost(n) {
				ml = true
			}
			add(pBool("multiline", ml))
		}
	}
	if v, set := ariaBoolAttr(n, "aria-modal"); set && v && (role == "dialog" || role == "alertdialog") {
		add(pBool("modal", true))
	}
	if t.requiredExposed(n, role) {
		add(pBool("required", t.isRequired(n)))
	}
	if t.readonlyExposed(n, role) {
		add(pBool("readonly", t.isReadonly(n, role)))
	}
	// checked / pressed / expanded / selected
	if ck, ok := t.checkedState(n, role, typ); ok {
		add(pTri("checked", ck))
	}
	if role == "button" {
		if pr, ok := ariaTri(n, "aria-pressed"); ok {
			add(pTri("pressed", pr))
		}
	}
	if ex, ok := t.expandedState(n, role); ok {
		add(pBool("expanded", ex))
	}
	if sel, ok := t.selectedState(n, role); ok {
		add(pBool("selected", sel))
	}
	// ranges and values
	t.fillValue(ax, n, role, name, typ, &ps)
	ax.props = ps
	if !ignored {
		if u, ok := t.urlProperty(n); ok {
			ax.props = append(ax.props, pStr("url", u))
		}
	}
}

// latin1Bytes mimics Chrome handing aria-roledescription over as UTF-8 bytes
// read as Latin-1 (profile: roledescription-roles).
func latin1Bytes(s string) string {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return s
	}
	rs := make([]rune, len(s))
	for i := 0; i < len(s); i++ {
		rs[i] = rune(s[i])
	}
	return string(rs)
}

func multiselectableRole(r string) bool {
	switch r {
	case "listbox", "grid", "tablist", "tree", "treegrid":
		return true
	}
	return false
}

func (t *AXTree) insideSelect(n onehtml.Node) bool {
	return hasAncestor(n, "select", "datalist")
}

func (t *AXTree) insideDisabledField(n onehtml.Node) bool {
	return n.Is("input") || n.Is("textarea")
}

func (t *AXTree) isTextField(n onehtml.Node, role string) bool {
	switch role {
	case "textbox", "searchbox", "spinbutton":
		return true
	case "combobox":
		return n.Is("input")
	}
	return false
}

// isDisabledState follows profile disabled-inheritance.
func (t *AXTree) isDisabledState(n onehtml.Node, role string) bool {
	if v, set := ariaBoolAttr(n, "aria-disabled"); set {
		return v
	}
	if n.Namespace() == onehtml.HTML {
		switch n.Name() {
		case "fieldset", "optgroup":
			return false
		case "option":
			if n.Has("disabled") {
				return true
			}
			for p := parentOf(n); p.IsElement(); p = parentOf(p) {
				if (p.Is("select") || p.Is("optgroup")) && p.Has("disabled") {
					return true
				}
				if p.Is("select") {
					break
				}
			}
			return false
		}
		if t.isDisabledNative(n) {
			return true
		}
	}
	// Inheritance: only descendants that can take focus.
	if !(t.focusableByMarkup(n) || t.nativeControl(n)) {
		return false
	}
	for p := parentOf(n); p.IsElement(); p = parentOf(p) {
		if v, set := ariaBoolAttr(p, "aria-disabled"); set {
			return v
		}
		if (p.Is("button") || p.Is("select")) && p.Has("disabled") {
			return true
		}
	}
	return false
}

func (t *AXTree) nativeControl(n onehtml.Node) bool {
	switch n.Name() {
	case "button", "input", "select", "textarea":
		return n.Namespace() == onehtml.HTML
	}
	return false
}

func (t *AXTree) keyshortcuts(n onehtml.Node) string {
	if v := trimSpace(attrOr(n, "aria-keyshortcuts")); v != "" {
		return v
	}
	if v, ok := n.Get("accesskey"); ok {
		return "Alt+" + v
	}
	return ""
}

func (t *AXTree) liveRegion(n onehtml.Node, role string) (live string, atomic bool, relevant string, ok bool) {
	live = asciiLower(trimSpace(attrOr(n, "aria-live")))
	switch live {
	case "polite", "assertive", "off":
	default:
		live = ""
	}
	atomicDef := false
	switch role {
	case "alert":
		if live == "" {
			live = "assertive"
		}
		atomicDef = true
	case "status":
		if live == "" {
			live = "polite"
		}
		atomicDef = true
	case "log":
		if live == "" {
			live = "polite"
		}
	}
	if live == "" || live == "off" {
		return "", false, "", false
	}
	atomic = atomicDef
	if v, set := ariaBoolAttr(n, "aria-atomic"); set {
		atomic = v
	}
	relevant = "additions text"
	if r := trimSpace(attrOr(n, "aria-relevant")); r != "" {
		relevant = collapse(asciiLower(r))
	}
	return live, atomic, relevant, true
}

func (t *AXTree) autocompleteOf(n onehtml.Node, role string) string {
	if !(n.Is("input") || n.Is("textarea")) {
		return ""
	}
	if n.Is("input") && role == "combobox" && n.Has("list") {
		return "list"
	}
	switch v := asciiLower(trimSpace(attrOr(n, "aria-autocomplete"))); v {
	case "inline", "list", "both":
		if role == "textbox" || role == "searchbox" || role == "combobox" {
			return v
		}
	}
	return ""
}

func (t *AXTree) hasPopupOf(n onehtml.Node, role string) string {
	switch v := asciiLower(trimSpace(attrOr(n, "aria-haspopup"))); v {
	case "true", "menu":
		return "menu"
	case "listbox", "tree", "grid", "dialog":
		return v
	}
	if role == "combobox" {
		if n.Is("select") {
			return "menu"
		}
		return "listbox"
	}
	return ""
}

func (t *AXTree) levelOf(n onehtml.Node, role string) (int, bool) {
	if v, ok := n.Get("aria-level"); ok {
		if k, ok := parseInt(v); ok && k >= 1 {
			if role == "heading" || role == "listitem" || role == "treeitem" || role == "row" || role == "comment" {
				return k, true
			}
		}
	}
	switch role {
	case "heading":
		if n.Namespace() == onehtml.HTML && len(n.Name()) == 2 && n.Name()[0] == 'h' && n.Name()[1] >= '1' && n.Name()[1] <= '6' {
			return int(n.Name()[1] - '0'), true
		}
		return 2, true
	case "listitem":
		d := t.enclosing(n, 0, func(p onehtml.Node) bool { return t.roles[p.Index()].role == "list" && !p.Is("dl") })
		if d == 0 {
			d = 1
		}
		return d, true
	case "treeitem":
		return 1 + t.enclosing(n, 1, func(p onehtml.Node) bool { return t.roles[p.Index()].role == "group" }), true
	}
	return 0, false
}

func (t *AXTree) orientationOf(n onehtml.Node, role string) string {
	def := ""
	switch role {
	case "scrollbar", "listbox", "menu", "tree", "treegrid":
		def = "vertical"
	case "separator", "slider", "tablist", "toolbar", "menubar":
		def = "horizontal"
	default:
		return ""
	}
	if n.Is("select") && role == "listbox" {
		return "vertical"
	}
	switch v := asciiLower(trimSpace(attrOr(n, "aria-orientation"))); v {
	case "horizontal", "vertical":
		return v
	}
	return def
}

func (t *AXTree) isRequired(n onehtml.Node) bool {
	if n.Namespace() == onehtml.HTML && n.Has("required") && t.nativeControl(n) {
		return true
	}
	v, _ := ariaBoolAttr(n, "aria-required")
	return v
}

func (t *AXTree) requiredExposed(n onehtml.Node, role string) bool {
	if !requiredRoles[role] {
		return false
	}
	switch role {
	case "searchbox", "checkbox", "radio", "switch":
		return false
	}
	if n.Is("select") && role == "combobox" {
		return false
	}
	if n.Is("input") {
		switch asciiLower(trimSpace(attrOr(n, "type"))) {
		case "date", "color":
			return false
		}
	}
	return true
}

func (t *AXTree) isReadonly(n onehtml.Node, role string) bool {
	if t.isDisabledNative(n) {
		return false
	}
	if n.Namespace() == onehtml.HTML && (n.Is("input") || n.Is("textarea")) && n.Has("readonly") {
		return true
	}
	v, _ := ariaBoolAttr(n, "aria-readonly")
	return v
}

func (t *AXTree) readonlyExposed(n onehtml.Node, role string) bool {
	switch role {
	case "textbox":
		if t.isDisabledState(n, role) {
			return false
		}
		if n.Is("input") {
			switch asciiLower(trimSpace(attrOr(n, "type"))) {
			case "", "text", "tel", "url", "email", "password":
			default:
				return false
			}
		}
		return !t.isDisabledNative(n)
	case "grid", "treegrid", "gridcell", "columnheader", "rowheader":
		return true
	}
	return false
}

// checkedState follows HTML-AAM and ARIA: native checkbox and radio inputs read
// the checked attribute; ARIA roles read aria-checked.
func (t *AXTree) checkedState(n onehtml.Node, role, typ string) (string, bool) {
	if !checkedRoles[role] {
		return "", false
	}
	if n.Is("input") && (typ == "checkbox" || typ == "radio") {
		if n.Has("checked") {
			return "true", true
		}
		return "false", true
	}
	if v, ok := ariaTri(n, "aria-checked"); ok {
		return v, true
	}
	switch role {
	case "checkbox", "radio", "switch", "menuitemcheckbox", "menuitemradio":
		return "false", true
	}
	return "", false
}

func (t *AXTree) expandedState(n onehtml.Node, role string) (bool, bool) {
	// A popover invoker states whether its popover shows, whatever aria-expanded
	// says (HTML 4.8.4.3 and 4.11.1: the invoker controls the popover).
	if tg, ok := t.popoverInvokerTarget(n); ok {
		return t.popoverShowing(tg), true
	}
	if v, set := ariaBoolAttr(n, "aria-expanded"); set {
		return v, true
	}
	if n.Is("select") && role == "combobox" {
		return false, true
	}
	if t.chromeRoleOf(n) == "DisclosureTriangle" {
		return parentOf(n).Has("open"), true
	}
	return false, false
}

func (t *AXTree) selectedState(n onehtml.Node, role string) (bool, bool) {
	switch role {
	case "option":
		if n.Is("option") {
			if v, set := ariaBoolAttr(n, "aria-selected"); set {
				return v, true
			}
			if t.isDisabledState(n, role) {
				return false, false
			}
			sel := t.enclosingSelect(n)
			if sel.Valid() {
				for _, o := range t.selectedOptions(sel) {
					if o.Index() == n.Index() {
						return true, true
					}
				}
			}
			return false, true
		}
		fallthrough
	case "tab", "treeitem":
		if v, set := ariaBoolAttr(n, "aria-selected"); set {
			return v, true
		}
		if t.containerHasSelected(n) {
			return false, false
		}
		return false, true
	case "gridcell", "row", "columnheader", "rowheader":
		if v, set := ariaBoolAttr(n, "aria-selected"); set {
			if role == "row" && !v {
				return false, false
			}
			return v, true
		}
	}
	return false, false
}

func (t *AXTree) enclosingSelect(n onehtml.Node) onehtml.Node {
	for p := parentOf(n); p.IsElement(); p = parentOf(p) {
		if p.Is("select") {
			return p
		}
		if !p.Is("optgroup") {
			break
		}
	}
	return onehtml.Node{}
}

// containerHasSelected reports whether any item of the same list box, tab list
// or tree carries an aria-selected attribute (profile: selected-states).
func (t *AXTree) containerHasSelected(n onehtml.Node) bool {
	var cont onehtml.Node
	for p := parentOf(n); p.IsElement(); p = parentOf(p) {
		switch t.roles[p.Index()].role {
		case "listbox", "tablist", "tree", "treegrid":
			cont = p
		}
		if cont.Valid() {
			break
		}
	}
	if !cont.Valid() {
		return false
	}
	if t.selMemo == nil {
		t.selMemo = map[int32]bool{}
	}
	key := int32(cont.Index())
	if v, ok := t.selMemo[key]; ok {
		return v
	}
	res := false
	for d := range cont.Descendants() {
		if d.IsElement() && d.Has("aria-selected") {
			switch t.roles[d.Index()].role {
			case "option", "tab", "treeitem":
				res = true
			}
		}
		if res {
			break
		}
	}
	t.selMemo[key] = res
	return res
}

// invalidState: ARIA's aria-invalid, plus the native form constraints that
// Chrome reports (profile: constraint-invalid).
func (t *AXTree) invalidState(n onehtml.Node, role string) string {
	if v := asciiLower(trimSpace(attrOr(n, "aria-invalid"))); v != "" {
		switch v {
		case "false":
			return ""
		case "grammar":
			return "grammar"
		}
		return "true"
	}
	if n.Namespace() != onehtml.HTML || t.isDisabledNative(n) || n.Has("readonly") {
		return ""
	}
	switch n.Name() {
	case "input":
		if t.inputInvalid(n) {
			return "true"
		}
	case "select":
		if n.Has("required") {
			sel := t.selectedOptions(n)
			if n.Has("multiple") || t.selectSize(n) > 1 {
				if len(sel) == 0 {
					return "true"
				}
			} else {
				var first onehtml.Node
				for d := range n.Descendants() {
					if d.Is("option") {
						first = d
						break
					}
				}
				if len(sel) == 0 || (first.Valid() && len(sel) > 0 && sel[0].Index() == first.Index() && attrOr(first, "value") == "" && first.Has("value")) {
					return "true"
				}
			}
		}
	}
	return ""
}

func (t *AXTree) selectSize(n onehtml.Node) int {
	if v, ok := n.Get("size"); ok {
		if k, ok := parseInt(v); ok && k > 0 {
			return k
		}
	}
	return 1
}

func (t *AXTree) inputInvalid(n onehtml.Node) bool {
	ty := asciiLower(trimSpace(attrOr(n, "type")))
	v := attrOr(n, "value")
	required := n.Has("required")
	switch ty {
	case "checkbox":
		return required && !n.Has("checked")
	case "radio":
		// HTML 4.10.5.1.15: a radio button is missing its value when any
		// button of its group is required and none is checked.
		if t.radioSet == nil {
			t.radioSet, t.radioReq = map[radioKey]bool{}, map[radioKey]bool{}
			for d := range t.doc.Nodes() {
				if d.Is("input") && asciiLower(trimSpace(attrOr(d, "type"))) == "radio" {
					k := radioKey{nearestFormIdx(d), attrOr(d, "name")}
					if d.Has("checked") {
						t.radioSet[k] = true
					}
					if d.Has("required") {
						t.radioReq[k] = true
					}
				}
			}
		}
		k := radioKey{nearestFormIdx(n), attrOr(n, "name")}
		return t.radioReq[k] && !t.radioSet[k]
	case "file":
		return required
	case "date", "time", "month", "week", "datetime-local":
		if required && v == "" {
			return true
		}
		if v != "" {
			if mn := attrOr(n, "min"); mn != "" && v < mn {
				return true
			}
			if mx := attrOr(n, "max"); mx != "" && v > mx {
				return true
			}
		}
	case "email":
		if v == "" {
			return false
		}
		if n.Has("multiple") {
			for _, part := range strings.Split(v, ",") {
				if !validEmail(trimSpace(part)) {
					return true
				}
			}
		} else if !validEmail(trimSpace(v)) {
			return true
		}
	case "url":
		if v != "" && !validURL(trimSpace(v)) {
			return true
		}
	case "number":
		if f, ok := parseFloat(v); ok {
			mn, hasMin := parseFloat(attrOr(n, "min"))
			mx, hasMax := parseFloat(attrOr(n, "max"))
			if hasMin && f < mn || hasMax && f > mx {
				return true
			}
			step := 1.0
			anyStep := false
			if sv, ok := n.Get("step"); ok {
				if asciiLower(trimSpace(sv)) == "any" {
					anyStep = true
				} else if sf, ok := parseFloat(sv); ok && sf > 0 {
					step = sf
				}
			}
			if hasMin && !anyStep {
				q := (f - mn) / step
				if math.Abs(q-math.Round(q)) > 1e-9 {
					return true
				}
			}
		}
	}
	switch ty {
	case "", "text", "search", "tel", "url", "email", "password":
		if p, ok := n.Get("pattern"); ok && v != "" && !patternMatches(p, v) {
			return true
		}
	}
	return false
}

func validURL(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ':' {
			return i > 0 && i < len(s)-1
		}
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || i > 0 && ('0' <= c && c <= '9' || c == '+' || c == '-' || c == '.')) {
			return false
		}
	}
	return false
}

func validEmail(v string) bool {
	at := strings.IndexByte(v, '@')
	return at > 0 && at < len(v)-1 && !strings.ContainsAny(v, " \t") && strings.Count(v, "@") == 1
}

// isNativeTextField reports whether the element is an input whose type is a
// text field, or a textarea.
func (t *AXTree) isNativeTextField(n onehtml.Node, typ string) bool {
	if n.Is("textarea") {
		return true
	}
	if !n.Is("input") {
		return false
	}
	switch typ {
	case "", "text", "search", "tel", "url", "email", "password", "number":
		return true
	}
	return false
}
