package onehtml_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

const formHTML = `<!DOCTYPE html><form><input id=cb type=checkbox checked><input id=cb2 type=checkbox>` +
	`<input id=r1 type=radio name=g checked><input id=r2 type=radio name=g><input id=r3 type=radio name=g>` +
	`<input id=lone type=radio><fieldset id=fs><input id=in></fieldset>` +
	`<select id=s><option id=o1>1<option id=o2 selected>2<option id=o3>3</select>` +
	`<select multiple><option id=m1 selected>1<option id=m2>2</select></form>`

func selectIDs(t *testing.T, doc *onehtml.Document, sel string, opts ...onehtml.QueryOption) []string {
	t.Helper()
	got, err := doc.Select(sel, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return ids(got)
}

func formByID(t *testing.T, doc *onehtml.Document, id string) onehtml.Node {
	t.Helper()
	n, err := doc.SelectFirst("#" + id)
	if err != nil || !n.Valid() {
		t.Fatalf("no #%s", id)
	}
	return n
}

func TestFormStates(t *testing.T) {
	doc := mustParse(t, formHTML)
	n := func(id string) onehtml.Node { return formByID(t, doc, id) }
	cases := []struct {
		name string
		fs   onehtml.FormStates
		sel  string
		want []string
	}{
		{"markup", onehtml.FormStates{}, ":checked", []string{"cb", "r1", "o2", "m1"}},
		{"checkbox on", onehtml.FormStates{}.WithChecked(n("cb2"), true), "input[type=checkbox]:checked", []string{"cb", "cb2"}},
		{"checkbox off", onehtml.FormStates{}.WithChecked(n("cb"), false), "input[type=checkbox]:checked", nil},
		{"radio exclusivity", onehtml.FormStates{}.WithChecked(n("r3"), true), "input[type=radio]:checked", []string{"r3"}},
		{"radio off leaves the group empty", onehtml.FormStates{}.WithChecked(n("r1"), false), "input[type=radio][name]:checked", nil},
		{"single select exclusivity", onehtml.FormStates{}.WithChecked(n("o3"), true), "#s :checked", []string{"o3"}},
		{"multiple select is per option", onehtml.FormStates{}.WithChecked(n("m2"), true), "#m1, #m2", []string{"m1", "m2"}},
		{"disabled on", onehtml.FormStates{}.WithDisabled(n("cb"), true), "input:disabled", []string{"cb"}},
		{"disabled fieldset reaches its controls", onehtml.FormStates{}.WithDisabled(n("fs"), true), "#in:disabled", []string{"in"}},
		{"indeterminate checkbox", onehtml.FormStates{}.WithIndeterminate(n("cb2"), true), "input[type=checkbox]:indeterminate", []string{"cb2"}},
		{"checked radio is not indeterminate", onehtml.FormStates{}.WithChecked(n("lone"), true), "#lone:indeterminate", nil},
		{"without restores the markup", onehtml.FormStates{}.WithChecked(n("cb"), false).Without(n("cb"), onehtml.FormChecked), "input[type=checkbox]:checked", []string{"cb"}},
	}
	for _, c := range cases {
		got := selectIDs(t, doc, c.sel, onehtml.WithFormStates(c.fs))
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %s = %v, want %v", c.name, c.sel, got, c.want)
		}
	}
	// Radio group markup, unchanged: the lone radio and r2/r3 are indeterminate-or-not by group.
	if got := selectIDs(t, doc, "#lone:indeterminate"); !slices.Equal(got, []string{"lone"}) {
		t.Errorf("lone radio: %v", got)
	}
}

func TestFormStatesImmutable(t *testing.T) {
	doc := mustParse(t, formHTML)
	cb := formByID(t, doc, "cb")
	a := onehtml.FormStates{}.WithChecked(cb, false)
	b := a.WithDisabled(cb, true)
	if a.Len() != 1 || b.Len() != 2 {
		t.Fatalf("Len a=%d b=%d", a.Len(), b.Len())
	}
	if v, ok := a.Get(cb, onehtml.FormChecked); !ok || v {
		t.Errorf("a.Get = %v %v", v, ok)
	}
	if _, ok := a.Get(cb, onehtml.FormDisabled); ok {
		t.Error("a gained b's override")
	}
	if a.Without(cb, onehtml.FormDisabled) != a {
		t.Error("removing an absent override should return the same value")
	}
	var zero onehtml.FormStates
	if zero.WithChecked(onehtml.Node{}, true) != zero || zero.Len() != 0 {
		t.Error("a zero node must be ignored")
	}
}

func TestFormStatesInStyleContext(t *testing.T) {
	doc := mustParse(t, `<!DOCTYPE html><style>input:checked{color:red}</style><input id=a type=checkbox>`)
	a := formByID(t, doc, "a")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Forms: onehtml.FormStates{}.WithChecked(a, true)}))
	if got := st.ComputedStyle(a).Get("color"); got != "rgb(255, 0, 0)" && got != "red" {
		t.Errorf("color with the override = %q", got)
	}
	if got := doc.Style().ComputedStyle(a).Get("color"); got == "rgb(255, 0, 0)" || got == "red" {
		t.Errorf("color without it = %q", got)
	}
}

func TestCompileComplexSelector(t *testing.T) {
	ok := []string{"a", "a > b", "a::before", "a:hover", "svg|a", ":is(a, b) c"}
	for _, s := range ok {
		if _, err := onehtml.CompileComplexSelector(s, onehtml.WithNamespaces(map[string]string{"svg": onehtml.SVG.URI()})); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	bad := []string{"", "a, b", "> a", "a >", ":nonsense", "a:unknown(b)", "a b,"}
	for _, s := range bad {
		_, err := onehtml.CompileComplexSelector(s)
		if !errors.Is(err, onehtml.ErrSelectorSyntax) {
			t.Errorf("%q: err = %v, want a syntax error", s, err)
		}
	}
	_, err := onehtml.CompileComplexSelector("a b c", onehtml.WithSelectorLimits(onehtml.SelectorLimits{MaxCompounds: 2}))
	if !errors.Is(err, onehtml.ErrSelectorLimit) {
		t.Errorf("limit: %v", err)
	}
}

func TestStarBarStarSerialization(t *testing.T) {
	plain := onehtml.MustCompileSelector("*|*")
	if plain.String() != "*" {
		t.Errorf("no default namespace: %q", plain.String())
	}
	ns := onehtml.MustCompileSelector("*|*", onehtml.WithNamespaces(map[string]string{"": onehtml.HTML.URI()}))
	if ns.String() != "*|*" {
		t.Errorf("default namespace declared: %q", ns.String())
	}
}

// A form the user has changed: tick a box and the style follows.
func ExampleFormStates() {
	doc, _ := onehtml.Parse(strings.NewReader(`<input id=a type=checkbox><input id=b type=checkbox checked>`))
	a, _ := doc.SelectFirst("#a")
	b, _ := doc.SelectFirst("#b")
	fs := onehtml.FormStates{}.WithChecked(a, true).WithChecked(b, false)
	checked, _ := doc.Select("input:checked", onehtml.WithFormStates(fs))
	for _, n := range checked {
		id, _ := n.Get("id")
		fmt.Println(id)
	}
	// Output:
	// a
}

// @supports selector() takes exactly one complex selector.
func ExampleCompileComplexSelector() {
	for _, src := range []string{"a > b", "a, b", ":nonsense"} {
		_, err := onehtml.CompileComplexSelector(src)
		fmt.Println(src, err == nil)
	}
	// Output:
	// a > b true
	// a, b false
	// :nonsense false
}
