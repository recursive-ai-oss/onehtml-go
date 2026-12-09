package onehtml_test

import "testing"

// shadowColorCases styles each page and checks the colour of the element with
// the given id: want is sGreen when the rule under test matched, sRed when the
// fallback did.
func shadowColorCases(t *testing.T, cases []struct{ name, src, id, want string }) {
	t.Helper()
	for _, c := range cases {
		doc, st := shadowStyled(t, c.src)
		if got := colorOf(t, doc, st, c.id); got != c.want {
			t.Errorf("%s: color = %s, want %s", c.name, got, c.want)
		}
	}
}

// TestHasSlottedFunctional: CSS Shadow 1, :has-slotted(<selector>) matches a
// slot when one of its flattened assigned elements matches the argument.
func TestHasSlottedFunctional(t *testing.T) {
	const style = `<style>slot{color:red}%s{color:green}</style>`
	page := func(sel, slots, light string) string {
		return `<div id=h><template shadowrootmode=open><style>slot{color:red}` + sel + `{color:green}</style>` + slots + `</template>` + light + `</div>`
	}
	_ = style
	type C = struct{ name, src, id, want string }
	shadowColorCases(t, []C{
		{"star", page(":has-slotted(*)", "<slot id=s></slot>", "<div></div>"), "s", sGreen},
		{"star, text only", page(":has-slotted(*)", "<slot id=s></slot>", "text"), "s", sRed},
		{"bare, text only", page(":has-slotted", "<slot id=s></slot>", "text"), "s", sGreen},
		{"class", page(":has-slotted(.x)", "<slot id=s></slot>", "<div class=x></div>"), "s", sGreen},
		{"class missing", page(":has-slotted(.x)", "<slot id=s></slot>", "<div class=y></div>"), "s", sRed},
		{"type list", page(":has-slotted(p, div)", "<slot id=s></slot>", "<div></div>"), "s", sGreen},
		{"complex", page(":has-slotted(div + div)", "<slot id=a></slot><slot name=n id=s></slot>", "<div></div><div slot=n></div>"), "s", sGreen},
		{"complex, no sibling", page(":has-slotted(div + div)", "<slot id=s></slot>", "<div></div>"), "s", sRed},
		{"sibling slots", page(":has-slotted(div) + :has-slotted(div)", "<slot></slot><slot name=n id=s></slot>", "<div></div><div slot=n></div>"), "s", sGreen},
		{"unassigned", page(":has-slotted(div)", "<slot name=n id=s></slot>", "<div></div>"), "s", sRed},
	})
}

// TestHasSlottedFlattened: the assigned nodes are flattened, so a slot that
// is assigned to the slot stands for its own contents.
func TestHasSlottedFlattened(t *testing.T) {
	inner := func(sel, fallback string) string {
		return `<div id=a><template shadowrootmode=open><div id=h><template shadowrootmode=open><style>slot{color:red}` + sel + `{color:green}</style><slot id=s></slot></template><slot>` + fallback + `</slot></div></template></div>`
	}
	type C = struct{ name, src, id, want string }
	shadowColorCases(t, []C{
		{"fallback counts", inner(":has-slotted", "<div></div>"), "s", sGreen},
		{"empty nested slot", inner(":has-slotted", ""), "s", sRed},
		{"functional, fallback element", inner(":has-slotted(div)", "<div></div>"), "s", sGreen},
		{"functional, empty nested slot", inner(":has-slotted(*)", ""), "s", sRed},
		{"functional, other element", inner(":has-slotted(p)", "<div></div>"), "s", sRed},
	})
}

// TestHostHas: CSS Shadow 1 and Selectors 4, :host() takes a compound whose
// :has() argument may be a complex selector, matched against the host's light
// tree.
func TestHostHas(t *testing.T) {
	page := func(sel, light string) string {
		return `<div id=h><template shadowrootmode=open><style>#d{color:red}` + sel + ` #d{color:green}</style><div id=d></div><slot></slot></template>` + light + `</div>`
	}
	type C = struct{ name, src, id, want string }
	shadowColorCases(t, []C{
		{"child", page(":host(:has(section))", "<section></section>"), "d", sGreen},
		{"descendant", page(":host(:has(section h1))", "<section><h1></h1></section>"), "d", sGreen},
		{"descendant, only h1", page(":host(:has(h1))", "<section><h1></h1></section>"), "d", sGreen},
		{"combinator no match", page(":host(:has(section h1))", "<section></section>"), "d", sRed},
		{"child combinator", page(":host(:has(> section))", "<section></section>"), "d", sGreen},
		{"compound with class", page(":host(.k:has(section))", "<section></section>"), "d", sRed},
	})
}

// TestHostHasInternal: :host:has() and :has():host look inside the shadow
// tree, since the host's contents are the tree seen from inside.
func TestHostHasInternal(t *testing.T) {
	page := func(sel, inner string) string {
		return `<div id=h><template shadowrootmode=open><style>#d{color:red}` + sel + ` #d{color:green}</style><span><div id=d></div></span>` + inner + `</template></div>`
	}
	type C = struct{ name, src, id, want string }
	shadowColorCases(t, []C{
		{"host then has", page(":host:has(section)", "<section></section>"), "d", sGreen},
		{"has then host", page(":has(section):host", "<section></section>"), "d", sGreen},
		{"deep", page(":host:has(h1)", "<section><h1></h1></section>"), "d", sGreen},
		{"complex", page(":host:has(section h1)", "<section><h1></h1></section>"), "d", sGreen},
		{"absent", page(":host:has(h2)", "<section><h1></h1></section>"), "d", sRed},
		{"sibling combinator finds nothing", page(":host:has(+ section)", "<section></section>"), "d", sRed},
		{"has alone is not the host", page(":has(section)", "<section></section>"), "d", sRed},
	})
}
