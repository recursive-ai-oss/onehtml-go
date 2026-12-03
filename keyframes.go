package onehtml

import (
	"slices"
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml/internal/css"
	"recursiveai.org/go/onehtml/internal/style"
)

// @keyframes rules (CSS Animations 1, section 3): collecting them while the
// style sources are read, choosing the rule a name refers to, and describing
// what an element's animations are made of. The library runs no clock and
// interpolates nothing.

// KeyframesRule is the winning @keyframes rule of a name; see
// [Styles.Keyframes].
type KeyframesRule struct {
	// Name is the keyframes name, unescaped; a string and an identifier that
	// spell the same name are one name. Names are case-sensitive.
	Name string
	// Prefixed is true for an @-webkit-keyframes rule, the alias the
	// Compatibility Standard defines.
	Prefixed bool
	// Blocks has one entry for each selector of each keyframe block, in the order
	// written. A block whose selector list holds an invalid selector is not here.
	Blocks []KeyframeBlock
	// Origin is the origin of the style sheet that holds the rule.
	Origin Origin
	// Layer is the cascade layer the rule is in, as a dotted path, or "" for
	// the unlayered rules.
	Layer string

	sig string // what the rule says, to tell whether a rule changed
}

// KeyframeBlock is one keyframe selector of a rule and the declarations of its
// block.
type KeyframeBlock struct {
	// Offset is the selector as a number from 0 to 1: "from" is 0 and "to" is 1.
	Offset float64
	// TimingFunction and Composition are the block's own animation-timing-function
	// and animation-composition as written, or "" when it sets none.
	TimingFunction, Composition string
	// Declarations are the block's valid declarations that are not !important,
	// in the order written, with shorthands split into longhands. The animation
	// properties other than the two above have no effect in a block and are
	// left out.
	Declarations []KeyframeDeclaration

	decls []*style.Declaration
	// customs are the block's custom property declarations.
	customs []*style.Declaration
}

// KeyframeDeclaration is one declaration of a keyframe block.
type KeyframeDeclaration struct {
	// Property is the lower-case property name.
	Property string
	// Value is the specified text of the value with its white space trimmed.
	Value string
	// UsesVar is true when the value holds var(). A shorthand with var() is not
	// split: its longhands are known only for an element.
	UsesVar bool
}

// kfRule is a keyframes rule as the cascade collects it.
type kfRule struct {
	KeyframesRule
	set   *ruleSet
	layer *layerNode
	order int
}

var cssWideNames = map[string]bool{
	"none": true, "initial": true, "inherit": true, "unset": true, "revert": true, "revert-layer": true, "default": true,
}

// keyframes records the @keyframes rule at node n (CSS Animations 1,
// section 3). A rule with no valid name, or inside a style rule, does not
// exist.
func (b *builder) keyframes(n int, prefixed bool, layer *layerNode) {
	sh := b.sh
	t := sh.Tokens
	lo, hi := sh.Prelude(n)
	lo, hi = t.TrimWS(lo, hi)
	if lo >= hi || hi != t.Next(lo) {
		return
	}
	var name string
	switch t.Kind(lo) {
	case css.String:
		name = t.Value(lo)
	case css.Ident:
		name = t.Value(lo)
		if cssWideNames[css.ASCIILower(name)] {
			return
		}
	default:
		return
	}
	if sh.Nodes[n].Block == css.None {
		return
	}
	r := &kfRule{set: b.set, layer: layer, order: len(b.set.kfs)}
	r.Name, r.Prefixed, r.Origin = name, prefixed, b.set.origin
	for c := range sh.Children(n) {
		if sh.Nodes[c].Kind != css.NodeQualifiedRule {
			continue
		}
		offsets, ok := keyframeSelectors(t, sh, c)
		if !ok {
			continue
		}
		var blk KeyframeBlock
		for d := range sh.Children(c) {
			if sh.Nodes[d].Kind == css.NodeDeclaration {
				blk.addDeclaration(sh, d)
			}
		}
		for _, off := range offsets {
			x := blk
			x.Offset = off
			r.Blocks = append(r.Blocks, x)
		}
	}
	r.sig = r.signature()
	b.set.kfs = append(b.set.kfs, r)
}

