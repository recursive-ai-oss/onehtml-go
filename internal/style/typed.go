package style

import (
	"math"
	"strings"

	"recursiveai.org/go/onehtml/internal/css"
)

// Typed properties. Everything the accessibility tree and the checker read has
// a typed parser and a computed value per CSS Values 4 §7 (lengths to px) and
// the property's own specification; every other property keeps its tokens and
// is reported as written (whitespace normalized).

type hkind uint8

const (
	hGeneric hkind = iota
	hKeyword
	hColor
	hLength
	hBorderWidth
	hOpacity
	hFontSize
	hFontWeight
	hFontStyle
	hFontFamily
	hDisplay
	hOverflow
	hClip
	hLineHeight
	hTime
	hTimeAuto
	hInteger
	hIntegerAuto
	hShadow     // box-shadow (read through shorthandText)
	hTextShadow // text-shadow
	hList       // comma-separated list of items of one kind (lists.go)
	hImage      // background-image
	hClipPath
	hSpeakAs
	hContent
)

const (
	fAuto = 1 << iota
	fNone
	fNoPct
	fNonNeg
	fNormal
)

type handler struct {
	kind  hkind
	flags uint16
	kws   string   // keywords: the whole syntax for hKeyword, extra ones for hLength
	item  itemKind // the item grammar of an hList
}

var (
	handlers [len(propTable) + 1]handler

	pColor, pFontSize, pFontFamily, pAnimationDelay, pAnimationDelayStart, pFontWeight, pDisplay, pPosition, pFloat, pOverflowX, pOverflowY, pAll Prop
	pOutlineColor, pOutlineStyle, pOutlineWidth                                                                                                   Prop
)

func init() {
	for i := range propTable {
		if k := propTable[i].kws; k != "" && propTable[i].alias == "" {
			handlers[i+1] = handler{kind: hKeyword, kws: k}
		}
	}
	set := func(names string, h handler) {
		for _, n := range splitSpace(names) {
			handlers[mustProp(n)] = h
		}
	}
	set("color background-color caret-color text-decoration-color border-top-color border-right-color border-bottom-color border-left-color column-rule-color", handler{kind: hColor})
	handlers[mustProp("caret-color")].flags = fAuto
	handlers[mustProp("outline-color")] = handler{kind: hColor, flags: fAuto}
	set("opacity fill-opacity stroke-opacity flood-opacity stop-opacity shape-image-threshold", handler{kind: hOpacity})
	set("top right bottom left inset-block-start inset-block-end inset-inline-start inset-inline-end margin-top margin-right margin-bottom margin-left margin-block-start margin-block-end margin-inline-start margin-inline-end",
		handler{kind: hLength, flags: fAuto})
	set("padding-top padding-right padding-bottom padding-left padding-block-start padding-block-end padding-inline-start padding-inline-end",
		handler{kind: hLength, flags: fNonNeg})
	set("width height min-width min-height", handler{kind: hLength, flags: fAuto | fNonNeg, kws: "min-content max-content fit-content stretch"})
	set("max-width max-height", handler{kind: hLength, flags: fNone | fNonNeg, kws: "min-content max-content fit-content stretch"})
	set("outline-offset", handler{kind: hLength, flags: fNoPct, kws: "inset"})
	set("text-indent", handler{kind: hLength})
	set("letter-spacing word-spacing", handler{kind: hLength, flags: fNormal | fNoPct})
	set("row-gap column-gap", handler{kind: hLength, flags: fNormal | fNonNeg})
	set("outline-width border-top-width border-right-width border-bottom-width border-left-width column-rule-width", handler{kind: hBorderWidth})
	set("text-shadow", handler{kind: hTextShadow})
	set("font-size", handler{kind: hFontSize})
	set("font-weight", handler{kind: hFontWeight})
	set("font-style", handler{kind: hFontStyle})
	set("font-family", handler{kind: hFontFamily})
	set("display", handler{kind: hDisplay})
	set("overflow-x overflow-y", handler{kind: hOverflow})
	set("clip", handler{kind: hClip})
	set("line-height", handler{kind: hLineHeight})
	set("transition-delay", handler{kind: hTime})
	set("transition-duration", handler{kind: hTime, flags: fNonNeg})
	set("animation-duration", handler{kind: hTimeAuto, flags: fNonNeg})
	set("animation-direction", handler{kind: hList, item: itemKeyword, kws: "normal reverse alternate alternate-reverse"})
	set("animation-fill-mode", handler{kind: hList, item: itemKeyword, kws: "none forwards backwards both"})
	set("animation-play-state", handler{kind: hList, item: itemKeyword, kws: "running paused"})
	set("animation-name", handler{kind: hList, item: itemName})
	set("animation-iteration-count", handler{kind: hList, item: itemCount})
	set("animation-timing-function transition-timing-function", handler{kind: hList, item: itemEasing})
	set("transition-property", handler{kind: hList, item: itemProp})
	set("background-image", handler{kind: hImage})
	set("clip-path", handler{kind: hClipPath})
	set("speak-as", handler{kind: hSpeakAs})
	set("content", handler{kind: hContent})
	set("z-index", handler{kind: hIntegerAuto})
	set("order", handler{kind: hInteger})
	set("speak", handler{kind: hKeyword, kws: "auto never always normal none spell-out"})
	set("visibility", handler{kind: hKeyword, kws: "visible hidden collapse"})
	set("position", handler{kind: hKeyword, kws: "static relative absolute fixed sticky -webkit-sticky"})
	set("float", handler{kind: hKeyword, kws: "none left right inline-start inline-end"})
	set("clear", handler{kind: hKeyword, kws: "none left right both inline-start inline-end"})
	set("pointer-events", handler{kind: hKeyword, kws: "auto none visiblepainted visiblefill visiblestroke visible painted fill stroke all bounding-box"})
	set("outline-style border-top-style border-right-style border-bottom-style border-left-style column-rule-style", handler{kind: hKeyword, kws: "none hidden dotted dashed solid double groove ridge inset outset"})
	handlers[mustProp("outline-style")].kws = strings.Replace(handlers[mustProp("outline-style")].kws, " hidden", "", 1) + " auto"
	set("text-transform", handler{kind: hGeneric})
	pColor, pFontSize, pFontWeight, pDisplay = mustProp("color"), mustProp("font-size"), mustProp("font-weight"), mustProp("display")
	pFontFamily = mustProp("font-family")
	pAnimationDelay, pAnimationDelayStart = mustProp("animation-delay"), mustProp("animation-delay-start")
	pPosition, pFloat = mustProp("position"), mustProp("float")
	pOverflowX, pOverflowY = mustProp("overflow-x"), mustProp("overflow-y")
	pAll = mustProp("all")
	pOutlineColor, pOutlineStyle, pOutlineWidth = mustProp("outline-color"), mustProp("outline-style"), mustProp("outline-width")
}

