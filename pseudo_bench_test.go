package onehtml

import (
	"strings"
	"testing"
)

var scrollButtonDirs = []string{"up", "down", "left", "right", "block-start", "block-end", "inline-start", "inline-end", "prev", "next"}

func parseStyled(t testing.TB, html string) (*Document, *Styles) {
	t.Helper()
	d, err := ParseBytes([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	return d, d.Style()
}

func benchPseudoDoc(b *testing.B, withRules bool) (*Styles, []Node) {
	var sb strings.Builder
	if withRules {
		sb.WriteString("<style>.x::scroll-button(*){color:red}</style>")
	} else {
		sb.WriteString("<style>li::before{content:\"x\"}</style>")
	}
	sb.WriteString("<ul>")
	for range 5000 {
		sb.WriteString("<li>row")
	}
	d, s := parseStyled(b, sb.String())
	var els []Node
	for x := range d.Root().Descendants() {
		if x.Kind() == ElementNode {
			els = append(els, x)
		}
	}
	return s, els
}

func BenchmarkPseudoStyleScrollButton(b *testing.B) {
	for _, c := range []struct {
		name  string
		rules bool
	}{{"no-rules", false}, {"rules", true}} {
		b.Run(c.name, func(b *testing.B) {
			s, els := benchPseudoDoc(b, c.rules)
			kinds := make([]string, 4)
			for i, dir := range scrollButtonDirs[:4] {
				kinds[i] = "scroll-button(" + dir + ")"
			}
			b.ReportAllocs()
			for b.Loop() {
				for _, e := range els {
					for _, k := range kinds {
						s.PseudoStyle(e, k)
					}
				}
			}
		})
	}
}

func BenchmarkLoadAndScrollButtons(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("<style>li::before{content:\"x\"}</style><ul>")
	for range 5000 {
		sb.WriteString("<li>row")
	}
	b.ReportAllocs()
	for b.Loop() {
		d, s := parseStyled(b, sb.String())
		for x := range d.Root().Descendants() {
			if x.Kind() != ElementNode {
				continue
			}
			s.ComputedStyle(x).Get("display")
			for _, dir := range scrollButtonDirs[:4] {
				s.PseudoStyle(x, "scroll-button("+dir+")")
			}
		}
	}
}

func BenchmarkGetExact(b *testing.B) {
	_, s := parseStyled(b, "<div style=\"width:10px\">x</div>")
	var x Node
	for y := range s.doc.Root().Descendants() {
		if y.Is("div") {
			x = y
		}
	}
	cs := s.ComputedStyle(x)
	props := []string{"width", "height", "margin-top", "padding-left", "display", "color", "font-size", "line-height"}
	b.ReportAllocs()
	for b.Loop() {
		for _, p := range props {
			cs.GetExact(p)
		}
	}
}
