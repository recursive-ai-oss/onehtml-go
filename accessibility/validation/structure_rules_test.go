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

// byID runs one rule and returns its most severe outcome for each element
// that has an id.
func byID(t testing.TB, rule, src string) map[string]validation.Outcome {
	t.Helper()
	c, err := validation.New(validation.WithRuleIDs(rule))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := c.Check(context.Background(), parse(t, src))
	if err != nil {
		t.Fatal(err)
	}
	rank := func(o validation.Outcome) int {
		switch o {
		case validation.Failed:
			return 3
		case validation.CantTell:
			return 2
		case validation.Passed:
			return 1
		}
		return 0
	}
	out := map[string]validation.Outcome{}
	for _, r := range rep.Results {
		if !r.Target.Valid() {
			continue
		}
		el := r.Target
		if !el.IsElement() {
			el = el.Parent()
		}
		id, ok := el.Get("id")
		if !ok {
			continue
		}
		if old, seen := out[id]; !seen || rank(r.Outcome) > rank(old) {
			out[id] = r.Outcome
		}
	}
	return out
}

type idCase struct {
	rule, html string
	want       map[string]validation.Outcome
}

func TestStructureRulesByElement(t *testing.T) {
	m := func(kv ...any) map[string]validation.Outcome {
		out := map[string]validation.Outcome{}
		for i := 0; i < len(kv); i += 2 {
			out[kv[i].(string)] = kv[i+1].(validation.Outcome)
		}
		return out
	}
	cases := []idCase{
		{"accesskeys", `<button id=e1 accesskey=a>1</button><button id=e2 accesskey=A>2</button><button id=e3 accesskey=b>3</button>`,
			m("e1", F, "e2", F, "e3", P)},
		{"landmark-banner-is-top-level", `<div id=e2 role=banner>a</div><div role=main><div id=e1 role=banner>b</div></div>`, m("e1", F, "e2", P)},
		{"landmark-main-is-top-level", `<div role=region aria-label=r><main id=e1>m</main></div>`, m("e1", F)},
		{"landmark-complementary-is-top-level", `<main><aside id=e1 aria-label=a>x</aside></main><aside id=e2 aria-label=b>y</aside>`, m("e1", P, "e2", P)},
		{"landmark-no-duplicate-main", `<main id=a>1</main><main id=b>2</main>`, m("a", F, "b", F)},
		{"landmark-no-duplicate-main", `<main id=a>1</main>`, m("a", P)},
		{"landmark-unique", `<nav id=e1>1</nav><nav id=e2>2</nav><nav id=e3 aria-label=Footer>3</nav><aside id=e4 aria-label=Same>a</aside><aside id=e5 aria-label=Same>b</aside><main id=e6>m</main>`,
			m("e1", F, "e2", F, "e3", P, "e4", F, "e5", F, "e6", P)},
		{"heading-order", `<h1 id=e1>a</h1><h2 id=e2>b</h2><h4 id=e3>c</h4><h3 id=e4>d</h3>`, m("e1", P, "e2", P, "e3", F, "e4", P)},
		{"p-as-heading", `<style>.b{font-weight:bold}.big{font-size:24px}</style><p id=p1 class="b big">Both</p><p>Longer paragraph that follows the heading.</p><p id=p2 class=big>Big paragraph</p><p id=p3>plain text</p>`,
			m("p1", F, "p2", C, "p3", I)},
		{"list", `<ul id=e1><li>a</li></ul><ul id=e2><p>x</p></ul><ol id=e3><li>a</li><script></script><template></template></ol>`, m("e1", P, "e2", F, "e3", P)},
		{"listitem", `<ul><li id=e1>a</li></ul><div><li id=e2>b</li></div><div role=list><li id=e4 role=listitem>c</li></div>`, m("e1", P, "e2", F, "e4", P)},
		{"definition-list", `<dl id=e1><dt>a</dt><dd>b</dd></dl><dl id=e2><p>x</p></dl><dl id=e3><dt>x</dt><dd>y</dd><div><dt>z</dt><dd>w</dd></div></dl><dl id=e4><dt>only</dt></dl>`,
			m("e1", P, "e2", F, "e3", P, "e4", F)},
		{"dlitem", `<dl><dt id=e1>a</dt></dl><div><dt id=e3>b</dt></div><dl><div><dt id=e5>c</dt></div></dl>`, m("e1", P, "e3", F, "e5", P)},
		{"skip-link", `<a id=e1 href="#c1">s</a><a id=e2 href="#none">s</a><a id=e3 href="#c3">s</a><div id=c1>x</div><div id=c3 style="display:none">y</div>`,
			m("e1", P, "e2", F, "e3", C)},
		{"hidden-content", `<main><div id=h1 style="display:none">text <span id=c>x</span></div><div id=h4 style="display:none"></div><img id=h5 src=x alt="" style="display:none"><div id=v>shown</div></main>`,
			m("h1", C, "c", P, "h4", P, "h5", C, "v", P)},
		{"server-side-image-map", `<a href=/m><img id=e1 src=a alt=m ismap></a><img id=e3 src=c alt=n ismap>`, m("e1", C, "e3", C)},
		{"focus-order-semantics", `<div id=e1 tabindex=0>x</div><div id=e2 tabindex=0 role=button>y</div><button id=e3>z</button>`, m("e1", F, "e2", P)},
		{"aria-allowed-role", `<a id=e1 href=#x role=button>l</a><li id=e2 role=button>i</li><button id=e3 role=link>b</button><div id=e4 role=button>d</div><h2 id=e5 role=button>h</h2>`,
			m("e1", P, "e2", F, "e3", P, "e4", P, "e5", F)},
		{"aria-text", `<span id=e1 role=text>plain</span><span id=e2 role=text>has <a href=#x>a link</a></span>`, m("e1", P, "e2", F)},
		{"aria-braille-equivalent", `<div id=e1 role=img aria-braillelabel=b>x</div><button id=e2 aria-label=Save aria-braillelabel=sv>x</button>`, m("e1", C, "e2", P)},
		{"aria-tab-name", `<div role=tablist aria-label=t><div id=e1 role=tab></div><div id=e2 role=tab>Two</div></div>`, m("e1", F, "e2", P)},
		{"label-title-only", `<input id=e1 title=Name><input id=e2 aria-label=Name title=Hint><label for=e3>N</label><input id=e3 title=Hint>`, m("e1", F, "e2", P, "e3", P)},
		{"form-field-multiple-labels", `<label for=e1>One</label><label for=e1>Two</label><input id=e1><label for=e2>S</label><input id=e2>`, m("e1", C, "e2", P)},
		{"image-redundant-alt", `<a href=/x>Logo <img id=e1 src=a alt=Logo></a><a href=/y>Home <img id=e3 src=c alt="House icon"></a><span><img id=e5 src=d alt=Span> Span</span>`,
			m("e1", F, "e3", P, "e5", P)},
		{"scope-attr-valid", `<table><tr><th id=e1 scope=col>a</th><th id=e2 scope=diagonal>b</th></tr><tr><td id=e4 scope=col>d</td><td id=e5>e</td></tr></table>`,
			m("e1", P, "e2", F, "e4", F)},
		{"table-duplicate-name", `<table id=e1 summary="Sales"><caption>Sales</caption><tr><td>a</td></tr></table><table id=e2 summary=Other><caption>Sales</caption><tr><td>a</td></tr></table>`,
			m("e1", F, "e2", P)},
		{"table-fake-caption", `<table id=e1><tr><td colspan=2>Caption</td></tr><tr><th>a</th><th>b</th></tr></table><table id=e2><caption>Real</caption><tr><th>a</th><th>b</th></tr><tr><td>1</td><td>2</td></tr></table>`,
			m("e1", F, "e2", P)},
		{"td-has-header", `<table id=t1><tr><th>h</th><th>h</th><th>h</th></tr><tr><td>1</td><td>2</td><td>3</td></tr><tr><td>1</td><td>2</td><td>3</td></tr></table>` +
			`<table id=t2><tr><td>1</td><td>2</td><td>3</td></tr><tr><td>1</td><td>2</td><td>3</td></tr><tr><td>1</td><td>2</td><td>3</td></tr></table>`, m("t1", P, "t2", F)},
		{"empty-table-header", `<table><tr><th id=e1></th><th id=e2>Name</th></tr><tr><td>a</td><td>b</td></tr></table>`, m("e1", F, "e2", P)},
		{"region", `<main><p>m</p></main><div id=o><p id=op>out</p></div><div id=ok role=region aria-label=r><p>in</p></div>`, m("o", F, "op", P, "ok", P)},
		{"target-size", `<button id=a>x</button>`, m("a", C)},
	}
	for _, c := range cases {
		t.Run(c.rule, func(t *testing.T) {
			got := byID(t, c.rule, c.html)
			for id, want := range c.want {
				g, ok := got[id]
				if !ok {
					g = I
				}
				if g != want {
					t.Errorf("%s: element %s is %v, want %v", c.rule, id, g, want)
				}
			}
		})
	}
}

