package validation

import (
	"sort"
	"strings"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/internal/langtag"
)

// spec is the compact form of a rule's description used by the built-in rules.
type spec struct {
	id      string
	act     string // space separated ACT ids
	axe     bool   // the id is also axe-core's
	crit    string // space separated criterion numbers; empty: best practice
	impact  Impact
	tags    string
	needs   Needs
	desc    string
	help    string
	noFix   string
	fixText string
}

func (s spec) info() Info {
	i := Info{ID: s.id, Description: s.desc, Help: s.help, Impact: s.impact, Needs: s.needs,
		Fix: s.fixText, NoFixReason: s.noFix}
	if s.axe {
		i.Sources = append(i.Sources, Source{SourceAxe, s.id, ""})
	}
	for _, a := range strings.Fields(s.act) {
		id, aspect, _ := strings.Cut(a, ":")
		i.Sources = append(i.Sources, Source{SourceACT, id, aspect})
	}
	if len(i.Sources) == 0 {
		i.Sources = []Source{{SourceOwn, s.id, ""}}
	}
	i.Criteria = strings.Fields(s.crit)
	i.Tags = strings.Fields(s.tags)
	// An axe rule's impact, criteria and tags are axe's published ones, so a
	// result labelled with the axe id means the same as axe's.
	if a, ok := LookupAxeRule(s.id); ok && s.axe {
		i.Impact = a.Impact
		i.Criteria = a.Criteria()
		i.Tags = append([]string(nil), a.Tags...)
	}
	if i.NoFixReason == "" && i.Fix == "" {
		i.NoFixReason = "the correct value depends on the content"
	}
	return i
}

func (s spec) rule(fn func(*Page, *Reporter)) Rule { return NewRule(s.info(), fn) }

var registry []Rule

func register(s spec, fn func(*Page, *Reporter)) { registry = append(registry, s.rule(fn)) }

// builtinRules returns every built-in rule, in id order.
func builtinRules() []Rule {
	out := append([]Rule(nil), registry...)
	sort.Slice(out, func(i, j int) bool { return out[i].Info().ID < out[j].Info().ID })
	return out
}

// BuiltinRules describes every rule the package ships, in id order.
func BuiltinRules() []*Info {
	rs := builtinRules()
	out := make([]*Info, len(rs))
	for i, r := range rs {
		out[i] = r.Info()
	}
	return out
}

