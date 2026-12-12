package onehtml_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/internal/selector"
)

// Functional pseudo-classes cannot be written bare, so each one lists the
// argument forms to try. A pseudo-class the parser accepts that is in neither
// this table nor accepted bare fails the sweep, so a new one cannot be missed.
var pseudoSweepForms = map[string][]string{
	"is":                           {":is(p, .a)", ":is()", ":is(:hover, bad!)"},
	"where":                        {":where(p, .a)", ":where()"},
	"not":                          {":not(p)", ":not(.a, #x)"},
	"has":                          {":has(p)", ":has(> span)", ":has(+ p, ~ i)"},
	"nth-child":                    {":nth-child(2)", ":nth-child(2n+1 of p, .a)", ":nth-child(odd)", ":nth-child(-n+3)"},
	"nth-last-child":               {":nth-last-child(1)", ":nth-last-child(even of .a)"},
	"nth-of-type":                  {":nth-of-type(2)", ":nth-of-type(n)"},
	"nth-last-of-type":             {":nth-last-of-type(1)"},
	"nth-col":                      {":nth-col(2)"},
	"nth-last-col":                 {":nth-last-col(1)"},
	"lang":                         {":lang(en)", ":lang(\"en-*\", de)", ":lang(*-GB)"},
	"dir":                          {":dir(ltr)", ":dir(rtl)"},
	"state":                        {":state(open)"},
	"heading":                      {":heading(1)", ":heading(1, 3)", ":heading"},
	"host":                         {":host(p)", ":host"},
	"host-context":                 {":host-context(p)"},
	"has-slotted":                  {":has-slotted"},
	"current":                      {":current(p)", ":current"},
	"active-view-transition-type":  {":active-view-transition-type(a, b)"},
	"active-view-transition":       {":active-view-transition"},
	"active-view-transition-type ": nil,
}

const pseudoSweepHTML = `<!DOCTYPE html><html lang="en"><body>
<div id=d1 class=a><p id=p1 class=a>one</p><p id=p2>two <span id=s1>x</span></p><i id=i1></i></div>
<form id=f><input id=in1 required><input id=in2 type=checkbox checked><input id=in3 disabled value=v>
<input id=in4 type=number min=1 max=3 value=9><textarea id=ta readonly></textarea>
<select id=sel><option id=o1 selected>a</option></select><button id=b1>b</button><meter id=m1 value=0.5></meter></form>
<a id=a1 href="#d1">link</a><details id=de open><summary>s</summary></details>
<dialog id=dg></dialog><h1 id=h1>t</h1><h2 id=h2>u</h2>
<table><tr><td id=c1>1</td><td id=c2>2</td></tr></table>
<div dir=rtl id=r1><p id=p3 lang=de-CH>r</p></div></body></html>`

