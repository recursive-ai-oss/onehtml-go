package onehtml

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"recursiveai.org/go/onehtml/internal/savehook"
)

// NewEditFile turns in-memory edits of d and of its stylesheets into the
// saved form: an envelope whose targets are durable, so the edits can be
// replayed on another copy of the page. Every element target gets a locator,
// a fingerprint and, when it has source text, an anchor; a text or comment
// target gets its parent's target, its index among the parent's child nodes
// and a text fingerprint; a rule target names its sheet, selector, enclosing
// rules, index and declarations hash. The envelope's document member holds
// the SHA-256 of d's original bytes; set Document.URL on the result to
// record where the page came from.
//
// The edits must be the kind [Rewrite] takes, aimed at nodes of d and rules
// of its stylesheets or of linked sheets that have a name ([WithSheetName]).
// An edit that cannot be saved (the zero Edit, a target from another
// document, an element with no locator, a linked sheet without a name) is
// refused with an [*EditError] carrying its index. Nothing is applied: the
// edits are not checked against the document beyond finding their targets.
func NewEditFile(d *Document, edits []Edit) (*EditFile, error) {
	if d.empty() {
		return nil, &EditError{Index: -1, Op: "save", Reason: "the document is nil or zero; make one with Parse"}
	}
	sum := sha256.Sum256(d.source)
	f := &EditFile{Document: &DocumentRef{SHA256: hex.EncodeToString(sum[:])}}
	ix := NewLocatorIndex(d)
	for i := range edits {
		se, err := savedEdit(d, ix, &edits[i])
		if err != nil {
			return nil, &EditError{Index: i, Op: "save", Reason: err.Error()}
		}
		f.Edits = append(f.Edits, *se)
	}
	return f, nil
}

func init() {
	savehook.Edits = func(doc, edits any, budget int) (any, []int) {
		return saveSome(doc.(*Document), edits.([]Edit), budget)
	}
}

// saveSome is [NewEditFile] for edits some of which may not be savable: those
// are left out instead of failing the whole, in one pass. budget bounds what
// the fingerprints of element targets read: the length of each target's path
// and the nodes and bytes of text under it.
func saveSome(d *Document, edits []Edit, budget int) (*EditFile, []int) {
	at := make([]int, len(edits))
	f := &EditFile{Edits: []SavedEdit{}}
	if d.empty() {
		for i := range at {
			at[i] = -1
		}
		return f, at
	}
	sum := sha256.Sum256(d.source)
	f.Document = &DocumentRef{SHA256: hex.EncodeToString(sum[:])}
	ix := NewLocatorIndex(d)
	for i := range edits {
		at[i] = -1
		if !isSheetOp(edits[i].op) && edits[i].target.doc == d {
			if budget <= 0 {
				continue
			}
			budget -= targetCost(edits[i].target, budget)
			if budget < 0 {
				continue
			}
		}
		if se, err := savedEdit(d, ix, &edits[i]); err == nil {
			at[i] = len(f.Edits)
			f.Edits = append(f.Edits, *se)
		}
	}
	return f, at
}

// targetCost counts what saving a target reads, up to a little past limit.
func targetCost(n Node, limit int) int {
	if n.Kind() != ElementNode {
		n = n.Parent()
	}
	cost := 0
	for x := n; x.Valid() && x.Kind() == ElementNode && cost <= limit; x = x.Parent() {
		cost += len(x.Name()) + 4
	}
	for c := range n.Descendants() {
		if cost > limit {
			break
		}
		cost++
		if c.Kind() == TextNode {
			cost += len(c.Data())
		}
	}
	return cost
}

type saveError string

func (e saveError) Error() string { return string(e) }

func savedEdit(d *Document, ix *LocatorIndex, x *Edit) (*SavedEdit, error) {
	se := &SavedEdit{}
	if len(x.meta) > 0 {
		se.Meta = json.RawMessage(append([]byte(nil), x.meta...))
	}
	var name string
	switch x.op {
	case opSetAttribute:
		name = "setAttribute"
		se.Name, se.Value = x.name, x.text
		se.Set(MemberName | MemberValue)
	case opRemoveAttribute:
		name = "removeAttribute"
		se.Name = x.name
		se.Set(MemberName)
	case opReplaceText:
		name = "replaceText"
		se.Text = x.text
		se.Set(MemberText)
	case opInsertBefore, opInsertAfter, opPrepend, opAppend, opReplace, opWrap:
		name = map[editOp]string{opInsertBefore: "insertBefore", opInsertAfter: "insertAfter", opPrepend: "prepend",
			opAppend: "append", opReplace: "replace", opWrap: "wrap"}[x.op]
		se.HTML = x.text
		se.Set(MemberHTML)
		if x.op == opWrap && x.count > 1 {
			se.Count = x.count
			se.Set(MemberCount)
		}
	case opUnwrap:
		name = "unwrap"
	case opRemove:
		name = "remove"
	case opSetStyle:
		name = "setStyle"
		se.Property, se.Value = x.prop, x.text
		se.Set(MemberProperty | MemberValue)
		if !x.keepImportant {
			se.Important = x.important
			se.Set(MemberImportant)
		}
	case opRemoveStyle:
		name = "removeStyle"
		se.Property = x.prop
		se.Set(MemberProperty)
	case opSetDeclaration:
		name = "setDeclaration"
		se.Property, se.Value = x.prop, x.text
		se.Set(MemberProperty | MemberValue)
		if x.important {
			se.Important = true
			se.Set(MemberImportant)
		}
	case opRemoveDeclaration:
		name = "removeDeclaration"
		se.Property = x.prop
		se.Set(MemberProperty)
	case opRemoveRule:
		name = "removeRule"
	case opReplaceRule:
		name = "replaceRule"
		se.CSS = x.text
		se.Set(MemberCSS)
	case opInsertRuleBefore, opInsertRuleAfter, opInsertRuleEndOf, opAppendRule:
		name = "insertRule"
		se.CSS = x.text
		se.Set(MemberCSS)
	default:
		return nil, saveError("the zero Edit does nothing; use a constructor")
	}
	se.Op = name
	if isSheetOp(x.op) {
		return se, saveRule(d, x, se)
	}
	if x.target.doc != d {
		return nil, saveError("the target is not a node of the document")
	}
	t, ok := ix.Target(x.target)
	if !ok {
		return nil, saveError("the target has no locator")
	}
	se.Target = t
	return se, nil
}

// saveRule fills the rule targets of a stylesheet edit.
func saveRule(d *Document, x *Edit, se *SavedEdit) error {
	s := sheetOf(x)
	if s == nil {
		return saveError("the edit has no stylesheet")
	}
	if s.owner != nil && s.owner != d {
		return saveError("the stylesheet belongs to another document")
	}
	if s.name == "" {
		return saveError("the stylesheet has no name; give it one with WithSheetName")
	}
	if x.op == opAppendRule {
		se.EndOfSheet, se.Sheet = true, s.name
		se.Set(MemberSheet)
		return nil
	}
	if !x.rule.Valid() {
		return saveError("the rule is not in the stylesheet")
	}
	t := x.rule.Target()
	switch x.op {
	case opInsertRuleBefore:
		se.Before = t
	case opInsertRuleAfter:
		se.After = t
	case opInsertRuleEndOf:
		se.End = t
	default:
		se.Target = t
	}
	return nil
}
