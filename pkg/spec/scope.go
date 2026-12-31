package spec

import (
	"fmt"
	"sort"
	"strings"

	"github.com/mandelsoft/picture/pkg/expr"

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
	return resolveScopesIn(m, dir, active, []*yaml.Node{mapGet(m, "components")})
}

// resolveScopesIn is resolveScopes with the components of the enclosing
// levels (innermost first, the document last) for the from of scopes.
func resolveScopesIn(m *yaml.Node, dir string, active []string, outer []*yaml.Node) (*yaml.Node, error) {
	els := mapGet(m, "elements")
	if els == nil || els.Kind != yaml.SequenceNode || !hasScope(els) {
		return m, nil
	}
	defs := map[string]*yaml.Node{}
	nels, err := scopeElements(els, dir, active, defs, outer)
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
		if mapGet(e, "scope") != nil {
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
func scopeElements(els *yaml.Node, dir string, active []string, defs map[string]*yaml.Node, outer []*yaml.Node) (*yaml.Node, error) {
	res := *els
	res.Content = make([]*yaml.Node, len(els.Content))
	type splice struct {
		at  int
		els []*yaml.Node
	}
	var spliced []splice
	for i, e := range els.Content {
		res.Content[i] = e
		if e.Kind != yaml.MappingNode {
			continue
		}
		t := mapGet(e, "type")
		if sc := mapGet(e, "scope"); sc != nil && (t == nil || t.Value != "scope") {
			// an instance with scope: the instance (without scope) and a
			// scope with from the component of the instance and its
			// parameters
			if t == nil || sc.Kind != yaml.ScalarNode || !isName(sc.Value) {
				return nil, errorf(sc, "scope: a name expected (the scope of the definitions of the component of the instance)")
			}
			if lookupComponent(t.Value, outer) == nil {
				return nil, errorf(sc, "scope %s: only possible for instances of components (%q is no component)", sc.Value, t.Value)
			}
			inst := &yaml.Node{Kind: yaml.MappingNode, Tag: e.Tag, Line: e.Line, Column: e.Column}
			str := func(s string, at *yaml.Node) *yaml.Node {
				return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s, Line: at.Line, Column: at.Column}
			}
			sn := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: sc.Line, Column: sc.Column}
			sn.Content = append(sn.Content, str("type", sc), str("scope", sc), str("name", sc), sc, str("from", t), str(t.Value, t))
			for j := 0; j+1 < len(e.Content); j += 2 {
				if e.Content[j].Value == "scope" {
					continue
				}
				if e.Content[j].Value == "params" {
					sn.Content = append(sn.Content, e.Content[j], e.Content[j+1])
				}
				inst.Content = append(inst.Content, e.Content[j], e.Content[j+1])
			}
			g, err := scopeGroup(sn, dir, active, defs, outer)
			if err != nil {
				return nil, err
			}
			res.Content[i] = inst
			if c := mapGet(inst, "elements"); c != nil && c.Kind == yaml.SequenceNode && hasScope(c) {
				nc, err := scopeElements(c, dir, active, defs, outer)
				if err != nil {
					return nil, err
				}
				res.Content[i] = replaceValue(inst, "elements", nc)
			}
			_ = g // a scope of an instance has no elements
			continue
		}
		if t != nil && t.Value == "scope" {
			g, err := scopeGroup(e, dir, active, defs, outer)
			if err != nil {
				return nil, err
			}
			spliced = append(spliced, splice{i, g})
			continue
		}
		if c := mapGet(e, "elements"); c != nil && c.Kind == yaml.SequenceNode && hasScope(c) {
			nc, err := scopeElements(c, dir, active, defs, outer)
			if err != nil {
				return nil, err
			}
			res.Content[i] = replaceValue(e, "elements", nc)
		}
	}
	// the elements of the scopes take their place (a scope is a namespace,
	// not an object: they are elements of the enclosing level)
	for k := len(spliced) - 1; k >= 0; k-- {
		sp := spliced[k]
		res.Content = append(res.Content[:sp.at], append(append([]*yaml.Node(nil), sp.els...), res.Content[sp.at+1:]...)...)
	}
	return &res, nil
}

