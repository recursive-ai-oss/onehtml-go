package validation

import (
	"strings"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// Rules for landmarks, regions, headings, lists, access keys and the other
// page-structure subjects of axe's rule table. Impacts, criteria and tags of
// an axe rule come from that table (see spec.info).

func init() {
	register(spec{id: "landmark-banner-is-top-level", axe: true, desc: "A banner landmark is not inside another landmark.",
		help: "Move the banner out of the other landmark.", noFix: "moving a landmark changes the page layout"},
		topLevel("banner"))
	register(spec{id: "landmark-complementary-is-top-level", axe: true, desc: "A complementary landmark is not inside another landmark.",
		help: "Move the complementary landmark out of the other landmark.", noFix: "moving a landmark changes the page layout"},
		topLevel("complementary"))
	register(spec{id: "landmark-contentinfo-is-top-level", axe: true, desc: "A contentinfo landmark is not inside another landmark.",
		help: "Move the contentinfo landmark out of the other landmark.", noFix: "moving a landmark changes the page layout"},
		topLevel("contentinfo"))
	register(spec{id: "landmark-main-is-top-level", axe: true, desc: "A main landmark is not inside another landmark.",
		help: "Move the main landmark out of the other landmark.", noFix: "moving a landmark changes the page layout"},
		topLevel("main"))
	register(spec{id: "landmark-no-duplicate-banner", axe: true, desc: "The page has at most one banner landmark.",
		help: "Keep one banner landmark.", noFix: "which banner to keep is a content decision"}, noDuplicate("banner"))
	register(spec{id: "landmark-no-duplicate-contentinfo", axe: true, desc: "The page has at most one contentinfo landmark.",
		help: "Keep one contentinfo landmark.", noFix: "which one to keep is a content decision"}, noDuplicate("contentinfo"))
	register(spec{id: "landmark-no-duplicate-main", axe: true, desc: "The page has at most one main landmark.",
		help: "Keep one main landmark.", noFix: "which one to keep is a content decision"}, noDuplicate("main"))
	register(spec{id: "landmark-one-main", axe: true, desc: "The page has a main landmark.",
		help: "Mark the main content with a main element.", noFix: "which content is the main one is a content decision"}, ruleOneMain)
	register(spec{id: "landmark-unique", axe: true, desc: "Landmarks of the same role are told apart by their names.",
		help: "Give landmarks of the same role different accessible names.", noFix: "a name is content"}, ruleLandmarkUnique)
	register(spec{id: "region", axe: true, desc: "All page content is inside a landmark.",
		help: "Put the content inside a landmark such as main or a named region.", noFix: "which landmark fits is a content decision"}, ruleRegion)
	register(spec{id: "skip-link", axe: true, desc: "A skip link points at content that exists and is shown.",
		help: "Point the link at an element of the page.", noFix: "the target is content"}, ruleSkipLink)
	register(spec{id: "heading-order", axe: true, desc: "Heading levels go up by one at a time.",
		help: "Do not skip a level between one heading and the next.", noFix: "the right level depends on the outline"}, ruleHeadingOrder)
	register(spec{id: "page-has-heading-one", axe: true, desc: "The page has a level-one heading.",
		help: "Add a level-one heading.", noFix: "heading text is content"}, rulePageHeadingOne)
	register(spec{id: "p-as-heading", axe: true, desc: "Paragraphs are not styled to look like headings.",
		help: "Use a heading element for text that works as a heading.", noFix: "the level depends on the outline"}, rulePAsHeading)
	register(spec{id: "list", axe: true, desc: "Lists hold only list items.",
		help: "Put only li, script and template elements directly inside ul and ol.", noFix: "the right structure depends on what the author meant"}, ruleList)
	register(spec{id: "listitem", axe: true, desc: "List items are inside lists.",
		help: "Put the li inside a ul or ol.", noFix: "the right wrapper and its effect on layout depend on what the author meant"}, ruleListItem)
	register(spec{id: "definition-list", axe: true, desc: "Definition lists hold only dt and dd groups.",
		help: "Put only dt and dd elements, optionally grouped in div elements, inside dl.", noFix: "the right structure depends on what the author meant"}, ruleDefinitionList)
	register(spec{id: "dlitem", axe: true, desc: "dt and dd elements are inside a dl.",
		help: "Put the dt and dd inside a dl.", noFix: "the right wrapper depends on what the author meant"}, ruleDLItem)
	register(spec{id: "accesskeys", axe: true, desc: "Each access key is used once.",
		help: "Give each accesskey a different key.", noFix: "which element keeps the key is a content decision"}, ruleAccesskeys)
	register(spec{id: "hidden-content", axe: true, desc: "Content hidden from view is listed for review.",
		help: "Check that the hidden content is meant to be hidden.", noFix: "whether to show content is a content decision", needs: NeedsPerson}, ruleHiddenContent)
	register(spec{id: "server-side-image-map", axe: true, desc: "Server-side image maps are listed for review.",
		help: "Use a client-side image map with area elements.", noFix: "the areas are content", needs: NeedsPerson}, ruleServerSideImageMap)
	register(spec{id: "focus-order-semantics", axe: true, desc: "Elements in the focus order have a role that fits.",
		help: "Give the focusable element a role that says what it is.", noFix: "the right role depends on what the element does"}, ruleFocusOrderSemantics)
}

// landmarkRole returns the landmark role an element has in the accessibility
// tree, or "". A form or region counts only with an accessible name (or, for
// the region rule, an explicit region role).
func landmarkRole(p *Page, n onehtml.Node, ax accessibility.Node) string {
	switch role := ax.Role(); role {
	case "banner", "complementary", "contentinfo", "main", "navigation", "search":
		return role
	case "form", "region":
		if trim(p.Tree().Name(n)) != "" {
			return role
		}
	}
	return ""
}

type landmark struct {
	el   onehtml.Node
	role string
	ax   accessibility.Node
}

// landmarks lists the exposed landmarks in document order.
func landmarks(p *Page) []landmark {
	var out []landmark
	for _, n := range p.ElementList() {
		if !p.Exposed(n) {
			continue
		}
		ax, ok := p.AX(n)
		if !ok || ax.Ignored() {
			continue
		}
		if role := landmarkRole(p, n, ax); role != "" {
			out = append(out, landmark{n, role, ax})
		}
	}
	return out
}

func topLevel(role string) func(*Page, *Reporter) {
	return func(p *Page, r *Reporter) {
		for _, l := range landmarks(p) {
			if l.role != role {
				continue
			}
			nested := false
			for a := l.ax.Parent(); a.Valid() && !nested; a = a.Parent() {
				if dom := a.DOM(); dom.Valid() && dom.IsElement() {
					// A complementary landmark may sit in the main landmark.
					if lr := landmarkRole(p, dom, a); lr != "" && !(role == "complementary" && lr == "main") {
						nested = true
					}
				}
			}
			if nested {
				r.Failed(l.el, "The "+role+" landmark is inside another landmark.")
			} else {
				r.Passed(l.el, "The "+role+" landmark is not inside another landmark.")
			}
		}
	}
}

func noDuplicate(role string) func(*Page, *Reporter) {
	return func(p *Page, r *Reporter) {
		var same []landmark
		for _, l := range landmarks(p) {
			if l.role == role {
				same = append(same, l)
			}
		}
		for _, l := range same {
			if len(same) > 1 {
				r.Failed(l.el, "The page has more than one "+role+" landmark.")
			} else {
				r.Passed(l.el, "The page has one "+role+" landmark.")
			}
		}
	}
}

func ruleOneMain(p *Page, r *Reporter) {
	root := p.Doc.DocumentElement()
	if !root.Valid() {
		return
	}
	for _, l := range landmarks(p) {
		if l.role == "main" {
			r.Passed(root, "The page has a main landmark.")
			return
		}
	}
	r.Failed(root, "The page has no main landmark.")
}

func ruleLandmarkUnique(p *Page, r *Reporter) {
	ls := landmarks(p)
	count := map[string]int{}
	key := func(l landmark) string { return l.role + "\x00" + foldName(p.Tree().Name(l.el)) }
	for _, l := range ls {
		count[key(l)]++
	}
	for _, l := range ls {
		if count[key(l)] > 1 {
			r.Failed(l.el, "Another "+l.role+" landmark has the same name.")
		} else {
			r.Passed(l.el, "The landmark's role and name are unique.")
		}
	}
}

// ---- region ----------------------------------------------------------------

// regionCovering reports whether the element's content is reachable by
// landmark navigation or is meant to be found some other way: a landmark
// (an unnamed region role counts here, as WAI-ARIA gives it the role), a
// dialog, a live region or a skip link.
func regionCovering(p *Page, n onehtml.Node) bool {
	if n.Is("a") {
		if h, ok := linkHref(n); ok && strings.HasPrefix(h, "#") && len(h) > 1 {
			return true
		}
	}
	if v, ok := n.Get("aria-live"); ok {
		if t := lower(trim(v)); t == "polite" || t == "assertive" {
			return true
		}
	}
	ax, ok := p.AX(n)
	if !ok {
		return false
	}
	switch ax.Role() {
	case "dialog", "alertdialog", "alert", "status", "log":
		return true
	}
	if explicitRole(n) == "region" {
		return true
	}
	return landmarkRole(p, n, ax) != ""
}

// regionContent reports whether the element is page content of its own: an
// image, a control, media or embedded content, as opposed to text.
func regionContentElement(n onehtml.Node) bool {
	switch n.Name() {
	case "img", "select", "textarea", "video", "audio", "canvas", "object", "embed":
		return true
	case "input":
		return inputType(n) != "hidden"
	}
	return false
}

func nonBlank(s string) bool { return trim(s) != "" }

func ruleRegion(p *Page, r *Reporter) {
	root := p.Doc.DocumentElement()
	body := p.Doc.Body()
	if !root.Valid() || !body.Valid() {
		return
	}
	// Per element: does its subtree hold a landmark, and does it hold page
	// content outside buttons? Both come from one pass in reverse document
	// order, which visits children before parents.
	elems := p.ElementList()
	inside := map[onehtml.Node]bool{}
	content := map[onehtml.Node]bool{}
	covering := map[onehtml.Node]bool{}
	own := map[onehtml.Node]bool{} // stray text of the element's own
	for _, n := range elems {
		covering[n] = regionCovering(p, n)
	}
	for i := len(elems) - 1; i >= 0; i-- {
		n := elems[i]
		par := n.Parent()
		if !par.IsElement() {
			continue
		}
		if covering[n] || inside[n] {
			inside[par] = true
		}
		if content[n] {
			content[par] = true
		}
	}
	// Text inside a button, svg or iframe is not page content on its own.
	skip := map[onehtml.Node]bool{}
	for _, n := range elems {
		skip[n] = skip[n.Parent()] || n.Is("button") || n.Is("svg") || n.Is("iframe")
	}
	for _, n := range elems {
		if n.Is("button") || !drawn(p, n) || !p.Exposed(n) || n.Is("svg") || n.Is("iframe") {
			continue
		}
		has := regionContentElement(n)
		for c := range n.Children() {
			if c.Kind() == onehtml.TextNode && nonBlank(c.TextContent()) && !skip[n] {
				has = true
				own[n] = true
			}
		}
		if has && !covering[n] {
			content[n] = true
		}
	}
	// content currently holds only elements with content of their own;
	// propagate it up again now that it is complete.
	for i := len(elems) - 1; i >= 0; i-- {
		n := elems[i]
		if par := n.Parent(); par.IsElement() && content[n] && !covering[n] {
			content[par] = true
		}
	}
	anyContent, anyFailed := false, false
	state := map[onehtml.Node]uint8{} // 1 covered, 2 reported
	inBody := map[onehtml.Node]bool{body: true}
	for _, n := range elems {
		if n == body || !inBody[n.Parent()] {
			continue
		}
		inBody[n] = true
		if !p.Rendered(n) {
			continue
		}
		par := n.Parent()
		if st := state[par]; st != 0 {
			state[n] = st
			if p.Exposed(n) {
				r.Passed(n, "The element is covered by a landmark or by content already reported.")
			}
			continue
		}
		switch {
		case !p.Exposed(n):
			state[n] = 1
		case covering[n]:
			state[n] = 1
			anyContent = anyContent || content[n] || true
			r.Passed(n, "The element is a landmark, dialog, live region or skip link.")
		case inside[n]:
			if own[n] {
				anyFailed, anyContent = true, true
				r.Failed(n, "The element has text of its own outside any landmark.")
			} else {
				r.Passed(n, "The element holds landmarks.")
			}
		case content[n]:
			state[n] = 2
			anyFailed, anyContent = true, true
			r.Failed(n, "The element holds content that is not inside a landmark.")
		default:
			r.Passed(n, "The element holds no content outside landmarks.")
		}
	}
	if anyContent && !anyFailed {
		r.Passed(root, "All content is inside landmarks.")
	}
}

// ---- skip links, headings --------------------------------------------------

func ruleSkipLink(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("a") {
			continue
		}
		h, ok := linkHref(n)
		if !ok || !strings.HasPrefix(h, "#") || len(h) < 2 {
			continue
		}
		frag := h[1:]
		if lower(frag) == "top" {
			r.Passed(n, "The link points at the top of the page.")
			continue
		}
		if !fragmentExists(p, frag) {
			r.Failed(n, "The link's target does not exist.", Finding{Attribute: "href", Value: h})
			continue
		}
		var target onehtml.Node
		for _, c := range p.ByID(frag) {
			target = c
			break
		}
		if target.Valid() && !p.Rendered(target) {
			r.CantTell(n, "The link's target is not shown.")
			continue
		}
		r.Passed(n, "The link's target exists.")
	}
}

