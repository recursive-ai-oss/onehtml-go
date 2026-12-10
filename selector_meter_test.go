package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// A meter is in the optimum, suboptimum or even-less-good region by where its
// value falls against low, high and optimum (HTML Standard, "Rendering").
func TestMeterRegions(t *testing.T) {
	for _, c := range []struct {
		name, attrs, region string
	}{
		{"defaults", "value=0.5", "optimum"},
		{"middle optimum, value inside", "min=0 max=100 low=25 high=75 optimum=50 value=40", "optimum"},
		{"middle optimum, value low", "min=0 max=100 low=25 high=75 optimum=50 value=10", "suboptimum"},
		{"middle optimum, value high", "min=0 max=100 low=25 high=75 optimum=50 value=90", "suboptimum"},
		{"low is best, value low", "min=0 max=100 low=25 high=75 optimum=10 value=20", "optimum"},
		{"low is best, value middle", "min=0 max=100 low=25 high=75 optimum=10 value=50", "suboptimum"},
		{"low is best, value high", "min=0 max=100 low=25 high=75 optimum=10 value=80", "even-less-good"},
		{"high is best, value high", "min=0 max=100 low=25 high=75 optimum=90 value=80", "optimum"},
		{"high is best, value middle", "min=0 max=100 low=25 high=75 optimum=90 value=50", "suboptimum"},
		{"high is best, value low", "min=0 max=100 low=25 high=75 optimum=90 value=5", "even-less-good"},
		{"value clamps to max", "min=0 max=10 low=2 high=8 optimum=9 value=500", "optimum"},
		{"optimum on the boundary", "min=0 max=100 low=25 high=75 optimum=25 value=50", "optimum"},
		{"junk reads as the default", "min=x max=100 low=25abc high=75 optimum=10 value=80", "even-less-good"},
	} {
		doc, err := onehtml.ParseBytes([]byte(`<meter id=m ` + c.attrs + `></meter>`))
		if err != nil {
			t.Fatal(err)
		}
		m := byID(t, doc, "m")
		for _, r := range []string{"optimum", "suboptimum", "even-less-good"} {
			ok, err := m.Matches(":" + r)
			if err != nil {
				t.Fatal(err)
			}
			if ok != (r == c.region) {
				t.Errorf("%s: :%s = %v, want region %s", c.name, r, ok, c.region)
			}
		}
	}
	doc, _ := onehtml.ParseBytes([]byte(`<div id=d></div><progress id=p value=1></progress>`))
	for _, id := range []string{"d", "p"} {
		if ok, _ := byID(t, doc, id).Matches(":optimum, :suboptimum, :even-less-good"); ok {
			t.Errorf("#%s matched a meter region", id)
		}
	}
}

// The parts of a meter are styled through ::slider-track and ::slider-fill
// and the names of the browsers, the fill by the region of the value.
func TestMeterParts(t *testing.T) {
	doc, st := styled(t, `<style>
meter::-webkit-meter-optimum-value { color: green }
meter::-webkit-meter-suboptimum-value { color: orange }
meter::-webkit-meter-even-less-good-value { color: red }
meter::-webkit-meter-bar { padding-top: 3px }
meter:optimum::slider-fill { width: 7px }
</style><meter id=a min=0 max=100 low=25 high=75 optimum=50 value=50></meter>
<meter id=b min=0 max=100 low=25 high=75 optimum=50 value=90></meter>
<meter id=c min=0 max=100 low=25 high=75 optimum=10 value=90></meter><input id=i>`, onehtml.StyleContext{})
	for id, want := range map[string]string{"a": "rgb(0, 128, 0)", "b": "rgb(255, 165, 0)", "c": "rgb(255, 0, 0)"} {
		fill := st.PseudoStyle(byID(t, doc, id), "slider-fill")
		if fill == nil || fill.Get("color") != want {
			t.Errorf("#%s fill color = %v, want %s", id, fill, want)
		}
	}
	a := byID(t, doc, "a")
	if got := st.PseudoStyle(a, "slider-fill").Get("width"); got != "7px" {
		t.Errorf("meter:optimum::slider-fill width = %q", got)
	}
	if got := st.PseudoStyle(byID(t, doc, "b"), "slider-fill").Get("width"); got != "auto" {
		t.Errorf("suboptimum fill width = %q", got)
	}
	track := st.PseudoStyle(a, "slider-track")
	if track == nil || track.Get("padding-top") != "3px" || track.Get("block-size") != "16px" {
		t.Errorf("track: %v", track)
	}
	if st.PseudoStyle(byID(t, doc, "i"), "slider-track") != nil {
		t.Error("a text input has a slider track")
	}
}

// Editing an attribute restyles the region selectors: the restyled style equals
// a fresh one.
func TestMeterRegionRestyle(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>meter:optimum { color: green } meter:even-less-good { color: red }</style><meter id=m min=0 max=10 low=3 high=7 optimum=1 value=2></meter>`))
	st := doc.Style()
	m := byID(t, doc, "m")
	if got := st.ComputedStyle(m).Get("color"); got != "rgb(0, 128, 0)" {
		t.Fatalf("before: %q", got)
	}
	nd, cs, err := doc.Apply(onehtml.SetAttribute(m, "value", "9"))
	if err != nil {
		t.Fatal(err)
	}
	inc, err := st.Restyle(cs)
	if err != nil {
		t.Fatal(err)
	}
	nm, _ := nd.SelectFirst("#m")
	if got, want := inc.ComputedStyle(nm).Get("color"), nd.Style().ComputedStyle(nm).Get("color"); got != want || got != "rgb(255, 0, 0)" {
		t.Errorf("restyled %q, fresh %q", got, want)
	}
}