// scopeGroup resolves a scope element: its includes and nested scopes,
// the qualification of its definitions (added to defs); it returns the
// group of its elements.
func scopeGroup(e *yaml.Node, dir string, active []string, defs map[string]*yaml.Node, outer []*yaml.Node) ([]*yaml.Node, error) {
	name := mapGet(e, "name")
	if name == nil || !isName(name.Value) {
		return nil, errorf(e, "scope: a name expected (the qualifier of its definitions, name:def)")
	}
	for i := 0; i+1 < len(e.Content); i += 2 {
		k := e.Content[i]
		switch k.Value {
		case "name", "type", "styles", "types", "classes", "components", "fonts", "include", "restyle", "elements", "from", "params":
		case "vars", "functions", "defaults":
			return nil, errorf(k, "scope %s: %s are not possible in scopes (they are those of the document)", name.Value, k.Value)
		default:
			return nil, errorf(k, "scope %s: %s is not possible: a scope is a namespace, not an object (use a group in it for a frame, a position or a layout)", name.Value, k.Value)
		}
	}
	// from: the definitions of a component with its parameters
	from, params := mapGet(e, "from"), mapGet(e, "params")
	var kit *yaml.Node
	switch {
	case from != nil:
		if kit = lookupComponent(from.Value, outer); kit == nil {
			return nil, errorf(from, "scope %s: from: unknown component %q", name.Value, from.Value)
		}
	case params != nil:
		return nil, errorf(params, "scope %s: params are only possible with from (the parameters of the component)", name.Value)
	}
	// the scope as a document: its includes and nested scopes
	body, _, err := resolveIncludes(e, dir, active)
	if err != nil {
		return nil, err
	}
	body, err = resolveScopesIn(body, dir, active, append([]*yaml.Node{mapGet(body, "components")}, outer...))
	if err != nil {
		return nil, err
	}
	q := name.Value
	if kit != nil {
		if body, err = withScopeOf(body, kit, params, name.Value); err != nil {
			return nil, err
		}
	}
	qz := newQualifier(q, body)
	if kit != nil {
		qz.provided(kit)
	}
	var restyle *yaml.Node
	var els []*yaml.Node
	for i := 0; i+1 < len(body.Content); i += 2 {
		k, v := body.Content[i], body.Content[i+1]
		switch k.Value {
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
		case "restyle":
			for j := 0; v.Kind == yaml.MappingNode && j+1 < len(v.Content); j += 2 {
				if sel := v.Content[j].Value; strings.HasPrefix(sel, ".") {
					return nil, errorf(v.Content[j], "scope %s: restyle %s: paths are not possible in scopes (a scope is no object; restyle the element itself or use a group)", q, sel)
				}
			}
			restyle = qz.restyle(v, nil)
		case "elements":
			if v.Kind != yaml.SequenceNode {
				return nil, errorf(v, "scope %s: elements must be a list", q)
			}
			els = v.Content
		}
	}
	str := func(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }
	res := make([]*yaml.Node, 0, len(els))
	for _, el := range els {
		if el.Kind != yaml.MappingNode {
			res = append(res, el)
			continue
		}
		// the element in the namespace of the scope, with its restyles
		ns, rs := q, &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		if restyle != nil {
			rs.Content = append(rs.Content, restyle)
		}
		plain := &yaml.Node{Kind: yaml.MappingNode, Tag: el.Tag, Line: el.Line, Column: el.Column}
		for j := 0; j+1 < len(el.Content); j += 2 {
			k, v := el.Content[j], el.Content[j+1]
			switch k.Value {
			case "namespace":
				ns = q + QualifierSeparator + v.Value
			case "scopeRestyle":
				for _, m := range v.Content {
					rs.Content = append(rs.Content, qz.restyle(m, nil))
				}
			default:
				plain.Content = append(plain.Content, k, v)
			}
		}
		n := qz.walk(plain, nil)
		n.Content = append(n.Content, str("namespace"), str(ns))
		if len(rs.Content) > 0 {
			n.Content = append(n.Content, str("scopeRestyle"), rs)
		}
		res = append(res, n)
	}
	return res, nil
}

// ScopeComponent is the local name of the component holding the
// definitions of a scope with from (name:@ in the document): its
// parameters are those of the scope, it is evaluated once (see
// Document.scopeDefinitions).
const ScopeComponent = "@"

// lookupComponent returns the definition of the component name in the
// components of the enclosing levels (innermost first).
func lookupComponent(name string, outer []*yaml.Node) *yaml.Node {
	for _, c := range outer {
		if v := mapGet(c, name); v != nil && c.Kind == yaml.MappingNode {
			return v
		}
	}
	return nil
}

