package spec

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// IncludeLoader loads an included description: ref is the entry of
// include, dir the directory of the including description ("" for the
// working directory). It returns the YAML representation (the mapping of
// the document) and the directory of the included description, used for
// its own includes. The default is LoadInclude.
var IncludeLoader func(ref, dir string) (*yaml.Node, string, error)

// includedKeys are the definitions taken from included descriptions.
var includedKeys = []string{"vars", "functions", "styles", "components", "fonts"}

// resolveIncludes merges the definitions of the included descriptions of
// a document mapping into it: variables, functions, styles, components and
// fonts. Definitions of the document override included ones, later
// includes override earlier ones. The elements and settings of included
// descriptions are ignored.
func resolveIncludes(m *yaml.Node, dir string, active []string) (*yaml.Node, error) {
	inc := mapGet(m, "include")
	if inc == nil {
		return m, nil
	}
	var refs []*yaml.Node
	switch inc.Kind {
	case yaml.ScalarNode:
		refs = []*yaml.Node{inc}
	case yaml.SequenceNode:
		refs = inc.Content
	default:
		return nil, errorf(inc, "include: a description or a list of descriptions expected")
	}
	if IncludeLoader == nil {
		return nil, errorf(inc, "include: no loader for included descriptions (import package frontends)")
	}
	merged := map[string]*yaml.Node{}
	for _, r := range refs {
		// a named include: {name: q, ref: description}
		qual := ""
		if r.Kind == yaml.MappingNode {
			var e struct {
				Name string `yaml:"name"`
				Ref  string `yaml:"ref"`
			}
			if err := decodeStrict(r, &e); err != nil {
				return nil, err
			}
			if !isName(e.Name) {
				return nil, errorf(r, "include: invalid name %q (a name qualifies the definitions of the description)", e.Name)
			}
			ref := mapGet(r, "ref")
			if ref == nil || e.Ref == "" {
				return nil, errorf(r, "include: ref (the description) expected")
			}
			qual, r = e.Name, ref
		}
		if r.Kind != yaml.ScalarNode || r.Value == "" {
			return nil, errorf(r, "include: name of a description expected")
		}
		key := dir + "|" + r.Value
		for _, a := range active {
			if a == key {
				return nil, errorf(r, "include: %s includes itself", r.Value)
			}
		}
		n, idir, err := IncludeLoader(r.Value, dir)
		if err != nil {
			return nil, errorf(r, "include %s: %s", r.Value, err)
		}
		if n == nil || n.Kind != yaml.MappingNode {
			continue
		}
		if n, err = resolveIncludes(n, idir, append(active, key)); err != nil {
			return nil, fmt.Errorf("include %s: %w", r.Value, err)
		}
		if qual != "" {
			n = qualify(n, qual)
		}
		for _, k := range includedKeys {
			if v := mapGet(n, k); v != nil {
				merged[k] = mergeMappings(merged[k], v)
			}
		}
	}
	res := &yaml.Node{Kind: yaml.MappingNode, Tag: m.Tag, Line: m.Line, Column: m.Column}
	done := map[string]bool{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		if k.Value == "include" {
			continue
		}
		if inc, ok := merged[k.Value]; ok {
			v = mergeMappings(inc, v)
			done[k.Value] = true
		}
		res.Content = append(res.Content, k, v)
	}
	// included definitions first: variables and functions may be used by
	// the definitions of the document
	var pre []*yaml.Node
	for _, k := range includedKeys {
		if v, ok := merged[k]; ok && !done[k] {
			pre = append(pre, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, v)
		}
	}
	res.Content = append(pre, res.Content...)
	return res, nil
}

// mergeMappings returns the entries of a and b, b overriding a (both
// mappings; other nodes: b).
func mergeMappings(a, b *yaml.Node) *yaml.Node {
	if a == nil {
		return b
	}
	if a.Kind != yaml.MappingNode || b.Kind != yaml.MappingNode {
		return b
	}
	res := &yaml.Node{Kind: yaml.MappingNode, Tag: b.Tag, Line: b.Line, Column: b.Column}
	keys := map[string]bool{}
	for i := 0; i+1 < len(b.Content); i += 2 {
		keys[entryKey(b.Content[i].Value)] = true
	}
	for i := 0; i+1 < len(a.Content); i += 2 {
		if !keys[entryKey(a.Content[i].Value)] {
			res.Content = append(res.Content, a.Content[i], a.Content[i+1])
		}
	}
	res.Content = append(res.Content, b.Content...)
	return res
}

// entryKey is the name of a definition: functions are given as
// name(params).
func entryKey(k string) string {
	if i := strings.Index(k, "("); i >= 0 {
		return strings.TrimSpace(k[:i])
	}
	return k
}
