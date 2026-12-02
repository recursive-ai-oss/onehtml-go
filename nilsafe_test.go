package onehtml_test

import (
	"runtime/debug"
	"testing"

	"recursiveai.org/go/onehtml"
)

// Nothing a nil check can make safe may panic: methods of a nil pointer or of
// a zero value answer with empty values or errors. The types that cannot be
// used before they are made (Document, Editor) say so in their docs, but even
// they must not crash.
func noPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s panicked: %v\n%s", name, r, debug.Stack())
		}
	}()
	f()
}

func TestNilAndZeroDocument(t *testing.T) {
	var nilDoc *onehtml.Document
	for name, d := range map[string]*onehtml.Document{"nil": nilDoc, "zero": {}} {
		noPanic(t, name+" Document", func() {
			if d.Root().Valid() || d.Body().Valid() || d.Head().Valid() || d.DocumentElement().Valid() || d.Doctype().Valid() {
				t.Errorf("%s: nodes of an empty document must be invalid", name)
			}
			_ = d.IsFragment()
			if d.Len() != 0 {
				t.Errorf("%s: Len %d", name, d.Len())
			}
			_ = d.QuirksMode()
			_ = d.Encoding()
			_ = d.Scripting()
			_ = d.Source()
			_ = d.Text()
			_ = d.SourceOffset(3)
			for range d.Nodes() {
				t.Errorf("%s: Nodes yielded", name)
			}
			if got, err := d.Select("a"); got != nil || err != nil {
				t.Errorf("%s: Select = %v, %v", name, got, err)
			}
			if n, err := d.SelectFirst("a"); n.Valid() || err != nil {
				t.Errorf("%s: SelectFirst = %v, %v", name, n, err)
			}
			if _, err := d.Select("a["); err == nil {
				t.Errorf("%s: a bad selector must still be an error", name)
			}
			_ = d.Errors()
			_ = d.ErrorCount()
			_ = d.Generation()
			if d.NodeAt(0).Valid() {
				t.Errorf("%s: NodeAt(0) valid", name)
			}
			if len(d.Stylesheets()) != 0 {
				t.Errorf("%s: Stylesheets", name)
			}
			if st := d.Style(); st == nil || st.ComputedStyle(d.Root()) != nil {
				t.Errorf("%s: Style() = %v", name, st)
			}
			if _, _, err := d.Apply(onehtml.RemoveNode(d.Root())); err == nil {
				t.Errorf("%s: Apply on an empty document must fail", name)
			}
			ed := d.Edit()
			if ed == nil {
				t.Fatalf("%s: Edit() = nil", name)
			}
			if err := ed.SetAttribute(d.Root(), "a", "b"); err == nil {
				t.Errorf("%s: edit of an invalid node must fail", name)
			}
			_ = ed.Commit()
			_ = onehtml.Rewrite(d, []onehtml.Edit{onehtml.RemoveNode(d.Root())})
			_ = onehtml.NewLocatorIndex(d)
			_ = onehtml.Replay(d, nil)
		})
	}
}

