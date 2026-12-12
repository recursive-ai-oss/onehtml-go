package accessibility

import (
	"iter"
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml"
)

// ReadingKind says what a [ReadingItem] is.
type ReadingKind uint8

// The kinds of reading step.
const (
	// ReadingText is a run of text.
	ReadingText ReadingKind = iota
	// ReadingElement is an announced element that has no contents of its own
	// to walk: a link, a button, a heading.
	ReadingElement
	// ReadingStart opens a container (a list, a table, a landmark).
	ReadingStart
	// ReadingEnd closes it.
	ReadingEnd
)

// ReadingItem is one step of the reading view.
type ReadingItem struct {
	Kind ReadingKind
	// Text is the wording, never empty.
	Text string
	// Depth is the number of containers open around the step.
	Depth int
	// Lang is the value of the nearest lang attribute on the step's node or an
	// ancestor, trimmed; HasLang is false when none is declared or the nearest
	// is empty.
	Lang    string
	HasLang bool
	// Node is the tree node the step is about (the first one of a text run).
	Node Node
}

// ReadingView is the page as one linear sequence of spoken-style steps, in
// generic English: what a person using a screen reader walks through. It is an
// approximation, not what any screen reader says; the wording is fixed so that
// every run gives the same steps. A ReadingView is immutable and safe for
// concurrent use; the zero ReadingView and a nil *ReadingView have no steps.
type ReadingView struct {
	items []ReadingItem
}

// Items iterates the steps in reading order.
func (r *ReadingView) Items() iter.Seq[ReadingItem] {
	return func(yield func(ReadingItem) bool) {
		if r == nil {
			return
		}
		for _, it := range r.items {
			if !yield(it) {
				return
			}
		}
	}
}

// Len returns the number of steps.
func (r *ReadingView) Len() int {
	if r == nil {
		return 0
	}
	return len(r.items)
}

// String prints one step per line: two spaces of indent per depth, then "T ",
// "E ", "> " or "< " for text, element, start and end, then the wording, then
// "  [lang]" when the language is known. Lines are separated by newlines, with
// none at the end.
func (r *ReadingView) String() string {
	if r == nil {
		return ""
	}
	var b strings.Builder
	for i, it := range r.items {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(strings.Repeat("  ", it.Depth))
		switch it.Kind {
		case ReadingText:
			b.WriteString("T ")
		case ReadingElement:
			b.WriteString("E ")
		case ReadingStart:
			b.WriteString("> ")
		default:
			b.WriteString("< ")
		}
		b.WriteString(it.Text)
		if it.HasLang {
			b.WriteString("  [" + it.Lang + "]")
		}
	}
	return b.String()
}

