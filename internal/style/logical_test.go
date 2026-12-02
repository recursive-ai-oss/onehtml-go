package style

import "testing"

// Logical properties stand for the physical ones the element's writing mode
// and direction select, ordered with them by the cascade (Logical 1, section 4).
func TestLogicalMapping(t *testing.T) {
	runs := []row{
		{"margin-inline-start:7px", "margin-left", "7px", "ltr: inline-start is left"},
		{"direction:rtl;margin-inline-start:7px", "margin-right", "7px", "rtl: inline-start is right"},
		{"margin-block-start:7px", "margin-top", "7px", "horizontal-tb: block-start is top"},
		{"writing-mode:vertical-rl;margin-block-start:7px", "margin-right", "7px", "vertical-rl: block-start is right"},
		{"writing-mode:vertical-lr;margin-block-start:7px", "margin-left", "7px", "vertical-lr: block-start is left"},
		{"writing-mode:vertical-rl;margin-inline-start:7px", "margin-top", "7px", "vertical: inline-start is top"},
		{"writing-mode:sideways-lr;margin-inline-start:7px", "margin-bottom", "7px", "sideways-lr runs bottom to top"},
		{"margin-left:9px;margin-inline-start:7px", "margin-left", "7px", "later logical beats earlier physical"},
		{"margin-inline-start:7px;margin-left:9px", "margin-left", "9px", "later physical beats earlier logical"},
		{"margin-left:9px", "margin-inline-start", "9px", "reading a logical property reads its physical one"},
		{"inline-size:10px", "width", "10px", "inline-size is width in horizontal-tb"},
		{"writing-mode:vertical-rl;inline-size:10px", "height", "10px", "inline-size is height in vertical modes"},
		{"block-size:10px", "height", "10px", "block-size is height in horizontal-tb"},
		{"inset-inline-start:3px", "left", "3px", "inset-inline-start"},
		{"padding-inline-end:5px", "padding-right", "5px", "padding-inline-end"},
		{"border-inline-start-width:2px;border-inline-start-style:solid", "border-left-width", "2px", "border width"},
		{"margin-inline:1px 2px", "margin-right", "2px", "a logical shorthand reaches both sides"},
		{"direction:rtl;margin-inline:1px 2px", "margin-left", "2px", "a logical shorthand under rtl"},
		{"border-start-end-radius:4px", "border-top-right-radius", "4px", "corner, ltr horizontal"},
		{"direction:rtl;border-start-end-radius:4px", "border-top-left-radius", "4px", "corner, rtl"},
		{"border-block:2px solid red", "border-bottom-width", "2px", "border-block reaches top and bottom"},
		{"border-inline:2px solid red", "border-left-style", "solid", "border-inline reaches left and right"},
	}
	runRows(t, runs)
}

// The mode of an element comes from itself or, inherited, its parent.
func TestLogicalModeInherits(t *testing.T) {
	s := styleOf("direction:rtl;writing-mode:vertical-rl", "margin-inline-start:7px")
	if got := s.Get("margin-bottom"); got != "7px" {
		t.Errorf("margin-bottom = %q: rtl vertical-rl inline-start is bottom", got)
	}
	if got := s.Get("margin-top"); got != "0px" {
		t.Errorf("margin-top = %q", got)
	}
	if got := styleOf("direction:rtl", "direction:inherit;margin-inline-start:7px").Get("margin-right"); got != "7px" {
		t.Errorf("inherit: margin-right = %q", got)
	}
}

func TestWhiteSpaceAndTextWrap(t *testing.T) {
	runRows(t, []row{
		{"white-space:nowrap", "text-wrap-mode", "nowrap", "white-space: nowrap"},
		{"white-space:nowrap", "white-space-collapse", "collapse", "white-space: nowrap"},
		{"white-space:pre", "white-space-collapse", "preserve", "pre"},
		{"white-space:pre", "text-wrap-mode", "nowrap", "pre"},
		{"white-space:pre-wrap", "text-wrap-mode", "wrap", "pre-wrap"},
		{"white-space:pre-line", "white-space-collapse", "preserve-breaks", "pre-line"},
		{"white-space:break-spaces", "white-space", "break-spaces", "break-spaces"},
		{"white-space:preserve nowrap", "white-space", "pre", "component form"},
		{"white-space:nowrap", "white-space", "nowrap", "serialization"},
		{"", "white-space", "normal", "initial"},
		{"white-space:pre-line", "white-space", "pre-line", "serialization"},
		{"text-wrap:balance", "text-wrap-style", "balance", "text-wrap"},
		{"text-wrap:balance", "text-wrap-mode", "wrap", "text-wrap"},
		{"text-wrap:nowrap", "text-wrap-mode", "nowrap", "text-wrap"},
		{"text-wrap:nowrap balance", "text-wrap", "nowrap balance", "serialization"},
		{"text-wrap:pretty", "text-wrap", "pretty", "serialization"},
		{"white-space:bogus", "white-space", "normal", "invalid value is dropped"},
	})
}

func TestBrowserLonghands(t *testing.T) {
	runRows(t, []row{
		{"", "text-align", "start", "initial"},
		{"text-align:center", "text-align", "center", "declared"},
		{"", "vertical-align", "baseline", "initial"},
		{"vertical-align:middle", "vertical-align", "middle", "declared"},
	})
	if got := styleOf("text-align:right", "").Get("text-align"); got != "right" {
		t.Errorf("text-align inherits: %q", got)
	}
}

func TestBorderRadiusSerialization(t *testing.T) {
	runRows(t, []row{
		{"border-radius:4px", "border-radius", "4px", "one value"},
		{"border-radius:1px 2px", "border-radius", "1px 2px", "two values"},
		{"border-radius:1px 2px 3px", "border-radius", "1px 2px 3px", "three values"},
		{"border-radius:1px 2px 3px 4px", "border-radius", "1px 2px 3px 4px", "four values"},
		{"border-radius:1px / 2px", "border-radius", "1px / 2px", "elliptical"},
		{"border-radius:1px 2px / 3px 4px", "border-radius", "1px 2px / 3px 4px", "elliptical pairs"},
	})
}

// Winner says which declaration supplied a value.
func TestWinner(t *testing.T) {
	ds := ParseInline("color:red;color:blue;--x:1")
	s := Compute(nil, Compute(nil, nil, nil), ds)
	if d, inh, init, ok := s.Winner("color"); !ok || d != ds[1] || inh || init {
		t.Errorf("color: %v %v %v %v", d, inh, init, ok)
	}
	if d, _, _, ok := s.Winner("--x"); !ok || d != ds[2] {
		t.Errorf("--x: %v %v", d, ok)
	}
	if _, inh, _, ok := s.Winner("font-size"); !ok || !inh {
		t.Errorf("font-size is inherited: %v %v", inh, ok)
	}
	if _, _, init, ok := s.Winner("margin-top"); !ok || !init {
		t.Errorf("margin-top is initial")
	}
	if _, _, _, ok := s.Winner("margin"); ok {
		t.Errorf("a shorthand has no winner")
	}
	if _, _, _, ok := s.Winner("nonsense"); ok {
		t.Errorf("unknown property")
	}
}
