package onehtml

import (
	"maps"
	"slices"

	"recursiveai.org/go/onehtml/internal/cond"
)

// sameState reports whether two contexts give every element the same style:
// all their fields are equal, and so is what their lists hold. It is
// conservative: a container sizer is consulted lazily and may answer
// differently from one call to the next, so contexts that carry one are never
// the same, and form overrides count as equal only when they hold the same
// overrides.
func (c *StyleContext) sameState(o *StyleContext) bool {
	if !c.sameSettings(o) || c.Focus != o.Focus || c.FocusSource != o.FocusSource ||
		c.Hover != o.Hover || c.Active != o.Active {
		return false
	}
	l, m := c.lists(), o.lists()
	if !slices.Equal(l.PopoverOpen, m.PopoverOpen) || !slices.Equal(l.Modal, m.Modal) ||
		!slices.Equal(l.DisabledScrollButtons, m.DisabledScrollButtons) {
		return false
	}
	a, b := c.hostNodes(), o.hostNodes()
	for i := range a {
		if !slices.Equal(a[i], b[i]) {
			return false
		}
	}
	return true
}

// sameRules reports whether the rules and shared styles of s serve ctx, whose
// media features are env: nothing differs, or only scripting does and no rule
// of the user's or the page's sheets asks about it.
func (s *Styles) sameRules(ctx StyleContext, env cond.Env) bool {
	if env.Scripting != s.eng.env.Scripting && s.eng.scriptingRules {
		return false
	}
	env.Scripting = s.eng.env.Scripting
	return env == s.eng.env && ctx.ViewportWidth == s.eng.vw && ctx.ViewportHeight == s.eng.vh &&
		maps.Equal(ctx.lists().SystemColors, s.ctx.lists().SystemColors) && ctx.ApplyForcedColors == s.ctx.ApplyForcedColors
}

// sameSettings is sameState without the element states (hover, focus, open
// popovers, media states and the like): what is left is what a change of state
// cannot have touched.
func (c *StyleContext) sameSettings(o *StyleContext) bool {
	if c.Containers != nil || o.Containers != nil {
		return false
	}
	if c.Print != o.Print || c.ViewportWidth != o.ViewportWidth || c.ViewportHeight != o.ViewportHeight ||
		c.MediaWidth != o.MediaWidth || c.MediaHeight != o.MediaHeight || c.DarkScheme != o.DarkScheme ||
		c.ReducedMotion != o.ReducedMotion || c.Contrast != o.Contrast || c.ForcedColors != o.ForcedColors ||
		c.ApplyForcedColors != o.ApplyForcedColors || c.DevicePixelRatio != o.DevicePixelRatio ||
		c.ReducedTransparency != o.ReducedTransparency || c.ReducedData != o.ReducedData ||
		c.NoHover != o.NoHover || c.NoAnyHover != o.NoAnyHover || c.Pointer != o.Pointer ||
		c.AnyPointer != o.AnyPointer || c.AnyPointers != o.AnyPointers || c.ColorBits != o.ColorBits ||
		c.Monochrome != o.Monochrome || c.TargetFragment != o.TargetFragment ||
		c.ViewTransition != o.ViewTransition || c.Scripting != o.Scripting {
		return false
	}
	l, m := c.lists(), o.lists()
	if !maps.Equal(l.SystemColors, m.SystemColors) || !maps.Equal(l.Environment, m.Environment) ||
		!slices.Equal(l.ViewTransitionTypes, m.ViewTransitionTypes) ||
		!slices.Equal(l.FormAssociated, m.FormAssociated) {
		return false
	}
	return c.Forms.p == o.Forms.p || c.Forms.p != nil && o.Forms.p != nil && maps.Equal(c.Forms.p.m, o.Forms.p.m)
}