func (s *Style) lenCtx() *lenCtx {
	rfs := s.ctx.defaultFS()
	if s.root != nil && s.root != s {
		rfs = s.root.fontSize
	} else if s.root == s && s.fontSize > 0 {
		rfs = s.fontSize
	}
	fs := s.fontSize
	if fs == 0 {
		fs = s.ctx.defaultFS()
	}
	return &lenCtx{fontSize: fs, rootFontSize: rfs, viewW: s.ctx.viewW(), viewH: s.ctx.viewH()}
}

func (s *Style) colorCtx() *colorCtx {
	return &colorCtx{math: mathCtx{len: s.lenCtx()}, dark: s.ctx.dark()}
}

// computeValue turns a value (after substitution) into the serialized computed
// value of p on this element. It reports false when the value does not match
// the property's grammar.
func (s *Style) computeValue(p Prop, v value) (string, bool) {
	if v.empty() || v.kw != wideNone {
		return "", false
	}
	h := handlers[p]
	if p == pPosition && runningPosition(v) {
		return serializeTokens(v.t, v.lo, v.hi), true
	}
	switch h.kind {
	case hKeyword:
		return keywordValue(v, h.kws)
	case hColor:
		c := v.cursor()
		if h.flags&fAuto != 0 {
			if id, ok := peekIdent(c); ok && id == "auto" {
				c.ident()
				if p == pOutlineColor && s.GetProp(pOutlineStyle) != "auto" {
					// CSS UI 4, outline-color: auto is currentcolor unless the outline is auto.
					return s.color.String(), c.done()
				}
				return "auto", c.done()
			}
		}
		if id, ok := peekIdent(c); ok && id == "currentcolor" {
			c.ident()
			if !c.done() {
				return "", false
			}
			return s.color.String(), true
		}
		col, ok := s.colorCtx().parseColor(c)
		if !ok || !c.done() {
			return "", false
		}
		return col.String(), true
	case hLength:
		return s.lengthValue(v, h)
	case hBorderWidth:
		return s.borderWidth(p, v)
	case hOpacity:
		return s.opacityValue(v)
	case hFontSize:
		px, ok := s.fontSizeValue(v)
		return pxString(px), ok
	case hFontWeight:
		w, ok := s.fontWeightValue(v)
		return fmtNum(w), ok
	case hFontStyle:
		return s.fontStyleValue(v)
	case hFontFamily:
		return fontFamilyValue(v)
	case hDisplay:
		return s.displayValue(v)
	case hOverflow:
		return s.overflowValue(p, v)
	case hClip:
		return s.clipValue(v)
	case hLineHeight:
		return s.lineHeightValue(v)
	case hTime, hTimeAuto:
		return s.timeValue(v, h.kind == hTimeAuto, h.flags&fNonNeg != 0)
	case hList:
		return s.listValue(v, h.item, h.kws)
	case hImage:
		return s.imageList(v)
	case hClipPath:
		return s.clipPathValue(v)
	case hSpeakAs:
		return speakAsValue(v)
	case hContent:
		return s.contentValue(v)
	case hInteger, hIntegerAuto:
		return s.integerValue(v, h.kind == hIntegerAuto)
	case hShadow, hTextShadow:
		return s.shadowValue(v, h.kind == hShadow)
	}
	if isFontProp(p) {
		return s.fontView().foldMath(v), true
	}
	return serializeTokens(v.t, v.lo, v.hi), true
}

