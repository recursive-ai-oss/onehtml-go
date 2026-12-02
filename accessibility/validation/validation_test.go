package validation_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility/validation"
)

func parse(t testing.TB, src string) *onehtml.Document {
	t.Helper()
	d, err := onehtml.ParseBytes([]byte(src), onehtml.WithEncoding("utf-8"))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// outcome runs one rule and aggregates as ACT does: failed, else cantTell,
// else passed; no result is inapplicable.
func outcome(t testing.TB, rule, src string) validation.Outcome {
	t.Helper()
	c, err := validation.New(validation.WithRuleIDs(rule))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := c.Check(context.Background(), parse(t, src))
	if err != nil {
		t.Fatal(err)
	}
	got := validation.Inapplicable
	for _, r := range rep.Results {
		if r.Aspect == "axe" && rule == "th-has-data-cells" {
			continue // axe judges the table; these cases are ACT's, which judge the headers
		}
		switch {
		case r.Outcome == validation.Failed:
			return validation.Failed
		case r.Outcome == validation.CantTell:
			got = validation.CantTell
		case r.Outcome == validation.Passed && got == validation.Inapplicable:
			got = validation.Passed
		}
	}
	return got
}

type ruleCase struct {
	name string
	rule string
	html string
	want validation.Outcome
}

const (
	F = validation.Failed
	P = validation.Passed
	I = validation.Inapplicable
	C = validation.CantTell
)

// The cases are examples of the W3C ACT rules (rule ids in the names) and of
// the WCAG failure techniques the rules cover.
var ruleCases = []ruleCase{
	{"2779a5 title", "document-title", `<!DOCTYPE html><html><title>A title</title></html>`, P},
	{"2779a5 empty title", "document-title", `<!DOCTYPE html><html><title></title></html>`, F},
	{"2779a5 first title wins", "document-title", `<!DOCTYPE html><html><head><title></title></head><body><title>x</title></body></html>`, F},
	{"b5c3f8 lang", "html-has-lang", `<!DOCTYPE html><html lang="en"></html>`, P},
	{"b5c3f8 blank lang", "html-has-lang", `<!DOCTYPE html><html lang=" "></html>`, F},
	{"b5c3f8 xml:lang only", "html-has-lang", `<!DOCTYPE html><html xml:lang="en"></html>`, F},
	{"bf051a known", "html-lang-valid", `<!DOCTYPE html><html lang="en-US-GB"></html>`, P},
	{"bf051a unknown", "html-lang-valid", `<!DOCTYPE html><html lang="eng"></html>`, F},
	{"bf051a grandfathered", "html-lang-valid", `<!DOCTYPE html><html lang="i-lux"></html>`, F},
	{"5b7ae0 same primary", "html-xml-lang-mismatch", `<!DOCTYPE html><html lang="en-GB" xml:lang="en-US"></html>`, P},
	{"5b7ae0 differ", "html-xml-lang-mismatch", `<!DOCTYPE html><html lang="fr" xml:lang="en"></html>`, F},
	{"de46e4 img alt", "valid-lang", `<div lang="invalid"><img src=a alt="x"></div>`, F},
	{"de46e4 hidden text counts", "valid-lang", `<article lang="english"><p aria-hidden="true">Text</p></article>`, F},
	{"de46e4 display none", "valid-lang", `<article lang="english"><p style="display:none">Text</p></article>`, I},
	{"b4f0c3 no zoom", "meta-viewport", `<meta name="viewport" content="user-scalable=no">`, F},
	{"b4f0c3 max 1.5", "meta-viewport", `<meta name="viewport" content="user-scalable=yes, maximum-scale=1.5">`, F},
	{"b4f0c3 negative max", "meta-viewport", `<meta name="viewport" content="maximum-scale=-1">`, P},
	{"b4f0c3 width only", "meta-viewport", `<meta name="viewport" content="width=device-width">`, P},
	{"bc659a delayed", "meta-refresh", `<meta http-equiv="refresh" content="30; URL='https://w3.org'">`, F},
	{"bc659a immediate", "meta-refresh", `<meta http-equiv="refresh" content="0; https://w3.org">`, P},
	{"bc659a 72001", "meta-refresh", `<meta http-equiv="refresh" content="72001; https://w3.org">`, P},
	{"bc659a invalid time", "meta-refresh", `<meta http-equiv="refresh" content="+5; https://w3.org">`, I},
	{"bisz58 72001", "meta-refresh-no-exceptions", `<meta http-equiv="refresh" content="72001; http://example.com">`, F},
	{"3ea0c8 duplicate", "duplicate-id", `<div id="a"></div><div id="a"></div>`, F},
	{"3ea0c8 unique", "duplicate-id", `<div id="a"></div><div id="b"></div>`, P},
	{"3ea0c8 empty ids", "duplicate-id", `<span id="">a</span><span id="">b</span>`, I},
	{"e6952f repeated", "duplicate-attribute", `<img src="a" alt="" alt="W3C logo">`, F},
	{"e6952f once", "duplicate-attribute", `<img src="a" alt="x">`, P},
	{"e6952f in script text", "duplicate-attribute", `<script>var f = '<img alt="" alt="x">'</script>`, P},
	{"73f2c2 valid", "autocomplete-valid", `<input autocomplete="section-primary shipping work email">`, P},
	{"73f2c2 bad name", "autocomplete-valid", `<input autocomplete="badname">`, F},
	{"73f2c2 contact type on name", "autocomplete-valid", `<input autocomplete="work photo">`, F},
	{"73f2c2 disabled", "autocomplete-valid", `<input autocomplete="badname" disabled>`, I},
	{"24afc2 important too small", "avoid-inline-spacing", `<p style="letter-spacing: 0.1em !important">Some text</p>`, F},
	{"24afc2 important enough", "avoid-inline-spacing", `<p style="letter-spacing: 0.15em !important">Some text</p>`, P},
	{"78fd32 line height", "avoid-inline-spacing", `<p style="line-height: 1.2 !important">Some text</p>`, F},
	{"9e45ec word spacing", "avoid-inline-spacing", `<p style="word-spacing: 0.1em !important">Some text</p>`, F},
	{"5f99a7 misspelled", "aria-valid-attr", `<li role="menuitemcheckbox" aria-not-checked="true">x</li>`, F},
	{"5f99a7 defined", "aria-valid-attr", `<article aria-atomic="true">x</article>`, P},
	{"674b10 fallback", "aria-roles", `<span role="doc-biblioref link">x</span>`, P},
	{"674b10 misspelled", "aria-roles", `<span role="lnik">x</span>`, F},
	{"674b10 hidden", "aria-roles", `<div aria-hidden="true" role="banner">x</div>`, I},
	{"6a7281 mixed on expanded", "aria-valid-attr-value", `<div role="button" aria-expanded="mixed">x</div>`, F},
	{"6a7281 float rowindex", "aria-valid-attr-value", `<div role="gridcell" aria-rowindex="2.5">x</div>`, F},
	{"6a7281 required controls missing", "aria-valid-attr-value", `<div role="scrollbar" aria-controls="c1" aria-valuenow="25"></div>`, F},
	{"6a7281 required controls present", "aria-valid-attr-value", `<div id="c1"></div><div role="scrollbar" aria-controls="c1 c2" aria-valuenow="25"></div>`, P},
	{"5c01ea unsupported", "aria-allowed-attr", `<button aria-sort="">Sort</button>`, F},
	{"5c01ea global", "aria-allowed-attr", `<div aria-busy="true">x</div>`, P},
	{"5c01ea role none on focusable", "aria-allowed-attr", `<button role="none" aria-pressed="false">x</button>`, P},
	{"5c01ea label on generic", "aria-prohibited-attr", `<div aria-label="x">y</div>`, F},
	{"kb1m8s passed live on generic", "aria-global-prohibited", `<div aria-live="polite">I like Bananas</div>`, P},
	{"kb1m8s passed label on link", "aria-global-prohibited", `<a href="#" aria-label="Previously 100, now 1 euro"> <s>€100</s> / <b>€1</b> </a>`, P},
	{"kb1m8s passed braille label on heading", "aria-global-prohibited", `<div role="heading" aria-braillelabel="I like bananas">I ❤️ Bananas</div>`, P},
	{"kb1m8s failed label on generic", "aria-global-prohibited", `<div aria-label="Previously 100, now 1 euro"><s>€100</s> / <b>€1</b></div>`, F},
	{"kb1m8s failed labelledby on paragraph", "aria-global-prohibited", `<h1 id="bananas">I like bananas</h1><p aria-labelledby="Bananas">x</p>`, F},
	{"kb1m8s failed braille label on paragraph", "aria-global-prohibited", `<p aria-braillelabel="I love Bananas">I ❤️ Bananas</p>`, F},
	{"kb1m8s failed roledescription on generic", "aria-global-prohibited", `<div aria-roledescription="Banana text">I like bananas</div>`, F},
	{"kb1m8s failed braille role description on none", "aria-global-prohibited", `<h1 role="none" aria-brailleroledescription="Banana text">I like bananas</h1>`, F},
	{"kb1m8s inapplicable hidden", "aria-global-prohibited", `<div aria-label="Bananas" hidden></div>`, I},
	{"kb1m8s none on a focusable keeps the native role", "aria-global-prohibited", `<button role="none" aria-label="x">y</button>`, P},
	{"4e8ab6 combobox", "aria-required-attr", `<div role="combobox" aria-expanded="true"></div>`, F},
	{"4e8ab6 native", "aria-required-attr", `<input type="checkbox" role="checkbox">`, I},
	{"6cfa84 focusable inside", "aria-hidden-focus", `<div aria-hidden="true"><a href="/" style="position:absolute;top:-999em">x</a></div>`, F},
	{"6cfa84 tabindex -1", "aria-hidden-focus", `<div aria-hidden="true"><button tabindex="-1">x</button></div>`, P},
	{"6cfa84 aria-hidden false", "aria-hidden-focus", `<p aria-hidden="false">x</p>`, I},
	{"afw4f7 low", "color-contrast", `<p style="color:#AAA;background:white">Some text</p>`, F},
	{"afw4f7 enough", "color-contrast", `<p style="color:#333;background:#FFF">Some text</p>`, P},
	{"afw4f7 large", "color-contrast", `<p style="color:#000;font-size:18pt;background:#666">Some text</p>`, P},
	{"afw4f7 opacity", "color-contrast", `<div style="background:#FFF"><p style="color:#000;opacity:.3">Some text</p></div>`, F},
	{"afw4f7 gradient best stop", "color-contrast", `<p style="color:#333;background:linear-gradient(to right,#FFF,#00F);width:500px">Some text</p>`, P},
	{"afw4f7 gradient all stops fail", "color-contrast", `<p style="color:#AAA;background:linear-gradient(to right,#FFF,#00F)">Some text</p>`, F},
	{"afw4f7 symbols only", "color-contrast", `<p style="color:#000;background:#666">----====++++ @@@@</p>`, P},
	{"afw4f7 shadow", "color-contrast", `<p style="color:#000;background:#737373;text-shadow:white 0 0 3px">Some text</p>`, P},
	{"afw4f7 image", "color-contrast", `<p style="color:#CCC;background:#000 url(a.jpeg)">Some text</p>`, C},
	{"afw4f7 hidden", "color-contrast", `<p style="color:white;background:white" aria-hidden="true">x y z</p>`, I},
	{"afw4f7 disabled label", "color-contrast", `<label style="color:#888;background:white">My name <input disabled></label>`, I},
	{"09o5cg enhanced", "color-contrast-enhanced", `<p style="color:#666;background:white">Some text</p>`, F},
	{"23a2a8 no alt", "image-alt", `<img src="a.png">`, F},
	{"23a2a8 empty alt", "image-alt", `<img src="a.png" alt="">`, P},
	{"23a2a8 blank alt", "image-alt", `<img src="a.png" alt=" ">`, F},
	{"97a4e1 empty button", "button-name", `<button></button>`, F},
	{"97a4e1 named", "button-name", `<button>Go</button>`, P},
	{"c487ae empty link", "link-name", `<a href="/"></a>`, F},
	{"cae760 frame", "frame-title", `<iframe src="a.html"></iframe>`, F},
}

func TestRules(t *testing.T) {
	for _, c := range ruleCases {
		t.Run(c.name, func(t *testing.T) {
			if got := outcome(t, c.rule, c.html); got != c.want {
				t.Errorf("%s on %s: got %s, want %s", c.rule, c.html, got, c.want)
			}
		})
	}
}

func TestBuiltinRulesAreWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, i := range validation.BuiltinRules() {
		if seen[i.ID] {
			t.Errorf("duplicate rule id %s", i.ID)
		}
		seen[i.ID] = true
		if i.Description == "" || i.Help == "" || len(i.Sources) == 0 {
			t.Errorf("rule %s lacks description, help or sources", i.ID)
		}
		for _, n := range i.Criteria {
			if _, ok := validation.LookupCriterion(n); !ok {
				t.Errorf("rule %s names unknown criterion %s", i.ID, n)
			}
		}
		if i.Fix == "" && i.NoFixReason == "" {
			t.Errorf("rule %s says neither its fix nor why it has none", i.ID)
		}
	}
}

