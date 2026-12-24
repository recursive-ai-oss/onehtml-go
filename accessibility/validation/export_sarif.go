package validation

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"recursiveai.org/go/onehtml"
)

// lineIndex maps byte offsets of the source to SARIF lines and columns. It
// works on the document as decoded, so columns count the characters of the
// file whatever its encoding: UTF-16 code units, a byte order mark and the
// escape sequences of ISO-2022-JP counting as none (SARIF 3.30.5, 3.30.6).
type lineIndex struct {
	d      *onehtml.Document
	text   []byte
	starts []int // offsets in text where lines begin; lines end at LF, CR LF or a lone CR
	// units[i] is the number of UTF-16 code units before the character at
	// offset i*unitsEvery, so that a column on a long line is not counted from
	// the line's start.
	units []int
}

const unitsEvery = 256

// unitsBefore counts the UTF-16 code units of the characters that begin
// before offset t.
func (li *lineIndex) unitsBefore(t int) int {
	i := t / unitsEvery
	n := li.units[i]
	for _, c := range li.text[i*unitsEvery : t] {
		n += unitsOf(c)
	}
	return n
}

// unitsOf is the number of UTF-16 code units a UTF-8 byte begins.
func unitsOf(c byte) int {
	switch {
	case c&0xc0 == 0x80:
		return 0
	case c >= 0xf0:
		return 2
	}
	return 1
}

func newLineIndex(d *onehtml.Document) *lineIndex {
	li := &lineIndex{d: d, text: d.Text(), starts: []int{0}}
	for i := 0; i < len(li.text); i++ {
		switch li.text[i] {
		case '\n':
			li.starts = append(li.starts, i+1)
		case '\r':
			if i+1 < len(li.text) && li.text[i+1] == '\n' {
				i++
			}
			li.starts = append(li.starts, i+1)
		}
	}
	li.units = make([]int, 1, len(li.text)/unitsEvery+1)
	n := 0
	for i, c := range li.text {
		n += unitsOf(c)
		if (i+1)%unitsEvery == 0 {
			li.units = append(li.units, n)
		}
	}
	return li
}

// textOffset returns the smallest offset of the decoded text whose source
// offset is at least off.
func (li *lineIndex) textOffset(off int) int {
	return sort.Search(len(li.text), func(t int) bool { return li.d.SourceOffset(t) >= off })
}

// pos returns the 1-based line and column of a byte offset of the source.
func (li *lineIndex) pos(off int) (line, col int) {
	t := li.textOffset(off)
	line = sort.Search(len(li.starts), func(i int) bool { return li.starts[i] > t })
	return line, 1 + li.unitsBefore(t) - li.unitsBefore(li.starts[line-1])
}

// snippet returns the decoded text of a byte range of the source, cut to max
// characters.
func (li *lineIndex) snippet(start, end, max int) string {
	s, e := li.textOffset(start), li.textOffset(end)
	t := string(li.text[s:e])
	if n := utf8.RuneCountInString(t); n > max {
		i := 0
		for k := range t {
			if i == max {
				t = t[:k]
				break
			}
			i++
		}
	}
	return t
}

func sources(i *Info) []map[string]any {
	out := []map[string]any{}
	for _, s := range i.Sources {
		out = append(out, map[string]any{"kind": s.Kind.String(), "id": s.ID})
	}
	return out
}

// uriReference percent-encodes what a URI reference may not contain (RFC
// 3986), leaving every character that is legal, including existing escapes.
func uriReference(u string) string {
	var b strings.Builder
	for i := 0; i < len(u); i++ {
		c := u[i]
		legal := c > ' ' && c < 0x7f && !strings.ContainsRune("\"<>\\^`{|}", rune(c))
		if legal {
			b.WriteByte(c)
		} else {
			b.WriteString("%" + strings.ToUpper(hex.EncodeToString([]byte{c})))
		}
	}
	return b.String()
}

func sarifLevel(i Impact) string {
	switch i {
	case Critical, Serious:
		return "error"
	case Moderate:
		return "warning"
	}
	return "note"
}

func sarifRank(i Impact) int { return [...]int{30, 50, 70, 90}[i&3] }

func actURL(id string) string { return "https://act-rules.github.io/rules/" + id }

func helpURI(i *Info) string {
	for _, s := range i.Sources {
		if s.Kind == SourceACT {
			return actURL(s.ID)
		}
	}
	return axeHelpURL(i)
}

