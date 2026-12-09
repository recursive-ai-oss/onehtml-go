package onehtml_test

import "testing"

// TestFirstLineStyleResolvesEmAgainstFirstLine: CSS Pseudo 4, 3.1.1.
func TestFirstLineStyleResolvesEmAgainstFirstLine(t *testing.T) {
	doc, st := shadowStyled(t, `<style>div::first-line{font-size:20px}</style>
<div style="font-size:10px"><p style="display:inline"><span id=s style="font-size:2em;display:inline">x</span></p></div>`)
	s := doc.ElementByID("s")
	if got := st.ComputedStyle(s).Get("font-size"); got != "20px" {
		t.Errorf("ordinary style: %s, want 20px (2em of 10px)", got)
	}
	if got := st.FirstLineStyle(s).Get("font-size"); got != "40px" {
		t.Errorf("first-line style: %s, want 40px (2em of the 20px first line)", got)
	}
	// With no ::first-line rule the two agree.
	doc2, st2 := shadowStyled(t, `<div style="font-size:10px"><span id=s style="font-size:2em">x</span></div>`)
	if got := st2.FirstLineStyle(doc2.ElementByID("s")).Get("font-size"); got != "20px" {
		t.Errorf("no first-line rule: %s", got)
	}
}
