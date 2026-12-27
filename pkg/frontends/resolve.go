package frontends

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/datauri"
	"github.com/mandelsoft/picture/pkg/font"
	"github.com/mandelsoft/picture/pkg/spec"
)

// fontKeys are the fields of font definitions with font files.
var fontKeys = []string{"regular", "bold", "italic", "boldItalic"}

// Resolve returns a self-contained version of a description given by its
// YAML representation, which can be rendered without file system (for
// example in the browser, see web/README.md):
//
//   - the definitions of the included descriptions are merged into it
//     (see spec.ResolveIncludes), it has no include,
//   - images (src, relative to the description naming them) and font files
//     (relative to dir) are given as data URIs,
//   - the fonts found in the font directories (fontDirs, systemFonts) are
//     given by their files: the defined ones (fonts) and the ones used by
//     the font fields given in place (not by expressions).
//
// dir is the directory of the description ("" for the working directory).
// Values given by expressions (${...}) are kept as they are.
func Resolve(n *yaml.Node, dir string) (*yaml.Node, error) {
	m := clone(n)
	if m != nil && m.Kind == yaml.DocumentNode && len(m.Content) > 0 {
		m = m.Content[0]
	}
	if m == nil || m.Kind != yaml.MappingNode {
		return m, nil
	}
	m, err := spec.ResolveIncludes(m, dir)
	if err != nil {
		return nil, err
	}
	m = clone(m)
	path := func(p string) string {
		if filepath.IsAbs(p) || dir == "" {
			return p
		}
		return filepath.Join(dir, p)
	}
	if err := inlineImages(m); err != nil {
		return nil, err
	}
	fonts := mapValue(m, "fonts")
	if err := fontDirFonts(m, fonts, path); err != nil {
		return nil, err
	}
	if fonts = mapValue(m, "fonts"); fonts != nil {
		if fonts.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("fonts: a mapping expected")
		}
		for i := 0; i+1 < len(fonts.Content); i += 2 {
			name, v := fonts.Content[i].Value, fonts.Content[i+1]
			if v.Kind == yaml.ScalarNode {
				if err := inline(v, path(v.Value), "font "+name); err != nil {
					return nil, err
				}
				continue
			}
			for _, k := range fontKeys {
				if f := mapValue(v, k); f != nil && f.Kind == yaml.ScalarNode && f.Value != "" {
					if err := inline(f, path(f.Value), "font "+name); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	return m, nil
}

// inlineImages replaces the image files of the src fields by data URIs.
func inlineImages(n *yaml.Node) error {
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			if k.Value == "src" && v.Kind == yaml.ScalarNode {
				if err := inline(v, v.Value, "src"); err != nil {
					return err
				}
				continue
			}
			if err := inlineImages(v); err != nil {
				return err
			}
		}
	case yaml.SequenceNode:
		for _, c := range n.Content {
			if err := inlineImages(c); err != nil {
				return err
			}
		}
	}
	return nil
}

// inline replaces a file name by the data URI of the file (not for data
// URIs, URLs, loaded when rendered, expressions and empty values).
func inline(v *yaml.Node, file, what string) error {
	if v.Value == "" || datauri.Is(v.Value) || spec.IsURL(v.Value) || strings.Contains(v.Value, "${") {
		return nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	mime := datauri.TypeOf(file)
	if mime == "" {
		return fmt.Errorf("%s: unknown type of %s", what, file)
	}
	v.Value, v.Tag, v.Style = datauri.Encode(data, mime), "!!str", 0
	return nil
}

// fontDirFonts gives the fonts found in the font directories by their
// files and removes fontDirs and systemFonts.
func fontDirFonts(m, fonts *yaml.Node, path func(string) string) error {
	dirs := mapValue(m, "fontDirs")
	system := mapValue(m, "systemFonts")
	if dirs == nil && system == nil {
		return nil
	}
	reg := font.NewRegistry()
	if dirs != nil {
		var list []string
		if err := dirs.Decode(&list); err != nil {
			return fmt.Errorf("fontDirs: %w", err)
		}
		for _, d := range list {
			reg.AddDirs(path(d))
		}
	}
	if system != nil {
		var on bool
		if err := system.Decode(&on); err != nil {
			return fmt.Errorf("systemFonts: %w", err)
		}
		if on {
			reg.AddDirs(font.SystemDirs()...)
		}
	}
	mapDelete(m, "fontDirs")
	mapDelete(m, "systemFonts")
	if fonts == nil {
		fonts = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	}
	defined := map[string]bool{}
	setFiles := func(name string, v *yaml.Node) *yaml.Node {
		files, ok := reg.Files(name)
		if !ok {
			return v
		}
		if v == nil || v.Kind == yaml.ScalarNode {
			if v != nil && v.Value != "" {
				return v
			}
			v = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		}
		for _, k := range fontKeys {
			if f := mapValue(v, k); f != nil && f.Value != "" {
				return v // given by files
			}
		}
		for st, k := range fontKeys {
			if files[st] != "" {
				// absolute: the paths of the font files are relative to dir
				p, err := filepath.Abs(files[st])
				if err != nil {
					p = files[st]
				}
				mapSet(v, k, p)
			}
		}
		return v
	}
	for i := 0; i+1 < len(fonts.Content); i += 2 {
		name := fonts.Content[i].Value
		defined[strings.ToLower(name)] = true
		fonts.Content[i+1] = setFiles(name, fonts.Content[i+1])
	}
	for _, list := range usedFonts(m, nil) {
		for _, name := range strings.Split(list, ",") {
			name = strings.Trim(strings.TrimSpace(name), `"'`)
			if name == "" || defined[strings.ToLower(name)] {
				continue
			}
			defined[strings.ToLower(name)] = true
			if v := setFiles(name, nil); v != nil {
				fonts.Content = append(fonts.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: name}, v)
			}
		}
	}
	if len(fonts.Content) > 0 && mapValue(m, "fonts") == nil {
		m.Content = append([]*yaml.Node{{Kind: yaml.ScalarNode, Tag: "!!str", Value: "fonts"}, fonts}, m.Content...)
	}
	return nil
}

// usedFonts returns the values of the font fields given in place.
func usedFonts(n *yaml.Node, res []string) []string {
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			if k.Value == "font" && v.Kind == yaml.ScalarNode && !strings.Contains(v.Value, "${") {
				res = append(res, v.Value)
				continue
			}
			if k.Value != "fonts" {
				res = usedFonts(v, res)
			}
		}
	case yaml.SequenceNode:
		for _, c := range n.Content {
			res = usedFonts(c, res)
		}
	}
	return res
}

// clone returns a deep copy of a node (aliases are resolved).
func clone(n *yaml.Node) *yaml.Node {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.AliasNode && n.Alias != nil {
		return clone(n.Alias)
	}
	c := *n
	c.Content = nil
	c.Anchor = ""
	for _, e := range n.Content {
		c.Content = append(c.Content, clone(e))
	}
	return &c
}

func mapValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func mapSet(m *yaml.Node, key, value string) {
	v := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = v
			return
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
}

func mapDelete(m *yaml.Node, key string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}

// ResolveWith converts a description into a self-contained one in another
// format (see Resolve), with the option values of the frontend of the
// description; dir is its directory.
func ResolveWith(src []byte, from Frontend, settings map[string]string, dir string, to Frontend) ([]byte, error) {
	n, err := ToYAML(from, src, settings)
	if err != nil {
		return nil, err
	}
	if n, err = Resolve(n, dir); err != nil {
		return nil, err
	}
	return to.FromYAML(n)
}
