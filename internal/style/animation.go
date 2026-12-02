package style

import (
	"strings"

	"recursiveai.org/go/onehtml/internal/css"
)

// expandAnimation expands the animation shorthand (CSS Animations 1,
// section 4.8): a comma-separated list of animations, each with its name,
// duration, timing function, delay, iteration count, direction, fill mode and
// play state in any order (the first time is the duration, the second the
// delay). Each longhand gets the list of what its animations gave it; a part an
// animation leaves out is the longhand's initial value.
func expandAnimation(p Prop, v value) ([]longval, bool) {
	const (
		name = iota
		duration
		timing
		delay
		count
		direction
		fill
		play
		nslots
	)
	slotProp := [nslots]string{"animation-name", "animation-duration", "animation-timing-function",
		"animation-delay-start", "animation-iteration-count", "animation-direction", "animation-fill-mode", "animation-play-state"}
	var lists [nslots][]string
	ok := true
	n := 0
	v.t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		n++
		var got [nslots]string
		var set [nslots]bool
		item := value{t: v.t, lo: lo, hi: hi}
		for _, c := range components(item) {
			i := c[0]
			slot := -1
			switch v.t.Kind(i) {
			case css.Dimension:
				if u := css.ASCIILower(v.t.Unit(i)); u == "s" || u == "ms" {
					slot = duration
					if set[duration] {
						slot = delay
					}
				}
			case css.Number:
				slot = count
			case css.String:
				slot = name
			case css.Function:
				switch css.ASCIILower(v.t.Value(i)) {
				case "cubic-bezier", "steps", "linear":
					slot = timing
				}
			case css.Ident:
				switch w := css.ASCIILower(v.t.Value(i)); w {
				case "linear", "ease", "ease-in", "ease-out", "ease-in-out", "step-start", "step-end":
					slot = timing
				case "infinite":
					slot = count
				case "normal", "reverse", "alternate", "alternate-reverse":
					slot = direction
				case "forwards", "backwards", "both":
					slot = fill
				case "running", "paused":
					slot = play
				case "none":
					slot = name
					if set[name] {
						slot = fill
					}
				default:
					slot = name
				}
			}
			if slot < 0 || set[slot] {
				ok = false
				return false
			}
			set[slot] = true
			got[slot] = v.t.Text(c[0], c[1])
		}
		for s := 0; s < nslots; s++ {
			text := got[s]
			if !set[s] {
				text = mustProp(slotProp[s]).Initial()
			}
			lists[s] = append(lists[s], text)
		}
		return true
	})
	if !ok || n == 0 {
		return nil, false
	}
	var out []longval
	for _, l := range p.leaves(nil) {
		slot := -1
		for s, nm := range slotProp {
			if l.Name() == nm {
				slot = s
			}
		}
		if slot < 0 {
			out = append(out, initialLong(l))
			continue
		}
		val, good := textValue(strings.Join(lists[slot], ", "))
		if !good {
			return nil, false
		}
		out = append(out, longval{l, val})
	}
	return out, true
}