// headingLevel returns the level of an exposed heading.
func headingLevel(p *Page, n onehtml.Node) (int, bool) {
	ax, ok := p.AX(n)
	if !ok || ax.Ignored() || !p.Exposed(n) || ax.Role() != "heading" {
		return 0, false
	}
	if len(n.Name()) == 2 && n.Name()[0] == 'h' && n.Name()[1] >= '1' && n.Name()[1] <= '6' && explicitRole(n) == "" {
		return int(n.Name()[1] - '0'), true
	}
	if v, ok := n.Get("aria-level"); ok {
		if k, ok := parseInt(trim(v)); ok && k >= 1 {
			return k, true
		}
	}
	return 2, true
}

func ruleHeadingOrder(p *Page, r *Reporter) {
	prev := 0
	for _, n := range p.ElementList() {
		lvl, ok := headingLevel(p, n)
		if !ok {
			continue
		}
		if prev != 0 && lvl > prev+1 {
			r.Failed(n, "The heading level skips from "+itoa(prev)+" to "+itoa(lvl)+".", Finding{Attribute: "aria-level", Value: itoa(lvl)})
		} else {
			r.Passed(n, "The heading level follows the previous one.")
		}
		prev = lvl
	}
}

func rulePageHeadingOne(p *Page, r *Reporter) {
	root := p.Doc.DocumentElement()
	if !root.Valid() {
		return
	}
	for _, n := range p.ElementList() {
		if lvl, ok := headingLevel(p, n); ok && lvl == 1 {
			r.Passed(root, "The page has a level-one heading.")
			return
		}
	}
	r.Failed(root, "The page has no level-one heading.")
}

