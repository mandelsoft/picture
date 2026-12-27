package composer

var _ Element = (*Align)(nil)

// Align is an align element: its elements are aligned and distributed.
// Its elements are added with the methods of Container.
type Align struct {
	common[*Align]
	*Container
}

// NewAlign returns an align element. Its elements are added to it.
func NewAlign(name ...string) *Align {
	a := &Align{Container: &Container{}}
	a.n, a.self = newNode("align", optName(name)), a
	a.n.content, a.n.withElements = a.Container, true
	return a
}

// Gap sets the distance per axis: a number for both axes or a GapSpec
// (an axis without gap is aligned).
func (a *Align) Gap(v any) *Align { return a.set(FieldGap, v) }

// Cell sets the cell size on axes with gap: max (default), min, avg,
// pack, a function name or a CellSpec.
func (a *Align) Cell(v any) *Align { return a.set(FieldCell, v) }

// CellAnchor sets the default anchor of the elements (default centroid).
func (a *Align) CellAnchor(anchor any) *Align { return a.set(FieldCellAnchor, anchor) }

// Anchors defines named anchors.
func (a *Align) Anchors(anchors map[string]Point) *Align { return a.set(FieldAnchors, anchors) }

// Shadow enables the default shadow, or sets a ShadowSpec.
func (a *Align) Shadow(v ...any) *Align {
	if len(v) == 0 {
		return a.set(FieldShadow, true)
	}
	return a.set(FieldShadow, v[0])
}

// Glow enables the default glow, or sets a color or a GlowSpec.
func (a *Align) Glow(v ...any) *Align {
	if len(v) == 0 {
		return a.set(FieldGlow, true)
	}
	return a.set(FieldGlow, v[0])
}

func init() {
	RegisterElementType("align", NewAlign)
}
