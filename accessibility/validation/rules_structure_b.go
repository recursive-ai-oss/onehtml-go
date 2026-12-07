package validation

import (
	"strings"

	"recursiveai.org/go/onehtml"
)

// Page-level and link rules that read markup and the cascade: bypass blocks,
// iframes that hide focusable content, and links that are told apart from
// their surrounding text by colour alone.

func init() {
	register(spec{id: "bypass", act: "cf77f2", axe: true, crit: "2.4.1", impact: Serious, tags: "cat.keyboard",
		desc:  "The page lets people skip repeated blocks: it has a skip link, a heading or a main landmark.",
		help:  "Add a skip link to the main content, or structure the page with headings or landmarks.",
		noFix: "where to skip to is a design choice"}, ruleBypass)
	register(spec{id: "frame-focusable-content", act: "akn7bn", axe: true, crit: "2.1.1", impact: Serious, tags: "cat.keyboard",
		desc:  "A frame with focusable content is not removed from the tab order with a negative tabindex.",
		help:  "Remove the negative tabindex from the frame, or make its content unfocusable.",
		noFix: "the frame may be meant to be skipped or its content to be reachable"}, ruleFrameFocusable)
	register(spec{id: "link-in-text-block", axe: true, crit: "1.4.1", impact: Serious, tags: "cat.color",
		desc:  "A link inside a block of text is told apart from the text by more than its colour.",
		help:  "Underline the link, or give it a border, a different weight or a colour with a 3:1 contrast to the text.",
		noFix: "how to mark a link is a design choice"}, ruleLinkInTextBlock)
}

// ruleBypass judges the page as a whole, on the html element. WCAG 2.4.1 is
// met by a skip link, or by headings or landmarks that assistive technology
// can jump between; the rule accepts any of them.
func ruleBypass(p *Page, r *Reporter) {
	html := docElement(p)
	if !html.Valid() {
		return
	}
	ok := false
	for _, n := range p.ElementList() {
		if !n.Is("a") || !p.Rendered(n) || p.VisibilityHidden(n) {
			continue
		}
		h, has := n.Get("href")
		h = trim(h)
		if !has || len(h) < 2 || h[0] != '#' {
			continue
		}
		if fragmentExists(p, h[1:]) {
			ok = true
			break
		}
	}
	if !ok {
		for _, n := range p.ElementList() {
			if !p.Exposed(n) {
				continue
			}
			if role := roleOf(n); role == "heading" || role == "main" {
				ok = true
				break
			}
		}
	}
	if ok {
		r.Passed(html, "The page has a way to bypass repeated blocks.")
	} else {
		r.Failed(html, "The page has no skip link, heading or main landmark to bypass repeated blocks.")
	}
}

// fragmentExists reports whether the document has an element with the id or
// an a element with the name (HTML "find a potential indicated element").
func fragmentExists(p *Page, frag string) bool {
	if frag == "" {
		return false
	}
	if len(p.ByID(frag)) > 0 {
		return true
	}
	for _, n := range p.ElementList() {
		if n.Is("a") {
			if v, ok := n.Get("name"); ok && v == frag {
				return true
			}
		}
	}
	return false
}

const maxSrcdoc = 1 << 20

// ruleFrameFocusable looks at frames taken out of the tab order. A frame
// whose own document is in the srcdoc attribute is parsed and searched for
// elements in the tab order; other frames hold documents the library never
// loads.
func ruleFrameFocusable(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !(n.Is("iframe") || n.Is("frame")) || n.Namespace() != onehtml.HTML {
			continue
		}
		t, ok := tabIndex(n)
		if !ok || t >= 0 {
			continue
		}
		if !p.Rendered(n) {
			r.Passed(n, "The frame is not rendered, so its content cannot take focus.")
			continue
		}
		src, has := n.Get("srcdoc")
		if !has {
			if s, ok := n.Get("src"); ok && trim(s) != "" {
				r.NeedsRender(n, "The frame's content is not available to check.", "frame document")
			} else {
				r.Passed(n, "The frame has no content.")
			}
			continue
		}
		if len(src) > maxSrcdoc {
			r.NeedsRender(n, "The frame's document is too large to check.", "frame document")
			continue
		}
		inner, err := onehtml.ParseBytes([]byte(src), onehtml.WithEncoding("utf-8"))
		if err != nil {
			r.NeedsRender(n, "The frame's document could not be read.", "frame document")
			continue
		}
		ip := &Page{Doc: inner, Styles: inner.Style(onehtml.WithStyleContext(p.Styles.Context())), ctx: p.ctx}
		found := onehtml.Node{}
		for _, e := range ip.ElementList() {
			if ip.TabStop(e) {
				found = e
				break
			}
		}
		if found.Valid() {
			r.Failed(n, "The frame holds focusable content but has a negative tabindex.",
				Finding{Attribute: "tabindex", Value: attrOr(n, "tabindex"), Message: "the frame's " + found.Name() + " element is in the tab order"})
		} else {
			r.Passed(n, "The frame has no content in the tab order.")
		}
	}
}

// Link in a block of text (WCAG 1.4.1, technique G183 and F73).

type textBlock struct {
	other, links int
	ref          onehtml.Node // parent of the first text outside links
}

func isBlockDisplay(d string) bool {
	switch d {
	case "", "inline", "inline-block", "inline-flex", "inline-grid", "inline-grid-lanes", "inline-table", "contents", "none":
		return false
	}
	return !strings.HasPrefix(d, "ruby")
}

func isInlineLink(n onehtml.Node) bool {
	return n.Is("a") && n.Namespace() == onehtml.HTML && n.Has("href")
}