func init() {
	register(spec{id: "document-title", act: "2779a5", axe: true, crit: "2.4.2", impact: Serious, tags: "cat.text-alternatives",
		desc: "The page has a non-empty title element.", help: "Give the page a descriptive title element in the head."}, ruleDocumentTitle)
	register(spec{id: "document-title-descriptive", act: "c4a8a4", crit: "2.4.2", impact: Serious, needs: NeedsPerson, tags: "cat.text-alternatives",
		desc: "The page title describes the topic or purpose of the page.", help: "Make the title say what the page is for."}, ruleTitleDescriptive)
	register(spec{id: "html-has-lang", act: "b5c3f8", axe: true, crit: "3.1.1", impact: Serious, tags: "cat.language",
		desc: "The html element has a lang attribute that is not empty.", help: "Add a lang attribute naming the page language to the html element.",
		noFix: "the page's language is content"}, ruleHTMLHasLang)
	register(spec{id: "html-lang-valid", act: "bf051a", axe: true, crit: "3.1.1", impact: Serious, tags: "cat.language",
		desc: "The lang attribute of the html element names a known language.", help: "Use a BCP 47 language tag with a registered primary language.",
		noFix: "there is no value to derive a replacement from"}, ruleHTMLLangValid)
	register(spec{id: "html-xml-lang-mismatch", act: "5b7ae0", axe: true, crit: "3.1.1", impact: Moderate, tags: "cat.language",
		desc: "The lang and xml:lang attributes of the html element name the same primary language.", help: "Make lang and xml:lang agree.",
		noFix: "which of the two is right is content"}, ruleHTMLXMLLang)
	register(spec{id: "valid-lang", act: "de46e4", axe: true, crit: "3.1.2", impact: Serious, tags: "cat.language",
		desc: "Elements with their own text and a lang attribute name a known language.", help: "Use a BCP 47 language tag with a registered primary language."}, ruleValidLang)
	register(spec{id: "html-lang-matches-content", act: "ucwvc8", crit: "3.1.1", impact: Serious, needs: NeedsPerson, tags: "cat.language",
		desc: "The primary language of the html element matches the language of the page.", help: "Check that most of the page is in the declared language."}, ruleHTMLLangMatches)
	register(spec{id: "element-lang-matches-content", act: "off6ek", crit: "3.1.2", impact: Serious, needs: NeedsPerson, tags: "cat.language",
		desc: "The lang attribute of an element matches the language of its text.", help: "Check that the text is in the declared language."}, ruleElementLangMatches)
	register(spec{id: "meta-viewport", act: "b4f0c3", axe: true, crit: "1.4.4", impact: Critical, tags: "cat.sensory-and-visual-cues",
		desc: "The viewport meta element does not stop users zooming.", help: "Remove user-scalable=no and keep maximum-scale at 2 or more."}, ruleMetaViewport)
	register(spec{id: "meta-viewport-large", axe: true, impact: Minor, tags: "cat.sensory-and-visual-cues",
		desc: "The viewport meta element lets users zoom to at least 500 percent.", help: "Keep maximum-scale at 5 or more."}, ruleMetaViewportLarge)
	register(spec{id: "meta-refresh", act: "bc659a", axe: true, crit: "2.2.1", impact: Critical, tags: "cat.time-and-media",
		desc: "A delayed refresh or redirect is not used (a delay of 20 hours or more is allowed).", help: "Remove the timed refresh or make it immediate."}, ruleMetaRefresh)
	register(spec{id: "meta-refresh-no-exceptions", act: "bisz58", axe: true, crit: "2.2.4", impact: Minor, tags: "cat.time-and-media",
		desc: "A delayed refresh or redirect is not used, with no exception for long delays.", help: "Remove the timed refresh or make it immediate."}, ruleMetaRefreshNoExc)
	register(spec{id: "duplicate-id", act: "3ea0c8", axe: true, crit: "4.1.1", impact: Minor, tags: "cat.parsing",
		desc: "No two elements share an id.", help: "Give each element a distinct id.", noFix: "which element keeps the id depends on how it is used"}, ruleDuplicateID)
	register(spec{id: "duplicate-id-active", axe: true, crit: "4.1.1", impact: Serious, tags: "cat.parsing",
		desc: "No two focusable elements share an id.", help: "Give each focusable element a distinct id.", noFix: "which element keeps the id depends on how it is used"}, ruleDuplicateIDActive)
	register(spec{id: "duplicate-id-aria", axe: true, crit: "4.1.1", impact: Critical, tags: "cat.parsing",
		desc: "No two elements share an id that an ARIA attribute or a label refers to.", help: "Give each referenced element a distinct id.", noFix: "which element keeps the id depends on how it is used"}, ruleDuplicateIDAria)
	register(spec{id: "duplicate-attribute", act: "e6952f", crit: "4.1.1", impact: Minor, tags: "cat.parsing",
		desc: "No start tag repeats an attribute.", help: "Remove the repeated attribute.", noFix: "the first value wins in a browser, but the author may have meant either"}, ruleDuplicateAttr)
	register(spec{id: "tabindex", axe: true, impact: Serious, tags: "cat.keyboard",
		desc: "No element has a tabindex above zero.", help: "Use tabindex 0 or -1 and reorder the markup instead.",
		fixText: "set tabindex to 0"}, ruleTabindex)
	register(spec{id: "autocomplete-valid", act: "73f2c2", axe: true, crit: "1.3.5", impact: Serious, tags: "cat.forms",
		desc: "The autocomplete attribute of a form field has a valid value.", help: "Use the tokens of the HTML autofill detail grammar."}, ruleAutocomplete)
	register(spec{id: "marquee", axe: true, impact: Serious, tags: "cat.parsing",
		desc: "No marquee element is used.", help: "Remove the marquee element."}, func(p *Page, r *Reporter) { obsolete(p, r, "marquee") })
	register(spec{id: "blink", axe: true, crit: "2.2.2", impact: Serious, tags: "cat.time-and-media",
		desc: "No blink element is used.", help: "Remove the blink element."}, func(p *Page, r *Reporter) { obsolete(p, r, "blink") })
}

