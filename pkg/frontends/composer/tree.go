package composer

var _ Element = (*Tree)(nil)

// Tree is a tree element: its elements are the roots, the children of a
// node are given by Children (or Set(FieldChildren, ...)); the nodes of a
// depth are arranged on one level, the edges connect the nodes with their
// children. Its root elements are added with the methods of Container.
type Tree struct {
	common[*Tree]
	*Container
}

// NewTree returns a tree element. Its root elements are added to it.
func NewTree(name ...string) *Tree {
	t := &Tree{Container: &Container{}}
	t.n, t.self = newNode("tree", optName(name)), t
	t.n.content, t.n.withElements = t.Container, true
	return t
}

// Flow sets the direction of growth: down (default), up, right or left.
func (t *Tree) Flow(dir any) *Tree { return t.set(FieldFlow, dir) }

// Gap sets the horizontal and vertical distance of the nodes: a number for
// both or a GapSpec.
func (t *Tree) Gap(v any) *Tree { return t.set(FieldGap, v) }

// Edges sets the line specification of the edges (a mapping with type,
// style, stroke, arrow, route, ...).
func (t *Tree) Edges(v any) *Tree { return t.set(FieldEdges, v) }

// Anchors defines named anchors.
func (t *Tree) Anchors(anchors map[string]Point) *Tree { return t.set(FieldAnchors, anchors) }

// Shadow enables the default shadow, or sets a ShadowSpec.
func (t *Tree) Shadow(v ...any) *Tree {
	if len(v) == 0 {
		return t.set(FieldShadow, true)
	}
	return t.set(FieldShadow, v[0])
}

// Glow enables the default glow, or sets a color or a GlowSpec.
func (t *Tree) Glow(v ...any) *Tree {
	if len(v) == 0 {
		return t.set(FieldGlow, true)
	}
	return t.set(FieldGlow, v[0])
}

func init() {
	RegisterElementType("tree", NewTree)
}
