package onehtml

import (
	"slices"

	"recursiveai.org/go/onehtml/internal/style"
)

// EnvironmentDefaults returns the environment variables the user agent
// defines for env() and their initial values: safe-area-inset-* and
// safe-area-max-inset-* (0px), keyboard-inset-* (0px) and preferred-text-scale
// (1). The title bar area (titlebar-area-x, -y, -width, -height) and the
// viewport segment variables (viewport-segment-*) have no value until the host
// sets them, so env() falls back, as it does for an unknown name. The map is a
// copy the caller may change.
func EnvironmentDefaults() map[string]string { return style.EnvDefaults() }

// environment is the map env() reads for this Styles: the defaults with the
// context's Environment over them.
func (s *Styles) environment() map[string]string {
	s.envOnce.Do(func() { s.envVals = style.EnvValues(s.ctx.lists().Environment) })
	return s.envVals
}

// WithEnvironment returns the styles under another set of environment values
// (see [ContextLists].Environment) and the elements whose style was replaced,
// in document order: the ones that read a variable whose value changed, and
// what inherits from them (a descendant's values may still be the same). Only elements whose winning
// declarations hold env() are computed again, with whatever inherits from them
// when their style changed; the styles of everything else are kept. An element
// whose env() reads only variables that did not change keeps its style. The
// receiver is unchanged.
//
// Only elements whose style was computed before are considered, since any
// other is computed under the new values when first read. A nil values map
// leaves the user agent defaults. Pseudo-element styles are never cached, so
// they follow on the next read.
func (s *Styles) WithEnvironment(values map[string]string) (*Styles, []Node) {
	if !s.ok() {
		return nil, nil
	}
	ctx := s.ctx
	lists := *ctx.lists()
	lists.Environment = values
	ctx.Lists = &lists // newStyles copies it
	ns := newStyles(s.doc, ctx, s.eng)
	s.mu.Lock()
	copy(ns.styles, s.styles)
	old := slices.Clone(ns.styles)
	s.mu.Unlock()
	d := s.doc
	ns.mu.Lock()
	defer ns.mu.Unlock()
	// Parents first, so a style that comes out the same keeps its subtree.
	var reading []int32
	for id, st := range old {
		if st != nil && st.ReadsEnv() {
			reading = append(reading, int32(id))
		}
	}
	slices.SortFunc(reading, func(a, b int32) int { return cmp32(int32(d.depth(a)), int32(d.depth(b))) })
	for _, id := range reading {
		if ns.styles[id] == nil {
			continue // dropped with an ancestor
		}
		ns.styles[id] = nil
		if ns.get(id) != old[id] {
			ns.dropBelow(id)
		}
	}
	var changed []Node
	for n := range d.Root().Descendants() {
		if old[n.id] == nil {
			continue
		}
		if ns.get(n.id) != old[n.id] {
			changed = append(changed, n)
		}
	}
	return ns, changed
}
