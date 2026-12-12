package accessibility_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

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

func TestNodeLocator(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<nav aria-label="Main"><a href="/x" id="go">Go</a></nav>`))
	tree, err := accessibility.Tree(doc)
	if err != nil {
		t.Fatal(err)
	}
	a := doc.Body().FirstChild().FirstChild()
	n, _ := tree.NodeFor(a)
	if loc, ok := n.Locator(); !ok || loc != "#go" {
		t.Fatalf("got %q %v", loc, ok)
	}
	if _, ok := tree.Root().Locator(); ok {
		t.Fatal("the document node has a locator")
	}
	if _, ok := (accessibility.Node{}).Locator(); ok {
		t.Fatal("the zero node has a locator")
	}
}

// Time, month, week and local date-time inputs expose Chrome's roles and the
// sanitized value: an invalid string is no value, a local date-time is normalized.
func TestTemporalInputRolesAndValues(t *testing.T) {
	tr := build(t, `<input id=t type=time value="13:05"><input id=tb type=time value="25:00">
<input id=m type=month value="2024-02"><input id=w type=week value="2024-W53"><input id=w2 type=week value="2024-W52">
<input id=l type=datetime-local value="2024-02-29 13:05:00"><input id=lb type=datetime-local value="2023-02-29T13:05">
<input id=d type=date value="2024-13-01">`)
	cases := []struct{ id, role, value string }{
		{"t", "InputTime", "13:05"}, {"tb", "InputTime", ""},
		{"m", "DateTime", "2024-02"}, {"w", "DateTime", ""}, {"w2", "DateTime", "2024-W52"},
		{"l", "DateTime", "2024-02-29T13:05"}, {"lb", "DateTime", ""},
		{"d", "Date", ""},
	}
	for _, c := range cases {
		n := byID(t, tr, c.id)
		if got := n.ChromeRole(); got != c.role {
			t.Errorf("#%s role %q, want %q", c.id, got, c.role)
		}
		if v, _ := n.Value(); v != c.value {
			t.Errorf("#%s value %q, want %q", c.id, v, c.value)
		}
	}
}
