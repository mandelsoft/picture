package spec

import (
	"strings"

	"go.yaml.in/yaml/v3"
)

// checkDefinitions checks the styles and types of a document mapping (also
// those of components and elements): a style only sets the look, it must
// not set a type; a type is based on another type (field type) and must
// not be named like a built-in type or a component.
func checkDefinitions(n *yaml.Node, components map[string]bool) error {
	switch n.Kind {
	case yaml.SequenceNode:
		for _, c := range n.Content {
			if err := checkDefinitions(c, components); err != nil {
				return err
			}
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			if k.Value == "styleScope" {
				return Errorf(PosOf(k), "styleScope is no longer supported: styles and types are searched where they are written, restyle changes their look for the elements of instances (restyle: {node: {fill: green}})")
			}
			if v.Kind == yaml.MappingNode {
				switch k.Value {
				case "styles":
					for j := 0; j+1 < len(v.Content); j += 2 {
						name := v.Content[j].Value
						if t := mapGet(v.Content[j+1], "type"); t != nil {
							return Errorf(PosOf(t), "style %q sets the type %q: a style only sets the look, types are defined in types (types: {%s: {type: %s, ...}}, used as type: %s)", name, t.Value, name, t.Value, name)
						}
					}
				case "types":
					for j := 0; j+1 < len(v.Content); j += 2 {
						name, def := v.Content[j].Value, v.Content[j+1]
						switch {
						case strings.Contains(name, "${"):
						case IsElementType(name):
							return Errorf(PosOf(v.Content[j]), "type %q: the name is a built-in element type, use another name", name)
						case components[name] && strings.Contains(name, ":"):
							q := name[:strings.LastIndex(name, ":")]
							return Errorf(PosOf(v.Content[j]), "type %q: the name is already a component of the include or scope %q, use another name", name, q)
						case components[name]:
							return Errorf(PosOf(v.Content[j]), "type %q: the name is a component, use another name", name)
						}
						if t := mapGet(def, "type"); def.Kind != yaml.MappingNode || t == nil || t.Value == "" {
							return Errorf(PosOf(v.Content[j]), "type %q: the type it is based on is missing (type: box, a component or another type)", name)
						}
					}
				}
			}
			if err := checkDefinitions(v, components); err != nil {
				return err
			}
		}
	}
	return nil
}