func TestNilAndZeroOthers(t *testing.T) {
	if _, err := onehtml.Parse(nil); err == nil {
		t.Error("Parse(nil) must return an error")
	}
	if _, err := onehtml.ParseFragment(nil, onehtml.FragmentContext{Namespace: onehtml.HTML, Name: "div"}); err == nil {
		t.Error("ParseFragment(nil) must return an error")
	}
	doc, _ := onehtml.ParseBytes([]byte(`<p id=a>x</p>`))
	p := doc.Body().FirstChild()
	for _, sel := range []*onehtml.Selector{nil, {}} {
		noPanic(t, "Selector", func() {
			_ = sel.Len()
			_ = sel.String()
			_ = sel.Matches(p)
			for range sel.All(doc.Root()) {
				t.Error("an empty selector matched")
			}
			if sel.First(doc.Root()).Valid() || sel.Closest(p).Valid() {
				t.Error("an empty selector matched")
			}
			_ = sel.PseudoElement(0)
			_ = sel.Specificity(0)
		})
	}
	noPanic(t, "Matcher", func() {
		var m *onehtml.Matcher
		_ = m.Matches(nil, p)
		_ = m.MatchesItem(nil, 0, p)
		var z onehtml.Matcher
		_ = z.MatchesItem(nil, 0, p)
	})
	noPanic(t, "Editor", func() {
		for _, e := range []*onehtml.Editor{nil, {}} {
			_ = e.Document()
			_ = e.HasPending()
			_ = e.Pending()
			e.Discard()
			_ = e.Commit()
			if e.AppendChild(p, p) == nil || e.Remove(p) == nil || e.SetAttribute(p, "a", "b") == nil || e.AppendHTML(p, "x") == nil {
				t.Error("an edit through an unusable editor must fail")
			}
			if _, err := e.CreateElement("div", onehtml.HTML); err == nil {
				t.Error("CreateElement through an unusable editor must fail")
			}
			if _, err := e.CreateText("x"); err == nil {
				t.Error("CreateText through an unusable editor must fail")
			}
			if _, err := e.Import(p, true); err == nil {
				t.Error("Import through an unusable editor must fail")
			}
		}
	})
	noPanic(t, "Styles", func() {
		var s *onehtml.Styles
		_ = s.ComputedStyle(p)
		_ = s.MatchedRules(p)
		_ = s.PseudoStyle(p, "before")
		_ = s.Context()
		_ = s.Diagnostics()
		_ = s.Sheets()
		_ = s.WithContext(onehtml.StyleContext{})
		if _, err := s.Restyle(nil); err == nil {
			t.Error("Restyle on nil styles must fail")
		}
		var z onehtml.Styles
		_ = z.ComputedStyle(p)
		_ = z.MatchedRules(p)
		_ = z.PseudoStyle(p, "before")
		_ = z.Context()
		_ = z.Diagnostics()
		_ = z.Sheets()
	})
	noPanic(t, "ComputedStyle", func() {
		for _, c := range []*onehtml.ComputedStyle{nil, {}} {
			if c.Get("color") != "" || len(c.CustomNames()) != 0 || len(c.DeclaredProperties()) != 0 {
				t.Error("an empty style has no values")
			}
		}
	})
	noPanic(t, "ChangeSet", func() {
		var c *onehtml.ChangeSet
		if !c.Empty() {
			t.Error("nil ChangeSet is empty")
		}
		for range c.With(onehtml.ChangeAdded) {
			t.Error("nil ChangeSet yielded")
		}
	})
	noPanic(t, "Stylesheet", func() {
		for _, s := range []*onehtml.Stylesheet{nil, {}} {
			_ = s.Bytes()
			_ = s.Encoding()
			_ = s.Name()
			_ = s.Text()
			for range s.Rules() {
				t.Error("empty stylesheet has rules")
			}
		}
		var r onehtml.Rule
		_ = r.Valid()
		_ = r.AtRules()
		for range r.Declarations() {
			t.Error("zero rule has declarations")
		}
		_ = r.Index()
		_ = r.Selector()
		_ = r.Sheet()
		_ = r.Span()
		_ = r.Target()
	})
	noPanic(t, "LocatorIndex", func() {
		for _, ix := range []*onehtml.LocatorIndex{nil, {}, onehtml.NewLocatorIndex(nil)} {
			if _, ok := ix.Locator(p); ok {
				t.Error("empty index gave a locator")
			}
			if _, ok := ix.Target(p); ok {
				t.Error("empty index gave a target")
			}
		}
		if onehtml.ElementFingerprint(onehtml.Node{}) != nil {
			t.Error("fingerprint of the zero node")
		}
	})
	noPanic(t, "results", func() {
		if (*onehtml.RewriteResult)(nil).Applied() || (*onehtml.ReplayResult)(nil).Applied() {
			t.Error("nil results are not applied")
		}
		_ = onehtml.MarshalEditFile(nil)
		var e *onehtml.SavedEdit
		if e.Has(onehtml.MemberName) {
			t.Error("nil edit has a member")
		}
		var z onehtml.Edit
		_ = z.Apply(nil)
		_ = z.Apply(&onehtml.Editor{})
		res := onehtml.Rewrite(doc, []onehtml.Edit{{}})
		if res.Applied() {
			t.Error("a zero Edit must not apply")
		}
	})
	noPanic(t, "Tokenizer", func() {
		var z *onehtml.Tokenizer
		if _, ok := z.Next(); ok {
			t.Error("nil tokenizer yielded")
		}
		_ = z.Errors()
		z.SetState(onehtml.DataState)
		z.SetLastStartTag("a")
		var zz onehtml.Tokenizer
		if _, ok := zz.Next(); ok {
			t.Error("zero tokenizer yielded")
		}
		_ = zz.Errors()
	})
	noPanic(t, "Node", func() {
		var n onehtml.Node
		_ = n.Document()
		for range n.Children() {
		}
		for range n.Descendants() {
		}
		for range n.Ancestors() {
		}
		for range n.Attrs() {
		}
		_ = n.OuterHTML()
		_ = n.AppendInnerHTML(nil)
		_, _ = n.Select("a")
		_, _ = n.Matches("a")
		_, _ = n.Closest("a")
		_ = n.PITarget()
		_ = n.TemplateContent()
		var a onehtml.Attr
		_ = a.Name()
		_ = a.Value()
		_ = a.Span()
	})
}
