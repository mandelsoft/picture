// Package json is the JSON frontend: descriptions in JSON, the data model
// of the YAML format (JSON is a subset of YAML). It is the format of
// descriptions for the browser (see web/README.md): the command line tool
// writes resolved descriptions in it (picture -resolve -format json). It
// registers itself as frontend json.
package json

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	yamlv3 "go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/frontends"
	"github.com/mandelsoft/picture/pkg/frontends/yaml"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Name is the name of the frontend.
const Name = "json"

// Extension is the file extension of JSON descriptions.
const Extension = ".json"

// Frontend is the JSON frontend.
var Frontend frontends.Frontend = frontend{}

func init() { frontends.Register(Frontend) }

type frontend struct{}

func (frontend) Name() string                             { return Name }
func (frontend) Extensions() []string                     { return []string{Extension} }
func (frontend) Parse(src []byte) (*spec.Document, error) { return yaml.Parse(src) }
func (frontend) ToYAML(src []byte) (*yamlv3.Node, error)  { return Node(src) }
func (frontend) FromYAML(n *yamlv3.Node) ([]byte, error)  { return Encode(n) }

// Encode returns the JSON text of the node of a description (indented,
// the keys in the order of the description).
func Encode(n *yamlv3.Node) ([]byte, error) {
	var b bytes.Buffer
	if n != nil && n.Kind == yamlv3.DocumentNode && len(n.Content) > 0 {
		n = n.Content[0]
	}
	if err := encode(&b, n, ""); err != nil {
		return nil, err
	}
	b.WriteString("\n")
	return b.Bytes(), nil
}

func encode(b *bytes.Buffer, n *yamlv3.Node, indent string) error {
	if n == nil {
		b.WriteString("null")
		return nil
	}
	inner := indent + "  "
	switch n.Kind {
	case yamlv3.AliasNode:
		return encode(b, n.Alias, indent)
	case yamlv3.DocumentNode:
		if len(n.Content) == 0 {
			b.WriteString("null")
			return nil
		}
		return encode(b, n.Content[0], indent)
	case yamlv3.MappingNode:
		if len(n.Content) == 0 {
			b.WriteString("{}")
			return nil
		}
		b.WriteString("{")
		for i := 0; i+1 < len(n.Content); i += 2 {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString("\n" + inner)
			k := n.Content[i]
			if k.Kind != yamlv3.ScalarNode {
				return fmt.Errorf("line %d: JSON keys must be scalars", k.Line)
			}
			str(b, k.Value)
			b.WriteString(": ")
			if err := encode(b, n.Content[i+1], inner); err != nil {
				return err
			}
		}
		b.WriteString("\n" + indent + "}")
	case yamlv3.SequenceNode:
		if len(n.Content) == 0 {
			b.WriteString("[]")
			return nil
		}
		if flat(n) {
			b.WriteString("[")
			for i, c := range n.Content {
				if i > 0 {
					b.WriteString(", ")
				}
				if err := encode(b, c, inner); err != nil {
					return err
				}
			}
			b.WriteString("]")
			return nil
		}
		b.WriteString("[")
		for i, c := range n.Content {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString("\n" + inner)
			if err := encode(b, c, inner); err != nil {
				return err
			}
		}
		b.WriteString("\n" + indent + "]")
	case yamlv3.ScalarNode:
		scalar(b, n)
	default:
		return fmt.Errorf("line %d: unknown node", n.Line)
	}
	return nil
}

// flat reports whether a sequence has only short scalars (written in one
// line, like points and sizes).
func flat(n *yamlv3.Node) bool {
	for _, c := range n.Content {
		if c.Kind != yamlv3.ScalarNode || len(c.Value) > 20 {
			return false
		}
	}
	return len(n.Content) <= 8
}

func scalar(b *bytes.Buffer, n *yamlv3.Node) {
	switch n.ShortTag() {
	case "!!null":
		b.WriteString("null")
	case "!!bool":
		if v, err := strconv.ParseBool(n.Value); err == nil {
			b.WriteString(strconv.FormatBool(v))
			return
		}
		str(b, n.Value)
	case "!!int":
		if v, err := strconv.ParseInt(strings.ReplaceAll(n.Value, "_", ""), 0, 64); err == nil {
			b.WriteString(strconv.FormatInt(v, 10))
			return
		}
		str(b, n.Value)
	case "!!float":
		var v float64
		if err := n.Decode(&v); err == nil && !math.IsInf(v, 0) && !math.IsNaN(v) {
			b.WriteString(strconv.FormatFloat(v, 'g', -1, 64))
			return
		}
		str(b, n.Value)
	default:
		str(b, n.Value)
	}
}

func str(b *bytes.Buffer, s string) {
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	b.Truncate(b.Len() - 1) // the newline of Encode
}

// Node returns the YAML node of a JSON description (the mapping of the
// document) in the style of YAML descriptions: short mappings and
// sequences of scalars in flow style (like {type: rect, text: A}), the
// others in block style, strings without quotes where possible. This
// makes the conversions into YAML readable.
func Node(src []byte) (*yamlv3.Node, error) {
	n, err := yaml.Node(src)
	if err != nil {
		return nil, err
	}
	restyle(n)
	return n, nil
}

// maxFlow is the maximal length of collections written in flow style.
const maxFlow = 100

func restyle(n *yamlv3.Node) int {
	switch n.Kind {
	case yamlv3.ScalarNode:
		n.Style = 0
		if n.ShortTag() == "!!str" && strings.Contains(n.Value, "\n") {
			n.Style = yamlv3.LiteralStyle
		}
		return len(n.Value) + 2
	case yamlv3.MappingNode, yamlv3.SequenceNode:
		size, flow := 2, true
		for _, c := range n.Content {
			s := restyle(c)
			size += s + 2
			if c.Style != yamlv3.FlowStyle && c.Kind != yamlv3.ScalarNode || c.Style == yamlv3.LiteralStyle {
				flow = false
			}
		}
		if flow && size <= maxFlow && len(n.Content) > 0 {
			n.Style = yamlv3.FlowStyle
		} else {
			n.Style = 0
		}
		return size
	}
	for _, c := range n.Content {
		restyle(c)
	}
	return 0
}
