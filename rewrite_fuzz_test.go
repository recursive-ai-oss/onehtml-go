package onehtml

import (
	"math/rand"
	"testing"
)

var fuzzProps = []string{"color", "margin", "--x", "COLOR"}

// rewriteScript turns three bytes per edit into an edit of the page's nodes.
func rewriteScript(d *Document, script []byte) []Edit {
	ids := reachable(d)
	var sheetRules []Rule
	for _, s := range d.Stylesheets() {
		for r := range s.Rules() {
			sheetRules = append(sheetRules, r)
		}
	}
	var edits []Edit
	for i := 0; i+2 < len(script) && len(edits) < 6; i += 3 {
		n := Node{d, ids[int(script[i+1])%len(ids)]}
		sel := int(script[i+2])
		switch script[i] % 14 {
		case 0:
			edits = append(edits, SetAttribute(n, fuzzNames[sel%len(fuzzNames)], fuzzValues[(sel/7)%len(fuzzValues)]))
		case 1:
			edits = append(edits, RemoveAttribute(n, fuzzNames[sel%len(fuzzNames)]))
		case 2:
			edits = append(edits, ReplaceText(n, fuzzValues[sel%len(fuzzValues)]))
		case 3:
			edits = append(edits, InsertHTMLBefore(n, fuzzHTML[sel%len(fuzzHTML)]))
		case 4:
			edits = append(edits, InsertHTMLAfter(n, fuzzHTML[sel%len(fuzzHTML)]))
		case 5:
			edits = append(edits, PrependHTML(n, fuzzHTML[sel%len(fuzzHTML)]))
		case 6:
			edits = append(edits, AppendHTML(n, fuzzHTML[sel%len(fuzzHTML)]))
		case 7:
			edits = append(edits, WrapHTML(n, 1+sel%3, "<"+[]string{"div", "section", "span", "b"}[sel%4]+">"))
		case 8:
			edits = append(edits, Unwrap(n))
		case 9:
			edits = append(edits, ReplaceWithHTML(n, fuzzHTML[sel%len(fuzzHTML)]))
		case 10:
			edits = append(edits, RemoveNode(n))
		case 11:
			edits = append(edits, SetStyle(n, fuzzProps[sel%len(fuzzProps)], fuzzValues[(sel/7)%len(fuzzValues)], sel&1 == 0))
		case 12:
			edits = append(edits, RemoveStyle(n, fuzzProps[sel%len(fuzzProps)]))
		case 13:
			if len(sheetRules) > 0 {
				r := sheetRules[sel%len(sheetRules)]
				switch sel / 16 % 3 {
				case 0:
					edits = append(edits, SetDeclaration(r, fuzzProps[sel%len(fuzzProps)], fuzzValues[(sel/7)%len(fuzzValues)], false))
				case 1:
					edits = append(edits, RemoveDeclaration(r, fuzzProps[sel%len(fuzzProps)]))
				default:
					edits = append(edits, InsertRuleAfter(r, "i{x:y}"))
				}
			}
		}
	}
	return edits
}

func runRewriteScript(t testing.TB, page string, script []byte) {
	d, err := ParseBytes([]byte(page), WithLimits(Limits{MaxDepth: 64, MaxNodes: 2000}))
	if err != nil {
		return
	}
	before := string(d.Source())
	checkRewrite(t, d, rewriteScript(d, script))
	if string(d.Source()) != before {
		t.Fatal("Rewrite changed the document it was given")
	}
}

var rewritePages = []string{
	`<div id=a class=x><p id=p1 style="color:red">one<p>two<!--c--><template><b>t</b></template></div><style>p { color: red; margin: 0 }</style>`,
	`<table><tr><td>1<td>2</table><ul><li>a<li>b</ul><svg><g><a/></g></svg>`,
	"<!DOCTYPE html>\r\n<P ID='a'>caf&eacute; <B>b<I>c</B> d</I><textarea>\nx</textarea><script>s</script>",
}

func FuzzRewrite(f *testing.F) {
	f.Add(0, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17})
	f.Add(1, []byte{7, 3, 1, 8, 2, 0, 9, 5, 5, 6, 4, 4})
	f.Add(2, []byte{2, 4, 2, 11, 5, 9, 12, 3, 8, 13, 0, 0})
	f.Fuzz(func(t *testing.T, which int, script []byte) {
		if len(script) > 60 {
			return
		}
		runRewriteScript(t, rewritePages[(which%len(rewritePages)+len(rewritePages))%len(rewritePages)], script)
	})
}

// TestRewriteRandom runs the same checks over a fixed random sequence so they
// are exercised on every test run.
func TestRewriteRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	n := 1500
	if testing.Short() {
		n = 300
	}
	for i := 0; i < n; i++ {
		script := make([]byte, 3*(1+rng.Intn(6)))
		rng.Read(script)
		runRewriteScript(t, rewritePages[i%len(rewritePages)], script)
	}
}

func FuzzReadEditFile(f *testing.F) {
	f.Add(`{"format":"onehtml-edits","version":1,"document":{"url":"u","sha256":"sha256:00"},"edits":[{"op":"setAttribute","target":{"locator":"#a","fingerprint":{"tag":"p","attrs":{"id":"a"},"text":"t","path":"p"},"anchor":{"start":0,"end":3,"bytes":"b"}},"name":"n","value":"v","meta":{"a":[1,{}]}},{"op":"insertRule","after":{"kind":"rule","sheet":"s","selector":"a","atRules":["@media x"],"index":0,"fingerprint":{"declarations":"d"}},"css":"b{}"},{"op":"replaceText","target":{"kind":"text","parent":{"locator":"p"},"index":1},"text":"x"}]}`)
	f.Add("\xef\xbb\xbf" + `{"format":"onehtml-edits","version":1,"edits":[{},{"op":null},[],1]}`)
	f.Add(`{"format":"onehtml-edits","version":1,"edits":[{"op":"remove","target":{"locator":"p["}},{"op":"wrap","count":-1,"html":"<b>"}]}`)
	d, _ := ParseBytes([]byte(`<p id=a>x</p><style>p{color:red}</style>`))
	f.Fuzz(func(t *testing.T, in string) {
		if len(in) > 1<<16 {
			return
		}
		file, err := ReadEditFile([]byte(in), WithEditLimits(EditLimits{MaxEdits: 200, MaxString: 1 << 14}))
		if err != nil {
			if file != nil {
				t.Fatal("file returned with an error")
			}
			return
		}
		// What was read writes and reads back to the same bytes.
		out := MarshalEditFile(file)
		again, err := ReadEditFile(out, WithEditLimits(EditLimits{MaxEdits: -1, MaxString: -1, MaxMeta: -1, MaxDepth: -1, MaxBytes: -1}))
		if err != nil {
			t.Fatalf("written envelope does not read: %v\n%s", err, out)
		}
		if out2 := MarshalEditFile(again); string(out2) != string(out) {
			t.Fatalf("round trip differs:\n%s\n%s", out, out2)
		}
		// Whatever it says, replaying it must not panic, and a transaction
		// that did not apply writes nothing.
		res := Replay(d, file)
		if len(res.Outcomes) != len(file.Edits) {
			t.Fatal("outcome count")
		}
		if !res.Applied() && (res.Document != nil || res.Sheets != nil) {
			t.Fatal("output of a transaction that did not apply")
		}
	})
}
