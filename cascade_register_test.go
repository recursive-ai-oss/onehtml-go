package onehtml_test

import (
	"errors"
	"fmt"
	"testing"

	"recursiveai.org/go/onehtml"
)

func ExampleWithRegisteredProperties() {
	doc, _ := onehtml.ParseBytes([]byte(`<style>@property --gap{syntax:"<length>";inherits:true;initial-value:1px}</style><p>x`))
	opt, err := onehtml.WithRegisteredProperties(onehtml.PropertyRegistration{
		Name: "--gap", Syntax: "<length>", InitialValue: "4px",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	for p := range onehtml.MustCompileSelector("p").All(doc.Root()) {
		fmt.Println(doc.Style(opt).ComputedStyle(p).Get("--gap"))
	}

	_, err = onehtml.WithRegisteredProperties(onehtml.PropertyRegistration{Name: "--gap", Syntax: "<length>"})
	fmt.Println(errors.Is(err, onehtml.ErrPropertySyntax), err)
	// Output:
	// 4px
	// true onehtml: register property "--gap": the syntax needs an initial value
}

func TestRegisteredProperties(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte(`<style>@property --a{syntax:"<color>";inherits:false;initial-value:red}
@property --other{syntax:"*";inherits:true}
#c{--s: "x"}</style><div id=d style="--a: 2em; --u: 5"><p id=c>x`))
	if err != nil {
		t.Fatal(err)
	}
	opt, err := onehtml.WithRegisteredProperties(
		onehtml.PropertyRegistration{Name: "--a", Syntax: "<length>", InitialValue: "3px"},
		onehtml.PropertyRegistration{Name: "--u", HasInitialValue: true},
		onehtml.PropertyRegistration{Name: "--s", Syntax: "<string>", Inherits: true, InitialValue: `"none"`},
	)
	if err != nil {
		t.Fatal(err)
	}
	// A later option does not replace a name.
	later, err := onehtml.WithRegisteredProperties(onehtml.PropertyRegistration{Name: "--a"})
	if err != nil {
		t.Fatal(err)
	}
	st := doc.Style(opt, later)
	d, c := st.ComputedStyle(byID(t, doc, "d")), st.ComputedStyle(byID(t, doc, "c"))
	for _, k := range []struct {
		st         *onehtml.ComputedStyle
		name, want string
	}{
		{d, "--a", "32px"}, // the host's <length>, not the sheet's <color>
		{c, "--a", "3px"},  // and its initial value, not inherited
		{d, "--u", "5"},
		{c, "--u", ""},
		{d, "--s", `"none"`},
		{c, "--s", `"x"`},
	} {
		if got := k.st.Get(k.name); got != k.want {
			t.Errorf("%s = %q, want %q", k.name, got, k.want)
		}
	}
	var names []string
	for _, r := range st.Registrations() {
		names = append(names, r.Name+" "+r.Syntax)
	}
	if got, want := fmt.Sprint(names), "[--a <length> --other * --s <string> --u *]"; got != want {
		t.Errorf("registrations %s, want %s", got, want)
	}
}

func TestRegisteredPropertiesRefused(t *testing.T) {
	type reg = onehtml.PropertyRegistration
	for _, r := range []reg{
		{},
		{Name: "a"},
		{Name: "--"},
		{Name: "--a", Syntax: " "},
		{Name: "--a", Syntax: "<nothing>"},
		{Name: "--a", Syntax: "auto | inherit"},
		{Name: "--a", Syntax: "<transform-list>+"},
		{Name: "--a", Syntax: "<length>"},
		{Name: "--a", Syntax: "<length>", InitialValue: "red"},
		{Name: "--a", Syntax: "<length>", InitialValue: "1em"},
		{Name: "--a", Syntax: "<length>", InitialValue: "var(--b)"},
		{Name: "--a", InitialValue: "a;b"},
		{Name: "--a", InitialValue: "a)"},
		{Name: "--a", InitialValue: "(a]"},
		{Name: "--a", InitialValue: "a !important"},
	} {
		opt, err := onehtml.WithRegisteredProperties(reg{Name: "--fine"}, r)
		var pe *onehtml.PropertyError
		if opt != nil || !errors.Is(err, onehtml.ErrPropertySyntax) || !errors.As(err, &pe) || pe.Name != r.Name {
			t.Errorf("%+v: %v", r, err)
		}
	}
	_, err := onehtml.WithRegisteredProperties(reg{Name: "--a"}, reg{Name: "--a"})
	if !errors.Is(err, onehtml.ErrPropertyRegistered) {
		t.Errorf("twice: %v", err)
	}
}
