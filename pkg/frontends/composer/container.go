package composer

import (
	"go.yaml.in/yaml/v3"
)

// Container is a list of elements: the elements of the document, of a
// group, an align element, a component, a repetition or a table row.
type Container struct {
	items []any // element, *repeat, *Cond, string (expressions, cells), nil (empty cells)
}

func addElem[T Element](c *Container, e T) T {
	c.items = append(c.items, e)
	return e
}

// Element adds an element without type: the type is given by its style, or
// inferred from its fields (line for from/to, else rect).
func (c *Container) Element(name ...string) *Generic { return addElem(c, NewElement(name...)) }

// Typed adds an element of the given type: an element type, a component, or
// a type given by an expression ("${shape}").
func (c *Container) Typed(typ string, name ...string) *Generic {
	return addElem(c, NewTyped(typ, name...))
}

// Rect adds a rectangle.
func (c *Container) Rect(name ...string) *Rect { return addElem(c, NewRect(name...)) }

// Box adds a box (a rectangle).
func (c *Container) Box(name ...string) *Rect { return addElem(c, NewBox(name...)) }

// Square adds a square.
func (c *Container) Square(name ...string) *Square { return addElem(c, NewSquare(name...)) }

// Circle adds a circle.
func (c *Container) Circle(name ...string) *Circle { return addElem(c, NewCircle(name...)) }

// Ellipse adds an ellipse.
func (c *Container) Ellipse(name ...string) *Ellipse { return addElem(c, NewEllipse(name...)) }

// Triangle adds a triangle.
func (c *Container) Triangle(name ...string) *Triangle { return addElem(c, NewTriangle(name...)) }

// Trapezoid adds a trapezoid.
func (c *Container) Trapezoid(name ...string) *Trapezoid { return addElem(c, NewTrapezoid(name...)) }

// Diamond adds a diamond.
func (c *Container) Diamond(name ...string) *Diamond { return addElem(c, NewDiamond(name...)) }

// Polygon adds a polygon (regular with Sides, arbitrary with Points).
func (c *Container) Polygon(name ...string) *Polygon { return addElem(c, NewPolygon(name...)) }

// Pentagon adds a regular pentagon.
func (c *Container) Pentagon(name ...string) *Polygon { return addElem(c, NewPentagon(name...)) }

// Hexagon adds a regular hexagon.
func (c *Container) Hexagon(name ...string) *Polygon { return addElem(c, NewHexagon(name...)) }

// Octagon adds a regular octagon.
func (c *Container) Octagon(name ...string) *Polygon { return addElem(c, NewOctagon(name...)) }

// Star adds a star.
func (c *Container) Star(name ...string) *Star { return addElem(c, NewStar(name...)) }

// TextBox adds a text element.
func (c *Container) TextBox(name ...string) *TextBox { return addElem(c, NewTextBox(name...)) }

// Point adds an invisible point.
func (c *Container) Point(name ...string) *PointElement {
	return addElem(c, NewPoint(name...))
}

// Line adds a line.
func (c *Container) Line(name ...string) *Line { return addElem(c, NewLine(name...)) }

// Connector adds a connector (a line).
func (c *Container) Connector(name ...string) *Line { return addElem(c, NewConnector(name...)) }

// ArrowLine adds a line with an arrow head at its end (type arrow).
func (c *Container) ArrowLine(name ...string) *Line { return addElem(c, NewArrowLine(name...)) }

// Connect adds a line with an arrow head from p to q.
func (c *Container) Connect(from, to Point) *Line {
	return c.ArrowLine().From(from).To(to)
}

// Instance adds an instance of a component.
func (c *Container) Instance(component string, name ...string) *Instance {
	return addElem(c, NewInstance(component, name...))
}

// Group adds a group. Its elements are added to the returned group.
func (c *Container) Group(name ...string) *Group { return addElem(c, NewGroup(name...)) }

// Align adds an align element: its elements are aligned and distributed.
func (c *Container) Align(name ...string) *Align { return addElem(c, NewAlign(name...)) }

// Tree adds a tree. Its root elements are added to the returned tree.
func (c *Container) Tree(name ...string) *Tree { return addElem(c, NewTree(name...)) }

// Graph adds a graph. Its nodes and edges are added to the returned graph.
func (c *Container) Graph(name ...string) *Graph { return addElem(c, NewGraph(name...)) }

// Table adds a table. Its rows are added to the returned table.
func (c *Container) Table(name ...string) *Table { return addElem(c, NewTable(name...)) }

// Repeat adds a repetition. The repeated elements are added to the
// returned container.
func (c *Container) Repeat(s Spec) *Container {
	r := &repeat{spec: s, body: &Container{}}
	c.items = append(c.items, r)
	return r.body
}

// If adds a conditional element: the elements of Then() if cond is true,
// else those of Else().
func (c *Container) If(cond Expr) *Cond {
	r := &Cond{cond: cond}
	c.items = append(c.items, r)
	return r
}

// Append adds elements created with the New... functions (or taken from
// another container).
func (c *Container) Append(elems ...Element) *Container {
	for _, e := range elems {
		c.items = append(c.items, e)
	}
	return c
}

// Insert adds an expression to the element list, for example a parameter
// of type elements: Insert(Var("items")).
func (c *Container) Insert(e Expr) {
	c.items = append(c.items, "${"+e.src()+"}")
}

// node returns the element list (cells: a row).
func (c *Container) node(cells bool) (*yaml.Node, error) {
	seq := sequence()
	for _, it := range c.items {
		switch it := it.(type) {
		case Element:
			n, err := it.base().yaml()
			if err != nil {
				return nil, err
			}
			seq.Content = append(seq.Content, n)
		case *Cond:
			n, err := it.node(cells)
			if err != nil {
				return nil, err
			}
			seq.Content = append(seq.Content, n)
		case *repeat:
			n, err := it.node(cells)
			if err != nil {
				return nil, err
			}
			seq.Content = append(seq.Content, n)
		case string:
			seq.Content = append(seq.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: it})
		case nil:
			seq.Content = append(seq.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "~"})
		}
	}
	return seq, nil
}