// foldMath serializes a value as written but with every math function that
// folds to a single number, length, angle or percentage replaced by that value
// (Values 4 §10.12): font-feature-settings "swsh" calc(1em / 1px) computes
// to "swsh" 10. A calculation a percentage keeps open stays as written.
func (s *Style) foldMath(v value) string {
	var b strings.Builder
	m := mathCtx{len: s.lenCtx()}
	folded := false
	for i := v.lo; i < v.hi; {
		if v.t.Kind(i) == css.Function && isMathFn(v.t.Value(i)) {
			if r, next, ok := m.parse(v.t, i); ok && !r.opaque() && r.kw == "" && !r.none && (r.pctOnly() || !r.hasPct) &&
				!math.IsNaN(r.v) && !math.IsInf(r.v, 0) && !math.IsNaN(r.pct) && !math.IsInf(r.pct, 0) {
				b.WriteString(r.rawString())
				folded = true
				i = next
				continue
			}
		}
		b.WriteString(v.t.Raw(i))
		i++
	}
	if !folded {
		return serializeTokens(v.t, v.lo, v.hi)
	}
	if nv, ok := textValue(b.String()); ok {
		return serializeTokens(nv.t, nv.lo, nv.hi)
	}
	return serializeTokens(v.t, v.lo, v.hi)
}

func pxString(px float64) string { return fmtNum(px) + "px" }

func peekIdent(c *cur) (string, bool) {
	save := c.i
	id, ok := c.ident()
	c.i = save
	return id, ok
}

func keywordValue(v value, kws string) (string, bool) {
	c := v.cursor()
	id, ok := c.ident()
	if !ok || !c.done() {
		return "", false
	}
	for _, k := range splitSpace(kws) {
		if k == id {
			return id, true
		}
	}
	return "", false
}

// numeric evaluates a single numeric component (number, percentage, dimension
// or math function) with the element's length context.
func (s *Style) numeric(c *cur) (cv, bool, bool) {
	c.ws()
	if c.i >= c.hi {
		return cv{}, false, false
	}
	m := mathCtx{len: s.lenCtx()}
	k := c.t.Kind(c.i)
	switch k {
	case css.Function:
		if !isMathFn(c.t.Value(c.i)) {
			return cv{}, false, false
		}
		v, next, ok := m.parse(c.t, c.i)
		if !ok || v.kw != "" || v.none {
			return cv{}, false, false
		}
		c.i = next
		return v, true, true
	case css.Number, css.Percentage, css.Dimension:
		v, ok := m.operand(c.t, c.i)
		c.i++
		return v, ok, false
	}
	return cv{}, false, false
}

func finite(v float64) float64 {
	switch {
	case math.IsNaN(v):
		return 0
	case math.IsInf(v, 1):
		return maxFloat32
	case math.IsInf(v, -1):
		return -maxFloat32
	}
	return v
}

