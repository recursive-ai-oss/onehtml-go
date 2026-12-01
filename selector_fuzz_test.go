package onehtml

import (
	"slices"
	"testing"
)

// FuzzSelect parses a random document and a random selector and matches one
// against the other. It must not panic or hang, and selecting through
// All (which may switch to cached modes) must agree with matching each
// element alone.
func FuzzSelect(f *testing.F) {
	docs := []string{
		`<div id=a class="x y"><p>1<p class=y>2<span></span></div><ul><li>1<li class=m>2</ul>`,
		`<form><input type=checkbox checked><input required><select><option selected>a</select><fieldset disabled><input></fieldset></form>`,
		`<table><tr><td>a<td lang=fr dir=rtl>b</table><svg><a href=x></a></svg><template><p></p></template>`,
	}
	sels := []string{
		"p:nth-child(2n+1 of .y)", "div:has(> span, p ~ p)", ":is(li, p):not(.m)", "li:nth-last-of-type(odd)",
		"input:valid, input:invalid, :in-range", "td:lang(fr), td:dir(rtl)", "*|a, svg|a", "[class~=y i]", "a:link, :target, :scope > *",
		"div p span em b i", "p:has(:has(b))",
	}
	for i, d := range docs {
		for _, s := range sels {
			f.Add([]byte(d), s, byte(i))
		}
	}
	f.Fuzz(func(t *testing.T, doc []byte, sel string, mode byte) {
		if len(doc) > 4096 || len(sel) > 512 {
			t.Skip()
		}
		d, err := ParseBytes(doc, WithLimits(Limits{MaxDepth: 256, MaxNodes: 1 << 14}))
		if err != nil {
			return
		}
		s, err := CompileSelector(sel, WithNamespaces(map[string]string{"svg": SVG.URI(), "": ""}))
		if err != nil {
			return
		}
		_ = s.String()
		scope := d.Root()
		var all []Node
		for n := range s.All(scope, WithTargetFragment("a")) {
			all = append(all, n)
		}
		var each []Node
		for n := range d.Root().Descendants() {
			if n.IsElement() && s.Matches(n, WithScope(scope), WithTargetFragment("a")) {
				each = append(each, n)
			}
		}
		if !slices.Equal(all, each) {
			t.Fatalf("All found %d, per-element matching %d for %q", len(all), len(each), sel)
		}
		for _, n := range all {
			if s.Closest(n, WithScope(scope), WithTargetFragment("a")) != n {
				t.Fatal("closest of a match must be itself")
			}
		}
	})
}