func docElement(p *Page) onehtml.Node {
	e := p.Doc.DocumentElement()
	if e.Valid() && e.Is("html") {
		return e
	}
	return onehtml.Node{}
}

func ruleDocumentTitle(p *Page, r *Reporter) {
	html := docElement(p)
	if !html.Valid() {
		return
	}
	for _, n := range p.ElementList() {
		if n.Is("title") && isDescendant(n, html) {
			if trim(n.TextContent()) != "" {
				r.Passed(n, "The page has a title.")
			} else {
				r.Failed(n, "The title element is empty.")
			}
			return
		}
	}
	r.Failed(html, "The page has no title element.")
}

func isDescendant(n, anc onehtml.Node) bool {
	for a := range n.Ancestors() {
		if a == anc {
			return true
		}
	}
	return false
}

func ruleTitleDescriptive(p *Page, r *Reporter) {
	html := docElement(p)
	if !html.Valid() {
		return
	}
	for _, n := range p.ElementList() {
		if n.Is("title") && isDescendant(n, html) {
			if trim(n.TextContent()) != "" {
				r.CantTell(n, "A person has to judge whether the title describes the page.")
			}
			return
		}
	}
}

func ruleHTMLHasLang(p *Page, r *Reporter) {
	html := docElement(p)
	if !html.Valid() {
		return
	}
	if v, ok := html.Get("lang"); ok && trim(v) != "" {
		r.Passed(html, "The html element has a lang attribute.")
		return
	}
	r.Failed(html, "The html element has no lang attribute, or it is empty.")
}

func ruleHTMLLangValid(p *Page, r *Reporter) {
	html := docElement(p)
	if !html.Valid() {
		return
	}
	v, ok := html.Get("lang")
	if !ok || trim(v) == "" {
		return
	}
	if langtag.KnownPrimary(v) {
		r.Passed(html, "The lang attribute names a known language.")
		return
	}
	r.Failed(html, "The lang attribute does not start with a registered language subtag.",
		Finding{Attribute: "lang", Value: v, Message: langProblem(v)})
}

func langProblem(v string) string {
	if !langtag.WellFormed(trim(v)) {
		return "not a well-formed language tag"
	}
	return "unknown primary language"
}

func ruleHTMLXMLLang(p *Page, r *Reporter) {
	html := docElement(p)
	if !html.Valid() {
		return
	}
	lang, ok := html.Get("lang")
	x, ok2 := html.Get("xml:lang")
	if !ok || !ok2 || !langtag.KnownPrimary(lang) || trim(x) == "" {
		return
	}
	if primary(lang) == primary(x) {
		r.Passed(html, "lang and xml:lang name the same primary language.")
		return
	}
	r.Failed(html, "lang and xml:lang name different primary languages.",
		Finding{Attribute: "lang", Value: lang}, Finding{Attribute: "xml:lang", Value: x})
}

func primary(tag string) string {
	s, _, _ := strings.Cut(trim(tag), "-")
	return lower(s)
}

func ruleHTMLLangMatches(p *Page, r *Reporter) {
	html := docElement(p)
	if !html.Valid() {
		return
	}
	if v, ok := html.Get("lang"); ok && langtag.KnownPrimary(v) {
		r.CantTell(html, "A person has to judge whether the page is in the declared language.")
	}
}

