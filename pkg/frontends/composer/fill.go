package composer

var _ specValue = (*FillSpec)(nil)

// FillSpec is a fill specification. A fill can also be given by a color
// or "none".
type FillSpec struct {
	value[*FillSpec]
}

// Fill returns an empty fill specification.
func Fill() *FillSpec {
	f := &FillSpec{}
	f.value = newValue(f)
	return f
}

// Color sets the color (string or Expr).
func (f *FillSpec) Color(c any) *FillSpec { return f.set(FieldColor, c) }

// Opacity sets the opacity (0..1).
func (f *FillSpec) Opacity(o any) *FillSpec { return f.set(FieldOpacity, o) }

// Pattern sets a predefined fill pattern (with Color as foreground).
func (f *FillSpec) Pattern(name any) *FillSpec { return f.set(FieldPattern, name) }

// Bitmap sets a pattern given as lines of 0 and 1.
func (f *FillSpec) Bitmap(lines ...string) *FillSpec { return f.set(FieldBitmap, lines) }

// Background sets the background color of a pattern.
func (f *FillSpec) Background(c any) *FillSpec { return f.set(FieldBackground, c) }

// Scale sets the scale of a pattern.
func (f *FillSpec) Scale(s any) *FillSpec { return f.set(FieldScale, s) }

// Rotate rotates the pattern or bitmap (an angle).
func (f *FillSpec) Rotate(a any) *FillSpec { return f.set(FieldRotate, a) }

// Tile sets an element pattern.
func (f *FillSpec) Tile(t *TileSpec) *FillSpec { return f.set(FieldTile, t) }

// Gradient fills with a gradient.
func (f *FillSpec) Gradient(g *GradientSpec) *FillSpec { return f.set(FieldGradient, g) }

var _ specValue = (*GradientSpec)(nil)

// GradientSpec is a gradient: linear (default), radial or conic.
type GradientSpec struct {
	value[*GradientSpec]
}

// Gradient returns a linear gradient with the given colors (stops at equal
// distances).
func Gradient(stops ...any) *GradientSpec {
	g := &GradientSpec{}
	g.value = newValue(g)
	return g.set(FieldStops, stops)
}

// RadialGradient returns a radial gradient with the given colors.
func RadialGradient(stops ...any) *GradientSpec {
	return Gradient(stops...).set(FieldType, "radial")
}

// ConicGradient returns a conic gradient (around the center, starting at
// the angle) with the given colors.
func ConicGradient(stops ...any) *GradientSpec {
	return Gradient(stops...).set(FieldType, "conic")
}

// AlongGradient returns a gradient of a stroke along the line (from the
// start to the end, following bends) with the given colors.
func AlongGradient(stops ...any) *GradientSpec {
	return Gradient(stops...).set(FieldType, "along")
}

// AcrossGradient returns a gradient of a stroke across the line (from the
// middle to the edges) with the given colors.
func AcrossGradient(stops ...any) *GradientSpec {
	return Gradient(stops...).set(FieldType, "across")
}

// Centered measures a gradient along a line from the middle to both ends.
func (g *GradientSpec) Centered(b any) *GradientSpec { return g.set(FieldCentered, b) }

// Steps divides the gradient into bands of plain colors.
func (g *GradientSpec) Steps(n any) *GradientSpec { return g.set("steps", n) }

// Blend sets the fraction of each step used for a smooth transition into
// the next one.
func (g *GradientSpec) Blend(b any) *GradientSpec { return g.set("blend", b) }

// Cyclic returns to the first color at the end of the gradient.
func (g *GradientSpec) Cyclic(b any) *GradientSpec { return g.set("cyclic", b) }

// Angle sets the direction of a linear gradient in degrees.
func (g *GradientSpec) Angle(a any) *GradientSpec { return g.set(FieldAngle, a) }

// Center sets the center of a radial gradient (fractions of the box).
func (g *GradientSpec) Center(x, y any) *GradientSpec { return g.set(FieldCenter, []any{x, y}) }

// Focus sets the focus of a radial gradient (fractions of the box).
func (g *GradientSpec) Focus(x, y any) *GradientSpec { return g.set(FieldFocus, []any{x, y}) }

// Radius sets the radius of a radial gradient (fraction of the box).
func (g *GradientSpec) Radius(r any) *GradientSpec { return g.set(FieldRadius, r) }