// lengthString serializes a length-percentage result.
func lengthString(r cv) string {
	if r.opaque() {
		if r.isFn {
			return r.text
		}
		return "calc(" + r.text + ")"
	}
	// A calculation that is NaN has no length to resolve to, and neither has
	// the sum of opposite infinities, whatever the percentage is of (Values 4
	// §10.9: the result of an invalid operation is NaN, which computes to zero).
	if r.hasPct && (math.IsNaN(r.pct) || math.IsInf(r.v, 0) && math.IsInf(r.pct, 0) && (r.v > 0) != (r.pct > 0)) {
		return "0px"
	}
	r.v, r.pct = finite(r.v), finite(r.pct)
	switch {
	case r.pctOnly():
		return fmtNum(r.pct) + "%"
	case !r.hasPct:
		return pxString(r.v)
	}
	return "calc(" + r.rawString() + ")"
}

// lengthValue computes <length-percentage> with the keywords the handler allows.
func (s *Style) lengthValue(v value, h handler) (string, bool) {
	c := v.cursor()
	c.ws()
	if c.kind() == css.Ident {
		id, _ := c.ident()
		if !c.done() {
			return "", false
		}
		switch {
		case id == "auto" && h.flags&fAuto != 0, id == "none" && h.flags&fNone != 0, id == "normal" && h.flags&fNormal != 0:
			return id, true
		}
		for _, k := range splitSpace(h.kws) {
			if k == id {
				return id, true
			}
		}
		return "", false
	}
	// a bare 0 is a length
	if c.kind() == css.Number && c.t.Number(c.i) == 0 {
		c.i++
		if !c.done() {
			return "", false
		}
		return "0px", true
	}
	r, ok, isFn := s.numeric(c)
	if !ok || !c.done() {
		return "", false
	}
	if r.kind != dkLen && !r.pctOnly() {
		return "", false
	}
	if r.hasPct && h.flags&fNoPct != 0 {
		return "", false
	}
	if h.flags&fNonNeg != 0 && !r.opaque() {
		if !isFn && (r.v < 0 || r.pct < 0) {
			return "", false
		}
		// A sum of a length and a percentage cannot be clamped term by
		// term: its sign is known only when the percentage resolves.
		if r.v < 0 && (!r.hasPct || r.pct == 0) {
			r.v = 0
		}
		if r.pct < 0 && r.v == 0 {
			r.pct = 0
		}
	}
	return lengthString(r), true
}

func (s *Style) borderWidth(p Prop, v value) (string, bool) {
	c := v.cursor()
	var px float64
	if id, ok := peekIdent(c); ok {
		c.ident()
		switch id {
		case "thin":
			px = 1
		case "medium":
			px = 3
		case "thick":
			px = 5
		default:
			return "", false
		}
		if !c.done() {
			return "", false
		}
	} else {
		str, ok := s.lengthValue(v, handler{kind: hLength, flags: fNoPct | fNonNeg})
		if !ok {
			return "", false
		}
		px = parsePx(str)
	}
	// Widths snap to whole pixels: a width under one pixel becomes one, the
	// rest round down (Backgrounds 3 §4.2, "snapped as a border width").
	if px > 0 {
		px = math.Max(1, math.Floor(px))
	}
	// A border with no style has no width (Backgrounds 3 §4.2). An outline's
	// width does not depend on its style (UI 4, outline-width).
	name := p.Name()
	if strings.HasSuffix(name, "-width") && p != pOutlineWidth {
		if sp, ok := Lookup(name[:len(name)-5] + "style"); ok {
			if st := s.GetProp(sp); st == "none" || st == "hidden" {
				px = 0
			}
		}
	}
	return pxString(px), true
}

func parsePx(s string) float64 {
	s = strings.TrimSuffix(s, "px")
	var v float64
	neg := false
	i := 0
	if i < len(s) && s[i] == '-' {
		neg = true
		i++
	}
	frac := 0.0
	scale := 1.0
	seenDot := false
	for ; i < len(s); i++ {
		switch ch := s[i]; {
		case ch == '.':
			seenDot = true
		case ch >= '0' && ch <= '9':
			if seenDot {
				scale /= 10
				frac += float64(ch-'0') * scale
			} else {
				v = v*10 + float64(ch-'0')
			}
		}
	}
	v += frac
	if neg {
		v = -v
	}
	return v
}

func (s *Style) opacityValue(v value) (string, bool) {
	c := v.cursor()
	r, ok, _ := s.numeric(c)
	if !ok || !c.done() {
		return "", false
	}
	var x float64
	switch {
	case r.pctOnly():
		x = r.pct / 100
	case r.kind == dkNum && !r.hasPct && r.plain():
		x = r.v
	default:
		return "", false
	}
	if math.IsNaN(x) {
		x = 0
	}
	return fmtNum(math.Max(0, math.Min(1, x))), true
}

