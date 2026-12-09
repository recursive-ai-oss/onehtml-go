package style

import "testing"

func TestRoundCSSOM(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"13.333333333333334px", "13.3333px"},
		{"-1.23456789em", "-1.234568em"},
		{"calc(33.333333333% + 1.00000004px)", "calc(33.333333% + 1px)"},
		{"url(\"a1.23456789.png\") 0.123456789", "url(\"a1.23456789.png\") 0.123457"},
		{"#1e3f2a 'x 1.23456789'", "#1e3f2a 'x 1.23456789'"},
		{"Font1 1.5e3px", "Font1 1500px"},
		{"10px 2.5em", "10px 2.5em"},
	} {
		if got := roundCSSOM(c.in); got != c.want {
			t.Errorf("roundCSSOM(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
