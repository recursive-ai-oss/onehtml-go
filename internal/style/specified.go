package style

import "recursiveai.org/go/onehtml/internal/css"

// SpecKind says how the winning declaration of a property specified its value.
type SpecKind uint8

// The ways a value can be specified.
const (
	// SpecNone: no declaration won, so the value is the initial one or the parent's.
	SpecNone SpecKind = iota
	// SpecValue: an ordinary value.
	SpecValue
	// SpecSystemColor: a single system color keyword.
	SpecSystemColor
	// SpecCurrentColor: the keyword currentcolor.
	SpecCurrentColor
	// SpecCSSWide: a CSS-wide keyword.
	SpecCSSWide
)

// Spec is the answer of Style.Specified.
type Spec struct {
	Kind SpecKind
	// Keyword is the CSS-wide keyword of SpecCSSWide, lower case.
	Keyword string
	// SystemColor is the keyword of SpecSystemColor, lower case.
	SystemColor string
	// Group is the cascade group of the declaration, from which the origin and
	// importance follow.
	Group     int32
	Important bool
	// Forced is set when forced colors replaced the value the declaration gave.
	Forced bool
}

// Origin is 0 for the user agent, 1 for the user and 2 for the author.
func (sp Spec) Origin() int { return int(groupOrigin(sp.Group)) }

func wideName(k cssWide) string {
	switch k {
	case wideInitial:
		return "initial"
	case wideInherit:
		return "inherit"
	case wideUnset:
		return "unset"
	case wideRevert:
		return "revert"
	}
	return "revert-layer"
}

// lowerIdent returns the canonical lower-case form of an identifier from a
// table keyed by lower-case names, without allocating.
func lowerIdent(tab map[string]string, id string) (string, bool) {
	var buf [32]byte
	if len(id) > len(buf) {
		return "", false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		buf[i] = c
	}
	n, ok := tab[string(buf[:len(id)])]
	return n, ok
}

// Specified reports how the winning declaration of the longhand p specified
// its value (a logical property reads through the writing mode). A shorthand
// has no declaration of its own and reports SpecNone, as does a property with
// no winning declaration; a var() that is invalid at computed-value time too.
// It does not allocate unless a var() has to be substituted.
func (s *Style) Specified(p Prop) Spec {
	wm, rtl := s.mode()
	p = physical(p, wm, rtl)
	idx, ok := s.last[p]
	if !ok {
		return Spec{}
	}
	// A value forcing pushed over the cascade is not the author's: describe
	// the declaration beneath it.
	forced := false
	for idx >= 0 && s.hist[idx].d.Group == forcedGroup {
		forced, idx = true, s.hist[idx].prev
	}
	if idx < 0 {
		return Spec{Forced: forced}
	}
	e := &s.hist[idx]
	sp := Spec{Forced: forced, Group: e.d.Group, Important: e.d.Important}
	kw := e.v.kw
	v := e.v
	if e.needsSubst() {
		if kw == wideNone && e.mayBeKeyword() && !e.pending {
			if sv, ok := s.substValue(e); ok {
				kw = sv.kw
			}
		}
		if kw == wideNone {
			ev, ok := s.effective(p, e)
			if !ok {
				return Spec{}
			}
			v = ev
		}
	}
	if kw != wideNone {
		sp.Kind, sp.Keyword = SpecCSSWide, wideName(kw)
		return sp
	}
	sp.Kind = SpecValue
	if v.hi == v.lo+1 && v.t.Kind(v.lo) == css.Ident {
		id := v.t.Value(v.lo)
		if n, ok := lowerIdent(systemName, id); ok {
			sp.Kind, sp.SystemColor = SpecSystemColor, n
		} else if asciiEq(id, "currentcolor") {
			sp.Kind = SpecCurrentColor
		}
	}
	return sp
}
