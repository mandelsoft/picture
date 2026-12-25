package spec

import (
	"strings"

	"go.yaml.in/yaml/v3"
)

// PathData is the path data of a path element. In YAML it is a string or
// a list of segments: each a string ("L 10 20") or a list of the command
// and its numbers ([L, 10, 20]).
type PathData string

func (p *PathData) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		*p = PathData(n.Value)
		return nil
	case yaml.SequenceNode:
		var parts []string
		for _, s := range n.Content {
			switch s.Kind {
			case yaml.ScalarNode:
				parts = append(parts, s.Value)
			case yaml.SequenceNode:
				var seg []string
				for _, v := range s.Content {
					if v.Kind != yaml.ScalarNode {
						return Errorf(PosOf(v), "path: a segment is a list of a command and numbers")
					}
					seg = append(seg, v.Value)
				}
				parts = append(parts, strings.Join(seg, " "))
			default:
				return Errorf(PosOf(s), "path: a segment is a string or a list")
			}
		}
		*p = PathData(strings.Join(parts, " "))
		return nil
	}
	return Errorf(PosOf(n), "path: path data (a string) or a list of segments expected")
}
