package accessibility

import (
	"iter"

	"recursiveai.org/go/onehtml"
)

// The tree is built over the flat tree (CSS Shadow 1): a host shows its
// shadow root's children in place of its own, and a slot shows the nodes
// assigned to it. These helpers stand where a walk used the DOM's parent,
// child and sibling links. For a document without shadow roots they give the
// same answers as those links.

func parentOf(n onehtml.Node) onehtml.Node           { return n.FlatParent() }
func flatKids(n onehtml.Node) iter.Seq[onehtml.Node] { return n.FlatChildren() }
func prevOf(n onehtml.Node) onehtml.Node             { return n.FlatPrevSibling() }
func nextOf(n onehtml.Node) onehtml.Node             { return n.FlatNextSibling() }

func firstKid(n onehtml.Node) onehtml.Node {
	for c := range n.FlatChildren() {
		return c
	}
	return onehtml.Node{}
}
