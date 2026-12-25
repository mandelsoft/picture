package composer

var _ Element = (*Rect)(nil)

// Rect is a rectangle (types rect, box, rectangle).
type Rect struct {
	shape[*Rect]
}

func newRect(typ, name string) *Rect {
	r := &Rect{}
	r.n, r.self = newNode(typ, name), r
	return r
}

// NewRect returns a rectangle.
func NewRect(name ...string) *Rect { return newRect("rect", optName(name)) }

// NewBox returns a box (a rectangle).
func NewBox(name ...string) *Rect { return newRect("box", optName(name)) }

func init() {
	RegisterElementType("rect", NewRect)
	RegisterElementType("rectangle", func(name ...string) *Rect { return newRect("rectangle", optName(name)) })
	RegisterElementType("box", NewBox)
}
