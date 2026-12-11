package style

import (
	"math"
	"strconv"

	"recursiveai.org/go/onehtml/internal/css"
)

// A small matcher for CSS value definition syntax (CSS Values 4 section 2),
// used for the properties whose grammar is a handful of keywords and basic
// types. A definition is written as in the specifications:
//
//	none | <dashed-ident>#
//	[ x | y | z | <number>{3} ] && <angle>
//	inset( <length-percentage>{1,4} )
//
// It supports juxtaposition, "|", "||", "&&", brackets, the multipliers ?, *,
// +, #, {n} and {n,m}, literal "," and "/", functional notation, keywords and
// the types listed in terminal. Matching works on sets of token positions, so
// no input makes it backtrack exponentially, and a step budget bounds the rest.

type gkind uint8

const (
	gKeyword gkind = iota
	gType
	gSeq
	gAlt
	gOr  // ||
	gAnd // &&
	gRep
	gComma
	gSlash
	gFunc
)

type gnode struct {
	kind     gkind
	word     string // keyword, type name or function name (lower case)
	lo, hi   float64
	ranged   bool
	kids     []*gnode
	min, max int  // gRep bounds; max < 0 is unbounded
	commas   bool // gRep: "#", items separated by commas
}

// gparser reads the definition text. Definitions are written in this package,
// so a malformed one is a programming error and panics at start-up.
type gparser struct {
	s string
	i int
}

func parseGrammar(def string) *gnode {
	p := &gparser{s: def}
	n := p.alt()
	p.space()
	if p.i != len(p.s) {
		panic("style: bad value definition " + strconv.Quote(def))
	}
	return n
}

func (p *gparser) space() {
	for p.i < len(p.s) && p.s[p.i] == ' ' {
		p.i++
	}
}

func (p *gparser) lit(s string) bool {
	p.space()
	if len(p.s)-p.i >= len(s) && p.s[p.i:p.i+len(s)] == s {
		p.i += len(s)
		return true
	}
	return false
}

// alt: a | b, the loosest operator.
func (p *gparser) alt() *gnode {
	kids := []*gnode{p.or()}
	for {
		p.space()
		if p.i < len(p.s) && p.s[p.i] == '|' && !(p.i+1 < len(p.s) && p.s[p.i+1] == '|') {
			p.i++
			kids = append(kids, p.or())
			continue
		}
		break
	}
	if len(kids) == 1 {
		return kids[0]
	}
	return &gnode{kind: gAlt, kids: kids}
}

func (p *gparser) or() *gnode {
	kids := []*gnode{p.and()}
	for p.lit("||") {
		kids = append(kids, p.and())
	}
	if len(kids) == 1 {
		return kids[0]
	}
	return &gnode{kind: gOr, kids: kids}
}

func (p *gparser) and() *gnode {
	kids := []*gnode{p.seq()}
	for p.lit("&&") {
		kids = append(kids, p.seq())
	}
	if len(kids) == 1 {
		return kids[0]
	}
	return &gnode{kind: gAnd, kids: kids}
}

func (p *gparser) seq() *gnode {
	var kids []*gnode
	for {
		p.space()
		if p.i >= len(p.s) || p.s[p.i] == '|' || p.s[p.i] == '&' || p.s[p.i] == ']' || p.s[p.i] == ')' {
			break
		}
		kids = append(kids, p.multiplied())
	}
	if len(kids) == 0 {
		panic("style: empty value definition term in " + strconv.Quote(p.s))
	}
	if len(kids) == 1 {
		return kids[0]
	}
	return &gnode{kind: gSeq, kids: kids}
}

