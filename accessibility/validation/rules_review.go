package validation

import (
	"net/url"
	"slices"
	"strings"

	"recursiveai.org/go/onehtml"
)

// Rules that find what a person has to judge: pictures that may hold text or
// be decoration, headings and labels that must describe their content, and
// links and frames that share a name. Each finds the targets of its ACT rule
// from markup and the cascade; where the markup settles the verdict (the same
// target) it passes, otherwise the result is cantTell.

func init() {
	register(spec{id: "image-of-text", act: "0va7u6", crit: "1.4.5 1.4.9", impact: Serious, needs: NeedsPerson, tags: "cat.text-alternatives",
		desc: "A picture does not hold text that could be real text.", help: "Use real text styled with CSS instead of a picture of text.",
		noFix: "what a picture shows is not in the document"}, ruleImageOfText)
	register(spec{id: "image-decorative", act: "e88epe", crit: "1.1.1", impact: Serious, needs: NeedsPerson, tags: "cat.text-alternatives",
		desc: "A picture the accessibility tree leaves out is decoration.", help: "Give a meaningful picture a text alternative.",
		noFix: "whether a picture is decoration is a judgement"}, ruleImageDecorative)
	register(spec{id: "heading-descriptive", act: "b49b2e", crit: "2.4.6", impact: Moderate, needs: NeedsPerson, tags: "cat.name-role-value",
		desc: "A heading describes the content it introduces.", help: "Make the heading say what the section is about.",
		noFix: "the wording of a heading is content"}, ruleHeadingDescriptive)
	register(spec{id: "label-descriptive", act: "cc0f0a", crit: "2.4.6", impact: Moderate, needs: NeedsPerson, tags: "cat.forms",
		desc: "The visible label of a form field describes its purpose.", help: "Make the label say what the field is for.",
		noFix: "the wording of a label is content"}, ruleLabelDescriptive)
	register(spec{id: "frame-title-unique", act: "4b1c6c", axe: true, crit: "4.1.2", impact: Minor, tags: "cat.text-alternatives",
		desc: "Frames with the same accessible name show the same or equivalent resources.", help: "Give frames that show different resources different names.",
		noFix: "a frame's name is content"}, ruleFrameTitleUnique)
	register(spec{id: "identical-links-same-context", act: "fd3a94", crit: "2.4.4 2.4.9", impact: Minor, tags: "cat.name-role-value",
		desc: "Links with the same name in the same context lead to the same or equivalent resources.", help: "Give links that lead to different resources different names.",
		noFix: "a link's name is content"}, ruleIdenticalLinksContext)
}

// drawn reports whether the element generates a box and is not hidden by
// visibility: the sense of "visible on the page" a static check can give.
func drawn(p *Page, n onehtml.Node) bool { return p.Rendered(n) && !p.VisibilityHidden(n) }

// foldName normalises an accessible name for comparison, as the ACT
// definition of matching characters does: white space trimmed and collapsed,
// letter case ignored.
func foldName(s string) string { return strings.Join(fields(lower(s)), " ") }

// inTree returns the role of an element that is exposed to assistive
// technology.
func inTree(p *Page, n onehtml.Node) (role string, ok bool) {
	ax, found := p.AX(n)
	if !found || ax.Ignored() || !p.Exposed(n) {
		return "", false
	}
	return ax.Role(), true
}

// ---- images -------------------------------------------------------------

func hasURLImage(v string) bool {
	return v != "" && v != "none" && (strings.Contains(v, "url(") || strings.Contains(v, "image-set("))
}

// isPicture reports whether the element is a picture in the sense of ACT
// 0va7u6: an img with a source, an image input, an SVG image, an object that
// embeds data, or an element with a url() background image.
func isPicture(p *Page, n onehtml.Node) bool {
	switch n.Namespace() {
	case onehtml.SVG:
		if n.Name() == "image" {
			return true
		}
	case onehtml.HTML:
		switch n.Name() {
		case "img":
			return trim(attrOr(n, "src")) != "" || trim(attrOr(n, "srcset")) != ""
		case "input":
			return inputType(n) == "image" && trim(attrOr(n, "src")) != ""
		case "object":
			return trim(attrOr(n, "data")) != ""
		}
	default:
		return false
	}
	return hasURLImage(p.CSS(n, "background-image"))
}

func ruleImageOfText(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !drawn(p, n) || !isPicture(p, n) {
			continue
		}
		r.CantTell(n, "A person has to judge whether the picture holds text that could be real text.")
	}
}

