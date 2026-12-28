package composer

// specs of the modifications of elements (crop, fade, project, warp, pull,
// sector) and of element patterns (tile)

var (
	_ specValue = (*CropSpec)(nil)
	_ specValue = (*FadeSpec)(nil)
	_ specValue = (*ProjectSpec)(nil)
	_ specValue = (*WarpSpec)(nil)
	_ specValue = (*PullSpec)(nil)
	_ specValue = (*SectorSpec)(nil)
	_ specValue = (*TileSpec)(nil)
)

// CropSpec is a crop specification.
type CropSpec struct{ value[*CropSpec] }

// Crop returns a crop specification.
func Crop() *CropSpec { s := &CropSpec{}; s.value = newValue(s); return s }

// Inset sets the distance cut off on all sides.
func (s *CropSpec) Inset(v any) *CropSpec { return s.set(FieldInset, v) }

// N sets the distance cut off at the top.
func (s *CropSpec) N(v any) *CropSpec { return s.set(FieldN, v) }

// E sets the distance cut off at the right.
func (s *CropSpec) E(v any) *CropSpec { return s.set(FieldE, v) }

// S sets the distance cut off at the bottom.
func (s *CropSpec) S(v any) *CropSpec { return s.set(FieldS, v) }

// W sets the distance cut off at the left.
func (s *CropSpec) W(v any) *CropSpec { return s.set(FieldW, v) }

// Corners sets the corners of the region.
func (s *CropSpec) Corners(v any) *CropSpec { return s.set(FieldCorners, v) }

// Shape sets the shape of the region: rect, circle or outline.
func (s *CropSpec) Shape(v any) *CropSpec { return s.set(FieldShape, v) }

// Points sets the points of the region (vectors to the center).
func (s *CropSpec) Points(p ...any) *CropSpec { return s.set(FieldPoints, p) }

// Route sets the route of the points: straight or curved.
func (s *CropSpec) Route(v any) *CropSpec { return s.set(FieldRoute, v) }

// Invert keeps all but the region.
func (s *CropSpec) Invert(v ...any) *CropSpec { return s.set(FieldInvert, flag(v)) }

// Transparency sets the transparency of the region instead of removing it.
func (s *CropSpec) Transparency(v any) *CropSpec { return s.set(FieldTransparency, v) }

// Fade sets the width of a soft edge.
func (s *CropSpec) Fade(v any) *CropSpec { return s.set(FieldFade, v) }

// Blur blurs the region (with Invert the rest) instead of removing it.
func (s *CropSpec) Blur(v any) *CropSpec { return s.set(FieldBlur, v) }

// Border draws the edge of the region with a stroke.
func (s *CropSpec) Border(v any) *CropSpec { return s.set(FieldBorder, v) }

// AdjustAnchors sets whether the anchors are those of the region.
func (s *CropSpec) AdjustAnchors(v any) *CropSpec { return s.set(FieldAdjustAnchors, v) }

// FadeSpec is a fade specification.
type FadeSpec struct{ value[*FadeSpec] }

// Fade returns a fade with the given opacities.
func Fade(stops ...any) *FadeSpec {
	s := &FadeSpec{}
	s.value = newValue(s)
	if len(stops) > 0 {
		s.set(FieldStops, stops)
	}
	return s
}

// Type sets the type: linear, radial, along or across.
func (s *FadeSpec) Type(v any) *FadeSpec { return s.set(FieldType, v) }

// Angle sets the direction of a linear fade.
func (s *FadeSpec) Angle(v any) *FadeSpec { return s.set(FieldAngle, v) }

// Centered runs the fade from the middle to both sides.
func (s *FadeSpec) Centered(v ...any) *FadeSpec { return s.set(FieldCentered, flag(v)) }

// ProjectSpec is a projection.
type ProjectSpec struct{ value[*ProjectSpec] }

// Project returns a projection onto a sphere, cylinder or cone.
func Project(shape any) *ProjectSpec {
	s := &ProjectSpec{}
	s.value = newValue(s)
	return s.set(FieldShape, shape)
}

// Axis sets the axis of a cylinder or cone: vertical or horizontal.
func (s *ProjectSpec) Axis(v any) *ProjectSpec { return s.set(FieldAxis, v) }

