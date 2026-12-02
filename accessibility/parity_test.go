package accessibility_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

func buildTree(t *testing.T, html string, opts ...accessibility.Option) (*onehtml.Document, *accessibility.AXTree) {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := accessibility.Tree(doc, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return doc, tree
}

func elemByID(t *testing.T, doc *onehtml.Document, id string) onehtml.Node {
	t.Helper()
	for n := range doc.Root().Descendants() {
		if v, ok := n.Get("id"); ok && v == id {
			return n
		}
	}
	t.Fatalf("no element #%s", id)
	return onehtml.Node{}
}

func TestURLProperty(t *testing.T) {
	doc, tree := buildTree(t, `<base href="/z/"><a id=a href="q?x=1 2#f">l</a><a id=b href="//[::1]:80/">l</a>`,
		accessibility.WithBaseURL("http://Example.com/x/y"))
	for id, want := range map[string]string{"a": "http://example.com/z/q?x=1%202#f", "b": "http://[::1]/"} {
		n, _ := tree.NodeFor(elemByID(t, doc, id))
		p, ok := n.Property("url")
		if !ok || p.Str != want {
			t.Errorf("#%s url = %q, %v; want %q", id, p.Str, ok, want)
		}
	}
	nl := tree.NavigationLists()
	if len(nl.Links) != 2 || nl.Links[0].URL != "http://example.com/z/q?x=1%202#f" {
		t.Errorf("link URL: %+v", nl.Links)
	}
}

func TestRelationsFocusHidden(t *testing.T) {
	doc, tree := buildTree(t, `<input id=a aria-labelledby="l2 nope l1 l2" tabindex=2><i id=l1>1</i><b id=l2 hidden>2</b>
<div aria-hidden=true><button id=b>b</button></div><p id=c style="visibility:hidden">x</p><a id=d href=x>d</a>`)
	n, ok := tree.NodeFor(elemByID(t, doc, "a"))
	if !ok {
		t.Fatal("no node")
	}
	rels := n.Relations()
	if len(rels) != 1 || rels[0].Kind != "labelledby" || len(rels[0].Targets) != 2 || rels[0].Broken[0] != "nope" {
		t.Errorf("relations: %+v", rels)
	}
	if f := n.Focus(); !f.Focusable || !f.Tabbable || f.TabIndex != 2 || f.SequentialIndex != 0 {
		t.Errorf("focus: %+v", f)
	}
	var order []string
	for el := range tree.FocusOrder() {
		order = append(order, el.Name())
	}
	if strings.Join(order, ",") != "input,button,a" {
		t.Errorf("focus order %v", order)
	}
	h := tree.Hidden(elemByID(t, doc, "b"))
	if len(h.Reasons) != 1 || h.Reasons[0] != "aria-hidden" || !h.Inherited || !h.Origin.Valid() {
		t.Errorf("hidden: %+v", h)
	}
	if h := tree.Hidden(elemByID(t, doc, "c")); len(h.Reasons) != 1 || h.Reasons[0] != "visibility-hidden" || h.Inherited {
		t.Errorf("hidden: %+v", h)
	}
	var kinds []string
	for _, d := range tree.Diagnostics() {
		kinds = append(kinds, d.Kind)
	}
	if strings.Join(kinds, ",") != "role,focusable-under-aria-hidden" {
		t.Errorf("diagnostics %v", kinds)
	}
	if o := n.RoleOrigin(); o != accessibility.RoleImplicit {
		t.Errorf("origin %q", o)
	}
}

func TestLimitsAndContext(t *testing.T) {
	doc, tree := buildTree(t, `<style>@media (max-width:500px){#a{display:none}}</style><button id=a>0123456789</button>`,
		accessibility.WithMaxNameLength(4))
	if name := tree.Name(elemByID(t, doc, "a")); name != "0123" || !tree.LimitReached() {
		t.Errorf("name %q, limit %v", name, tree.LimitReached())
	}
	_, tree = buildTree(t, `<style>@media (max-width:500px){#a{display:none}}</style><button id=a>x</button>`)
	narrow := tree.WithContext(onehtml.StyleContext{ViewportWidth: 400, ViewportHeight: 800})
	n, _ := narrow.NodeFor(elemByID(t, narrow.Document(), "a"))
	if n.Valid() && !n.Ignored() {
		t.Error("the button should be hidden at 400px")
	}
	if n, _ := tree.NodeFor(elemByID(t, tree.Document(), "a")); !n.Valid() || n.Ignored() {
		t.Error("the original tree must be unchanged")
	}
}

func TestRoleLayer(t *testing.T) {
	doc, tree := buildTree(t, `<div id=a role="bogus widget button" aria-checked=true aria-live=loud>x</div><section id=s>x</section>
<button id=b role=presentation>x</button><input id=c type=checkbox required role=checkbox>`)
	r := tree.ElementRole(elemByID(t, doc, "a"))
	var got []string
	for _, d := range r.Diagnostics {
		got = append(got, d.Kind+":"+d.Attribute)
	}
	want := "invalid-role-token:role,abstract-role:role,unsupported-attribute:aria-checked,invalid-attribute-value:aria-live"
	if r.Explicit != "button" || strings.Join(got, ",") != want {
		t.Errorf("explicit %q diagnostics %v", r.Explicit, got)
	}
	if r := tree.ElementRole(elemByID(t, doc, "s")); r.Role != "generic" || r.RoleWhenNamed != "region" {
		t.Errorf("section: %+v", r)
	}
	if r := tree.ElementRole(elemByID(t, doc, "s"), accessibility.WithHasAccessibleName(true)); r.Role != "region" {
		t.Errorf("named section: %+v", r)
	}
	if r := tree.ElementRole(elemByID(t, doc, "b")); r.Origin != accessibility.RoleConflictResolved || r.Role != "button" {
		t.Errorf("presentational button: %+v", r)
	}
	if r := tree.ElementRole(elemByID(t, doc, "c")); len(r.Diagnostics) != 0 || len(r.ImplicitProperties) != 1 {
		t.Errorf("checkbox: %+v", r)
	}
	if r := tree.ElementRole(onehtml.Node{}); r.Role != "" {
		t.Errorf("zero node: %+v", r)
	}
}

// The export is valid JSON with parents and children naming each other.
func TestWriteChromeJSON(t *testing.T) {
	_, tree := buildTree(t, `<h1 aria-label=T>x</h1><input aria-label=n aria-describedby=d required><p id=d>D</p>`)
	var buf bytes.Buffer
	if err := tree.WriteChromeJSON(&buf); err != nil {
		t.Fatal(err)
	}
	var out struct {
		Schema string `json:"schema"`
		Nodes  []struct {
			NodeID   string   `json:"nodeId"`
			ParentID string   `json:"parentId"`
			ChildIDs []string `json:"childIds"`
			Role     struct{ Value string }
		} `json:"nodes"`
	}
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("%v\n%s", err, buf.String())
	}
	if out.Schema != accessibility.ExportSchema || out.Nodes[0].Role.Value != "RootWebArea" || len(out.Nodes) != tree.Len() {
		t.Errorf("export: %s", buf.String())
	}
	parents := map[string]string{}
	for _, n := range out.Nodes {
		for _, c := range n.ChildIDs {
			parents[c] = n.NodeID
		}
	}
	for _, n := range out.Nodes[1:] {
		if parents[n.NodeID] != n.ParentID {
			t.Errorf("node %s: parent %q, listed under %q", n.NodeID, n.ParentID, parents[n.NodeID])
		}
	}
	var again bytes.Buffer
	_ = tree.WriteChromeJSON(&again, accessibility.WithIndent(true))
	if !strings.Contains(again.String(), "\n  ") {
		t.Error("indent option ignored")
	}
}

