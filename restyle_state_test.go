package onehtml

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// stateRules put an interaction state in every place a selector can read it:
// on the styled element, on an ancestor, on a preceding sibling, inside :has(),
// inside :not() and :is(), and in the "of S" of :nth-child().
var stateRules = []string{
	"p:hover { color: red; margin-top: 3px }",
	".a:hover > span { color: green }",
	".b:hover p { padding-left: 4px }",
	"li:hover + li { color: orange }",
	"li:active ~ li { background-color: pink }",
	"div:has(> a:hover) { border-top-width: 2px; border-top-style: solid }",
	"ul:has(li:focus) { color: navy }",
	"section:has(+ section :hover) { margin-left: 5px }",
	"div:focus-within p { color: purple }",
	"div:focus-within { background-color: yellow }",
	":not(:hover) > a { color: teal }",
	":is(.a, .b):active span { color: maroon }",
	"li:nth-child(2 of :hover) { color: olive }",
	"input:focus-visible { outline-width: 3px }",
	"input:focus { color: crimson }",
	"label:hover + input { color: coral }",
	"details:open > summary { color: brown }",
	"details:closed p { color: gray }",
	"[popover]:popover-open { margin-right: 6px }",
	"dialog:modal ~ p { color: tan }",
	"video:playing + p { color: gold }",
	"audio:muted { color: silver }",
	"p { color: blue }",
	"span { margin-left: 1px }",
	".a { &:hover { color: indigo } & p:hover { margin-bottom: 7px } }",
	"body:hover .b { padding-top: 2px }",
}

var stateTags = []string{"div", "div", "p", "span", "a", "ul", "section"}

// stateTree writes a random tree whose elements the rules above can name.
func stateTree(r *rand.Rand, sb *strings.Builder, depth int) {
	for k := r.Intn(3) + 1; k > 0; k-- {
		switch r.Intn(14) {
		case 0:
			fmt.Fprintf(sb, "<label for=i%d>l</label><input id=i%d>", depth, depth)
			continue
		case 1:
			sb.WriteString("<details><summary>s</summary><p>t</p></details>")
			continue
		case 2:
			sb.WriteString("<div popover><p>x</p></div><dialog><p>d</p></dialog><p>after</p>")
			continue
		case 3:
			sb.WriteString("<video></video><p>v</p><audio></audio>")
			continue
		case 4:
			sb.WriteString("<ul><li>a</li><li>b</li><li>c</li></ul>")
			continue
		}
		tag := stateTags[r.Intn(len(stateTags))]
		cls := ""
		switch r.Intn(4) {
		case 0:
			cls = " class=a"
		case 1:
			cls = " class=b"
		}
		fmt.Fprintf(sb, "<%s%s>", tag, cls)
		if depth > 0 {
			stateTree(r, sb, depth-1)
		} else {
			sb.WriteString("t")
		}
		fmt.Fprintf(sb, "</%s>", tag)
	}
}

// TestWithContextStateMatchesFresh moves hover, active, focus and the host
// states at random over random trees and sheets; after every move the styles
// WithContext keeps and recomputes must equal a fresh cascade under the same
// context.
func TestWithContextStateMatchesFresh(t *testing.T) {
	seeds := 60
	if testing.Short() {
		seeds = 20
	}
	for seed := 0; seed < seeds; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		var sb strings.Builder
		sb.WriteString("<!DOCTYPE html><style>")
		for _, rule := range stateRules {
			if r.Intn(3) != 0 {
				sb.WriteString(rule + "\n")
			}
		}
		sb.WriteString("</style><body>")
		stateTree(r, &sb, 3)
		d, err := ParseBytes([]byte(sb.String()))
		if err != nil {
			t.Fatal(err)
		}
		els := elementList(d)
		pick := func() Node {
			if r.Intn(5) == 0 {
				return Node{}
			}
			return els[r.Intn(len(els))]
		}
		pickSome := func() []Node {
			var out []Node
			for _, n := range els {
				if r.Intn(12) == 0 {
					out = append(out, n)
				}
			}
			return out
		}
		// One ContextLists, changed in place: the styles hold their own copy.
		ctx := StyleContext{ViewportWidth: 800, ViewportHeight: 600, Lists: &ContextLists{}}
		st := d.Style(WithStyleContext(ctx))
		for step := 0; step < 25; step++ {
			for _, n := range els {
				st.ComputedStyle(n).Get("color")
			}
			next := ctx
			switch r.Intn(7) {
			case 0, 1:
				next.Hover = pick()
			case 2:
				next.Active = pick()
			case 3:
				next.Focus = pick()
				next.FocusSource = FocusSource(r.Intn(2))
			case 4:
				next.Lists.PopoverOpen, next.Lists.Modal = pickSome(), pickSome()
			case 5:
				next.Lists.Open, next.Lists.Playing, next.Lists.Muted = pickSome(), pickSome(), pickSome()
			case 6:
				next.Hover, next.Focus, next.Active = pick(), pick(), pick()
			}
			inc := st.WithContext(next)
			compareStyles(t, inc, d.Style(WithStyleContext(next)), fmt.Sprintf("seed %d step %d", seed, step))
			st, ctx = inc, next
		}
	}
}

