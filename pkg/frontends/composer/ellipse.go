package composer

var _ Element = (*Ellipse)(nil)

// Ellipse is an ellipse (types ellipse, oval), sized by Size.
type Ellipse struct {
	shape[*Ellipse]
}

func newEllipse(typ, name string) *Ellipse {
	e := &Ellipse{}
	e.n, e.self = newNode(typ, name), e
	return e
}

// NewEllipse returns an ellipse.
func NewEllipse(name ...string) *Ellipse { return newEllipse("ellipse", optName(name)) }

func init() {
	RegisterElementType("ellipse", NewEllipse)
	RegisterElementType("oval", func(name ...string) *Ellipse { return newEllipse("oval", optName(name)) })
}
