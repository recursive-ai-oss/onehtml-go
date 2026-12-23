package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

const envPage = `<style>
  #a { padding-top: env(safe-area-inset-top); }
  #b { padding-top: env(safe-area-inset-top, 3px); margin-left: env(nothing-here, 7px); }
  #c { padding-top: env(nothing-here); }
  #d { padding-top: env(nothing-here, env(safe-area-inset-top, 1px)); }
  #e { padding-left: calc(env(safe-area-inset-left) + 2px); padding-top: max(10px, env(safe-area-inset-top)) }
  #f { --inset: env(safe-area-inset-top); padding-top: var(--inset); }
  #g { margin: 1px env(safe-area-inset-right) 2px env(safe-area-inset-left); }
  #h { padding-left: env(viewport-segment-width 1 0, 9px); }
  #i { padding-left: 4px; padding-left: env(1bad); }
  #j { padding-left: env(--custom, 5px); }
  #k { color: red }
  #p { padding-top: env(safe-area-inset-top); } #p span { padding-left: inherit }
</style>
<div id=a></div><div id=b></div><div id=c></div><div id=d></div><div id=e></div>
<div id=f></div><div id=g></div><div id=h></div><div id=i></div><div id=j></div><div id=k></div>
<div id=p><span id=q></span></div>`

func envGet(t *testing.T, st *onehtml.Styles, doc *onehtml.Document, id, prop string) string {
	t.Helper()
	return st.ComputedStyle(byID(t, doc, id)).Get(prop)
}

// env() substitutes at computed-value time with its fallback and the rules of
// var() for an unknown name (Environment Variables 1 section 3).
func TestEnvSubstitution(t *testing.T) {
	doc, st := styled(t, envPage, onehtml.StyleContext{Lists: &onehtml.ContextLists{Environment: map[string]string{
		"safe-area-inset-top": "24px", "safe-area-inset-left": "3px", "safe-area-inset-right": "5px",
		"viewport-segment-width 1 0": "320px", "--custom": "11px",
	}}})
	for _, c := range []struct{ id, prop, want string }{
		{"a", "padding-top", "24px"},
		{"b", "padding-top", "24px"},   // a defined variable ignores the fallback
		{"b", "margin-left", "7px"},    // an unknown name takes it
		{"c", "padding-top", "0px"},    // unknown, no fallback: invalid at computed-value time, so initial
		{"d", "padding-top", "24px"},   // env() inside a fallback
		{"e", "padding-left", "5px"},   // inside calc()
		{"e", "padding-top", "24px"},   // inside max()
		{"f", "padding-top", "24px"},   // through a custom property
		{"g", "margin-right", "5px"},   // in a shorthand
		{"g", "margin-left", "3px"},    //
		{"h", "padding-left", "320px"}, // an indexed variable
		{"i", "padding-left", "4px"},   // not a custom-ident: dropped at parse time
		{"j", "padding-left", "11px"},  // a host-defined name
		{"q", "padding-left", "0px"},   // inherit reads the parent's own value
	} {
		if got := envGet(t, st, doc, c.id, c.prop); got != c.want {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.want)
		}
	}
}

// The variables a user agent defines have their initial values until set, and
// the ones with no initial value fall back.
func TestEnvDefaults(t *testing.T) {
	doc, st := styled(t, `<style>
  #a { padding-top: env(safe-area-inset-top); padding-left: env(keyboard-inset-bottom); padding-right: env(safe-area-max-inset-left) }
  #b { padding-top: env(titlebar-area-height, 6px); width: calc(10px * env(preferred-text-scale)); }
</style><div id=a></div><div id=b></div>`, onehtml.StyleContext{})
	for _, c := range []struct{ id, prop, want string }{
		{"a", "padding-top", "0px"}, {"a", "padding-left", "0px"}, {"a", "padding-right", "0px"},
		{"b", "padding-top", "6px"}, {"b", "width", "10px"},
	} {
		if got := envGet(t, st, doc, c.id, c.prop); got != c.want {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.want)
		}
	}
	def := onehtml.EnvironmentDefaults()
	if def["safe-area-inset-top"] != "0px" || def["preferred-text-scale"] != "1" || len(def) == 0 {
		t.Errorf("EnvironmentDefaults = %v", def)
	}
	def["safe-area-inset-top"] = "1px" // a copy
	if onehtml.EnvironmentDefaults()["safe-area-inset-top"] != "0px" {
		t.Error("EnvironmentDefaults shares its map")
	}
}

// A host value that is not a declaration value, or that holds a substitution,
// is ignored.
func TestEnvHostValuesValidated(t *testing.T) {
	doc, st := styled(t, `<style>#a { padding-top: env(safe-area-inset-top); padding-left: env(x, 8px); padding-right: env(y, 9px) }</style><div id=a></div>`,
		onehtml.StyleContext{Lists: &onehtml.ContextLists{Environment: map[string]string{"safe-area-inset-top": "var(--z)", "x": "1px;}", "y": "env(x)", "bad name": "1px"}}})
	for prop, want := range map[string]string{"padding-top": "0px", "padding-left": "8px", "padding-right": "9px"} {
		if got := envGet(t, st, doc, "a", prop); got != want {
			t.Errorf("%s = %q, want %q", prop, got, want)
		}
	}
}