func (p *gparser) multiplied() *gnode {
	n := p.term()
	for p.i < len(p.s) {
		switch c := p.s[p.i]; c {
		case '?':
			p.i++
			n = &gnode{kind: gRep, kids: []*gnode{n}, min: 0, max: 1}
		case '*':
			p.i++
			n = &gnode{kind: gRep, kids: []*gnode{n}, min: 0, max: -1}
		case '+':
			p.i++
			n = &gnode{kind: gRep, kids: []*gnode{n}, min: 1, max: -1}
		case '#':
			p.i++
			r := &gnode{kind: gRep, kids: []*gnode{n}, min: 1, max: -1, commas: true}
			if p.i < len(p.s) && p.s[p.i] == '{' {
				r.min, r.max = p.braces()
			}
			n = r
		case '{':
			r := &gnode{kind: gRep, kids: []*gnode{n}}
			r.min, r.max = p.braces()
			n = r
		default:
			return n
		}
	}
	return n
}

func (p *gparser) braces() (lo, hi int) {
	end := p.i + 1
	for end < len(p.s) && p.s[end] != '}' {
		end++
	}
	body := p.s[p.i+1 : end]
	p.i = end + 1
	comma := -1
	for i := 0; i < len(body); i++ {
		if body[i] == ',' {
			comma = i
		}
	}
	var err error
	if comma < 0 {
		lo, err = strconv.Atoi(body)
		hi = lo
	} else {
		lo, err = strconv.Atoi(body[:comma])
		if err == nil {
			hi = -1
			if body[comma+1:] != "" {
				hi, err = strconv.Atoi(body[comma+1:])
			}
		}
	}
	if err != nil {
		panic("style: bad multiplier in " + strconv.Quote(p.s))
	}
	return lo, hi
}