// ruleImageDecorative judges pictures the accessibility tree leaves out
// (ACT e88epe): are they decoration? An element named by its author's own
// label, or a picture inside one, is not a candidate.
func ruleImageDecorative(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !drawn(p, n) {
			continue
		}
		switch {
		case n.Namespace() == onehtml.HTML && (n.Is("img") || n.Is("canvas")):
		case n.Namespace() == onehtml.SVG && n.Name() == "svg":
		default:
			continue
		}
		if !decorativeCandidate(p, n) || insideAuthorNamed(n) {
			continue
		}
		r.CantTell(n, "The picture is not in the accessibility tree; a person has to judge whether it is decoration.")
	}
}

func decorativeCandidate(p *Page, n onehtml.Node) bool {
	role, ok := inTree(p, n)
	if !ok || role == "none" || role == "presentation" {
		return true
	}
	if explicitRole(n) != "" {
		return false
	}
	named := trim(p.Tree().Name(n)) != ""
	switch {
	case n.Namespace() == onehtml.SVG:
		return role == "graphics-document" && !named
	case n.Is("canvas"):
		return !named
	}
	return false
}

// insideAuthorNamed reports whether an ancestor carries an author-written
// name: the picture is then part of a named whole.
func insideAuthorNamed(n onehtml.Node) bool {
	for a := range n.Ancestors() {
		if !a.IsElement() {
			continue
		}
		if trim(attrOr(a, "aria-label")) != "" || trim(attrOr(a, "aria-labelledby")) != "" {
			return true
		}
	}
	return false
}

// ---- headings and labels --------------------------------------------------

func ruleHeadingDescriptive(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) || !drawn(p, n) || effectiveRole(p, n) != "heading" {
			continue
		}
		if trim(p.Tree().Name(n)) == "" && trim(n.TextContent()) == "" {
			continue
		}
		r.CantTell(n, "A person has to judge whether the heading describes its section.")
	}
}

var labelFieldRoles = map[string]bool{"checkbox": true, "combobox": true, "listbox": true, "menuitemcheckbox": true,
	"menuitemradio": true, "radio": true, "searchbox": true, "slider": true, "spinbutton": true, "switch": true, "textbox": true}

// labelable reports whether the element can be the target of a label (HTML
// "labelable elements"), including the custom elements the style context
// declares form-associated.
func labelable(p *Page, n onehtml.Node) bool {
	if n.Namespace() != onehtml.HTML {
		return false
	}
	if strings.Contains(n.Name(), "-") {
		return p != nil && p.Styles != nil && slices.Contains(p.Styles.Context().FormAssociated, n)
	}
	switch n.Name() {
	case "button", "meter", "output", "progress", "select", "textarea":
		return true
	case "input":
		return inputType(n) != "hidden"
	}
	return false
}

// labelControl returns the control a label element labels: the element its
// for attribute names, or else the first labelable descendant.
func labelControl(p *Page, l onehtml.Node) onehtml.Node {
	if v, ok := l.Get("for"); ok {
		if els := p.ByID(v); len(els) > 0 && labelable(p, els[0]) {
			return els[0]
		}
		return onehtml.Node{}
	}
	for d := range l.Descendants() {
		if d.IsElement() && labelable(p, d) {
			return d
		}
	}
	return onehtml.Node{}
}

func ruleLabelDescriptive(p *Page, r *Reporter) {
	seen := map[onehtml.Node]bool{}
	report := func(l onehtml.Node) {
		if seen[l] {
			return
		}
		seen[l] = true
		// An aria-hidden label is still on screen, so it is judged.
		if drawn(p, l) {
			r.CantTell(l, "A person has to judge whether the label describes the field.")
		}
	}
	field := func(c onehtml.Node) bool {
		return c.IsElement() && ariaCandidate(c) && drawn(p, c) && labelFieldRoles[effectiveRole(p, c)]
	}
	for _, n := range p.ElementList() {
		if n.Namespace() == onehtml.HTML && n.Is("label") {
			if c := labelControl(p, n); c.Valid() && field(c) {
				report(n)
			}
		}
		if !field(n) {
			continue
		}
		for _, id := range fields(attrOr(n, "aria-labelledby")) {
			if els := p.ByID(id); len(els) > 0 {
				report(els[0])
			}
		}
	}
}