// measureBlock counts the text of a block outside its links and inside them,
// leaving out nested blocks and what is not displayed.
func measureBlock(p *Page, block onehtml.Node) textBlock {
	var tb textBlock
	type frame struct {
		n      onehtml.Node
		inLink bool
	}
	stack := []frame{{block, false}}
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if f.n.Kind() == onehtml.TextNode {
			s := collapse(f.n.Data())
			if s == "" {
				continue
			}
			if f.inLink {
				tb.links += len(s)
			} else {
				tb.other += len(s)
				if !tb.ref.Valid() {
					tb.ref = f.n.Parent()
				}
			}
			continue
		}
		// Push children in reverse so text is read in document order.
		var kids []onehtml.Node
		for c := range f.n.Children() {
			kids = append(kids, c)
		}
		for i := len(kids) - 1; i >= 0; i-- {
			c := kids[i]
			switch c.Kind() {
			case onehtml.TextNode:
				stack = append(stack, frame{c, f.inLink})
			case onehtml.ElementNode:
				if c.Is("script") || c.Is("style") || c.Is("template") || c.Is("noscript") {
					continue
				}
				if !p.Rendered(c) || isBlockDisplay(p.CSS(c, "display")) {
					continue
				}
				stack = append(stack, frame{c, f.inLink || isInlineLink(c)})
			}
		}
	}
	return tb
}

func ruleLinkInTextBlock(p *Page, r *Reporter) {
	blocks := map[onehtml.Node]*textBlock{}
	for _, n := range p.ElementList() {
		if !isInlineLink(n) || !p.Rendered(n) || p.VisibilityHidden(n) {
			continue
		}
		if p.CSS(n, "display") != "inline" || collapse(n.TextContent()) == "" {
			continue
		}
		var block onehtml.Node
		for a := range n.Ancestors() {
			if a.IsElement() && isBlockDisplay(p.CSS(a, "display")) {
				block = a
				break
			}
		}
		if !block.Valid() {
			continue
		}
		if d := p.CSS(block, "display"); d == "flex" || d == "grid" {
			continue
		}
		tb := blocks[block]
		if tb == nil {
			m := measureBlock(p, block)
			tb = &m
			blocks[block] = tb
		}
		if tb.other <= tb.links || !tb.ref.Valid() {
			continue
		}
		if why := linkDistinct(p, n, tb.ref, block); why != "" {
			r.Passed(n, "The link is set apart from the text: "+why+".")
		} else {
			r.Failed(n, "The link is not set apart from the surrounding text except, at most, by a colour that is too close to it.",
				Finding{Attribute: "color", Value: p.CSS(n, "color"), Message: "less than 3:1 against the text colour " + p.CSS(tb.ref, "color")})
		}
	}
}

func decorated(p *Page, n, block onehtml.Node) bool {
	for e := n; e.Valid() && e.IsElement(); e = e.Parent() {
		v := p.CSS(e, "text-decoration-line")
		if v != "" && v != "none" {
			return true
		}
		if e == block {
			break
		}
	}
	return false
}

func hasBorder(p *Page, n onehtml.Node) bool {
	for _, side := range []string{"top", "right", "bottom", "left"} {
		st := p.CSS(n, "border-"+side+"-style")
		w := p.CSS(n, "border-"+side+"-width")
		if st != "" && st != "none" && st != "hidden" {
			if px, ok := cssPx(w); !ok || px > 0 {
				return true
			}
		}
	}
	return false
}

func hasOutline(p *Page, n onehtml.Node) bool {
	st := p.CSS(n, "outline-style")
	if st == "" || st == "none" || st == "hidden" {
		return false
	}
	px, ok := cssPx(p.CSS(n, "outline-width"))
	return !ok || px > 0
}

// linkDistinct names what sets the link apart from the reference text, or
// returns "" when nothing does.
func linkDistinct(p *Page, link, ref, block onehtml.Node) string {
	if decorated(p, link, block) && !decorated(p, ref, block) {
		return "it is underlined or struck through"
	}
	if hasBorder(p, link) && !hasBorder(p, ref) {
		return "it has a border"
	}
	lw, ok1 := parseInt(p.CSS(link, "font-weight"))
	rw, ok2 := parseInt(p.CSS(ref, "font-weight"))
	if ok1 && ok2 && (lw-rw >= 100 || rw-lw >= 100) {
		return "its font weight differs"
	}
	if p.CSS(link, "font-style") != p.CSS(ref, "font-style") {
		return "its font style differs"
	}
	if p.CSS(link, "font-size") != p.CSS(ref, "font-size") {
		return "its font size differs"
	}
	if p.CSS(link, "font-family") != p.CSS(ref, "font-family") {
		return "its font family differs"
	}
	if hasOutline(p, link) && !hasOutline(p, ref) {
		return "it has an outline"
	}
	if bi := p.CSS(link, "background-image"); bi != "" && bi != "none" {
		if rb := p.CSS(ref, "background-image"); rb == "" || rb == "none" {
			return "it has a background image"
		}
	}
	lc, ok1 := parseColor(p.CSS(link, "color"))
	rc, ok2 := parseColor(p.CSS(ref, "color"))
	if ok1 && ok2 {
		white := rgba{255, 255, 255, 1}
		if lc.a < 1 {
			lc = lc.over(white)
		}
		if rc.a < 1 {
			rc = rc.over(white)
		}
		if ratio(lc, rc) >= 3 {
			return "its colour contrasts 3:1 with the text"
		}
	}
	return ""
}