func TestPageLevelStructureRules(t *testing.T) {
	for _, c := range []struct {
		rule, html string
		want       validation.Outcome
	}{
		{"landmark-one-main", `<main>x</main>`, P},
		{"landmark-one-main", `<p>x</p>`, F},
		{"page-has-heading-one", `<h1>x</h1>`, P},
		{"page-has-heading-one", `<div role=heading aria-level=1>x</div>`, P},
		{"page-has-heading-one", `<h2>x</h2>`, F},
		{"region", `<main><p>x</p></main>`, P},
	} {
		if got := outcome(t, c.rule, c.html); got != c.want {
			t.Errorf("%s on %s: %v, want %v", c.rule, c.html, got, c.want)
		}
	}
}

// Fixes: the tabindex fix is offered only when zero keeps the focus order,
// scope-attr-valid removes an invalid value on a th and nothing else.
func TestSuggestedFixes(t *testing.T) {
	fix := func(rule, src string) (int, string) {
		t.Helper()
		doc := parse(t, src)
		rep, err := validation.Check(doc, validation.WithRuleIDs(rule))
		if err != nil {
			t.Fatal(err)
		}
		edits := rep.SuggestedEdits()
		if len(edits) == 0 {
			return 0, src
		}
		res := onehtml.Rewrite(doc, edits)
		if !res.Applied() {
			t.Fatalf("edits did not apply: %v", res.Reasons)
		}
		return len(edits), string(res.Document)
	}
	if n, out := fix("tabindex", `<button tabindex="5">x</button><p>y</p>`); n != 1 || !strings.Contains(out, `tabindex="0"`) {
		t.Errorf("tabindex fix: %d %s", n, out)
	}
	if n, _ := fix("tabindex", `<button tabindex="2">a</button><button tabindex="1">b</button>`); n != 0 {
		t.Errorf("tabindex fix offered although zero would reorder: %d", n)
	}
	if n, out := fix("scope-attr-valid", `<table><tr><th scope="diagonal">a</th><td scope="col">b</td></tr></table>`); n != 1 || strings.Contains(out, "diagonal") || !strings.Contains(out, `<td scope="col">`) {
		t.Errorf("scope fix: %d %s", n, out)
	}
}

