package validation_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility/validation"
)

func TestSentinels(t *testing.T) {
	if _, err := validation.New(validation.WithRuleIDs("nope")); !errors.Is(err, validation.ErrUnknownRule) {
		t.Errorf("unknown rule: %v", err)
	}
	if _, err := validation.New(validation.WithCriteria("9.9.9")); !errors.Is(err, validation.ErrUnknownCriterion) {
		t.Errorf("unknown criterion: %v", err)
	}
	r := validation.NewRule(validation.Info{ID: "dup"}, nil)
	if _, err := validation.New(validation.WithOnlyRules(r, r)); !errors.Is(err, validation.ErrDuplicateRule) {
		t.Errorf("duplicate rule: %v", err)
	}
	if _, err := validation.New(validation.WithOnlyRules(nil)); !errors.Is(err, validation.ErrNilRule) {
		t.Errorf("nil rule: %v", err)
	}
}

func TestExportOptions(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<!DOCTYPE html><html><body><img src=a.png></body></html>`))
	rep, err := validation.Check(doc)
	if err != nil {
		t.Fatal(err)
	}
	var compact, indented, withURL bytes.Buffer
	if err := rep.WriteJSON(&compact); err != nil {
		t.Fatal(err)
	}
	if err := rep.WriteJSON(&indented, validation.WithIndent(true)); err != nil {
		t.Fatal(err)
	}
	if err := rep.WriteJSON(&withURL, validation.WithExportURL("https://example.test/p.html")); err != nil {
		t.Fatal(err)
	}
	if strings.Count(compact.String(), "\n") > 1 || strings.Count(indented.String(), "\n") < 10 {
		t.Errorf("compact has %d lines, indented %d", strings.Count(compact.String(), "\n"), strings.Count(indented.String(), "\n"))
	}
	if !strings.Contains(withURL.String(), "https://example.test/p.html") || strings.Contains(compact.String(), "example.test") {
		t.Error("the URL option is written, and only when given")
	}
	var plain, passed bytes.Buffer
	if err := rep.WriteSARIF(&plain); err != nil {
		t.Fatal(err)
	}
	if err := rep.WriteSARIF(&passed, validation.WithPassedResults(true), validation.WithPassedResults(false)); err != nil {
		t.Fatal(err)
	}
	if plain.String() != passed.String() {
		t.Error("a later option overrides an earlier one, so turning passed results off again gives the default output")
	}
	var more bytes.Buffer
	if err := rep.WriteSARIF(&more, validation.WithPassedResults(true), validation.WithInapplicableResults(true)); err != nil {
		t.Fatal(err)
	}
	if more.Len() <= plain.Len() {
		t.Error("passed and inapplicable results add to the SARIF")
	}
}

func TestWithPassesCanBeTurnedOn(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<!DOCTYPE html><html><head><title>T</title></head><body></body></html>`))
	rep, _ := validation.Check(doc, validation.WithRuleIDs("document-title"), validation.WithPasses(false), validation.WithPasses(true))
	if rep.Count(validation.Passed) == 0 {
		t.Error("WithPasses(true) after WithPasses(false) keeps passes")
	}
}
