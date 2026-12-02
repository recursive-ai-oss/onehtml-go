package aria_test

import (
	"fmt"

	"recursiveai.org/go/onehtml/accessibility/aria"
)

// A role carries its place in the hierarchy, its required attributes and
// where its name comes from.
func ExampleLookupRole() {
	r, _ := aria.LookupRole("Checkbox")
	fmt.Println(r.Name(), r.Module(), r.Abstract())
	fmt.Println("required:", r.Required())
	fmt.Println("is a widget:", r.IsA("widget"))
	fmt.Println("name from contents:", r.NameFromContents())
	// Output:
	// checkbox WAI-ARIA false
	// required: [aria-checked]
	// is a widget: true
	// name from contents: true
}

// The first token of a role attribute that names a usable role wins.
func ExampleParseRole() {
	r, ok := aria.ParseRole("widget fancy-tabs tab")
	fmt.Println(r.Name(), ok)
	// Output: tab true
}

func ExampleRoles() {
	for r := range aria.Roles() {
		if r.Module() == aria.ModuleGraphics {
			fmt.Println(r.Name())
		}
	}
	// Output:
	// graphics-document
	// graphics-object
	// graphics-symbol
}

func ExampleRole_OwnedClosure() {
	r, _ := aria.LookupRole("list")
	fmt.Println(r.RequiredOwned(), r.OwnedClosure())
	// Output: [listitem] [listitem]
}

// Valid judges a value against the attribute's type alone.
func ExampleProperty_Valid() {
	level, _ := aria.LookupProperty("aria-level")
	live, _ := aria.LookupProperty("aria-live")
	fmt.Println(level.ValueType(), level.Valid("2"), level.Valid("two"))
	fmt.Println(live.ValueType(), live.Tokens(), live.Valid("Polite"))
	def, _ := live.Default()
	fmt.Println("default:", def)
	// Output:
	// integer true false
	// token [assertive off polite] true
	// default: off
}
