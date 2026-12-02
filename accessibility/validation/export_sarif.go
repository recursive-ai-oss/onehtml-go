package validation

import (
	"encoding/base64"
	"io"
	"sort"
	"strings"
	"unicode/utf8"
)

// lineIndex maps byte offsets of the source to SARIF lines and columns.
type lineIndex struct {
	src    []byte
	starts []int
	utf8   bool
}

func newLineIndex(src []byte, enc string) *lineIndex {
	li := &lineIndex{src: src, starts: []int{0}, utf8: utf8.Valid(src)}
	for i, c := range src {
		if c == '\n' {
			li.starts = append(li.starts, i+1)
		}
	}
	return li
}

// pos returns the 1-based line and column of a byte offset. Columns count
// UTF-16 code units for UTF-8 sources and bytes otherwise.
func (li *lineIndex) pos(off int) (line, col int) {
	if off > len(li.src) {
		off = len(li.src)
	}
	line = sort.Search(len(li.starts), func(i int) bool { return li.starts[i] > off })
	start := li.starts[line-1]
	if !li.utf8 {
		return line, off - start + 1
	}
	col = 1
	for _, r := range string(li.src[start:off]) {
		col++
		if r >= 0x10000 {
			col++
		}
	}
	return line, col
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

// WriteSARIF writes the report as SARIF 2.1.0. Failed results are kind fail
// with a level from the rule's impact; cantTell results are kind review with
// level none and a rank from the impact (SARIF allows a level other than none
// only on failures; filter on kind as well as level). Passed and inapplicable
// results are written only on request. A result's location is the byte range
// of its target's start tag with line and column members; a suggested edit
// becomes a fix whose replacement is read from running the edit.
func (r *Report) WriteSARIF(w io.Writer, options ...ExportOption) error {
	if r == nil || r.Document == nil {
		return ErrNoDocument
	}
	opts := newExportConfig(options)
	li := newLineIndex(r.Document.Source(), r.Document.Encoding())
	uri := opts.uri(r)
	ruleIndex := map[string]int{}
	var rules []map[string]any
	taxa := map[string]Criterion{}
	for i, info := range r.Rules {
		ruleIndex[info.ID] = i
		var rels []map[string]any
		var crit []map[string]any
		for _, n := range info.Criteria {
			if c, ok := LookupCriterion(n); ok {
				taxa[n] = c
				rels = append(rels, map[string]any{"target": map[string]any{"id": n, "toolComponent": map[string]any{"name": "WCAG"}}, "kinds": []string{"relevant"}})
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
				"needs": info.Needs.String(), "criteria": nonNilMaps(crit)},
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
	var nums []string
	for n := range taxa {
		nums = append(nums, n)
	}
	sort.Strings(nums)
	for _, n := range nums {
		c := taxa[n]
		t := map[string]any{"id": n, "name": c.Name, "helpUri": understandingURL(c),
			"properties": map[string]any{"level": c.Level.String(), "introducedIn": c.Introduced.String()}}
		if c.Removed != 0 {
			t["properties"].(map[string]any)["removedIn"] = c.Removed.String()
		}
		taxList = append(taxList, t)
	}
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
		if text, s, e, ok := r.startTag(res, opts.maxHTML()); ok {
			sl, sc := li.pos(s)
			el, ec := li.pos(e)
			out["locations"] = []map[string]any{{"physicalLocation": map[string]any{
				"artifactLocation": map[string]any{"uri": uri, "index": 0},
				"region": map[string]any{"byteOffset": s, "byteLength": e - s, "startLine": sl, "startColumn": sc, "endLine": el, "endColumn": ec,
					"snippet": map[string]any{"text": text}}}}}
		}
		props := map[string]any{"outcome": outcomeName(res)}
		if res.CSSOnly {
			props["cssOnly"] = true
		}
		out["properties"] = props
		var fixes []map[string]any
		for _, s := range res.Suggested {
			rep, ok := r.replacementFor(s.Edit)
			if !ok {
				continue
			}
			sl, sc := li.pos(rep.Start)
			el, ec := li.pos(rep.End)
			repl := map[string]any{"deletedRegion": map[string]any{"byteOffset": rep.Start, "byteLength": rep.End - rep.Start,
				"startLine": sl, "startColumn": sc, "endLine": el, "endColumn": ec}}
			if len(rep.Text) > 0 {
				if utf8.Valid(rep.Text) {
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
		"tool": map[string]any{"driver": map[string]any{"name": "onehtml-validation", "version": ToolVersion, "rules": rules}},
		"artifacts": []map[string]any{{"location": map[string]any{"uri": uri}, "mimeType": "text/html", "length": len(r.Document.Source()),
			"sourceLanguage": "html", "encoding": r.Document.Encoding(), "hashes": map[string]any{"sha-256": r.sha()}}},
		"columnKind":  "utf16CodeUnits",
		"invocations": []map[string]any{{"executionSuccessful": true}},
		"results":     nonNilMaps(results),
		"properties":  map[string]any{"exportVersion": 1, "profile": profileName(r)},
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