// keyframeSelectors parses the selector list of a keyframe block: from, to or
// a percentage from 0 to 100, separated by commas. One bad selector makes the
// list invalid.
func keyframeSelectors(t *css.Tokens, sh *css.Sheet, n int) ([]float64, bool) {
	lo, hi := sh.Prelude(n)
	lo, hi = t.TrimWS(lo, hi)
	if lo >= hi {
		return nil, false
	}
	var out []float64
	ok := true
	t.SplitComma(lo, hi, func(a, z int) bool {
		a, z = t.TrimWS(a, z)
		if a >= z || t.Next(a) != z {
			ok = false
			return false
		}
		switch t.Kind(a) {
		case css.Ident:
			switch css.ASCIILower(t.Value(a)) {
			case "from":
				out = append(out, 0)
			case "to":
				out = append(out, 1)
			default:
				ok = false
			}
		case css.Percentage:
			v := t.Number(a)
			if !(v >= 0 && v <= 100) {
				ok = false
			} else {
				out = append(out, v/100)
			}
		default:
			ok = false
		}
		return ok
	})
	if !ok {
		return nil, false
	}
	// A trailing comma is a syntax error, though the splitter reports no part for it.
	if z := hi - 1; z >= lo && t.Kind(z) == css.Comma {
		return nil, false
	}
	return out, true
}

// addDeclaration adds declaration node d of a keyframe block: its own timing
// function and composition are kept apart, other animation properties and
// !important declarations are ignored, and invalid ones were never valid.
func (b *KeyframeBlock) addDeclaration(sh *css.Sheet, d int) {
	name := css.ASCIILower(sh.NodeName(d))
	dec, ok := style.FromNode(sh, d)
	if ok && !dec.Important && dec.Custom != "" {
		// Kept apart: only a registered custom property can animate, and
		// which ones are registered is known when an element resolves.
		b.customs = append(b.customs, dec)
		return
	}
	if !ok || dec.Important {
		return
	}
	switch name {
	case "animation-timing-function":
		if validTimingList(dec.Text()) {
			b.TimingFunction = dec.Text()
		}
		return
	case "animation-composition":
		if validCompositionList(dec.Text()) {
			b.Composition = dec.Text()
		}
		return
	}
	if strings.HasPrefix(name, "animation") || strings.HasPrefix(name, "-webkit-animation") {
		return
	}
	b.decls = append(b.decls, dec)
	if ex := dec.Expansion(); ex != nil {
		for _, l := range ex {
			b.Declarations = append(b.Declarations, KeyframeDeclaration{Property: l.Prop.Name(), Value: l.Text})
		}
		return
	}
	b.Declarations = append(b.Declarations, KeyframeDeclaration{Property: dec.Name(), Value: dec.Text(), UsesVar: dec.HasVar()})
}

// signature is a string that is equal for two rules exactly when they say the
// same.
func (r *KeyframesRule) signature() string {
	var sb strings.Builder
	if r.Prefixed {
		sb.WriteString("p;")
	}
	for _, b := range r.Blocks {
		sb.WriteString("[")
		sb.WriteString(formatOffset(b.Offset))
		sb.WriteString("|")
		sb.WriteString(b.TimingFunction)
		sb.WriteString("|")
		sb.WriteString(b.Composition)
		for _, d := range b.Declarations {
			sb.WriteString("|")
			sb.WriteString(d.Property)
			sb.WriteString(":")
			sb.WriteString(d.Value)
		}
		for _, d := range b.customs {
			sb.WriteString("|" + d.Name() + ":" + d.Text())
		}
		sb.WriteString("]")
	}
	return sb.String()
}

func formatOffset(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }

// keyframes finds the winning rule of every name once: the later origin wins,
// then the higher layer (unlayered rules are above all layers), then the later
// rule (Cascade 5, section 6.4, applied to rules the way CSS Animations 1,
// section 3, asks for).
func (e *engine) keyframeRules() map[string]*kfRule {
	e.kfOnce.Do(func() {
		type rank struct{ set, layer, order int }
		best := map[string]rank{}
		e.kf = map[string]*kfRule{}
		for si, rs := range e.sets {
			for _, r := range rs.kfs {
				k := rank{si, int(rs.layerRank(r.layer, false)), r.order}
				if old, ok := best[r.Name]; ok && (old.set > k.set || old.set == k.set && (old.layer > k.layer || old.layer == k.layer && old.order > k.order)) {
					continue
				}
				best[r.Name] = k
				e.kf[r.Name] = r
			}
		}
		for _, r := range e.kf {
			r.Layer = r.layer.path()
		}
	})
	return e.kf
}

