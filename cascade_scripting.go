package onehtml

import (
	"maps"
	"slices"

	"recursiveai.org/go/onehtml/internal/atom"
)

// withScripting returns s under another [StyleContext].Scripting, keeping the
// rules and the table of shared styles. The caller has seen that no rule of the
// user's or the page's sheets asks about scripting, so the only thing that can
// change is what the default style sheet says about noscript elements.
func (s *Styles) withScripting(v Scripting) *Styles {
	ctx := s.ctx
	ctx.Scripting = v
	on := ctx.env(s.doc.scripting).Scripting
	e := s.eng
	if on != e.env.Scripting {
		e = e.cloneWithScripting(on, ctx.ApplyForcedColors)
	}
	ns := newStyles(s.doc, ctx, e)
	if s.doc.slots != nil && e != s.eng {
		// Who inherits from a noscript element follows the flat tree here:
		// compute everything again.
		return ns
	}
	s.mu.Lock()
	copy(ns.styles, s.styles)
	s.mu.Unlock()
	ns.reachFrom = s.serial
	if e == s.eng {
		return ns
	}
	for n := range s.doc.shadowIncluding() {
		r := n.rec()
		if r.kind != ElementNode || r.ns != HTML || r.name != atom.Noscript {
			continue
		}
		ns.reach.Subtrees = append(ns.reach.Subtrees, n)
		// A style is computed only after its ancestors', so below an element
		// without one there is nothing to drop. This keeps nested noscript
		// elements from being walked again and again.
		if ns.styles[n.id] != nil {
			ns.dropSubtree(n.id)
		}
	}
	return ns
}

// cloneWithScripting is e with the default style sheet for another scripting
// state. The user's and the page's rules and the table of computed styles are
// shared; what was built from the sheets on first use is built again.
func (e *engine) cloneWithScripting(on, forced bool) *engine {
	n := &engine{
		env: e.env, vw: e.vw, vh: e.vh, cfg: e.cfg, sheets: e.sheets, diags: e.diags,
		sets: slices.Clone(e.sets), author: e.author, table: e.table,
		cq: e.cq, scriptingRules: e.scriptingRules, buttonRules: e.buttonRules, pseudoNames: e.pseudoNames,
		shadow: e.shadow, ntree: e.ntree, rootRank: e.rootRank,
	}
	n.env.Scripting = on
	n.sibTree.Store(e.sibTree.Load())
	e.mu.Lock()
	n.inline, n.hints = maps.Clone(e.inline), maps.Clone(e.hints)
	e.mu.Unlock()
	std, quirks := userAgentSets(on, forced)
	for i, rs := range n.sets {
		if rs.origin != OriginUserAgent {
			continue
		}
		// The standard sheet comes first, then the quirks mode additions.
		n.sets[i], std = std, quirks
	}
	return n
}
