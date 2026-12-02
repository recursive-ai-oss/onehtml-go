package validation

import (
	"net/url"

	"recursiveai.org/go/onehtml"
)

// Rules about links and images whose names a person has to judge. A program
// can find the links and the images and say where links lead; whether a text
// is descriptive, or whether two destinations serve the same purpose, is the
// reader's call, so most results are "cantTell".

func init() {
	register(spec{id: "identical-links-same-purpose", act: "b20e66", axe: true, crit: "2.4.9", impact: Minor, tags: "cat.semantics", needs: NeedsPerson,
		desc: "Links with the same name lead to the same place or to equivalent content.",
		help: "Give links that lead to different places different names.", noFix: "a link name is content"},
		ruleIdenticalLinks)
	register(spec{id: "link-in-context-descriptive", act: "5effbb", crit: "2.4.4", impact: Serious, tags: "cat.name-role-value", needs: NeedsPerson,
		desc: "The name of a link, with its surrounding context, describes where it leads.",
		help: "Make the link name, or its context, say what the link is for.", noFix: "a link name is content"},
		func(p *Page, r *Reporter) {
			askAboutLinks(p, r, "Check that the name of this link, in its context, describes its purpose.")
		})
	register(spec{id: "link-descriptive", act: "aizyf1", crit: "2.4.9", impact: Minor, tags: "cat.name-role-value", needs: NeedsPerson,
		desc: "The name of a link alone describes where it leads.",
		help: "Make the link name say what the link is for.", noFix: "a link name is content"},
		func(p *Page, r *Reporter) {
			askAboutLinks(p, r, "Check that the name of this link alone describes its purpose.")
		})
	register(spec{id: "image-name-descriptive", act: "qt1vmo", crit: "1.1.1", impact: Moderate, tags: "cat.text-alternatives", needs: NeedsPerson,
		desc: "The name of an image describes what the image shows.",
		help: "Make the image's text alternative describe the image.", noFix: "a text alternative is content"},
		ruleImageDescriptive)
}

// exposedLinks lists, in document order, the links a person can reach: nodes
// in the accessibility tree with the role link, exposed, with a name.
func exposedLinks(p *Page) (links []onehtml.Node, names []string) {
	for _, n := range p.ElementList() {
		ax, ok := p.AX(n)
		if !ok || ax.Role() != "link" || !p.Exposed(n) {
			continue
		}
		name := trim(p.Tree().Name(n))
		if name == "" {
			continue
		}
		links = append(links, n)
		names = append(names, name)
	}
	return
}

func askAboutLinks(p *Page, r *Reporter, msg string) {
	links, _ := exposedLinks(p)
	for _, n := range links {
		r.CantTell(n, msg)
	}
}

// collapse trims and collapses ASCII white space and folds ASCII case: the
// comparison key of a name.
func collapse(s string) string {
	var b []byte
	space := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isSpace(c) {
			space = true
			continue
		}
		if space && len(b) > 0 {
			b = append(b, ' ')
		}
		space = false
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b = append(b, c)
	}
	return string(b)
}

// linkTarget is the address a link leads to, resolved against the document's
// base element or, when it has none, a placeholder (the page's own address is
// unknown), without the fragment. The bool is false for a link with no href.
func linkTarget(base *url.URL, n onehtml.Node) (string, bool) {
	href, ok := n.Get("href")
	if !ok {
		href, ok = n.Get("xlink:href")
	}
	if !ok {
		return "", false
	}
	u, err := base.Parse(trim(href))
	if err != nil {
		return trim(href), true
	}
	u.Fragment = ""
	u.RawFragment = ""
	return u.String(), true
}

func pageBase(p *Page) *url.URL {
	base, _ := url.Parse("https://page.invalid/")
	for _, n := range p.ElementList() {
		if n.Is("base") && n.Namespace() == onehtml.HTML {
			if h, ok := n.Get("href"); ok {
				if u, err := base.Parse(trim(h)); err == nil {
					return u
				}
			}
			break
		}
	}
	return base
}

func ruleIdenticalLinks(p *Page, r *Reporter) {
	links, names := exposedLinks(p)
	if len(links) < 2 {
		return
	}
	base := pageBase(p)
	groups := map[string][]int{}
	var order []string
	for i, nm := range names {
		k := collapse(nm)
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], i)
	}
	for _, k := range order {
		g := groups[k]
		if len(g) < 2 {
			continue
		}
		same := true
		first, ok := linkTarget(base, links[g[0]])
		if !ok {
			same = false
		}
		for _, i := range g[1:] {
			t, ok := linkTarget(base, links[i])
			if !ok || t != first {
				same = false
			}
		}
		for _, i := range g {
			if same {
				r.Passed(links[i], "Every link with this name leads to the same address.")
			} else {
				r.CantTell(links[i], "Links with this name lead to different addresses; check that they serve the same purpose.")
			}
		}
	}
}

// ruleImageDescriptive asks about every exposed image with a name. A graphic
// that is part of a link or button is named as part of that control and is
// left out.
func ruleImageDescriptive(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !(n.Is("img") || (n.Name() == "svg" && n.Namespace() == onehtml.SVG) || n.Is("canvas") || explicitRole(n) == "img") || !p.Exposed(n) {
			continue
		}
		if _, ok := p.AX(n); !ok || trim(p.Tree().Name(n)) == "" {
			continue
		}
		inControl := false
		for a := range n.Ancestors() {
			if ar := roleOf(a); ar == "link" || ar == "button" {
				inControl = true
				break
			}
		}
		if inControl {
			continue
		}
		r.CantTell(n, "Check that the text alternative describes the image.")
	}
}