// fontSizeKeywordsMono is the keyword scale when the font family is the generic
// monospace alone: the default fixed size is 13px against 16px (HTML,
// "Rendering"; Fonts 4 section 2.5 leaves the table to the user agent). The
// values are the ones Chrome's scale gives for a 13px medium.
var fontSizeKeywordsMono = map[string]float64{
	"xx-small": 9, "x-small": 10, "small": 12, "medium": 13, "large": 16, "x-large": 20, "xx-large": 26, "xxx-large": 39,
}

// monoRatio is the fixed default font size over the standard one (13px / 16px).
const monoRatio = 13.0 / 16.0

var fontSizeKeywords = map[string]float64{
	"xx-small": 9, "x-small": 10, "small": 13, "medium": 16, "large": 18, "x-large": 24, "xx-large": 32, "xxx-large": 48,
}

// monospaceOnly reports whether the computed font-family is the generic
// monospace by itself. Only then does the fixed default font size apply: a
// list that has anything else in it, ui-monospace or a named family keeps the
// standard size.
func (s *Style) monospaceOnly() bool {
	r := s.resolve(pFontFamily)
	switch r.kind {
	case resInherit:
		return s.parent != nil && s.parent.mono
	case resValue:
		v, ok := s.effective(pFontFamily, r.e)
		if !ok {
			return false
		}
		c := v.cursor()
		id, ok := c.ident()
		return ok && c.done() && asciiEq(id, "monospace")
	}
	return false
}

// basisFontSize is the size that em, percentages, larger, smaller and
// inheritance start from. A monospace-only element under a parent that is not
// monospace starts from the parent's size scaled to the fixed default, so
// font-family: monospace alone gives 13px under a 16px parent while an
// explicit length is taken as written.
func (s *Style) basisFontSize() float64 {
	pfs := s.parentFontSize()
	if s.mono && (s.parent == nil || !s.parent.mono) {
		pfs *= monoRatio
	}
	return pfs
}

func (s *Style) parentFontSize() float64 {
	if s.parent != nil {
		return s.parent.fontSize
	}
	return s.ctx.defaultFS()
}

// fontSizeValue computes font-size in px (Fonts 4 §2.5): em and percentages
// are relative to the parent's font size; larger and smaller step by 1.2.
func (s *Style) fontSizeValue(v value) (float64, bool) {
	c := v.cursor()
	c.ws()
	pfs := s.basisFontSize()
	if c.kind() == css.Ident {
		id, _ := c.ident()
		if !c.done() {
			return 0, false
		}
		if px, ok := fontSizeKeywordsMono[id]; ok && s.mono {
			return px * s.ctx.defaultFS() / 16, true
		}
		if px, ok := fontSizeKeywords[id]; ok {
			if px == 16 {
				return s.ctx.defaultFS(), true
			}
			return px * s.ctx.defaultFS() / 16, true
		}
		switch id {
		case "larger":
			return pfs * 1.2, true
		case "smaller":
			return pfs / 1.2, true
		case "math":
			return pfs, true
		}
		return 0, false
	}
	m := mathCtx{len: s.lenCtx()}
	m.len.fontSize = pfs
	if c.kind() == css.Number && c.t.Number(c.i) == 0 {
		c.i++
		return 0, c.done()
	}
	var r cv
	var ok bool
	switch c.kind() {
	case css.Function:
		if !isMathFn(c.t.Value(c.i)) {
			return 0, false
		}
		var next int
		r, next, ok = m.parse(c.t, c.i)
		c.i = next
	case css.Dimension, css.Percentage:
		r, ok = m.operand(c.t, c.i)
		c.i++
	}
	if !ok || !c.done() || r.opaque() {
		return 0, false
	}
	switch {
	case r.pctOnly():
		return finite(r.pct) * pfs / 100, true
	case r.kind == dkLen && r.hasPct:
		return math.Max(0, finite(r.v)+finite(r.pct)*pfs/100), true
	case r.kind == dkLen:
		if c.t.Kind(v.lo) != css.Function && r.v < 0 {
			return 0, false
		}
		return math.Max(0, finite(r.v)), true
	}
	return 0, false
}

