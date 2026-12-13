package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// Selectors 4 section 5.1: type selectors fold case only for HTML elements in
// an HTML document. In an XML document DIV does not select a div, through
// Select, Matches, :is() and the cascade alike.
func TestXMLTypeSelectorsAreCaseSensitive(t *testing.T) {
	const src = `<style>DIV{color:red} div{margin-top:3px} p:is(DIV, P){margin-left:7px}</style><div id=x>t</div><p id=p></p>`
	for _, c := range []struct {
		name string
		xml  bool
	}{{"html", false}, {"xml", true}} {
		doc, err := onehtml.Parse(strings.NewReader(src), onehtml.WithXML(c.xml))
		if err != nil {
			t.Fatal(err)
		}
		upper, _ := doc.Select("DIV")
		lower, _ := doc.Select("div")
		if len(lower) != 1 || (len(upper) == 1) != !c.xml {
			t.Errorf("%s: DIV matched %d, div matched %d", c.name, len(upper), len(lower))
		}
		x, _ := doc.SelectFirst("#x")
		if ok, _ := x.Matches("DIV"); ok == c.xml {
			t.Errorf("%s: Matches(DIV) = %v", c.name, ok)
		}
		if ok, _ := x.Matches(":is(DIV)"); ok == c.xml {
			t.Errorf("%s: Matches(:is(DIV)) = %v", c.name, ok)
		}
		cs := doc.Style().ComputedStyle(x)
		if red := cs.Get("color") != "canvastext" && cs.Get("color") != "rgb(0, 0, 0)"; red == c.xml {
			t.Errorf("%s: color %q", c.name, cs.Get("color"))
		}
		if got := cs.Get("margin-top"); got != "3px" {
			t.Errorf("%s: lower-case rule margin-top = %q", c.name, got)
		}
	}
}
