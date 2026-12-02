package onehtml

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// checkRewrite makes the edits with Rewrite and with the snapshot editor and
// holds the first to the second: the output must be the input with exactly
// the reported ranges replaced, and parsing it must give the tree the editor
// built. It returns the result and whether every edit applied.
func checkRewrite(t testing.TB, d *Document, edits []Edit) (*RewriteResult, bool) {
	t.Helper()
	res := Rewrite(d, edits)
	if len(res.Outcomes) != len(edits) || len(res.Reasons) != len(edits) {
		t.Fatalf("%d outcomes, %d reasons for %d edits", len(res.Outcomes), len(res.Reasons), len(edits))
	}
	if !res.Applied() {
		if res.Document != nil {
			t.Fatalf("output written though not every edit applied: %v", res.Outcomes)
		}
		return res, false
	}
	sheetOps := false
	for _, e := range edits {
		sheetOps = sheetOps || isSheetOp(e.op)
	}
	var want *Document // the snapshot editor does not make stylesheet edits
	if !sheetOps {
		var err error
		if want, _, err = d.Apply(edits...); err != nil {
			t.Fatalf("Rewrite applied edits that Apply refuses: %v", err)
		}
	}
	var rebuilt []byte
	pos := 0
	for _, r := range res.Ranges {
		if r.Old.Start < pos || r.Old.End < r.Old.Start || r.Old.End > len(d.Source()) {
			t.Fatalf("bad range %+v after %d", r.Old, pos)
		}
		rebuilt = append(rebuilt, d.Source()[pos:r.Old.Start]...)
		rebuilt = append(rebuilt, r.New...)
		pos = r.Old.End
	}
	rebuilt = append(rebuilt, d.Source()[pos:]...)
	if !bytes.Equal(rebuilt, res.Document) {
		t.Fatalf("output is not the input with the reported ranges replaced\n got %q\nwant %q", res.Document, rebuilt)
	}
	got, err := ParseBytes(res.Document, WithEncoding(d.Encoding()), WithLimits(Limits{MaxDepth: -1, MaxNodes: -1, MaxInputBytes: -1}))
	if err != nil {
		t.Fatalf("output does not parse: %v", err)
	}
	if want != nil && treeSig(got) != treeSig(want) {
		t.Fatalf("output parses to a different tree\n out %q\n got  %s\n want %s", res.Document, got.Root().InnerHTML(), want.Root().InnerHTML())
	}
	return res, true
}

