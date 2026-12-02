package onehtml

// FormStates holds form state that overrides what the markup says: whether a
// checkbox, radio button or option is checked, whether a control is disabled,
// whether a checkbox or radio button is indeterminate. The pseudo-classes
// :checked, :disabled, :enabled, :indeterminate, :read-write and :read-only
// read it. The zero value overrides nothing.
//
// A FormStates is immutable: each With method returns a new value, so one can
// be shared between contexts. Overrides name elements by node, and have an
// effect only on the kind of element the state belongs to (an override on a
// <p> changes nothing). Checking a radio button by override unchecks the other
// buttons of its group that carry no override, as checking it in a browser
// does. At most maxFormOverrides elements are kept; further ones are ignored.
type FormStates struct {
	p *formStates
}

// maxFormOverrides bounds the overrides one FormStates holds, so building one
// one element at a time stays cheap.
const maxFormOverrides = 1 << 16

type formStates struct {
	m map[int32]formOverride
}

// formOverride holds one element's overrides: 0 means the markup decides, 1
// true, -1 false.
type formOverride struct {
	checked, disabled, indeterminate int8
}

func tri(v bool) int8 {
	if v {
		return 1
	}
	return -1
}

func (f FormStates) with(n Node, set func(*formOverride)) FormStates {
	if n.Kind() != ElementNode {
		return f
	}
	var old map[int32]formOverride
	if f.p != nil {
		old = f.p.m
	}
	if _, ok := old[n.id]; !ok && len(old) >= maxFormOverrides {
		return f
	}
	m := make(map[int32]formOverride, len(old)+1)
	for k, v := range old {
		m[k] = v
	}
	o := m[n.id]
	set(&o)
	if o == (formOverride{}) {
		delete(m, n.id)
	} else {
		m[n.id] = o
	}
	if len(m) == 0 {
		return FormStates{}
	}
	return FormStates{&formStates{m}}
}

// WithChecked returns the states with n's checkedness overridden: for a
// checkbox, a radio button or an option.
func (f FormStates) WithChecked(n Node, checked bool) FormStates {
	return f.with(n, func(o *formOverride) { o.checked = tri(checked) })
}

// WithDisabled returns the states with n's disabled state overridden, as if
// its disabled attribute were present or absent. A disabled fieldset disables
// its controls, except those in its first legend.
func (f FormStates) WithDisabled(n Node, disabled bool) FormStates {
	return f.with(n, func(o *formOverride) { o.disabled = tri(disabled) })
}

// WithIndeterminate returns the states with n's indeterminate state
// overridden, for a checkbox or a radio button.
func (f FormStates) WithIndeterminate(n Node, indeterminate bool) FormStates {
	return f.with(n, func(o *formOverride) { o.indeterminate = tri(indeterminate) })
}

// Without returns the states with every override of n removed: the markup
// decides again.
func (f FormStates) Without(n Node) FormStates {
	return f.with(n, func(o *formOverride) { *o = formOverride{} })
}

func (f FormStates) get(id int32) formOverride {
	if f.p == nil {
		return formOverride{}
	}
	return f.p.m[id]
}

// WithFormStates gives the form state that overrides what the markup says.
func WithFormStates(f FormStates) QueryOption {
	return func(c *queryConfig) { c.forms = f }
}
