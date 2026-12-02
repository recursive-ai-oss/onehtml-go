package cssdump

import "testing"

// FuzzProbe feeds hostile text to every entry point of the probe: none may
// panic, and the round trip view must give the input back.
func FuzzProbe(f *testing.F) {
	for _, s := range []string{
		"a{b:c}", "@media (min-width:1px) and (max-width:2px){}", "(400px < width <= 800px)", "calc(1px + 2px * 3)",
		"color-mix(in oklab, red, blue)", "rgb(from red r g b)", "steps(4, jump-end)", "x 1s ease-in 2s infinite",
		"@import url(a) layer(b) supports(c:d) e;", "\xed\xa0\x80", "calc(" + "calc(" + "1", "var(--a, var(--b))",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 {
			t.Skip()
		}
		for _, v := range []string{"tokens", "values", "comma-list", "nodes", "at-rules", "roundtrip"} {
			View(v, "stylesheet", "", s, ViewOptions{MaxNestingDepth: 8})
		}
		for _, e := range []string{"declaration", "rule", "block-contents", "declaration-list"} {
			View("nodes", e, "", s, ViewOptions{})
		}
		View("serialize", "", "component-values", s, ViewOptions{})
		Media(s, &MediaEnv{})
		Supports(s)
		for _, k := range []string{"quantity", "calc", "color", "expand", "validate", "var"} {
			Value(ValueArgs{Kind: k, Allow: []string{"length-percentage", "number", "angle", "resolution"}, Property: "transition",
				Properties: map[string]string{"--a": s}}, s)
		}
		r, err := View("roundtrip", "", "", s, ViewOptions{})
		if err == nil {
			if m := r.(map[string]any); m["text"] != s {
				t.Fatalf("round trip changed the text: %q", m["text"])
			}
		}
	})
}