// Wrap sets the degrees of the surface covered by the element.
func (s *ProjectSpec) Wrap(v any) *ProjectSpec { return s.set(FieldWrap, v) }

// Tilt sets the view from above (positive) or below.
func (s *ProjectSpec) Tilt(v any) *ProjectSpec { return s.set(FieldTilt, v) }

// Top sets the radius of the narrow end of a cone (relative).
func (s *ProjectSpec) Top(v any) *ProjectSpec { return s.set(FieldTop, v) }

// WarpSpec lays an element over a path.
type WarpSpec struct{ value[*WarpSpec] }

// Warp returns a warp along the given points (a list of pairs).
func Warp(points any) *WarpSpec {
	s := &WarpSpec{}
	s.value = newValue(s)
	return s.set(FieldPoints, points)
}

// Route sets the route of the path: straight, curved or arc.
func (s *WarpSpec) Route(v any) *WarpSpec { return s.set(FieldRoute, v) }

// Side sets the side of the path: center, above or below.
func (s *WarpSpec) Side(v any) *WarpSpec { return s.set(FieldSide, v) }

// Gap sets the distance from the path.
func (s *WarpSpec) Gap(v any) *WarpSpec { return s.set(FieldGap, v) }

// Mirror mirrors the element at the path.
func (s *WarpSpec) Mirror(v ...any) *WarpSpec { return s.set(FieldMirror, flag(v)) }

// Stroke draws the path.
func (s *WarpSpec) Stroke(v any) *WarpSpec { return s.set(FieldStroke, v) }

// PullSpec pulls an anchor of an element.
type PullSpec struct{ value[*PullSpec] }

// Pull returns a pull of an anchor (or a point expression of anchors).
func Pull(at any) *PullSpec {
	s := &PullSpec{}
	s.value = newValue(s)
	return s.set(FieldAt, at)
}

// By sets the vector the anchor moves by.
func (s *PullSpec) By(dx, dy any) *PullSpec { return s.set(FieldBy, []any{dx, dy}) }

// Radius sets the radius of the points following.
func (s *PullSpec) Radius(v any) *PullSpec { return s.set(FieldRadius, v) }

// SectorSpec is a sector of a shape, group or instance.
type SectorSpec struct{ value[*SectorSpec] }

// Sector returns a sector specification.
func Sector() *SectorSpec { s := &SectorSpec{}; s.value = newValue(s); return s }

// From sets the start angle.
func (s *SectorSpec) From(v any) *SectorSpec { return s.set(FieldFrom, v) }

// To sets the end angle.
func (s *SectorSpec) To(v any) *SectorSpec { return s.set(FieldTo, v) }

// Center sets the center of the sector.
func (s *SectorSpec) Center(v any) *SectorSpec { return s.set(FieldCenter, v) }

// Inner sets the relative inner radius (ring segments).
func (s *SectorSpec) Inner(v any) *SectorSpec { return s.set(FieldInner, v) }

// Chord closes the arc with the chord.
func (s *SectorSpec) Chord(v ...any) *SectorSpec { return s.set(FieldChord, flag(v)) }

// TileSpec is an element pattern.
type TileSpec struct{ value[*TileSpec] }

// Tile returns a pattern repeating an element.
func Tile(element any) *TileSpec {
	s := &TileSpec{}
	s.value = newValue(s)
	return s.set(FieldElement, element)
}

// Size sets the size of a tile.
func (s *TileSpec) Size(w, h any) *TileSpec { return s.set(FieldSize, []any{w, h}) }

// Gap sets the distance of the tiles.
func (s *TileSpec) Gap(v any) *TileSpec { return s.set(FieldGap, v) }

// Scale scales the pattern.
func (s *TileSpec) Scale(v any) *TileSpec { return s.set(FieldScale, v) }

// Rotate rotates the pattern.
func (s *TileSpec) Rotate(v any) *TileSpec { return s.set(FieldRotate, v) }

// Offset shifts every second row (bricks).
func (s *TileSpec) Offset(v any) *TileSpec { return s.set(FieldOffset, v) }

// Background fills the tiles.
func (s *TileSpec) Background(v any) *TileSpec { return s.set(FieldBackground, v) }
