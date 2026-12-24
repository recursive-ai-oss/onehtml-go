package validation

import (
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"recursiveai.org/go/onehtml"
)

// Rules that read the cascade under different conditions: the visible label
// against the accessible name, the page in two orientations, the page with
// and without keyboard focus on an element, and scrolling containers.

func init() {
	register(spec{id: "label-content-name-mismatch", act: "2ee8b8", axe: true, crit: "2.5.3", impact: Serious, needs: NeedsFacts, tags: "cat.semantics",
		desc: "The accessible name of a control that has a visible text label contains that label.", help: "Start or include the visible text in the aria-label or aria-labelledby name.",
		noFix: "the name is the author's wording"}, ruleLabelInName)
	register(spec{id: "css-orientation-lock", act: "b33eff", axe: true, crit: "1.3.4", impact: Serious, tags: "cat.sensory-and-visual-cues",
		desc: "CSS does not lock the page to one orientation by rotating it.", help: "Do not rotate the page by 90 degrees in an orientation media query.",
		noFix: "dropping the rotation or reworking the layout is a design decision"}, ruleOrientationLock)
	register(spec{id: "focus-visible-indicator", act: "oj04fd", crit: "2.4.7", impact: Serious, tags: "cat.keyboard",
		desc: "Every element in the keyboard focus order shows a visible focus indicator.", help: "Do not remove the focus outline without drawing another indicator.",
		noFix: "the indicator is a design choice"}, ruleFocusVisible)
	register(spec{id: "scrollable-region-focusable", act: "0ssw9k", axe: true, crit: "2.1.1", impact: Serious, needs: NeedsFacts, tags: "cat.keyboard",
		desc: "A region that can scroll can be reached with the keyboard.", help: "Give the region tabindex=\"0\" or put a focusable element in it.",
		noFix: "a tabindex on a scroll container, or a focusable element inside it, changes the page's focus order and layout"}, ruleScrollableFocusable)
}

// ---- label in name ----------------------------------------------------------

var contentNameRoles = map[string]bool{"button": true, "checkbox": true, "gridcell": true, "link": true, "menuitem": true,
	"menuitemcheckbox": true, "menuitemradio": true, "option": true, "radio": true, "switch": true, "tab": true, "treeitem": true}

// normText keeps letters and digits in lower case and reduces everything else
// (white space, punctuation, symbols) to single spaces, the comparison form
// of ACT 2ee8b8.
func normText(s string) string {
	var b strings.Builder
	space := true
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
			space = false
		} else if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimRight(b.String(), " ")
}

// visibleText joins the text nodes below n that are drawn.
func visibleText(p *Page, n onehtml.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Kind() != onehtml.TextNode {
			continue
		}
		par := d.Parent()
		if par.IsElement() && drawn(p, par) {
			b.WriteString(d.TextContent())
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// hidesText reports a style on the element or below it that can hide, move,
// clip or redraw its text, which only a layout can judge.
func hidesText(p *Page, n onehtml.Node) bool {
	check := func(e onehtml.Node) bool {
		if !e.IsElement() {
			return false
		}
		if p.CSS(e, "opacity") == "0" || p.CSS(e, "font-size") == "0px" {
			return true
		}
		if v := p.CSS(e, "clip-path"); v != "" && v != "none" {
			return true
		}
		if v := p.CSS(e, "clip"); v != "" && v != "auto" {
			return true
		}
		if v := p.CSS(e, "text-indent"); v != "" && v != "0px" {
			return true
		}
		if v := p.CSS(e, "transform"); v != "" && v != "none" {
			return true
		}
		if v := p.CSS(e, "overflow-x") + p.CSS(e, "overflow-y"); strings.Contains(v, "hidden") || strings.Contains(v, "clip") || strings.Contains(v, "scroll") || strings.Contains(v, "auto") {
			return true
		}
		if pos := p.CSS(e, "position"); pos == "absolute" || pos == "fixed" {
			for _, side := range []string{"left", "top"} {
				if v := p.CSS(e, side); strings.HasPrefix(v, "-") {
					return true
				}
			}
		}
		f := lower(p.CSS(e, "font-family"))
		return strings.Contains(f, "icon") || strings.Contains(f, "symbol")
	}
	if check(n) {
		return true
	}
	for d := range n.Descendants() {
		if check(d) {
			return true
		}
	}
	return false
}

func ruleLabelInName(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) || !p.Exposed(n) || !contentNameRoles[effectiveRole(p, n)] {
			continue
		}
		byAttr := trim(attrOr(n, "aria-label")) != ""
		if !byAttr {
			for _, id := range fields(attrOr(n, "aria-labelledby")) {
				if len(p.ByID(id)) > 0 {
					byAttr = true
				}
			}
		}
		if !byAttr {
			continue
		}
		label := normText(visibleText(p, n))
		if label == "" {
			continue
		}
		if hidesText(p, n) {
			r.NeedsRender(n, "A style may hide, move or redraw the text, so which text is visible needs layout.",
				"layout text of the visible label", "text boxes of the visible label")
			continue
		}
		// One character is non-text content: an X for close.
		if utf8.RuneCountInString(label) == 1 {
			r.Passed(n, "The visible label is a single character, which counts as a symbol.")
			continue
		}
		name := normText(p.Tree().Name(n))
		if strings.Contains(" "+name+" ", " "+label+" ") {
			r.Passed(n, "The accessible name contains the visible label.")
		} else {
			r.Failed(n, "The accessible name does not contain the visible label.",
				Finding{Attribute: "aria-label", Value: shortName(p.Tree().Name(n)), Message: "visible label: " + strings.TrimSpace(visibleText(p, n))})
		}
	}
}

