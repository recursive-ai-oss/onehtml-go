package cssdump

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"recursiveai.org/go/onehtml/internal/css"
)

// ViewOptions bound the parser for [View]. A zero field means the library's
// default; the limits are what the kit calls max_input_length (UTF-16 code
// units), max_tokens and max_nesting_depth.
type ViewOptions struct {
	MaxInputLength  int
	MaxTokens       int
	MaxNestingDepth int
}

// ErrLimit is returned by [View] when an input exceeds a limit in [ViewOptions].
var ErrLimit = errors.New("cssdump: limit exceeded")

// fixSurrogates returns s with every lone surrogate in its three-byte form
// (ED A0..BF 80..BF, which is what a test case holding a lone surrogate
// arrives as) replaced by U+FFFD, which also takes three bytes: offsets stay
// the same, and the tokenizer reads one replacement character, as it does
// for the code point the text stands for.
func fixSurrogates(s string) string {
	var b []byte
	for i := 0; i+2 < len(s); i++ {
		if s[i] == 0xED && s[i+1] >= 0xA0 && s[i+1] <= 0xBF && s[i+2]&0xC0 == 0x80 {
			if b == nil {
				b = []byte(s)
			}
			b[i], b[i+1], b[i+2] = 0xEF, 0xBF, 0xBD
			i += 2
		}
	}
	if b == nil {
		return s
	}
	return string(b)
}

// u16Offsets maps each byte offset of s to its offset in UTF-16 code units.
// A byte that is not valid UTF-8 counts as one unit.
func u16Offsets(s string) []int {
	m := make([]int, len(s)+1)
	u := 0
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		for k := 0; k < n; k++ {
			m[i+k] = u
		}
		u++
		if r >= 0x10000 {
			u++
		}
		i += n
	}
	m[len(s)] = u
	return m
}

type viewer struct {
	t *css.Tokens
	m []int // byte offset -> UTF-16 offset
}

func (v *viewer) rng(s css.Span) []any { return []any{v.m[s.Start], v.m[s.End]} }

func (v *viewer) tokRange(i int) []any {
	t := &v.t.Toks[i]
	return []any{v.m[t.Start], v.m[t.End]}
}

// tokenJSON renders token i in the token view's form.
func (v *viewer) tokenJSON(i int) map[string]any {
	t := v.t
	tok := &t.Toks[i]
	o := map[string]any{"kind": tok.Kind.String(), "range": v.tokRange(i)}
	switch tok.Kind {
	case css.Ident, css.AtKeyword, css.Function:
		o["value"] = t.Value(i)
	case css.Hash:
		o["value"] = t.Value(i)
		o["id"] = tok.Flags&css.FlagID != 0
	case css.String:
		o["value"] = t.Value(i)
		o["terminated"] = tok.Flags&css.FlagEOF == 0
	case css.URL:
		o["value"] = t.Value(i)
		o["terminated"] = tok.Flags&css.FlagEOF == 0
	case css.Delim:
		o["value"] = string(t.DelimRune(i))
	case css.Number, css.Percentage, css.Dimension:
		r := t.Repr(i)
		o["value"] = t.Number(i)
		o["number"] = r
		o["integer"] = t.IsInteger(i)
		sign := ""
		if r != "" && (r[0] == '+' || r[0] == '-') {
			sign = r[:1]
		}
		o["sign"] = sign
		if tok.Kind == css.Dimension {
			o["unit"] = t.Unit(i)
		}
	}
	return o
}

// commentRanges finds the comments: they are the only text between tokens.
func (v *viewer) commentRanges() []any {
	out := []any{}
	t := v.t
	pos := 0
	scan := func(from, to int) {
		for i := from; i+1 < to; {
			if t.Src[i] == '/' && t.Src[i+1] == '*' {
				j := i + 2
				for j+1 < to && !(t.Src[j] == '*' && t.Src[j+1] == '/') {
					j++
				}
				if j+1 < to {
					j += 2
				} else {
					j = to
				}
				out = append(out, v.rng(css.Span{Start: i, End: j}))
				i = j
				continue
			}
			i++
		}
	}
	for i := range t.Toks {
		scan(pos, int(t.Toks[i].Start))
		pos = int(t.Toks[i].End)
	}
	scan(pos, len(t.Src))
	return out
}

