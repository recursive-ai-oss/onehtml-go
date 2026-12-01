package selector_test

import (
	"errors"
	"fmt"

	"recursiveai.org/go/onehtml/internal/selector"
)

func ExampleParse() {
	l, err := selector.Parse("ul>li:NTH-CHILD(2n+1 of .x) a[href^=http i],#nav", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(l)
	fmt.Println(l.Items[0].Specificity, l.Items[1].Specificity)
	// Output:
	// ul > li:nth-child(2n+1 of .x) a[href^="http" i], #nav
	// {0 3 3} {1 0 0}
}

// :is() and :where() keep an item they cannot parse instead of failing, and
// serialize it as written; every other list is all or nothing.
func ExampleParse_forgiving() {
	l, _ := selector.Parse(":is(a, ?!, b)", nil)
	fmt.Println(l, l.Items[0].Compounds[0].Simples[0].Sub.Items[1].Invalid)

	_, err := selector.Parse(":not(a, ?!, b)", nil)
	var se *selector.SyntaxError
	fmt.Println(errors.As(err, &se), errors.Is(err, selector.ErrSyntax))
	// Output:
	// :is(a, ?!, b) true
	// true true
}

func ExampleParseRelative() {
	l, _ := selector.ParseRelative("> a, b c", nil)
	fmt.Println(l, l.Items[0].Compounds[0].Comb == selector.CombChild)
	// Output: > a, b c true
}
