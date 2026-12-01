package accessibility

import (
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml"
)

// Generated content (CSS Generated Content 3, CSS Lists 3): the text of the
// ::before and ::after pseudo-elements, which name computation reads.

type pseudoText struct {
	text  string
	alt   bool // the text is alternative text (after "/"): it replaces the content
	block bool // the pseudo-element is not inline
	ok    bool // the pseudo-element generates a box with content
}

// pseudo returns the generated content of an element's ::before or ::after.
func (t *AXTree) pseudo(n onehtml.Node, which string) pseudoText {
	if t.styles == nil {
		return pseudoText{}
	}
	key := int32(n.Index())<<1 | int32(len(which)&1) // "before" is even, "after" odd
	if p, ok := t.pseudoCache[key]; ok {
		return p
	}
	p := t.computePseudo(n, which)
	if t.pseudoCache == nil {
		t.pseudoCache = map[int32]pseudoText{}
	}
	t.pseudoCache[key] = p
	return p
}

func (t *AXTree) computePseudo(n onehtml.Node, which string) pseudoText {
	cs := t.styles.PseudoStyle(n, which)
	if cs == nil {
		return pseudoText{}
	}
	content := trimSpace(cs.Get("content"))
	if content == "" || content == "none" || content == "normal" {
		return pseudoText{}
	}
	disp := cs.Get("display")
	if disp == "none" {
		return pseudoText{}
	}
	if strings.Contains(content, "counter") {
		t.runCounters()
		if p, ok := t.counterText[int32(n.Index())<<1|int32(len(which)&1)]; ok {
			return p
		}
	}
	text, alt := t.evalContent(n, content, nil)
	return pseudoText{text: text, alt: alt, block: disp != "inline", ok: true}
}

// contentItem is one component of a content value.
type contentItem struct {
	kind byte // 's' string, 'i' identifier, 'f' function, '/' alt separator
	s    string
	args []string
}

// parseContent splits a serialized content value into items. Strings keep
// their unescaped text; function arguments are split on top-level commas.
func parseContent(v string) []contentItem {
	var out []contentItem
	i := 0
	for i < len(v) {
		c := v[i]
		switch {
		case isSpace(c):
			i++
		case c == '"' || c == '\'':
			s, n := readString(v[i:])
			out = append(out, contentItem{kind: 's', s: s})
			i += n
		case c == '/':
			out = append(out, contentItem{kind: '/'})
			i++
		default:
			j := i
			for j < len(v) && !isSpace(v[j]) && v[j] != '(' && v[j] != '/' && v[j] != '"' {
				j++
			}
			name := asciiLower(v[i:j])
			if j < len(v) && v[j] == '(' {
				depth := 1
				k := j + 1
				var args []string
				start := k
				for k < len(v) && depth > 0 {
					switch v[k] {
					case '"', '\'':
						_, n := readString(v[k:])
						k += n
						continue
					case '(':
						depth++
					case ')':
						depth--
						if depth == 0 {
							args = append(args, trimSpace(v[start:k]))
						}
					case ',':
						if depth == 1 {
							args = append(args, trimSpace(v[start:k]))
							start = k + 1
						}
					}
					k++
				}
				out = append(out, contentItem{kind: 'f', s: name, args: args})
				i = k
			} else {
				if j == i {
					j = i + 1
				}
				out = append(out, contentItem{kind: 'i', s: name})
				i = j
			}
		}
		if len(out) > 256 {
			break
		}
	}
	return out
}