func TestCriteriaTable(t *testing.T) {
	counts := map[validation.Version]int{}
	for _, c := range validation.Criteria() {
		for _, v := range []validation.Version{validation.WCAG20, validation.WCAG21, validation.WCAG22} {
			if c.In(v) {
				counts[v]++
			}
		}
	}
	if counts[validation.WCAG20] != 61 || counts[validation.WCAG21] != 78 || counts[validation.WCAG22] != 86 {
		t.Errorf("criteria per version = %v, want 61, 78, 86", counts)
	}
	if len(validation.Criteria()) != 87 {
		t.Errorf("%d criteria, want 87", len(validation.Criteria()))
	}
	n := map[string]int{}
	for _, p := range []validation.Profile{validation.ProfileWCAG20AA, validation.ProfileWCAG21AA, validation.ProfileWCAG22AA, validation.ProfileAll} {
		for _, c := range validation.Criteria() {
			if p.Includes(c) {
				n[p.Name]++
			}
		}
	}
	if n["wcag-2.0-aa"] != 38 || n["wcag-2.1-aa"] != 50 || n["wcag-2.2-aa"] != 55 || n["all"] != 87 {
		t.Errorf("profile sizes = %v, want 38, 50, 55, 87", n)
	}
}

func TestSelection(t *testing.T) {
	c, err := validation.New(validation.WithProfile(validation.ProfileWCAG22AA))
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range c.Rules() {
		if i.BestPractice() {
			t.Errorf("best practice %s in a WCAG profile", i.ID)
		}
	}
	c, _ = validation.New(validation.WithTags("best-practice"))
	for _, i := range c.Rules() {
		if !i.BestPractice() {
			t.Errorf("%s is not a best practice", i.ID)
		}
	}
	c, _ = validation.New(validation.WithCriteria("1.4.3"))
	if rs := c.Rules(); len(rs) != 1 || rs[0].ID != "color-contrast" {
		t.Errorf("criterion 1.4.3 selected %v", rs)
	}
	if _, err := validation.New(validation.WithRuleIDs("no-such-rule")); err == nil {
		t.Error("an unknown rule id is accepted")
	}
	if _, err := validation.New(validation.WithExtraRules(validation.NewRule(validation.Info{ID: "document-title"}, nil))); err == nil {
		t.Error("a duplicate rule id is accepted")
	}
}