// shortName cuts an accessible name a finding quotes to 1,024 UTF-16 code
// units and an ellipsis: a name can be the whole text of a page, and reports
// would repeat it.
func shortName(s string) string {
	if len(s) <= 1024 {
		return s
	}
	n := 0
	for i, r := range s {
		if n++; r >= 0x10000 {
			n++
		}
		if n > 1024 {
			return s[:i] + "…"
		}
	}
	return s
}

// ---- orientation ----------------------------------------------------------------

// angleDeg parses a CSS angle in degrees.
func angleDeg(s string) (float64, bool) {
	s = strings.TrimSpace(lower(s))
	for _, u := range []struct {
		suffix string
		mul    float64
	}{{"deg", 1}, {"grad", 0.9}, {"rad", 180 / math.Pi}, {"turn", 360}} {
		if strings.HasSuffix(s, u.suffix) {
			v, err := strconv.ParseFloat(strings.TrimSuffix(s, u.suffix), 64)
			return v * u.mul, err == nil
		}
	}
	if s == "0" {
		return 0, true
	}
	return 0, false
}

// transformRotation returns the rotation about the z axis, in degrees, that a
// transform list and a rotate property add up to, and whether either holds a
// rotation at all.
func transformRotation(transform, rotate string) (deg float64, has bool) {
	t := strings.TrimSpace(lower(transform))
	for t != "" && t != "none" {
		open := strings.IndexByte(t, '(')
		if open < 0 {
			break
		}
		end := strings.IndexByte(t[open:], ')')
		if end < 0 {
			break
		}
		name, args := strings.TrimSpace(t[:open]), t[open+1:open+end]
		t = strings.TrimSpace(t[open+end+1:])
		parts := strings.FieldsFunc(args, func(r rune) bool { return r == ',' || r == ' ' })
		switch name {
		case "rotate", "rotatez":
			if len(parts) == 1 {
				if a, ok := angleDeg(parts[0]); ok {
					deg += a
					has = true
				}
			}
		case "rotate3d":
			if len(parts) == 4 && isZero(parts[0]) && isZero(parts[1]) {
				if a, ok := angleDeg(parts[3]); ok {
					deg += a
					has = true
				}
			}
		case "matrix", "matrix3d":
			if (name == "matrix" && len(parts) == 6) || (name == "matrix3d" && len(parts) == 16) {
				a, e1 := strconv.ParseFloat(parts[0], 64)
				b, e2 := strconv.ParseFloat(parts[1], 64)
				if e1 == nil && e2 == nil {
					deg += math.Atan2(b, a) * 180 / math.Pi
					has = true
				}
			}
		}
	}
	r := strings.Fields(lower(rotate))
	switch {
	case len(r) == 1 && r[0] != "none":
		if a, ok := angleDeg(r[0]); ok {
			deg += a
			has = true
		}
	case len(r) == 2 && r[0] == "z":
		if a, ok := angleDeg(r[1]); ok {
			deg += a
			has = true
		}
	case len(r) == 4 && isZero(r[0]) && isZero(r[1]):
		if a, ok := angleDeg(r[3]); ok {
			deg += a
			has = true
		}
	}
	return deg, has
}

