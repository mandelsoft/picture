package composer

var _ Element = (*Group)(nil)

// Group is a group: elements placed, rotated, scaled and ordered as a
// whole. Its elements are added with the methods of Container.
type Group struct {
	common[*Group]
	*Container
}

func newGroup(typ, name string) *Group {
	g := &Group{Container: &Container{}}
	g.n, g.self = newNode(typ, name), g
	g.n.content, g.n.withElements = g.Container, true
	return g
}

// Flow sets the flow direction of the elements without position.
func (g *Group) Flow(dir any) *Group { return g.set(FieldFlow, dir) }

// FlowGap sets the distance of the elements placed by flow.
func (g *Group) FlowGap(d any) *Group { return g.set(FieldFlowGap, d) }

// Anchors defines named anchors of the group.
func (g *Group) Anchors(anchors map[string]Point) *Group { return g.set(FieldAnchors, anchors) }

// Shadow enables the default shadow, or sets a ShadowSpec.
func (g *Group) Shadow(v ...any) *Group {
	if len(v) == 0 {
		return g.set(FieldShadow, true)
	}
	return g.set(FieldShadow, v[0])
}

// Glow enables the default glow, or sets a color or a GlowSpec.
func (g *Group) Glow(v ...any) *Group {
	if len(v) == 0 {
		return g.set(FieldGlow, true)
	}
	return g.set(FieldGlow, v[0])
}

// Around makes the group enclose the given elements or points (scaled).
func (g *Group) Around(p ...Point) *Group { return g.set(FieldAround, p) }

// Gap sets the distance for Around.
func (g *Group) Gap(v any) *Group { return g.set(FieldGap, v) }

// NewGroup returns a group. Its elements are added to the group.
func NewGroup(name ...string) *Group { return newGroup("group", optName(name)) }

func init() {
	RegisterElementType("group", NewGroup)
}
