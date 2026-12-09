package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// TestRegisteredNonInheritingExplicitInherit: an explicit inherit takes the
// parent's computed value even when the property does not inherit by default;
// unset takes the initial value (Cascade 5 section 7.3).
func TestRegisteredNonInheritingExplicitInherit(t *testing.T) {
	const sheet = `<style>@property --n{syntax:"<length>";inherits:false;initial-value:1px}
	#p{--n:20px}
	#a{--n:inherit;width:var(--n)}
	#b{--n:unset;width:var(--n)}
	#c{width:var(--n)}
	#d{--n:var(--missing,inherit);width:var(--n)}</style>
	<div id=p><div id=a></div><div id=b></div><div id=c></div><div id=d></div></div>`
	for _, c := range []struct{ id, want string }{
		{"a", "20px"}, {"b", "1px"}, {"c", "1px"}, {"d", "20px"},
	} {
		t.Run(c.id, func(t *testing.T) {
			doc, st := styled(t, sheet, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, c.id)).Get("width"); got != c.want {
				t.Errorf("width = %q, want %q", got, c.want)
			}
		})
	}
}

// TestDisplayMath: display: math is inline math, which blockifies to block math
// (Display 3 section 2, MathML Core section 3.1).
func TestDisplayMath(t *testing.T) {
	const sheet = `<style>#a{display:math}#b{display:inline math}#c{display:block math}
	#d{display:math;float:left}</style><div id=a></div><div id=b></div><div id=c></div><div id=d></div>`
	doc, st := styled(t, sheet, onehtml.StyleContext{})
	for _, c := range []struct{ id, want string }{
		{"a", "math"}, {"b", "math"}, {"c", "block math"}, {"d", "block math"},
	} {
		if got := st.ComputedStyle(byID(t, doc, c.id)).Get("display"); got != c.want {
			t.Errorf("#%s display = %q, want %q", c.id, got, c.want)
		}
	}
}
