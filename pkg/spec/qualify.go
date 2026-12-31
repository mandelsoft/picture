package spec

import (
	"strings"

	"go.yaml.in/yaml/v3"
)

// QualifierSeparator separates the name of a named include from the names
// of its definitions (outer:inner:name).
const QualifierSeparator = ":"

// qualify returns the definitions of an included description (a resolved
// document mapping) for a named include: the names of its styles, types,
// components and fonts get the prefix q: and the references to them in
// its definitions are renamed accordingly, so that the definitions keep
// using their local names. Styles named like built-in element types stay
// the defaults of these types, variables and functions keep their names.
func qualify(doc *yaml.Node, q string) *yaml.Node {
	qz := newQualifier(q, doc)
	res := &yaml.Node{Kind: yaml.MappingNode, Tag: doc.Tag, Line: doc.Line, Column: doc.Column}
	for i := 0; i+1 < len(doc.Content); i += 2 {
		k, v := doc.Content[i], doc.Content[i+1]
		switch k.Value {
		case "styles":
			v = qz.definitions(v, qz.styles, nil)
		case "types":
			v = qz.definitions(v, qz.types, nil)
		case "classes":
			v = qz.definitions(v, qz.classes, nil)
		case "components":
			v = qz.definitions(v, qz.types, qz.component)
		case "fonts":
			v = qz.definitions(v, qz.fonts, func(n *yaml.Node) *yaml.Node { return n })
		}
		res.Content = append(res.Content, k, v)
	}
	return res
}

// newQualifier returns the qualifier of the definitions of a document
// mapping (or a scope) with the prefix q:.
func newQualifier(q string, doc *yaml.Node) *qualifier {
	qz := &qualifier{prefix: q + QualifierSeparator, styles: map[string]bool{}, types: map[string]bool{}, fonts: map[string]bool{}, classes: map[string]bool{}}
	if c := mapGet(doc, "classes"); c != nil && c.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(c.Content); i += 2 {
			qz.classes[c.Content[i].Value] = true
		}
	}
	if s := mapGet(doc, "styles"); s != nil && s.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(s.Content); i += 2 {
			if k := s.Content[i].Value; !IsElementType(k) {
				qz.styles[k] = true
			}
		}
	}
	if t := mapGet(doc, "types"); t != nil && t.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(t.Content); i += 2 {
			qz.types[t.Content[i].Value] = true
		}
	}
	if c := mapGet(doc, "components"); c != nil && c.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(c.Content); i += 2 {
			qz.types[c.Content[i].Value] = true
		}
	}
	if f := mapGet(doc, "fonts"); f != nil && f.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(f.Content); i += 2 {
			qz.fonts[f.Content[i].Value] = true
		}
	}
	return qz
}

type qualifier struct {
	prefix                        string
	styles, types, fonts, classes map[string]bool
}

func (q *qualifier) name(n string) string { return q.prefix + n }

// definitions renames the keys of a definition mapping found in names and
// rewrites the definitions (default: as elements).
func (q *qualifier) definitions(m *yaml.Node, names map[string]bool, def func(*yaml.Node) *yaml.Node) *yaml.Node {
	if m.Kind != yaml.MappingNode {
		return m
	}
	if def == nil {
		def = func(n *yaml.Node) *yaml.Node { return q.walk(n, nil) }
	}
	res := &yaml.Node{Kind: yaml.MappingNode, Tag: m.Tag, Line: m.Line, Column: m.Column}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k := *m.Content[i]
		if names[k.Value] {
			k.Value = q.name(k.Value)
		}
		res.Content = append(res.Content, &k, def(m.Content[i+1]))
	}
	return res
}

// component rewrites a component definition: the defaults of style
// parameters and the body (its own styles hide the included ones).
func (q *qualifier) component(c *yaml.Node) *yaml.Node {
	if c.Kind != yaml.MappingNode {
		return c
	}
	res := &yaml.Node{Kind: yaml.MappingNode, Tag: c.Tag, Line: c.Line, Column: c.Column}
	local := localStyles(c, nil)
	for i := 0; i+1 < len(c.Content); i += 2 {
		k, v := c.Content[i], c.Content[i+1]
		if k.Value == "params" && v.Kind == yaml.MappingNode {
			ps := &yaml.Node{Kind: yaml.MappingNode, Tag: v.Tag, Line: v.Line, Column: v.Column}
			for j := 0; j+1 < len(v.Content); j += 2 {
				p := v.Content[j+1]
				if t := mapGet(p, "type"); p.Kind == yaml.MappingNode && t != nil && t.Value == "style" {
					p = q.rewrite(p, "default", func(d *yaml.Node) *yaml.Node { return q.styleRefs(d, local) })
				} else if p.Kind == yaml.MappingNode && mapGet(p, "default") != nil {
					p = q.rewrite(p, "default", func(d *yaml.Node) *yaml.Node { return q.walk(d, local) })
				}
				ps.Content = append(ps.Content, v.Content[j], p)
			}
			v = ps
		} else {
			v = q.walk(v, local)
		}
		res.Content = append(res.Content, k, v)
	}
	return res
}

