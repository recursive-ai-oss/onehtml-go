package onehtml_test

import (
	"fmt"
	"testing"
)

// Names of @position-try are tree-scoped: a reference finds the rule of the
// tree its declaration came from, then those of the host trees outwards,
// whatever the order of the rules.
func TestPositionTryTreeScoped(t *testing.T) {
	outer := `@position-try --f{position-area:right center} @position-try --only-doc{position-area:top}
x-a::part(p){position-try-fallbacks:--f}
#host{position-try:--f}`
	inner := `@position-try --f{position-area:center} @position-try --inner{position-area:bottom}
#in{position-try-fallbacks:--f} #in2{position-try-fallbacks:--only-doc} #in3{position-try-fallbacks:--inner}`
	body := `<x-a id=host><template shadowrootmode=open>%s<span id=in></span><span id=in2></span><span id=in3></span><span id=sp part=p></span>
<x-b id=h2><template shadowrootmode=open><style>#deep{position-try-fallbacks:--f}</style><i id=deep></i></template></x-b></template></x-a>`
	for _, after := range []bool{false, true} {
		// The document's sheet before or after the shadow host: the winner
		// of a name inside the shadow tree must not depend on it.
		page := "<style>" + outer + "</style>" + fmt.Sprintf(body, "<style>"+inner+"</style>")
		if after {
			page = fmt.Sprintf(body, "<style>"+inner+"</style>") + "<style>" + outer + "</style>"
		}
		doc, st := shadowStyled(t, page)
		area := func(id, name string) string {
			r, ok := st.PositionTryFor(find(t, doc, id), name)
			if !ok {
				return "none"
			}
			return r.Declarations[0].Value
		}
		for _, c := range []struct{ id, name, want string }{
			{"in", "--f", "center"},
			{"in2", "--only-doc", "top"},
			{"in3", "--inner", "bottom"},
			{"host", "--f", "right center"},
			{"sp", "--f", "right center"},
			{"deep", "--f", "center"},
			{"host", "--inner", "none"},
			{"in", "--missing", "none"},
		} {
			if got := area(c.id, c.name); got != c.want {
				t.Errorf("after=%v %s %s: %q, want %q", after, c.id, c.name, got, c.want)
			}
		}
	}
}
