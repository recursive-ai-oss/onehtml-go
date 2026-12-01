package style

import "testing"

// styleOf computes the style of an element with the given inline declarations
// under a parent computed from parentCSS, itself under a bare root.
func styleOf(parentCSS, css string) *Style {
	root := Compute(nil, nil, nil)
	parent := Compute(nil, root, ParseInline(parentCSS))
	return Compute(nil, parent, ParseInline(css))
}

// computed returns the computed value of prop for an element styled with css.
func computed(css, prop string) string { return styleOf("", css).Get(prop) }

type row struct{ css, prop, want, clause string }

func runRows(t *testing.T, rows []row) {
	t.Helper()
	for _, r := range rows {
		if got := computed(r.css, r.prop); got != r.want {
			t.Errorf("%s {%s}: %s = %q, want %q (%s)", "el", r.css, r.prop, got, r.want, r.clause)
		}
	}
}
