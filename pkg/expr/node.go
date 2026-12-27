package expr

// The conversion between values and YAML nodes (mappings are nodes).

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// FromNode converts a YAML node to a value: scalars to numbers, booleans
// and strings, sequences to lists, mappings stay nodes.
func FromNode(n *yaml.Node) Value {
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) == 1 {
			return FromNode(n.Content[0])
		}
	case yaml.AliasNode:
		return FromNode(n.Alias)
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!int", "!!float":
			if f, err := strconv.ParseFloat(strings.ReplaceAll(n.Value, "_", ""), 64); err == nil {
				return f
			}
			var f float64
			if n.Decode(&f) == nil {
				return f
			}
		case "!!str":
			if n.Style&yaml.TaggedStyle != 0 {
				// a text value (marked by the embedding)
				return n.Value
			}
			// a literal: an expression of literals with a numeric value or a text
			if v, ok := numericLiteral(n.Value); ok {
				return v
			}
			return n.Value
		case "!!bool":
			var b bool
			if n.Decode(&b) == nil {
				return b
			}
		case "!!null":
			return nil
		}
		return n.Value
	case yaml.SequenceNode:
		res := []Value{}
		for _, e := range n.Content {
			res = append(res, FromNode(e))
		}
		return res
	}
	return n
}

// ToNode converts a value to a YAML node.
func ToNode(v Value) *yaml.Node {
	switch v := v.(type) {
	case nil:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
	case float64:
		tag := "!!float"
		if v == math.Trunc(v) && math.Abs(v) < 1e15 {
			tag = "!!int"
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: FormatNumber(v)}
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(v)}
	case string:
		// a text value stays a text (marked, only in expanded nodes)
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Style: yaml.TaggedStyle, Value: v}
	case Color, Quantity, Relative:
		s, _ := String(v)
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
	case Dim:
		// a pair (the YAML form of sizes)
		n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: yaml.FlowStyle}
		for _, c := range []Value{v.X, v.Y} {
			cn := ToNode(c)
			cn.Style &^= yaml.TaggedStyle
			n.Content = append(n.Content, cn)
		}
		return n
	case []Value:
		n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, e := range v {
			n.Content = append(n.Content, ToNode(e))
		}
		return n
	case *yaml.Node:
		return CopyNode(v)
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: fmt.Sprint(v)}
}

// CopyNode returns a deep copy of a node.
func CopyNode(n *yaml.Node) *yaml.Node {
	c := *n
	c.Content = nil
	for _, e := range n.Content {
		c.Content = append(c.Content, CopyNode(e))
	}
	return &c
}
