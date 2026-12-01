package style_test

import (
	"fmt"

	"recursiveai.org/go/onehtml/internal/style"
)

func Example() {
	root := style.Compute(nil, nil, style.ParseInline("font-size: 20px; color: #336699; --gap: 0.5em"))
	el := style.Compute(nil, root, style.ParseInline("margin-left: var(--gap); padding: calc(1em + 2px); border-top-color: currentcolor"))
	fmt.Println(el.Get("margin-left"), el.Get("padding-left"), el.Get("border-top-color"))
	// Output: 10px 22px rgb(51, 102, 153)
}
