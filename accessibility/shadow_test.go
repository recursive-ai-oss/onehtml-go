package accessibility_test

import (
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

const shadowAX = `<!doctype html><title>t</title><my-card><template shadowrootmode=open>
<h2>Card</h2><button>Inner</button><slot name=x></slot><nav aria-label="N"><slot></slot></nav>
</template><a href="/x" slot=x>Named</a><span>Default</span><p slot=nothing>Dropped</p></my-card>`

func shadowOutline(t *testing.T) string {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(shadowAX))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := accessibility.Tree(doc)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for n := range tree.Nodes() {
		if n.Ignored() || n.Role() == "" {
			continue
		}
		out = append(out, fmt.Sprintf("%s %q", n.Role(), n.Name()))
	}
	return strings.Join(out, "; ")
}

// The tree follows the flat tree: shadow content appears under its host, slotted
// light nodes appear where their slot is, and light nodes no slot takes do not.
func TestTreeFollowsFlatTree(t *testing.T) {
	got := shadowOutline(t)
	for _, want := range []string{`heading "Card"`, `button "Inner"`, `link "Named"`, `navigation "N"`, `"Default"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "Dropped") {
		t.Errorf("unassigned light child is in the tree: %s", got)
	}
	if i, j := strings.Index(got, `button "Inner"`), strings.Index(got, `link "Named"`); i > j {
		t.Errorf("order: %s", got)
	}
}
