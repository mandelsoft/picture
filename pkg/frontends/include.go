package frontends

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/spec"
)

// included descriptions of all formats
func init() {
	spec.IncludeConverter = func(name string, data []byte) (*yaml.Node, error) {
		f, ok := ForFile(name)
		if !ok {
			return nil, fmt.Errorf("unknown format of %s", name)
		}
		n, err := f.ToYAML(data)
		if err != nil {
			return nil, err
		}
		if n != nil && n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
			n = n.Content[0]
		}
		return n, nil
	}
	spec.IncludeExtensions = func() []string {
		var res []string
		for _, n := range Names() {
			f, _ := Lookup(n)
			res = append(res, f.Extensions()...)
		}
		return res
	}
}

// ParseIn parses a description with the option values of the frontend,
// resolving included files relative to dir.
func ParseIn(f Frontend, src []byte, settings map[string]string, dir string) (*spec.Document, error) {
	n, err := ToYAML(f, src, settings)
	if err != nil {
		return nil, err
	}
	return spec.ParseNodeIn(n, dir)
}