// Keyframes returns the @keyframes rule the name refers to: the winning rule
// of the name among every rule the style sources hold, those inside @media,
// @supports and @layer included when they apply. The later rule of a name wins
// within an origin and layer, an unlayered rule beats a layered one, and the
// author origin beats the user origin. It reports false when no rule has the
// name. The result is shared; do not change it.
func (s *Styles) Keyframes(name string) (*KeyframesRule, bool) {
	if !s.ok() {
		return nil, false
	}
	r, ok := s.eng.keyframeRules()[name]
	if !ok {
		return nil, false
	}
	return &r.KeyframesRule, true
}

// ChangedKeyframes returns the names of the keyframes rules whose winning
// definition differs between prev and s, sorted: a name that gained a rule,
// lost it, or has a rule that says something else. Use it after
// [Styles.Restyle], with the styles from before the edit, to know which
// animations to restart. Styles of a different context compare as they are.
func (s *Styles) ChangedKeyframes(prev *Styles) []string {
	var a, b map[string]*kfRule
	if s.ok() {
		a = s.eng.keyframeRules()
	}
	if prev.ok() {
		b = prev.eng.keyframeRules()
	}
	var out []string
	for name, r := range a {
		if o, ok := b[name]; !ok || o.sig != r.sig {
			out = append(out, name)
		}
	}
	for name := range b {
		if _, ok := a[name]; !ok {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// validTimingList checks a list of <easing-function>s (CSS Easing 2).
func validTimingList(text string) bool {
	t, err := css.Tokenize(text, nil)
	if err != nil {
		return false
	}
	ok, n := true, 0
	t.SplitComma(0, len(t.Toks), func(lo, hi int) bool {
		lo, hi = t.TrimWS(lo, hi)
		n++
		ok = lo < hi && t.Next(lo) == hi && validEasing(t, lo)
		return ok
	})
	return ok && n > 0
}

func validEasing(t *css.Tokens, i int) bool {
	switch t.Kind(i) {
	case css.Ident:
		switch css.ASCIILower(t.Value(i)) {
		case "linear", "ease", "ease-in", "ease-out", "ease-in-out", "step-start", "step-end":
			return true
		}
		return false
	case css.Function:
		lo, hi := t.Inner(i)
		var args [][2]int
		t.SplitComma(lo, hi, func(a, z int) bool {
			a, z = t.TrimWS(a, z)
			args = append(args, [2]int{a, z})
			return true
		})
		one := func(a [2]int) bool { return a[0] < a[1] && t.Next(a[0]) == a[1] }
		switch css.ASCIILower(t.Value(i)) {
		case "cubic-bezier":
			if len(args) != 4 {
				return false
			}
			for k, a := range args {
				if !one(a) || t.Kind(a[0]) != css.Number {
					return false
				}
				if v := t.Number(a[0]); k%2 == 0 && (v < 0 || v > 1) {
					return false
				}
			}
			return true
		case "steps":
			if len(args) < 1 || len(args) > 2 || !one(args[0]) || t.Kind(args[0][0]) != css.Number || !t.IsInteger(args[0][0]) {
				return false
			}
			steps := t.Number(args[0][0])
			jump := "jump-end"
			if len(args) == 2 {
				if !one(args[1]) || t.Kind(args[1][0]) != css.Ident {
					return false
				}
				jump = css.ASCIILower(t.Value(args[1][0]))
			}
			switch jump {
			case "jump-start", "jump-end", "jump-both", "start", "end":
				return steps >= 1
			case "jump-none":
				return steps >= 2
			}
			return false
		case "linear":
			// linear(<number> <percentage>{0,2}, ...) with at least two stops.
			if len(args) < 2 {
				return false
			}
			for _, a := range args {
				if a[0] >= a[1] || t.Kind(a[0]) != css.Number {
					return false
				}
			}
			return true
		}
	}
	return false
}

// validCompositionList checks a list of <composite-operation>s (CSS Animations 2).
func validCompositionList(text string) bool {
	t, err := css.Tokenize(text, nil)
	if err != nil {
		return false
	}
	ok, n := true, 0
	t.SplitComma(0, len(t.Toks), func(lo, hi int) bool {
		lo, hi = t.TrimWS(lo, hi)
		n++
		ok = false
		if lo < hi && t.Next(lo) == hi && t.Kind(lo) == css.Ident {
			switch css.ASCIILower(t.Value(lo)) {
			case "replace", "add", "accumulate":
				ok = true
			}
		}
		return ok
	})
	return ok && n > 0
}
