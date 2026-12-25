package composer

var _ specValue = (*ShadowSpec)(nil)

// ShadowSpec is a shadow specification.
type ShadowSpec struct {
	value[*ShadowSpec]
}

// Shadow returns a shadow specification (default values).
func Shadow() *ShadowSpec {
	s := &ShadowSpec{}
	s.value = newValue(s)
	return s
}

// Offset sets the displacement of the shadow.
func (s *ShadowSpec) Offset(dx, dy any) *ShadowSpec { return s.set(FieldDx, dx).set(FieldDy, dy) }

// Blur sets the blur radius.
func (s *ShadowSpec) Blur(b any) *ShadowSpec { return s.set(FieldBlur, b) }

// Color sets the color.
func (s *ShadowSpec) Color(c any) *ShadowSpec { return s.set(FieldColor, c) }

// Opacity sets the opacity.
func (s *ShadowSpec) Opacity(o any) *ShadowSpec { return s.set(FieldOpacity, o) }

// DX sets the horizontal displacement of the shadow.
func (s *ShadowSpec) DX(d any) *ShadowSpec { return s.set(FieldDx, d) }

// DY sets the vertical displacement of the shadow.
func (s *ShadowSpec) DY(d any) *ShadowSpec { return s.set(FieldDy, d) }
