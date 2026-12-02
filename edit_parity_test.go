package onehtml_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

func TestRewriteLimitOptions(t *testing.T) {
	d := mustParse(t, `<p id=a>x</p>`)
	p := d.Body().FirstChild()
	two := []onehtml.Edit{onehtml.SetAttribute(p, "a", "1"), onehtml.SetAttribute(p, "b", "2")}
	if r := onehtml.Rewrite(d, two, onehtml.WithMaxEdits(2)); !r.Applied() {
		t.Fatalf("at the limit: %v", r.Outcomes)
	}
	r := onehtml.Rewrite(d, two, onehtml.WithMaxEdits(1))
	if r.Applied() || r.Outcomes[0] != onehtml.EditFailed || r.Document != nil {
		t.Fatalf("over the limit: %v", r.Outcomes)
	}
	big := []onehtml.Edit{onehtml.AppendHTML(p, strings.Repeat("a", 100))}
	if r := onehtml.Rewrite(d, big, onehtml.WithMaxInsertedLength(50)); r.Applied() {
		t.Fatal("inserted length over the limit applied")
	}
	// Removing the row of a table whose tbody the parser made up cannot be
	// a local splice: the rewrite widens, which takes more than one re-parse.
	td := mustParse(t, `<table><tr id="r"><td>a</td></tr></table>`)
	var tr onehtml.Node
	for n := range td.Root().Descendants() {
		if n.Name() == "tr" {
			tr = n
		}
	}
	rm := []onehtml.Edit{onehtml.RemoveNode(tr)}
	if r := onehtml.Rewrite(td, rm, onehtml.WithMaxVerifications(1)); r.Applied() || r.Outcomes[0] != onehtml.EditFailed {
		t.Fatalf("one verification: %v", r.Outcomes)
	}
	r = onehtml.Rewrite(td, rm)
	if !r.Applied() || r.Verifications < 2 || r.Ranges[0].Level == 0 {
		t.Fatalf("default: %v verifications %d", r.Outcomes, r.Verifications)
	}
}

func TestRewriteReports(t *testing.T) {
	d := mustParse(t, `<p>a<b>x</b>c</p><style>a{b:c}</style>`)
	b := d.Body().FirstChild().FirstChild().NextSibling()
	sheet := d.Stylesheets()[0]
	var rule onehtml.Rule
	for r := range sheet.Rules() {
		rule = r
	}
	r := onehtml.Rewrite(d, []onehtml.Edit{onehtml.RemoveNode(b), onehtml.SetDeclaration(rule, "b", "d", false), onehtml.InsertRuleAfter(rule, "e{f:g}")})
	if !r.Applied() {
		t.Fatal(r.Reasons)
	}
	if r.Verifications != 1 || r.Changes == nil || r.Changes.Old != d || len(r.SheetReports) != 1 {
		t.Fatalf("report: %d %v %d", r.Verifications, r.Changes, len(r.SheetReports))
	}
	rep := r.SheetReports[0]
	if rep.Sheet.Name() != "inline:0" || len(rep.Changed) != 1 || rep.Changed[0] != 0 || len(rep.Added) != 1 || rep.Added[0] != 1 || len(rep.Removed) != 0 {
		t.Fatalf("sheet report: %+v", rep)
	}
}

func TestSetStyleKeepImportant(t *testing.T) {
	d := mustParse(t, `<p style="color: red !important">x</p>`)
	p := d.Body().FirstChild()
	keep := onehtml.Rewrite(d, []onehtml.Edit{onehtml.SetStyleKeepImportant(p, "color", "blue")})
	drop := onehtml.Rewrite(d, []onehtml.Edit{onehtml.SetStyle(p, "color", "blue", false)})
	if !strings.Contains(string(keep.Document), "blue !important") || strings.Contains(string(drop.Document), "important") {
		t.Fatalf("keep %q drop %q", keep.Document, drop.Document)
	}
}

