package onehtml

import "testing"

const pseudoPlain = `<style>li{color:red} li::before{content:"x"} li::marker{color:blue}</style>
<ul><li>a<li class=t>b<li style="direction:rtl">c</ul>`

const pseudoWithButtons = `<style>.t::scroll-button(*){color:red;content:"x"} .t::scroll-button(block-end){color:blue}
#v::scroll-button(left){width:5px} li::before{content:"y"}</style>
<ul><li>a<li class=t>b<li id=v style="writing-mode:vertical-rl">c</ul>`

// A page whose sheets never name ::scroll-button() answers every scroll
// button query without taking the style lock path: no allocation.
func TestScrollButtonQueryIsFreeWithoutRules(t *testing.T) {
	d, s := parseStyled(t, pseudoPlain)
	if s.eng.buttonRules {
		t.Fatal("no rule names a scroll button")
	}
	var els []Node
	for x := range d.Root().Descendants() {
		if x.Kind() == ElementNode {
			els = append(els, x)
		}
	}
	kinds := make([]string, len(scrollButtonDirs))
	for i, dir := range scrollButtonDirs {
		kinds[i] = "scroll-button(" + dir + ")"
	}
	allocs := testing.AllocsPerRun(20, func() {
		for _, e := range els {
			for _, k := range kinds {
				if s.PseudoStyle(e, k) != nil {
					t.Fatal("style without a rule")
				}
			}
		}
	})
	if allocs != 0 {
		t.Errorf("%v allocations per sweep, want 0", allocs)
	}
	_, s2 := parseStyled(t, pseudoWithButtons)
	if !s2.eng.buttonRules {
		t.Error("a rule names a scroll button but the page says none does")
	}
}

// The shortcut never changes an answer: with it forced off, every element and
// scroll button direction gives the same style as with it.
func TestScrollButtonShortcutKeepsResults(t *testing.T) {
	for name, html := range map[string]string{"plain": pseudoPlain, "buttons": pseudoWithButtons} {
		d, s := parseStyled(t, html)
		_, ref := parseStyled(t, html)
		ref.eng.buttonRules = true
		n := 0
		for x := range d.Root().Descendants() {
			if x.Kind() != ElementNode {
				continue
			}
			for _, dir := range append(scrollButtonDirs, "*", "sideways") {
				k := "scroll-button(" + dir + ")"
				a, b := s.PseudoStyle(x, k), refStyle(ref, d, x, k)
				if (a == nil) != (b == nil) {
					t.Fatalf("%s %s %s: nil mismatch", name, x.Name(), k)
				}
				if a == nil {
					continue
				}
				n++
				for _, p := range []string{"color", "content", "width", "display"} {
					if a.Get(p) != b.Get(p) {
						t.Errorf("%s %s %s %s: %q vs %q", name, x.Name(), k, p, a.Get(p), b.Get(p))
					}
				}
			}
		}
		if name == "buttons" && n == 0 {
			t.Error("no styled scroll button in the page that has rules")
		}
	}
}

// refStyle asks the reference styles about the same element of its own parse.
func refStyle(ref *Styles, d *Document, x Node, kind string) *ComputedStyle {
	return ref.PseudoStyle(Node{doc: ref.doc, id: x.id}, kind)
}
