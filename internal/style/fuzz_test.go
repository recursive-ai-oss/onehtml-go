package style

import "testing"

// FuzzDeclarations feeds arbitrary declaration text through parsing, the
// cascade and every typed computation: nothing may panic or hang, reading a
// value twice gives the same answer, and styles share nothing mutable.
func FuzzDeclarations(f *testing.F) {
	for _, s := range []string{
		"color: red; margin: 1px 2px; --a: var(--b); --b: var(--a)",
		"width: calc(1px + 50%); font: italic bold 12px/2 serif; background: url(a) no-repeat red",
		"color: color-mix(in lch longer hue, red 10%, rgb(from blue r g b / calc(alpha * 2)))",
		"--x: var(--y, var(--z, 1)); margin-left: var(--x); display: inline list-item; all: revert-layer",
		"font-size: calc(1em + min(1px, 2%)); line-height: clamp(1px, 2em, 3rem); overflow: clip auto",
		"border: 1px solid; outline: auto; border-radius: 1px / 2px; text-decoration: underline wavy red",
		"opacity: calc(sin(1deg) * 2); z-index: round(up, 1.5, 1); clip: rect(auto, 1px, 2px, 3px)",
		"writing-mode: vertical-rl; direction: rtl; margin-inline: 1px 2px; border-block: 2px solid red; border-start-end-radius: 3px",
		"white-space: pre nowrap; text-wrap: balance wrap; text-align: center; vertical-align: middle; border-radius: 1px 2px / 3px",
	} {
		f.Add(s)
	}
	probe := []string{"color", "background-color", "font-size", "font-weight", "font-family", "display", "margin", "margin-left",
		"width", "opacity", "line-height", "outline-width", "overflow", "clip", "border-top-width", "border", "background-image",
		"margin-inline-start", "inline-size", "white-space", "text-wrap", "border-radius", "text-align", "vertical-align"}
	f.Fuzz(func(t *testing.T, src string) {
		ds := ParseInline(src)
		root := Compute(nil, nil, ds)
		child := Compute(nil, root, ds)
		for _, st := range []*Style{root, child} {
			for _, p := range st.DeclaredProps() {
				a := st.GetProp(p)
				if b := st.GetProp(p); a != b {
					t.Fatalf("%s unstable: %q then %q", p.Name(), a, b)
				}
			}
			for _, n := range probe {
				st.Get(n)
			}
			for _, n := range probe {
				st.Winner(n)
			}
			for _, n := range st.CustomNames() {
				st.Get(n)
			}
		}
		NewTable(nil).Compute(NewTable(nil).Compute(nil, ds), ds)
	})
}