func parse(t testing.TB, s string, opts ...ParseOption) *Document {
	t.Helper()
	d, err := ParseBytes([]byte(s), opts...)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestRewriteKeepsUntouchedBytes(t *testing.T) {
	// Odd quoting, case, entities and a comment must survive around the edit.
	src := "<!DOCTYPE html>\r\n<P  ID = 'a'   Class=x>caf&eacute; &amp; <!-- note --><B>b</B></P >\r\n<p id=q>tail</p>"
	d := parse(t, src)
	p := byID(t, d, "q")
	res, ok := checkRewrite(t, d, []Edit{SetAttribute(p, "title", "t")})
	if !ok {
		t.Fatalf("%v %v", res.Outcomes, res.Reasons)
	}
	if got, want := string(res.Document), strings.Replace(src, "<p id=q>", `<p id=q title='t'>`, 1); got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
	if len(res.Ranges) != 1 || res.Ranges[0].Level != 0 {
		t.Errorf("ranges %+v", res.Ranges)
	}
	// With no edits the input comes back unchanged.
	res = Rewrite(d, nil)
	if !bytes.Equal(res.Document, []byte(src)) || len(res.Ranges) != 0 {
		t.Errorf("no edits changed the bytes: %q", res.Document)
	}
}

func TestRewriteEveryOperation(t *testing.T) {
	const page = `<div id=d><p id=p1 class="a b">one <i>two</i></p><p id=p2>three</p><ul id=u><li>a</li><li>b</li></ul><br id=br></div>`
	cases := []struct {
		name string
		edit func(t *testing.T, d *Document) Edit
		want string
	}{
		{"setAttribute new", func(t *testing.T, d *Document) Edit { return SetAttribute(byID(t, d, "p2"), "lang", "en") }, `<p id=p2 lang="en">three</p>`},
		{"setAttribute existing keeps quotes", func(t *testing.T, d *Document) Edit { return SetAttribute(byID(t, d, "p1"), "class", "c") }, `<p id=p1 class="c">`},
		{"removeAttribute", func(t *testing.T, d *Document) Edit { return RemoveAttribute(byID(t, d, "p1"), "class") }, `<p id=p1>one`},
		{"replaceText on text", func(t *testing.T, d *Document) Edit { return ReplaceText(byID(t, d, "p2").FirstChild(), "a<b") }, `<p id=p2>a&lt;b</p>`},
		{"replaceText on element", func(t *testing.T, d *Document) Edit { return ReplaceText(byID(t, d, "p1"), "X") }, `<p id=p1 class="a b">X</p>`},
		{"insertBefore", func(t *testing.T, d *Document) Edit { return InsertHTMLBefore(byID(t, d, "p2"), "<hr>") }, `<hr><p id=p2>`},
		{"insertAfter", func(t *testing.T, d *Document) Edit { return InsertHTMLAfter(byID(t, d, "p2"), "<hr>") }, `three</p><hr>`},
		{"prepend", func(t *testing.T, d *Document) Edit { return PrependHTML(byID(t, d, "u"), "<li>z</li>") }, `<ul id=u><li>z</li><li>a`},
		{"append", func(t *testing.T, d *Document) Edit { return AppendHTML(byID(t, d, "u"), "<li>z</li>") }, `<li>b</li><li>z</li></ul>`},
		{"wrap", func(t *testing.T, d *Document) Edit { return WrapHTML(byID(t, d, "p2"), 1, "<section>") }, `<section><p id=p2>three</p></section>`},
		{"unwrap", func(t *testing.T, d *Document) Edit { return Unwrap(byID(t, d, "u")) }, `<li>a</li><li>b</li><br id=br>`},
		{"replace", func(t *testing.T, d *Document) Edit { return ReplaceWithHTML(byID(t, d, "p2"), "<h2>x</h2>") }, `<h2>x</h2><ul`},
		{"remove", func(t *testing.T, d *Document) Edit { return RemoveNode(byID(t, d, "p2")) }, `</p><ul`},
		{"setStyle", func(t *testing.T, d *Document) Edit { return SetStyle(byID(t, d, "p2"), "color", "red", false) }, `<p id=p2 style="color: red;">`},
		{"setStyle important", func(t *testing.T, d *Document) Edit { return SetStyle(byID(t, d, "p2"), "color", "red", true) }, `color: red !important`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := parse(t, page)
			res, ok := checkRewrite(t, d, []Edit{c.edit(t, d)})
			if !ok {
				t.Fatalf("not applied: %v %v", res.Outcomes, res.Reasons)
			}
			if !strings.Contains(string(res.Document), c.want) {
				t.Errorf("output %q lacks %q", res.Document, c.want)
			}
		})
	}
}

func TestReplaceTextElementReplacesAllChildren(t *testing.T) {
	// The family's editing text: "all its children become one text node".
	d := parse(t, `<p id=a>x<b>y</b><!--c--></p><p id=e><b></b></p><p id=v></p>`)
	res, ok := checkRewrite(t, d, []Edit{
		ReplaceText(byID(t, d, "a"), "T"),
		ReplaceText(byID(t, d, "e"), "U"),
		ReplaceText(byID(t, d, "v"), "V"),
	})
	if !ok {
		t.Fatal(res.Reasons)
	}
	if got, want := string(res.Document), `<p id=a>T</p><p id=e>U</p><p id=v>V</p>`; got != want {
		t.Errorf("got %q want %q", got, want)
	}
	// Empty text removes the children.
	d = parse(t, `<p id=a>x<b>y</b></p>`)
	res, _ = checkRewrite(t, d, []Edit{ReplaceText(byID(t, d, "a"), "")})
	if string(res.Document) != `<p id=a></p>` {
		t.Errorf("got %q", res.Document)
	}
}