// Text renders the wording of the steps for reading aloud or printing: one
// step per line, indented two spaces per depth, each line ended by a
// newline. Unlike [ReadingView.String] it has no kind marks and no language.
// The zero ReadingView gives the empty string.
func (r *ReadingView) Text() string {
	if r == nil {
		return ""
	}
	var b strings.Builder
	for _, it := range r.items {
		for i := 0; i < it.Depth; i++ {
			b.WriteString("  ")
		}
		b.WriteString(it.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

// ReadingView builds the reading view of the tree. Hidden and aria-hidden
// content is not read; ignored nodes produce no step, but their children are
// visited.
func (t *AXTree) ReadingView() *ReadingView {
	if !t.ok() {
		return &ReadingView{}
	}
	t.fillAll()
	b := &rvBuilder{t: t}
	b.prepare()
	b.walk()
	return &ReadingView{items: b.items}
}

type rvBuilder struct {
	t     *AXTree
	items []ReadingItem
	depth int

	run     strings.Builder
	runLang string
	runHas  bool
	runNode Node
	runSet  bool // a run with non-blank text started

	announced []bool
	below     []bool // an announced node exists below
	listCount map[int32]int
	tables    map[int32]*rvTable
	ends      []int32 // subtreeEnd
	headScan  int
}

var phraseRoles = map[string]string{
	"link": "link", "heading": "heading", "button": "button", "checkbox": "checkbox", "radio": "radio button", "switch": "switch",
	"textbox": "text field", "searchbox": "search field", "combobox": "combo box", "option": "option",
	"slider": "slider", "spinbutton": "spin button", "progressbar": "progress bar", "meter": "meter",
	"scrollbar": "scroll bar", "img": "image", "image": "image", "menuitem": "menu item",
	"menuitemcheckbox": "checkbox menu item", "menuitemradio": "radio menu item", "tab": "tab",
	"tabpanel": "tab panel", "treeitem": "tree item", "separator": "separator", "math": "math",
	"tooltip": "tooltip", "alert": "alert", "status": "status", "log": "log", "marquee": "marquee",
	"timer": "timer", "note": "note", "blockquote": "block quote", "term": "term", "definition": "definition",
	"code": "code", "application": "application", "document": "document", "insertion": "inserted text",
	"deletion": "deleted text",
}

var containerRoles = map[string]string{
	"list": "list", "table": "table", "grid": "grid", "treegrid": "tree grid",
	"banner": "banner", "complementary": "complementary", "contentinfo": "content info", "main": "main",
	"navigation": "navigation", "search": "search", "region": "region", "form": "form",
	"dialog": "dialog", "alertdialog": "alert dialog", "group": "group", "radiogroup": "radio group",
	"toolbar": "toolbar", "menu": "menu", "menubar": "menu bar", "listbox": "list box", "tablist": "tab list",
	"tree": "tree", "figure": "figure", "article": "article",
}

var landmarkPhrases = map[string]bool{"banner": true, "complementary": true, "contentinfo": true, "main": true, "navigation": true, "search": true}

// isAnnounced says whether a node produces a step of its own.
func (b *rvBuilder) isAnnounced(id int32) bool {
	ax := &b.t.nodes[id]
	if ax.kind != kElement || ax.ignored {
		return false
	}
	switch ax.role {
	case "listitem", "cell", "gridcell", "columnheader", "rowheader":
		return true
	}
	if _, ok := phraseRoles[ax.role]; ok {
		return true
	}
	_, ok := containerRoles[ax.role]
	return ok
}

func (b *rvBuilder) prepare() {
	t := b.t
	n := len(t.nodes)
	b.announced = make([]bool, n)
	b.below = make([]bool, n)
	for i := 0; i < n; i++ {
		b.announced[i] = b.isAnnounced(int32(i))
	}
	for i := n - 1; i > 0; i-- {
		if p := t.nodes[i].parent; p >= 0 && (b.announced[i] || b.below[i]) {
			b.below[p] = true
		}
	}
	b.listCount = map[int32]int{}
	for i := 1; i < n; i++ {
		ax := &t.nodes[i]
		if ax.kind == kElement && !ax.ignored && ax.role == "listitem" {
			for p := ax.parent; p > 0; p = t.nodes[p].parent {
				if t.nodes[p].kind == kElement && !t.nodes[p].ignored && t.nodes[p].role == "list" {
					b.listCount[p]++
					break
				}
			}
		}
	}
	b.tables = map[int32]*rvTable{}
}

func (b *rvBuilder) langOf(id int32) (string, bool) {
	t := b.t
	d := t.nodes[id].dom
	if d < 0 {
		return "", false
	}
	return t.langOfDOM(t.doc.NodeAt(int(d)))
}

func (b *rvBuilder) emit(kind ReadingKind, text string, id int32) {
	lang, has := b.langOf(id)
	b.items = append(b.items, ReadingItem{Kind: kind, Text: text, Depth: b.depth, Lang: lang, HasLang: has, Node: Node{b.t, id}})
}

func (b *rvBuilder) flush() {
	s := collapse(b.run.String())
	if s != "" {
		b.emit(ReadingText, s, int32(b.runNode.id))
		// The run's language is that of its first text node.
		last := &b.items[len(b.items)-1]
		last.Lang, last.HasLang = b.runLang, b.runHas
	}
	b.run.Reset()
	b.runSet = false
}

func (b *rvBuilder) addText(id int32, s string) {
	if trimSpace(s) == "" {
		if b.runSet {
			b.run.WriteByte(' ')
		}
		return
	}
	lang, has := b.langOf(id)
	if b.runSet && (lang != b.runLang || has != b.runHas) {
		b.flush()
	}
	if !b.runSet {
		b.runSet = true
		b.runLang, b.runHas = lang, has
		b.runNode = Node{b.t, id}
	}
	b.run.WriteString(s)
}

type rvFrame struct {
	id      int32
	i       int
	started bool
	descend bool
	end     func()
}

func (b *rvBuilder) walk() {
	t := b.t
	stack := []rvFrame{{id: 0}}
	for len(stack) > 0 {
		f := &stack[len(stack)-1]
		if !f.started {
			f.started = true
			f.descend = b.enter(f)
		}
		kids := t.nodes[f.id].kids
		if f.descend && f.i < len(kids) {
			c := kids[f.i]
			f.i++
			stack = append(stack, rvFrame{id: c})
			continue
		}
		if f.end != nil {
			f.end()
		}
		stack = stack[:len(stack)-1]
	}
	b.flush()
}

// skipsText: the contents of a native label, legend, caption or figcaption are
// the name of the control or container, which its own step already says.
func (b *rvBuilder) skipsText(id int32) bool {
	d := b.t.nodes[id].dom
	if d < 0 {
		return false
	}
	n := b.t.doc.NodeAt(int(d))
	switch {
	case n.Is("legend"), n.Is("caption"), n.Is("figcaption"):
		return true
	case n.Is("label"):
		return b.t.labelsAny(n)
	}
	return false
}

// labelsAny reports whether the label labels some control. The set of labels
// in use is built once; scanning the whole label map per label would be
// quadratic.
func (t *AXTree) labelsAny(label interface{ Index() int }) bool {
	t.labelsOf(-1) // builds the map
	if t.labelUsed == nil {
		t.labelUsed = map[int32]bool{}
		for _, labels := range t.labelMap {
			for _, l := range labels {
				t.labelUsed[l] = true
			}
		}
	}
	return t.labelUsed[int32(label.Index())]
}

func (b *rvBuilder) blockLevel(id int32) bool {
	d := b.t.nodes[id].dom
	if d < 0 {
		return false
	}
	return b.t.isBlockForName(b.t.doc.NodeAt(int(d)))
}

func (b *rvBuilder) enter(f *rvFrame) bool {
	t := b.t
	id := f.id
	ax := &t.nodes[id]
	b.gapBefore(ax)
	switch ax.kind {
	case kDocument:
		return true
	case kGenerated:
		return false
	case kText:
		if ax.ignored {
			if len(ax.reasons) == 1 && ax.reasons[0] == "uninteresting" {
				b.addText(id, " ")
			}
			return false
		}
		b.addText(id, ax.name)
		return false
	}
	if ax.ignored {
		for _, r := range ax.reasons {
			switch r {
			case "ariaHiddenElement", "ariaHiddenSubtree", "inertElement", "inertSubtree", "notRendered":
				return false
			}
		}
		if b.blockLevel(id) {
			b.flush()
			f.end = b.flush
		}
		return true
	}
	if b.skipsText(id) {
		b.flush()
		return false
	}
	if !b.announced[id] {
		if b.blockLevel(id) || ax.chrome == "LineBreak" {
			b.flush()
			f.end = b.flush
		}
		return true
	}
	b.flush()
	role := ax.role
	if role == "listitem" {
		return b.enterListItem(f)
	}
	switch role {
	case "cell", "gridcell", "columnheader", "rowheader":
		return b.enterCell(f)
	}
	if phrase, ok := containerRoles[role]; ok {
		return b.enterContainer(f, phrase)
	}
	return b.enterElement(f)
}

func (b *rvBuilder) phrase(id int32, fallback string) string {
	n := b.t.nodes[id]
	if n.dom >= 0 {
		dn := b.t.doc.NodeAt(int(n.dom))
		if rd := trimSpace(attrOr(dn, "aria-roledescription")); rd != "" {
			return rd
		}
	}
	return fallback
}

// states lists the states that apply to the role, in the fixed order.
func (b *rvBuilder) states(id int32) []string {
	t := b.t
	ax := &t.nodes[id]
	var out []string
	n := Node{t, id}
	if p, ok := n.Property("checked"); ok {
		switch ax.role {
		case "checkbox", "radio", "switch", "menuitemcheckbox", "menuitemradio":
			switch p.Str {
			case "true":
				out = append(out, "checked")
			case "mixed":
				out = append(out, "partially checked")
			default:
				out = append(out, "not checked")
			}
		}
	}
	if p, ok := n.Property("pressed"); ok {
		switch p.Str {
		case "true":
			out = append(out, "pressed")
		case "mixed":
			out = append(out, "partially pressed")
		default:
			out = append(out, "not pressed")
		}
	}
	if p, ok := n.Property("expanded"); ok {
		if p.Bool {
			out = append(out, "expanded")
		} else {
			out = append(out, "collapsed")
		}
	}
	if p, ok := n.Property("selected"); ok && p.Bool {
		out = append(out, "selected")
	}
	if ax.dom >= 0 {
		dn := t.doc.NodeAt(int(ax.dom))
		if v, ok := dn.Get("aria-current"); ok {
			switch s := asciiLower(trimSpace(v)); s {
			case "", "false":
			case "page", "step", "location", "date", "time":
				out = append(out, "current "+s)
			default:
				out = append(out, "current")
			}
		}
	}
	if p, ok := n.Property("required"); ok && p.Bool {
		out = append(out, "required")
	}
	if p, ok := n.Property("invalid"); ok && p.Str != "false" && p.Str != "" {
		out = append(out, "invalid entry")
	}
	if p, ok := n.Property("disabled"); ok && p.Bool {
		out = append(out, "unavailable")
	}
	if p, ok := n.Property("readonly"); ok && p.Bool {
		out = append(out, "read only")
	}
	if _, ok := n.Property("hasPopup"); ok && (ax.role != "combobox" || ax.dom >= 0 && b.t.doc.NodeAt(int(ax.dom)).Is("select")) {
		out = append(out, "has popup")
	}
	switch ax.role {
	case "option", "tab", "radio", "menuitem", "menuitemcheckbox", "menuitemradio", "treeitem":
		if pos, size, ok := n.Position(); ok {
			out = append(out, strconv.Itoa(pos)+" of "+strconv.Itoa(size))
		}
	}
	return out
}

func joinStep(phrase string, states []string, name string) string {
	s := phrase
	for _, st := range states {
		s += ", " + st
	}
	if name != "" {
		s += ": " + name
	}
	return s
}

func (b *rvBuilder) valueText(id int32) string {
	t := b.t
	ax := &t.nodes[id]
	switch ax.role {
	case "textbox", "searchbox", "combobox", "slider", "spinbutton", "progressbar", "meter":
	default:
		return ""
	}
	if ax.dom >= 0 {
		dn := t.doc.NodeAt(int(ax.dom))
		if v := trimSpace(attrOr(dn, "aria-valuetext")); v != "" {
			return v
		}
	}
	if ax.hasVal && ax.value != "" {
		return ax.value
	}
	if ax.dom >= 0 {
		dn := t.doc.NodeAt(int(ax.dom))
		return trimSpace(attrOr(dn, "aria-valuenow"))
	}
	return ""
}

// usesName decides whether the step says the name (see the reading view
// rules: contents are named only for a leaf).
func (b *rvBuilder) usesName(id int32, leaf bool) bool {
	ax := &b.t.nodes[id]
	if ax.name == "" {
		return false
	}
	if roleNameFrom(ax.role) == nameContents && ax.nameSrc.fromContents && !leaf {
		return false
	}
	return true
}

func (b *rvBuilder) enterElement(f *rvFrame) bool {
	id := f.id
	ax := &b.t.nodes[id]
	role := ax.role
	phrase := phraseRoles[role]
	switch role {
	case "textbox":
		if p, ok := (Node{b.t, id}).Property("multiline"); ok && p.Bool {
			phrase = "text area"
		}
	case "heading":
	}
	phrase = b.phrase(id, phrase)
	if role == "heading" {
		phrase = "heading"
		if p, ok := (Node{b.t, id}).Property("level"); ok {
			phrase += " level " + fmtFloat(p.Num)
		}
		phrase = b.phrase(id, phrase)
	}
	leaf := !b.below[id]
	consumed := childrenPresentational[role] || role == "combobox" || (roleNameFrom(role) == nameContents && leaf)
	name := ""
	if b.usesName(id, leaf || childrenPresentational[role]) {
		name = ax.name
	}
	text := joinStep(phrase, b.states(id), name)
	if v := b.valueText(id); v != "" {
		text += ", value " + v
	}
	b.emit(ReadingElement, text, id)
	return !consumed
}

func (b *rvBuilder) enterListItem(f *rvFrame) bool {
	id := f.id
	pos, size, ok := Node{b.t, id}.Position()
	text := "item"
	if ok {
		text += " " + strconv.Itoa(pos) + " of " + strconv.Itoa(size)
	}
	b.emit(ReadingElement, text, id)
	return true
}

func (b *rvBuilder) enterContainer(f *rvFrame, phrase string) bool {
	t := b.t
	id := f.id
	ax := &t.nodes[id]
	role := ax.role
	var start string
	switch {
	case role == "list":
		n := b.listCount[id]
		start = "list"
		if n > 0 {
			start += " with " + strconv.Itoa(n) + " items"
		}
	case role == "table" || role == "grid" || role == "treegrid":
		tb := b.table(id)
		start = phrase + " with " + strconv.Itoa(tb.rows) + " rows and " + strconv.Itoa(tb.cols) + " columns"
	case landmarkPhrases[role]:
		start = phrase + " landmark"
	default:
		start = phrase
	}
	end := "end of " + phrase
	if landmarkPhrases[role] {
		end = "end of " + phrase + " landmark"
	}
	if role == "list" {
		end = "end of list"
	}
	if role == "table" || role == "grid" || role == "treegrid" {
		end = "end of table"
	}
	start = b.phrase(id, start)
	step := start
	var states []string
	if role == "dialog" || role == "alertdialog" {
		if p, ok := (Node{t, id}).Property("modal"); ok && p.Bool {
			states = append(states, "modal")
		}
	}
	states = append(states, b.states(id)...)
	step = joinStep(step, states, ax.name)
	b.emit(ReadingStart, step, id)
	b.depth++
	endID := id
	f.end = func() {
		b.flush()
		b.depth--
		b.emit(ReadingEnd, end, endID)
	}
	return true
}

// gapBefore adds the white space the DOM has before a node although the tree
// has no node for it (between the inline children of a block): a run goes on
// across it.
func (b *rvBuilder) gapBefore(ax *axNode) {
	if ax.dom < 0 || !b.runSet {
		return
	}
	n := b.t.doc.NodeAt(int(ax.dom))
	prev := prevOf(n)
	if prev.Kind() == onehtml.TextNode && trimSpace(prev.Data()) == "" && b.t.byDOM[prev.Index()] < 0 {
		b.run.WriteByte(' ')
	}
}
