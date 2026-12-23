package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

func nodes(t *testing.T, doc *onehtml.Document, ids ...string) []onehtml.Node {
	var out []onehtml.Node
	for _, id := range ids {
		out = append(out, byID(t, doc, id))
	}
	return out
}

// The caller says which media elements are playing, paused, muted and so on;
// the pseudo-classes match nothing else (Selectors 4 section 11.3).
func TestMediaStates(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
video:playing{--s:playing} video:paused{--s:paused} video:seeking{--k:1} video:buffering{--b:1}
video:stalled{--st:1} video:muted{--m:1} video:volume-locked{--l:1} div:playing{--s:div}
</style><video id=v></video><audio id=a></audio><div id=d></div>`))
	v, a, d := byID(t, doc, "v"), byID(t, doc, "a"), byID(t, doc, "d")
	none := doc.Style().ComputedStyle(v)
	for _, p := range []string{"--s", "--k", "--b", "--st", "--m", "--l"} {
		if got := none.Get(p); got != "" {
			t.Errorf("without state, %s = %q", p, got)
		}
	}
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Playing: []onehtml.Node{v, d}, Seeking: []onehtml.Node{v}, Buffering: []onehtml.Node{v}, Stalled: []onehtml.Node{v}, Muted: []onehtml.Node{v, a}, VolumeLocked: []onehtml.Node{v}}}))
	cs := st.ComputedStyle(v)
	for p, want := range map[string]string{"--s": "playing", "--k": "1", "--b": "1", "--st": "1", "--m": "1", "--l": "1"} {
		if got := cs.Get(p); got != want {
			t.Errorf("%s = %q, want %q", p, got, want)
		}
	}
	if got := st.ComputedStyle(d).Get("--s"); got != "" {
		t.Errorf("a div matched :playing: %q", got)
	}
	// Toggling the state through WithContext restyles.
	st = st.WithContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Paused: []onehtml.Node{v}}})
	if got := st.ComputedStyle(v).Get("--s"); got != "paused" {
		t.Errorf("after pausing, --s = %q", got)
	}
}

// The media state survives an edit elsewhere in the document, and equals a
// fresh computation.
func TestMediaStateRestyle(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>video:playing{color:red}</style><video id=v></video><p id=p>x</p>`))
	v := byID(t, doc, "v")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Playing: []onehtml.Node{v}}}))
	nd, cs, err := doc.Apply(onehtml.SetAttribute(byID(t, doc, "p"), "title", "t"))
	if err != nil {
		t.Fatal(err)
	}
	ns, err := st.Restyle(cs)
	if err != nil {
		t.Fatal(err)
	}
	if got := ns.ComputedStyle(byID(t, nd, "v")).Get("color"); got != "rgb(255, 0, 0)" {
		t.Errorf("after restyle, color = %q", got)
	}
}

