package spec

import (
	"fmt"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"
)

// IncludeLoader loads an included description: ref is the path of the
// include, rng the accepted range of versions ("" for all), dir the
// directory (or URL) of the including description ("" for the working
// directory) and root the search root of the including library ("" for
// none). The default is LoadInclude.
var IncludeLoader func(ref, rng, dir, root string) (*Loaded, error)

// libraryRoots are the search roots of the directories of loaded
// libraries: the includes of libraries in them are also searched there.
var libraryRoots sync.Map

// OwnNamespace is the label of an include into the own namespace (like
// import . in Go): include: [.: std/cloud].
const OwnNamespace = "."

// includeEntry is an entry of include.
type includeEntry struct {
	node  *yaml.Node // the entry
	label string     // the namespace ("" for the default: the name of the library)
	ref   string     // the path
	rng   string     // the accepted range of versions
}

// includeEntries returns the entries of include: a path (cloud,
// cloud@^v1.2, ./shapes.yaml), the short form label: path, or the long
// form {name: label, ref: path, version: range}.
func includeEntries(inc *yaml.Node) ([]includeEntry, error) {
	var refs []*yaml.Node
	switch inc.Kind {
	case yaml.ScalarNode, yaml.MappingNode:
		refs = []*yaml.Node{inc}
	case yaml.SequenceNode:
		refs = inc.Content
	default:
		return nil, errorf(inc, "include: a description or a list of descriptions expected")
	}
	var res []includeEntry
	for _, r := range refs {
		e := includeEntry{node: r}
		switch r.Kind {
		case yaml.ScalarNode:
			e.ref = r.Value
		case yaml.MappingNode:
			long := len(r.Content) > 0
			for i := 0; i < len(r.Content); i += 2 {
				if k := r.Content[i].Value; k != "name" && k != "ref" && k != "version" {
					long = false
				}
			}
			switch {
			case long:
				var l struct {
					Name    string `yaml:"name"`
					Ref     string `yaml:"ref"`
					Version string `yaml:"version"`
				}
				if err := decodeStrict(r, &l); err != nil {
					return nil, err
				}
				if l.Ref == "" {
					return nil, errorf(r, "include: ref (the description) expected")
				}
				e.label, e.ref, e.rng = l.Name, l.Ref, l.Version
			case len(r.Content) == 2 && r.Content[1].Kind == yaml.ScalarNode:
				// the short form label: path
				e.label, e.ref = r.Content[0].Value, r.Content[1].Value
				if e.label == "" {
					return nil, errorf(r, "include: a label expected")
				}
			default:
				return nil, errorf(r, "include: an entry is a path (cloud, ./shapes.yaml), label: path or {name: label, ref: path, version: range}")
			}
		default:
			return nil, errorf(r, "include: an entry is a path (cloud, ./shapes.yaml), label: path or {name: label, ref: path, version: range}")
		}
		if e.rng == "" {
			// path@range: the range after the last @ (not of a URL)
			if i := strings.LastIndex(e.ref, "@"); i >= 0 && !strings.Contains(e.ref[i+1:], "/") {
				e.ref, e.rng = e.ref[:i], e.ref[i+1:]
				if e.rng == "" {
					return nil, errorf(r, "include %s: a range of versions expected after @", e.ref)
				}
			}
		}
		if e.ref == "" {
			return nil, errorf(r, "include: name of a description expected")
		}
		if e.label != "" && e.label != OwnNamespace && !isName(e.label) {
			return nil, errorf(r, "include: invalid label %q (a name: the namespace of the definitions of the description, or . for the own namespace)", e.label)
		}
		res = append(res, e)
	}
	return res, nil
}

// defaultLabel returns the default namespace of an included description:
// the last element of the name of the library (as a name).
func defaultLabel(name string) string {
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	return name
}

// includedKeys are the definitions taken from included descriptions.
var includedKeys = []string{"vars", "functions", "styles", "types", "classes", "components", "fonts"}