func isWordByte(c byte) bool {
	return c == '-' || c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func (p *gparser) term() *gnode {
	p.space()
	switch c := p.s[p.i]; {
	case c == '[':
		p.i++
		n := p.alt()
		if !p.lit("]") {
			panic("style: unclosed [ in " + strconv.Quote(p.s))
		}
		return n
	case c == ',':
		p.i++
		return &gnode{kind: gComma}
	case c == '/':
		p.i++
		return &gnode{kind: gSlash}
	case c == '<':
		end := p.i + 1
		for end < len(p.s) && p.s[end] != '>' {
			end++
		}
		body := p.s[p.i+1 : end]
		p.i = end + 1
		n := &gnode{kind: gType, word: body}
		for i := 0; i < len(body); i++ {
			if body[i] == ' ' {
				// <type [lo,hi]>
				n.word = body[:i]
				rng := body[i+2 : len(body)-1]
				comma := 0
				for rng[comma] != ',' {
					comma++
				}
				n.ranged = true
				n.lo, n.hi = math.Inf(-1), math.Inf(1)
				if rng[:comma] != "-inf" {
					n.lo, _ = strconv.ParseFloat(rng[:comma], 64)
				}
				if rng[comma+1:] != "inf" {
					n.hi, _ = strconv.ParseFloat(rng[comma+1:], 64)
				}
				break
			}
		}
		return n
	case isWordByte(c):
		start := p.i
		for p.i < len(p.s) && isWordByte(p.s[p.i]) {
			p.i++
		}
		word := p.s[start:p.i]
		if p.i < len(p.s) && p.s[p.i] == '(' {
			p.i++
			n := &gnode{kind: gFunc, word: word}
			n.kids = []*gnode{p.alt()}
			if !p.lit(")") {
				panic("style: unclosed ( in " + strconv.Quote(p.s))
			}
			return n
		}
		return &gnode{kind: gKeyword, word: word}
	}
	panic("style: bad value definition " + strconv.Quote(p.s))
}

// gmatch holds one match in progress.
type gmatch struct {
	t     *css.Tokens
	hi    int
	steps int
	s     *Style
}

// matchGrammar reports whether the tokens [lo, hi) are exactly one value of
// the definition.
func matchGrammar(g *gnode, t *css.Tokens, lo, hi int) bool {
	lo, hi = t.TrimWS(lo, hi)
	if lo >= hi {
		return false
	}
	m := &gmatch{t: t, hi: hi, steps: 5000 + 50*(hi-lo), s: validationStyle()}
	for _, e := range m.match(g, []int{lo}) {
		if m.skip(e) >= hi {
			return true
		}
	}
	return false
}

func (m *gmatch) skip(p int) int {
	for p < m.hi && m.t.Kind(p) == css.Whitespace {
		p++
	}
	return p
}

func addPos(set []int, p int) []int {
	for _, q := range set {
		if q == p {
			return set
		}
	}
	return append(set, p)
}

func (m *gmatch) match(n *gnode, in []int) []int {
	if m.steps -= 1 + len(in); m.steps < 0 || len(in) == 0 {
		return nil
	}
	switch n.kind {
	case gSeq:
		cur := in
		for _, k := range n.kids {
			if cur = m.match(k, cur); len(cur) == 0 {
				return nil
			}
		}
		return cur
	case gAlt:
		var out []int
		for _, k := range n.kids {
			for _, p := range m.match(k, in) {
				out = addPos(out, p)
			}
		}
		return out
	case gRep:
		return m.repeat(n, in)
	case gOr, gAnd:
		return m.unordered(n, in)
	}
	var out []int
	for _, p := range in {
		q := m.skip(p)
		if q >= m.hi {
			continue
		}
		if e := m.terminal(n, q); e >= 0 {
			out = addPos(out, e)
		} else if e == -2 {
			// functional notation: matched by terminalFunc into several ends
			out = m.funcEnds(n, q, out)
		}
	}
	return out
}

func (m *gmatch) repeat(n *gnode, in []int) []int {
	kid := n.kids[0]
	var out []int
	if n.min == 0 {
		for _, p := range in {
			out = addPos(out, p)
		}
	}
	frontier := in
	for k := 1; n.max < 0 || k <= n.max; k++ {
		if n.commas && k > 1 {
			var after []int
			for _, p := range frontier {
				if q := m.skip(p); q < m.hi && m.t.Kind(q) == css.Comma {
					after = addPos(after, q+1)
				}
			}
			frontier = after
		}
		next := m.match(kid, frontier)
		if len(next) == 0 {
			break
		}
		if k >= n.min {
			for _, p := range next {
				out = addPos(out, p)
			}
		}
		// A kid that matched nothing would loop for ever; positions are
		// bounded, so stop once nothing new can appear.
		if k > m.hi {
			break
		}
		frontier = next
	}
	return out
}

// unordered matches "||" (one or more of the kids, in any order, each at most
// once) and "&&" (all of them).
func (m *gmatch) unordered(n *gnode, in []int) []int {
	type state struct{ pos, mask int }
	full := 1<<len(n.kids) - 1
	var seen []state
	var work []state
	for _, p := range in {
		work = append(work, state{p, 0})
	}
	var out []int
	for len(work) > 0 {
		st := work[len(work)-1]
		work = work[:len(work)-1]
		dup := false
		for _, o := range seen {
			if o == st {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		seen = append(seen, st)
		if st.mask != 0 && (n.kind == gOr || st.mask == full) {
			out = addPos(out, st.pos)
		}
		for i, k := range n.kids {
			if st.mask&(1<<i) != 0 {
				continue
			}
			for _, e := range m.match(k, []int{st.pos}) {
				work = append(work, state{e, st.mask | 1<<i})
			}
		}
	}
	return out
}

func (m *gmatch) funcEnds(n *gnode, q int, out []int) []int {
	ilo, ihi := m.t.Inner(q)
	// A function the input ends inside of is closed there (Syntax 3 section 5.4.9).
	saved := m.hi
	m.hi = ihi
	ok := false
	for _, e := range m.match(n.kids[0], []int{ilo}) {
		if m.skip(e) >= ihi {
			ok = true
			break
		}
	}
	m.hi = saved
	if ok {
		out = addPos(out, m.t.Next(q))
	}
	return out
}

// terminal consumes one component value at q for a keyword, type or literal
// node and returns the index after it, -1 when it does not match, or -2 for
// functional notation (the caller matches the arguments).
func (m *gmatch) terminal(n *gnode, q int) int {
	t := m.t
	switch n.kind {
	case gComma:
		if t.Kind(q) == css.Comma {
			return q + 1
		}
	case gSlash:
		if t.IsDelim(q, '/') {
			return q + 1
		}
	case gKeyword:
		if t.Kind(q) == css.Ident && asciiEq(t.Value(q), n.word) {
			return q + 1
		}
	case gFunc:
		if t.Kind(q) == css.Function && asciiEq(t.Value(q), n.word) {
			return -2
		}
	case gType:
		return m.typed(n, q)
	}
	return -1
}

func (m *gmatch) inRange(n *gnode, v float64) bool {
	return !n.ranged || v >= n.lo && v <= n.hi
}

// mathKind parses the math function at q and reports what it computes to.
func (m *gmatch) mathKind(q int) (r cv, next int, ok bool) {
	if m.t.Kind(q) != css.Function || !isMathFn(m.t.Value(q)) {
		return cv{}, 0, false
	}
	mc := mathCtx{len: m.s.lenCtx()}
	r, next, ok = mc.parse(m.t, q)
	if !ok || r.kw != "" || r.none {
		return cv{}, 0, false
	}
	return r, next, true
}

func (m *gmatch) typed(n *gnode, q int) int {
	t := m.t
	k := t.Kind(q)
	switch n.word {
	case "number", "integer":
		if k == css.Number {
			if n.word == "integer" && !t.IsInteger(q) {
				return -1
			}
			if m.inRange(n, t.Number(q)) {
				return q + 1
			}
			return -1
		}
		if r, next, ok := m.mathKind(q); ok && r.kind == dkNum && !r.hasPct {
			return next
		}
	case "percentage":
		if k == css.Percentage {
			if m.inRange(n, t.Number(q)) {
				return q + 1
			}
			return -1
		}
		if r, next, ok := m.mathKind(q); ok && r.pctOnly() {
			return next
		}
	case "length", "length-percentage":
		pct := n.word == "length-percentage"
		switch k {
		case css.Dimension:
			if isLengthUnit(asciiLower(t.Unit(q))) && m.inRange(n, t.Number(q)) {
				return q + 1
			}
			return -1
		case css.Number:
			if t.Number(q) == 0 {
				return q + 1
			}
			return -1
		case css.Percentage:
			if pct && m.inRange(n, t.Number(q)) {
				return q + 1
			}
			return -1
		}
		if r, next, ok := m.mathKind(q); ok && (r.kind == dkLen || pct && r.pctOnly()) && (pct || !r.hasPct) {
			return next
		}
	case "angle":
		if k == css.Dimension {
			switch asciiLower(t.Unit(q)) {
			case "deg", "grad", "rad", "turn":
				return q + 1
			}
			return -1
		}
		if r, next, ok := m.mathKind(q); ok && r.kind == dkAng && !r.hasPct {
			return next
		}
	case "time":
		if k == css.Dimension {
			switch asciiLower(t.Unit(q)) {
			case "s", "ms":
				if m.inRange(n, t.Number(q)) {
					return q + 1
				}
			}
			return -1
		}
		if r, next, ok := m.mathKind(q); ok && r.kind == dkTime && !r.hasPct {
			return next
		}
	case "ident":
		if k == css.Ident && !isWideKeyword(t.Value(q)) {
			return q + 1
		}
	case "custom-ident":
		if k == css.Ident && !isWideKeyword(t.Value(q)) && !asciiEq(t.Value(q), "default") {
			return q + 1
		}
	case "dashed-ident":
		if v := t.Value(q); k == css.Ident && len(v) > 2 && v[0] == '-' && v[1] == '-' {
			return q + 1
		}
	case "string":
		if k == css.String {
			return q + 1
		}
	case "url":
		if k == css.URL || k == css.Function && asciiEq(t.Value(q), "url") {
			return t.Next(q)
		}
	case "color":
		if k == css.Ident && asciiEq(t.Value(q), "currentcolor") {
			return q + 1
		}
		end := t.Next(q)
		c := &cur{t: t, i: q, hi: end}
		if _, ok := m.s.colorCtx().parseColor(c); ok && c.done() {
			return end
		}
	}
	return -1
}

func isWideKeyword(s string) bool {
	switch asciiLower(s) {
	case "initial", "inherit", "unset", "revert", "revert-layer":
		return true
	}
	return false
}