// The suggested edits of a report are one envelope that replays to the same
// bytes the edits make directly, and each result points into it.
func TestSuggestedEditEnvelope(t *testing.T) {
	src := `<!doctype html><html lang=en><head><title>t</title></head><body aria-hidden="true"><p>x</p></body></html>`
	doc := parse(t, src)
	rep, _ := validation.Check(doc, validation.WithRuleIDs("aria-hidden-body"))
	file := rep.SuggestedEditFile()
	if len(file.Edits) != 1 || file.Edits[0].Op != "removeAttribute" {
		t.Fatalf("envelope: %+v", file.Edits)
	}
	direct := onehtml.Rewrite(doc, rep.SuggestedEdits())
	replayed := onehtml.Replay(doc, file)
	if !replayed.Applied() || !bytes.Equal(direct.Document, replayed.Document) {
		t.Errorf("replay: %v\n%s\n%s", replayed.Reasons, direct.Document, replayed.Document)
	}
	var buf bytes.Buffer
	if err := rep.WriteJSON(&buf); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Results []struct {
			Suggested []struct{ Edit *int }
		}
		SuggestedEdits struct{ Edits []json.RawMessage }
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.SuggestedEdits.Edits) != 1 || got.Results[0].Suggested[0].Edit == nil || *got.Results[0].Suggested[0].Edit != 0 {
		t.Errorf("native export: %s", buf.String())
	}
}

