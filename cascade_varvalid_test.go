package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// TestVarSyntaxAtParseTime: CSS Variables 1 section 3 and CSS Syntax 3
// <declaration-value>. A var() fallback may be empty and may hold brackets that
// hide a semicolon or a "!", but a top-level semicolon or "!", a bad string or a
// bad url makes the whole declaration invalid, so an earlier declaration wins.
func TestVarSyntaxAtParseTime(t *testing.T) {
	for _, c := range []struct{ name, decl, want string }{
		{"empty fallback", `color: var(--none,)`, "rgb(255, 0, 0)"}, // empty value: invalid at computed-value time, inherited
		{"fallback used", `color: var(--none, blue)`, "rgb(0, 0, 255)"},
		{"semicolon in fallback", `color: var(--a,;)`, "rgb(0, 128, 0)"},
		{"bang in fallback", `color: var(--a,!)`, "rgb(0, 128, 0)"},
		{"important in fallback", `color: var(--a,!important)`, "rgb(0, 128, 0)"},
		{"bad string in fallback", "color: var(--a, \"\n)", "rgb(0, 128, 0)"},
		{"bad url in fallback", "color: var(--a, url(\"\n)", "rgb(0, 128, 0)"},
		{"bracketed semicolon in fallback", `color: var(--none,(;)) blue`, "rgb(255, 0, 0)"}, // parses; not a colour once substituted
		{"nested var with bad fallback", `color: var(--a, var(--b,;))`, "rgb(0, 128, 0)"},
		{"name with several tokens names nothing", `color: var(--a b, blue)`, "rgb(0, 0, 255)"},
		{"dimension as name parses and falls back", `color: var(1px, blue)`, "rgb(0, 0, 255)"},
		{"dimension as name, no fallback", `color: var(1px)`, "rgb(255, 0, 0)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			// The earlier declaration is green; it only survives when the later
			// one is dropped at parse time. When the later one is kept and invalid
			// at computed-value time, color inherits from the red parent.
			doc, st := styled(t, `<div style="color:red"><p id=x style='--a: crimson; color: green; `+c.decl+`'>`, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, "x")).Get("color"); got != c.want {
				t.Errorf("color = %q, want %q", got, c.want)
			}
		})
	}
}

// TestVarSyntaxInSupports: @supports asks the same parse-time question, for
// ordinary and custom properties alike (variable-supports tests of CSS Variables 1).
func TestVarSyntaxInSupports(t *testing.T) {
	for _, c := range []struct {
		cond string
		want bool
	}{
		{`(color: var(--a))`, true},
		{`(color: var(--a,))`, true},
		{`(color: var(--a,(;)))`, true},
		{`(color: var(--a,!))`, false},
		{`(color: var(--a,!important))`, false},
		{`(color: var(--a,;))`, false},
		{`(color: var(--a);)`, false},
		{`(color: var(--a) !important !important)`, false},
		{`(color: var(1px))`, true},
		{`(--a: var(--b,!))`, false},
		{`(--a: var(--b,!important))`, false},
		{`(--a: var(--b,;))`, false},
		{`(--a: var(--b) !important !important)`, false},
		{`(--a: [;] var(--b))`, true},
		{`(--a: var(1px))`, true},
		{`(--: a)`, false},
		{`(--a: a)`, true},
	} {
		t.Run(c.cond, func(t *testing.T) {
			doc, st := styled(t, `<style>p{color:red}@supports `+c.cond+`{p{color:green}}</style><p id=x>`, onehtml.StyleContext{})
			got := st.ComputedStyle(byID(t, doc, "x")).Get("color") == "rgb(0, 128, 0)"
			if got != c.want {
				t.Errorf("@supports %s = %v, want %v", c.cond, got, c.want)
			}
		})
	}
}

// TestRegisteredColorLightDark: CSS Color 5 light-dark() in a registered <color>
// custom property follows the element's own used color scheme, including one it
// declares itself.
func TestRegisteredColorLightDark(t *testing.T) {
	const sheet = `<style>@property --c{syntax:"<color>";inherits:true;initial-value:red}
	#d{color-scheme:dark;--c:light-dark(red,green);background-color:var(--c)}
	#l{color-scheme:light;--c:light-dark(red,green);background-color:var(--c)}
	#i{--c:light-dark(red,green);background-color:var(--c)}</style>
	<div id=d></div><div id=l></div><div id=i></div>`
	for _, c := range []struct {
		id, want string
		ctx      onehtml.StyleContext
	}{
		{"d", "rgb(0, 128, 0)", onehtml.StyleContext{}},
		{"l", "rgb(255, 0, 0)", onehtml.StyleContext{DarkScheme: true}},
		{"i", "rgb(255, 0, 0)", onehtml.StyleContext{}},
	} {
		t.Run(c.id, func(t *testing.T) {
			doc, st := styled(t, sheet, c.ctx)
			if got := st.ComputedStyle(byID(t, doc, c.id)).Get("background-color"); got != c.want {
				t.Errorf("background-color = %q, want %q", got, c.want)
			}
		})
	}
}
