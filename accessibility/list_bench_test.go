package accessibility

import (
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

func bigListPage(n int) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><title>t</title><ul id=u>`)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, `<li id=i%d>item %d</li>`, i, i)
	}
	b.WriteString(`</ul>`)
	return b.String()
}

// BenchmarkUpdateLongListInsert times adding an item to a list of 20,000 and
// removing it again, with the change records made each time; the read variant
// also reads the position of the item after the change.
func BenchmarkUpdateLongListInsert(b *testing.B) {
	for _, read := range []bool{false, true} {
		b.Run(fmt.Sprint("read=", read), func(b *testing.B) {
			doc, err := onehtml.ParseBytes([]byte(bigListPage(20000)))
			if err != nil {
				b.Fatal(err)
			}
			tree, err := Tree(doc)
			if err != nil {
				b.Fatal(err)
			}
			firstLook(tree)
			tree.ensureSets() // positions read once, as a bridge does
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				var e onehtml.Edit
				if i%2 == 1 {
					e = onehtml.InsertHTMLBefore(doc.ElementByID("i10000"), `<li id=new>new</li>`)
				} else {
					e = onehtml.RemoveNode(doc.ElementByID("new"))
				}
				nd, cs, err := doc.Apply(e)
				if err != nil {
					b.Fatal(err)
				}
				up, _, err := tree.UpdateWithChanges(cs, nil)
				if err != nil {
					b.Fatal(err)
				}
				if read {
					if n, ok := up.NodeFor(nd.ElementByID("i10001")); ok {
						n.Position()
					}
				}
				doc, tree = nd, up
			}
		})
	}
}
