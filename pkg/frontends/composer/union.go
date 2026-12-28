package composer

var _ Element = (*Union)(nil)

// Union is a union: the outlines of its elements (added with the methods
// of Container) are joined to one shape, filled and stroked once.
type Union struct {
	shape[*Union]
	*Container
}

// NewUnion returns a union.
func NewUnion(name ...string) *Union {
	u := &Union{Container: &Container{}}
	u.n, u.self = newNode("union", optName(name)), u
	u.n.content, u.n.withElements = u.Container, true
	return u
}

// Union adds a union.
func (c *Container) Union(name ...string) *Union { return addElem(c, NewUnion(name...)) }

// Flow sets the flow direction of the elements without position.
func (u *Union) Flow(dir any) *Union { return u.set(FieldFlow, dir) }

// FlowGap sets the distance of the elements placed by flow.
func (u *Union) FlowGap(d any) *Union { return u.set(FieldFlowGap, d) }

func init() {
	RegisterElementType("union", NewUnion)
}