// ResolveIncludes merges the definitions of the included descriptions of
// a document mapping into it: variables, functions, styles, types,
// components and fonts. Definitions of the document override included ones, later
// includes override earlier ones. The elements and settings of included
// descriptions are ignored. The result has no include. dir is the
// directory of the description ("" for the working directory); relative
// images (src) are resolved against the directories of the descriptions
// naming them.
func ResolveIncludes(m *yaml.Node, dir string) (*yaml.Node, error) {
	resolveSources(m, dir)
	res, _, err := resolveIncludes(m, dir, nil)
	if err != nil {
		return nil, err
	}
	return resolveScopes(res, dir, nil)
}

// resolveIncludes resolves the includes; active are the descriptions being
// included (to detect cycles). It also returns the included descriptions
// of the included components by name (see Component.Source).
func resolveIncludes(m *yaml.Node, dir string, active []string) (*yaml.Node, map[string]string, error) {
	inc := mapGet(m, "include")
	if inc == nil {
		return m, nil, nil
	}
	sources := map[string]string{}
	if IncludeLoader == nil {
		return nil, nil, errorf(inc, "include: no loader for included descriptions (import package frontends)")
	}
	entries, err := includeEntries(inc)
	if err != nil {
		return nil, nil, err
	}
	root := ""
	if v, ok := libraryRoots.Load(dir); ok {
		root = v.(string)
	}
	merged := map[string]*yaml.Node{}
	labels := map[string]string{}
	for _, e := range entries {
		r := e.node
		key := dir + "|" + e.ref + "@" + e.rng
		for _, a := range active {
			if a == key {
				return nil, nil, errorf(r, "include: %s includes itself", e.ref)
			}
		}
		l, err := IncludeLoader(e.ref, e.rng, dir, root)
		if err != nil {
			return nil, nil, errorf(r, "include %s: %s", e.ref, err)
		}
		n, idir := l.Node, l.Dir
		if l.Root != "" {
			libraryRoots.Store(idir, l.Root)
		}
		if n == nil || n.Kind != yaml.MappingNode {
			continue
		}
		if err := checkVersion(n); err != nil {
			return nil, nil, fmt.Errorf("include %s: %w", e.ref, err)
		}
		if err := checkLibraryHeader(n); err != nil {
			return nil, nil, fmt.Errorf("include %s: %w", e.ref, err)
		}
		qual := e.label
		if qual == "" {
			qual = defaultLabel(l.Name)
			if !isName(qual) {
				return nil, nil, errorf(r, "include %s: the name %q is no label, give one (label: %s)", e.ref, qual, e.ref)
			}
		}
		if qual == OwnNamespace {
			qual = ""
		} else {
			if other, ok := labels[qual]; ok {
				return nil, nil, errorf(r, "include %s: the label %q is already used for %s (give another one: label: %s)", e.ref, qual, other, e.ref)
			}
			labels[qual] = e.ref
		}
		// the images relative to the included description
		resolveSources(n, idir)
		n, inner, err := resolveIncludes(n, idir, append(active, key))
		if err != nil {
			return nil, nil, fmt.Errorf("include %s: %w", e.ref, err)
		}
		if n, err = resolveScopes(n, idir, append(active, key)); err != nil {
			return nil, nil, fmt.Errorf("include %s: %w", e.ref, err)
		}
		if qual != "" {
			n = qualify(n, qual)
		}
		if defs := mapGet(n, "components"); defs != nil && defs.Kind == yaml.MappingNode {
			for i := 0; i < len(defs.Content); i += 2 {
				name := defs.Content[i].Value
				src, ok := inner[strings.TrimPrefix(name, qual+QualifierSeparator)]
				if qual == "" {
					src, ok = inner[name]
				}
				if !ok {
					src = e.ref
				}
				sources[name] = src
			}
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
	// components of the document override included ones
	if defs := mapGet(m, "components"); defs != nil && defs.Kind == yaml.MappingNode {
		for i := 0; i < len(defs.Content); i += 2 {
			delete(sources, defs.Content[i].Value)
		}
	}
	return res, sources, nil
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
