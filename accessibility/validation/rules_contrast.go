package validation

import (
	"math"
	"strconv"
	"strings"
	"unicode"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
	"recursiveai.org/go/onehtml/internal/style"
)

func init() {
	register(spec{id: "color-contrast", act: "afw4f7", axe: true, crit: "1.4.3", impact: Serious, needs: NeedsFacts, tags: "cat.color",
		desc: "Text has a contrast ratio of at least 4.5:1 with its background, or 3:1 for large text.",
		help: "Use a text or background colour that raises the contrast.", noFix: "a colour is a design choice and many pairs pass"},
		func(p *Page, r *Reporter) { contrastRule(p, r, 4.5, 3) })
	register(spec{id: "color-contrast-enhanced", act: "09o5cg", axe: true, crit: "1.4.6", impact: Serious, needs: NeedsFacts, tags: "cat.color",
		desc: "Text has a contrast ratio of at least 7:1 with its background, or 4.5:1 for large text.",
		help: "Use a text or background colour that raises the contrast.", noFix: "a colour is a design choice and many pairs pass"},
		func(p *Page, r *Reporter) { contrastRule(p, r, 7, 4.5) })
}

// rgba is an 8-bit sRGB colour with alpha 0..1.
type rgba struct {
	r, g, b uint8
	a       float64
}

func parseColor(s string) (rgba, bool) {
	c, ok := style.ParseColor(s)
	if !ok {
		return rgba{}, false
	}
	r, g, b, a := c.RGBA()
	return rgba{r, g, b, a}, true
}

// over composites src over an opaque dst, rounding to 8 bits per channel as a
// display does.
func (src rgba) over(dst rgba) rgba {
	f := func(s, d uint8) uint8 {
		return uint8(math.Round(src.a*float64(s) + (1-src.a)*float64(d)))
	}
	return rgba{f(src.r, dst.r), f(src.g, dst.g), f(src.b, dst.b), 1}
}

// luminance is the WCAG 2.2 relative luminance of 8-bit sRGB channels.
func (c rgba) luminance() float64 {
	lin := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.r) + 0.7152*lin(c.g) + 0.0722*lin(c.b)
}

