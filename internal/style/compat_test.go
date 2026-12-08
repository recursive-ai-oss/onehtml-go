package style

import (
	"testing"

	"recursiveai.org/go/onehtml/internal/css"
)

func TestSizingFunctions(t *testing.T) {
	runRows(t, []row{
		{"width: fit-content(200px)", "width", "fit-content(200px)", "Sizing 3 4.1"},
		{"min-width: fit-content(50%)", "min-width", "fit-content(50%)", "Sizing 3 4.1"},
		{"max-height: fit-content(calc(10px + 5%))", "max-height", "fit-content(calc(5% + 10px))", "Sizing 3 4.1"},
		{"height: fit-content(2em)", "height", "fit-content(32px)", "Values 4 7"},
		{"width: 10px; width: fit-content(-1px)", "width", "10px", "negative is invalid"},
		{"width: 10px; width: fit-content()", "width", "10px", "empty argument"},
		{"width: 10px; width: fit-content(auto)", "width", "10px", "keyword argument"},
		{"width: 10px; width: fit-content(1px 2px)", "width", "10px", "two arguments"},
		{"margin-left: 10px; margin-left: fit-content(1px)", "margin-left", "10px", "only sizing properties"},
		{"width: -webkit-fill-available", "width", "-webkit-fill-available", "Sizing 4 alias of stretch"},
		{"min-height: -webkit-fill-available", "min-height", "-webkit-fill-available", "Sizing 4"},
		{"height: calc-size(auto, size)", "height", "calc-size(auto, size)", "Values 5 calc-size"},
		{"height: calc-size(min-content, size + 10px)", "height", "calc-size(min-content, size + 10px)", "Values 5 calc-size"},
		{"width: calc-size(100px, size * 2)", "width", "calc-size(100px, size * 2)", "Values 5 calc-size"},
		{"width: calc-size(calc-size(auto, size), size / 2)", "width", "calc-size(calc-size(auto, size), size / 2)", "nested basis"},
		{"width: 5px; width: calc-size(auto)", "width", "5px", "one argument"},
		{"width: 5px; width: calc-size(bogus, size)", "width", "5px", "unknown basis"},
		{"width: 5px; width: calc-size(auto, size + 10)", "width", "5px", "number added to length"},
		{"width: 5px; width: calc-size(auto, nope)", "width", "5px", "unknown ident"},
	})
}

func TestTextTransformFull(t *testing.T) {
	runRows(t, []row{
		{"text-transform: full-width", "text-transform", "full-width", "Text 3 2.1"},
		{"text-transform: full-size-kana", "text-transform", "full-size-kana", "Text 3 2.1"},
		{"text-transform: capitalize full-width", "text-transform", "capitalize full-width", "Text 3 2.1"},
		{"text-transform: full-size-kana full-width uppercase", "text-transform", "uppercase full-width full-size-kana", "canonical order"},
		{"text-transform: UPPERCASE", "text-transform", "uppercase", "case"},
		{"text-transform: uppercase lowercase", "text-transform", "none", "two case keywords"},
		{"text-transform: none full-width", "text-transform", "none", "none is alone"},
		{"text-transform: full-width full-width", "text-transform", "none", "repeat"},
	})
}