// :open follows the host for select and input pickers and the attribute for
// details and dialog; :closed is its complement on the same elements.
func TestOpenState(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
select:open,input:open,details:open,dialog:open{--o:open} select:closed,input:closed,details:closed,dialog:closed{--o:closed}
</style><select id=s></select><input id=d type=date><input id=t type=text><details id=de open></details>
<details id=dc></details><dialog id=di open></dialog><div id=x></div>`))
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Open: nodes(t, doc, "s", "t", "x")}}))
	for id, want := range map[string]string{"s": "open", "d": "closed", "t": "", "de": "open", "dc": "closed", "di": "open", "x": ""} {
		if got := st.ComputedStyle(byID(t, doc, id)).Get("--o"); got != want {
			t.Errorf("#%s --o = %q, want %q", id, got, want)
		}
	}
}

// app-region and user-select are not inherited; -webkit-user-select is an
// alias of user-select (CSS UI 4 section 6.1).
func TestAppRegionAndUserSelect(t *testing.T) {
	doc, st := styled(t, `<style>#p{app-region:drag;-webkit-user-select:none} #q{-webkit-app-region:no-drag;user-select:text} #bad{app-region:bogus;user-select:bogus}</style>
<div id=p><span id=c>x</span></div><div id=q></div><div id=bad></div><div id=n></div>`, onehtml.StyleContext{})
	for _, c := range []struct{ id, prop, want string }{
		{"p", "app-region", "drag"}, {"p", "-webkit-app-region", "drag"}, {"c", "app-region", "none"},
		{"q", "app-region", "no-drag"}, {"n", "app-region", "none"}, {"bad", "app-region", "none"},
		{"p", "user-select", "none"}, {"p", "-webkit-user-select", "none"}, {"c", "user-select", "auto"},
		{"q", "-webkit-user-select", "text"}, {"bad", "user-select", "auto"},
	} {
		if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.want)
		}
	}
}

// The corner shape longhands compute per corner, logical ones follow the
// writing mode (CSS Borders 4 section 4).
func TestCornerShapes(t *testing.T) {
	doc, st := styled(t, `<style>#a{corner-shape:squircle;corner-top-left-shape:bevel;corner-start-end-shape:notch}
#b{corner-shape:superellipse(2) scoop;direction:rtl;corner-start-start-shape:round}
#c{corner-top-right-shape:bogus}</style><div id=a></div><div id=b></div><div id=c></div>`, onehtml.StyleContext{})
	for _, c := range []struct{ id, prop, want string }{
		{"a", "corner-top-left-shape", "bevel"}, {"a", "corner-top-right-shape", "notch"},
		{"a", "corner-bottom-right-shape", "squircle"}, {"a", "corner-bottom-left-shape", "squircle"},
		{"b", "corner-top-left-shape", "superellipse(2)"}, {"b", "corner-bottom-left-shape", "scoop"},
		{"b", "corner-top-right-shape", "round"}, {"c", "corner-top-right-shape", "round"},
	} {
		if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.want)
		}
	}
}

const forcedPage = `<style>
#a{color:red;background:linear-gradient(red,blue) rgba(10,20,30,.5);border:2px solid green;outline:1px solid blue;
 box-shadow:0 0 3px red;text-shadow:1px 1px red;accent-color:red;text-decoration:underline red;caret-color:red}
#u{background-image:url(x.png),linear-gradient(red,blue);color:LinkText;border-color:ButtonBorder}
#n{forced-color-adjust:none;color:red;background:blue;box-shadow:0 0 1px red}
#k{color:currentcolor;border:1px solid currentcolor;background-color:transparent}
#t{background-color:#f00}
</style><div id=a><span id=c>x</span><b id=nn style="forced-color-adjust:none"><i id=ni>y</i></b></div>
<div id=u></div><div id=n></div><div id=k></div><div id=t></div><a id=l href=x>l</a><mark id=m>m</mark>`

func TestForcedColors(t *testing.T) {
	doc, st := styled(t, forcedPage, onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true})
	for _, c := range []struct{ id, prop, want string }{
		{"a", "color", "rgb(0, 0, 0)"},
		{"a", "background-color", "rgba(255, 255, 255, 0.5)"},
		{"a", "background-image", "none"},
		{"a", "border-top-color", "rgb(0, 0, 0)"},
		{"a", "outline-color", "rgb(0, 0, 0)"},
		{"a", "text-decoration-color", "rgb(0, 0, 0)"},
		{"a", "caret-color", "rgb(0, 0, 0)"},
		{"a", "box-shadow", "none"},
		{"a", "text-shadow", "none"},
		{"a", "accent-color", "auto"},
		{"a", "color-scheme", "light dark"},
		{"c", "color", "rgb(0, 0, 0)"},
		{"u", "background-image", "url(\"x.png\"), linear-gradient(red, blue)"},
		{"u", "color", "rgb(0, 0, 159)"}, // LinkText of the palette
		{"u", "border-top-color", "rgb(0, 0, 0)"},
		{"n", "color", "rgb(255, 0, 0)"},
		{"n", "background-color", "rgb(0, 0, 255)"},
		{"n", "box-shadow", "rgb(255, 0, 0) 0px 0px 1px"},
		{"ni", "color", "rgb(0, 0, 0)"}, // inherits the forced color; the none above it does not undo it
		{"k", "background-color", "rgba(0, 0, 0, 0)"},
		{"k", "border-top-color", "rgb(0, 0, 0)"},
		{"t", "background-color", "rgb(255, 255, 255)"},
		{"l", "color", "rgb(0, 0, 159)"},
		{"m", "color", "rgb(0, 0, 0)"},
		{"m", "background-color", "rgb(255, 255, 0)"},
	} {
		if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.want)
		}
	}
	// Without forced colors nothing changes.
	doc, st = styled(t, forcedPage, onehtml.StyleContext{})
	if got := st.ComputedStyle(byID(t, doc, "a")).Get("color"); got != "rgb(255, 0, 0)" {
		t.Errorf("unforced color = %q", got)
	}
}