// TestWithContextStateKeepsUnaffectedStyles checks that moving the hover over
// a page keeps the style of every element no rule can tell the move from, and
// that a sheet without any :hover keeps them all.
func TestWithContextStateKeepsUnaffectedStyles(t *testing.T) {
	for _, c := range []struct {
		css  string
		kept int // at least this many of the 4,000 paragraph styles stay
	}{
		{"p { color: blue }", 4000},
		{"p.c7:hover { color: red }", 3990},
		{"p:focus-within { color: red }", 3990},
		{".none:focus-within p { color: red }", 4000},
	} {
		var page strings.Builder
		page.WriteString("<!doctype html><style>" + c.css + "</style><body><div id=host>")
		for i := 0; i < 4000; i++ {
			fmt.Fprintf(&page, "<p class=c%d>paragraph %d</p>", i%300, i)
		}
		d, err := ParseBytes([]byte(page.String()))
		if err != nil {
			t.Fatal(err)
		}
		st := d.Style()
		ps, err := d.Select("p")
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range elementList(d) {
			st.ComputedStyle(n)
		}
		ctx := StyleContext{Hover: ps[7], Focus: ps[9]}
		ns := st.WithContext(ctx)
		kept := 0
		for _, p := range ps {
			if ns.styles[p.id] != nil {
				kept++
			}
		}
		if kept < c.kept {
			t.Errorf("%q: %d of %d paragraph styles kept, want at least %d", c.css, kept, len(ps), c.kept)
		}
		compareStyles(t, ns, d.Style(WithStyleContext(ctx)), c.css)
	}
}

// BenchmarkWithContextHover moves the hover over 8,000 paragraphs under a
// sheet of 300 rules, a few of them reading :hover, :focus-within and
// :has(:hover), then reads every element's style as a renderer does.
func BenchmarkWithContextHover(b *testing.B) {
	benchWithContextState(b, func(ctx *StyleContext, n Node) { ctx.Hover = n })
}

// BenchmarkWithContextFocus is BenchmarkWithContextHover for a move of the focus.
func BenchmarkWithContextFocus(b *testing.B) {
	benchWithContextState(b, func(ctx *StyleContext, n Node) { ctx.Focus = n; ctx.FocusSource = FocusKeyboard })
}

func benchWithContextState(b *testing.B, set func(*StyleContext, Node)) {
	var css strings.Builder
	for i := 0; i < 300; i++ {
		fmt.Fprintf(&css, ".c%d p, div.k%d > p:not(.x%d) { color: #%06x; margin: %dpx }\n", i, i, i, i*977, i%9)
	}
	css.WriteString("p:hover { color: red }\nli:hover > a { color: blue }\ndiv.row:focus-within { background-color: #eee }\n")
	css.WriteString("div.row:has(p:hover) { border-top-width: 1px; border-top-style: solid }\ninput:focus-visible { outline-width: 2px }\n")
	var page strings.Builder
	page.WriteString("<!doctype html><style>" + css.String() + "</style><body><div id=host>")
	for i := 0; i < 4000; i++ {
		fmt.Fprintf(&page, "<div class=row><p class=c%d>paragraph %d</p><p>b</p></div>", i%300, i)
		if i%10 == 0 {
			page.WriteString("<input>")
		}
	}
	d, err := ParseBytes([]byte(page.String()))
	if err != nil {
		b.Fatal(err)
	}
	base := StyleContext{ViewportWidth: 800, ViewportHeight: 600}
	st := d.Style(WithStyleContext(base))
	els := elementList(d)
	for _, n := range els {
		st.ComputedStyle(n)
	}
	ps, err := d.Select("p.c7, p.c8")
	if err != nil || len(ps) < 2 {
		b.Fatal("no paragraphs", err)
	}
	var ctxs [2]StyleContext
	for i := range ctxs {
		ctxs[i] = base
		set(&ctxs[i], ps[i])
	}
	compareStyles(b, st.WithContext(ctxs[0]), d.Style(WithStyleContext(ctxs[0])), "benchmark setup")
	cur := st.WithContext(ctxs[0])
	b.ReportAllocs()
	i := 1
	for b.Loop() {
		cur = cur.WithContext(ctxs[i&1])
		i++
		for _, n := range els {
			cur.ComputedStyle(n)
		}
	}
}