// fontView is s as the font-* properties see it: font-relative lengths in them
// resolve against the parent's metrics, or the initial ones for the root
// (Values 4 §6.1.1).
func (s *Style) fontView() *Style {
	return &Style{ctx: s.ctx, parent: s.parent, root: s.root, fontSize: s.parentFontSize()}
}

// isFontProp reports whether p is a font-* property other than font-size.
func isFontProp(p Prop) bool {
	n := p.Name()
	return len(n) > 5 && n[:5] == "font-" && p != pFontSize
}

func (s *Style) fontWeightValue(v value) (float64, bool) {
	c := v.cursor()
	c.ws()
	if c.kind() == css.Ident {
		id, _ := c.ident()
		if !c.done() {
			return 0, false
		}
		switch id {
		case "normal":
			return 400, true
		case "bold":
			return 700, true
		case "bolder", "lighter":
			w := 400.0
			if s.parent != nil {
				w = s.parent.fontWeight
			}
			if id == "bolder" {
				switch {
				case w < 350:
					return 400, true
				case w < 550:
					return 700, true
				case w < 900:
					return 900, true
				}
				return w, true
			}
			switch {
			case w < 100:
				return w, true
			case w < 550:
				return 100, true
			case w < 750:
				return 400, true
			}
			return 700, true
		}
		return 0, false
	}
	r, ok, isFn := s.fontView().numeric(c)
	if !ok || !c.done() || r.kind != dkNum || r.hasPct || !r.plain() {
		return 0, false
	}
	x := r.v
	if math.IsNaN(x) {
		x = 1
	}
	if !isFn && (x < 1 || x > 1000) {
		return 0, false
	}
	return math.Max(1, math.Min(1000, x)), true
}

func (s *Style) fontStyleValue(v value) (string, bool) {
	c := v.cursor()
	id, ok := c.ident()
	if !ok {
		return "", false
	}
	switch id {
	case "normal", "italic":
		return id, c.done()
	case "oblique":
		if c.done() {
			return "oblique", true
		}
		r, ok, isFn := s.fontView().numeric(c)
		if !ok || !c.done() || r.kind != dkAng || r.hasPct || !r.plain() {
			return "", false
		}
		if r.v < -90 || r.v > 90 {
			// A literal outside the range is invalid; a calculation is clamped
			// (Fonts 4, font-style).
			if !isFn {
				return "", false
			}
			r.v = math.Max(-90, math.Min(90, r.v))
		}
		if r.v == 0 {
			return "normal", true
		}
		return "oblique " + fmtNum(r.v) + "deg", true
	}
	return "", false
}

// fontFamilyValue validates a comma-separated family list and reports it with
// unquoted names where they are valid identifier sequences and quoted
// otherwise (CSSOM serialization of a font-family value).
func fontFamilyValue(v value) (string, bool) {
	t := v.t
	var parts []string
	ok := true
	any := false
	t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		any = true
		lo, hi = t.TrimWS(lo, hi)
		if lo >= hi {
			ok = false
			return false
		}
		if t.Kind(lo) == css.String && t.SkipWS(lo+1, hi) >= hi {
			parts = append(parts, familyName(t.Value(lo)))
			return true
		}
		var names []string
		for i := lo; i < hi; i++ {
			switch t.Kind(i) {
			case css.Whitespace:
			case css.Ident:
				names = append(names, css.SerializeIdent(t.Value(i)))
			default:
				ok = false
				return false
			}
		}
		parts = append(parts, strings.Join(names, " "))
		return true
	})
	if !ok || !any || v.t.Kind(v.hi-1) == css.Comma {
		return "", false
	}
	return strings.Join(parts, ", "), true
}

func (s *Style) lineHeightValue(v value) (string, bool) {
	c := v.cursor()
	c.ws()
	if c.kind() == css.Ident {
		id, _ := c.ident()
		return id, id == "normal" && c.done()
	}
	r, ok, _ := s.numeric(c)
	if !ok || !c.done() {
		return "", false
	}
	switch {
	case r.kind == dkNum && r.plain():
		if r.v < 0 {
			return "", false
		}
		return fmtNum(finite(r.v)), true
	case r.pctOnly():
		if r.pct < 0 {
			return "", false
		}
		return pxString(finite(r.pct) * s.fontSize / 100), true
	case r.kind == dkLen && !r.opaque():
		if r.v < 0 && !r.hasPct {
			return "", false
		}
		return pxString(math.Max(0, finite(r.v)+finite(r.pct)*s.fontSize/100)), true
	}
	return "", false
}