// rulePAsHeading looks for paragraphs styled like headings (WCAG technique
// F2): short, followed by another paragraph, and set apart by weight,
// slant or size. Computed style decides; no layout is needed.
func rulePAsHeading(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("p") || !p.Exposed(n) || !drawn(p, n) {
			continue
		}
		next := nextElement(n)
		text := strings.TrimSpace(n.TextContent())
		if !next.Is("p") || text == "" {
			continue
		}
		if len(text) > 140 {
			r.Passed(n, "The paragraph is too long to be a heading.")
			continue
		}
		bold := allBold(p, n)
		italic := p.CSS(n, "font-style") != "normal" && p.CSS(next, "font-style") == "normal" && allText(n, func(e onehtml.Node) bool { return p.CSS(e, "font-style") != "normal" })
		bigger := false
		if a, ok1 := cssPx(p.CSS(n, "font-size")); ok1 {
			if b, ok2 := cssPx(p.CSS(next, "font-size")); ok2 && b > 0 && a >= 1.4*b {
				bigger = true
			}
		}
		switch {
		case bigger && (bold || italic) && 2*len(text) < len(strings.TrimSpace(next.TextContent())):
			// Set apart by size and weight or slant, and much shorter than the
			// paragraph after it: it reads as a heading.
			r.Failed(n, "The paragraph looks like a heading.")
		case bigger:
			r.CantTell(n, "The paragraph is larger than the next one; check whether it is a heading.")
		default:
			r.Passed(n, "The paragraph does not look like a heading.")
		}
	}
}

