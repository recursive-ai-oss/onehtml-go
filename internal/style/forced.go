package style

import (
	"recursiveai.org/go/onehtml/internal/css"
)

// The emulation palettes of CSS Color Adjust 1 section 5.2, as light and dark
// pairs. Keywords the section leaves unadjusted (Mark, MarkText) and those it
// does not list keep their ordinary values.
const forcedPaletteData = `accentcolor ffffff/000000 accentcolortext 000000/ffffff activetext 00009f/ffff00
buttonborder 000000/ffffff buttonface ffffff/000000 buttontext 000000/ffffff canvas ffffff/000000
canvastext 000000/ffffff field ffffff/000000 fieldtext 000000/ffffff graytext 600000/3ff23f
highlight 37006e/1aebff highlighttext ffffff/000000 linktext 00009f/ffff00 selecteditem 37006e/1aebff
selecteditemtext ffffff/000000 visitedtext 00009f/ffff00`

var forcedLight, forcedDark = map[string][4]uint8{}, map[string][4]uint8{}

func init() {
	f := splitSpace(replaceNewlines(forcedPaletteData))
	for i := 0; i+1 < len(f); i += 2 {
		v := f[i+1]
		for j := 0; j < len(v); j++ {
			if v[j] == '/' {
				forcedLight[f[i]], forcedDark[f[i]] = hex2rgba(v[:j]), hex2rgba(v[j+1:])
			}
		}
	}
}

// systemColor resolves a system color keyword (lower case) under the context's
// palette and the used color scheme. It reports false for a name that is not a
// system color. A nil context gives the built-in palette.
func (c *Context) systemColor(name string, dark bool) (Color, bool) {
	if c != nil {
		if v, ok := c.SystemColors[name]; ok {
			return v, true
		}
		if t, dep := deprecatedTarget[name]; dep && (len(c.SystemColors) > 0 || c.ForcedColors) {
			return c.systemColor(t, dark) // the target is never deprecated itself
		}
		if c.ForcedColors {
			tab := forcedLight
			if dark {
				tab = forcedDark
			}
			if v, ok := tab[name]; ok {
				return rgba8(v), true
			}
		}
	}
	tab := systemLight
	if dark {
		tab = systemDark
	}
	v, ok := tab[name]
	return rgba8(v), ok
}

// forcedCtx reports whether the style is in forced colors mode: the context
// asks for it and forced-color-adjust is auto on the element. preserve-parent-color
// behaves as none here, because color inherits the parent's forced value anyway.
func (s *Style) forcedCtx() bool {
	return s.ctx != nil && s.ctx.ForcedColors && s.GetProp(pForcedColorAdjust) == "auto"
}

// uaImportantGroup is the cascade group of important user agent declarations
// (the last of the origin and importance levels in ascending precedence).
const uaImportantGroup int32 = 5

// forcedColorProps are the color properties of section 3.1 that compute to a
// system color, each by its longhands.
var forcedColorProps = [...]string{
	"color", "border-top-color", "border-right-color", "border-bottom-color", "border-left-color",
	"outline-color", "column-rule-color", "row-rule-color", "text-decoration-color",
	"text-emphasis-color", "caret-color", "fill", "stroke", "flood-color", "lighting-color",
	"stop-color", "-webkit-text-fill-color", "-webkit-text-stroke-color",
}

// forcedGroup is the cascade group of a value forcing put above everything the
// cascade gave; Specified looks through it to the declaration the author wrote.
const forcedGroup int32 = 1 << 20

// forcedPush records a forced value above everything the cascade gave.
func (s *Style) forcedPush(p Prop, text string) {
	v, ok := textValue(text)
	if !ok {
		return
	}
	d := &Declaration{Prop: p, Group: forcedGroup, val: v}
	s.push(p, hentry{d: d, v: v})
}

// cascadedValue is the value the cascade settled on for p, when it has one of
// its own (not inherited, initial or a CSS-wide keyword).
func (s *Style) cascadedValue(p Prop) (value, bool) {
	r := s.resolve(p)
	if r.kind != resValue {
		return value{}, false
	}
	return s.effective(p, r.e)
}

// fillStartsInitial reports whether p takes its initial value here: the
// cascade says initial, or nothing is cascaded on the root, so there is no
// parent to inherit from. An element that inherits keeps its parent's value,
// which was forced there if it needed to be.
func (s *Style) fillStartsInitial(p Prop) bool {
	r := s.resolve(p)
	return r.kind == resInitial || r.kind == resInherit && s.parent == nil
}

var pFill = mustProp("fill")

