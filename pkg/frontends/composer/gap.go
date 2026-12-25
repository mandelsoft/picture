package composer

var _ specValue = (*GapSpec)(nil)

// GapSpec is a distance per axis (align, table, around). An axis without
// gap is aligned by align.
type GapSpec struct {
	value[*GapSpec]
}

// Gap returns an empty gap specification.
func Gap() *GapSpec {
	g := &GapSpec{}
	g.value = newValue(g)
	return g
}

// X sets the horizontal distance.
func (g *GapSpec) X(d any) *GapSpec { return g.set(FieldX, d) }

// Y sets the vertical distance.
func (g *GapSpec) Y(d any) *GapSpec { return g.set(FieldY, d) }

var _ specValue = (*CellSpec)(nil)

// CellSpec is the cell size per axis of align and table: pack, max, min,
// avg or a function name.
type CellSpec struct {
	value[*CellSpec]
}

// Cell returns an empty cell specification.
func Cell() *CellSpec {
	c := &CellSpec{}
	c.value = newValue(c)
	return c
}

// X sets the cell width function.
func (c *CellSpec) X(fn any) *CellSpec { return c.set(FieldX, fn) }

// Y sets the cell height function.
func (c *CellSpec) Y(fn any) *CellSpec { return c.set(FieldY, fn) }

var _ specValue = (*LayerSpec)(nil)

// LayerSpec is a drawing layer.
type LayerSpec struct {
	value[*LayerSpec]
}

// Layer returns a layer specification: the layer in the ordering context.
func Layer(v any) *LayerSpec {
	l := &LayerSpec{}
	l.value = newValue(l)
	return l.set(FieldValue, v)
}

// Parent sets the layer in the context enclosing a component instance.
func (l *LayerSpec) Parent(v any) *LayerSpec { return l.set(FieldParent, v) }