// A re-check after an edit gives what a fresh check of the edited page gives.
func TestRecheckEqualsFreshCheck(t *testing.T) {
	src := `<!doctype html><html lang=en><head><title>t</title></head><body><img id=a src=x><button id=b></button><ul><li>x</li></ul></body></html>`
	doc := parse(t, src)
	c, err := validation.New()
	if err != nil {
		t.Fatal(err)
	}
	prev, err := c.Check(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}
	img, _ := doc.Select("#a")
	next, cs, err := doc.Apply(onehtml.SetAttribute(img[0], "alt", "logo"))
	if err != nil {
		t.Fatal(err)
	}
	re, err := c.Recheck(context.Background(), prev, cs)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := c.Check(context.Background(), next)
	if err != nil {
		t.Fatal(err)
	}
	summary := func(r *validation.Report) string {
		var sb strings.Builder
		for _, res := range r.Results {
			sb.WriteString(res.RuleID + " " + res.Outcome.String() + " " + res.Target.Name() + "\n")
		}
		return sb.String()
	}
	if summary(re) != summary(fresh) {
		t.Errorf("recheck differs from a fresh check:\n%s\nvs\n%s", summary(re), summary(fresh))
	}
	if info := re.Recheck(); info == nil || info.Incremental || info.FullRunReason == "" {
		t.Errorf("recheck info: %+v", info)
	}
	if prev.Recheck() != nil {
		t.Error("a plain report has recheck info")
	}
	if _, err := c.Recheck(context.Background(), fresh, cs); err == nil {
		t.Error("Recheck accepted a report of another document")
	}
}

// SARIF columns count characters of the decoded file, whatever its encoding,
// and a lone CR ends a line.
func TestSARIFRegions(t *testing.T) {
	region := func(doc []byte) map[string]any {
		t.Helper()
		d, err := onehtml.ParseBytes(doc)
		if err != nil {
			t.Fatal(err)
		}
		rep, _ := validation.Check(d, validation.WithRuleIDs("image-alt"))
		var buf bytes.Buffer
		if err := rep.WriteSARIF(&buf); err != nil {
			t.Fatal(err)
		}
		var s struct {
			Runs []struct {
				Results []struct {
					Locations []struct {
						PhysicalLocation struct{ Region map[string]any }
					}
				}
			}
		}
		if err := json.Unmarshal(buf.Bytes(), &s); err != nil {
			t.Fatal(err)
		}
		return s.Runs[0].Results[0].Locations[0].PhysicalLocation.Region
	}
	r := region([]byte("<!doctype html>\r<body>\r  <img src=x>\r</body>"))
	if r["startLine"] != float64(3) || r["startColumn"] != float64(3) {
		t.Errorf("lone CR lines: %v", r)
	}
	r = region([]byte("\xef\xbb\xbf<img src=x>"))
	if r["startLine"] != float64(1) || r["startColumn"] != float64(1) || r["byteOffset"] != float64(3) {
		t.Errorf("after a BOM: %v", r)
	}
}