func TestNewEditFileReplays(t *testing.T) {
	src := `<div id="a">Hello<!--c--></div><p>Para</p><style>a{b:c}</style>`
	d := mustParse(t, src)
	div := d.Body().FirstChild()
	text := div.FirstChild()
	var rule onehtml.Rule
	for r := range d.Stylesheets()[0].Rules() {
		rule = r
	}
	edits := []onehtml.Edit{
		onehtml.SetAttribute(div, "title", "t").WithMeta(json.RawMessage(` {"k": 1} `)),
		onehtml.ReplaceText(text, "Bye"),
		onehtml.SetStyleKeepImportant(div.NextSibling(), "color", "red"),
		onehtml.SetDeclaration(rule, "b", "d", true),
	}
	f, err := onehtml.NewEditFile(d, edits)
	if err != nil {
		t.Fatal(err)
	}
	if f.Document.SHA256 == "" || string(f.Edits[0].Meta) != `{"k":1}` || f.Edits[1].Target.Kind != "text" || f.Edits[1].Target.Anchor == nil {
		t.Fatalf("file: %+v", f.Edits[1].Target)
	}
	// Written and read back, the envelope replays to the bytes Rewrite gives.
	back, err := onehtml.ReadEditFile(onehtml.MarshalEditFile(f))
	if err != nil {
		t.Fatal(err)
	}
	rep := onehtml.Replay(d, back)
	want := onehtml.Rewrite(d, edits)
	if !rep.Applied() || string(rep.Document) != string(want.Document) {
		t.Fatalf("replay %v %q want %q", rep.Outcomes, rep.Document, want.Document)
	}
	if !rep.Details[0].UsedAnchor || !rep.Details[0].PathMatched || rep.Details[0].Node != div || string(rep.Details[0].Meta) != `{"k":1}` {
		t.Fatalf("detail %+v", rep.Details[0])
	}
	if rep.Details[1].Node.Valid() || rep.Rewrite == nil {
		t.Fatalf("text target detail %+v", rep.Details[1])
	}
	// The indented form is the same value.
	var a, b any
	json.Unmarshal(onehtml.MarshalEditFile(f), &a)
	ind := onehtml.MarshalEditFile(f, onehtml.WithEditFileIndent(true))
	json.Unmarshal(ind, &b)
	if !strings.Contains(string(ind), "\n  ") || !jsonEqual(a, b) {
		t.Fatal("indented form differs")
	}
	if _, err := onehtml.NewEditFile(d, []onehtml.Edit{{}}); err == nil {
		t.Fatal("the zero Edit was saved")
	}
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func TestReadEditFileRefusesInvalidUTF8(t *testing.T) {
	_, err := onehtml.ReadEditFile([]byte("{\"format\":\"onehtml-edits\",\"version\":1,\"edits\":[{\"op\":\"x\\u0041\xff\"}]}"))
	if !errors.Is(err, onehtml.ErrEditFormat) {
		t.Fatalf("got %v", err)
	}
}

func TestSelectedContentCloneIsNotEditable(t *testing.T) {
	d := mustParse(t, `<select><button><selectedcontent></selectedcontent></button><option>A</option></select>`)
	var sc onehtml.Node
	for n := range d.Root().Descendants() {
		if n.Name() == "selectedcontent" {
			sc = n
		}
	}
	r := onehtml.Rewrite(d, []onehtml.Edit{onehtml.ReplaceText(sc.FirstChild(), "B")})
	if r.Outcomes[0] != onehtml.EditInvalid {
		t.Fatalf("got %v", r.Outcomes)
	}
}

func TestLocatorHelpers(t *testing.T) {
	d := mustParse(t, `<div id=a><p>x</p><p>y</p></div>`)
	ix := onehtml.NewLocatorIndex(d)
	p := d.Body().FirstChild().FirstChild()
	if !ix.Verify(p, "div > p:nth-of-type(1)") || ix.Verify(p, "p") || ix.Verify(p, "p:") || ix.Verify(onehtml.Node{}, "p") {
		t.Fatal("Verify")
	}
	if !onehtml.IsGeneratedName("css-1x2y3z") || onehtml.IsGeneratedName("navLink") {
		t.Fatal("IsGeneratedName")
	}
	if onehtml.NormalizeText("\t a \n\u00a0b ") != "a \u00a0b" {
		t.Fatalf("%q", onehtml.NormalizeText("\t a \n\u00a0b "))
	}
	m := onehtml.ElementFingerprint(p).Compare(onehtml.ElementFingerprint(p.NextSibling()))
	if !m.TagAndAttributes || m.Text || m.Path {
		t.Fatalf("%+v", m)
	}
	if onehtml.ElementFingerprint(p).PathText != "html[1]/body[2]/div[1]/p[1]" {
		t.Fatal(onehtml.ElementFingerprint(p).PathText)
	}
}