func nextElement(n onehtml.Node) onehtml.Node {
	for s := n.NextSibling(); s.Valid(); s = s.NextSibling() {
		if s.IsElement() {
			return s
		}
	}
	return onehtml.Node{}
}

// allText reports whether every non-blank text node under n has an element
// parent for which ok holds.
func allText(n onehtml.Node, ok func(onehtml.Node) bool) bool {
	any := false
	for d := range n.Descendants() {
		if d.Kind() == onehtml.TextNode && nonBlank(d.TextContent()) {
			par := d.Parent()
			if !par.IsElement() || !ok(par) {
				return false
			}
			any = true
		}
	}
	return any
}

func allBold(p *Page, n onehtml.Node) bool {
	return allText(n, func(e onehtml.Node) bool {
		w, ok := parseInt(p.CSS(e, "font-weight"))
		return ok && w >= 700
	})
}

// ---- lists -----------------------------------------------------------------

func listRole(n onehtml.Node) string { return explicitRole(n) }

func ruleList(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if (!n.Is("ul") && !n.Is("ol")) || !p.Rendered(n) {
			continue
		}
		if er := listRole(n); er != "" && er != "list" {
			continue
		}
		bad := ""
		for c := range n.Children() {
			switch {
			case c.Kind() == onehtml.TextNode:
				if nonBlank(c.TextContent()) {
					bad = "text"
				}
			case !c.IsElement():
			case c.Is("script") || c.Is("template"):
			case !p.Rendered(c):
			case c.Is("li") && (explicitRole(c) == "" || explicitRole(c) == "listitem"):
			case explicitRole(c) == "listitem":
			default:
				bad = c.Name()
			}
			if bad != "" {
				break
			}
		}
		if bad != "" {
			r.Failed(n, "The list has a child that is not a list item: "+bad+".")
		} else {
			r.Passed(n, "The list holds only list items.")
		}
	}
}

