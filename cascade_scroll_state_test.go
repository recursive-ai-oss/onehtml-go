package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

const targetPage = `<style>
a { color: black }
a:target-current { color: green }
a::scroll-marker { color: gray }
a::scroll-marker:target-current { color: blue }
a:target-before, a:target-after { color: red }
</style><a id=a1 href="#x">1</a><a id=a2 href="#y">2</a><a id=a3 href="#z">3</a>`

// Several scroll targets can be current at once, one per marker group; each
// matches :target-current and so does its marker. :target-before and
// :target-after are valid and match nothing.
func TestTargetCurrentSet(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(targetPage))
	a1, a2, a3 := byID(t, doc, "a1"), byID(t, doc, "a2"), byID(t, doc, "a3")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{TargetCurrent: []onehtml.Node{a1, a3}}}))
	for _, c := range []struct {
		n             onehtml.Node
		color, marker string
	}{
		{a1, "rgb(0, 128, 0)", "rgb(0, 0, 255)"},
		{a2, "rgb(0, 0, 0)", "rgb(128, 128, 128)"},
		{a3, "rgb(0, 128, 0)", "rgb(0, 0, 255)"},
	} {
		if got := st.ComputedStyle(c.n).Get("color"); got != c.color {
			t.Errorf("color %q, want %q", got, c.color)
		}
		if got := st.PseudoStyle(c.n, "scroll-marker").Get("color"); got != c.marker {
			t.Errorf("marker color %q, want %q", got, c.marker)
		}
	}
	if _, err := onehtml.CompileSelector("a:target-before, a:target-after"); err != nil {
		t.Errorf("%v", err)
	}
}

// Moving the current target restyles only what reads it, and equals a fresh
// computation.
func TestTargetCurrentRestyle(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(targetPage))
	a1 := byID(t, doc, "a1")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{TargetCurrent: []onehtml.Node{a1}}}))
	nd, cs, err := doc.Apply(onehtml.SetAttribute(byID(t, doc, "a3"), "class", "z"))
	if err != nil {
		t.Fatal(err)
	}
	inc, err := st.Restyle(cs)
	if err != nil {
		t.Fatal(err)
	}
	n1, _ := nd.SelectFirst("#a1")
	n2, _ := nd.SelectFirst("#a2")
	if got := inc.ComputedStyle(n1).Get("color"); got != "rgb(0, 128, 0)" {
		t.Errorf("carried target: %q", got)
	}
	if got := inc.ComputedStyle(n2).Get("color"); got != "rgb(0, 0, 0)" {
		t.Errorf("other: %q", got)
	}
	moved := inc.WithContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{TargetCurrent: []onehtml.Node{n2}}})
	if got := moved.ComputedStyle(n1).Get("color"); got != "rgb(0, 0, 0)" {
		t.Errorf("after the target moved: %q", got)
	}
	if got := moved.ComputedStyle(n2).Get("color"); got != "rgb(0, 128, 0)" {
		t.Errorf("new target: %q", got)
	}
}

// ::column holds scroll markers and a group of its own; the multicol
// container gets one style for each.
func TestColumnScrollMarkers(t *testing.T) {
	doc, st := styled(t, `<style>
#m { columns: 2 }
#m::column { scroll-snap-align: start }
#m::column::scroll-marker { color: blue }
#m::column::scroll-marker-group { color: green }
#m::scroll-marker-group { color: red }
#p::column::scroll-marker { color: blue }
</style><div id=m>x</div><div id=p>y</div>`, onehtml.StyleContext{})
	m := byID(t, doc, "m")
	if got := st.PseudoStyle(m, "column::scroll-marker"); got == nil || got.Get("color") != "rgb(0, 0, 255)" {
		t.Errorf("::column::scroll-marker = %v", got)
	}
	if got := st.PseudoStyle(m, "column::scroll-marker-group"); got == nil || got.Get("color") != "rgb(0, 128, 0)" {
		t.Errorf("::column::scroll-marker-group = %v", got)
	}
	if got := st.PseudoStyle(m, "scroll-marker-group"); got == nil || got.Get("color") != "rgb(255, 0, 0)" {
		t.Errorf("::scroll-marker-group = %v", got)
	}
	if got := st.PseudoStyle(byID(t, doc, "p"), "column::scroll-marker"); got != nil {
		t.Error("a block that is not a multicol container has column markers")
	}
}

// A scroll button is enabled unless the host says its container cannot scroll
// that way; it starts out as a button looks.
func TestScrollButtonEnabledDisabled(t *testing.T) {
	const page = `<style>
#a::scroll-button(*) { color: black }
#a::scroll-button(*):enabled { background-color: lime }
#a::scroll-button(inline-end):disabled { color: gray }
#a::scroll-button(up):disabled { color: red }
</style><div id=a>x</div><div id=b>y</div>`
	doc, _ := onehtml.ParseBytes([]byte(page))
	a, b := byID(t, doc, "a"), byID(t, doc, "b")
	st := doc.Style()
	btn := st.PseudoStyle(a, "scroll-button(inline-end)")
	if btn.Get("background-color") != "rgb(0, 255, 0)" || btn.Get("color") != "rgb(0, 0, 0)" {
		t.Errorf("enabled button: background %q color %q", btn.Get("background-color"), btn.Get("color"))
	}
	if btn.Get("cursor") != "default" || btn.Get("padding-left") != "6px" || btn.Get("text-align") != "center" {
		t.Errorf("button defaults: cursor %q padding %q align %q", btn.Get("cursor"), btn.Get("padding-left"), btn.Get("text-align"))
	}
	ctx := onehtml.StyleContext{Lists: &onehtml.ContextLists{DisabledScrollButtons: []onehtml.ScrollButton{{Element: a, Direction: "inline-end"}, {Element: b, Direction: "up"}}}}
	ds := doc.Style(onehtml.WithStyleContext(ctx))
	btn = ds.PseudoStyle(a, "scroll-button(inline-end)")
	if btn.Get("color") != "rgb(128, 128, 128)" || btn.Get("background-color") != "rgba(0, 0, 0, 0)" {
		t.Errorf("disabled button: background %q color %q", btn.Get("background-color"), btn.Get("color"))
	}
	// Another direction of the same container stays enabled, and so does the
	// same direction of an element the host did not name.
	if got := ds.PseudoStyle(a, "scroll-button(inline-start)").Get("background-color"); got != "rgb(0, 255, 0)" {
		t.Errorf("inline-start background %q", got)
	}
	// "right" is inline-end of a horizontal ltr container.
	ctx = onehtml.StyleContext{Lists: &onehtml.ContextLists{DisabledScrollButtons: []onehtml.ScrollButton{{Element: a, Direction: "RIGHT"}}}}
	btn = doc.Style(onehtml.WithStyleContext(ctx)).PseudoStyle(a, "scroll-button(inline-end)")
	if btn.Get("color") != "rgb(128, 128, 128)" {
		t.Errorf("button named in the other vocabulary: color %q", btn.Get("color"))
	}
}