// withScopeOf adds the component holding the definitions of the
// component kit (its parameters with the values of the scope as defaults)
// to the components of the scope body.
func withScopeOf(body, kit, params *yaml.Node, scope string) (*yaml.Node, error) {
	if kit.Kind != yaml.MappingNode {
		return nil, errorf(kit, "scope %s: from: the component must be a mapping", scope)
	}
	c := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: kit.Line, Column: kit.Column}
	str := func(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }
	given := map[string]*yaml.Node{}
	if params != nil {
		if params.Kind != yaml.MappingNode {
			return nil, errorf(params, "scope %s: params must be a mapping", scope)
		}
		for i := 0; i+1 < len(params.Content); i += 2 {
			given[params.Content[i].Value] = params.Content[i+1]
		}
	}
	for i := 0; i+1 < len(kit.Content); i += 2 {
		k, v := kit.Content[i], kit.Content[i+1]
		switch k.Value {
		case "params":
			ps := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: v.Line, Column: v.Column}
			for j := 0; v.Kind == yaml.MappingNode && j+1 < len(v.Content); j += 2 {
				pn, pv := v.Content[j], v.Content[j+1]
				if g := given[pn.Value]; g != nil {
					delete(given, pn.Value)
					if t := mapGet(pv, "type"); pv.Kind == yaml.MappingNode && t != nil && isParamType(t.Value) {
						pv = replaceValue(withDefault(pv), "default", g)
					} else {
						pv = g
					}
				}
				ps.Content = append(ps.Content, pn, pv)
			}
			c.Content = append(c.Content, k, ps)
		case "vars", "functions", "styles", "types", "classes", "components":
			c.Content = append(c.Content, k, v)
		}
	}
	for p := range given {
		return nil, errorf(params, "scope %s: from: unknown parameter %q of the component", scope, p)
	}
	c.Content = append(c.Content, str("scopeOf"), str("true"))
	comps := mapGet(body, "components")
	nc := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	if comps != nil {
		*nc = *comps
		nc.Content = append([]*yaml.Node(nil), comps.Content...)
	}
	nc.Content = append(nc.Content, str(ScopeComponent), c)
	if comps != nil {
		return replaceValue(body, "components", nc), nil
	}
	res := *body
	res.Content = append(append([]*yaml.Node(nil), body.Content...), str("components"), nc)
	return &res, nil
}

// withDefault returns a typed parameter declaration with a default (null
// if it has none).
func withDefault(p *yaml.Node) *yaml.Node {
	if mapGet(p, "default") != nil {
		return p
	}
	res := *p
	res.Content = append(append([]*yaml.Node(nil), p.Content...), &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "default"}, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"})
	return &res
}

// provided adds the names of the definitions of the component kit (given
// by a scope with from) to the names of the scope.
func (q *qualifier) provided(kit *yaml.Node) {
	for _, k := range []string{"styles", "types", "classes", "components"} {
		m := mapGet(kit, k)
		for i := 0; m != nil && m.Kind == yaml.MappingNode && i+1 < len(m.Content); i += 2 {
			n := m.Content[i].Value
			switch k {
			case "styles":
				if !IsElementType(n) {
					q.styles[n] = true
				}
			case "classes":
				q.classes[n] = true
			default:
				q.types[n] = true
			}
		}
	}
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

// ScopeDefinitions evaluates the definitions of the scopes with from (the
// components name:@ of the document): the component of a scope is
// evaluated once with its parameters, its styles, types, classes and
// components are added to the document with the qualified names of the
// scope (name:def). env is the scope of the document.
func (d *Document) ScopeDefinitions(env *expr.Env) error {
	var keys []string
	for k, c := range d.Components {
		if c.scopeOf {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		c := d.Components[key]
		delete(d.Components, key)
		prefix := strings.TrimSuffix(key, QualifierSeparator+ScopeComponent)
		qz := newQualifier(prefix, c.body)
		nb := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: c.body.Line, Column: c.body.Column}
		for i := 0; i+1 < len(c.body.Content); i += 2 {
			k, v := c.body.Content[i], c.body.Content[i+1]
			switch k.Value {
			case "styles":
				v = qz.definitions(v, qz.styles, nil)
			case "types":
				v = qz.definitions(v, qz.types, nil)
			case "classes":
				v = qz.definitions(v, qz.classes, nil)
			case "components":
				v = qz.definitions(v, qz.types, qz.component)
			}
			nb.Content = append(nb.Content, k, v)
		}
		tmp := *c
		tmp.body, tmp.scopeOf = nb, false
		body, err := tmp.Instantiate(nil, env, func(name string, ref bool) (*yaml.Node, error) {
			return nil, fmt.Errorf("element parameters are not possible for scopes (from)")
		})
		if err != nil {
			e := AsError(err, c.Pos)
			e.Msg = "scope " + prefix + ": " + e.Msg
			return e
		}
		put := func(dst *map[string]*Element, src map[string]*Element) {
			if len(src) > 0 && *dst == nil {
				*dst = map[string]*Element{}
			}
			for k, v := range src {
				(*dst)[k] = v
			}
		}
		put(&d.Styles, body.Styles)
		put(&d.Types, body.Types)
		put(&d.Classes, body.Classes)
		for k, v := range body.Components {
			d.Components[k] = v
		}
	}
	return nil
}