// langOwner returns the nearest ancestor-or-self element with a lang attribute,
// even an empty one (which means "unknown" and still governs its text).
// The answer is kept for every node passed: asking for every text of a deep
// page would otherwise walk to the top each time.
func langOwner(p *Page, n onehtml.Node) onehtml.Node {
	if p.owners == nil {
		p.owners = map[onehtml.Node]onehtml.Node{}
	}
	var owner onehtml.Node
	var passed []onehtml.Node
	for ; n.Valid(); n = n.Parent() {
		if o, ok := p.owners[n]; ok {
			owner = o
			break
		}
		passed = append(passed, n)
		if n.IsElement() && n.Has("lang") {
			owner = n
			break
		}
	}
	for _, x := range passed {
		p.owners[x] = owner
	}
	return owner
}

// langTexts finds the elements that own text through their lang attribute
// (ACT de46e4): a text node that is not only white space, or a non-empty alt of
// an img, in an element that is rendered, is governed by its nearest
// ancestor-or-self with a lang attribute. Text that is aria-hidden or moved
// off-screen counts; display: none text does not. With includeNamed, elements
// that an aria-labelledby names count even when not rendered, because their
// text is spoken as a name.
func langTexts(p *Page, includeNamed bool) map[onehtml.Node]bool {
	owners := map[onehtml.Node]bool{}
	named := map[onehtml.Node]bool{}
	inNamed := make([]bool, p.Doc.Len()+1)
	if includeNamed {
		for _, n := range p.ElementList() {
			if v, ok := n.Get("aria-labelledby"); ok && p.Rendered(n) {
				for _, id := range fields(v) {
					for _, t := range p.ByID(id) {
						named[t] = true
					}
				}
			}
		}
	}
	for _, n := range p.ElementList() {
		if n.Namespace() != onehtml.HTML {
			continue
		}
		isNamed := false
		if includeNamed {
			isNamed = named[n]
			if par := n.Parent(); par.IsElement() && inNamed[par.Index()] {
				isNamed = true
			}
			if i := n.Index(); isNamed && i >= 0 && i < len(inNamed) {
				inNamed[i] = true
			}
		}
		if !p.Rendered(n) && !isNamed {
			continue
		}
		has := false
		if n.Is("img") {
			if v, _ := n.Get("alt"); trim(v) != "" {
				has = true
			}
		}
		for c := range n.Children() {
			if c.Kind() == onehtml.TextNode && !onlyUnicodeSpace(c.Data()) {
				has = true
				break
			}
		}
		if has {
			if o := langOwner(p, n); o.Valid() {
				owners[o] = true
			}
		}
	}
	return owners
}

func onlyUnicodeSpace(s string) bool {
	for _, c := range s {
		switch c {
		case ' ', '\t', '\n', '\f', '\r', 0xA0, 0x2028, 0x2029, 0x1680, 0x202F, 0x205F, 0x3000, 0xFEFF, 0x85:
		default:
			if c >= 0x2000 && c <= 0x200A {
				continue
			}
			return false
		}
	}
	return true
}

func inBody(n onehtml.Node) bool {
	for a := range n.Ancestors() {
		if a.Is("body") {
			return true
		}
	}
	return false
}

func ruleValidLang(p *Page, r *Reporter) {
	owners := langTexts(p, false)
	for _, n := range p.ElementList() {
		v, ok := n.Get("lang")
		if !ok || v == "" || n.Is("html") || n.Namespace() != onehtml.HTML || !inBody(n) || !owners[n] {
			continue
		}
		if langtag.KnownPrimary(v) {
			r.Passed(n, "The lang attribute names a known language.")
		} else {
			r.Failed(n, "The lang attribute does not start with a registered language subtag.",
				Finding{Attribute: "lang", Value: v, Message: langProblem(v)})
		}
	}
}

func ruleElementLangMatches(p *Page, r *Reporter) {
	owners := langTexts(p, true)
	for _, n := range p.ElementList() {
		v, ok := n.Get("lang")
		if !ok || n.Is("html") || n.Namespace() != onehtml.HTML || !inBody(n) || !langtag.KnownPrimary(v) || !owners[n] {
			continue
		}
		r.CantTell(n, "A person has to judge whether the text is in the declared language.")
	}
}

