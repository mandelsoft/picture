package composer

var _ Element = (*PointElement)(nil)

// PointElement is an invisible point (types point, coordinate) to
// position other elements.
type PointElement struct {
	common[*PointElement]
}

func newPointElement(typ, name string) *PointElement {
	p := &PointElement{}
	p.n, p.self = newNode(typ, name), p
	return p
}

// NewPoint returns an invisible point.
func NewPoint(name ...string) *PointElement { return newPointElement("point", optName(name)) }

func init() {
	RegisterElementType("point", NewPoint)
	RegisterElementType("coordinate", func(name ...string) *PointElement { return newPointElement("coordinate", optName(name)) })
}