func understandingURL(c Criterion) string {
	return "https://www.w3.org/WAI/WCAG22/Understanding/" + lower(strings.ReplaceAll(strings.ReplaceAll(c.Name, " ", "-"), "(", ""))
}

// maxFixWork bounds the bytes of document one export rewrites for fixes.
const maxFixWork = 128 << 20

// WriteSARIF writes the report as SARIF 2.1.0. Failed results are kind fail
// with a level from the rule's impact; cantTell results are kind review with
// level none and a rank from the impact (SARIF allows a level other than none
// only on failures; filter on kind as well as level). Passed and inapplicable
// results are written only on request. A result's location is the byte range
// of its target's start tag with line and column members; a suggested edit
// becomes a fix whose replacement is read from running the edit.
// A fix is made by rewriting the document, so results past 128 MiB of such
// rewrites (suggestions times document size) carry no fixes.
func (r *Report) WriteSARIF(w io.Writer, options ...ExportOption) error {
	if r == nil || r.Document == nil {
		return ErrNoDocument
	}
	opts := newExportConfig(options)
	li := newLineIndex(r.Document)
	uri := opts.uri(r)
	ruleIndex := map[string]int{}
	var rules []map[string]any
	taxa := map[string]Criterion{}
	for _, info := range r.Rules {
		for _, n := range info.Criteria {
			if c, ok := LookupCriterion(n); ok {
				taxa[n] = c
			}
		}
	}
	var nums []string
	for n := range taxa {
		nums = append(nums, n)
	}
	sortNumbers(nums)
	taxonIndex := map[string]int{}
	for i, n := range nums {
		taxonIndex[n] = i
	}
	for i, info := range r.Rules {
		ruleIndex[info.ID] = i
		var rels []map[string]any
		var crit []map[string]any
		for _, n := range info.Criteria {
			if c, ok := LookupCriterion(n); ok {
				rels = append(rels, map[string]any{"target": map[string]any{"id": n, "index": taxonIndex[n], "toolComponent": map[string]any{"name": "WCAG"}}, "kinds": []string{"relevant"}})
				crit = append(crit, map[string]any{"number": n, "level": c.Level.String(), "version": c.Introduced.String()})
			}
		}
		full := info.Description
		if len(info.Criteria) == 0 {
			full += " Best practice: no success criterion requires it."
		} else {
			var parts []string
			for _, n := range info.Criteria {
				if c, ok := LookupCriterion(n); ok {
					parts = append(parts, c.Number+" "+c.Name+" (level "+c.Level.String()+", WCAG "+c.Introduced.String()+")")
				}
			}
			full += " Relevant to " + strings.Join(parts, "; ") + "."
		}
		if info.Needs == NeedsFacts {
			full += " Needs rendered facts to decide some cases."
		}
		help := info.Help
		if info.Fix != "" {
			help += " Suggested edit: " + info.Fix + "."
		} else if info.NoFixReason != "" {
			help += " No suggested edit: " + info.NoFixReason + "."
		}
		rule := map[string]any{
			"id": info.ID, "name": info.ID,
			"shortDescription":     map[string]any{"text": info.Description},
			"fullDescription":      map[string]any{"text": full},
			"help":                 map[string]any{"text": help},
			"defaultConfiguration": map[string]any{"enabled": true, "level": sarifLevel(info.Impact), "rank": sarifRank(info.Impact)},
			"properties": map[string]any{"tags": info.AllTags(), "impact": info.Impact.String(), "bestPractice": info.BestPractice(),
				"needs": info.Needs.String(), "sources": sources(info), "criteria": nonNilMaps(crit),
				"fix": nilIfEmpty(info.Fix), "noFixReason": nilIfEmpty(info.NoFixReason)},
		}
		if h := helpURI(info); h != "" {
			rule["helpUri"] = h
		}
		if rels != nil {
			rule["relationships"] = rels
		}
		rules = append(rules, rule)
	}
	var taxList []map[string]any
	for _, n := range nums {
		c := taxa[n]
		t := map[string]any{"id": n, "name": c.Name, "helpUri": understandingURL(c),
			"properties": map[string]any{"level": c.Level.String(), "introducedIn": c.Introduced.String()}}
		if c.Removed != 0 {
			t["properties"].(map[string]any)["removedIn"] = c.Removed.String()
		}
		taxList = append(taxList, t)
	}
	fixWork := 0
	var results []map[string]any
	for _, res := range r.Results {
		kind, level := "fail", sarifLevel(res.Rule.Impact)
		switch res.Outcome {
		case Passed:
			if !opts.passed {
				continue
			}
			kind, level = "pass", "none"
		case CantTell:
			kind, level = "review", "none"
		case Inapplicable:
			if !opts.inapplicable {
				continue
			}
			kind, level = "notApplicable", "none"
		}
		out := map[string]any{"ruleId": res.RuleID, "ruleIndex": ruleIndex[res.RuleID], "kind": kind, "level": level,
			"message": map[string]any{"text": res.Message}}
		if res.Outcome == Failed || res.Outcome == CantTell {
			out["rank"] = sarifRank(res.Rule.Impact)
		}
		if _, s, e, ok := r.startTag(res, 1<<30); ok {
			text := li.snippet(s, e, opts.maxHTML())
			sl, sc := li.pos(s)
			el, ec := li.pos(e)
			out["locations"] = []map[string]any{{"physicalLocation": map[string]any{
				"artifactLocation": map[string]any{"uri": uri, "index": 0},
				"region": map[string]any{"byteOffset": s, "byteLength": e - s, "startLine": sl, "startColumn": sc, "endLine": el, "endColumn": ec,
					"snippet": map[string]any{"text": text}}}}}
		}
		props := map[string]any{"outcome": outcomeName(res), "blocksTask": res.BlocksTask, "taskImpactReason": nilIfEmpty(res.TaskReason),
			"cssOnly": res.CSSOnly, "factsUsed": nonNil(res.FactsUsed), "factsMissing": nonNil(res.FactsMissing)}
		fs := []map[string]any{}
		for _, f := range res.Findings {
			m := map[string]any{}
			if f.Attribute != "" {
				m["attribute"] = f.Attribute
			}
			if f.Value != "" {
				m["value"] = f.Value
			}
			if f.Message != "" {
				m["message"] = f.Message
			}
			fs = append(fs, m)
		}
		props["findings"] = fs
		if res.Target.Valid() {
			el := res.Target
			kindName, tag := "element", ""
			if !el.IsElement() {
				kindName, tag = "text", "#text"
				el = el.Parent()
			} else {
				tag = el.Name()
			}
			loc := r.locatorOf(res)
			props["locator"] = nilIfEmpty(loc)
			fq := loc
			if fq == "" {
				fq = tag
			}
			if locs, ok := out["locations"].([]map[string]any); ok {
				locs[0]["logicalLocations"] = []map[string]any{{"name": tag, "fullyQualifiedName": fq, "kind": kindName}}
			}
			key := loc
			if key == "" {
				if sp := el.StartTagSpan(); sp.Valid() {
					key = strconv.Itoa(sp.Start)
				}
			}
			sum := sha256.Sum256([]byte(res.RuleID + "\n" + key))
			out["partialFingerprints"] = map[string]any{"onehtml/v1": hex.EncodeToString(sum[:])[:32]}
		}
		out["properties"] = props
		var fixes []map[string]any
		for _, s := range res.Suggested {
			// Each fix is read off a rewrite of the whole document.
			if fixWork += len(r.Document.Source()) + 1; fixWork > maxFixWork {
				break
			}
			rep, ok := r.replacementFor(s.Edit)
			if !ok {
				continue
			}
			sl, sc := li.pos(rep.Start)
			el, ec := li.pos(rep.End)
			repl := map[string]any{"deletedRegion": map[string]any{"byteOffset": rep.Start, "byteLength": rep.End - rep.Start,
				"startLine": sl, "startColumn": sc, "endLine": el, "endColumn": ec}}
			if len(rep.Text) > 0 {
				// Bytes that are not UTF-8 text in a UTF-8 or ASCII document, or any
				// inserted bytes in another encoding, are carried as binary: the
				// decoded characters would not be the bytes the document needs.
				if r.textFixes() && utf8.Valid(rep.Text) {
					repl["insertedContent"] = map[string]any{"text": string(rep.Text)}
				} else {
					repl["insertedContent"] = map[string]any{"binary": base64.StdEncoding.EncodeToString(rep.Text)}
				}
			}
			fixes = append(fixes, map[string]any{"description": map[string]any{"text": s.Description},
				"artifactChanges": []map[string]any{{"artifactLocation": map[string]any{"uri": uri, "index": 0}, "replacements": []map[string]any{repl}}}})
		}
		if fixes != nil {
			out["fixes"] = fixes
		}
		results = append(results, out)
	}
	run := map[string]any{
		"tool": map[string]any{"driver": map[string]any{"name": "onehtml-validation", "version": ToolVersion, "semanticVersion": ToolVersion,
			"informationUri": "https://recursiveai.org/onehtml", "rules": rules}},
		"artifacts": []map[string]any{{"location": map[string]any{"uri": uri}, "mimeType": "text/html", "length": len(r.Document.Source()),
			"sourceLanguage": "html", "encoding": r.Document.Encoding(), "hashes": map[string]any{"sha-256": r.sha()}}},
		"columnKind":  "utf16CodeUnits",
		"invocations": []map[string]any{{"executionSuccessful": true}},
		"results":     nonNilMaps(results),
		"properties":  map[string]any{"exportVersion": 1, "profile": profileName(r), "cssOnly": r.cssOnly()},
	}
	if len(taxList) > 0 {
		run["taxonomies"] = []map[string]any{{"name": "WCAG", "organization": "W3C", "version": "2.2", "isComprehensive": false, "taxa": taxList}}
	}
	if r.LimitReached {
		run["invocations"] = []map[string]any{{"executionSuccessful": true, "toolExecutionNotifications": []map[string]any{
			{"level": "warning", "message": map[string]any{"text": "A rule dropped results at the per-rule limit."}, "descriptor": map[string]any{"id": "limit-reached"}}}}}
	}
	doc := map[string]any{"$schema": "https://json.schemastore.org/sarif-2.1.0.json", "version": "2.1.0", "runs": []any{run}}
	return writeJSON(w, doc, opts.indented)
}