const factsSnap = `{"documents":[{"documentURL":0,"title":5,"contentWidth":800,"contentHeight":600,
 "nodes":{"parentIndex":[-1,0,1,1,3],"nodeType":[9,1,1,1,3],"nodeName":[0,1,2,3,4],"nodeValue":[-1,-1,-1,-1,6],"backendNodeId":[1,2,3,4,5],
  "attributes":[[],[],[],[7,8],[]],"isClickable":{"index":[3]}},
 "layout":{"nodeIndex":[1,3],"styles":[[],[]],"bounds":[[0,0,800,600],[1,2,30,40]],"text":[-1,-1]},
 "textBoxes":{"layoutIndex":[]}}],
 "strings":["#document","HTML","HEAD","BODY","#text","t","hi","id","x"]}`

func TestFactsMapAndSamples(t *testing.T) {
	f, err := accessibility.ParseFacts([]byte(factsSnap), nil)
	if err != nil {
		t.Fatal(err)
	}
	if d := f.Documents(); len(d) != 1 || d[0].NodeCount != 5 || d[0].Title != "t" {
		t.Errorf("documents %+v", d)
	}
	doc, _ := onehtml.ParseBytes([]byte(`<body id=x>hi`))
	m, err := f.Map(doc)
	if err != nil {
		t.Fatal(err)
	}
	body := elemByID(t, doc, "x")
	nf, _ := m.Node(body)
	if !nf.HasLayout || !nf.Clickable || nf.BorderBox != [4]float64{1, 2, 30, 40} {
		t.Errorf("body facts %+v", nf)
	}
	bs, err := accessibility.ParseBackgroundSamples([]byte(`{"format":"onehtml-background-samples","version":1,"samples":[{"backendNodeId":4,"median":"#0369"},{"backendNodeId":99,"median":"#fff"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	m2, applied, unmatched, err := m.WithBackgroundSamples(bs)
	if err != nil || applied != 1 || unmatched != 1 {
		t.Fatalf("%v %d %d", err, applied, unmatched)
	}
	if nf, _ := m2.Node(body); nf.Background == nil || nf.Background.Median.A != 0.6 || nf.Background.P5 != nf.Background.Median {
		t.Errorf("background %+v", nf.Background)
	}
	if nf, _ := m.Node(body); nf.Background != nil {
		t.Error("WithBackgroundSamples changed the receiver")
	}
	// Refusals.
	for html, reason := range map[string]string{
		`<body id=x>hi<p>`:    "node-count-mismatch",
		`<body id=y>hi`:       "attribute-mismatch",
		`<body id=x>ho`:       "text-mismatch",
		`<head></head><body>`: "node-count-mismatch",
	} {
		d, _ := onehtml.ParseBytes([]byte(html))
		_, err := f.Map(d)
		var fe *accessibility.FactsError
		if !errors.As(err, &fe) || fe.Reason != reason || !errors.Is(err, accessibility.ErrFacts) {
			t.Errorf("%s: err = %v, want refusal %s", html, err, reason)
		}
	}
	if _, err := f.Map(doc, accessibility.WithDocumentIndex(3)); err == nil {
		t.Error("document index out of range accepted")
	}
	if _, err := f.Map(doc, accessibility.WithAttributeCheck(accessibility.AttrNone)); err != nil {
		t.Error(err)
	}
	if _, _, _, err := m.WithBackgroundSamples(mustSamples(t, `{"format":"onehtml-background-samples","version":1,"viewport":{"width":1,"height":1},"samples":[]}`)); err == nil {
		t.Error("samples from another viewport accepted")
	}
}

func mustSamples(t *testing.T, s string) *accessibility.BackgroundSamples {
	t.Helper()
	bs, err := accessibility.ParseBackgroundSamples([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return bs
}

func TestFactsLimitsAndFormat(t *testing.T) {
	_, err := accessibility.ParseFacts([]byte(factsSnap), nil, accessibility.WithFactsLimits(accessibility.FactsLimits{MaxNodes: 2}))
	var fe *accessibility.FactsError
	if !errors.As(err, &fe) || fe.Kind != "limit" || !strings.HasPrefix(err.Error(), "maxNodes:") || !errors.Is(err, onehtml.ErrLimit) {
		t.Errorf("limit error: %v", err)
	}
	_, err = accessibility.ParseFacts([]byte(factsSnap), nil, accessibility.WithFactsLimits(accessibility.FactsLimits{MaxDocuments: -1}))
	if !errors.As(err, &fe) || fe.Limit != "maxDocuments" {
		t.Errorf("negative limit: %v", err)
	}
	deep := strings.Repeat("[", 100) + strings.Repeat("]", 100)
	if _, err := accessibility.ParseFacts([]byte(deep), nil); !errors.As(err, &fe) || fe.Limit != "maxJsonDepth" {
		t.Errorf("depth: %v", err)
	}
	for name, s := range map[string]string{
		"odd attributes": strings.Replace(factsSnap, `[7,8],[]]`, `[7],[]]`, 1),
		"bad string":     strings.Replace(factsSnap, `[-1,-1,-1,-1,6]`, `[-1,-1,-1,-1,60]`, 1),
		"late parent":    strings.Replace(factsSnap, `[-1,0,1,1,3]`, `[-1,0,1,4,3]`, 1),
		"method":         `{"format":{"method":"getSnapshot"},"snapshot":` + factsSnap + `}`,
	} {
		if _, err := accessibility.ParseFacts([]byte(s), nil); !errors.As(err, &fe) || fe.Kind != "format" {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestFactsFromBoxes(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<p id=a>hi</p><div id=b>gone</div>`))
	a, b := elemByID(t, doc, "a"), elemByID(t, doc, "b")
	facts, err := accessibility.FactsFromBoxes(doc, []accessibility.BoxFact{{Element: a, BorderBox: [4]float64{0, 0, 10, 10}}})
	if err != nil {
		t.Fatal(err)
	}
	tree, err := accessibility.Tree(doc, accessibility.WithFacts(facts))
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := tree.NodeFor(a); !ok || n.Ignored() {
		t.Error("the drawn paragraph must be in the tree")
	}
	if n, ok := tree.NodeFor(b); ok && !n.Ignored() {
		t.Error("an element with no box is not drawn")
	}
}

