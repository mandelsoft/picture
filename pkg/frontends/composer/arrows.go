package composer

var _ specValue = (*ArrowSpec)(nil)

// ArrowSpec specifies the line end symbols. They can also be given by a
// shorthand string: end, start, both, none, "hollow diamond".
type ArrowSpec struct {
	value[*ArrowSpec]
}

// Arrows returns a specification of the line end symbols.
func Arrows() *ArrowSpec {
	a := &ArrowSpec{}
	a.value = newValue(a)
	return a
}

// Start sets the symbol at the start: a shorthand ("hollow circle") or a
// HeadSpec.
func (a *ArrowSpec) Start(h any) *ArrowSpec { return a.set(FieldStart, h) }

// End sets the symbol at the end: a shorthand or a HeadSpec.
func (a *ArrowSpec) End(h any) *ArrowSpec { return a.set(FieldEnd, h) }

// Size sets the default length of both symbols.
func (a *ArrowSpec) Size(s any) *ArrowSpec { return a.set(FieldSize, s) }

// Width sets the default width of both symbols.
func (a *ArrowSpec) Width(w any) *ArrowSpec { return a.set(FieldWidth, w) }

var _ specValue = (*HeadSpec)(nil)

// HeadSpec is a line end symbol.
type HeadSpec struct {
	value[*HeadSpec]
}

// Head returns a built-in line end symbol (arrow, stealth, vee, diamond,
// circle, square, dot, bar, cross, crow, ...).
func Head(typ string) *HeadSpec {
	h := &HeadSpec{}
	h.value = newValue(h)
	return h.set(FieldType, typ)
}

// ElementHead returns a line end symbol given by an element.
func ElementHead(e Element) *HeadSpec {
	h := &HeadSpec{}
	h.value = newValue(h)
	return h.set(FieldElement, e)
}

// Fill sets the fill color (none: only the outline).
func (h *HeadSpec) Fill(c any) *HeadSpec { return h.set(FieldFill, c) }

// Color sets the color of the symbol (default: the line color).
func (h *HeadSpec) Color(c any) *HeadSpec { return h.set(FieldColor, c) }

// Size sets the length.
func (h *HeadSpec) Size(s any) *HeadSpec { return h.set(FieldSize, s) }

// Width sets the width.
func (h *HeadSpec) Width(w any) *HeadSpec { return h.set(FieldWidth, w) }

// Hotspot sets the point of the symbol put onto the line end: tip, c, a
// compass anchor, optionally with vectors added (a Point).
func (h *HeadSpec) Hotspot(p any) *HeadSpec { return h.set(FieldHotspot, p) }

// Clip sets whether the line ends at the border of the symbol.
func (h *HeadSpec) Clip(b any) *HeadSpec { return h.set(FieldClip, b) }

// Upright keeps the orientation of the symbol on the canvas.
func (h *HeadSpec) Upright() *HeadSpec { return h.set(FieldUpright, true) }

// Rotate sets an additional rotation of an element symbol.
func (h *HeadSpec) Rotate(deg any) *HeadSpec { return h.set(FieldRotate, deg) }
