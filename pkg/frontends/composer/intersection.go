package composer

var _ Element = (*Intersection)(nil)

// Intersection is an intersection: the area common to the outlines of its
// elements (added with the methods of Container), filled and stroked once.
type Intersection struct {
	shape[*Intersection]
	*Container
}

// NewIntersection returns an intersection.
func NewIntersection(name ...string) *Intersection {
	u := &Intersection{Container: &Container{}}
	u.n, u.self = newNode("intersection", optName(name)), u
	u.n.content, u.n.withElements = u.Container, true
	return u
}

// Intersection adds an intersection.
func (c *Container) Intersection(name ...string) *Intersection {
	return addElem(c, NewIntersection(name...))
}

// Flow sets the flow direction of the elements without position.
func (u *Intersection) Flow(dir any) *Intersection { return u.set(FieldFlow, dir) }

// FlowGap sets the distance of the elements placed by flow.
func (u *Intersection) FlowGap(d any) *Intersection { return u.set(FieldFlowGap, d) }

func init() {
	RegisterElementType("intersection", NewIntersection)
}
