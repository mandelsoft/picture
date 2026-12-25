package composer

var _ Element = (*Square)(nil)

// Square is a square.
type Square struct {
	shape[*Square]
}

// NewSquare returns a square.
func NewSquare(name ...string) *Square {
	s := &Square{}
	s.n, s.self = newNode("square", optName(name)), s
	return s
}

// Side sets the length of the sides.
func (s *Square) Side(l any) *Square { return s.set(FieldSize, l) }

func init() {
	RegisterElementType("square", NewSquare)
}
