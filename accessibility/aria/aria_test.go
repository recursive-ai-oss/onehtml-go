package aria_test

import (
	"slices"
	"testing"

	"recursiveai.org/go/onehtml/accessibility/aria"
)

func TestRoleLookup(t *testing.T) {
	r, ok := aria.LookupRole("BUTTON")
	if !ok || r.Name() != "button" || r.Abstract() || !r.NameFromContents() || !r.ChildrenPresentational() ||
		!r.NameRequired() || r.Module() != aria.ModuleARIA {
		t.Errorf("button: %+v", r)
	}
	if r, _ := aria.LookupRole("widget"); !r.Abstract() {
		t.Error("widget is abstract")
	}
	if r, _ := aria.LookupRole("doc-chapter"); r.Module() != aria.ModuleDigitalPublishing {
		t.Errorf("doc-chapter module %v", r.Module())
	}
	if r, _ := aria.LookupRole("graphics-symbol"); r.Module() != aria.ModuleGraphics {
		t.Errorf("graphics-symbol module %v", r.Module())
	}
	if _, ok := aria.LookupRole("nosuchrole"); ok {
		t.Error("found a role that does not exist")
	}
	if r, _ := aria.LookupRole("separator"); !slices.Equal(r.RequiredWhenFocusable(), []string{"aria-valuenow"}) {
		t.Errorf("separator when focusable: %v", r.RequiredWhenFocusable())
	}
	if v, ok := mustRole(t, "scrollbar").ImplicitValue("ARIA-orientation"); !ok || v != "vertical" {
		t.Errorf("scrollbar orientation: %q %v", v, ok)
	}
	if _, ok := mustRole(t, "button").ImplicitValue("aria-orientation"); ok {
		t.Error("button has no implicit orientation")
	}
}

func mustRole(t *testing.T, name string) aria.Role {
	t.Helper()
	r, ok := aria.LookupRole(name)
	if !ok {
		t.Fatalf("no role %s", name)
	}
	return r
}

func TestHierarchy(t *testing.T) {
	cb := mustRole(t, "checkbox")
	for _, n := range []string{"checkbox", "input", "widget", "roletype", "INPUT"} {
		if !cb.IsA(n) {
			t.Errorf("checkbox should be a %s", n)
		}
	}
	if cb.IsA("landmark") || cb.IsA("nosuch") {
		t.Error("checkbox is no landmark")
	}
	got := mustRole(t, "table").OwnedClosure()
	for _, want := range []string{"row", "rowgroup", "cell", "columnheader"} {
		if !slices.Contains(got, want) {
			t.Errorf("closure of table lacks %s: %v", want, got)
		}
	}
}

func TestCopies(t *testing.T) {
	r := mustRole(t, "alert")
	s := r.Supported()
	s[0] = "changed"
	if r.Supported()[0] == "changed" {
		t.Error("Supported shares storage with the table")
	}
}

func TestZeroValues(t *testing.T) {
	var r aria.Role
	var p aria.Property
	if r.Name() != "" || r.Abstract() || r.Supported() != nil || r.IsA("button") || r.Module() != aria.ModuleNone ||
		r.NameFromAuthor() || r.OwnedClosure() != nil {
		t.Error("zero Role is not empty")
	}
	if _, ok := r.ImplicitValue("aria-live"); ok {
		t.Error("zero Role has an implicit value")
	}
	if p.Name() != "" || p.ValueType() != aria.TypeNone || p.Tokens() != nil || p.Valid("x") || p.Global() {
		t.Error("zero Property is not empty")
	}
	if _, ok := p.Default(); ok {
		t.Error("zero Property has a default")
	}
}

