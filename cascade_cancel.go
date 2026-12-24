package onehtml

import "context"

// cancelCheckSteps is how much matching work passes between two looks at the
// context: far less than a second of it.
const cancelCheckSteps = 1 << 14

// WithStyleCancel lets ctx stop styling. The context is looked at as matching
// goes on, so that a cancelled one takes effect well within a second; from
// then on no user or author rule matches, the styles are those of the user
// agent sheet, presentational hints and style attributes, and
// [Styles.Diagnostics] reports a [DiagLimit] that says so. Elements computed
// before keep their styles.
//
// The context holds for the Styles that [Document.Style] returns and for those
// restyled from it, until [Styles.SetCancel] replaces it. A nil ctx, the
// default, never stops styling.
func WithStyleCancel(ctx context.Context) StyleOption {
	return func(c *styleConfig) { c.setCancel(ctx) }
}

// SetCancel replaces the context of [WithStyleCancel] for s and for the Styles
// it shares its rules with: those it was restyled from and into. A host that
// keeps styles over many frames hands each frame's context here. A Styles that
// a cancellation has stopped stays so; restyle it, or style the document
// again, to get every rule back.
func (s *Styles) SetCancel(ctx context.Context) {
	if s.ok() && s.eng.cfg != nil {
		s.eng.cfg.setCancel(ctx)
	}
}

func (c *styleConfig) setCancel(ctx context.Context) {
	if ctx == nil {
		c.cancel.Store(nil)
		return
	}
	c.cancel.Store(&ctx)
}

func (s *Styles) cancelContext() context.Context {
	if s.eng.cfg != nil {
		if p := s.eng.cfg.cancel.Load(); p != nil {
			return *p
		}
	}
	return nil
}