func ratio(a, b rgba) float64 {
	la, lb := a.luminance(), b.luminance()
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// splitTop splits s at top-level occurrences of sep (outside parentheses and
// quotes).
func splitTop(s string, sep byte) []string {
	var out []string
	depth, start := 0, 0
	var q byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case q != 0:
			if c == q {
				q = 0
			}
		case c == '"' || c == '\'':
			q = c
		case c == '(':
			depth++
		case c == ')':
			depth--
		case c == sep && depth == 0 && (sep != ' ' || true):
			if i > start {
				out = append(out, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

// layerColours reads the colour stops of a gradient layer: ok is false for
// anything that is not a gradient the reader understands.
func gradientStops(layer string) ([]rgba, bool) {
	layer = trim(layer)
	open := strings.IndexByte(layer, '(')
	if open < 0 || !strings.HasSuffix(layer, ")") {
		return nil, false
	}
	switch lower(layer[:open]) {
	case "linear-gradient", "radial-gradient", "conic-gradient", "repeating-linear-gradient",
		"repeating-radial-gradient", "repeating-conic-gradient":
	default:
		return nil, false
	}
	var out []rgba
	for _, arg := range splitTop(layer[open+1:len(layer)-1], ',') {
		for _, tok := range splitTop(trim(arg), ' ') {
			if c, ok := parseColor(tok); ok {
				out = append(out, c)
				break
			}
		}
	}
	return out, len(out) > 0
}

type backdrop struct {
	colours  []rgba
	unknown  bool // an image or unreadable layer
	gradient bool // a gradient layer: its colour at the text needs the browser
	hazard   bool // positioned, transformed or filtered: other content may be behind
}

const maxBackdrops = 16

// backdropStep adds the background of element e to the backdrop its parent
// leaves: the element's background colour, then its gradients, each composited
// with the element's opacity.
func backdropStep(parent backdrop, p *Page, e onehtml.Node) backdrop {
	b := backdrop{colours: append([]rgba(nil), parent.colours...), unknown: parent.unknown, hazard: parent.hazard, gradient: parent.gradient}
	op := 1.0
	if v, err := strconv.ParseFloat(p.CSS(e, "opacity"), 64); err == nil {
		op = v
	}
	if pos := p.CSS(e, "position"); pos == "absolute" || pos == "fixed" {
		b.hazard = true
	}
	if t := p.CSS(e, "transform"); t != "" && t != "none" {
		b.hazard = true
	}
	if f := p.CSS(e, "filter"); f != "" && f != "none" {
		b.hazard = true
	}
	if m := p.CSS(e, "mix-blend-mode"); m != "" && m != "normal" {
		b.hazard = true
	}
	if c, ok := parseColor(p.CSS(e, "background-color")); ok {
		c.a *= op
		if c.a != 0 {
			for k := range b.colours {
				b.colours[k] = c.over(b.colours[k])
			}
		}
	}
	img := trim(p.CSS(e, "background-image"))
	if img == "" || img == "none" {
		return b
	}
	layers := splitTop(img, ',')
	// Layers are listed top first; paint them bottom first.
	for j := len(layers) - 1; j >= 0; j-- {
		stops, ok := gradientStops(layers[j])
		if !ok {
			if trim(layers[j]) != "none" {
				b.unknown = true
			}
			continue
		}
		b.gradient = true
		var next []rgba
		for _, s := range stops {
			s.a *= op
			for _, below := range b.colours {
				if len(next) < maxBackdrops {
					next = append(next, s.over(below))
				}
			}
		}
		b.colours = dedupe(next)
	}
	return b
}

func dedupe(cs []rgba) []rgba {
	var out []rgba
	for _, c := range cs {
		dup := false
		for _, o := range out {
			dup = dup || o == c
		}
		if !dup {
			out = append(out, c)
		}
	}
	return out
}

// shadowColours returns the colours of a text-shadow, which ACT counts as
// possible backgrounds.
func shadowColours(p *Page, n onehtml.Node) []rgba {
	v := trim(p.CSS(n, "text-shadow"))
	if v == "" || v == "none" {
		return nil
	}
	var out []rgba
	for _, sh := range splitTop(v, ',') {
		for _, tok := range splitTop(trim(sh), ' ') {
			if c, ok := parseColor(tok); ok {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

var widgetRoles = map[string]bool{"button": true, "checkbox": true, "combobox": true, "listbox": true, "menuitem": true,
	"menuitemcheckbox": true, "menuitemradio": true, "option": true, "radio": true, "scrollbar": true, "searchbox": true,
	"slider": true, "spinbutton": true, "switch": true, "tab": true, "textbox": true, "treeitem": true}

// cinfo is what the contrast rules need to know about an element, derived
// from its parent's so that the whole page costs one step per element.
type cinfo struct {
	opacity  float64 // product of the opacity of the element and its ancestors
	bd       backdrop
	widget   bool // inside an element with a widget role
	disabled bool // inside a disabled control or group, or the label of one
}

// contrastInfos computes cinfo for every element in document order, so a
// parent is always ready before its children. Text in a disabled control or
// group, and the label of one, is exempt as incidental (WCAG 1.4.3).
func contrastInfos(p *Page) []cinfo {
	if p.haveCI {
		return p.ci
	}
	p.haveCI = true
	p.ci = make([]cinfo, p.Doc.Len()+1)
	ownDisabled := func(e onehtml.Node) bool {
		switch e.Name() {
		case "button", "input", "select", "textarea", "fieldset", "optgroup", "option":
			if e.Has("disabled") {
				return true
			}
		}
		a, _ := e.Get("aria-disabled")
		return eqFold(trim(a), "true")
	}
	marked := map[onehtml.Node]bool{}
	for _, e := range p.ElementList() {
		if e.Is("label") {
			var ctl onehtml.Node
			if f, ok := e.Get("for"); ok {
				if t := p.ByID(f); len(t) > 0 {
					ctl = t[0]
				}
			} else {
				for d := range e.Descendants() {
					if d.Is("input") || d.Is("select") || d.Is("textarea") || d.Is("button") {
						ctl = d
						break
					}
				}
			}
			if ctl.Valid() && ownDisabled(ctl) {
				marked[e] = true
			}
		}
		if ownDisabled(e) {
			for _, ref := range fields(attrOr(e, "aria-labelledby")) {
				for _, t := range p.ByID(ref) {
					marked[t] = true
				}
			}
		}
	}
	base := cinfo{opacity: 1, bd: backdrop{colours: []rgba{{255, 255, 255, 1}}}}
	for _, e := range p.ElementList() {
		idx := e.Index()
		if idx < 0 || idx >= len(p.ci) {
			continue
		}
		par := base
		if pe := e.Parent(); pe.IsElement() && pe.Index() < len(p.ci) {
			par = p.ci[pe.Index()]
		}
		ci := cinfo{opacity: par.opacity, widget: par.widget || widgetRoles[roleOf(e)],
			disabled: par.disabled || ownDisabled(e) || marked[e]}
		if v, err := strconv.ParseFloat(p.CSS(e, "opacity"), 64); err == nil {
			ci.opacity *= v
		}
		ci.bd = backdropStep(par.bd, p, e)
		p.ci[idx] = ci
	}
	return p.ci
}

func hasWordChars(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsNumber(r) {
			return true
		}
	}
	return false
}

func ownText(n onehtml.Node) string {
	var sb strings.Builder
	for c := range n.Children() {
		if c.Kind() == onehtml.TextNode {
			sb.WriteString(c.Data())
		}
	}
	return sb.String()
}

func contrastRule(p *Page, r *Reporter, normal, large float64) {
	infos := contrastInfos(p)
	for _, n := range p.ElementList() {
		if n.Namespace() != onehtml.HTML || n.Is("script") || n.Is("style") || n.Is("title") {
			continue
		}
		txt := ownText(n)
		if trim(txt) == "" || !p.Rendered(n) || p.VisibilityHidden(n) || p.AriaHidden(n) || p.Inert(n) || offScreen(p, n) {
			continue
		}
		ci := infos[n.Index()]
		if ci.opacity == 0 || ci.disabled || ci.widget {
			continue
		}
		fg, ok := parseColor(p.CSS(n, "color"))
		if !ok {
			continue
		}
		if !hasWordChars(txt) {
			r.Passed(n, "The text has no letters or digits, so it expresses nothing in human language.")
			continue
		}
		bd := ci.bd
		fg.a *= ci.opacity
		var used []string
		if fm := p.Facts(); fm != nil && (bd.unknown || bd.gradient) {
			// Which colour shows behind the text is the browser's to say: the
			// caller's background samples stand in for the chain.
			if samples := sampledBackdrop(fm, n); len(samples) > 0 {
				bd = backdrop{colours: samples}
				used = []string{"background samples"}
			} else {
				bd.unknown = true
			}
		}
		if bd.unknown {
			r.NeedsRender(n, "The background is an image; its pixels are needed to judge the contrast.", "background samples behind the text")
			continue
		}
		if bd.hazard {
			r.NeedsRender(n, "The element is positioned, transformed or filtered, so other content may be behind its text.",
				"blended background colors of the element", "paint order and stacking of the element")
			continue
		}
		cands := append([]rgba(nil), bd.colours...)
		for _, s := range shadowColours(p, n) {
			for _, below := range bd.colours {
				cands = append(cands, s.over(below))
			}
		}
		size, _ := cssPx(p.CSS(n, "font-size"))
		weight, _ := strconv.Atoi(p.CSS(n, "font-weight"))
		isLarge := size >= 24 || size >= 18.66 && weight >= 700
		need := normal
		if isLarge {
			need = large
		}
		best := 0.0
		for _, bg := range cands {
			f := fg.over(bg)
			if c := ratio(f, bg); c > best {
				best = c
			}
		}
		msg := "The contrast ratio is " + strconv.FormatFloat(math.Floor(best*100)/100, 'f', 2, 64) + ":1; " +
			strconv.FormatFloat(need, 'f', 1, 64) + ":1 is needed."
		equal := p.Facts() != nil && best <= 1.0000001
		switch {
		case equal:
			// As axe does: text the same colour as its background is for a person to judge.
			r.CantTell(n, "The text and its background are the same colour.").UsedFacts(used...)
		case best >= need:
			r.Passed(n, msg).UsedFacts(used...)
		default:
			r.Failed(n, msg).UsedFacts(used...)
		}
	}
}

// sampledBackdrop returns the sampled background colours behind n (median and
// the 5th and 95th percentiles), looking at the element and its ancestors.
func sampledBackdrop(fm *accessibility.FactsMap, n onehtml.Node) []rgba {
	for cur := n; cur.IsElement(); cur = cur.Parent() {
		if nf, ok := fm.Node(cur); ok && nf.Background != nil {
			var out []rgba
			for _, c := range []accessibility.Color{nf.Background.Median, nf.Background.P5, nf.Background.P95} {
				out = append(out, rgba{c.R, c.G, c.B, c.A})
			}
			return dedupe(out)
		}
	}
	return nil
}