// valueNode renders the component value at token i as a tree.
func (v *viewer) valueNode(i int) any {
	t := v.t
	tok := &t.Toks[i]
	if !tok.Kind.Opens() {
		return map[string]any{"kind": "token", "token": v.tokenJSON(i)}
	}
	// Explicit stack: the nesting limit bounds depth, but nothing here
	// recurses on it.
	type frame struct {
		node map[string]any
		kids []any
		next int
		hi   int
	}
	open := func(i int) frame {
		tk := &t.Toks[i]
		kind, o := "block", t.Raw(i)
		if tk.Kind == css.Function {
			kind = "function"
		}
		lo, hi := t.Inner(i)
		return frame{node: map[string]any{"kind": kind, "open": o, "closed": t.Closed(i), "range": v.rng(t.Span(i))},
			kids: []any{}, next: lo, hi: hi}
	}
	stack := []frame{open(i)}
	for {
		f := &stack[len(stack)-1]
		if f.next >= f.hi {
			f.node["children"] = f.kids
			done := *f
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return done.node
			}
			p := &stack[len(stack)-1]
			p.kids = append(p.kids, done.node)
			continue
		}
		j := f.next
		f.next = t.Next(j)
		if t.Toks[j].Kind.Opens() {
			stack = append(stack, open(j))
		} else {
			f.kids = append(f.kids, v.valueNode(j))
		}
	}
}

func (v *viewer) values(lo, hi int) []any {
	out := []any{}
	for i := lo; i < hi; i = v.t.Next(i) {
		out = append(out, v.valueNode(i))
	}
	return out
}

// trimmedSpan is the source span of tokens [lo,hi) without leading and
// trailing white space.
func (v *viewer) trimmedSpan(lo, hi int) css.Span {
	lo, hi = v.t.TrimWS(lo, hi)
	return v.t.SpanOf(lo, hi)
}

func (v *viewer) nodeJSON(s *css.Sheet, n int) map[string]any {
	nd := &s.Nodes[n]
	o := map[string]any{"range": v.rng(s.NodeSpan(n))}
	t := v.t
	switch nd.Kind {
	case css.NodeDeclaration:
		o["kind"] = "declaration"
		o["name"] = s.NodeName(n)
		o["name_range"] = v.tokRange(int(nd.Name))
		o["colon_range"] = v.tokRange(int(nd.Colon))
		lo, hi := s.DeclValue(n)
		o["value_range"] = v.rng(t.SpanOf(lo, hi))
		imp := nd.Flags&css.NodeImportant != 0
		o["important"] = imp
		if imp && nd.Bang != css.None {
			b := int(nd.Bang)
			end := int(t.Toks[b].End)
			for j := b + 1; j < len(t.Toks); j++ {
				if t.Toks[j].Kind == css.Ident {
					end = int(t.Toks[j].End)
					break
				}
			}
			o["important_range"] = v.rng(css.Span{Start: int(t.Toks[b].Start), End: end})
		}
		o["custom"] = nd.Flags&css.NodeCustom != 0
		return o
	case css.NodeAtRule:
		o["kind"] = "at-rule"
		o["name"] = s.NodeName(n)
		o["name_range"] = v.tokRange(int(nd.Name))
	default:
		o["kind"] = "qualified-rule"
	}
	lo, hi := s.Prelude(n)
	o["prelude_range"] = v.rng(v.trimmedSpan(lo, hi))
	hasBlock := nd.Block != css.None
	o["has_block"] = hasBlock
	if hasBlock {
		b := int(nd.Block)
		o["block_closed"] = t.Closed(b)
		// Comments sit between tokens, so the content starts right after the
		// brace and ends at the closing brace (or the end of the input).
		start, end := int(t.Toks[b].Start), len(t.Src)
		contentEnd := end
		if t.Closed(b) {
			end = int(t.Toks[t.Toks[b].B-1].End)
			contentEnd = int(t.Toks[t.Toks[b].B-1].Start)
		}
		o["block_range"] = v.rng(css.Span{Start: start, End: end})
		o["content_range"] = v.rng(css.Span{Start: int(t.Toks[b].End), End: contentEnd})
	} else if nd.Semi != css.None {
		o["semicolon_range"] = v.tokRange(int(nd.Semi))
	}
	return o
}

