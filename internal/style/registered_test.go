package style

import "testing"

func TestNewRegistration(t *testing.T) {
	cases := []struct {
		name, syntax, initial string
		hasInitial, ok        bool
		want                  string // computed initial value
	}{
		{"--a", "<length>", "1px", true, true, "1px"},
		{"--a", "<length>", "calc(1px + 2px)", true, true, "3px"},
		{"--a", "<length>", "", false, false, ""},        // needs an initial value
		{"--a", "<length>", "2em", true, false, ""},      // depends on the element
		{"--a", "<length>", "var(--b)", true, false, ""}, // so does var()
		{"--a", "<length>", "red", true, false, ""},
		{"--a", "*", "", false, true, ""},
		{"--a", "*", "anything at all", true, true, "anything at all"},
		{"--a", "<length> | auto", "auto", true, true, "auto"},
		{"--a", "<length>+", "1px 2px", true, true, "1px 2px"},
		{"--a", "<length>#", "1px,2px", true, true, "1px, 2px"},
		{"--a", "<color>", "#f00", true, true, "rgb(255, 0, 0)"},
		{"--a", "<transform-list>", "rotate(1deg) scale(2)", true, true, "rotate(1deg) scale(2)"},
		{"--a", "<transform-list>+", "none", true, false, ""},
		{"--a", "<nonsense>", "1", true, false, ""},
		{"--a", "<length>|", "1px", true, false, ""},
		{"--a", "", "1", true, false, ""},
		{"a", "*", "1", true, false, ""},
		{"--", "*", "1", true, false, ""},
	}
	for _, c := range cases {
		r, ok := NewRegistration(c.name, c.syntax, true, c.initial, c.hasInitial)
		if ok != c.ok {
			t.Errorf("%q %q %q: ok = %v, want %v", c.name, c.syntax, c.initial, ok, c.ok)
			continue
		}
		if ok && r.Initial != c.want {
			t.Errorf("%q %q %q: initial %q, want %q", c.name, c.syntax, c.initial, r.Initial, c.want)
		}
	}
}
