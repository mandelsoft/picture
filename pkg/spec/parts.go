package spec

import (
	"fmt"
	"reflect"
	"strings"

	"go.yaml.in/yaml/v3"
)

// MarkupChars are the characters escaped in texts with markup.
const MarkupChars = `\*_^[]{}$`

// EscapeMarkup escapes the characters with a meaning in texts with markup.
func EscapeMarkup(s string) string {
	var b strings.Builder
	for _, c := range s {
		if strings.ContainsRune(MarkupChars, c) {
			b.WriteByte('\\')
		}
		b.WriteRune(c)
	}
	return b.String()
}

func ptrTo[T any](v T) *T { return &v }

// mapValue returns the value of a key of a mapping node.
func mapValue(n *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// partsMarkup translates a text given as list of parts into a text with
// markup: a part is a text or a mapping of text settings with value (a
// text or again a list of parts), style and script.
func partsMarkup(seq *yaml.Node) (string, error) {
	var b strings.Builder
	for _, p := range seq.Content {
		switch p.Kind {
		case yaml.ScalarNode:
			if p.ShortTag() != "!!null" {
				b.WriteString(EscapeMarkup(p.Value))
			}
		case yaml.SequenceNode:
			s, err := partsMarkup(p)
			if err != nil {
				return "", err
			}
			b.WriteString(s)
		case yaml.MappingNode:
			// the content of a part is given by text (like the text of an
			// element), value is accepted, too
			if tv := mapValue(p, "text"); tv != nil {
				if mapValue(p, "value") != nil {
					return "", Errorf(PosOf(p), "text part: text and value are not possible together")
				}
				c := *p
				c.Content = append([]*yaml.Node(nil), p.Content...)
				for i := 0; i+1 < len(c.Content); i += 2 {
					if c.Content[i].Value == "text" {
						k := *c.Content[i]
						k.Value = "value"
						c.Content[i] = &k
					}
				}
				p = &c
			}
			var t Text
			if err := t.UnmarshalYAML(p); err != nil {
				return "", err
			}
			inner := t.Value
			// parts given as list or with markup: true are already markup
			if t.Markup == nil || !*t.Markup {
				inner = EscapeMarkup(inner)
			}
			script := strings.ToLower(t.Script)
			t.Value, t.Markup, t.Script = "", nil, ""
			set, err := flowSettings(&t)
			if err != nil {
				return "", Errorf(PosOf(p), "%s", err)
			}
			if set != "" {
				inner = "[" + inner + "]" + set
			}
			switch script {
			case "":
			case "super", "sup", "superscript":
				inner = "^{" + inner + "}"
			case "sub", "subscript":
				inner = "_{" + inner + "}"
			default:
				return "", Errorf(PosOf(p), "script: invalid value %q (use super or sub)", script)
			}
			b.WriteString(inner)
		default:
			return "", Errorf(PosOf(p), "text part expected")
		}
	}
	return b.String(), nil
}

// flowSettings returns the set fields of text settings as YAML flow
// mapping ("" if none is set).
func flowSettings(t *Text) (string, error) {
	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Style: yaml.FlowStyle}
	v := reflect.ValueOf(t).Elem()
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		tag := strings.Split(v.Type().Field(i).Tag.Get("yaml"), ",")[0]
		if f.IsZero() || tag == "" || tag == "-" {
			continue
		}
		var n yaml.Node
		if err := n.Encode(f.Interface()); err != nil {
			return "", err
		}
		setFlow(&n)
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: tag}, &n)
	}
	if len(m.Content) == 0 {
		return "", nil
	}
	out, err := yaml.Marshal(m)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(out))
	if !strings.HasPrefix(s, "{") {
		return "", fmt.Errorf("text settings cannot be written as flow mapping")
	}
	return s, nil
}

func setFlow(n *yaml.Node) {
	if n.Kind == yaml.MappingNode || n.Kind == yaml.SequenceNode {
		n.Style = yaml.FlowStyle
	}
	for _, c := range n.Content {
		setFlow(c)
	}
}
