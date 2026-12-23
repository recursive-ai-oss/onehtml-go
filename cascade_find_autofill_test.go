package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// ::search-text is a highlight pseudo-element: it takes the highlight
// properties, inherits from the ::search-text of the parent, and its current
// match is the one :current selects.
func TestSearchTextHighlight(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
#a::search-text{color:rgb(1,2,3);margin:9px;-webkit-text-fill-color:rgb(7,8,9)}
#a::search-text:current{background-color:rgb(4,5,6)}
</style><p id=a>x <b id=b>y</b></p><p id=c>z</p>`))
	st := doc.Style()
	a, b, c := byID(t, doc, "a"), byID(t, doc, "b"), byID(t, doc, "c")

	m := st.PseudoStyle(a, "search-text")
	if m == nil {
		t.Fatal("::search-text has no style")
	}
	if got := m.Get("color"); got != "rgb(1, 2, 3)" {
		t.Errorf("color = %q", got)
	}
	if got := m.Get("background-color"); got != "rgb(255, 255, 0)" {
		t.Errorf("default match background = %q", got)
	}
	if got := m.Get("margin-top"); got == "9px" {
		t.Errorf("a highlight took margin: %q", got)
	}
	cur := st.PseudoStyle(a, "search-text:current")
	if cur == nil {
		t.Fatal("current match has no style")
	}
	if got := cur.Get("background-color"); got != "rgb(4, 5, 6)" {
		t.Errorf("current background = %q", got)
	}
	if got := cur.Get("color"); got != "rgb(1, 2, 3)" {
		t.Errorf("current color = %q", got)
	}
	// The user agent colors: orange for the current match, black text.
	cc := st.PseudoStyle(c, "search-text:current")
	if cc == nil || cc.Get("background-color") != "rgb(255, 150, 50)" || cc.Get("color") != "rgb(0, 0, 0)" {
		t.Errorf("default current match = %v", cc)
	}
	if cn := st.PseudoStyle(c, "search-text"); cn == nil || cn.Get("background-color") != "rgb(255, 255, 0)" {
		t.Errorf("default match = %v", cn)
	}
	// A child inherits from the highlight of its parent.
	if bs := st.PseudoStyle(b, "search-text"); bs == nil || bs.Get("-webkit-text-fill-color") != "rgb(7, 8, 9)" {
		t.Errorf("child highlight = %v", bs)
	}
	// :current speaks only of the current match.
	if got := st.PseudoStyle(a, "search-text").Get("background-color"); got == "rgb(4, 5, 6)" {
		t.Errorf("plain match matched :current: %q", got)
	}
	if _, err := onehtml.CompileComplexSelector("p::search-text:current"); err != nil {
		t.Errorf("selector rejected: %v", err)
	}
	if _, err := onehtml.CompileComplexSelector("p::search-text:hover"); err != nil {
		t.Errorf("user action after it rejected: %v", err)
	}
}

// The caller says which controls the browser filled in; only they match
// :autofill and its prefixed spelling, and the user agent sheet paints them.
func TestAutofillState(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
input:autofill{--a:1} input:-webkit-autofill{--w:1} div:autofill{--d:1}
</style><input id=i><input id=j><textarea id=t></textarea><div id=d></div>`))
	i, j, tx, d := byID(t, doc, "i"), byID(t, doc, "j"), byID(t, doc, "t"), byID(t, doc, "d")
	plain := doc.Style().ComputedStyle(i)
	if plain.Get("--a") != "" || plain.Get("background-color") == "rgb(232, 240, 254)" {
		t.Errorf("an unfilled input matched: %q", plain.Get("--a"))
	}
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Autofill: []onehtml.Node{i, tx, d}}}))
	cs := st.ComputedStyle(i)
	for p, want := range map[string]string{"--a": "1", "--w": "1", "background-color": "rgb(232, 240, 254)", "background-image": "none"} {
		if got := cs.Get(p); got != want {
			t.Errorf("%s = %q, want %q", p, got, want)
		}
	}
	if got := st.ComputedStyle(tx).Get("background-color"); got != "rgb(232, 240, 254)" {
		t.Errorf("textarea background = %q", got)
	}
	if got := st.ComputedStyle(j).Get("--a"); got != "" {
		t.Errorf("another input matched: %q", got)
	}
	if got := st.ComputedStyle(d).Get("--d"); got != "" {
		t.Errorf("a div matched :autofill: %q", got)
	}
	// The state follows an edit elsewhere.
	nd, ch, err := doc.Apply(onehtml.SetAttribute(j, "title", "t"))
	if err != nil {
		t.Fatal(err)
	}
	st2, err := st.Restyle(ch)
	if err != nil {
		t.Fatal(err)
	}
	ni := byID(t, nd, "i")
	if got := st2.ComputedStyle(ni).Get("--a"); got != "1" {
		t.Errorf("after restyle --a = %q", got)
	}
}
