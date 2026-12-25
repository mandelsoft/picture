package composer

var _ Element = (*Star)(nil)

// Star is a star.
type Star struct {
	shape[*Star]
}

// NewStar returns a star.
func NewStar(name ...string) *Star {
	s := &Star{}
	s.n, s.self = newNode("star", optName(name)), s
	return s
}

// Sides sets the number of points.
func (s *Star) Sides(n any) *Star { return s.set(FieldSides, n) }

// Radius sets the outer radius.
func (s *Star) Radius(r any) *Star { return s.set(FieldRadius, r) }

// Inner sets the inner radius as fraction of the outer one (default 0.5).
func (s *Star) Inner(f any) *Star { return s.set(FieldInner, f) }

// StartAngle sets the direction of the first point in degrees.
func (s *Star) StartAngle(a any) *Star { return s.set(FieldStartAngle, a) }

func init() {
	RegisterElementType("star", NewStar)
}