// textFixes reports whether inserted bytes can be written as SARIF text: the
// document's encoding is UTF-8, so the bytes are the characters.
func (r *Report) textFixes() bool {
	return r.Document.Encoding() == "UTF-8"
}

func (r *Report) cssOnly() bool {
	sc := r.StyleContext
	return sc.Focus.Valid() || sc.Hover.Valid() || sc.Active.Valid() || sc.TargetFragment != ""
}

func profileName(r *Report) any {
	if r.Profile == nil {
		return nil
	}
	return r.Profile.Name
}

func nonNilMaps(m []map[string]any) []map[string]any {
	if m == nil {
		return []map[string]any{}
	}
	return m
}

// WriteEARL writes the ACT implementation report: JSON-LD with one EARL
// assertion for each result of a rule that has an ACT source, against that
// ACT rule. Rules that cover several ACT rules by aspect are split by it.
// Inapplicable results are written as earl:inapplicable assertions without a
// pointer.
func (r *Report) WriteEARL(w io.Writer, options ...ExportOption) error {
	if r == nil || r.Document == nil {
		return ErrNoDocument
	}
	opts := newExportConfig(options)
	uri := opts.uri(r)
	type m = map[string]any
	var graph []m
	for _, res := range r.Results {
		for _, s := range res.Rule.Sources {
			if s.Kind != SourceACT || (res.Outcome != Inapplicable && s.Aspect != res.Aspect) {
				continue
			}
			result := m{"@type": "TestResult", "outcome": "earl:" + res.Outcome.String(), "info": res.Message}
			if res.Target.Valid() {
				if _, st, e, ok := r.startTag(res, 1<<30); ok {
					ptr := m{"@type": "ptr:ByteOffsetPointer", "ptr:offset": st, "ptr:length": e - st}
					if loc := r.locatorOf(res); loc != "" {
						result["pointer"] = []m{{"@type": "ptr:CSSSelectorPointer", "ptr:expression": loc}, ptr}
					} else {
						result["pointer"] = ptr
					}
				}
			}
			graph = append(graph, m{"@type": "Assertion",
				"assertedBy": m{"@type": "Assertor", "@id": "https://recursiveai.org/onehtml/validation", "dct:title": "onehtml-validation " + ToolVersion},
				"subject":    m{"@type": []string{"TestSubject", "WebPage"}, "source": uri},
				"test":       m{"@type": "TestCase", "@id": actURL(s.ID)},
				"mode":       "earl:automatic", "result": result})
		}
	}
	doc := m{"@context": m{"@vocab": "http://www.w3.org/ns/earl#", "earl": "http://www.w3.org/ns/earl#",
		"dct": "http://purl.org/dc/terms/", "ptr": "http://www.w3.org/2009/pointers#"},
		"@graph": graph}
	if graph == nil {
		doc["@graph"] = []m{}
	}
	return writeJSON(w, doc, opts.indented)
}
