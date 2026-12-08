package onehtml_test

import (
	"reflect"
	"testing"

	"recursiveai.org/go/onehtml"
)

func TestGapListExpand(t *testing.T) {
	it := func(vs ...string) onehtml.GapItem[string] { return onehtml.GapItem[string]{Values: vs} }
	rep := func(n int, vs ...string) onehtml.GapItem[string] {
		return onehtml.GapItem[string]{Repeat: true, Count: n, Values: vs}
	}
	auto := func(vs ...string) onehtml.GapItem[string] {
		return onehtml.GapItem[string]{Repeat: true, Auto: true, Values: vs}
	}
	for _, c := range []struct {
		name string
		l    onehtml.GapList[string]
		n    int
		want []string
	}{
		{"single cycles", onehtml.GapList[string]{it("a")}, 3, []string{"a", "a", "a"}},
		{"list cycles", onehtml.GapList[string]{it("a"), it("b")}, 5, []string{"a", "b", "a", "b", "a"}},
		{"integer repeat", onehtml.GapList[string]{it("g"), rep(2, "r", "b"), it("g")}, 6, []string{"g", "r", "b", "r", "b", "g"}},
		{"integer repeat cut", onehtml.GapList[string]{rep(3, "r", "b")}, 3, []string{"r", "b", "r"}},
		{"auto fills the middle", onehtml.GapList[string]{it("g"), auto("r", "b"), it("g")}, 6, []string{"g", "r", "b", "r", "b", "g"}},
		{"auto only", onehtml.GapList[string]{auto("r", "b")}, 3, []string{"r", "b", "r"}},
		{"fewer gaps than leading", onehtml.GapList[string]{it("a"), it("b"), auto("x"), it("c")}, 1, []string{"a"}},
		{"trailing takes the last gaps", onehtml.GapList[string]{it("a"), auto("x"), it("b"), it("c")}, 3, []string{"a", "b", "c"}},
		{"trailing cut", onehtml.GapList[string]{it("a"), it("b"), auto("x"), it("c"), it("d")}, 3, []string{"a", "b", "d"}},
		{"huge repeat is bounded by n", onehtml.GapList[string]{rep(1<<20, "r")}, 2, []string{"r", "r"}},
		{"no gaps", onehtml.GapList[string]{it("a")}, 0, nil},
		{"empty", nil, 4, nil},
	} {
		if got := c.l.Expand(c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestGapAccessors(t *testing.T) {
	doc, st := styled(t, `<div id=a style="color: lime; rule: 3px dotted; row-rule-color: red, repeat(auto, blue); row-rule-width: repeat(auto, 2px); row-rule-style: none, solid; column-rule-inset: 5% 10px / calc(25% + 10px) -3px">`, onehtml.StyleContext{})
	cs := st.ComputedStyle(byID(t, doc, "a"))
	w := cs.GapRuleWidths(onehtml.GapColumn)
	if len(w) != 1 || w[0].Values[0] != 3 {
		t.Errorf("column widths %+v", w)
	}
	if s := cs.GapRuleStyles(onehtml.GapColumn); len(s) != 1 || s[0].Values[0] != "dotted" {
		t.Errorf("column styles %+v", s)
	}
	c := cs.GapRuleColors(onehtml.GapColumn)
	if len(c) != 1 || c[0].Values[0].String() != "rgb(0, 255, 0)" {
		t.Errorf("column colours %+v", c)
	}
	// Row widths are not zeroed as a whole (one style draws); the gap pairing does it.
	rs := cs.GapRules(onehtml.GapRow, 3)
	if len(rs) != 3 || rs[0].Width != 0 || rs[0].Style != "none" || rs[1].Width != 2 || rs[1].Style != "solid" || rs[2].Width != 0 {
		t.Errorf("row rules %+v", rs)
	}
	if got := rs[0].Color.String(); got != "rgb(255, 0, 0)" {
		t.Errorf("row colour 0 %q", got)
	}
	if got := rs[2].Color.String(); got != "rgb(0, 0, 255)" {
		t.Errorf("row colour 2 %q", got)
	}
	in := cs.GapRuleInsets(onehtml.GapColumn)
	if in.CapStart.Percent != 5 || in.CapEnd.Px != 10 || in.JunctionStart.Percent != 25 || in.JunctionStart.Px != 10 || in.JunctionEnd.Px != -3 {
		t.Errorf("insets %+v", in)
	}
	var nilCS *onehtml.ComputedStyle
	if nilCS.GapRuleWidths(onehtml.GapRow) != nil || nilCS.GapRules(onehtml.GapRow, 2) != nil {
		t.Error("a nil style must give empty lists")
	}
}
