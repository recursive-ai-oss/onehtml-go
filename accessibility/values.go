package accessibility

import (
	"regexp"
	"strings"

	"recursiveai.org/go/onehtml"
)

var patternCache = map[string]*regexp.Regexp{}

// patternMatches tests the pattern attribute against the whole value. The
// pattern is a JavaScript regular expression; the RE2 subset covers what pages
// use, and a pattern RE2 cannot read counts as matching.
func patternMatches(p, v string) bool {
	if len(p) > 1000 {
		return true
	}
	re, ok := patternCache[p]
	if !ok {
		var err error
		re, err = regexp.Compile("^(?:" + p + ")$")
		if err != nil {
			re = nil
		}
		if len(patternCache) < 256 {
			patternCache[p] = re
		}
	}
	return re == nil || re.MatchString(v)
}

// fillValue adds the value, and the range properties, of the widget roles.
func (t *AXTree) fillValue(ax *axNode, n onehtml.Node, role, name, typ string, ps *[]Property) {
	setVal := func(s string) { ax.value, ax.hasVal = s, true }
	switch role {
	case "textbox", "searchbox":
		switch {
		case name == "input":
			setVal(t.inputValue(n))
		case name == "textarea":
			setVal(strings.ReplaceAll(t.textareaValue(n), "\r", ""))
		default:
			nc := t.newNameCtx(n)
			setVal(collapse(nc.plainContents(n)))
		}
	case "combobox":
		switch {
		case name == "select":
			var parts []string
			for _, o := range t.selectedOptions(n) {
				parts = append(parts, t.optionText(o))
			}
			if len(parts) > 0 {
				setVal(t.transformText(n, strings.Join(parts, " ")))
			}
		case name == "input":
			setVal(t.inputValue(n))
		default:
			nc := t.newNameCtx(n)
			if s := collapse(nc.plainContents(n)); s != "" {
				setVal(s)
			}
		}
	}
	if name == "input" && typ == "file" {
		setVal("No file chosen")
	}
	if !ax.hasVal && isEditingHost(n) && role != "textbox" && role != "searchbox" && role != "combobox" {
		if !t.hasBlockChild(n) {
			setVal(n.TextContent())
		}
	}
	switch t.chromeRoleOf(n) {
	case "Date", "DateTime", "InputTime":
		setVal(attrOr(n, "value"))
	case "ColorWell":
		v := asciiLower(attrOr(n, "value"))
		if v == "" {
			v = "#000000"
		}
		setVal(v)
	}
	// Ranges.
	isRange := false
	switch role {
	case "slider", "spinbutton", "progressbar", "meter", "scrollbar":
		isRange = true
	case "separator":
		isRange = t.focusableByMarkup(n)
	}
	if !isRange {
		return
	}
	var min, max, now float64
	hasNow := false
	valuetext := ""
	switch {
	case name == "input" && typ == "range":
		min, max = 0, 100
		if f, ok := parseFloat(attrOr(n, "min")); ok {
			min = f
		}
		if f, ok := parseFloat(attrOr(n, "max")); ok {
			max = f
		}
		if max < min {
			max = min
		}
		now = min + (max-min)/2
		if raw, ok := n.Get("value"); ok {
			if f, ok := parseFloat(raw); ok {
				now = f
				valuetext = raw
			}
		}
		now = clamp(now, min, max)
		hasNow = true
		if valuetext == "" {
			valuetext = fmtFloat(f32(now))
		}
	case name == "input" && typ == "number":
		if f, ok := parseFloat(attrOr(n, "min")); ok {
			min = f
		}
		if f, ok := parseFloat(attrOr(n, "max")); ok {
			max = f
		}
		if raw, ok := n.Get("value"); ok {
			if f, ok := parseFloat(raw); ok {
				now, hasNow = f, true
				valuetext = raw
			}
		}
	case name == "meter":
		min, max = 0, 1
		if f, ok := parseFloat(attrOr(n, "min")); ok {
			min = f
		}
		if f, ok := parseFloat(attrOr(n, "max")); ok {
			max = f
		}
		if max < min {
			max = min
		}
		if f, ok := parseFloat(attrOr(n, "value")); ok {
			now = f
		}
		now, hasNow = clamp(now, min, max), true
	case name == "progress":
		min, max = 0, 1
		if f, ok := parseFloat(attrOr(n, "max")); ok && f > 0 {
			max = f
		}
		if f, ok := parseFloat(attrOr(n, "value")); ok && f >= 0 {
			now = clamp(f, 0, max)
			hasNow = true
		}
	default:
		min, max = 0, 100
		if role == "spinbutton" {
			max = 0
		}
		if f, ok := parseFloat(attrOr(n, "aria-valuemin")); ok {
			min = f
		}
		if f, ok := parseFloat(attrOr(n, "aria-valuemax")); ok {
			max = f
		}
		if f, ok := parseFloat(attrOr(n, "aria-valuenow")); ok {
			now, hasNow = f, true
		} else if role == "slider" || role == "scrollbar" || role == "separator" {
			now, hasNow = (min+max)/2, true
		} else if role == "spinbutton" {
			hasNow = true
		}
		if name == "input" {
			if raw, ok := n.Get("value"); ok && raw != "" {
				valuetext = raw
			}
		}
	}
	// Author attributes win over the native ones.
	if f, ok := parseFloat(attrOr(n, "aria-valuemin")); ok {
		min = f
	}
	if f, ok := parseFloat(attrOr(n, "aria-valuemax")); ok {
		max = f
	}
	if f, ok := parseFloat(attrOr(n, "aria-valuenow")); ok {
		now, hasNow = f, true
	}
	*ps = append(*ps, pNum("valuemin", f32(min)), pNum("valuemax", f32(max)))
	if valuetext != "" {
		*ps = append(*ps, pStr("valuetext", valuetext))
	}
	if hasNow {
		setVal(fmtFloat(f32(now)))
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (t *AXTree) transformText(n onehtml.Node, s string) string {
	cs := t.cstyle(n)
	if cs == nil {
		return s
	}
	return applyTransform(s, cs.Get("text-transform"))
}

// passSets computes position in set and set size (Core-AAM 5.4; profile:
// set-position).
func (t *AXTree) passSets() {
	type key struct {
		cont   int32
		family string
		extra  string
	}
	type counter struct{ n int }
	counts := map[key]*counter{}
	order := make([]*counter, len(t.nodes))
	pos := make([]int, len(t.nodes))
	for i := range t.nodes {
		ax := &t.nodes[i]
		if ax.kind != kElement || ax.ignored || !setItemRoles[ax.role] {
			continue
		}
		n := t.doc.NodeAt(int(ax.dom))
		fam := ax.role
		switch fam {
		case "menuitemcheckbox", "menuitemradio":
			fam = "menuitem"
		}
		// Container: the nearest ancestor that is not generic, none or ignored
		// (nor a group, for tree items and menu items).
		cont := int32(0)
		for p := ax.parent; p > 0; p = t.nodes[p].parent {
			pn := &t.nodes[p]
			if pn.ignored || pn.role == "generic" || pn.role == "none" || pn.role == "" {
				continue
			}
			if (fam == "treeitem" || fam == "menuitem") && pn.role == "group" {
				continue
			}
			cont = p
			break
		}
		if ax.role == "article" && t.nodes[cont].role != "feed" {
			continue
		}
		k := key{cont, fam, ""}
		if ax.role == "radio" && n.Is("input") {
			if nm := attrOr(n, "name"); nm != "" {
				k.extra = nm
				if f := nearestFormIdx(n); f >= 0 {
					k.cont = f
				}
			}
		}
		c := counts[k]
		if c == nil {
			c = &counter{}
			counts[k] = c
		}
		c.n++
		order[i] = c
		pos[i] = c.n
		if v, ok := n.Get("aria-posinset"); ok {
			if p, ok := parseInt(v); ok && p >= 1 {
				pos[i] = p
				c.n = p
			}
		}
	}
	for i, c := range order {
		if c == nil {
			continue
		}
		ax := &t.nodes[i]
		ax.pos = int32(pos[i])
		ax.size = int32(c.n)
		n := t.doc.NodeAt(int(ax.dom))
		if v, ok := n.Get("aria-setsize"); ok {
			if s, ok := parseInt(v); ok && s >= -1 {
				ax.size = int32(s)
			}
		}
	}
}

func nearestFormIdx(n onehtml.Node) int32 {
	for p := n.Parent(); p.IsElement(); p = p.Parent() {
		if p.Is("form") {
			return int32(p.Index()) + 1<<20
		}
	}
	return -1
}

// hasBlockChild reports whether an element has a child element that is not
// phrasing content (a block, a list, a table).
func (t *AXTree) hasBlockChild(n onehtml.Node) bool {
	for c := range n.Children() {
		if c.IsElement() && t.isBlockForName(c) {
			return true
		}
	}
	return false
}