func TestRewriteSeveralEditsAtOnce(t *testing.T) {
	d := parse(t, `<p id=a>1</p><p id=b>2</p><p id=c>3</p>`)
	res, ok := checkRewrite(t, d, []Edit{
		SetAttribute(byID(t, d, "a"), "x", "1"),
		AppendHTML(byID(t, d, "b"), "<i>i</i>"),
		RemoveNode(byID(t, d, "c")),
	})
	if !ok {
		t.Fatal(res.Reasons)
	}
	if got, want := string(res.Document), `<p id=a x="1">1</p><p id=b>2<i>i</i></p>`; got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestRewriteInvalidEditsApplyNothing(t *testing.T) {
	d := parse(t, `<p id=a>1</p><br id=b><p id=c>3</p>`)
	res := Rewrite(d, []Edit{
		SetAttribute(byID(t, d, "a"), "x", "1"),
		AppendHTML(byID(t, d, "b"), "<i></i>"), // a void element has no content
		SetAttribute(byID(t, d, "c"), "bad name", "1"),
	})
	want := []EditOutcome{EditNotAttempted, EditInvalid, EditInvalid}
	for i := range want {
		if res.Outcomes[i] != want[i] {
			t.Errorf("edit %d: %s (%s), want %s", i, res.Outcomes[i], res.Reasons[i], want[i])
		}
	}
	if res.Document != nil || res.Applied() {
		t.Errorf("a transaction with a failed edit wrote output")
	}
}

func TestRewriteUnencodableCharacter(t *testing.T) {
	// windows-1252 has no U+4E2D. In text it is written as a character
	// reference; in raw text, where references are not decoded, the edit is
	// invalid rather than silently mangled.
	d := parse(t, "<p id=a>caf\xe9</p><script id=s>x</script>", WithEncoding("windows-1252"))
	res, ok := checkRewrite(t, d, []Edit{ReplaceText(byID(t, d, "a"), "\u4e2d")})
	if !ok || !strings.Contains(string(res.Document), "<p id=a>&#x4E2D;</p>") {
		t.Fatalf("%q %v", res.Document, res.Reasons)
	}
	res = Rewrite(d, []Edit{ReplaceText(byID(t, d, "s"), "\u4e2d")})
	if res.Outcomes[0] != EditInvalid || res.Document != nil {
		t.Fatalf("%v %v", res.Outcomes, res.Reasons)
	}
	// A character the encoding has is written in its bytes, and the rest of
	// the document is untouched.
	res, ok = checkRewrite(t, d, []Edit{ReplaceText(byID(t, d, "a"), "na\u00efve")})
	if !ok || !strings.HasPrefix(string(res.Document), "<p id=a>na\xefve</p>") {
		t.Fatalf("%q %v", res.Document, res.Reasons)
	}
	// In an attribute value an unencodable character becomes a reference.
	res, ok = checkRewrite(t, d, []Edit{SetAttribute(byID(t, d, "a"), "title", "\u4e2d")})
	if !ok || !strings.Contains(string(res.Document), "&#x4E2D;") {
		t.Fatalf("%q %v", res.Document, res.Reasons)
	}
}

func TestRewriteWidensWhenAnEditCannotBeSplicedExactly(t *testing.T) {
	// Removing the misnested <b> splits the formatting around it, so the bytes
	// of the edit alone do not parse to the expected tree; the enclosing div is
	// rewritten from the expected tree and the range says so.
	d := parse(t, `<div><b id=t>a<i>b</b>c</i></div>`)
	res, ok := checkRewrite(t, d, []Edit{RemoveNode(byID(t, d, "t"))})
	if !ok {
		t.Fatalf("%v %v", res.Outcomes, res.Reasons)
	}
	if len(res.Ranges) != 1 || res.Ranges[0].Level != 1 || string(res.Document) != `<div><i>c</i></div>` {
		t.Errorf("%q %+v", res.Document, res.Ranges)
	}
	// An edit that no enclosing element can express is reported, and nothing
	// is written: a paragraph cannot contain a paragraph.
	d = parse(t, `<p id=t>a</p>`)
	res = Rewrite(d, []Edit{AppendHTML(byID(t, d, "t"), "<p>b</p>")})
	if res.Outcomes[0] != EditFailed || res.Document != nil || res.Reasons[0] == "" {
		t.Errorf("%v %v", res.Outcomes, res.Reasons)
	}
}

func TestStylesheetEdits(t *testing.T) {
	const css = "/* top */\na { color: red; margin:0 }\n@media print { b { x: y } }\n"
	ss, err := ParseStylesheet([]byte(css), WithSheetName("main.css"))
	if err != nil {
		t.Fatal(err)
	}
	var rules []Rule
	for r := range ss.Rules() {
		rules = append(rules, r)
	}
	if len(rules) < 2 || rules[0].Selector() != "a" {
		t.Fatalf("rules %+v", rules)
	}
	check := func(name string, e Edit, want string) {
		t.Helper()
		res := Rewrite(nil, []Edit{e})
		if !res.Applied() {
			t.Fatalf("%s: %v %v", name, res.Outcomes, res.Reasons)
		}
		if got := string(res.Sheets[ss]); got != want {
			t.Errorf("%s:\n got %q\nwant %q", name, got, want)
		}
	}
	check("set existing", SetDeclaration(rules[0], "color", "blue", false), strings.Replace(css, "color: red", "color: blue", 1))
	check("remove", RemoveDeclaration(rules[0], "margin"), "/* top */\na { color: red; }\n@media print { b { x: y } }\n")
	check("append rule", AppendRule(ss, "i{}"), css+"i{}\n")
	check("remove rule", RemoveRule(rules[0]), "/* top */\n@media print { b { x: y } }\n")
	// The sheet that was read is not modified.
	if string(ss.Bytes()) != css {
		t.Error("Rewrite modified the stylesheet it was given")
	}
	// Two edits that change the same text cannot both apply.
	res := Rewrite(nil, []Edit{RemoveRule(rules[0]), SetDeclaration(rules[0], "color", "blue", false)})
	if res.Applied() {
		t.Errorf("conflicting edits applied: %v", res.Outcomes)
	}
}

func TestInlineStyleEdits(t *testing.T) {
	d := parse(t, `<p id=a style="color:red;margin:0">x</p><style>p { color: red }</style>`)
	res, ok := checkRewrite(t, d, []Edit{RemoveStyle(byID(t, d, "a"), "margin")})
	if !ok || !strings.Contains(string(res.Document), `style="color:red;"`) {
		t.Fatalf("%q %v", res.Document, res.Reasons)
	}
	// A rule of a <style> element is edited in place, nothing else moves.
	var r Rule
	for x := range d.Stylesheets()[0].Rules() {
		r = x
	}
	res, ok = checkRewrite(t, d, []Edit{SetDeclaration(r, "color", "blue", false)})
	if !ok || !strings.HasSuffix(string(res.Document), `<style>p { color: blue }</style>`) {
		t.Fatalf("%q %v", res.Document, res.Reasons)
	}
}

func TestReadEditFile(t *testing.T) {
	const ok = `{"format":"onehtml-edits","version":1,"document":{"url":"u"},"edits":[` +
		`{"op":"setAttribute","target":{"locator":"p"},"name":"a","value":"","meta":{"k":[1]}},` +
		`{"op":"insertRule","after":{"kind":"rule","sheet":"s","selector":"a","atRules":[],"index":0}, "css":"b{}","extra":1}]}`
	f, err := ReadEditFile([]byte("\xef\xbb\xbf" + ok))
	if err != nil {
		t.Fatal(err)
	}
	if f.Document == nil || f.Document.URL != "u" || len(f.Edits) != 2 {
		t.Fatalf("%+v", f)
	}
	e := f.Edits[0]
	if e.Op != "setAttribute" || !e.Has(MemberName) || !e.Has(MemberValue) || e.Has(MemberText) || e.Value != "" {
		t.Errorf("edit 0: %+v", e)
	}
	if string(e.Meta) != `{"k":[1]}` {
		t.Errorf("meta %q", e.Meta)
	}
	if f.Edits[1].After == nil || f.Edits[1].After.Kind != "rule" {
		t.Errorf("edit 1: %+v", f.Edits[1])
	}
	// Writing and reading again keeps everything the file said.
	f2, err := ReadEditFile(MarshalEditFile(f))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(MarshalEditFile(f), MarshalEditFile(f2)) {
		t.Errorf("round trip differs:\n%s\n%s", MarshalEditFile(f), MarshalEditFile(f2))
	}
	// Duplicate members keep the last one.
	f, err = ReadEditFile([]byte(`{"format":"onehtml-edits","version":1,"edits":[{"op":"remove","op":"unwrap"}]}`))
	if err != nil || f.Edits[0].Op != "unwrap" {
		t.Errorf("duplicates: %v %+v", err, f)
	}
}

func TestReadEditFileRefusals(t *testing.T) {
	bad := map[string]string{
		"empty":          ``,
		"array":          `[]`,
		"format":         `{"format":"x","version":1}`,
		"version":        `{"format":"onehtml-edits","version":2}`,
		"version string": `{"format":"onehtml-edits","version":"1"}`,
		"trailing":       `{"format":"onehtml-edits","version":1} x`,
		"edit not obj":   `{"format":"onehtml-edits","version":1,"edits":[1]}`,
		"edits not arr":  `{"format":"onehtml-edits","version":1,"edits":{}}`,
	}
	for name, in := range bad {
		_, err := ReadEditFile([]byte(in))
		var fe *FormatError
		if !errors.As(err, &fe) || !errors.Is(err, ErrEditFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
	deep := `{"format":"onehtml-edits","version":1,"x":` + strings.Repeat("[", 100) + strings.Repeat("]", 100) + `}`
	if _, err := ReadEditFile([]byte(deep)); !errors.Is(err, ErrLimit) {
		t.Errorf("deep nesting: %v", err)
	}
	if _, err := ReadEditFile([]byte(`{"format":"onehtml-edits","version":1,"edits":[{},{}]}`), WithEditLimits(EditLimits{MaxEdits: 1})); !errors.Is(err, ErrLimit) {
		t.Errorf("edit count: %v", err)
	}
	if _, err := ReadEditFile([]byte(`{"format":"onehtml-edits","version":1}`), WithEditLimits(EditLimits{MaxBytes: 5})); !errors.Is(err, ErrLimit) {
		t.Errorf("size: %v", err)
	}
}

// savedFor builds the envelope an application would save for the edits made
// against d: targets with locators, fingerprints and anchors.
func replayFile(t *testing.T, s string) *EditFile {
	t.Helper()
	f, err := ReadEditFile([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestReplayOutcomes(t *testing.T) {
	const page = `<p id=a class=k>one</p><p class=k>two</p><div id=gone>x</div>`
	envelope := func(edit string) string {
		return `{"format":"onehtml-edits","version":1,"edits":[` + edit + `]}`
	}
	d := parse(t, page)
	idx := NewLocatorIndex(d)
	loc, _ := idx.Locator(byID(t, d, "a"))
	if loc == "" {
		t.Fatal("no locator")
	}
	tg, _ := idx.Target(byID(t, d, "a"))
	tgJSON := string(MarshalEditFile(&EditFile{Edits: []SavedEdit{{Op: "remove", Target: tg}}}))
	tgJSON = tgJSON[strings.Index(tgJSON, `"target":`)+len(`"target":`):]
	tgJSON = tgJSON[:strings.Index(tgJSON, `}}`)+2]
	good := `{"op":"setAttribute","target":` + tgJSON + `,"name":"t","value":"1"}`
	cases := []struct {
		name, edit string
		want       EditOutcome
	}{
		{"applied", good, EditApplied},
		{"stale: no match", `{"op":"remove","target":{"locator":"#nothing"}}`, EditStale},
		{"ambiguous", `{"op":"remove","target":{"locator":".k"}}`, EditAmbiguous},
		{"stale fingerprint", `{"op":"remove","target":{"locator":"#a","fingerprint":{"tag":"span"}}}`, EditStale},
		{"unknown op", `{"op":"explode","target":{"locator":"#a"}}`, EditInvalid},
		{"missing op", `{"target":{"locator":"#a"}}`, EditInvalid},
		{"missing member", `{"op":"setAttribute","target":{"locator":"#a"},"value":"1"}`, EditInvalid},
		{"bad locator", `{"op":"remove","target":{"locator":"p["}}`, EditInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := parse(t, page)
			res := Replay(d, replayFile(t, envelope(c.edit)))
			if res.Outcomes[0] != c.want {
				t.Fatalf("%s (%s), want %s", res.Outcomes[0], res.Reasons[0], c.want)
			}
			if c.want == EditApplied {
				if !strings.Contains(string(res.Document), `<p id=a class=k t="1">`) {
					t.Errorf("output %q", res.Document)
				}
			} else if res.Document != nil {
				t.Error("a failed transaction wrote a document")
			}
		})
	}
	// One bad edit leaves the good ones notAttempted.
	res := Replay(d, replayFile(t, envelope(good+`,{"op":"remove","target":{"locator":"#nothing"}}`)))
	if res.Outcomes[0] != EditNotAttempted || res.Outcomes[1] != EditStale {
		t.Errorf("%v", res.Outcomes)
	}
}

func TestReplayAnchorAndLocator(t *testing.T) {
	d := parse(t, `<p id=a>one</p><p id=b>two</p>`)
	a := byID(t, d, "a")
	tg, ok := NewLocatorIndex(d).Target(a)
	if !ok || tg.Anchor == nil || tg.Fingerprint == nil {
		t.Fatalf("target %+v", tg)
	}
	f := &EditFile{Edits: []SavedEdit{{Op: "remove", Target: tg}}}
	res := Replay(d, f)
	if !res.Applied() || string(res.Document) != `<p id=b>two</p>` {
		t.Fatalf("%v %v %q", res.Outcomes, res.Reasons, res.Document)
	}
	// The same envelope against a document that changed after it was saved
	// finds the element by its locator and fingerprint, and refuses when the
	// element is not what was saved.
	moved := parse(t, `<hr><p id=a>one</p><p id=b>two</p>`)
	if res := Replay(moved, f); !res.Applied() || string(res.Document) != `<hr><p id=b>two</p>` {
		t.Errorf("moved: %v %v %q", res.Outcomes, res.Reasons, res.Document)
	}
	changed := parse(t, `<p id=a>different</p><p id=b>two</p>`)
	if res := Replay(changed, f); res.Outcomes[0] != EditStale {
		t.Errorf("changed: %v %v", res.Outcomes, res.Reasons)
	}
}

func TestReplayStylesheets(t *testing.T) {
	ss, err := ParseStylesheet([]byte("a{color:red}\nb{x:y}\n"), WithSheetName("site.css"))
	if err != nil {
		t.Fatal(err)
	}
	var first Rule
	for r := range ss.Rules() {
		first = r
		break
	}
	tg := first.Target()
	f := &EditFile{Edits: []SavedEdit{{Op: "setDeclaration", Target: tg, Property: "color", Value: "blue"}}}
	f.Edits[0].Set(MemberProperty | MemberValue)
	res := Replay(nil, f, WithSheets(ss))
	if !res.Applied() {
		t.Fatalf("%v %v", res.Outcomes, res.Reasons)
	}
	if got := string(res.Sheets["site.css"]); got != "a{color:blue}\nb{x:y}\n" {
		t.Errorf("sheet %q", got)
	}
	// A rule whose declarations changed since the envelope was saved is stale.
	ss2, _ := ParseStylesheet([]byte("a{color:green}\nb{x:y}\n"), WithSheetName("site.css"))
	if res := Replay(nil, f, WithSheets(ss2)); res.Outcomes[0] != EditStale {
		t.Errorf("%v %v", res.Outcomes, res.Reasons)
	}
	// A sheet that was not supplied is stale too.
	if res := Replay(nil, f); res.Outcomes[0] == EditApplied {
		t.Errorf("missing sheet applied")
	}
}

func TestStylesheetCharset(t *testing.T) {
	// A legacy-encoded sheet is read in its encoding and written back in it.
	src := []byte("a{content:\"caf\xe9\"}")
	ss, err := ParseStylesheet(src, WithSheetName("l.css"), WithSheetCharset("windows-1252"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ss.Text(), "café") {
		t.Errorf("text %q", ss.Text())
	}
	var r Rule
	for x := range ss.Rules() {
		r = x
	}
	res := Rewrite(nil, []Edit{SetDeclaration(r, "color", "red", false)})
	if !res.Applied() || !bytes.HasPrefix(res.Sheets[ss], []byte("a{content:\"caf\xe9\"")) {
		t.Fatalf("%q %v", res.Sheets[ss], res.Reasons)
	}
	// Text the encoding cannot hold fails the edit.
	res = Rewrite(nil, []Edit{SetDeclaration(r, "content", "\"\u4e2d\"", false)})
	if res.Outcomes[0] != EditFailed || res.Sheets != nil && res.Sheets[ss] != nil {
		t.Errorf("%v %v", res.Outcomes, res.Reasons)
	}
}

func TestRewritePrependIntoPreAndTextarea(t *testing.T) {
	// The parser drops a line feed right after <pre> and <textarea>; text
	// added in front must go after it, or the dropped line feed would come
	// back as content.
	d := parse(t, "<textarea id=t>\nx</textarea><pre id=p>\n  y</pre>")
	res, ok := checkRewrite(t, d, []Edit{PrependHTML(byID(t, d, "t"), "q"), PrependHTML(byID(t, d, "p"), "z")})
	if !ok || string(res.Document) != "<textarea id=t>\nqx</textarea><pre id=p>\nz  y</pre>" {
		t.Fatalf("%q %v", res.Document, res.Reasons)
	}
}

func TestReadEditFileNoLimits(t *testing.T) {
	// A negative limit removes the bound; it must not overflow.
	in := `{"format":"onehtml-edits","version":1,"edits":[{"op":"remove","target":{"locator":"p"}}]}`
	if _, err := ReadEditFile([]byte(in), WithEditLimits(EditLimits{MaxEdits: -1, MaxString: -1, MaxMeta: -1, MaxDepth: -1, MaxBytes: -1})); err != nil {
		t.Fatal(err)
	}
}
