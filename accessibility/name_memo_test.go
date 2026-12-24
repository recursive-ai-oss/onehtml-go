package accessibility

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// randomNamedPage nests elements that are named from contents, labels,
// captions and references over a small set of IDs, so that names meet each
// other's sources.
func randomNamedPage(rnd *rand.Rand) string {
	tags := []string{"div", "span", "button", "a href=x", "label", "input", "div role=heading", "div role=button",
		"table", "caption", "tr", "td", "fieldset", "legend", "figure", "figcaption", "img", "select", "option",
		"div role=textbox", "div role=row", "div role=grid", "ul", "li", "br", "textarea", "svg", "title", "summary", "details"}
	attrs := []string{"aria-labelledby", "aria-describedby", "aria-owns", "for", "aria-label", "title", "alt", "id", "id",
		"hidden", "aria-hidden=true", `style="display:block"`, `style="visibility:hidden"`, `style="visibility:visible"`, "value"}
	id := func() string { return fmt.Sprintf("i%d", rnd.Intn(6)) }
	var sb strings.Builder
	sb.WriteString("<style>b::before{content:'<'}</style>")
	var open []string
	for range 5 + rnd.Intn(60) {
		switch rnd.Intn(6) {
		case 0:
			sb.WriteString([]string{"x", " ", "y z", "<b>q</b>"}[rnd.Intn(4)])
		case 1:
			if len(open) > 0 {
				sb.WriteString("</" + open[len(open)-1] + ">")
				open = open[:len(open)-1]
			}
		default:
			tag := tags[rnd.Intn(len(tags))]
			sb.WriteString("<" + tag)
			for range rnd.Intn(3) {
				switch a := attrs[rnd.Intn(len(attrs))]; a {
				case "aria-labelledby", "aria-describedby", "aria-owns":
					if rnd.Intn(3) == 0 {
						fmt.Fprintf(&sb, ` %s="%s %s"`, a, id(), id())
					} else {
						fmt.Fprintf(&sb, " %s=%s", a, id())
					}
				case "for", "id":
					fmt.Fprintf(&sb, " %s=%s", a, id())
				case "aria-label", "title", "alt", "value":
					fmt.Fprintf(&sb, ` %s="%s"`, a, []string{"", "n", " m "}[rnd.Intn(3)])
				default:
					sb.WriteString(" " + a)
				}
			}
			sb.WriteString(">")
			open = append(open, strings.Fields(tag)[0])
		}
	}
	return sb.String()
}

// Kept contributions change no name or description.
func TestKeptNamesEqualFresh(t *testing.T) {
	defer func(n int) { memoMinWork, keepNames = n, true }(memoMinWork)
	pages := 20000
	if testing.Short() {
		pages = 3000
	}
	all := func(html string, keep bool) string {
		// Keep everything that may be kept, or nothing.
		memoMinWork, keepNames = 0, keep
		tr := nameTree(t, html, WithLazyBuild(-1))
		var sb strings.Builder
		for n := range tr.Nodes() {
			fmt.Fprintf(&sb, "%s %q %q\n", n.Role(), n.Name(), n.Description())
		}
		// Elements by the calls that compute afresh, with what is kept.
		for el := range tr.doc.Nodes() {
			if el.IsElement() {
				fmt.Fprintf(&sb, "%q %q\n", tr.Name(el), tr.Description(el))
			}
		}
		return sb.String()
	}
	rnd := rand.New(rand.NewSource(1))
	for range pages {
		html := randomNamedPage(rnd)
		if kept, fresh := all(html, true), all(html, false); kept != fresh {
			t.Fatalf("%s\nkept:\n%s\nfresh:\n%s", html, kept, fresh)
		}
	}
}