// viewportProps parses the content of a viewport meta element (CSS Device
// Adaptation, "parse viewport content"): properties separated by commas,
// semicolons or white space, name and value joined by "=".
func viewportProps(content string) map[string]string {
	props := map[string]string{}
	i := 0
	n := len(content)
	sep := func(c byte) bool { return isSpace(c) || c == ',' || c == ';' }
	for i < n {
		for i < n && sep(content[i]) {
			i++
		}
		s := i
		for i < n && !sep(content[i]) && content[i] != '=' {
			i++
		}
		name := lower(content[s:i])
		for i < n && isSpace(content[i]) {
			i++
		}
		val := ""
		if i < n && content[i] == '=' {
			i++
			for i < n && isSpace(content[i]) {
				i++
			}
			s = i
			for i < n && !sep(content[i]) && content[i] != '=' {
				i++
			}
			val = lower(content[s:i])
		}
		if name != "" {
			if _, dup := props[name]; !dup {
				props[name] = val
			}
		}
	}
	return props
}

// viewportNumber reads a viewport scale value: a number, or the legacy
// keywords yes (1), no (0), device-width and device-height (10).
func viewportNumber(v string) (float64, bool) {
	switch v {
	case "yes":
		return 1, true
	case "no":
		return 0, true
	case "device-width", "device-height":
		return 10, true
	}
	f, ok := parseFloat(v)
	return f, ok
}

// parseFloat reads the longest valid decimal prefix of s, as CSS Device
// Adaptation does ("1.5x" is 1.5); it fails when there is none.
func parseFloat(s string) (float64, bool) {
	i := 0
	neg := false
	if i < len(s) && (s[i] == '-' || s[i] == '+') {
		neg = s[i] == '-'
		i++
	}
	ip, fp, scale := 0.0, 0.0, 1.0
	digits := 0
	for i < len(s) && isDigit(s[i]) && digits < 300 {
		ip = ip*10 + float64(s[i]-'0')
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && isDigit(s[i]) {
			if scale > 1e-18 {
				scale /= 10
				fp += float64(s[i]-'0') * scale
			}
			i++
			digits++
		}
	}
	if digits == 0 {
		return 0, false
	}
	v := ip + fp
	if neg {
		v = -v
	}
	return v, true
}

func viewportMetas(p *Page) []onehtml.Node {
	var out []onehtml.Node
	for _, n := range p.ElementList() {
		if n.Is("meta") && eqFold(trim(attrOr(n, "name")), "viewport") && n.Has("content") {
			out = append(out, n)
		}
	}
	return out
}

func attrOr(n onehtml.Node, name string) string { v, _ := n.Get(name); return v }

func ruleMetaViewport(p *Page, r *Reporter) {
	for _, n := range viewportMetas(p) {
		props := viewportProps(attrOr(n, "content"))
		us, hasUS := props["user-scalable"]
		ms, hasMS := props["maximum-scale"]
		if !hasUS && !hasMS {
			// axe judges every viewport element; the ACT rule only those that
			// restrict scaling, so this pass is labelled apart.
			r.Passed(n, "The viewport meta element sets no scaling restriction.").InAspect("axe")
			continue
		}
		failed := false
		var fs []Finding
		if hasUS {
			if v, ok := viewportNumber(us); ok && v > -1 && v < 1 || us == "no" || us == "none" {
				failed = true
				fs = append(fs, Finding{Attribute: "user-scalable", Value: us, Message: "zooming is disabled"})
			}
		}
		if hasMS {
			if v, ok := viewportNumber(ms); !ok {
				// An unreadable maximum-scale is ignored by browsers.
			} else if v >= 0 && v < 2 {
				failed = true
				fs = append(fs, Finding{Attribute: "maximum-scale", Value: ms, Message: "the page cannot zoom to 200 percent"})
			}
		}
		if failed {
			r.Failed(n, "The viewport meta element restricts zooming.", fs...)
		} else {
			r.Passed(n, "The viewport meta element allows zooming.")
		}
	}
}

