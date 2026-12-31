package composer

var _ Element = (*Instance)(nil)

// Instance is an instance of a component.
type Instance struct {
	common[*Instance]
}

// NewInstance returns an instance of a component.
func NewInstance(component string, name ...string) *Instance {
	i := &Instance{}
	i.n, i.self = newNode(component, optName(name)), i
	return i
}

// Param sets a parameter of the component.
func (i *Instance) Param(name string, v any) *Instance {
	i.n.params.set(name, v)
	return i
}

// Shadow enables the default shadow, or sets a ShadowSpec.
func (i *Instance) Shadow(v ...any) *Instance {
	if len(v) == 0 {
		return i.set(FieldShadow, true)
	}
	return i.set(FieldShadow, v[0])
}

// Glow enables the default glow, or sets a color or a GlowSpec.
func (i *Instance) Glow(v ...any) *Instance {
	if len(v) == 0 {
		return i.set(FieldGlow, true)
	}
	return i.set(FieldGlow, v[0])
}

// AsScope makes the definitions of the component of the instance (its
// local types, styles, classes and components, with the parameters of the
// instance) usable as scope name (name:chip); the instance is drawn as
// usual.
func (i *Instance) AsScope(name string) *Instance { return i.set(FieldScope, name) }

// Around makes the instance enclose the given elements or points (scaled).
func (i *Instance) Around(p ...Point) *Instance { return i.set(FieldAround, p) }

// Gap sets the distance for Around.
func (i *Instance) Gap(v any) *Instance { return i.set(FieldGap, v) }