func TestPrivateRuleAndOrder(t *testing.T) {
	r := validation.NewRule(validation.Info{ID: "a-private", Description: "d", Help: "h", Sources: []validation.Source{{Kind: validation.SourceOwn, ID: "a-private"}},
		NoFixReason: "n/a", Tags: []string{"mine"}}, func(p *validation.Page, rp *validation.Reporter) {
		for n := range p.Elements() {
			if n.Is("blink") {
				rp.Failed(n, "no blink")
			}
		}
	})
	c, err := validation.New(validation.WithOnlyRules(r), validation.WithTags("mine"))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := c.Check(context.Background(), parse(t, `<blink>a</blink><p><blink>b</blink>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 2 || rep.Results[0].Target.Index() > rep.Results[1].Target.Index() {
		t.Errorf("results = %+v", rep.Results)
	}
	rep, _ = c.Check(context.Background(), parse(t, `<p>none`))
	if len(rep.Results) != 1 || rep.Results[0].Outcome != validation.Inapplicable {
		t.Errorf("a rule with nothing to check should give one inapplicable result: %+v", rep.Results)
	}
}

func TestMaxResultsPerRule(t *testing.T) {
	src := strings.Repeat(`<div id="x"></div>`, 50)
	c, _ := validation.New(validation.WithRuleIDs("duplicate-id"), validation.WithMaxResultsPerRule(10))
	rep, err := c.Check(context.Background(), parse(t, src))
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 10 || !rep.LimitReached {
		t.Errorf("%d results, limit reached %v", len(rep.Results), rep.LimitReached)
	}
}

func TestWithPassesFalseKeepsRuleApplicable(t *testing.T) {
	c, _ := validation.New(validation.WithRuleIDs("document-title"), validation.WithPasses(false))
	rep, _ := c.Check(context.Background(), parse(t, `<title>x</title>`))
	if len(rep.Results) != 0 {
		t.Errorf("results = %+v", rep.Results)
	}
}

func TestCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c, _ := validation.New()
	if _, err := c.Check(ctx, parse(t, `<p>x`)); err == nil {
		t.Error("a cancelled check returned a report")
	}
}

func TestDeterministic(t *testing.T) {
	src := realisticPage
	var first []byte
	for i := 0; i < 3; i++ {
		rep, err := validation.Check(parse(t, src))
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := rep.WriteJSON(&buf); err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = buf.Bytes()
		} else if !bytes.Equal(first, buf.Bytes()) {
			t.Fatal("two checks of the same page differ")
		}
	}
}

func TestExports(t *testing.T) {
	src := `<!DOCTYPE html><html><body aria-hidden="true"><div role="directory"></div><p style="letter-spacing:.1em !important">Hi there</p></body></html>`
	doc := parse(t, src)
	rep, err := validation.Check(doc)
	if err != nil {
		t.Fatal(err)
	}
	opts := []validation.ExportOption{validation.WithExportURL("https://example.test/p.html")}
	for name, write := range map[string]func(*bytes.Buffer) error{
		"native": func(b *bytes.Buffer) error { return rep.WriteJSON(b, opts...) },
		"axe":    func(b *bytes.Buffer) error { return rep.WriteAxeJSON(b, opts...) },
		"sarif":  func(b *bytes.Buffer) error { return rep.WriteSARIF(b, opts...) },
		"earl":   func(b *bytes.Buffer) error { return rep.WriteEARL(b, opts...) },
	} {
		var buf bytes.Buffer
		if err := write(&buf); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var v any
		if err := json.Unmarshal(buf.Bytes(), &v); err != nil {
			t.Fatalf("%s is not JSON: %v", name, err)
		}
	}

	// The axe shape puts failures under violations.
	var buf bytes.Buffer
	rep.WriteAxeJSON(&buf, opts...)
	var axe struct {
		Violations []struct {
			ID    string
			Nodes []struct{ Target []string }
		}
	}
	json.Unmarshal(buf.Bytes(), &axe)
	found := false
	for _, v := range axe.Violations {
		found = found || v.ID == "aria-deprecated-role" && len(v.Nodes) == 1 && v.Nodes[0].Target[0] == `[role="directory"]`
	}
	if !found {
		t.Errorf("aria-deprecated-role is not a violation on the directory: %.300s", buf.String())
	}

	// A SARIF fix replaces exactly the bytes the edit changes.
	buf.Reset()
	rep.WriteSARIF(&buf, opts...)
	var sarif struct {
		Runs []struct {
			Results []struct {
				RuleID string
				Kind   string
				Fixes  []struct {
					ArtifactChanges []struct {
						Replacements []struct {
							DeletedRegion   struct{ ByteOffset, ByteLength int }
							InsertedContent struct{ Text string }
						}
					}
				}
			}
		}
	}
	if err := json.Unmarshal(buf.Bytes(), &sarif); err != nil {
		t.Fatal(err)
	}
	checked := false
	for _, res := range sarif.Runs[0].Results {
		if res.RuleID != "aria-hidden-body" {
			continue
		}
		rp := res.Fixes[0].ArtifactChanges[0].Replacements[0]
		got := src[:rp.DeletedRegion.ByteOffset] + rp.InsertedContent.Text + src[rp.DeletedRegion.ByteOffset+rp.DeletedRegion.ByteLength:]
		want := onehtml.Rewrite(doc, []onehtml.Edit{onehtml.RemoveAttribute(doc.Body(), "aria-hidden")}).Document
		if got != string(want) {
			t.Errorf("fix gives %q, want %q", got, want)
		}
		checked = true
	}
	if !checked {
		t.Error("no SARIF fix for aria-hidden-body")
	}
}

func TestSuggestedEditsFixTheFinding(t *testing.T) {
	src := `<!DOCTYPE html><html lang="en"><head><title>t</title></head><body aria-hidden="true"><div tabindex="3" aria-bogus="1">x</div></body></html>`
	doc := parse(t, src)
	rep, _ := validation.Check(doc)
	edits := rep.SuggestedEdits()
	if len(edits) < 3 {
		t.Fatalf("%d suggested edits", len(edits))
	}
	res := onehtml.Rewrite(doc, edits)
	if !res.Applied() {
		t.Fatalf("edits not applied: %v", res.Reasons)
	}
	rep2, _ := validation.Check(parse(t, string(res.Document)))
	for _, id := range []string{"aria-hidden-body", "tabindex", "aria-valid-attr"} {
		for r := range rep2.ForRule(id) {
			if r.Outcome == validation.Failed {
				t.Errorf("%s still fails after its suggested edit: %s", id, r.Message)
			}
		}
	}
}

func TestHostileInput(t *testing.T) {
	cases := []string{
		strings.Repeat("<div>", 5000),
		strings.Repeat(`<div id="a" aria-labelledby="a" role="x y z" style="color:var(--a);--a:var(--a)">t`, 300),
		`<p style="color:rgb(1 2 3 / 4 5);background:linear-gradient(` + strings.Repeat("(", 3000) + `">x`,
		`<html lang="` + strings.Repeat("a-", 5000) + `"><meta name=viewport content="` + strings.Repeat("a=1,", 5000) + `">`,
	}
	for _, src := range cases {
		doc, err := onehtml.ParseBytes([]byte(src))
		if err != nil {
			continue // over the parser's depth limit: refused before the checker sees it
		}
		rep, err := validation.Check(doc)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := rep.WriteSARIF(&buf); err != nil {
			t.Fatal(err)
		}
	}
}
