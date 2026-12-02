package accessibility_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

func noPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s panicked: %v", name, r)
		}
	}()
	f()
}

// Nothing a nil check can make safe may panic: nil pointers and zero values
// answer with empty values.
func TestNilAndZero(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<p>x</p>`))
	p := doc.Body().FirstChild()
	noPanic(t, "AXTree", func() {
		for _, tr := range []*accessibility.AXTree{nil, {}} {
			if tr.Len() != 0 || tr.Root().Valid() || tr.Document() != nil || tr.LimitReached() {
				t.Error("an empty tree has nothing")
			}
			_ = tr.Name(p)
			_ = tr.Description(p)
			if _, ok := tr.NodeFor(p); ok {
				t.Error("an empty tree has no node")
			}
			for range tr.Nodes() {
				t.Error("an empty tree yielded")
			}
			if tr.ReadingView() == nil || tr.NavigationLists() == nil {
				t.Error("views of an empty tree must not be nil")
			}
		}
	})
	noPanic(t, "ReadingView", func() {
		for _, r := range []*accessibility.ReadingView{nil, {}} {
			if r.Len() != 0 || r.String() != "" {
				t.Error("an empty reading view has no steps")
			}
			for range r.Items() {
				t.Error("an empty reading view yielded")
			}
		}
	})
	noPanic(t, "Node", func() {
		var n accessibility.Node
		_ = n.Role()
		_ = n.ChromeRole()
		_ = n.Name()
		_ = n.Description()
		_ = n.Properties()
		_, _ = n.Property("x")
		_, _, _ = n.Position()
		_, _ = n.Value()
		_ = n.IgnoredReasons()
		for range n.Children() {
		}
		for range n.Exposed() {
		}
		if n.Index() != -1 {
			t.Error("the zero Node has index -1")
		}
	})
	noPanic(t, "Facts", func() {
		var f *accessibility.Facts
		tr, err := accessibility.Tree(doc, accessibility.WithFacts(f))
		if err != nil || tr == nil {
			t.Errorf("WithFacts(nil) must be ignored: %v", err)
		}
		_, err = accessibility.Tree(doc, nil)
		if err != nil {
			t.Errorf("a nil option must be ignored: %v", err)
		}
		_, err = accessibility.Tree(doc, accessibility.WithStyles(nil))
		if err != nil {
			t.Errorf("WithStyles(nil) must be ignored: %v", err)
		}
	})
}
