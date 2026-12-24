package accessibility_test

import (
	"context"
	"fmt"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

func ExampleWithMaxTotalNameLength() {
	doc, _ := onehtml.ParseBytes([]byte(`<button>Save</button><button>Discard</button>`))
	tree, _ := accessibility.Tree(doc, accessibility.WithMaxTotalNameLength(4))
	for n := range tree.Nodes() {
		if n.Role() == "button" {
			fmt.Printf("%q\n", n.Name())
		}
	}
	fmt.Println(tree.LimitReached())
	// Output:
	// "Save"
	// ""
	// true
}

func ExampleWithCancel() {
	doc, _ := onehtml.ParseBytes([]byte(`<button>Save</button>`))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := accessibility.Tree(doc, accessibility.WithCancel(ctx))
	fmt.Println(err)
	// Output: context canceled
}