func (s *Style) overflowValue(p Prop, v value) (string, bool) {
	own, ok := keywordValue(v, "visible hidden clip scroll auto")
	if !ok {
		return "", false
	}
	// If one axis is neither visible nor clip, a visible axis computes to auto
	// (Overflow 3 §3.1); clip stays.
	other := pOverflowY
	if p == pOverflowY {
		other = pOverflowX
	}
	o := "visible"
	if i, ok := s.last[other]; ok {
		if r := s.resolveHist(i, false, false); r.kind == resValue {
			if ov, ok := keywordValue(r.e.v, "visible hidden clip scroll auto"); ok {
				o = ov
			}
		}
	}
	scrolls := func(x string) bool { return x != "visible" && x != "clip" }
	if scrolls(o) && own == "visible" {
		return "auto", true
	}
	return own, true
}

// clipValue accepts auto and rect() with four lengths or auto (Masking 1 §6.1).
func (s *Style) clipValue(v value) (string, bool) {
	c := v.cursor()
	c.ws()
	if c.kind() == css.Ident {
		id, _ := c.ident()
		return id, id == "auto" && c.done()
	}
	if c.kind() != css.Function || !asciiEq(c.t.Value(c.i), "rect") {
		return "", false
	}
	lo, hi := c.t.Inner(c.i)
	end := c.t.Next(c.i)
	var args []string
	inner := &cur{t: c.t, i: lo, hi: hi}
	for !inner.done() {
		if len(args) > 0 && inner.comma() {
			inner.ws()
		}
		if id, ok := peekIdent(inner); ok {
			inner.ident()
			if id != "auto" {
				return "", false
			}
			args = append(args, "auto")
			continue
		}
		r, ok, _ := s.numeric(inner)
		if !ok {
			if inner.kind() == css.Number && inner.t.Number(inner.i) == 0 {
				inner.i++
				args = append(args, "0px")
				continue
			}
			return "", false
		}
		if r.kind != dkLen || r.hasPct {
			return "", false
		}
		args = append(args, pxString(finite(r.v)))
	}
	c.i = end
	if len(args) != 4 || !c.done() {
		return "", false
	}
	return "rect(" + strings.Join(args, ", ") + ")", true
}

// initFontSize resolves the computed font-size when the style is built.
func (s *Style) initFontSize() {
	s.mono = s.monospaceOnly()
	s.fontSize = s.basisFontSize()
	r := s.resolve(pFontSize)
	switch r.kind {
	case resInitial:
		s.fontSize = s.ctx.defaultFS()
		if s.mono {
			s.fontSize *= monoRatio
		}
	case resValue:
		if v, ok := s.effective(pFontSize, r.e); ok {
			if px, ok := s.fontSizeValue(v); ok {
				s.fontSize = px
				return
			}
		}
	}
}

// initColor resolves the computed color when the style is built.
func (s *Style) initColor() {
	if s.parent != nil {
		s.color = s.parent.color
	} else {
		s.color = s.systemColor("canvastext")
	}
	r := s.resolve(pColor)
	switch r.kind {
	case resInitial:
		s.color = s.systemColor("canvastext")
	case resValue:
		v, ok := s.effective(pColor, r.e)
		if !ok {
			return
		}
		c := v.cursor()
		if col, ok := s.colorCtx().parseColor(c); ok && c.done() {
			s.color = col
		}
	}
}

func (s *Style) systemColor(name string) Color {
	tab := systemLight
	if s.ctx.dark() {
		tab = systemDark
	}
	return rgb8(tab[name])
}

// initFontWeight resolves the computed font-weight when the style is built:
// bolder and lighter are relative to the parent's, and holding the number
// keeps inheritance from walking the parent chain.
func (s *Style) initFontWeight() {
	s.fontWeight = 400
	if s.parent != nil {
		s.fontWeight = s.parent.fontWeight
	}
	r := s.resolve(pFontWeight)
	switch r.kind {
	case resInitial:
		s.fontWeight = 400
	case resValue:
		if v, ok := s.effective(pFontWeight, r.e); ok {
			if w, ok := s.fontWeightValue(v); ok {
				s.fontWeight = w
			}
		}
	}
}