func ruleMetaViewportLarge(p *Page, r *Reporter) {
	for _, n := range viewportMetas(p) {
		props := viewportProps(attrOr(n, "content"))
		ms, ok := props["maximum-scale"]
		if !ok {
			r.Passed(n, "The viewport meta element sets no maximum scale.")
			continue
		}
		// Below 2 the meta-viewport rule already fails the page.
		if v, ok := viewportNumber(ms); ok && v >= 2 && v < 5 {
			r.Failed(n, "The page cannot zoom to 500 percent.", Finding{Attribute: "maximum-scale", Value: ms})
		} else {
			r.Passed(n, "The page can zoom to 500 percent.")
		}
	}
}

// refreshTime parses the content of a refresh meta element as the HTML
// standard's "shared declarative refresh steps" do and returns the delay and
// whether the content is a valid refresh. Only digits make a time: a sign,
// a leading separator or any other leading character makes the refresh invalid.
func refreshTime(content string) (float64, bool) {
	i := 0
	for i < len(content) && isSpace(content[i]) {
		i++
	}
	s := i
	for i < len(content) && isDigit(content[i]) {
		i++
	}
	if i == s {
		return 0, false
	}
	t := 0.0
	for _, c := range []byte(content[s:i]) {
		if t < 1e12 {
			t = t*10 + float64(c-'0')
		}
	}
	if i < len(content) && content[i] == '.' {
		j := i + 1
		for j < len(content) && isDigit(content[j]) {
			j++
		}
		i = j
	}
	if i >= len(content) {
		return t, true
	}
	switch c := content[i]; {
	case c == ';' || c == ',' || isSpace(c):
		return t, true
	}
	return 0, false
}

func firstRefresh(p *Page) (onehtml.Node, float64) {
	for _, n := range p.ElementList() {
		if n.Is("meta") && eqFold(trim(attrOr(n, "http-equiv")), "refresh") {
			if c, ok := n.Get("content"); ok {
				if t, ok := refreshTime(c); ok {
					return n, t
				}
			}
		}
	}
	return onehtml.Node{}, 0
}

func ruleMetaRefresh(p *Page, r *Reporter) {
	n, t := firstRefresh(p)
	if !n.Valid() {
		return
	}
	if t == 0 || t > 72000 {
		r.Passed(n, "The refresh is immediate or delayed by more than 20 hours.")
		return
	}
	r.Failed(n, "The page refreshes or redirects after a delay.", Finding{Attribute: "content", Value: attrOr(n, "content")})
}

func ruleMetaRefreshNoExc(p *Page, r *Reporter) {
	n, t := firstRefresh(p)
	if !n.Valid() {
		return
	}
	if t == 0 {
		r.Passed(n, "The refresh is immediate.")
		return
	}
	r.Failed(n, "The page refreshes or redirects after a delay.", Finding{Attribute: "content", Value: attrOr(n, "content")})
}

func idGroups(p *Page) map[string][]onehtml.Node {
	g := map[string][]onehtml.Node{}
	for _, n := range p.ElementList() {
		if v, ok := n.Get("id"); ok && v != "" {
			g[v] = append(g[v], n)
		}
	}
	return g
}

func ruleDuplicateID(p *Page, r *Reporter) {
	g := idGroups(p)
	for _, n := range p.ElementList() {
		v, _ := n.Get("id")
		if v == "" {
			continue
		}
		if len(g[v]) > 1 {
			r.Failed(n, "The id is used by more than one element.", Finding{Attribute: "id", Value: v})
		} else {
			r.Passed(n, "The id is unique.")
		}
	}
}

func ruleDuplicateIDActive(p *Page, r *Reporter) {
	g := idGroups(p)
	for _, n := range p.ElementList() {
		v, _ := n.Get("id")
		if v == "" || !p.Focusable(n) {
			continue
		}
		if len(g[v]) > 1 {
			r.Failed(n, "The id of a focusable element is used by more than one element.", Finding{Attribute: "id", Value: v})
		} else {
			r.Passed(n, "The id is unique.")
		}
	}
}