func ruleListItem(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("li") || !p.Exposed(n) {
			continue
		}
		if er := explicitRole(n); er != "" && er != "listitem" {
			continue
		}
		par := n.Parent()
		ok := false
		if par.IsElement() {
			pr := explicitRole(par)
			switch {
			case pr == "list":
				ok = true
			case par.Is("ul") || par.Is("ol") || par.Is("menu"):
				ok = pr == "" || pr == "none" || pr == "presentation"
			}
		}
		if ok {
			r.Passed(n, "The list item is inside a list.")
		} else {
			r.Failed(n, "The list item is not inside a list.")
		}
	}
}

func ruleDefinitionList(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("dl") || !p.Rendered(n) || explicitRole(n) != "" {
			continue
		}
		// The content model: groups of one or more dt then one or more dd,
		// each group optionally in a div.
		state := 0 // 0 expecting dt, 1 in dt run, 2 in dd run
		ok := true
		check := func(c onehtml.Node) {
			switch {
			case c.Is("dt"):
				if state == 2 || state == 0 || state == 1 {
					state = 1
				}
			case c.Is("dd"):
				if state == 0 {
					ok = false
				}
				state = 2
			default:
				ok = false
			}
		}
		for c := range n.Children() {
			switch {
			case c.Kind() == onehtml.TextNode:
				if nonBlank(c.TextContent()) {
					ok = false
				}
			case !c.IsElement():
			case c.Is("script") || c.Is("template"):
			case c.Is("div"):
				if state == 1 {
					ok = false
				}
				state = 0
				for g := range c.Children() {
					switch {
					case g.Kind() == onehtml.TextNode:
						if nonBlank(g.TextContent()) {
							ok = false
						}
					case !g.IsElement() || g.Is("script") || g.Is("template"):
					default:
						check(g)
					}
				}
				if state == 1 {
					ok = false
				}
				state = 0
			default:
				check(c)
			}
		}
		if state == 1 {
			ok = false // a term with no definition
		}
		if ok {
			r.Passed(n, "The definition list holds terms and definitions.")
		} else {
			r.Failed(n, "The definition list does not hold only terms followed by definitions.")
		}
	}
}

