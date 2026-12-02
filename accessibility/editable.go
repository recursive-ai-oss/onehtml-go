package accessibility

import (
	"strings"

	"recursiveai.org/go/onehtml"
)

// editableText reads the text of a contenteditable element the way a
// browser's innerText does for the value of an editing host: runs of white
// space collapse, a block-level box is set off by a line break and a
// paragraph by a blank line, and a br is a line break (CSSOM View, innerText
// getter, "required line break count"). Hidden content is left out.
//
// It walks with its own stack: an editing host can nest as deep as the
// document does.
func (t *AXTree) editableText(root onehtml.Node) string {
	var b []byte
	pending := 0 // line breaks owed before the next text
	need := func(k int) {
		if k > pending {
			pending = k
		}
	}
	emit := func(s string) {
		if s == "" {
			return
		}
		if len(b) > 0 {
			for ; pending > 0; pending-- {
				b = append(b, '\n')
			}
		}
		pending = 0
		b = append(b, s...)
	}
	budget := t.cfg.maxOwnsWork
	// Pre-order walk with exit actions: an element that owes line breaks
	// pushes an exit marker below its children.
	type item struct {
		n    onehtml.Node
		exit int // >0: leaving an element that owes this many breaks
	}
	work := []item{{n: root}}
	for len(work) > 0 {
		it := work[len(work)-1]
		work = work[:len(work)-1]
		if it.exit > 0 {
			need(it.exit)
			continue
		}
		if budget--; budget < 0 {
			t.limitHit = true
			break
		}
		n := it.n
		switch n.Kind() {
		case onehtml.TextNode:
			if t.hid[n.Index()]&hDisplay != 0 {
				continue
			}
			s := collapseKeepEdges(t.transformed(n))
			if len(b) == 0 && pending == 0 || pending > 0 {
				s = strings.TrimLeft(s, " ")
			}
			if s == " " || s == "" {
				if s == " " && len(b) > 0 && pending == 0 && b[len(b)-1] != ' ' && b[len(b)-1] != '\n' {
					b = append(b, ' ')
				}
				continue
			}
			if len(b) > 0 && b[len(b)-1] == ' ' && s[0] == ' ' {
				s = s[1:]
			}
			emit(s)
		case onehtml.ElementNode:
			if n.Index() != root.Index() && t.hid[n.Index()]&hDisplay != 0 {
				continue
			}
			if n.Is("br") {
				emit("\n")
				continue
			}
			brk := 0
			if n.Index() != root.Index() {
				switch d := t.displayOf(n); {
				case n.Is("p"):
					brk = 2
				case !strings.HasPrefix(d, "inline") && d != "contents" && d != "none" && d != "":
					brk = 1
				}
			}
			if brk > 0 {
				need(brk)
				work = append(work, item{exit: brk})
			}
			kids := t.childrenForName(n)
			for i := len(kids) - 1; i >= 0; i-- {
				work = append(work, item{n: kids[i]})
			}
		}
	}
	return strings.TrimRight(string(b), " ")
}