func isZero(s string) bool {
	v, err := strconv.ParseFloat(s, 64)
	return err == nil && v == 0
}

// mentionsOrientation reports whether a style element of the page names the
// orientation media feature: the only way a page can react to it.
func mentionsOrientation(p *Page) bool {
	for _, n := range p.ElementList() {
		if n.Namespace() == onehtml.HTML && n.Is("style") && strings.Contains(lower(n.TextContent()), "orientation") {
			return true
		}
	}
	return false
}

// ruleOrientationLock styles the page as a landscape and as a portrait
// viewport and compares the rotation of each element (ACT b33eff). A page
// that turns an element by a quarter turn in one orientation only locks the
// other.
func ruleOrientationLock(p *Page, r *Reporter) {
	if !mentionsOrientation(p) {
		return
	}
	base := p.Styles.Context()
	land, port := base, base
	land.ViewportWidth, land.ViewportHeight = 1280, 800
	port.ViewportWidth, port.ViewportHeight = 800, 1280
	sl := p.Styles.WithContext(land, p.styleOpts...)
	sp := p.Styles.WithContext(port, p.styleOpts...)
	for _, n := range p.ElementList() {
		if n.Namespace() != onehtml.HTML || !p.Rendered(n) {
			continue
		}
		cl, cp := sl.ComputedStyle(n), sp.ComputedStyle(n)
		if cl == nil || cp == nil {
			continue
		}
		tl, rl, tp, rp := cl.Get("transform"), cl.Get("rotate"), cp.Get("transform"), cp.Get("rotate")
		if tl == tp && rl == rp {
			continue
		}
		al, hl := transformRotation(tl, rl)
		ap, hp := transformRotation(tp, rp)
		if !hl && !hp {
			continue
		}
		diff := math.Mod(math.Abs(al-ap), 180)
		if math.Abs(diff-90) <= 1 {
			r.Failed(n, "The element is turned by a quarter turn in one orientation only.",
				Finding{Attribute: "transform", Value: tl + " | " + tp, Message: "landscape and portrait differ by 90 degrees"})
		} else {
			r.Passed(n, "The rotation differs between orientations, but not by a quarter turn.")
		}
	}
}

// ---- focus indicator ----------------------------------------------------------------

// focusProps are the properties whose change can draw an indicator.
var focusProps = []string{"outline-style", "outline-width", "outline-color", "outline-offset",
	"border-top-style", "border-top-width", "border-top-color", "border-right-style", "border-right-width", "border-right-color",
	"border-bottom-style", "border-bottom-width", "border-bottom-color", "border-left-style", "border-left-width", "border-left-color",
	"box-shadow", "background-color", "background-image", "color", "text-decoration-line", "text-decoration-color",
	"text-decoration-style", "text-decoration-thickness", "opacity", "filter", "transform", "font-weight", "font-style", "width", "height"}

const (
	maxFocusCandidates = 2000
	maxFocusCompares   = 200000
)

func paintedDiffers(a, b *onehtml.ComputedStyle) bool {
	if a == nil || b == nil {
		return false
	}
	for _, name := range focusProps {
		if a.Get(name) != b.Get(name) {
			return true
		}
	}
	return false
}

