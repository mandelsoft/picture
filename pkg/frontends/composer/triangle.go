package composer

var _ Element = (*Triangle)(nil)

// Triangle is a triangle.
type Triangle struct {
	shape[*Triangle]
}

// NewTriangle returns a triangle.
func NewTriangle(name ...string) *Triangle {
	t := &Triangle{}
	t.n, t.self = newNode("triangle", optName(name)), t
	return t
}

// Apex sets the position of the apex: 0 (left) .. 1 (right), default 0.5.
func (t *Triangle) Apex(a any) *Triangle { return t.set(FieldApex, a) }

func init() {
	RegisterElementType("triangle", NewTriangle)
}