// familyName reports a quoted family name without quotes when every word in it
// is an identifier and the name is not a keyword that would change meaning
// (a generic family or a CSS-wide keyword); otherwise it stays quoted.
func familyName(name string) string {
	words := splitSpace(name)
	if len(words) == 0 || strings.Contains(name, "  ") || name[0] == ' ' || name[len(name)-1] == ' ' {
		return css.SerializeString(name)
	}
	if len(words) == 1 {
		switch asciiLower(name) {
		case "serif", "sans-serif", "cursive", "fantasy", "monospace", "system-ui", "ui-serif", "ui-sans-serif",
			"ui-monospace", "ui-rounded", "math", "emoji", "fangsong", "inherit", "initial", "unset", "default", "revert", "revert-layer":
			return css.SerializeString(name)
		}
	}
	for _, w := range words {
		if css.SerializeIdent(w) != w || w[0] >= '0' && w[0] <= '9' || w[0] == '-' && len(w) > 1 && w[1] >= '0' && w[1] <= '9' {
			return css.SerializeString(name)
		}
	}
	return name
}

// timeValue computes a comma-separated list of <time> values in seconds.
func (s *Style) timeValue(v value, auto, nonNeg bool) (string, bool) {
	var parts []string
	ok := true
	v.t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		c := &cur{t: v.t, i: lo, hi: hi}
		if id, isID := peekIdent(c); isID && auto {
			c.ident()
			if id != "auto" || !c.done() {
				ok = false
				return false
			}
			parts = append(parts, "auto")
			return true
		}
		r, good, _ := s.numeric(c)
		if !good || !c.done() || r.kind != dkTime || r.hasPct || !r.plain() || nonNeg && r.v < 0 {
			ok = false
			return false
		}
		parts = append(parts, fmtNum(finite(r.v))+"s")
		return true
	})
	if !ok || len(parts) == 0 || v.t.Kind(v.hi-1) == css.Comma {
		return "", false
	}
	return strings.Join(parts, ", "), true
}

// integerValue computes <integer> (or auto): calculations round half up (Values 4 §10.12).
func (s *Style) integerValue(v value, auto bool) (string, bool) {
	c := v.cursor()
	if id, ok := peekIdent(c); ok {
		c.ident()
		return id, auto && id == "auto" && c.done()
	}
	c.ws()
	literal := c.kind() == css.Number
	if literal && !c.t.IsInteger(c.i) {
		return "", false
	}
	r, ok, _ := s.numeric(c)
	if !ok || !c.done() || r.kind != dkNum || r.hasPct || !r.plain() {
		return "", false
	}
	x := math.Floor(finite(r.v) + 0.5)
	return fmtNum(x), true
}

// shadowValue computes box-shadow and text-shadow: none, or a list of shadows,
// each as the color (currentcolor resolved), the offsets, blur and spread in
// px, then inset (Backgrounds 3 §7.1, CSS Text Decoration 3 §4.1, CSSOM
// serialization of the computed value).
func (s *Style) shadowValue(v value, box bool) (string, bool) {
	if id, ok := keywordValue(v, "none"); ok {
		return id, true
	}
	var layers []string
	bad := false
	v.t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		c := &cur{t: v.t, i: lo, hi: hi}
		var lens []float64
		col := ""
		inset := false
		for !c.done() {
			save := c.i
			if id, ok := peekIdent(c); ok {
				switch {
				case id == "inset" && box && !inset:
					c.ident()
					inset = true
					continue
				case id == "currentcolor" && col == "":
					c.ident()
					col = s.color.String()
					continue
				}
			}
			if c.kind() == css.Number && c.t.Number(c.i) == 0 && len(lens) < 4 {
				c.i++
				lens = append(lens, 0)
				continue
			}
			if r, ok, _ := s.numeric(c); ok && len(lens) < 4 {
				if r.kind != dkLen || r.hasPct || !r.plain() {
					bad = true
					return false
				}
				lens = append(lens, finite(r.v))
				continue
			}
			c.i = save
			if col == "" {
				if k, ok := s.colorCtx().parseColor(c); ok {
					col = k.String()
					continue
				}
			}
			bad = true
			return false
		}
		max := 3
		if box {
			max = 4
		}
		if len(lens) < 2 || len(lens) > max || (len(lens) > 2 && lens[2] < 0) {
			bad = true
			return false
		}
		if col == "" {
			col = s.color.String()
		}
		parts := []string{col}
		for _, l := range lens {
			parts = append(parts, pxString(l))
		}
		if inset {
			parts = append(parts, "inset")
		}
		layers = append(layers, strings.Join(parts, " "))
		return true
	})
	if bad || len(layers) == 0 {
		return "", false
	}
	return strings.Join(layers, ", "), true
}