func TestColumnValidity(t *testing.T) {
	runRows(t, []row{
		{"column-count: 4; column-count: -1", "column-count", "4", "Multicol 1 3.1"},
		{"column-count: 4; column-count: 0", "column-count", "4", "Multicol 1 3.1"},
		{"column-count: 4; column-count: 2.1", "column-count", "4", "Multicol 1 3.1"},
		{"column-count: 4; column-count: 1.5", "column-count", "4", "Multicol 1 3.1"},
		{"column-count: 4; column-count: 2.0", "column-count", "4", "2.0 is a number, not an integer"},
		{"column-count: 3", "column-count", "3", ""},
		{"column-count: auto", "column-count", "auto", ""},
		{"column-count: calc(1 + 2)", "column-count", "3", ""},
		{"column-count: 4; columns: 8 normal", "column-count", "4", "normal is not a value"},
		{"column-count: 4; columns: 2 / 0 / 1", "column-count", "4", "one slash only"},
		{"column-count: 4; columns: 2 / 0", "column-count", "2", "Multicol 2: columns takes a column height after a slash"},
		{"column-height: 0", "column-height", "0px", "Multicol 2: a length"},
		{"column-height: 4px; column-height: -1px", "column-height", "4px", "Multicol 2: not negative"},
		{"column-count: 4; columns: 0", "column-count", "4", "zero count"},
		{"column-count: 4; columns: -2", "column-count", "4", "negative"},
		{"column-count: 4; columns: 100px 2", "column-count", "2", "valid"},
		{"column-count: 4; columns: 100px 2", "column-width", "100px", "valid"},
		{"column-width: 5px; column-width: -1px", "column-width", "5px", "negative width"},
		{"column-width: 5px; column-width: 10%", "column-width", "5px", "no percentage"},
		{"column-width: 2em", "column-width", "32px", "length"},
	})
}

func TestCurrentColorInherits(t *testing.T) {
	parent := func(c string) *Style { return Compute(nil, Compute(nil, nil, nil), ParseInline(c)) }
	p := parent("color: red")
	c := Compute(nil, p, ParseInline("color: green; column-rule-color: inherit; border-top-color: inherit; text-decoration-color: inherit"))
	for _, n := range []string{"column-rule-color", "border-top-color", "text-decoration-color"} {
		if got := c.Get(n); got != "rgb(0, 128, 0)" {
			t.Errorf("%s inherited currentcolor = %q, want the child's own color", n, got)
		}
	}
	// An explicit colour in the parent still inherits as that colour.
	p2 := parent("color: red; column-rule-color: blue")
	c2 := Compute(nil, p2, ParseInline("color: green; column-rule-color: inherit"))
	if got := c2.Get("column-rule-color"); got != "rgb(0, 0, 255)" {
		t.Errorf("inherited blue = %q", got)
	}
	// currentcolor written in the parent is the keyword too, two levels down.
	p3 := parent("color: red; column-rule-color: currentcolor")
	m := Compute(nil, p3, ParseInline("color: yellow; column-rule-color: inherit"))
	g := Compute(nil, m, ParseInline("color: green; column-rule-color: inherit"))
	if got := g.Get("column-rule-color"); got != "rgb(0, 128, 0)" {
		t.Errorf("two levels = %q", got)
	}
	if got := m.Get("column-rule-color"); got != "rgb(255, 255, 0)" {
		t.Errorf("middle = %q", got)
	}
}

func TestGridLanesAndMasonry(t *testing.T) {
	runRows(t, []row{
		{"display: grid-lanes", "display", "grid-lanes", "Grid 3 2.2"},
		{"display: inline-grid-lanes", "display", "inline-grid-lanes", "Grid 3 2.2"},
		{"display: inline-grid-lanes; float: left", "display", "grid-lanes", "blockified"},
		{"display: block grid-lanes", "display", "grid-lanes", "two-value form"},
		{"display: inline grid-lanes", "display", "inline-grid-lanes", "two-value form"},
		{"fit-tolerance: 2em", "fit-tolerance", "32px", "Grid 3 4.2"},
		{"fit-tolerance: infinite", "fit-tolerance", "infinite", "Grid 3 4.2"},
		{"fit-tolerance: 10%", "fit-tolerance", "10%", "Grid 3 4.2"},
		{"fit-tolerance: -1px", "fit-tolerance", "normal", "negative"},
		{"grid-template-columns: masonry", "grid-template-columns", "none", "masonry is not a track list"},
		{"grid-template-rows: masonry", "grid-template-rows", "none", "masonry is not a track list"},
		{"grid-template-columns: 10px 20px", "grid-template-columns", "10px 20px", ""},
	})
	parent := Compute(nil, Compute(nil, nil, nil), ParseInline("display: grid-lanes"))
	if got := Compute(nil, parent, ParseInline("display: inline-block")).Get("display"); got != "block" {
		t.Errorf("child of grid lanes container: %q, want blockified", got)
	}
}

