// Package expr implements the expression language: typed values (numbers,
// ratios, lengths, angles, strings, booleans, colors and lists), the parser
// on a scanner, operators, built-in and user defined functions. Its
// embedding into the description formats (${...} templates in YAML texts,
// values in PIC) is up to the formats.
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
	case Quantity:
		return v.Kind.String()
	case Relative:
		return "relative value"
	case Dim:
		return "dimension"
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
	case Quantity:
		return v.String(), nil
	case Relative:
		return v.String(), nil
	case Dim:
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

// Number converts a value to a number: a ratio to its fraction. Strings
// are parsed. Lengths and angles are no numbers.
func Number(v Value) (float64, error) {
	switch v := v.(type) {
	case float64:
		return v, nil
	case Quantity:
		if v.Kind == KindRatio {
			return v.V, nil
		}
		return 0, fmt.Errorf("number expected, found %s", v.Kind.article())
	case bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case string:
		return 0, fmt.Errorf("the text %q is no number (val(t) reads a text as value)", v)
	case Relative:
		// of numbers and ratios (50% + 0.1): the base is 1
		f, err := Resolve(v, Quantity{Kind: KindNumber, V: 1})
		if err != nil {
			return 0, errRelative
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
