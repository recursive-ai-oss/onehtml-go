package onehtml_test

import (
	"strings"
	"testing"
)

const treeScopedPage = `<style>@keyframes k{from{color:red}to{color:red}} @keyframes only-doc{from{color:red}to{color:red}}
x-a::part(p){animation-name:k}
#host{animation-name:k}</style>
<x-a id=host><template shadowrootmode=open>
<style>@keyframes k{from{color:blue}to{color:blue}} @keyframes inner{from{color:blue}to{color:blue}}
#in{animation-name:k} #in2{animation-name:only-doc} #in3{animation-name:inner} :host{--x:1}
@font-face{font-family:foo;src:local(x)}</style>
<span id=in></span><span id=in2></span><span id=in3></span><span id=sp part=p></span>
<x-b id=h2><template shadowrootmode=open><style>#deep{animation-name:k}</style><i id=deep></i><i id=deep2 style="animation-name:k"></i></template></x-b>
</template></x-a>`

// TestTreeScopedKeyframes: CSS Shadow 1, section 4.2: @keyframes in a shadow
// tree's sheet is found from that tree, not from the document; a same-named
// rule in another tree does not shadow it wrongly; lookup falls back to the
// host's tree.
func TestTreeScopedKeyframes(t *testing.T) {
	doc, st := shadowStyled(t, treeScopedPage)
	first := func(_ string, id string, name string) string {
		t.Helper()
		r, ok := st.KeyframesFor(find(t, doc, id), name)
		if !ok {
			return "none"
		}
		return r.Blocks[0].Declarations[0].Value
	}
	if _, ok := st.Keyframes("inner"); ok {
		t.Error("Keyframes sees a rule of a shadow tree")
	}
	if r, ok := st.Keyframes("k"); !ok || r.Blocks[0].Declarations[0].Value != "red" {
		t.Errorf("document k: %+v %v", r, ok)
	}
	for _, c := range []struct{ id, name, want string }{
		{"in", "k", "blue"},        // the shadow rule wins in its own tree
		{"in2", "only-doc", "red"}, // not defined inside: the host's tree
		{"in3", "inner", "blue"},
		{"host", "k", "red"},   // the host's animation-name is the document's
		{"sp", "k", "red"},     // set through ::part() by the document
		{"deep", "k", "blue"},  // a nested tree: its host's tree defines k
		{"deep2", "k", "blue"}, // style attribute: the element's own tree
	} {
		if got := first("", c.id, c.name); got != c.want {
			t.Errorf("%s %s: %s, want %s", c.id, c.name, got, c.want)
		}
	}
	if got := first("", "host", "inner"); got != "none" {
		t.Errorf("the document cannot see inner: %s", got)
	}
	// ResolveKeyframes follows the same lookup.
	if rk, ok := st.ResolveKeyframes(find(t, doc, "in"), "k"); !ok || rk == nil {
		t.Error("ResolveKeyframes in tree")
	}
	if _, ok := st.ResolveKeyframes(find(t, doc, "host"), "inner"); ok {
		t.Error("ResolveKeyframes on host must not find the inner rule")
	}
	if got := st.ResolveAnimations(find(t, doc, "in3")); len(got) != 1 || got[0] == nil {
		t.Errorf("ResolveAnimations in3: %v", got)
	}
}

// TestReferenceTree: the tree of the declaration a reference came from, which
// inherited properties carry down.
func TestReferenceTree(t *testing.T) {
	doc, st := shadowStyled(t, `<style>x-a{font-family:foo} x-a::part(q){font-family:bar}</style>
<x-a id=h><template shadowrootmode=open><style>#own{font-family:foo} #own span{color:red}</style>
<p id=inh></p><p id=own><span id=kid></span></p><b id=q part=q></b></template></x-a>`)
	root := func(id string) string {
		n := st.ReferenceTree(find(t, doc, id), "font-family")
		if !n.Valid() {
			return "invalid"
		}
		if n.ContainingShadowRoot().Valid() {
			return "shadow"
		}
		return "document"
	}
	for id, want := range map[string]string{"h": "document", "inh": "document", "own": "shadow", "kid": "shadow", "q": "document"} {
		if got := root(id); got != want {
			t.Errorf("font-family tree of %s: %s, want %s", id, got, want)
		}
	}
}

// TestTreeScopesAndSheets: the lookup order of trees and the sheets of each.
func TestTreeScopesAndSheets(t *testing.T) {
	doc, _ := shadowStyled(t, treeScopedPage)
	deep := find(t, doc, "deep")
	scopes := doc.TreeScopes(deep)
	if len(scopes) != 3 || scopes[2].Kind() != doc.Root().Kind() || !scopes[0].ContainingShadowRoot().Valid() {
		t.Fatalf("scopes of deep: %v", scopes)
	}
	if scopes[1].Host().ID() != "host" {
		t.Errorf("middle tree host: %v", scopes[1].Host())
	}
	var faces int
	for _, sc := range doc.TreeScopes(find(t, doc, "in")) {
		for _, sh := range doc.StylesheetsIn(sc) {
			for r := range sh.Rules() {
				if r.Selector() == "@font-face" {
					faces++
				}
			}
		}
	}
	if faces != 1 {
		t.Errorf("@font-face rules visible from the shadow tree: %d", faces)
	}
	if n := len(doc.StylesheetsIn(doc.Root())); n != 1 {
		t.Errorf("document sheets: %d", n)
	}
	if sh := doc.StylesheetsIn(scopes[1]); len(sh) != 1 || !strings.HasPrefix(sh[0].Name(), "shadow:") {
		t.Errorf("shadow sheets: %v", sh)
	}
	if doc.StylesheetsIn(find(t, doc, "in")) != nil {
		t.Error("an element is not a tree")
	}
}
