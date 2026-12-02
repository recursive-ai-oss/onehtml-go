package accessibility_test

import "testing"

// Each case builds a page and reads one element's role, name, description or
// value, for behaviour taken from Chrome's captures and the specifications.
func TestChromeBehaviours(t *testing.T) {
	cases := []struct {
		name, html, id string
		role           string // expected role, "" to skip
		accName        string // expected name, "-" to skip
		desc, value    string // expected, "" to skip
	}{
		{"title names an image and its link", `<a id=x href=/><img title="Initiative"></a>`, "x", "link", "Initiative", "", ""},
		{"aria-label keeps the native role", `<h1 id=x role=none aria-label="">t</h1>`, "x", "heading", "-", "", ""},
		{"presentational image says nothing in a heading", `<h1 id=x><img role=presentation alt="ACT rules"></h1>`, "x", "heading", "", "", ""},
		{"list-item display is a list item", `<span id=x style="display:list-item">a</span>`, "x", "listitem", "-", "", ""},
		{"aria-owned li is a list item", `<ul id=u aria-owns=o></ul><div><li id=o>a</li></div>`, "o", "listitem", "-", "", ""},
		{"row of a grid is named from its cells", `<div role=grid><div role=row id=x><div role=gridcell>a</div><div role=gridcell>b</div></div></div>`, "x", "row", "a b", "", ""},
		{"row of a table has no name", `<table><tr id=x><td>a<td>b</table>`, "x", "row", "", "", ""},
		{"embedded empty control is named by aria-label", `<fieldset id=x><legend><input aria-label=i></legend></fieldset>`, "x", "group", "i", "", ""},
		{"summary is described by its text", `<details><summary id=x aria-label=h>S</summary>x</details>`, "x", "", "h", "S", ""},
		{"svg is described by desc", `<svg id=x><title>T</title><desc>D</desc></svg>`, "x", "", "T", "D", ""},
		{"editing host value keeps block breaks", `<div id=x contenteditable><p>x</p><button>b</button><span>s</span></div>`, "x", "", "-", "", "x\n\nbs"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tr := build(t, c.html)
			n := byID(t, tr, c.id)
			if c.role != "" && n.Role() != c.role {
				t.Errorf("role = %q, want %q", n.Role(), c.role)
			}
			if c.accName != "-" && n.Name() != c.accName {
				t.Errorf("name = %q, want %q", n.Name(), c.accName)
			}
			if c.desc != "" && n.Description() != c.desc {
				t.Errorf("description = %q, want %q", n.Description(), c.desc)
			}
			if c.value != "" {
				if v, _ := n.Value(); v != c.value {
					t.Errorf("value = %q, want %q", v, c.value)
				}
			}
		})
	}
}
