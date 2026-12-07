package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// Grid 3 grid lanes: the properties, their grammars and the two-value display
// forms, in the cases the web platform tests use.
func TestGridLanesProperties(t *testing.T) {
	for _, c := range []struct{ decl, prop, want string }{
		// grid-lanes-direction: normal | [ row | column ] [ fill-reverse || track-reverse ]?
		{"grid-lanes-direction:row", "grid-lanes-direction", "row"},
		{"grid-lanes-direction:column", "grid-lanes-direction", "column"},
		{"grid-lanes-direction:normal", "grid-lanes-direction", "normal"},
		{"grid-lanes-direction:row track-reverse fill-reverse", "grid-lanes-direction", "row fill-reverse track-reverse"},
		{"grid-lanes-direction:column fill-reverse", "grid-lanes-direction", "column fill-reverse"},
		{"grid-lanes-direction:column track-reverse", "grid-lanes-direction", "column track-reverse"},
		{"grid-lanes-direction:auto", "grid-lanes-direction", "normal"},
		{"grid-lanes-direction:column row-reverse", "grid-lanes-direction", "normal"},
		{"grid-lanes-direction:normal track-reverse", "grid-lanes-direction", "normal"},
		{"grid-lanes-direction:row fill-reverse fill-reverse", "grid-lanes-direction", "normal"},
		{"grid-lanes-direction:track-reverse", "grid-lanes-direction", "normal"},
		// grid-lanes-pack: normal | dense
		{"grid-lanes-pack:dense", "grid-lanes-pack", "dense"},
		{"grid-lanes-pack:normal", "grid-lanes-pack", "normal"},
		{"grid-lanes-pack:normal dense", "grid-lanes-pack", "normal"},
		{"grid-lanes-pack:100px", "grid-lanes-pack", "normal"},
		// flow-tolerance, the former name of fit-tolerance
		{"flow-tolerance:infinite", "flow-tolerance", "infinite"},
		{"flow-tolerance:10px", "flow-tolerance", "10px"},
		{"flow-tolerance:20%", "flow-tolerance", "20%"},
		{"flow-tolerance:0", "flow-tolerance", "0px"},
		{"font-size:40px;flow-tolerance:calc(0.5em + 10px)", "flow-tolerance", "30px"},
		{"font-size:40px;flow-tolerance:calc(-0.5em + 10px)", "flow-tolerance", "0px"},
		{"flow-tolerance:10px", "fit-tolerance", "10px"},
		{"fit-tolerance:infinite", "flow-tolerance", "infinite"},
		{"flow-tolerance:-1px", "flow-tolerance", "normal"},
		{"flow-tolerance:auto", "flow-tolerance", "normal"},
		{"flow-tolerance:10px 20px", "flow-tolerance", "normal"},
		{"flow-tolerance:10", "flow-tolerance", "normal"},
		// display
		{"display:inline grid-lanes", "display", "inline-grid-lanes"},
		{"display:grid-lanes inline", "display", "inline-grid-lanes"},
		{"display:block grid-lanes", "display", "grid-lanes"},
		{"display:grid-lanes", "display", "grid-lanes"},
		{"display:inline-grid-lanes", "display", "inline-grid-lanes"},
		{"display:block flow grid-lanes", "display", "block"},
		{"display:inline grid-lanes list-item", "display", "block"},
		// flow-start and flow-end
		{"align-content:flow-end", "align-content", "flow-end"},
		{"align-items:flow-start", "align-items", "flow-start"},
		{"justify-self:flow-end", "justify-self", "flow-end"},
		{"align-self:safe flow-end", "align-self", "safe flow-end"},
	} {
		t.Run(c.decl, func(t *testing.T) {
			doc, st := styled(t, `<style>div{`+c.decl+`}</style><div id=x>`, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, "x")).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
}

// Neither grid-lanes-direction nor grid-lanes-pack nor fit-tolerance inherits.
func TestGridLanesNotInherited(t *testing.T) {
	doc, st := styled(t, `<style>#p{grid-lanes-direction:row;grid-lanes-pack:dense;flow-tolerance:5px;display:grid-lanes}</style><div id=p><div id=x>`, onehtml.StyleContext{})
	cs := st.ComputedStyle(byID(t, doc, "x"))
	for p, want := range map[string]string{"grid-lanes-direction": "normal", "grid-lanes-pack": "normal", "flow-tolerance": "normal"} {
		if got := cs.Get(p); got != want {
			t.Errorf("%s = %q, want %q", p, got, want)
		}
	}
}
