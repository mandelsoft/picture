// Package expr implements the expression language used in ${...}
// substitutions: numbers, strings, booleans and lists, operators,
// built-in and user defined functions.
package expr

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Value is the result of an expression: float64, string, bool, []Value
// or *yaml.Node (a structured value like an element specification).
type Value any

// TypeName returns the name of the type of a value for error messages.
func TypeName(v Value) string {
	switch v := v.(type) {
	case nil:
		return "null"
	case float64:
		return "number"
	case string:
		return "string"
	case bool:
		return "bool"
	case []Value:
		return "list"
	case *yaml.Node:
		if v.Kind == yaml.MappingNode {
			return "mapping"
		}
		return "structure"
	case Color:
		return "color"
	}
	return fmt.Sprintf("%T", v)
}

// FormatNumber formats a number without rounding artefacts.
func FormatNumber(f float64) string {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return strconv.FormatFloat(f, 'g', -1, 64)
	}
	r := math.Round(f*1e9) / 1e9
	if r == 0 {
		r = 0 // no -0
	}
	return strconv.FormatFloat(r, 'f', -1, 64)
}

// String converts a scalar value to its text representation.
func String(v Value) (string, error) {
	switch v := v.(type) {
	case nil:
		return "", nil
	case float64:
		return FormatNumber(v), nil
	case string:
		return v, nil
	case bool:
		return strconv.FormatBool(v), nil
	case Color:
		return v.String(), nil
	case []Value:
		var parts []string
		for _, e := range v {
			s, err := String(e)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	}
	return "", fmt.Errorf("a %s cannot be converted to text", TypeName(v))
}

// Number converts a value to a number. Strings are parsed.
func Number(v Value) (float64, error) {
	switch v := v.(type) {
	case float64:
		return v, nil
	case bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case string:
		s := strings.TrimSpace(v)
		if strings.HasSuffix(s, "%") {
			f, err := strconv.ParseFloat(strings.TrimSpace(s[:len(s)-1]), 64)
			if err == nil {
				return f / 100, nil
			}
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, fmt.Errorf("%q is no number", v)
		}
		return f, nil
	}
	return 0, fmt.Errorf("number expected, found %s", TypeName(v))
}

// Bool converts a value to a boolean.
func Bool(v Value) (bool, error) {
	switch v := v.(type) {
	case bool:
		return v, nil
	case float64:
		return v != 0, nil
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true", "yes", "on":
			return true, nil
		case "false", "no", "off", "":
			return false, nil
		}
		return false, fmt.Errorf("%q is no boolean value", v)
	case nil:
		return false, nil
	}
	return false, fmt.Errorf("boolean expected, found %s", TypeName(v))
}

// List converts a value to a list.
func List(v Value) ([]Value, error) {
	switch v := v.(type) {
	case []Value:
		return v, nil
	case *yaml.Node:
		if v.Kind == yaml.SequenceNode {
			return FromNode(v).([]Value), nil
		}
	case string:
		var res []Value
		for _, r := range v {
			res = append(res, string(r))
		}
		return res, nil
	}
	return nil, fmt.Errorf("list expected, found %s", TypeName(v))
}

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
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v}
	case Color:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v.String()}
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