// ruleFocusVisible restyles the page with keyboard focus on each element of
// the focus order and looks for a painted change (ACT oj04fd). It applies
// only when two or more elements are in the order. A change on any element
// counts, since an indicator may be drawn on a neighbour. Script can add an
// indicator the cascade cannot see, so a candidate with a focus handler is
// left to a person.
func ruleFocusVisible(p *Page, r *Reporter) {
	var cands []onehtml.Node
	for _, n := range p.ElementList() {
		if p.TabStop(n) {
			cands = append(cands, n)
		}
	}
	if len(cands) < 2 {
		return
	}
	base := p.Styles.Context()
	budget := maxFocusCompares
	for i, n := range cands {
		if i >= maxFocusCandidates {
			r.CantTell(n, "The page has too many elements in the focus order to check each one.")
			continue
		}
		ctx := base
		ctx.Focus, ctx.FocusSource = n, onehtml.FocusKeyboard
		sf := p.Styles.WithContext(ctx, p.styleOpts...)
		changed := paintedDiffers(p.Styles.ComputedStyle(n), sf.ComputedStyle(n))
		if !changed && budget > 0 {
			for _, e := range p.ElementList() {
				if budget--; budget < 0 {
					break
				}
				if e != n && paintedDiffers(p.Styles.ComputedStyle(e), sf.ComputedStyle(e)) {
					changed = true
					break
				}
			}
		}
		switch {
		case changed:
			r.Passed(n, "Focusing the element changes how the page is painted.")
		case n.Has("onfocus") || n.Has("onfocusin") || n.Has("onblur") || n.Has("onfocusout"):
			r.CantTell(n, "The element has a focus handler that may draw an indicator the stylesheet cannot show.")
		default:
			r.Failed(n, "Focusing the element changes nothing that is painted.")
		}
	}
}

// ---- scrollable regions ---------------------------------------------------------

var replacedContent = map[string]bool{"img": true, "svg": true, "canvas": true, "video": true, "audio": true, "iframe": true,
	"object": true, "embed": true, "input": true, "select": true, "textarea": true, "button": true, "meter": true, "progress": true}

// ruleScrollableFocusable finds containers with overflow auto or scroll and
// content (ACT 0ssw9k, axe scrollable-region-focusable). Whether the content
// overflows is layout, so a container that can already be reached passes
// whether or not it scrolls, and one that cannot is left for rendered facts.
func ruleScrollableFocusable(p *Page, r *Reporter) {
	list := p.ElementList()
	size := p.Doc.Len() + 1
	tabBelow := make([]bool, size)
	contentBelow := make([]bool, size)
	for i := len(list) - 1; i >= 0; i-- {
		e := list[i]
		idx := e.Index()
		if idx < 0 || idx >= size {
			continue
		}
		if !contentBelow[idx] {
			for c := range e.Children() {
				if c.Kind() == onehtml.TextNode && trim(c.TextContent()) != "" {
					contentBelow[idx] = true
					break
				}
			}
		}
		par := e.Parent()
		if !par.IsElement() || par.Index() >= size {
			continue
		}
		if p.TabStop(e) || tabBelow[idx] {
			tabBelow[par.Index()] = true
		}
		if contentBelow[idx] || e.Namespace() == onehtml.HTML && replacedContent[e.Name()] || e.Namespace() == onehtml.SVG && e.Name() == "svg" {
			contentBelow[par.Index()] = true
		}
	}
	for _, n := range list {
		if n.Namespace() != onehtml.HTML || n.Is("html") || n.Is("body") || !p.Rendered(n) {
			continue
		}
		ox, oy := p.CSS(n, "overflow-x"), p.CSS(n, "overflow-y")
		if ox != "auto" && ox != "scroll" && oy != "auto" && oy != "scroll" {
			continue
		}
		if !contentBelow[n.Index()] {
			continue
		}
		if p.TabStop(n) || tabBelow[n.Index()] {
			r.Passed(n, "The region can be reached with the keyboard.")
		} else if nf, ok := p.Facts().Node(n); ok && nf.HasLayout && nf.ClientRect[2] > 0 && nf.ScrollRect[2] > 0 {
			if nf.ScrollRect[2] > nf.ClientRect[2] || nf.ScrollRect[3] > nf.ClientRect[3] {
				r.Failed(n, "The region scrolls but cannot be reached with the keyboard.").UsedFacts("client rects", "scroll rects")
			}
		} else {
			r.NeedsRender(n, "Whether the content overflows, so that the region scrolls, needs layout.", "clientRects", "scrollRects")
		}
	}
}
