package accessibility

import "recursiveai.org/go/onehtml"

// popoverInvokerTarget returns the element a popover invoker controls: a
// button, or an input button, with popovertarget, or a button whose command is
// show-popover, hide-popover or toggle-popover with commandfor (HTML 4.10.6
// and 4.10.18.3). A disabled control and an id that names nothing invoke
// nothing. The target need not carry a popover attribute.
func (t *AXTree) popoverInvokerTarget(n onehtml.Node) (onehtml.Node, bool) {
	if !n.IsElement() || n.Namespace() != onehtml.HTML || n.Has("disabled") {
		return onehtml.Node{}, false
	}
	var id string
	switch {
	case n.Is("button"):
		if v, ok := n.Get("popovertarget"); ok {
			id = v
		} else if cmd, ok := n.Get("command"); ok {
			switch asciiLower(cmd) {
			case "show-popover", "hide-popover", "toggle-popover":
				id, _ = n.Get("commandfor")
			}
		}
	case n.Is("input"):
		v, _ := n.Get("type")
		switch asciiLower(v) {
		case "button", "submit", "reset", "image":
			id, _ = n.Get("popovertarget")
		}
	}
	if id == "" {
		return onehtml.Node{}, false
	}
	tg, ok := t.idOf(id)
	if !ok {
		return onehtml.Node{}, false
	}
	return t.doc.NodeAt(int(tg)), true
}

// popoverShowing reports whether the host fed the element as a showing popover.
func (t *AXTree) popoverShowing(tg onehtml.Node) bool {
	t.popOnce.Do(func() {
		t.popOpen = map[int]bool{}
		if l := t.styles.Context().Lists; l != nil {
			for _, p := range l.PopoverOpen {
				t.popOpen[p.Index()] = true
			}
		}
	})
	return t.popOpen[tg.Index()]
}