// A selector query must answer the same on the pending tree of an editor, on
// the snapshot it commits and on a tree parsed afresh from the same markup.
func TestSelectorAPIOverEveryPseudoClass(t *testing.T) {
	base, err := onehtml.ParseBytes([]byte(pseudoSweepHTML))
	if err != nil {
		t.Fatal(err)
	}
	ed := base.Edit()
	div, _ := base.SelectFirst("#d1")
	if err := ed.SetAttribute(div, "data-x", "1"); err != nil {
		t.Fatal(err)
	}
	pending := ed.Pending()
	ed.Commit()
	committed := ed.Document()
	trees := []struct {
		name string
		doc  *onehtml.Document
	}{{"parsed", base}, {"pending", pending}, {"committed", committed}}

	var names []string
	for i := selector.PseudoClass(1); i.String() != ""; i++ {
		names = append(names, i.String())
	}
	if len(names) < 80 {
		t.Fatalf("only %d pseudo-classes listed", len(names))
	}

	var forms []string
	for _, name := range names {
		bare := ":" + name
		cands := append([]string{bare}, pseudoSweepForms[name]...)
		accepted := 0
		for _, f := range cands {
			if _, err := onehtml.CompileSelector(f); err == nil {
				forms = append(forms, f)
				accepted++
			}
		}
		if accepted == 0 && !strings.HasPrefix(name, "-onehtml-") {
			t.Errorf("the parser lists :%s but no form of it compiles; add forms to pseudoSweepForms", name)
		}
		if _, err := onehtml.CompileSelector(bare); err != nil && len(pseudoSweepForms[name]) == 0 && !strings.HasPrefix(name, "-onehtml-") {
			t.Errorf(":%s needs arguments but has no entry in pseudoSweepForms", name)
		}
	}

	var sels []string
	for _, f := range forms {
		sels = append(sels,
			f, "div"+f, "*"+f+", p", ":is("+f+")", ":where("+f+")",
			":not("+f+")", ":has("+f+")", "body :not("+f+") > *", f+" ~ "+f, "a"+f+":not(b)")
	}

	ran := 0
	for _, sel := range sels {
		// A wrapper may make a valid form invalid (:has() inside :has() is
		// not allowed); such a selector is a syntax error everywhere.
		if _, err := onehtml.CompileSelector(sel); err != nil {
			if !errors.Is(err, onehtml.ErrSelectorSyntax) {
				t.Errorf("%q: %v is not a syntax error", sel, err)
			}
			continue
		}
		ran++
		var ref [3]string
		for ti, tr := range trees {
			root := tr.doc.Root()
			sig := func(f func() string) (s string) {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("%s: %q panicked: %v", tr.name, sel, r)
					}
				}()
				return f()
			}
			ids := func(ns []onehtml.Node) string {
				var b strings.Builder
				for _, n := range ns {
					b.WriteString(n.ID() + ",")
				}
				return b.String()
			}
			all := sig(func() string {
				ns, err := root.Select(sel)
				if err != nil {
					t.Errorf("%s: Select(%q): %v", tr.name, sel, err)
				}
				return ids(ns)
			})
			var out strings.Builder
			out.WriteString(all + "|")
			sig(func() string {
				n, err := root.SelectFirst(sel)
				if err != nil {
					t.Errorf("%s: SelectFirst(%q): %v", tr.name, sel, err)
				}
				out.WriteString(n.ID() + "|")
				return ""
			})
			els, _ := tr.doc.Select("*")
			for _, el := range els {
				sig(func() string {
					m, err := el.Matches(sel)
					if err != nil {
						t.Errorf("%s: Matches(%q): %v", tr.name, sel, err)
					}
					c, err := el.Closest(sel)
					if err != nil && !errors.Is(err, onehtml.ErrSelectorSyntax) {
						t.Errorf("%s: Closest(%q): %v", tr.name, sel, err)
					}
					fmt.Fprintf(&out, "%s:%v:%s;", el.ID(), m, c.ID())
					return ""
				})
			}
			ref[ti] = out.String()
		}
		if ref[0] != ref[1] || ref[0] != ref[2] {
			t.Errorf("%q answers differ between trees:\nparsed    %s\npending   %s\ncommitted %s", sel, ref[0], ref[1], ref[2])
		}
	}
	if ran < 500 {
		t.Fatalf("only %d selectors ran", ran)
	}
}

// A selector the parser rejects is a syntax error from every entry point.
func TestSelectorAPIBadSelectors(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(pseudoSweepHTML))
	for _, sel := range []string{":nosuchclass", ":nth-child()", ":not()", "p:", ":lang()", ":-onehtml-border", "::before:hover:bogus"} {
		el := doc.Root()
		if _, err := el.Select(sel); err == nil {
			t.Errorf("Select(%q): no error", sel)
		} else if !errors.Is(err, onehtml.ErrSelectorSyntax) {
			t.Errorf("Select(%q): %v is not a syntax error", sel, err)
		}
		if _, err := el.Matches(sel); err == nil {
			t.Errorf("Matches(%q): no error", sel)
		}
		if _, err := el.Closest(sel); err == nil {
			t.Errorf("Closest(%q): no error", sel)
		}
	}
}

// The interaction pseudo-classes answer from the state function in every
// entry point, nested in other selectors too.
func TestSelectorAPIInteractionState(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(pseudoSweepHTML))
	p1, _ := doc.SelectFirst("#p1")
	p2, _ := doc.SelectFirst("#p2")
	states := map[string]onehtml.InteractionState{
		":hover": onehtml.StateHover, ":active": onehtml.StateActive, ":focus": onehtml.StateFocus,
		":focus-visible": onehtml.StateFocusVisible, ":focus-within": onehtml.StateFocusWithin,
	}
	for sel, st := range states {
		opt := onehtml.WithState(func(n onehtml.Node, s onehtml.InteractionState) bool { return s == st && n == p1 })
		for _, form := range []string{sel, ":is(" + sel + ")", ":not(" + sel + ")", "div:has(" + sel + ")"} {
			got, err := doc.Select(form+" , #nothing", opt)
			if err != nil {
				t.Fatal(err)
			}
			has := false
			for _, n := range got {
				has = has || n == p1
			}
			wantP1 := !strings.Contains(form, ":not(") && !strings.HasPrefix(form, "div:has")
			if has != wantP1 {
				t.Errorf("%s: #p1 in result = %v, want %v", form, has, wantP1)
			}
			m1, _ := p1.Matches(form, opt)
			m2, _ := p2.Matches(form, opt)
			if m1 != wantP1 || (strings.Contains(form, ":not(") && !m2) {
				t.Errorf("%s: Matches p1=%v p2=%v", form, m1, m2)
			}
		}
		if got, _ := p1.Closest(sel, opt); got != p1 {
			t.Errorf("Closest(%s) = %v", sel, got)
		}
		if got, _ := p2.Closest(sel, opt); got.ID() != "" {
			t.Errorf("Closest(%s) on #p2 = %q", sel, got.ID())
		}
	}
}
