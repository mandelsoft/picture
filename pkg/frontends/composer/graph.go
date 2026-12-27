package composer

var _ Element = (*Graph)(nil)

// Graph is a graph element: nodes and edges (lines between nodes). Nodes
// without at are placed by a stress layout, nodes with at are fixed. Its
// nodes are added with the methods of Container, its edges with the
// methods of the Container returned by EdgeList.
type Graph struct {
	common[*Graph]
	*Container
	edges *Container
}

// NewGraph returns a graph element. Its nodes are added to it, its edges
// to EdgeList.
func NewGraph(name ...string) *Graph {
	t := &Graph{Container: &Container{}, edges: &Container{}}
	t.n, t.self = newNode("graph", optName(name)), t
	t.n.content, t.n.withElements, t.n.contentKey = t.Container, true, "nodes"
	t.n.extra = []extraContent{{key: "edges", c: t.edges}}
	return t
}

// EdgeList returns the container of the edges of the graph.
func (t *Graph) EdgeList() *Container { return t.edges }

// EdgeLength sets the ideal length of the edges (default 100).
func (t *Graph) EdgeLength(v any) *Graph { return t.set(FieldEdgeLength, v) }

// EdgeDefaults sets the defaults of the edges (a mapping with type, style,
// stroke, arrow, route, ...).
func (t *Graph) EdgeDefaults(v any) *Graph { return t.set(FieldEdgeDefaults, v) }

// Groups sets the groups of nodes: frame elements with members.
func (t *Graph) Groups(v any) *Graph { return t.set(FieldGroups, v) }

// Anchors defines named anchors.
func (t *Graph) Anchors(anchors map[string]Point) *Graph { return t.set(FieldAnchors, anchors) }

// Shadow enables the default shadow, or sets a ShadowSpec.
func (t *Graph) Shadow(v ...any) *Graph {
	if len(v) == 0 {
		return t.set(FieldShadow, true)
	}
	return t.set(FieldShadow, v[0])
}

// Glow enables the default glow, or sets a color or a GlowSpec.
func (t *Graph) Glow(v ...any) *Graph {
	if len(v) == 0 {
		return t.set(FieldGlow, true)
	}
	return t.set(FieldGlow, v[0])
}

func init() {
	RegisterElementType("graph", NewGraph)
}
