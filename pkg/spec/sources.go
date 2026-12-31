package spec

import (
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/datauri"
)

// resolveSources lets the relative images (src) of a description refer to
// the directory or URL dir of the description (an included one, a library
// entry like lib/std/flags/svg/de.svg, or the description rendered): relative
// files and URLs are relative to the description that names them. Values
// starting with an expression (${...}) are kept (they may be given from
// outside, like parameters), others may contain expressions
// (svg/${iso}.svg).
func resolveSources(n *yaml.Node, dir string) {
	if n == nil || dir == "" {
		return
	}
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			if v := n.Content[i+1]; n.Content[i].Value == "src" && v.Kind == yaml.ScalarNode {
				v.Value = relativeSource(v.Value, dir)
			} else {
				resolveSources(v, dir)
			}
		}
	case yaml.SequenceNode, yaml.DocumentNode:
		for _, c := range n.Content {
			resolveSources(c, dir)
		}
	}
}

// relativeSource returns a relative src resolved against dir.
func relativeSource(src, dir string) string {
	if src == "" || strings.HasPrefix(src, "${") || IsURL(src) || datauri.Is(src) || filepath.IsAbs(src) || strings.HasPrefix(src, "/") {
		return src
	}
	if IsURL(dir) {
		if !strings.HasSuffix(dir, "/") {
			dir += "/"
		}
		return dir + strings.TrimPrefix(src, "./")
	}
	return strings.TrimSuffix(filepath.ToSlash(dir), "/") + "/" + strings.TrimPrefix(src, "./")
}
