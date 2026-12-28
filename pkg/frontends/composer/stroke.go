package composer

var _ specValue = (*StrokeSpec)(nil)

// StrokeSpec is a stroke specification. A stroke can also be given by a
// shorthand string like "2 dashed red".
type StrokeSpec struct {
	value[*StrokeSpec]
}

// Stroke returns an empty stroke specification.
func Stroke() *StrokeSpec {
	s := &StrokeSpec{}
	s.value = newValue(s)
	return s
}

// Color sets the color (string or Expr).
func (s *StrokeSpec) Color(c any) *StrokeSpec { return s.set(FieldColor, c) }

// Width sets the line width.
func (s *StrokeSpec) Width(w any) *StrokeSpec { return s.set(FieldWidth, w) }

// Opacity sets the opacity (0..1).
func (s *StrokeSpec) Opacity(o any) *StrokeSpec { return s.set(FieldOpacity, o) }

// Dash sets the dash pattern: solid, dashed, dotted, dashdot or a list of
// lengths.
func (s *StrokeSpec) Dash(d any) *StrokeSpec { return s.set(FieldDash, d) }

// Cap sets the line cap: butt, round, square.
func (s *StrokeSpec) Cap(c any) *StrokeSpec { return s.set(FieldCap, c) }

// Join sets the line join: miter, round, bevel.
func (s *StrokeSpec) Join(j any) *StrokeSpec { return s.set(FieldJoin, j) }

// Align sets the alignment of the stroke at the outline: center, inner,
// outer.
func (s *StrokeSpec) Align(a any) *StrokeSpec { return s.set(FieldAlign, a) }

// Pattern paints the stroke with a fill pattern.
func (s *StrokeSpec) Pattern(name any) *StrokeSpec { return s.set(FieldPattern, name) }

// Background sets the background color of a pattern.
func (s *StrokeSpec) Background(c any) *StrokeSpec { return s.set(FieldBackground, c) }

// Gradient paints the stroke with a gradient.
func (s *StrokeSpec) Gradient(g *GradientSpec) *StrokeSpec { return s.set(FieldGradient, g) }

// Scale sets the scale of a pattern.
func (s *StrokeSpec) Scale(f any) *StrokeSpec { return s.set(FieldScale, f) }

// Rotate rotates the pattern or bitmap (an angle).
func (s *StrokeSpec) Rotate(a any) *StrokeSpec { return s.set(FieldRotate, a) }

// Wave makes the edge or the line wavy: true or a map with form,
// amplitude, length, heights, spacing, seed and sketch.
func (s *StrokeSpec) Wave(v any) *StrokeSpec { return s.set(FieldWave, v) }

// Tile sets an element pattern.
func (s *StrokeSpec) Tile(t *TileSpec) *StrokeSpec { return s.set(FieldTile, t) }