// nodes renders the children of node n of s as a list, nested.
func (v *viewer) nodes(s *css.Sheet, n int) []any {
	out := []any{}
	type frame struct {
		node map[string]any
		kids []any
		next int32
	}
	var stack []frame
	push := func(c int) {
		stack = append(stack, frame{node: v.nodeJSON(s, c), kids: []any{}, next: s.Nodes[c].FirstChild})
	}
	next := s.Nodes[n].FirstChild
	for ; next != css.None; next = s.Nodes[next].NextSib {
		if s.Nodes[next].Kind == css.NodeInvalid {
			continue
		}
		push(int(next))
		for len(stack) > 0 {
			f := &stack[len(stack)-1]
			for f.next != css.None && s.Nodes[f.next].Kind == css.NodeInvalid {
				f.next = s.Nodes[f.next].NextSib
			}
			if f.next == css.None {
				if f.node["kind"] != "declaration" {
					f.node["children"] = f.kids
				}
				done := f.node
				stack = stack[:len(stack)-1]
				if len(stack) == 0 {
					out = append(out, done)
				} else {
					p := &stack[len(stack)-1]
					p.kids = append(p.kids, done)
				}
				continue
			}
			c := f.next
			f.next = s.Nodes[c].NextSib
			push(int(c))
		}
	}
	return out
}

// View answers one of the structural views of a style sheet text (see the
// kit's css-parse operation): "tokens", "values", "comma-list", "nodes",
// "at-rules", "roundtrip" or "serialize". entry picks the grammar for
// "tokens" and "nodes"; kind the form for "serialize". Ranges are UTF-16
// offsets into text.
func View(view, entry, kind, text string, opt ViewOptions) (any, error) {
	if view == "serialize" {
		return serializeView(kind, fixSurrogates(text))
	}
	orig := text
	text = fixSurrogates(text)
	m := u16Offsets(text)
	if opt.MaxInputLength > 0 && m[len(text)] > opt.MaxInputLength {
		return nil, ErrLimit
	}
	copt := &css.Options{MaxDepth: opt.MaxNestingDepth}
	t, err := css.Tokenize(text, copt)
	if err != nil {
		return nil, ErrLimit
	}
	if opt.MaxTokens > 0 && len(t.Toks) > opt.MaxTokens {
		return nil, ErrLimit
	}
	v := &viewer{t: t, m: m}
	switch view {
	case "tokens":
		toks := make([]any, len(t.Toks))
		for i := range t.Toks {
			toks[i] = v.tokenJSON(i)
		}
		return map[string]any{"tokens": toks, "comments": v.commentRanges(), "nesting_limit_reached": t.NestingLimit}, nil
	case "values":
		return v.values(0, len(t.Toks)), nil
	case "comma-list":
		out := []any{}
		t.SplitComma(0, len(t.Toks), func(lo, hi int) bool {
			out = append(out, v.values(lo, hi))
			return true
		})
		return out, nil
	case "roundtrip":
		return map[string]any{"text": orig, "sheet_text": orig, "tokens": len(t.Toks),
			"comments": len(v.commentRanges()), "nesting_limit_reached": t.NestingLimit}, nil
	case "nodes":
		return v.nodesEntry(entry, text, copt)
	case "at-rules":
		s, err := css.ParseStylesheet(text, copt)
		if err != nil {
			return nil, ErrLimit
		}
		return v.atRules(s), nil
	}
	return nil, fmt.Errorf("cssdump: unknown view %q", view)
}

func (v *viewer) nodesEntry(entry, text string, o *css.Options) (any, error) {
	var s *css.Sheet
	var st css.Status
	var err error
	switch entry {
	case "stylesheet", "rule-list", "":
		s, err = css.ParseStylesheet(text, o)
	case "block-contents":
		s, err = css.ParseBlockContents(text, o)
	case "declaration-list":
		s, err = css.ParseDeclarationList(text, o)
	case "rule":
		s, st, err = css.ParseRule(text, o)
	case "declaration":
		s, st, err = css.ParseDeclaration(text, o)
	default:
		return nil, fmt.Errorf("cssdump: unknown entry %q", entry)
	}
	if err != nil {
		return nil, ErrLimit
	}
	if st != css.StatusOK {
		return []any{"error", st.String()}, nil
	}
	return v.nodes(s, css.Root), nil
}

func serializeView(kind, text string) (any, error) {
	switch kind {
	case "identifier":
		return css.SerializeIdent(text), nil
	case "string":
		return css.SerializeString(text), nil
	case "component-values":
		t, err := css.Tokenize(text, nil)
		if err != nil {
			return nil, ErrLimit
		}
		return t.SerializeTokens(0, len(t.Toks)), nil
	}
	return nil, fmt.Errorf("cssdump: unsupported serialize kind %q", kind)
}