func TestParseRole(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"button", "button"}, {"  nosuch\tLINK ", "link"}, {"widget tab", "tab"}, {"doc-chapter x", "doc-chapter"},
	} {
		r, ok := aria.ParseRole(c.in)
		if !ok || r.Name() != c.want {
			t.Errorf("ParseRole(%q) = %q, %v; want %q", c.in, r.Name(), ok, c.want)
		}
	}
	for _, in := range []string{"", "  ", "widget", "nosuch"} {
		if _, ok := aria.ParseRole(in); ok {
			t.Errorf("ParseRole(%q) found a role", in)
		}
	}
}

func TestProperties(t *testing.T) {
	p, ok := aria.LookupProperty("ARIA-Checked")
	if !ok || !p.IsState() || p.ValueType() != aria.TypeTristate || p.Module() != aria.ModuleARIA {
		t.Errorf("aria-checked: %+v", p)
	}
	if d, ok := p.Default(); !ok || d != "undefined" {
		t.Errorf("aria-checked default %q %v", d, ok)
	}
	live, _ := aria.LookupProperty("aria-live")
	if !slices.Equal(live.Tokens(), []string{"assertive", "off", "polite"}) {
		t.Errorf("aria-live tokens: %v", live.Tokens())
	}
	if g, _ := aria.LookupProperty("aria-label"); !g.Global() {
		t.Error("aria-label is global")
	}
	if _, ok := aria.LookupProperty("aria-nosuch"); ok {
		t.Error("found a property that does not exist")
	}
	n := 0
	for range aria.Properties() {
		n++
	}
	if n < 50 {
		t.Errorf("%d properties", n)
	}
}

func TestValid(t *testing.T) {
	cases := []struct {
		attr, value string
		want        bool
	}{
		{"aria-busy", "true", true}, {"aria-busy", "TRUE", true}, {"aria-busy", "undefined", false}, {"aria-busy", "", false},
		{"aria-expanded", "undefined", true}, {"aria-checked", "mixed", true}, {"aria-checked", "yes", false},
		{"aria-level", "3", true}, {"aria-level", "-3", true}, {"aria-level", "3.5", false}, {"aria-level", "", false},
		{"aria-level", "+", false}, {"aria-valuenow", "3.5e2", true}, {"aria-valuenow", ".5", true},
		{"aria-valuenow", "inf", false}, {"aria-valuenow", "0x10", false}, {"aria-valuenow", "1_0", false},
		{"aria-valuenow", "1e999", true}, {"aria-valuenow", "", false},
		{"aria-label", "", true}, {"aria-label", "anything at all", true},
		{"aria-controls", "a b  c", true}, {"aria-controls", " ", false}, {"aria-controls", "", false},
		{"aria-activedescendant", "x", true}, {"aria-activedescendant", "x y", false}, {"aria-activedescendant", "", false},
		{"aria-live", "Polite", true}, {"aria-live", "loud", false}, {"aria-live", "polite off", false},
		{"aria-relevant", "additions text", true}, {"aria-relevant", "all", true}, {"aria-relevant", "additions bogus", false},
		{"aria-relevant", "", false}, {"aria-dropeffect", "copy move", true},
	}
	for _, c := range cases {
		p, ok := aria.LookupProperty(c.attr)
		if !ok {
			t.Fatalf("no property %s", c.attr)
		}
		if got := p.Valid(c.value); got != c.want {
			t.Errorf("%s=%q valid = %v, want %v", c.attr, c.value, got, c.want)
		}
	}
}

func TestEnumerationSorted(t *testing.T) {
	var names []string
	for r := range aria.Roles() {
		names = append(names, r.Name())
	}
	if !slices.IsSorted(names) || len(names) < 140 {
		t.Errorf("roles: %d, sorted %v", len(names), slices.IsSorted(names))
	}
	for range aria.Roles() { // early exit must be honoured
		break
	}
}

func TestValueTypeString(t *testing.T) {
	if aria.TypeIDRefList.String() != "idrefList" || aria.ValueType(99).String() != "" || aria.ModuleGraphics.String() != "Graphics-ARIA" {
		t.Error("String")
	}
}