// rewrite returns a copy of a mapping with the value of key replaced.
func (q *qualifier) rewrite(m *yaml.Node, key string, f func(*yaml.Node) *yaml.Node) *yaml.Node {
	res := *m
	res.Content = append([]*yaml.Node(nil), m.Content...)
	for i := 0; i+1 < len(res.Content); i += 2 {
		if res.Content[i].Value == key {
			res.Content[i+1] = f(res.Content[i+1])
		}
	}
	return &res
}

// localStyles returns the names of the styles, types and local components
// defined by a mapping (styles: ..., types: ..., components: ...) added to
// hidden; the names of types and components have the prefix typePrefix.
func localStyles(m *yaml.Node, hidden map[string]bool) map[string]bool {
	s, t, c := mapGet(m, "styles"), mapGet(m, "types"), mapGet(m, "components")
	empty := func(n *yaml.Node) bool { return n == nil || n.Kind != yaml.MappingNode || len(n.Content) == 0 }
	if empty(s) && empty(t) && empty(c) {
		return hidden
	}
	res := map[string]bool{}
	for k := range hidden {
		res[k] = true
	}
	if s != nil && s.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(s.Content); i += 2 {
			res[s.Content[i].Value] = true
		}
	}
	// local types and local components (components of a component)
	for _, d := range []*yaml.Node{t, c} {
		if d != nil && d.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(d.Content); i += 2 {
				res[typePrefix+d.Content[i].Value] = true
			}
		}
	}
	return res
}

// typePrefix marks the names of local types in the hidden names.
const typePrefix = "\x00type:"

// walk returns a copy of a node with the references to the included
// definitions renamed: the values of type, style and font. Names hidden
// by local styles and types are kept.
func (q *qualifier) walk(n *yaml.Node, hidden map[string]bool) *yaml.Node {
	switch n.Kind {
	case yaml.SequenceNode:
		res := *n
		res.Content = make([]*yaml.Node, len(n.Content))
		for i, c := range n.Content {
			res.Content[i] = q.walk(c, hidden)
		}
		return &res
	case yaml.MappingNode:
		hidden = localStyles(n, hidden)
		res := *n
		res.Content = make([]*yaml.Node, len(n.Content))
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			switch k.Value {
			case "type":
				v = q.scalar(v, func(s string) bool { return q.types[s] && !hidden[typePrefix+s] })
			case "style":
				v = q.styleRefs(v, hidden)
			case "class":
				v = q.classValue(v)
			case "restyle":
				v = q.restyle(v, hidden)
			case "font":
				if v.Kind == yaml.ScalarNode {
					v = q.scalar(v, func(s string) bool { return q.fonts[s] })
				} else {
					v = q.walk(v, hidden)
				}
			default:
				v = q.walk(v, hidden)
			}
			res.Content[i], res.Content[i+1] = k, v
		}
		return &res
	}
	return n
}

// styleRefs renames style references: a name, a specification or a list.
func (q *qualifier) styleRefs(n *yaml.Node, hidden map[string]bool) *yaml.Node {
	switch n.Kind {
	case yaml.ScalarNode:
		return q.scalar(n, func(s string) bool { return q.styles[s] && !hidden[s] })
	case yaml.SequenceNode:
		res := *n
		res.Content = make([]*yaml.Node, len(n.Content))
		for i, c := range n.Content {
			res.Content[i] = q.styleRefs(c, hidden)
		}
		return &res
	}
	return q.walk(n, hidden)
}

// scalar returns a scalar with the qualified name if sel selects it.
func (q *qualifier) scalar(n *yaml.Node, sel func(string) bool) *yaml.Node {
	if n.Kind != yaml.ScalarNode || strings.Contains(n.Value, "${") || !sel(n.Value) {
		return n
	}
	res := *n
	res.Value = q.name(n.Value)
	return &res
}
