package composer

var _ Element = (*Polygon)(nil)

// Polygon is a regular or arbitrary polygon (types polygon, ngon,
// pentagon, hexagon, octagon).
type Polygon struct {
	shape[*Polygon]
}

func newPolygon(typ, name string) *Polygon {
	p := &Polygon{}
	p.n, p.self = newNode(typ, name), p
	return p
}

// Sides sets the number of sides of a regular polygon.
func (p *Polygon) Sides(n any) *Polygon { return p.set(FieldSides, n) }

// Radius sets the radius of a regular polygon.
func (p *Polygon) Radius(r any) *Polygon { return p.set(FieldRadius, r) }

// StartAngle sets the direction of the first vertex in degrees.
func (p *Polygon) StartAngle(a any) *Polygon { return p.set(FieldStartAngle, a) }

// Points sets the vertices of an arbitrary polygon: pairs [x, y].
func (p *Polygon) Points(pts ...[2]any) *Polygon {
	l := make([]any, len(pts))
	for i, v := range pts {
		l[i] = []any{v[0], v[1]}
	}
	return p.set(FieldPoints, l)
}

// NewPolygon returns a polygon (regular with Sides, arbitrary with Points).
func NewPolygon(name ...string) *Polygon { return newPolygon("polygon", optName(name)) }

// NewPentagon returns a regular pentagon.
func NewPentagon(name ...string) *Polygon { return newPolygon("pentagon", optName(name)) }

// NewHexagon returns a regular hexagon.
func NewHexagon(name ...string) *Polygon { return newPolygon("hexagon", optName(name)) }

// NewOctagon returns a regular octagon.
func NewOctagon(name ...string) *Polygon { return newPolygon("octagon", optName(name)) }

func init() {
	RegisterElementType("polygon", NewPolygon)
	RegisterElementType("ngon", func(name ...string) *Polygon { return newPolygon("ngon", optName(name)) })
	RegisterElementType("pentagon", NewPentagon)
	RegisterElementType("hexagon", NewHexagon)
	RegisterElementType("octagon", NewOctagon)
}
