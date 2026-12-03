package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

func TestStepsPositionLayersDisplay(t *testing.T) {
	const page = `<style>
#a{transition-timing-function:steps(2,jump-start),steps(3,jump-end),steps(4,jump-none),steps(5,jump-both),steps(6,end),steps(7,start)}
#b{object-position:top 0 right 1px}
#c{object-position:left 0 bottom 0}
#d{background-image:linear-gradient(red,red);background-position:left,right;background-size:10px,20px;background-repeat:no-repeat,repeat-x;background-clip:content-box,border-box;background-attachment:fixed,local;background-blend-mode:multiply,screen}
#e{background-image:none,none,none;background-repeat:repeat-x;background-size:1px 2px,3px 4px}
#f{background-image:url("a,b.png"),none;background-position:right}
#g{float:left;display:inline-flex}
#h{display:inline-flex}
#i{position:absolute;display:table-cell}
#j{float:left;display:inherit}
#k{background-size:50%}#l{background-image:none,none,none;background-size:auto auto,cover,10px 5%}#m{background-size:calc(1px + 2px)}
</style><div id=a></div><div id=b></div><div id=c></div><div id=d></div><div id=e></div><div id=f></div><div id=g></div><div id=h></div><div id=i></div><div id=j></div><div id=k></div><div id=l></div><div id=m></div>`
	doc, err := onehtml.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	st := doc.Style()
	get := func(id, prop string) string {
		return st.ComputedStyle(byID(t, doc, id)).Get(prop)
	}
	tests := []struct{ id, prop, want string }{
		{"a", "transition-timing-function", "steps(2, jump-start), steps(3), steps(4, jump-none), steps(5, jump-both), steps(6), steps(7, start)"},
		{"b", "object-position", "calc(100% - 1px) 0px"},
		{"c", "object-position", "0px 100%"},
		{"d", "background-position-x", "0%"},
		{"d", "background-position-y", "50%"},
		{"d", "background-size", "10px auto"},
		{"d", "background-repeat", "no-repeat"},
		{"d", "background-clip", "content-box"},
		{"d", "background-attachment", "fixed"},
		{"d", "background-blend-mode", "multiply"},
		{"e", "background-repeat", "repeat-x, repeat-x, repeat-x"},
		{"e", "background-size", "1px 2px, 3px 4px, 1px 2px"},
		{"e", "background-origin", "padding-box, padding-box, padding-box"},
		{"f", "background-position-x", "100%, 100%"},
		{"k", "background-size", "50% auto"},
		{"l", "background-size", "auto, cover, 10px 5%"},
		{"m", "background-size", "3px auto"},
	}
	for _, tc := range tests {
		if got := get(tc.id, tc.prop); got != tc.want {
			t.Errorf("#%s %s = %q, want %q", tc.id, tc.prop, got, tc.want)
		}
	}
	disp := []struct{ id, computed, specified string }{
		{"g", "flex", "inline-flex"},
		{"h", "inline-flex", "inline-flex"},
		{"i", "block", "table-cell"},
		{"j", "block", "block"},
	}
	for _, tc := range disp {
		cs := st.ComputedStyle(byID(t, doc, tc.id))
		if got := cs.Get("display"); got != tc.computed {
			t.Errorf("#%s display = %q, want %q", tc.id, got, tc.computed)
		}
		if got := cs.SpecifiedDisplay(); got != tc.specified {
			t.Errorf("#%s SpecifiedDisplay = %q, want %q", tc.id, got, tc.specified)
		}
	}
	var none *onehtml.ComputedStyle
	if none.SpecifiedDisplay() != "" {
		t.Error("nil ComputedStyle should give an empty display")
	}
}