// readString reads a CSS string token at the start of s and returns its value
// and the bytes it spans.
func readString(s string) (string, int) {
	q := s[0]
	var b strings.Builder
	i := 1
	for i < len(s) {
		c := s[i]
		switch {
		case c == q:
			return b.String(), i + 1
		case c == '\\' && i+1 < len(s):
			i++
			if h := hexLen(s[i:]); h > 0 {
				r, _ := strconv.ParseUint(s[i:i+h], 16, 32)
				i += h
				if i < len(s) && isSpace(s[i]) {
					i++
				}
				if r == 0 || r > 0x10ffff || (r >= 0xd800 && r < 0xe000) {
					r = 0xfffd
				}
				b.WriteRune(rune(r))
				continue
			}
			if s[i] == '\n' {
				i++
				continue
			}
			b.WriteByte(s[i])
			i++
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String(), len(s)
}

func hexLen(s string) int {
	n := 0
	for n < len(s) && n < 6 {
		c := s[n]
		if !('0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F') {
			break
		}
		n++
	}
	return n
}

// evalContent produces the text of a content value. counter evaluates
// counter() and counters(); nil means the counter pass supplies it later.
func (t *AXTree) evalContent(n onehtml.Node, v string, counter func(name, sep string, style string, all bool) string) (string, bool) {
	items := parseContent(v)
	var b strings.Builder
	var alt strings.Builder
	hasAlt := false
	target := &b
	quotes := 0
	for _, it := range items {
		switch it.kind {
		case '/':
			hasAlt = true
			target = &alt
		case 's':
			target.WriteString(it.s)
		case 'i':
			switch it.s {
			case "open-quote":
				target.WriteString("\u201c")
				quotes++
			case "close-quote":
				target.WriteString("\u201d")
			}
		case 'f':
			switch it.s {
			case "attr":
				if len(it.args) > 0 {
					name := strings.Fields(it.args[0])
					if len(name) > 0 {
						if val, ok := n.Get(name[0]); ok {
							target.WriteString(val)
						} else if len(it.args) > 1 {
							fb, _ := readStringArg(it.args[1])
							target.WriteString(fb)
						}
					}
				}
			case "counter", "counters":
				if counter != nil && len(it.args) > 0 {
					name := it.args[0]
					sep, style := "", "decimal"
					if it.s == "counters" {
						if len(it.args) > 1 {
							sep, _ = readStringArg(it.args[1])
						}
						if len(it.args) > 2 {
							style = it.args[2]
						}
					} else if len(it.args) > 1 {
						style = it.args[1]
					}
					target.WriteString(counter(name, sep, style, it.s == "counters"))
				}
			}
		}
	}
	if hasAlt {
		return alt.String(), true
	}
	return b.String(), false
}

func readStringArg(s string) (string, bool) {
	s = trimSpace(s)
	if s != "" && (s[0] == '"' || s[0] == '\'') {
		v, _ := readString(s)
		return v, true
	}
	return s, false
}

// --- counters ---

type counterInst struct {
	name  string
	value int
	scope int32 // the parent element whose children see the counter
}

// runCounters walks the document once in tree order and evaluates every
// pseudo-element content that uses counters (CSS Lists 3, section 4).
func (t *AXTree) runCounters() {
	if t.counterText != nil {
		return
	}
	t.counterText = map[int32]pseudoText{}
	var stack []counterInst
	byName := func(name string) int {
		for i := len(stack) - 1; i >= 0; i-- {
			if stack[i].name == name {
				return i
			}
		}
		return -1
	}
	reset := func(name string, v int, parent int32) {
		// A counter the previous sibling made is replaced; otherwise nest.
		if i := byName(name); i >= 0 && stack[i].scope == parent {
			stack[i].value = v
			return
		}
		stack = append(stack, counterInst{name, v, parent})
	}
	apply := func(cs *onehtml.ComputedStyle, parent int32, el onehtml.Node, isListItem bool) {
		if cs == nil {
			return
		}
		for _, p := range counterPairs(cs.Get("counter-reset"), 0) {
			reset(p.name, p.v, parent)
		}
		incs := counterPairs(cs.Get("counter-increment"), 1)
		sawList := false
		for _, p := range incs {
			if p.name == "list-item" {
				sawList = true
			}
			i := byName(p.name)
			if i < 0 {
				reset(p.name, 0, parent)
				i = len(stack) - 1
			}
			stack[i].value += p.v
		}
		if isListItem && !sawList {
			i := byName("list-item")
			if i < 0 {
				reset("list-item", 0, parent)
				i = len(stack) - 1
			}
			stack[i].value++
			if v, ok := el.Get("value"); ok && el.Is("li") {
				if k, ok := parseInt(v); ok {
					stack[i].value = k
				}
			}
		}
		for _, p := range counterPairs(cs.Get("counter-set"), 0) {
			i := byName(p.name)
			if i < 0 {
				reset(p.name, 0, parent)
				i = len(stack) - 1
			}
			stack[i].value = p.v
		}
	}
	eval := func(el onehtml.Node, which string) {
		cs := t.styles.PseudoStyle(el, which)
		if cs == nil {
			return
		}
		content := trimSpace(cs.Get("content"))
		disp := cs.Get("display")
		if content == "" || content == "none" || content == "normal" || disp == "none" {
			return
		}
		apply(cs, int32(el.Index()), el, false)
		text, alt := t.evalContent(el, content, func(name, sep, style string, all bool) string {
			if !all {
				i := byName(name)
				v := 0
				if i >= 0 {
					v = stack[i].value
				}
				return counterStyle(v, style)
			}
			var parts []string
			for _, c := range stack {
				if c.name == name {
					parts = append(parts, counterStyle(c.value, style))
				}
			}
			if len(parts) == 0 {
				parts = []string{counterStyle(0, style)}
			}
			return strings.Join(parts, sep)
		})
		t.counterText[int32(el.Index())<<1|int32(len(which)&1)] = pseudoText{text: text, alt: alt, block: disp != "inline", ok: true}
	}
	type frame struct {
		mark int
	}
	var open []frame
	enter := func(el onehtml.Node) bool {
		parent := int32(-1)
		if p := el.Parent(); p.IsElement() {
			parent = int32(p.Index())
		}
		cs := t.cstyle(el)
		if cs != nil && cs.Get("display") == "none" {
			return false
		}
		apply(cs, parent, el, cs != nil && cs.Get("display") == "list-item")
		if el.Is("ol") && el.Has("start") {
			if k, ok := parseInt(attrOr(el, "start")); ok {
				reset("list-item", k-1, parent)
			}
		}
		open = append(open, frame{mark: len(stack)})
		eval(el, "before")
		return true
	}
	leave := func(el onehtml.Node) {
		eval(el, "after")
		f := open[len(open)-1]
		open = open[:len(open)-1]
		// Counters made for this element's children end with it.
		stack = stack[:min(len(stack), f.mark)]
	}
	root := t.doc.Root()
	cur := root.FirstChild()
	for cur.Valid() {
		entered := cur.IsElement() && enter(cur)
		if entered && cur.FirstChild().Valid() {
			cur = cur.FirstChild()
			continue
		}
		for cur.Valid() {
			if entered {
				leave(cur)
			}
			if nx := cur.NextSibling(); nx.Valid() {
				cur = nx
				break
			}
			cur = cur.Parent()
			if !cur.IsElement() {
				cur = onehtml.Node{}
				break
			}
			entered = true
		}
	}
}

type counterPair struct {
	name string
	v    int
}

// counterPairs reads "name [integer]" pairs of counter-reset and friends.
func counterPairs(v string, def int) []counterPair {
	f := strings.Fields(v)
	if len(f) == 0 || f[0] == "none" {
		return nil
	}
	var out []counterPair
	for i := 0; i < len(f); i++ {
		p := counterPair{name: f[i], v: def}
		if i+1 < len(f) {
			if k, err := strconv.Atoi(f[i+1]); err == nil {
				p.v = k
				i++
			}
		}
		out = append(out, p)
		if len(out) > 64 {
			break
		}
	}
	return out
}

// counterStyle formats a counter value in the named counter style (CSS
// Counter Styles 3) for the styles the specification calls predefined and
// commonly used.
func counterStyle(v int, style string) string {
	switch asciiLower(style) {
	case "none":
		return ""
	case "disc":
		return "\u2022"
	case "circle":
		return "\u25e6"
	case "square":
		return "\u25aa"
	case "decimal-leading-zero":
		if v >= 0 && v < 10 {
			return "0" + strconv.Itoa(v)
		}
	case "lower-alpha", "lower-latin":
		return alpha(v, 'a')
	case "upper-alpha", "upper-latin":
		return alpha(v, 'A')
	case "lower-roman":
		return strings.ToLower(roman(v))
	case "upper-roman":
		return roman(v)
	}
	return strconv.Itoa(v)
}

func alpha(v int, base byte) string {
	if v < 1 {
		return strconv.Itoa(v)
	}
	var b []byte
	for v > 0 {
		v--
		b = append([]byte{base + byte(v%26)}, b...)
		v /= 26
	}
	return string(b)
}

func roman(v int) string {
	if v < 1 || v > 3999 {
		return strconv.Itoa(v)
	}
	vals := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	var b strings.Builder
	for i, x := range vals {
		for v >= x {
			b.WriteString(syms[i])
			v -= x
		}
	}
	return b.String()
}