func ruleDLItem(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !(n.Is("dt") || n.Is("dd")) || !p.Exposed(n) {
			continue
		}
		par := n.Parent()
		ok := par.Is("dl")
		if !ok && par.Is("div") && par.Parent().Is("dl") {
			ok = true
		}
		if ok {
			r.Passed(n, "The element is inside a definition list.")
		} else {
			r.Failed(n, "The element is not inside a definition list.")
		}
	}
}

// ---- access keys, hidden content, image maps, focus order -----------------

func ruleAccesskeys(p *Page, r *Reporter) {
	users := map[string]int{}
	keys := func(n onehtml.Node) []string {
		var out []string
		v, _ := n.Get("accesskey")
		for _, t := range fields(v) {
			out = append(out, lower(t))
		}
		return out
	}
	for _, n := range p.ElementList() {
		if n.Has("accesskey") && p.Rendered(n) {
			for _, k := range keys(n) {
				users[k]++
			}
		}
	}
	for _, n := range p.ElementList() {
		if !n.Has("accesskey") || !p.Rendered(n) {
			continue
		}
		dup := ""
		for _, k := range keys(n) {
			if users[k] > 1 {
				dup = k
			}
		}
		if dup != "" {
			r.Failed(n, "Another element uses the same access key.", Finding{Attribute: "accesskey", Value: dup})
		} else {
			r.Passed(n, "The access key is used once.")
		}
	}
}

func hiddenHasContent(n onehtml.Node) bool {
	if nonBlank(n.TextContent()) {
		return true
	}
	is := func(d onehtml.Node) bool {
		switch d.Name() {
		case "img", "video", "audio", "iframe", "canvas", "object", "embed", "svg", "select", "textarea":
			return true
		case "input":
			return inputType(d) != "hidden"
		}
		return false
	}
	if is(n) {
		return true
	}
	for d := range n.Descendants() {
		if d.IsElement() && is(d) {
			return true
		}
	}
	return false
}

func ruleHiddenContent(p *Page, r *Reporter) {
	hiddenRoot := map[onehtml.Node]bool{}
	headSet := map[onehtml.Node]bool{}
	for _, n := range p.ElementList() {
		if n.Is("head") || headSet[n.Parent()] {
			headSet[n] = true
			continue
		}
		if hiddenRoot[n.Parent()] {
			hiddenRoot[n] = true
			r.Passed(n, "The element is inside hidden content already listed.")
			continue
		}
		switch n.Name() {
		case "script", "style", "template", "noscript", "datalist":
			r.Passed(n, "The element holds no content to show.")
			continue
		}
		hidden := !p.Rendered(n) || p.VisibilityHidden(n)
		if hidden && !p.AriaHidden(n) && hiddenHasContent(n) {
			hiddenRoot[n] = true
			r.CantTell(n, "The element is hidden from view and holds content.")
		} else {
			r.Passed(n, "The element holds no hidden content to review.")
		}
	}
}

func ruleServerSideImageMap(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("img") || !n.Has("ismap") || !p.Exposed(n) {
			continue
		}
		r.CantTell(n, "The image is a server-side image map; check that the same links are available some other way.")
	}
}

func ruleFocusOrderSemantics(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Has("tabindex") || natively(n) || !p.TabStop(n) || !p.Exposed(n) {
			continue
		}
		ax, ok := p.AX(n)
		if !ok {
			continue
		}
		role := ax.Role()
		ok = isWidgetRole(role) || hasRole("banner complementary contentinfo main navigation search form region dialog alertdialog application tabpanel", role)
		if !ok {
			ov := p.CSS(n, "overflow")
			ok = strings.Contains(ov, "auto") || strings.Contains(ov, "scroll")
		}
		if ok {
			r.Passed(n, "The focusable element has a role that fits.")
		} else {
			r.Failed(n, "The focusable element has no role that says what it is.")
		}
	}
}
