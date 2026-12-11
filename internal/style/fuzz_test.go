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
		"rule: repeat(auto, 5px solid red, thin dotted), 3px double blue; column-rule-width: repeat(2, 1px), repeat(auto, 2px); row-rule-inset: 1px 2% / overlap-join",
		"top: anchor(--a top, calc(1px + 2%)); width: calc(anchor-size(--a width) * 2); inset: anchor(left) max(anchor(top), 1px); margin: anchor-size()",
		"line-clamp: 3 auto 'x' -webkit-legacy; -webkit-line-clamp: 2; list-style: symbols(cyclic 'a') inside; background: left 1px top 2px url(a); box-shadow: 1px 1px; text-shadow: inherit",
		"background-image: image-set(url(a) 1x, \"b\" -2dppx type(\"image/png\")); width: calc(1px * sibling-index()); height: sibling-count(1); flex-wrap: balance; ruby-overhang: none",
		"white-space: pre nowrap; text-wrap: balance wrap; text-align: center; vertical-align: middle; border-radius: 1px 2px / 3px",
	} {
		f.Add(s)
	}
	probe := []string{"color", "background-color", "font-size", "font-weight", "font-family", "display", "margin", "margin-left",
		"width", "opacity", "line-height", "outline-width", "overflow", "clip", "border-top-width", "border", "background-image",
		"margin-inline-start", "column-rule", "row-rule", "rule", "column-rule-width", "row-rule-color", "rule-inset", "column-rule-inset-cap", "inline-size", "white-space", "text-wrap", "border-radius", "text-align", "vertical-align"}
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

// FuzzAttrDeclarations feeds declarations with attr(), calc-size(), the sizing
// functions, container units and text-transform through the element-aware
// computation with attacker-chosen attribute values: nothing may panic or hang,
// reads are stable, and a shared table agrees with a direct computation.
func FuzzAttrDeclarations(f *testing.F) {
	f.Add("width: attr(data-w type(<length>), 5px); background: attr(data-c type(<color>))", "10px", "red")
	f.Add("height: calc-size(auto, size + attr(data-w px)); text-transform: capitalize full-width", "7", "x")
	f.Add("--v: attr(data-w raw-string); width: var(--v); width: fit-content(calc(1cqw + 5%))", "calc(1px", "\\")
	f.Add("content: attr(data-w); text-transform: full-size-kana uppercase; width: attr(data-c type(*))", "", "")
	probe := []string{"width", "height", "background-color", "background", "content", "text-transform", "--v", "min-width"}
	f.Fuzz(func(t *testing.T, src, w, c string) {
		attrs := map[string]string{"data-w": w, "data-c": c}
		el := &Element{
			Attrs:      func(n string) (string, bool) { v, ok := attrs[asciiLower(n)]; return v, ok },
			Containers: func(CQAxis) (float64, bool) { return 100, true },
		}
		ds := ParseInline(src)
		root := Compute(nil, nil, nil)
		st := ComputeElement(nil, root, ds, el)
		tab := NewTable(nil)
		st2 := tab.ComputeElement(root, ds, el)
		for _, n := range probe {
			a := st.Get(n)
			if b := st.Get(n); a != b {
				t.Fatalf("%s unstable: %q then %q", n, a, b)
			}
			if b := st2.Get(n); a != b {
				t.Fatalf("%s differs between table and direct: %q vs %q", n, a, b)
			}
		}
	})
}
