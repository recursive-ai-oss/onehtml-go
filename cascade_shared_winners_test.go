package onehtml

import (
	"fmt"
	"strings"
	"testing"
)

// Elements matched by the same many rules share the work of ordering their
// declarations; a style attribute, a hint or one rule more sets one apart.
func TestElementsUnderManyRulesShareWinners(t *testing.T) {
	var css strings.Builder
	for i := range 500 {
		fmt.Fprintf(&css, "p{border:%dpx solid;--n:%[1]d}", i)
	}
	css.WriteString(".w{width:7px}")
	page := "<style>" + css.String() + "</style>" + strings.Repeat("<p></p>", 1000) +
		"<p style=height:3px></p><p></p><p class=w></p><p></p><p align=right></p><p></p>"
	doc, err := ParseBytes([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	var ps []Node
	for n := range doc.Nodes() {
		if n.Kind() == ElementNode && n.Name() == "p" {
			ps = append(ps, n)
		}
	}
	st := doc.Style()
	for _, n := range ps[:1000] {
		st.ComputedStyle(n)
	}
	if st.ordered > 4 { // the root, head, body and the first p
		t.Errorf("%d elements had their declarations ordered", st.ordered)
	}
	for i, want := range [][3]string{
		{"auto", "3px", "start"}, {"auto", "auto", "start"}, {"7px", "auto", "start"},
		{"auto", "auto", "start"}, {"auto", "auto", "right"}, {"auto", "auto", "start"},
	} {
		c := st.ComputedStyle(ps[1000+i])
		if got := [3]string{c.Get("width"), c.Get("height"), c.Get("text-align")}; got != want || c.Get("border-top-width") != "499px" {
			t.Errorf("p %d: %v %s, want %v", i, got, c.Get("border-top-width"), want)
		}
	}
}

// !important declarations in many layers arrive in the reverse of their order
// of precedence: the first layer wins.
func TestImportantLayersInReverse(t *testing.T) {
	var css strings.Builder
	for i := range 300 {
		fmt.Fprintf(&css, "@layer l%d{p{width:%[1]dpx!important}}", i+1)
	}
	doc, err := ParseBytes([]byte("<style>" + css.String() + "</style><p></p>"))
	if err != nil {
		t.Fatal(err)
	}
	st := doc.Style()
	for n := range doc.Nodes() {
		if n.Kind() == ElementNode && n.Name() == "p" {
			if got := st.ComputedStyle(n).Get("width"); got != "1px" {
				t.Errorf("width %s, want 1px", got)
			}
		}
	}
}

// A class attribute of thousands of names is turned into a set once, not read
// through for each of the rules that ask it for a class.
func TestLongClassListIsReadOnce(t *testing.T) {
	var css, classes strings.Builder
	for i := range 500 {
		fmt.Fprintf(&css, ".c%d{color:red}", i)
		fmt.Fprintf(&classes, "c%d ", i)
	}
	doc, err := ParseBytes([]byte("<style>" + css.String() + "</style><p class='" + classes.String() + "'></p>"))
	if err != nil {
		t.Fatal(err)
	}
	st := doc.Style()
	for n := range doc.Nodes() {
		if n.Kind() == ElementNode && n.Name() == "p" {
			st.ComputedStyle(n)
			if set := st.matcher.m.classSets[n.id]; len(set) != 500 {
				t.Errorf("set of %d names, want 500", len(set))
			}
		}
	}
}