// attrStyle computes the style of an element with the given attributes.
func attrStyle(css string, attrs map[string]string) *Style {
	get := func(name string) (string, bool) { v, ok := attrs[asciiLower(name)]; return v, ok }
	root := Compute(nil, nil, nil)
	return ComputeElement(nil, root, ParseInline(css), &Element{Attrs: get})
}

func TestAttrFunction(t *testing.T) {
	type tc struct {
		css, prop, want string
		attrs           map[string]string
	}
	for _, c := range []tc{
		{"background-color: attr(data-test type(<color>))", "background-color", "rgb(0, 128, 0)", map[string]string{"data-test": "green"}},
		{"background: attr(data-test type(<color>))", "background-color", "rgb(0, 128, 0)", map[string]string{"data-test": "green"}},
		{"width: attr(data-test type(<length>), 200px)", "width", "200px", map[string]string{"data-test": "qqffuutt"}},
		{"width: attr(data-test type(<length>), 200px)", "width", "30px", map[string]string{"data-test": "30px"}},
		{"width: attr(data-test type(<length>), 200px)", "width", "200px", nil},
		{"width: attr(w px)", "width", "12px", map[string]string{"w": " 12 "}},
		{"width: attr(w px, 7px)", "width", "7px", map[string]string{"w": "12abc"}},
		{"width: attr(w bogusunit, 7px)", "width", "7px", map[string]string{"w": "12"}},
		{"width: attr(w %)", "width", "12%", map[string]string{"w": "12"}},
		{"width: attr(w em)", "width", "24px", map[string]string{"w": "1.5"}},
		{"width: 9px; width: attr(w number)", "width", "auto", map[string]string{"w": "12"}}, // a bare number is not a width: invalid at computed-value time
		{"z-index: attr(z number)", "z-index", "4", map[string]string{"z": "4"}},
		{"width: 9px; width: attr(w type(<length>))", "width", "auto", nil}, // invalid at computed-value time
		{"content: attr(title)", "content", `"hello"`, map[string]string{"title": "hello"}},
		{"content: attr(title raw-string)", "content", `"a \" b"`, map[string]string{"title": `a " b`}},
		{"content: attr(title)", "content", `""`, nil}, // untyped: empty string without a fallback
		{"color: attr(c type(*))", "color", "rgb(255, 0, 0)", map[string]string{"c": "red"}},
		{"color: attr(c type(<color>), blue)", "color", "rgb(0, 0, 255)", map[string]string{"c": "width"}},
		{"color: attr(c type(<length> | <color>))", "color", "rgb(255, 0, 0)", map[string]string{"c": "#f00"}},
		{"width: attr(w type(<url>), 3px)", "width", "3px", map[string]string{"w": "url(x)"}},
		{"--n: attr(n type(<number>)); z-index: var(--n)", "z-index", "7", map[string]string{"n": "7"}},
		{"width: attr(w type(<length>), var(--fb, 5px))", "width", "5px", nil},
		{"width: attr(W px)", "width", "3px", map[string]string{"w": "3"}},
		{"width: attr(ns|w px, 1px)", "width", "1px", map[string]string{"w": "3"}},
		{"width: attr(|w px, 1px)", "width", "3px", map[string]string{"w": "3"}},
		{"width: 8px; width: attr()", "width", "8px", nil}, // syntax error: dropped
	} {
		if got := attrStyle(c.css, c.attrs).Get(c.prop); got != c.want {
			t.Errorf("%s | %v: %s = %q, want %q", c.css, c.attrs, c.prop, got, c.want)
		}
	}
}