func TestReadingText(t *testing.T) {
	_, tree := buildTree(t, `<ul><li>a</li></ul>`)
	got := tree.ReadingView().Text()
	if !strings.HasSuffix(got, "\n") || strings.Count(got, "\n") != tree.ReadingView().Len() || strings.Contains(got, "T ") {
		t.Errorf("text %q", got)
	}
}

func FuzzBackgroundSamples(f *testing.F) {
	f.Add([]byte(`{"format":"onehtml-background-samples","version":1,"samples":[{"snapshotNode":0,"median":"rgba(1,2,3,.5)"}]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		bs, err := accessibility.ParseBackgroundSamples(b)
		if (bs == nil) == (err == nil) {
			t.Fatalf("value %v with error %v", bs, err)
		}
	})
}

// Any snapshot that parses maps onto a page or is refused, and a tree built
// with it never panics.
func FuzzFactsMap(f *testing.F) {
	f.Add([]byte(factsSnap))
	doc, _ := onehtml.ParseBytes([]byte(`<body id=x>hi`))
	f.Fuzz(func(t *testing.T, b []byte) {
		facts, err := accessibility.ParseFacts(b, nil)
		if err != nil {
			return
		}
		if m, err := facts.Map(doc, accessibility.WithAttributeCheck(accessibility.AttrNone)); err == nil {
			for n := range doc.Root().Descendants() {
				m.Node(n)
			}
		}
		_, _ = accessibility.Tree(doc, accessibility.WithFacts(facts))
	})
}

func BenchmarkWriteChromeJSON(b *testing.B) {
	doc, _ := onehtml.ParseBytes([]byte(strings.Repeat(`<div><h2>Title</h2><p>Some <a href="/x">link</a> text</p><input aria-label=n required></div>`, 300)))
	tree, _ := accessibility.Tree(doc)
	var buf bytes.Buffer
	b.ReportAllocs()
	for b.Loop() {
		buf.Reset()
		if err := tree.WriteChromeJSON(&buf); err != nil {
			b.Fatal(err)
		}
	}
	b.SetBytes(int64(buf.Len()))
}

func BenchmarkElementRole(b *testing.B) {
	doc, _ := onehtml.ParseBytes([]byte(strings.Repeat(`<div role=button aria-pressed=true aria-label=x>y</div>`, 500)))
	tree, _ := accessibility.Tree(doc)
	b.ReportAllocs()
	for b.Loop() {
		for n := range doc.Root().Descendants() {
			if n.IsElement() {
				tree.ElementRole(n)
			}
		}
	}
}

// outline lists a node and its drawn descendants, one "role name" per line,
// indented by depth; ignored nodes are skipped but their children kept.
func outline(n accessibility.Node, depth int, sb *strings.Builder) {
	for c := range n.Children() {
		d := depth
		if !c.Ignored() {
			sb.WriteString(strings.Repeat(" ", depth) + c.Role())
			if c.Name() != "" {
				sb.WriteString(" " + c.Name())
			}
			sb.WriteString("\n")
			d++
		}
		outline(c, d, sb)
	}
}

func TestControlShadowNodes(t *testing.T) {
	const page = `<input id=d type=date value="2020-06-15" aria-label=d>` +
		`<input id=r type=date readonly aria-label=r>` +
		`<input id=m type=month value="2020-07" aria-label=m>` +
		`<meter id=mt value=1></meter>` +
		`<svg id=s></svg><textarea id=ta aria-label=ta>a
b</textarea>`
	doc, _ := onehtml.ParseBytes([]byte(page))
	var boxes []accessibility.BoxFact
	for n := range doc.Root().Descendants() {
		if n.IsElement() {
			boxes = append(boxes, accessibility.BoxFact{Element: n, BorderBox: [4]float64{0, 0, 10, 10}})
		}
	}
	facts, err := accessibility.FactsFromBoxes(doc, boxes)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := accessibility.Tree(doc, accessibility.WithFacts(facts))
	if err != nil {
		t.Fatal(err)
	}
	get := func(id string) string {
		n, ok := tree.NodeFor(elemByID(t, doc, id))
		if !ok {
			return "<none>"
		}
		var sb strings.Builder
		outline(n, 0, &sb)
		return sb.String()
	}
	if got := get("d"); !strings.Contains(got, "StaticText 06") || !strings.Contains(got, "StaticText 2020") || !strings.Contains(got, "button Show date picker") {
		t.Errorf("date fields:\n%s", got)
	}
	if got := get("r"); strings.Contains(got, "\nbutton ") {
		t.Errorf("a read-only date has no picker button:\n%s", got)
	}
	if got := get("m"); !strings.Contains(got, "StaticText July") || !strings.Contains(got, "Show month picker") {
		t.Errorf("month:\n%s", got)
	}
	if got := get("mt"); got != "generic\n generic\n" {
		t.Errorf("meter:\n%s", got)
	}
	if got := get("ta"); !strings.Contains(got, "LineBreak") {
		t.Errorf("textarea lines:\n%s", got)
	}
	if n, ok := tree.NodeFor(elemByID(t, doc, "s")); ok && !n.Ignored() {
		t.Error("an empty svg is left out")
	}
}
