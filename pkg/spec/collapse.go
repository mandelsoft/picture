package spec

import (
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Collapse closes groups of a graph: true for all groups (on a graph) or
// the group itself (on a group), or the list of the names of the closed
// groups (on a graph).
type Collapse struct {
	All   *bool
	Names []string
}

func (c *Collapse) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		var b bool
		if err := n.Decode(&b); err != nil {
			return fmt.Errorf("collapsed: true, false or a list of group names expected")
		}
		c.All = &b
		return nil
	case yaml.SequenceNode:
		var names []string
		if err := n.Decode(&names); err != nil {
			return fmt.Errorf("collapsed: a list of group names expected")
		}
		c.Names = names
		return nil
	}
	return fmt.Errorf("collapsed: true, false or a list of group names expected")
}

func (c Collapse) MarshalYAML() (any, error) {
	if c.Names != nil {
		return c.Names, nil
	}
	if c.All != nil {
		return *c.All, nil
	}
	return nil, nil
}

// IsSet reports whether a value is given.
func (c *Collapse) IsSet() bool {
	return c != nil && (c.All != nil || c.Names != nil)
}

// Lines are the parallel lines of a stroke: their widths as factors of
// the stroke width. In YAML a number of equal lines or the list of the
// widths.
type Lines struct {
	Widths []float64
}

func (l *Lines) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		var k int
		if err := n.Decode(&k); err != nil || k < 1 {
			return fmt.Errorf("lines: a positive number of lines or a list of widths expected")
		}
		l.Widths = nil
		for i := 0; i < k; i++ {
			l.Widths = append(l.Widths, 1)
		}
		return nil
	case yaml.SequenceNode:
		var ws []float64
		if err := n.Decode(&ws); err != nil || len(ws) == 0 {
			return fmt.Errorf("lines: a list of widths expected")
		}
		for _, w := range ws {
			if w <= 0 {
				return fmt.Errorf("lines: widths must be positive")
			}
		}
		l.Widths = ws
		return nil
	}
	return fmt.Errorf("lines: a positive number of lines or a list of widths expected")
}

func (l Lines) MarshalYAML() (any, error) {
	return l.Widths, nil
}

// Edges are the edges of trees or graphs: a line specification (a
// mapping, the edges of trees) or a list of lines (the edges of graphs).
type Edges struct {
	Spec *Element
	List []*Element
}

func (e *Edges) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.MappingNode:
		e.Spec = &Element{}
		return n.Decode(e.Spec)
	case yaml.SequenceNode:
		return n.Decode(&e.List)
	}
	return fmt.Errorf("edges: a line specification (mapping) or a list of edges expected")
}

func (e Edges) MarshalYAML() (any, error) {
	if e.List != nil {
		return e.List, nil
	}
	return e.Spec, nil
}

// Loop is the loop of a line from an element to itself: the position at
// the element (a compass direction) and the radius and the distance of the center
// of the circle from the outline (a length: a number or a percentage of the
// radius, default 70%; 0 gives a half circle). A string gives the position.
type Loop struct {
	At string `yaml:"at"`
	// Size is the radius, a length: a relative one refers to the default
	// radius.
	Size   *Length `yaml:"size"`
	Center *Length `yaml:"center"`
}

func (l *Loop) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		l.At = n.Value
		return nil
	}
	var p struct {
		At     string  `yaml:"at"`
		Size   *Length `yaml:"size"`
		Center *Length `yaml:"center"`
	}
	if err := decodeStrict(n, &p); err != nil {
		return err
	}
	l.At, l.Size, l.Center = p.At, p.Size, p.Center
	return nil
}
