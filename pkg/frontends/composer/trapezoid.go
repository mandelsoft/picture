package composer

var _ Element = (*Trapezoid)(nil)

// Trapezoid is a trapezoid: a top and a bottom edge, centered.
type Trapezoid struct {
	shape[*Trapezoid]
}

// NewTrapezoid returns a trapezoid.
func NewTrapezoid(name ...string) *Trapezoid {
	t := &Trapezoid{}
	t.n, t.self = newNode("trapezoid", optName(name)), t
	return t
}

// TopWidth sets the length of the top edge, a length (% of the width), default
// 60%.
func (t *Trapezoid) TopWidth(l any) *Trapezoid { return t.set(FieldTopWidth, l) }

// BottomWidth sets the length of the bottom edge, a length (% of the width),
// default 100%.
func (t *Trapezoid) BottomWidth(l any) *Trapezoid { return t.set(FieldBottomWidth, l) }

func init() {
	RegisterElementType("trapezoid", NewTrapezoid)
}
