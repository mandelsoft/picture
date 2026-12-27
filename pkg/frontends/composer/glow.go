package composer

var _ specValue = (*GlowSpec)(nil)

// GlowSpec is a glow specification.
type GlowSpec struct {
	value[*GlowSpec]
}

// Glow returns a glow specification (default values).
func Glow() *GlowSpec {
	s := &GlowSpec{}
	s.value = newValue(s)
	return s
}

// Radius sets how far the glow reaches beyond the outline.
func (s *GlowSpec) Radius(r any) *GlowSpec { return s.set(FieldRadius, r) }

// Color sets the color.
func (s *GlowSpec) Color(c any) *GlowSpec { return s.set(FieldColor, c) }

// Opacity sets the opacity.
func (s *GlowSpec) Opacity(o any) *GlowSpec { return s.set(FieldOpacity, o) }
