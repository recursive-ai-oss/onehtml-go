package style

import "testing"

// Computed values the value layer once got wrong, each with the clause it
// follows.
func TestComputedValueClauses(t *testing.T) {
	runRows(t, []row{
		// Fonts 4, font-style: a calculation is clamped to [-90deg, 90deg]; a literal outside is invalid.
		{"font-style: oblique calc(100deg)", "font-style", "oblique 90deg", "Fonts 4 font-style"},
		{"font-style: oblique calc(-100deg)", "font-style", "oblique -90deg", "Fonts 4 font-style"},
		{"font-style: oblique 90deg", "font-style", "oblique 90deg", "Fonts 4 font-style"},
		{"font-style: oblique 91deg", "font-style", "normal", "Fonts 4 font-style: out of range literal"},
		// UI 4: outline-color auto is currentcolor unless outline-style is auto.
		{"color: blue; outline-style: solid; outline-color: auto", "outline-color", "rgb(0, 0, 255)", "UI 4 outline-color"},
		{"color: blue; outline-style: auto; outline-color: auto", "outline-color", "auto", "UI 4 outline-color"},
		{"outline-offset: inset", "outline-offset", "inset", "UI 4 outline-offset"},
		// Widths snap as border widths: under a pixel is a pixel, otherwise rounded down.
		{"outline-style: dotted; outline-width: 2.5px", "outline-width", "2px", "Backgrounds 3 border width snapping"},
		{"outline-style: dotted; outline-width: 0.4px", "outline-width", "1px", "Backgrounds 3 border width snapping"},
		{"outline-style: none; outline-width: 10px", "outline-width", "10px", "UI 4 outline-width: independent of the style"},
		{"border-top-style: solid; border-top-width: 3.9px", "border-top-width", "3px", "Backgrounds 3 border width snapping"},
		// Values 4 §10.9: NaN and opposite infinities compute to zero.
		{"width: calc(NaN * 1%)", "width", "0px", "Values 4 NaN"},
		{"width: calc(infinity * 1px - infinity * 1%)", "width", "0px", "Values 4 infinity - infinity"},
		// Values 4 §6.1.1: em in a font-* property is the parent's.
		// Backgrounds 3 §7.1: colour first, resolved.
		{"--c: green; box-shadow: 1px 2px 3px 4px var(--c)", "box-shadow", "rgb(0, 128, 0) 1px 2px 3px 4px", "Backgrounds 3 box-shadow"},
		{"box-shadow: inset 0 0 2px red, 1px 1px blue", "box-shadow", "rgb(255, 0, 0) 0px 0px 2px inset, rgb(0, 0, 255) 1px 1px", "Backgrounds 3 box-shadow"},
		{"color: blue; text-shadow: 1px 1px", "text-shadow", "rgb(0, 0, 255) 1px 1px", "Text Decoration 3 text-shadow"},
		// Variables 1 §3.2: a shorthand without a grammar reads back the substituted text.
		{"--x: pre-wrap; white-space: var(--x)", "white-space", "pre-wrap", "Variables 1 §3.2"},
		{"white-space: var(--missing)", "white-space", "normal", "Variables 1 §3.2: invalid at computed-value time is unset"},
		// Values 5 §9.1: ident().
		{"view-transition-name: ident(\"my\" \"ident\")", "view-transition-name", "myident", "Values 5 ident()"},
		{"view-transition-name: ident(my 3 3 ident)", "view-transition-name", "my33ident", "Values 5 ident()"},
		{"view-transition-name: ident(3 \"x\")", "view-transition-name", "\\33 x", "Values 5 ident()"},
		{"view-transition-name: ident(\"--p\" calc(1 + 2))", "view-transition-name", "--p3", "Values 5 ident()"},
		{"view-transition-name: ident(5px)", "view-transition-name", "none", "Values 5 ident(): invalid at computed-value time"},
		{"--n3: PASS; --v: var(ident(\"--n\" 3), FAIL)", "--v", "PASS", "Values 5 var(ident())"},
		{"--v: var(ident(\"nodash\"), PASS)", "--v", "PASS", "Values 5 var(ident()): not a custom property name"},
		// Values 5 §8.3: random-item() with a fixed key.
		{"color: random-item(fixed 0.5, red, lime, blue)", "color", "rgb(0, 255, 0)", "Values 5 random-item()"},
		{"color: random-item(fixed 1, red, lime, blue)", "color", "rgb(0, 0, 255)", "Values 5 random-item()"},
		{"font-family: random-item(fixed 0.999, {Times, serif}, {Arial, sans-serif})", "font-family", "Arial, sans-serif", "Values 5 random-item()"},
		{"--k: fixed 0; --v: random-item(var(--k), 5px, 15px)", "--v", "5px", "Values 5 random-item()"},
	})
}