// inheritsPlainColor reports whether the inherited property p takes, from the
// nearest ancestor that gives it a value, a plain color rather than a system
// color. A parent that is itself forced has been adjusted already, so only
// colors that came through an element opted out with forced-color-adjust can
// need forcing here: their computed value is not a system color (Color Adjust
// 1 section 3.1).
func (s *Style) inheritsPlainColor(p Prop) bool {
	if s.parent == nil || s.parent.forcedCtx() {
		return false
	}
	for a := s.parent; a != nil; a = a.parent {
		r := a.resolve(p)
		switch r.kind {
		case resInherit:
			continue
		case resInitial:
			return p == pFill // black, unlike the initial color, caret or stroke
		}
		v, ok := a.effective(p, r.e)
		if !ok || isSystemColor(v) {
			return false
		}
		c := v.cursor()
		_, ok = a.colorCtx().parseColor(c)
		return ok && c.done()
	}
	return false
}

// isSystemColor reports whether v is a single system color keyword or
// currentcolor, which forcing leaves alone.
func isSystemColor(v value) bool {
	if v.hi != v.lo+1 || v.t.Kind(v.lo) != css.Ident {
		return false
	}
	name := asciiLower(v.t.Value(v.lo))
	_, sys := systemLight[name]
	return sys || name == "currentcolor"
}

// hasURL reports whether the value contains a url().
func hasURL(v value) bool {
	for i := v.lo; i < v.hi; i++ {
		if k := v.t.Kind(i); k == css.URL || k == css.Function && isURLFunction(v.t, i) {
			return true
		}
	}
	return false
}

// forceColors applies the part of forced colors mode that does not depend on
// the element's own color (CSS Color Adjust 1 section 3.1): shadows and
// images drop out, and every color that is not a system color becomes one.
func (s *Style) forceColors() {
	s.forcedPush(pColorScheme, "light dark")
	for _, n := range [...]string{"box-shadow", "text-shadow"} {
		if p, ok := Lookup(n); ok {
			s.forcedPush(p, "none")
		}
	}
	for _, n := range [...]string{"scrollbar-color", "accent-color"} {
		if p, ok := Lookup(n); ok {
			s.forcedPush(p, "auto")
		}
	}
	if v, ok := s.cascadedValue(pBackgroundImage); ok && !hasURL(v) {
		s.forcedPush(pBackgroundImage, "none")
	}
	cc := s.colorCtx()
	for _, n := range forcedColorProps {
		p, ok := Lookup(n)
		if !ok {
			continue
		}
		// A system color the author wrote stays, whatever its importance or
		// origin; currentcolor follows the element's own, forced, color.
		if k := s.Specified(p).Kind; k == SpecSystemColor || k == SpecCurrentColor {
			continue
		}
		v, ok := s.cascadedValue(p)
		if !ok && p.Inherited() && s.resolve(p).kind == resInherit && s.inheritsPlainColor(p) {
			s.forcedPush(p, "CanvasText")
			continue
		}
		if !ok && n == "fill" && s.fillStartsInitial(p) {
			// The initial fill is black, a color like any other, so it is
			// forced too; stroke starts as none, which is not a color.
			s.forcedPush(p, "CanvasText")
			continue
		}
		if !ok || isSystemColor(v) {
			continue
		}
		c := v.cursor()
		if _, ok := cc.parseColor(c); !ok || !c.done() {
			continue // auto, none, a paint server: not a plain color
		}
		s.forcedPush(p, "CanvasText")
	}
}

// opposites pairs each text system color with the background it sits on
// (CSS Color 4 section 6.2); any other keyword pairs with Canvas.
var opposites = [...][2]string{
	{"canvastext", "canvas"}, {"buttontext", "buttonface"}, {"fieldtext", "field"},
	{"highlighttext", "highlight"}, {"marktext", "mark"}, {"selecteditemtext", "selecteditem"},
	{"accentcolortext", "accentcolor"},
}

// forceBackground forces background-color to the color opposite the element's
// own, keeping its alpha so transparent backgrounds stay transparent. It runs
// once color is known.
func (s *Style) forceBackground() {
	if s.transparentBox {
		s.forcedPush(pBackgroundColor, "transparent")
		return
	}
	v, ok := s.cascadedValue(pBackgroundColor)
	if !ok || isSystemColor(v) {
		return
	}
	cc := s.colorCtx()
	c := v.cursor()
	col, ok := cc.parseColor(c)
	if !ok || !c.done() || col.Alpha == 0 {
		return // a transparent background stays transparent
	}
	bg := "canvas"
	for _, o := range opposites {
		if t, ok := s.ctx.systemColor(o[0], s.dark); ok && t == s.color {
			bg = o[1]
			break
		}
	}
	out, _ := s.ctx.systemColor(bg, s.dark)
	out.Alpha *= col.Alpha
	s.forcedPush(pBackgroundColor, out.String())
}
