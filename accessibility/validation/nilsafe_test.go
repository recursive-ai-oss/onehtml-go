package validation_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility/validation"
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
// answer with empty values or errors.
func TestNilAndZero(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<p>x</p>`))
	noPanic(t, "Check", func() {
		if _, err := validation.Check(nil); !errors.Is(err, validation.ErrNoDocument) {
			t.Errorf("Check(nil) = %v", err)
		}
		if _, err := validation.Check(&onehtml.Document{}); !errors.Is(err, validation.ErrNoDocument) {
			t.Errorf("Check(zero) = %v", err)
		}
		if _, err := validation.Check(doc, nil); err != nil {
			t.Errorf("a nil option must be ignored: %v", err)
		}
		var c *validation.Checker
		if r, err := c.Check(context.Background(), doc); err != nil || r == nil {
			t.Error("a nil Checker acts as a Checker with no rules")
		}
		if c.Rules() != nil {
			t.Error("a nil Checker has no rules")
		}
		if _, err := validation.New(validation.WithExtraRules(nil)); err == nil {
			t.Error("a nil rule must be refused")
		}
		if _, err := validation.New(validation.WithOnlyRules(validation.NewRule(validation.Info{ID: "x"}, nil))); err != nil {
			t.Errorf("a rule with no check function is a rule that reports nothing: %v", err)
		}
	})
	noPanic(t, "Report", func() {
		for _, r := range []*validation.Report{nil, {}} {
			if r.Count(validation.Failed) != 0 || len(r.SuggestedEdits()) != 0 {
				t.Error("an empty report has nothing")
			}
			for range r.WithOutcome(validation.Failed) {
				t.Error("yielded")
			}
			for range r.ForRule("x") {
				t.Error("yielded")
			}
			if _, ok := r.Locator(nil); ok {
				t.Error("locator")
			}
			if err := r.WriteJSON(io.Discard); err == nil {
				t.Error("an empty report cannot be exported")
			}
			if err := r.WriteAxeJSON(io.Discard); err == nil {
				t.Error("an empty report cannot be exported")
			}
			if err := r.WriteSARIF(io.Discard); err == nil {
				t.Error("an empty report cannot be exported")
			}
			if err := r.WriteEARL(io.Discard); err == nil {
				t.Error("an empty report cannot be exported")
			}
		}
	})
	noPanic(t, "Result", func() {
		var r *validation.Result
		_ = r.InAspect("x")
		_ = r.Suggest("x", onehtml.Edit{})
		var rp *validation.Reporter
		_ = rp.Failed(onehtml.Node{}, "x")
		_ = rp.Passed(onehtml.Node{}, "x")
		_ = rp.CantTell(onehtml.Node{}, "x")
		_ = rp.NeedsRender(onehtml.Node{}, "x")
		var z validation.Reporter
		_ = z.Failed(onehtml.Node{}, "x")
	})
	noPanic(t, "Info", func() {
		var i *validation.Info
		_ = i.AllTags()
		_ = i.BestPractice()
		_ = i.HasTag("x")
		var p validation.Profile
		_ = p.Includes(validation.Criterion{})
		_ = p.Selects(nil)
		_ = p.Selects(&validation.Info{})
		_ = validation.Criterion{}.In(validation.WCAG21)
		_ = validation.Criterion{}.LevelTag()
		_ = validation.Level(0).String()
		_ = validation.Outcome(99).String()
		_ = validation.Impact(99).String()
		_ = validation.Needs(99).String()
		_ = validation.SourceKind(99).String()
		_ = validation.Version(0).String()
	})
	noPanic(t, "Page", func() {
		var p *validation.Page
		n := doc.Body()
		_, _ = p.AX(n)
		_ = p.AriaHidden(n)
		_ = p.ByID("x")
		_ = p.CSS(n, "color")
		_ = p.ElementList()
		for range p.Elements() {
		}
		_ = p.Err()
		_ = p.Exposed(n)
		_ = p.Focusable(n)
		_ = p.Inert(n)
		_ = p.Rendered(n)
		_ = p.Style(n)
		_ = p.TabStop(n)
		_ = p.Tree()
		_ = p.VisibilityHidden(n)
		var z validation.Page
		_ = z.Rendered(n)
		_ = z.Exposed(n)
		_ = z.Tree()
	})
}
