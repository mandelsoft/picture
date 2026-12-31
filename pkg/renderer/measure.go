package renderer

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// maxNesting is the maximal nesting of component instances: components
// may use themselves (for example for the subtrees of a tree given by
// parameters), an endless recursion stops here.
const maxNesting = 40

func nestingChain(names []string) string {
	if len(names) > 6 {
		names = append(append(append([]string{}, names[:3]...), "..."), names[len(names)-3:]...)
	}
	return strings.Join(names, " -> ")
}

// validExport reports whether v can be exported: a number or a list of
// numbers.
func validExport(v expr.Value) bool {
	switch v := v.(type) {
	case float64:
		return true
	case []expr.Value:
		for _, e := range v {
			if _, ok := e.(float64); !ok {
				return false
			}
		}
		return true
	}
	return false
}

// instanceEnv is the expression scope of an instance of a component: the
// document scope with the functions measuring element specifications.
func (n *node) instanceEnv(def *spec.Component) *expr.Env {
	parent := n.scope.l.doc.Env()
	if def.Outer() != nil {
		// a local component: the parameters of the enclosing instance
		parent = def.Outer()
	}
	env := expr.NewEnv(parent)
	if def.Ends != nil {
		// placed with from and to: the distance and the direction
		set, length, angle := n.endsAt != nil, 0.0, 0.0
		if set {
			length, angle = n.endsAt.length, n.endsAt.angle
		}
		env.Set("lineSet", set)
		env.Set("lineLength", length)
		env.Set("lineAngle", angle)
	}
	// the measured elements (subtrees are queried several times)
	cache := map[*yaml.Node]*node{}
	measure := func(what string, get func(m *node) (expr.Value, error)) func(args []expr.Value) (expr.Value, error) {
		return func(args []expr.Value) (expr.Value, error) {
			y, _ := args[0].(*yaml.Node)
			m := cache[y]
			if m == nil || y == nil {
				var err error
				if m, err = n.measure(args[0], def); err != nil {
					return nil, err
				}
				cache[y] = m
			}
			return get(m)
		}
	}
	box := func(m *node) geom.Rect { return m.flowBox(geom.Xform{Rot: m.rot, S: m.scale}) }
	env.DefineNative("width", 1, measure("width", func(m *node) (expr.Value, error) { return box(m).Width(), nil }))
	env.DefineNative("height", 1, measure("height", func(m *node) (expr.Value, error) { return box(m).Height(), nil }))
	env.DefineNative("exports", 1, measure("exports", func(m *node) (expr.Value, error) {
		res := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		for k, v := range m.exports {
			res.Content = append(res.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, expr.ToNode(v))
		}
		return res, nil
	}))
	return env
}

// measure builds an element specification (outside of the drawing) to
// measure it. The styles and types are those of the component (and the
// document), the restyles those of the instance.
func (n *node) measure(v expr.Value, def *spec.Component) (*node, error) {
	y, ok := v.(*yaml.Node)
	if !ok || y.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("element specification expected, found %s", expr.TypeName(v))
	}
	var el spec.Element
	if err := y.Decode(&el); err != nil {
		return nil, err
	}
	el.At, el.Name = nil, ""
	// the static chain of the component, the restyles of the instance
	styles, err := n.scope.l.rootStyles.WithRestylesOf(n.styles).With(def.StyleSpecs())
	if err != nil {
		return nil, err
	}
	s, err := n.scope.l.newScope(nil, []*spec.Element{&el}, "", nil, styles, nil)
	if err != nil {
		return nil, err
	}
	return s.nodes[0], nil
}

// exportValue returns the value of an exported value of an instance for a
// reference term (instance.export or instance.export.index), ok is false
// if the term is no export.
func (s *scope) exportValue(t spec.Term, self *node) (pval, bool, error) {
	if t.Kind != spec.TermRef || len(t.Path) == 0 {
		return pval{}, false, nil
	}
	if t.Anchor != "" {
		// a trailing number is parsed as anchor
		t.Path = append(append([]string(nil), t.Path...), t.Anchor)
	}
	m, _, err := s.refOrOuter(t.Ref, self)
	if err != nil {
		return pval{}, false, nil
	}
	comps := t.Path
	for len(comps) > 1 && (m.kind == instKind || isBoolean(m.typ) && m.inner != nil) {
		c, ok := m.inner.byName[comps[0]]
		if !ok {
			break
		}
		m, comps = c, comps[1:]
	}
	v, ok := m.exports[comps[0]]
	if !ok || len(comps) > 2 {
		return pval{}, false, nil
	}
	if len(comps) == 1 {
		if f, ok := v.(float64); ok {
			return num(f), true, nil
		}
		return pval{}, true, fmt.Errorf("%s.%s is a list: use an index (%s.%s.0)", t.Ref, strings.Join(t.Path, "."), t.Ref, strings.Join(t.Path, "."))
	}
	l, ok := v.([]expr.Value)
	if !ok {
		return pval{}, true, fmt.Errorf("%s.%s is no list", t.Ref, strings.Join(t.Path[:len(t.Path)-1], "."))
	}
	var i int
	if _, err := fmt.Sscanf(comps[1], "%d", &i); err != nil || i < 0 || i >= len(l) {
		return pval{}, true, fmt.Errorf("%s.%s: invalid index %s (the list has %d elements)", t.Ref, strings.Join(t.Path, "."), comps[1], len(l))
	}
	return num(l[i].(float64)), true, nil
}