// referencedIDs collects every id some ARIA attribute, label or headers
// attribute names.
func referencedIDs(p *Page) map[string]bool {
	refs := map[string]bool{}
	for _, n := range p.ElementList() {
		for a := range n.Attrs() {
			name := a.Name()
			if d, ok := attrDefs[name]; ok && (d.kind == kID || d.kind == kIDs) {
				for _, id := range fields(a.Value()) {
					refs[id] = true
				}
			} else if name == "for" && n.Is("label") {
				if v := trim(a.Value()); v != "" {
					refs[v] = true
				}
			} else if name == "headers" {
				for _, id := range fields(a.Value()) {
					refs[id] = true
				}
			}
		}
	}
	return refs
}

func ruleDuplicateIDAria(p *Page, r *Reporter) {
	g := idGroups(p)
	refs := referencedIDs(p)
	for _, n := range p.ElementList() {
		v, _ := n.Get("id")
		if v == "" || !refs[v] {
			continue
		}
		if len(g[v]) > 1 {
			r.Failed(n, "The id is referenced by ARIA but used by more than one element.", Finding{Attribute: "id", Value: v})
		} else {
			r.Passed(n, "The referenced id is unique.")
		}
	}
}

func ruleDuplicateAttr(p *Page, r *Reporter) {
	// Find the element whose start tag holds each error's offset by binary
	// search over the start tags in source order.
	type tag struct {
		start, end int
		n          onehtml.Node
	}
	var tags []tag
	for _, n := range p.ElementList() {
		if sp := n.StartTagSpan(); sp.Valid() {
			tags = append(tags, tag{sp.Start, sp.End, n})
		}
	}
	sort.SliceStable(tags, func(i, j int) bool { return tags[i].start < tags[j].start })
	bad := map[onehtml.Node]bool{}
	for _, e := range p.Doc.Errors() {
		if e.Code != "duplicate-attribute" {
			continue
		}
		i := sort.Search(len(tags), func(i int) bool { return tags[i].start > e.Offset }) - 1
		if i >= 0 && e.Offset <= tags[i].end {
			bad[tags[i].n] = true
		}
	}
	for _, n := range p.ElementList() {
		if bad[n] {
			r.Failed(n, "The start tag repeats an attribute.")
		} else {
			r.Passed(n, "No attribute is repeated.")
		}
	}
}

func ruleTabindex(p *Page, r *Reporter) {
	// Setting a positive tabindex to 0 moves the element from the front of the
	// focus order to its place in document order. That is a judgement-free fix
	// only when the order stays the same for the whole page; otherwise the
	// author has to decide.
	safe := tabindexZeroKeepsOrder(p)
	for _, n := range p.ElementList() {
		if t, ok := tabIndex(n); ok {
			if t > 0 {
				res := r.Failed(n, "The element has a tabindex above zero.", Finding{Attribute: "tabindex", Value: attrOr(n, "tabindex")})
				if safe {
					res.Suggest("Set tabindex to 0.", onehtml.SetAttribute(n, "tabindex", "0"))
				}
			} else {
				r.Passed(n, "The tabindex is not above zero.")
			}
		}
	}
}

// tabindexZeroKeepsOrder reports whether the sequential focus order is the
// same as document order once every positive tabindex is 0: the elements with
// a positive tabindex must already come first in document order, in
// ascending tabindex order (HTML "sequential focus navigation order").
func tabindexZeroKeepsOrder(p *Page) bool {
	last := 0
	seenZero := false
	for _, n := range p.ElementList() {
		if !p.TabStop(n) {
			continue
		}
		t, _ := tabIndex(n)
		if t > 0 {
			if seenZero || t < last {
				return false
			}
			last = t
		} else {
			seenZero = true
		}
	}
	return true
}

func obsolete(p *Page, r *Reporter, name string) {
	for _, n := range p.ElementList() {
		if n.Is(name) {
			r.Failed(n, "The "+name+" element is obsolete and cannot be paused.")
		}
	}
}
