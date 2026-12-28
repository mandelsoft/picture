package composer

var _ Element = (*Cut)(nil)

// Cut is a cut: the outline of its first element without the outlines of
// the others (added with the methods of Container), filled and stroked once.
type Cut struct {
	shape[*Cut]
	*Container
}

// NewCut returns a cut.
func NewCut(name ...string) *Cut {
	u := &Cut{Container: &Container{}}
	u.n, u.self = newNode("cut", optName(name)), u
	u.n.content, u.n.withElements = u.Container, true
	return u
}

// Cut adds a cut.
func (c *Container) Cut(name ...string) *Cut { return addElem(c, NewCut(name...)) }

// Flow sets the flow direction of the elements without position.
func (u *Cut) Flow(dir any) *Cut { return u.set(FieldFlow, dir) }

// FlowGap sets the distance of the elements placed by flow.
func (u *Cut) FlowGap(d any) *Cut { return u.set(FieldFlowGap, d) }

func init() {
	RegisterElementType("cut", NewCut)
}
