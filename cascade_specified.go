package onehtml

import "recursiveai.org/go/onehtml/internal/style"

// SpecifiedKind says how the winning declaration of a property specified its
// value.
type SpecifiedKind uint8

// The ways a declaration can specify a value.
const (
	// SpecifiedNone means no declaration won: the value is the property's
	// initial value, or the parent's for an inherited property.
	SpecifiedNone SpecifiedKind = iota
	// SpecifiedValue is an ordinary value.
	SpecifiedValue
	// SpecifiedSystemColor is a single system color keyword (CSS Color 4
	// section 6.2, deprecated names included); [Specified.SystemColor] names it.
	SpecifiedSystemColor
	// SpecifiedCurrentColor is the keyword currentcolor.
	SpecifiedCurrentColor
	// SpecifiedCSSWide is a CSS-wide keyword; [Specified.Keyword] names it.
	SpecifiedCSSWide
)

// Specified describes how the winning declaration of a property specified its
// value, which the computed value cannot say: color: CanvasText and
// color: inherit can compute to the same color, but forced colors keep the
// first and replace the second (CSS Color Adjust 1 section 3.1). The zero
// value is [SpecifiedNone].
type Specified struct {
	Kind SpecifiedKind
	// Keyword is the CSS-wide keyword for SpecifiedCSSWide, in lower case:
	// "initial", "inherit", "unset", "revert" or "revert-layer". A rollback
	// keyword reports as itself although the value comes from the declaration
	// it fell back to.
	Keyword string
	// SystemColor is the keyword for SpecifiedSystemColor, in lower case
	// ("canvastext").
	SystemColor string
	// Origin is the origin of the winning declaration. Presentational hints
	// and style attributes are author declarations.
	Origin Origin
	// Important is set when the winning declaration is !important.
	Important bool
	// Forced is set when forced colors mode replaced the value this declaration
	// gave (CSS Color Adjust 1 section 3.1). Specified describes the declaration
	// as the author wrote it either way, so color: CanvasText reads as a system
	// color whether or not forcing then changed it.
	Forced bool
}

// Specified says how the winning declaration of a longhand property, given by
// its lower-case name, specified its value. A logical property reads through
// the writing mode. The result is [SpecifiedNone] for a shorthand (ask for its
// longhands), a custom property, an unknown name, a property nothing declares,
// and a var() that is invalid at computed-value time; a var() that is valid
// reports what it substituted to. Reading is a short lookup that allocates
// nothing unless a var() has to be substituted. A nil or zero ComputedStyle
// gives the zero Specified.
func (c *ComputedStyle) Specified(name string) Specified {
	if c == nil || c.st == nil {
		return Specified{}
	}
	p, ok := style.Lookup(name)
	if !ok {
		return Specified{}
	}
	sp := c.st.Specified(p)
	out := Specified{Keyword: sp.Keyword, SystemColor: sp.SystemColor, Important: sp.Important, Forced: sp.Forced}
	switch sp.Kind {
	case style.SpecValue:
		out.Kind = SpecifiedValue
	case style.SpecSystemColor:
		out.Kind = SpecifiedSystemColor
	case style.SpecCurrentColor:
		out.Kind = SpecifiedCurrentColor
	case style.SpecCSSWide:
		out.Kind = SpecifiedCSSWide
	default:
		return Specified{Forced: sp.Forced}
	}
	out.Origin = Origin(sp.Origin())
	return out
}
