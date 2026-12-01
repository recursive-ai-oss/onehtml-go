package style

import (
	"sort"
	"strings"

	"recursiveai.org/go/onehtml/internal/css"
)

// Custom properties and var() (CSS Custom Properties 1). Custom properties
// inherit. A style holds the computed values of every custom property visible
// on its element in one map, shared with the parent's when the element declares
// none. A name missing from the map holds the guaranteed-invalid value.

type customSet struct {
	vals map[string]string
}

// Custom returns the computed value of a custom property ("--name"), or "" when
// it is unset or invalid.
func (s *Style) Custom(name string) string {
	if s.customs == nil {
		return ""
	}
	return s.customs.vals[name]
}

// CustomNames returns the names of the custom properties that have a value, sorted.
func (s *Style) CustomNames() []string {
	if s.customs == nil {
		return nil
	}
	out := make([]string, 0, len(s.customs.vals))
	for n := range s.customs.vals {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

type customNode struct {
	name string
	e    *hentry
	deps []int
}

// initCustoms computes the element's custom properties. Dependencies between
// them form a graph; strongly connected components of more than one property
// (or one referring to itself) are cycles and are invalid (Variables 1 §2.2).
// Tarjan's algorithm runs on an explicit stack and emits a component only after
// everything it depends on, which is the order values are substituted in.
func (s *Style) initCustoms() {
	var inherited map[string]string
	if s.parent != nil && s.parent.customs != nil {
		inherited = s.parent.customs.vals
	}
	if len(s.lastCustom) == 0 {
		s.customs = nil
		if s.parent != nil {
			s.customs = s.parent.customs
		}
		return
	}
	vals := make(map[string]string, len(inherited)+len(s.lastCustom))
	for k, v := range inherited {
		vals[k] = v
	}
	names := make([]string, 0, len(s.lastCustom))
	for n := range s.lastCustom {
		names = append(names, n)
	}
	sort.Strings(names)
	var nodes []customNode
	index := map[string]int{}
	for _, n := range names {
		r := s.resolveHist(s.lastCustom[n], true)
		switch r.kind {
		case resInitial:
			delete(vals, n)
		case resValue:
			index[n] = len(nodes)
			nodes = append(nodes, customNode{name: n, e: r.e})
		}
	}
	for i := range nodes {
		v := nodes[i].e.v
		for j := v.lo; j < v.hi; j++ {
			if v.t.Kind(j) != css.Function || !asciiEq(v.t.Value(j), "var") {
				continue
			}
			lo, hi := v.t.Inner(j)
			lo = v.t.SkipWS(lo, hi)
			if lo < hi && v.t.Kind(lo) == css.Ident {
				if k, ok := index[v.t.Value(lo)]; ok {
					nodes[i].deps = append(nodes[i].deps, k)
				}
			}
		}
	}
	budget := Limits.MaxStyleSubstituted
	for _, comp := range sccs(nodes) {
		cyclic := len(comp) > 1
		if !cyclic {
			for _, d := range nodes[comp[0]].deps {
				if d == comp[0] {
					cyclic = true
				}
			}
		}
		for _, k := range comp {
			n := &nodes[k]
			if cyclic {
				delete(vals, n.name)
				continue
			}
			text, ok := substitute(n.e.v.t, n.e.v.lo, n.e.v.hi, vals, &budget)
			if !ok {
				delete(vals, n.name)
				continue
			}
			vals[n.name] = strings.TrimSpace(text)
		}
	}
	s.customs = &customSet{vals}
}

// sccs returns the strongly connected components of the graph, dependencies
// first (Tarjan, iterative).
func sccs(nodes []customNode) [][]int {
	n := len(nodes)
	idx := make([]int, n)
	low := make([]int, n)
	on := make([]bool, n)
	for i := range idx {
		idx[i] = -1
	}
	var out [][]int
	var stack []int
	counter := 0
	type frame struct{ v, next int }
	for root := 0; root < n; root++ {
		if idx[root] >= 0 {
			continue
		}
		work := []frame{{root, 0}}
		idx[root], low[root] = counter, counter
		counter++
		stack = append(stack, root)
		on[root] = true
		for len(work) > 0 {
			f := &work[len(work)-1]
			v := f.v
			if f.next < len(nodes[v].deps) {
				w := nodes[v].deps[f.next]
				f.next++
				if idx[w] < 0 {
					idx[w], low[w] = counter, counter
					counter++
					stack = append(stack, w)
					on[w] = true
					work = append(work, frame{w, 0})
				} else if on[w] && idx[w] < low[v] {
					low[v] = idx[w]
				}
				continue
			}
			if low[v] == idx[v] {
				var comp []int
				for {
					w := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					on[w] = false
					comp = append(comp, w)
					if w == v {
						break
					}
				}
				out = append(out, comp)
			}
			work = work[:len(work)-1]
			if len(work) > 0 {
				p := work[len(work)-1].v
				if low[v] < low[p] {
					low[p] = low[v]
				}
			}
		}
	}
	return out
}

type substFrame struct {
	t         *css.Tokens
	i, hi     int
	prevEnd   int32
	fallbackF bool
}

func nameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' || c == '%' || c == '#' || c >= 0x80
}

// substitute replaces every var() in [lo, hi) with the custom property's value
// or, when it has none, its fallback (Variables 1 §3.1). Fallbacks may hold
// var() themselves; they run on the same explicit stack. It reports false when
// a var() has neither a value nor a fallback, or when a limit is exceeded.
// budget is the text the caller still allows itself in total.
func substitute(t *css.Tokens, lo, hi int, vars map[string]string, budget *int) (string, bool) {
	var sb strings.Builder
	visits := 0
	frames := []substFrame{{t: t, i: lo, hi: hi, prevEnd: -1}}
	write := func(s string) bool {
		if s == "" {
			return true
		}
		if sb.Len() > 0 && nameByte(s[0]) {
			cur := sb.String()
			if nameByte(cur[len(cur)-1]) {
				sb.WriteString("/**/")
			}
		}
		sb.WriteString(s)
		if sb.Len() > Limits.MaxSubstituted {
			return false
		}
		*budget -= len(s)
		return *budget >= 0
	}
	for len(frames) > 0 {
		f := &frames[len(frames)-1]
		if f.i >= f.hi {
			frames = frames[:len(frames)-1]
			continue
		}
		visits++
		if visits > Limits.MaxTokenVisits {
			return "", false
		}
		tk := f.t
		i := f.i
		tok := &tk.Toks[i]
		if tok.Kind == css.Function && asciiEq(tk.Value(i), "var") {
			ilo, ihi := tk.Inner(i)
			ilo = tk.SkipWS(ilo, ihi)
			name := ""
			if ilo < ihi && tk.Kind(ilo) == css.Ident {
				name = tk.Value(ilo)
			}
			f.i = tk.Next(i)
			f.prevEnd = tk.Toks[f.i-1].End
			if v, ok := vars[name]; ok {
				if !write(v) {
					return "", false
				}
				continue
			}
			c := ilo + 1
			for c < ihi && tk.Kind(c) != css.Comma {
				c = tk.Next(c)
			}
			if c >= ihi {
				return "", false
			}
			flo := tk.SkipWS(c+1, ihi)
			frames = append(frames, substFrame{t: tk, i: flo, hi: ihi, prevEnd: -1, fallbackF: true})
			continue
		}
		f.i++
		if tok.Kind == css.Whitespace {
			if !write(tk.Raw(i)) {
				return "", false
			}
			f.prevEnd = tok.End
			continue
		}
		if f.prevEnd >= 0 && tok.Start > f.prevEnd {
			// A comment sat here: keep the tokens apart.
			if sb.Len() > 0 && sb.String()[sb.Len()-1] != ' ' {
				sb.WriteString("/**/")
			}
		}
		f.prevEnd = tok.End
		if !write(tk.Raw(i)) {
			return "", false
		}
	}
	return sb.String(), true
}

// effective returns the value a cascaded entry has once var() is substituted
// (and a pending shorthand is expanded). It reports false when the declaration
// is invalid at computed-value time.
func (s *Style) effective(p Prop, e *hentry) (value, bool) {
	if !e.pending && !e.d.hasVar {
		return e.v, true
	}
	vars := map[string]string(nil)
	if s.customs != nil {
		vars = s.customs.vals
	}
	budget := Limits.MaxStyleSubstituted
	text, ok := substitute(e.v.t, e.v.lo, e.v.hi, vars, &budget)
	if !ok {
		return value{}, false
	}
	v, ok := textValue(strings.TrimSpace(text))
	if !ok || v.empty() || v.kw != wideNone {
		return value{}, false
	}
	if !e.pending {
		return v, true
	}
	exp, ok := expandShorthand(e.d.Prop, v)
	if !ok {
		return value{}, false
	}
	for _, l := range exp {
		if l.p == p {
			if l.v.kw != wideNone {
				return value{}, false
			}
			return l.v, true
		}
	}
	return value{}, false
}

// finalString computes the serialized computed value of p from a cascaded entry.
func (s *Style) finalString(p Prop, e *hentry) (string, bool) {
	v, ok := s.effective(p, e)
	if !ok {
		return "", false
	}
	return s.computeValue(p, v)
}