// The preferred scheme picks the dark palette, and the caller's palette
// replaces either.
func TestForcedColorsPalette(t *testing.T) {
	doc, st := styled(t, forcedPage, onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true, DarkScheme: true})
	a := st.ComputedStyle(byID(t, doc, "a"))
	if a.Get("color") != "rgb(255, 255, 255)" || a.Get("background-color") != "rgba(0, 0, 0, 0.5)" {
		t.Errorf("dark: color %q background %q", a.Get("color"), a.Get("background-color"))
	}
	if got := st.ComputedStyle(byID(t, doc, "l")).Get("color"); got != "rgb(255, 255, 0)" {
		t.Errorf("dark link = %q", got)
	}
	doc, st = styled(t, forcedPage, onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true, Lists: &onehtml.ContextLists{SystemColors: map[string]string{
		"CanvasText": "#102030", "canvas": "rgb(1 2 3)", "LinkText": "#00ff00", "bogus": "red", "Highlight": "nonsense"}}})
	if got := st.ComputedStyle(byID(t, doc, "a")).Get("color"); got != "rgb(16, 32, 48)" {
		t.Errorf("palette color = %q", got)
	}
	if got := st.ComputedStyle(byID(t, doc, "t")).Get("background-color"); got != "rgb(1, 2, 3)" {
		t.Errorf("palette background = %q", got)
	}
	if got := st.ComputedStyle(byID(t, doc, "l")).Get("color"); got != "rgb(0, 255, 0)" {
		t.Errorf("palette link = %q", got)
	}
	// The palette also serves the plain mode, and changing it rebuilds.
	doc, st = styled(t, `<p id=p style="color:Canvas;background:Window">x</p>`, onehtml.StyleContext{Lists: &onehtml.ContextLists{SystemColors: map[string]string{"canvas": "#010203"}}})
	p := st.ComputedStyle(byID(t, doc, "p"))
	if p.Get("color") != "rgb(1, 2, 3)" || p.Get("background-color") != "rgb(1, 2, 3)" {
		t.Errorf("plain palette: %q on %q", p.Get("color"), p.Get("background-color"))
	}
	st = st.WithContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{SystemColors: map[string]string{"canvas": "#040506"}}})
	if got := st.ComputedStyle(byID(t, doc, "p")).Get("color"); got != "rgb(4, 5, 6)" {
		t.Errorf("after changing the palette, color = %q", got)
	}
}

// A form-associated custom element is labelable: hovering its label hovers it.
func TestFormAssociatedLabelable(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>#c:hover{--h:1} #o:hover{--h:1}</style>
<label id=l for=c>L</label><x-c id=c></x-c><label id=l2>L<x-o id=o></x-o></label><label id=l3 for=plain>P</label><x-c id=plain></x-c>`))
	c, o, l, l2 := byID(t, doc, "c"), byID(t, doc, "o"), byID(t, doc, "l"), byID(t, doc, "l2")
	ctx := onehtml.StyleContext{Hover: l, Lists: &onehtml.ContextLists{FormAssociated: []onehtml.Node{c, o}}}
	st := doc.Style(onehtml.WithStyleContext(ctx))
	if got := st.ComputedStyle(c).Get("--h"); got != "1" {
		t.Errorf("label for a form-associated custom element: --h = %q", got)
	}
	ctx.Hover = l2
	if got := doc.Style(onehtml.WithStyleContext(ctx)).ComputedStyle(o).Get("--h"); got != "1" {
		t.Errorf("wrapping label: --h = %q", got)
	}
	// Not declared form-associated: not labelable.
	ctx = onehtml.StyleContext{Hover: l}
	if got := doc.Style(onehtml.WithStyleContext(ctx)).ComputedStyle(c).Get("--h"); got != "" {
		t.Errorf("undeclared custom element labelled: %q", got)
	}
}
