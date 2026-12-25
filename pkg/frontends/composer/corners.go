package composer

var _ specValue = (*CornerSpec)(nil)

// CornerSpec modifies selected vertices of a shape. Corners can also be
// given by a size (all vertices cut).
type CornerSpec struct {
	value[*CornerSpec]
}

// Corners returns a corner specification with the size: the distance from
// the vertex along the edges (a number, a percentage string like "20%" or
// a pair [a, b]).
func Corners(size any) *CornerSpec {
	c := &CornerSpec{}
	c.value = newValue(c)
	return c.set(FieldSize, size)
}

// Which selects the vertices: all, vertex numbers (1, 2, .. or v1, ..) or
// compass names (ne, sw, ...).
func (c *CornerSpec) Which(v ...any) *CornerSpec { return c.set(FieldWhich, v) }

// Round rounds the corners (default: cut).
func (c *CornerSpec) Round() *CornerSpec { return c.set(FieldStyle, "round") }

// Cut cuts the corners (the default).
func (c *CornerSpec) Cut() *CornerSpec { return c.set(FieldStyle, "cut") }