// Variables 1 §2.2: only a var() name is a dependency; what a fallback refers to is not.
func TestCustomPropertyCycles(t *testing.T) {
	runRows(t, []row{
		{"--a: var(--b); --b: var(--a); --c: var(--b, 13px)", "--c", "13px", "Variables 1 §2.2"},
		{"--a: var(--b); --b: var(--a); --c: var(--b, 13px)", "--a", "", "Variables 1 §2.2"},
		{"--a: var(--b); --b: var(--a) var(--nothing, var(--c)); --c: var(--b, 13px)", "--c", "13px", "Variables 1 §2.2"},
		{"--a: good; --b: very var(--a, var(--c)); --c: var(--b)", "--b", "very good", "Variables 1 §3.1"},
		{"--a: good; --b: very var(--a, var(--c)); --c: var(--b)", "--c", "very good", "Variables 1 §3.1"},
		{"--a: var(--a, 9px); --b: var(--a, 7px)", "--a", "", "Variables 1 §2.2: a self reference is a cycle"},
		{"--a: var(--a, 9px); --b: var(--a, 7px)", "--b", "7px", "Variables 1 §2.2"},
	})
}

// Cascade 5 §7.3: a var() fallback may supply revert-layer.
func TestRevertLayerInFallback(t *testing.T) {
	low := ParseInline("--x: PASS; margin: 1px; padding-left: 1px")
	high := ParseInline("--x: var(--unknown, revert-layer); margin: var(--unknown, revert-layer); padding-left: var(--unknown, revert-layer)")
	for _, d := range low {
		d.Layer, d.LayerOrder = 0, 0
	}
	for _, d := range high {
		d.Layer, d.LayerOrder = 1, 1
	}
	s := Compute(nil, nil, append(low, high...))
	for prop, want := range map[string]string{"--x": "PASS", "margin": "1px", "margin-left": "1px", "padding-left": "1px"} {
		if got := s.Get(prop); got != want {
			t.Errorf("%s = %q, want %q", prop, got, want)
		}
	}
}

// Values 4 §6.1.1: em in a font-* property is the parent's font size.
func TestFontRelativeUnitsInFontProperties(t *testing.T) {
	for _, r := range []row{
		{"font-size: 100px; font-weight: calc(1em / 1px)", "font-weight", "10", ""},
		{"font-size: 100px; font-feature-settings: \"swsh\" calc(1em / 1px)", "font-feature-settings", "\"swsh\" 10", ""},
		{"font-size: 100px; font-width: calc(1em / 1px * 1%)", "font-width", "10%", ""},
		{"font-size: 100px; font-style: oblique calc(1em / 1px * 1deg)", "font-style", "oblique 10deg", ""},
		{"font-size: 100px; font-palette: ident(\"--t-\" calc(1em / 1px))", "font-palette", "--t-10", ""},
		{"font-size: 100px; width: calc(1em)", "width", "100px", ""},
	} {
		if got := styleOf("font-size: 10px", r.css).Get(r.prop); got != r.want {
			t.Errorf("{%s}: %s = %q, want %q", r.css, r.prop, got, r.want)
		}
	}
}
