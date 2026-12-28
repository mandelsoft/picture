package spec

import (
	"strings"

	"go.yaml.in/yaml/v3"
)

// scopeKeys are the definitions of a scope element taken into the
// document with qualified names.
var scopeKeys = []string{"styles", "types", "classes", "components", "fonts"}

// resolveScopes replaces the scope elements of a document mapping (the
// elements of the document and of its groups and scopes, type: scope) by
// groups: a scope is written like a document (styles, types, classes,
// components, fonts, restyle, include, elements, nested scopes); its
// definitions are moved into the document with the qualified names
// name:def (nested scopes outer:inner:def), the references to them in the
// scope use the local names. Names not defined in a scope are those of the
// enclosing scopes and the document.
func resolveScopes(m *yaml.Node, dir string, active []string) (*yaml.Node, error) {
	els := mapGet(m, "elements")
	if els == nil || els.Kind != yaml.SequenceNode || !hasScope(els) {
		return m, nil
	}
	defs := map[string]*yaml.Node{}
	nels, err := scopeElements(els, dir, active, defs)
	if err != nil {
		return nil, err
	}
	res := &yaml.Node{Kind: yaml.MappingNode, Tag: m.Tag, Line: m.Line, Column: m.Column}
	done := map[string]bool{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		switch {
		case k.Value == "elements":
			v = nels
		case defs[k.Value] != nil:
			v = mergeMappings(defs[k.Value], v)
			done[k.Value] = true
		}
		res.Content = append(res.Content, k, v)
	}
	for _, k := range scopeKeys {
		if d := defs[k]; d != nil && !done[k] {
			res.Content = append(res.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, d)
		}
	}
	return res, nil
}

// hasScope reports whether a list of elements contains a scope (also in
// groups).
func hasScope(els *yaml.Node) bool {
	for _, e := range els.Content {
		if e.Kind != yaml.MappingNode {
			continue
		}
		if t := mapGet(e, "type"); t != nil && t.Value == "scope" {
			return true
		}
		if c := mapGet(e, "elements"); c != nil && c.Kind == yaml.SequenceNode && hasScope(c) {
			return true
		}
	}
	return false
}

// scopeElements returns the elements with the scopes replaced by groups,
// their qualified definitions added to defs.
func scopeElements(els *yaml.Node, dir string, active []string, defs map[string]*yaml.Node) (*yaml.Node, error) {
	res := *els
	res.Content = make([]*yaml.Node, len(els.Content))
	for i, e := range els.Content {
		res.Content[i] = e
		if e.Kind != yaml.MappingNode {
			continue
		}
		t := mapGet(e, "type")
		if t != nil && t.Value == "scope" {
			g, err := scopeGroup(e, dir, active, defs)
			if err != nil {
				return nil, err
			}
			res.Content[i] = g
			continue
		}
		if c := mapGet(e, "elements"); c != nil && c.Kind == yaml.SequenceNode && hasScope(c) {
			nc, err := scopeElements(c, dir, active, defs)
			if err != nil {
				return nil, err
			}
			res.Content[i] = replaceValue(e, "elements", nc)
		}
	}
	return &res, nil
}

// scopeGroup resolves a scope element: its includes and nested scopes,
// the qualification of its definitions (added to defs); it returns the
// group of its elements.
func scopeGroup(e *yaml.Node, dir string, active []string, defs map[string]*yaml.Node) (*yaml.Node, error) {
	name := mapGet(e, "name")
	if name == nil || !isName(name.Value) {
		return nil, errorf(e, "scope: a name expected (the qualifier of its definitions, name:def)")
	}
	for _, k := range []string{"vars", "functions", "defaults"} {
		if v := mapGet(e, k); v != nil {
			return nil, errorf(v, "scope %s: %s are not possible in scopes (they are those of the document)", name.Value, k)
		}
	}
	// the scope as a document: its includes and nested scopes
	body, _, err := resolveIncludes(e, dir, active)
	if err != nil {
		return nil, err
	}
	body, err = resolveScopes(body, dir, active)
	if err != nil {
		return nil, err
	}
	q := name.Value
	qz := newQualifier(q, body)
	g := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: e.Line, Column: e.Column}
	for i := 0; i+1 < len(body.Content); i += 2 {
		k, v := body.Content[i], body.Content[i+1]
		switch k.Value {
		case "type":
			v = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "group", Line: v.Line, Column: v.Column}
		case "styles", "types", "classes", "components", "fonts":
			var d *yaml.Node
			switch k.Value {
			case "styles":
				d = qz.definitions(v, qz.styles, nil)
			case "types":
				d = qz.definitions(v, qz.types, nil)
			case "classes":
				d = qz.definitions(v, qz.classes, nil)
			case "components":
				d = qz.definitions(v, qz.types, qz.component)
			case "fonts":
				d = qz.definitions(v, qz.fonts, func(n *yaml.Node) *yaml.Node { return n })
			}
			defs[k.Value] = mergeMappings(defs[k.Value], d)
			continue
		case "restyle":
			v = qz.restyle(v, nil)
		case "gap":
			// like in the document: the distance of the elements placed by flow
			k = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "flowGap", Line: k.Line, Column: k.Column}
		case "name":
		default:
			v = qz.walk(v, nil)
		}
		g.Content = append(g.Content, k, v)
	}
	return g, nil
}

// isQualifiedName reports whether s is a name, optionally qualified by
// scopes or named includes (outer:inner:name).
func isQualifiedName(s string) bool {
	for _, p := range strings.Split(s, QualifierSeparator) {
		if !isName(p) {
			return false
		}
	}
	return true
}

// replaceValue returns a copy of a mapping with the value of key replaced.
func replaceValue(m *yaml.Node, key string, v *yaml.Node) *yaml.Node {
	res := *m
	res.Content = append([]*yaml.Node(nil), m.Content...)
	for i := 0; i+1 < len(res.Content); i += 2 {
		if res.Content[i].Value == key {
			res.Content[i+1] = v
		}
	}
	return &res
}

// classValue returns a class reference (class: name or a list) with the
// qualified names of the classes selected by sel.
func (q *qualifier) classValue(n *yaml.Node) *yaml.Node {
	switch n.Kind {
	case yaml.ScalarNode:
		return q.scalar(n, func(s string) bool { return q.classes[s] })
	case yaml.SequenceNode:
		res := *n
		res.Content = make([]*yaml.Node, len(n.Content))
		for i, c := range n.Content {
			res.Content[i] = q.classValue(c)
		}
		return &res
	}
	return n
}

// restyle returns the restyles with the keys renamed: styles, types and
// components of the scope, classes (~class, type~class, .path~class).
func (q *qualifier) restyle(m *yaml.Node, hidden map[string]bool) *yaml.Node {
	if m.Kind != yaml.MappingNode {
		return q.walk(m, hidden)
	}
	res := *m
	res.Content = make([]*yaml.Node, len(m.Content))
	for i := 0; i+1 < len(m.Content); i += 2 {
		k := *m.Content[i]
		sel, class, isClass := strings.Cut(k.Value, "~")
		if isClass && q.classes[class] {
			class = q.name(class)
		}
		switch {
		case strings.HasPrefix(sel, "."), sel == "":
		case q.styles[sel] && !hidden[sel], q.types[sel] && !hidden[typePrefix+sel]:
			sel = q.name(sel)
		}
		if isClass {
			k.Value = sel + "~" + class
		} else {
			k.Value = sel
		}
		res.Content[i], res.Content[i+1] = &k, q.walk(m.Content[i+1], hidden)
	}
	return &res
}