// WithEnvironment computes again only the elements that read env(), and what
// inherits from them, and reports the ones whose style changed. The result
// equals a fresh cascade under the new values.
func TestWithEnvironment(t *testing.T) {
	ctx := onehtml.StyleContext{Lists: &onehtml.ContextLists{Environment: map[string]string{"safe-area-inset-top": "10px", "safe-area-inset-left": "2px"}}}
	doc, st := styled(t, envPage, ctx)
	for n := range doc.Root().Descendants() { // compute everything first
		st.ComputedStyle(n)
	}
	kBefore := st.ComputedStyle(byID(t, doc, "k"))
	next := map[string]string{"safe-area-inset-top": "44px", "safe-area-inset-left": "2px"}
	ns, changed := st.WithEnvironment(next)
	got := map[string]bool{}
	for _, n := range changed {
		id, _ := n.Get("id")
		got[id] = true
	}
	// Top reads: a, b, d, e, f, p; the left-only ones (g reads left and right) did not change.
	for _, id := range []string{"a", "b", "d", "e", "f", "p"} {
		if !got[id] {
			t.Errorf("#%s not reported as changed", id)
		}
	}
	for _, id := range []string{"c", "g", "h", "i", "j", "k"} {
		if got[id] {
			t.Errorf("#%s reported as changed", id)
		}
	}
	if ns.ComputedStyle(byID(t, doc, "k")) == nil || ns.ComputedStyle(byID(t, doc, "k")).Get("color") != kBefore.Get("color") {
		t.Error("an element that reads no env() changed")
	}
	if v := envGet(t, st, doc, "a", "padding-top"); v != "10px" {
		t.Errorf("the receiver changed: %q", v)
	}
	fresh := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Environment: next}}))
	for n := range doc.Root().Descendants() {
		if n.Kind() != onehtml.ElementNode {
			continue
		}
		a, b := ns.ComputedStyle(n), fresh.ComputedStyle(n)
		for _, p := range []string{"padding-top", "padding-left", "margin-left", "margin-right", "width", "color"} {
			if a.Get(p) != b.Get(p) {
				id, _ := n.Get("id")
				t.Errorf("#%s %s = %q, fresh %q", id, p, a.Get(p), b.Get(p))
			}
		}
	}
}

// Setting the same values restyles nothing.
func TestWithEnvironmentUnchanged(t *testing.T) {
	vals := map[string]string{"safe-area-inset-top": "10px"}
	doc, st := styled(t, envPage, onehtml.StyleContext{Lists: &onehtml.ContextLists{Environment: vals}})
	for n := range doc.Root().Descendants() {
		st.ComputedStyle(n)
	}
	if _, changed := st.WithEnvironment(map[string]string{"safe-area-inset-top": "10px"}); len(changed) != 0 {
		t.Errorf("%d elements changed", len(changed))
	}
}

// A declaration that holds env() is valid when the property parses, and its
// validity is checked once substituted.
func TestEnvInvalidAtComputedValueTime(t *testing.T) {
	doc, st := styled(t, `<style>#a { color: red; padding-top: 5px; padding-top: env(x, blue) }</style><div id=a></div>`, onehtml.StyleContext{})
	if got := envGet(t, st, doc, "a", "padding-top"); got != "0px" { // blue is no length: unset
		t.Errorf("padding-top = %q, want 0px", got)
	}
}

// A restyle after an edit keeps the environment.
func TestEnvSurvivesContextChange(t *testing.T) {
	doc, st := styled(t, envPage, onehtml.StyleContext{Lists: &onehtml.ContextLists{Environment: map[string]string{"safe-area-inset-top": "13px"}}})
	ctx := st.Context()
	ctx.Hover = byID(t, doc, "a")
	st2 := st.WithContext(ctx)
	if got := envGet(t, st2, doc, "a", "padding-top"); got != "13px" {
		t.Errorf("padding-top = %q", got)
	}
}

func FuzzEnvFunction(f *testing.F) {
	for _, s := range []string{"env(x)", "env(x, 1px)", "env(a 1 2, env(b, c))", "env(", "env()", "env(1)", "env(x,)", "calc(env(a) + env(b 0))", "env(inherit)", "env(--a 99999999999)"} {
		f.Add(s, "1px")
	}
	f.Fuzz(func(t *testing.T, value, host string) {
		if len(value) > 400 || len(host) > 400 {
			return
		}
		html := "<style>#a { padding-top: " + value + "; --v: " + value + " } #b { width: var(--v) }</style><div id=a><i id=b></i></div>"
		doc, err := onehtml.ParseBytes([]byte(html))
		if err != nil {
			return
		}
		ctx := onehtml.StyleContext{Lists: &onehtml.ContextLists{Environment: map[string]string{"x": host, "a": host, "a 1 2": host}}}
		st := doc.Style(onehtml.WithStyleContext(ctx))
		for n := range doc.Root().Descendants() {
			st.ComputedStyle(n)
		}
		ns, _ := st.WithEnvironment(map[string]string{"x": "2px"})
		fresh := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Environment: map[string]string{"x": "2px"}}}))
		for n := range doc.Root().Descendants() {
			if n.Kind() == onehtml.ElementNode && ns.ComputedStyle(n).Get("padding-top") != fresh.ComputedStyle(n).Get("padding-top") {
				t.Fatalf("incremental != fresh for %q", value)
			}
		}
	})
}