// ---- frames and links -----------------------------------------------------

// pageBase is the URL relative references resolve against: the document's
// first base element with an href, else a fixed placeholder, as the library
// does not know the page's own address.
func (p *Page) pageBase() *url.URL {
	if p.haveBase {
		return p.baseURL
	}
	p.haveBase = true
	p.baseURL, _ = url.Parse("https://page.invalid/")
	for _, n := range p.ElementList() {
		if n.Namespace() == onehtml.HTML && n.Is("base") {
			if h, ok := n.Get("href"); ok {
				if u, err := p.baseURL.Parse(trim(h)); err == nil {
					p.baseURL = u
				}
				break
			}
		}
	}
	return p.baseURL
}

// resolve resolves a reference against the page base; a reference that does
// not parse is returned as written.
func (p *Page) resolve(ref string) string {
	ref = trim(ref)
	u, err := p.pageBase().Parse(ref)
	if err != nil {
		return ref
	}
	return u.String()
}

func ruleFrameTitleUnique(p *Page, r *Reporter) {
	groups := map[string][]onehtml.Node{}
	var order []string
	for _, n := range p.ElementList() {
		if n.Namespace() != onehtml.HTML || !n.Is("iframe") {
			continue
		}
		if _, ok := inTree(p, n); !ok {
			continue
		}
		name := foldName(p.Tree().Name(n))
		if name == "" {
			continue
		}
		if _, ok := groups[name]; !ok {
			order = append(order, name)
		}
		groups[name] = append(groups[name], n)
	}
	for _, name := range order {
		g := groups[name]
		if len(g) < 2 {
			continue
		}
		same := true
		key := frameResource(p, g[0])
		for _, n := range g[1:] {
			same = same && frameResource(p, n) == key
		}
		for _, n := range g {
			if same {
				r.Passed(n, "The frames with this name show the same resource.")
			} else {
				r.CantTell(n, "Frames with this name show different resources; a person has to judge whether they are equivalent.")
			}
		}
	}
}

func frameResource(p *Page, n onehtml.Node) string {
	if v, ok := n.Get("srcdoc"); ok {
		return "srcdoc:" + v
	}
	if v := trim(attrOr(n, "src")); v != "" {
		return p.resolve(v)
	}
	return "about:blank"
}

// linkHref returns the address of a link element: href, or xlink:href on SVG.
func linkHref(n onehtml.Node) (string, bool) {
	if v, ok := n.Get("href"); ok {
		return v, true
	}
	if n.Namespace() == onehtml.SVG {
		for a := range n.Attrs() {
			if a.Name() == "xlink:href" {
				return a.Value(), true
			}
		}
	}
	return "", false
}

// contextBlock returns the closest ancestor that is a block-level box: the
// sentence, paragraph, list item or table cell a link sits in.
func contextBlock(p *Page, n onehtml.Node) int {
	for a := range n.Ancestors() {
		if !a.IsElement() {
			continue
		}
		switch d := p.CSS(a, "display"); {
		case d == "block", d == "list-item", d == "flow-root", d == "table-cell", strings.HasPrefix(d, "table"),
			strings.Contains(d, "flex"), strings.Contains(d, "grid"):
			return a.Index()
		}
	}
	return -1
}

func ruleIdenticalLinksContext(p *Page, r *Reporter) {
	type key struct {
		name string
		ctx  int
	}
	groups := map[key][]onehtml.Node{}
	var order []key
	for _, n := range p.ElementList() {
		role, ok := inTree(p, n)
		if !ok || role != "link" {
			continue
		}
		name := foldName(p.Tree().Name(n))
		if name == "" {
			continue
		}
		k := key{name, contextBlock(p, n)}
		if _, seen := groups[k]; !seen {
			order = append(order, k)
		}
		groups[k] = append(groups[k], n)
	}
	for _, k := range order {
		g := groups[k]
		if len(g) < 2 {
			continue
		}
		first, ok := linkHref(g[0])
		same := ok && trim(first) != ""
		target := p.resolve(first)
		for _, n := range g[1:] {
			h, ok := linkHref(n)
			same = same && ok && trim(h) != "" && p.resolve(h) == target
		}
		for _, n := range g {
			if same {
				r.Passed(n, "The links with this name in this context lead to the same resource.")
			} else {
				r.CantTell(n, "Links with this name in this context lead to different resources; a person has to judge whether they are equivalent.")
			}
		}
	}
}