func TestAttrStyleSharing(t *testing.T) {
	tab := NewTable(nil)
	root := tab.Compute(nil, nil)
	decls := ParseInline("background-color: attr(data-foo type(<color>))")
	mk := func(attrs map[string]string) *Style {
		return tab.ComputeElement(root, decls, &Element{Attrs: func(n string) (string, bool) { v, ok := attrs[n]; return v, ok }})
	}
	with, without, again, other := mk(map[string]string{"data-foo": "green"}), mk(nil), mk(map[string]string{"data-foo": "green"}), mk(map[string]string{"data-foo": "red"})
	if with != again {
		t.Error("equal attribute values must share a style")
	}
	if with == without || with == other {
		t.Error("different attribute values must not share a style")
	}
	if got := without.Get("background-color"); got != "rgba(0, 0, 0, 0)" {
		t.Errorf("missing attribute: %q", got)
	}
	if got := other.Get("background-color"); got != "rgb(255, 0, 0)" {
		t.Errorf("red: %q", got)
	}
}

func TestContainerUnitsAndProperties(t *testing.T) {
	cont := func(axis CQAxis) (float64, bool) {
		switch axis {
		case CQWidth, CQInline:
			return 400, true
		}
		return 0, false // height is not contained
	}
	el := &Element{Containers: cont}
	compute := func(css string, el *Element) *Style {
		return ComputeElement(nil, Compute(nil, nil, nil), ParseInline(css), el)
	}
	for _, c := range []struct{ css, prop, want string }{
		{"width: 10cqw", "width", "40px"},
		{"width: 10cqi", "width", "40px"},
		{"width: 10cqh", "width", "72px"}, // no container for height: 1% of the 720px small viewport
		{"width: 10cqb", "width", "72px"},
		{"width: 10cqmin", "width", "40px"}, // min(cqi, cqb)
		{"width: 10cqmax", "width", "72px"},
		{"width: calc(10cqw + 1px)", "width", "41px"},
	} {
		if got := compute(c.css, el).Get(c.prop); got != c.want {
			t.Errorf("%s: %s = %q, want %q", c.css, c.prop, got, c.want)
		}
	}
	if got := compute("width: 10cqw", nil).Get("width"); got != "128px" {
		t.Errorf("no container: %q, want the small viewport", got)
	}

	runRows(t, []row{
		{"container-type: inline-size", "container-type", "inline-size", "Containment 3"},
		{"container-type: scroll-state size", "container-type", "size scroll-state", "Containment 3"},
		{"container-type: size inline-size", "container-type", "normal", "one axis only"},
		{"container-name: a B c", "container-name", "a B c", "Containment 3"},
		{"container-name: a none", "container-name", "none", "none is no name"},
		{"container-name: not", "container-name", "none", "not is not a name"},
		{"container: card / inline-size", "container-name", "card", "shorthand"},
		{"container: card / inline-size", "container-type", "inline-size", "shorthand"},
		{"container: card", "container-type", "normal", "shorthand resets the type"},
		{"container-type: size; container: card", "container-type", "normal", "shorthand resets the type"},
		{"container: a b / size", "container-name", "a b", "shorthand"},
		{"container-name: x; container: card /", "container-name", "x", "empty type"},
		{"container-name: x; container: / size", "container-name", "x", "empty name"},
	})
}

func TestStyleFeature(t *testing.T) {
	s := Compute(nil, Compute(nil, nil, nil), ParseInline("--theme: dark; --empty:; display: grid"))
	for _, c := range []struct {
		q         string
		match, ok bool
	}{
		{"--theme: dark", true, true},
		{"--theme: light", false, true},
		{"--theme", true, true},
		{"--other", false, true},
		{"--other: dark", false, true},
		{"--empty", true, true},
		{"display: grid", true, true},
		{"display: block", false, true},
		{"display", false, false},
		{"nonsense: 1", false, false},
	} {
		tk, _ := css.Tokenize(c.q, nil)
		m, ok := s.StyleFeature(tk, 0, len(tk.Toks))
		if m != c.match || ok != c.ok {
			t.Errorf("%q: got (%v, %v), want (%v, %v)", c.q, m, ok, c.match, c.ok)
		}
	}
}
