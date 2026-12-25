package composer

var _ Element = (*Circle)(nil)

// Circle is a circle.
type Circle struct {
	shape[*Circle]
}

// NewCircle returns a circle.
func NewCircle(name ...string) *Circle {
	c := &Circle{}
	c.n, c.self = newNode("circle", optName(name)), c
	return c
}

// Radius sets the radius.
func (c *Circle) Radius(r any) *Circle { return c.set(FieldRadius, r) }

func init() {
	RegisterElementType("circle", NewCircle)
}
