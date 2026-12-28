package composer

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/spec"
)

// field is a field of a YAML mapping.
type field struct {
	key   string
	value any
}

// fields is an ordered set of fields (the order of the generated YAML).
type fields []field

func (f *fields) set(key string, v any) {
	for i := range *f {
		if (*f)[i].key == key {
			(*f)[i].value = v
			return
		}
	}
	*f = append(*f, field{key, v})
}

func (f fields) get(key string) any {
	for _, e := range f {
		if e.key == key {
			return e.value
		}
	}
	return nil
}

// specValue is implemented by the structured values (Stroke, Fill, ...).
type specValue interface {
	specFields() fields
}

// value is the base of the structured values: T is the value type.
type value[T any] struct {
	f    *fields
	self T
}

func newValue[T any](self T) value[T] { return value[T]{f: &fields{}, self: self} }

func (v value[T]) specFields() fields { return *v.f }

func (v value[T]) set(k string, x any) T {
	v.f.set(k, x)
	return v.self
}

// Set sets any field of the value.
func (v value[T]) Set(k string, x any) T { return v.set(k, x) }

func num(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// signature returns the signature of a function: name(a, b).
func signature(name string, params []string) string {
	return name + "(" + strings.Join(params, ", ") + ")"
}

func mapping() *yaml.Node { return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"} }

func sequence() *yaml.Node { return &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"} }

func key(k string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k} }

func add(m *yaml.Node, k string, v any) error {
	n, err := toNode(v)
	if err != nil {
		return fmt.Errorf("%s: %w", k, err)
	}
	m.Content = append(m.Content, key(k), n)
	return nil
}

func addFields(m *yaml.Node, f fields) error {
	for _, e := range f {
		if err := add(m, e.key, e.value); err != nil {
			return err
		}
	}
	return nil
}

// toNode converts a value into a YAML node.
func toNode(v any) (*yaml.Node, error) {
	switch v := v.(type) {
	case nil:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "~"}, nil
	case Element:
		return v.base().yaml()
	case *yaml.Node:
		return v, nil
	case *componentSet:
		return v.node()
	case fields:
		m := mapping()
		return m, addFields(m, v)
	case specValue:
		m := mapping()
		m.Style = yaml.FlowStyle
		return m, addFields(m, v.specFields())
	case Point:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v.String()}, nil
	case spec.Length:
		return quantityNode(v.MarshalYAML())
	case *spec.Length:
		if v == nil {
			return toNode(nil)
		}
		return toNode(*v)
	case spec.Angle:
		return quantityNode(v.MarshalYAML())
	case *spec.Angle:
		if v == nil {
			return toNode(nil)
		}
		return toNode(*v)
	case Expr:
		x, err := v.value()
		if err != nil {
			return nil, err
		}
		return toNode(x)
	case string:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v}, nil
	case float64:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: num(v)}, nil
	case float32:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: num(float64(v))}, nil
	case int:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.Itoa(v)}, nil
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(v)}, nil
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		seq := sequence()
		seq.Style = yaml.FlowStyle
		for i := 0; i < rv.Len(); i++ {
			n, err := toNode(rv.Index(i).Interface())
			if err != nil {
				return nil, err
			}
			seq.Content = append(seq.Content, n)
		}
		return seq, nil
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return nil, fmt.Errorf("map keys must be strings")
		}
		m := mapping()
		m.Style = yaml.FlowStyle
		keys := rv.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
		for _, k := range keys {
			if err := add(m, k.String(), rv.MapIndex(k).Interface()); err != nil {
				return nil, err
			}
		}
		return m, nil
	}
	var n yaml.Node
	if err := n.Encode(v); err != nil {
		return nil, err
	}
	return &n, nil
}

// quantityNode returns the node of a length or angle: a number or a text
// (2cm, 30%, 2cm + 30%).
func quantityNode(v any, err error) (*yaml.Node, error) {
	if err != nil {
		return nil, err
	}
	if f, ok := v.(float64); ok {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: strconv.FormatFloat(f, 'f', -1, 64)}, nil
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: fmt.Sprint(v)}, nil
}
