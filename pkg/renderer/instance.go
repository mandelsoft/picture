package renderer

import (
	"fmt"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// buildInstance lays out the elements of a component in the instance's
// local coordinate system (the coordinate system of the component).
// Instances behave like shapes: their outline is the bounding box of the
// content, their center is the center of this box, and they offer the
// named anchors of the component and of all nested elements.
func (n *node) buildInstance(name string, def *spec.Component) error {
	l := n.scope.l
	if len(l.defStack) >= maxNesting {
		return fmt.Errorf("%s: components nested too deeply (endless recursion?): %s", n, nestingChain(append(l.defStack, name)))
	}
	l.defStack = append(l.defStack, name)
	defer func() { l.defStack = l.defStack[:len(l.defStack)-1] }()

	n.def, n.defPos = name, def.Pos
	byPath := map[string]*node{}
	body, err := def.Instantiate(n.el.Params, n.instanceEnv(def), n.elementResolver(byPath))
	if err != nil {
		// the error is located in the component: the instance is context
		e := spec.AsError(err, spec.Pos{})
		if strings.HasPrefix(e.Msg, "parameter ") {
			// located at the instance
			e.Msg = fmt.Sprintf("%s: component %q: %s", n, name, e.Msg)
			e.Frames = append(e.Frames, n.repeats()...)
			e.SetOuter(n.scope.nesting())
			return e
		}
		e.SetOuter(append(append(n.contentFrames(), n.repeats()...), n.scope.nesting()...))
		return e
	}
	// the static chain of the component (its styles and types, those of
	// the document), the restyles of the instance and the component
	styles, err := l.rootStyles.WithRestylesOf(n.styles).With(body.Styles, body.Types)
	if err == nil {
		styles, err = styles.Restyled(body.Restyle)
	}
	if err == nil {
		// restyles given for the instance by a path, with the names of
		// the component
		styles, err = styles.Pending(n.styles)
	}
	if err != nil {
		return fmt.Errorf("%s: component %q: %w", n, name, err)
	}
	if len(body.Exports) > 0 {
		n.exports = map[string]expr.Value{}
		for k, v := range body.Exports {
			if !validExport(expr.FromNode(&v)) {
				return fmt.Errorf("%s: component %q: export %s: a number or a list of numbers expected", n, name, k)
			}
			n.exports[k] = expr.FromNode(&v)
		}
	}
	refs := map[string]*node{}
	for alias, path := range body.Refs {
		refs[alias] = byPath[path]
	}
	if err := n.buildContent(fmt.Sprintf("component %q", name), body, styles, refs); err != nil {
		return err
	}
	for k := range n.exports {
		if n.inner.byName[k] != nil {
			return fmt.Errorf("%s: component %q: export %s: the name is used by an element of the component", n, name, k)
		}
	}
	return nil
}

// buildGroup lays out the elements of a group. A group is an anonymous
// component without parameters given in place.
func (n *node) buildGroup() error {
	if len(n.el.Params) > 0 {
		return fmt.Errorf("%s: a group has no parameters", n)
	}
	flow := n.el.Flow
	if flow == "" {
		flow = n.scope.flow
	}
	gap := n.el.FlowGap
	if gap == nil {
		gap = n.scope.gap
	}
	return n.buildContent("group", &spec.ComponentBody{Flow: flow, Gap: gap, Anchors: n.el.Anchors, Elements: n.el.Elements}, n.styles, nil)
}

// buildContent builds a node with nested elements (component instance or
// group).
func (n *node) buildContent(what string, body *spec.ComponentBody, styles *spec.Styles, refs map[string]*node) error {
	l := n.scope.l
	if len(n.el.Corners) > 0 {
		return fmt.Errorf("%s: corners are not possible for a %s", n, strings.Fields(what)[0])
	}
	n.kind = instKind
	effects := n.el.Opacity != nil || n.el.Shadow.IsEnabled() || n.el.Glow.IsEnabled() || n.el.Crop != nil || n.el.Sector != nil || n.el.Fade != nil
	switch strings.ToLower(n.el.Group) {
	case "":
		n.open = !effects
	case "open":
		if effects {
			return fmt.Errorf("%s: an element with opacity, shadow, glow, crop, sector or fade and nested elements must be a closed group", n)
		}
		n.open = true
	case "closed":
	default:
		return fmt.Errorf("%s: invalid group %q (use open or closed)", n, n.el.Group)
	}
	inner, err := l.newScope(n, body.Elements, body.Flow, body.Gap, styles, refs)
	if err != nil {
		return err
	}
	n.inner = inner
	n.anchors = body.Anchors

	var bb geom.Rect
	for _, c := range inner.nodes {
		if c.state == deferred {
			continue // lines to elements outside of the component
		}
		b, err := c.bbox(geom.Identity(), false)
		if err != nil {
			return err
		}
		bb.Union(b)
	}
	if !bb.Valid {
		bb.Add(geom.Vec{})
	}
	n.w, n.h = bb.Width(), bb.Height()
	n.lc = bb.Min.Lerp(bb.Max, 0.5)
	n.verts = []geom.Vec{bb.Min, {X: bb.Max.X, Y: bb.Min.Y}, bb.Max, {X: bb.Min.X, Y: bb.Max.Y}}
	n.outline = geom.Polygon(n.verts, true, nil)
	if body.Outline != "" {
		c := inner.byName[body.Outline]
		if c == nil || c.kind != shapeKind || c.drawn() == nil {
			return fmt.Errorf("%s: %s: outline: no shape %q", n, what, body.Outline)
		}
		fr := c.frame()
		var pts []geom.Vec
		for _, p := range c.drawn().Flat {
			pts = append(pts, fr.Apply(p))
		}
		n.outline = geom.Polygon(pts, true, nil)
	}
	for an, p := range n.anchors {
		if p == nil {
			return fmt.Errorf("%s: %s: empty anchor %q", n, what, an)
		}
		if _, err := inner.eval(p, nil); err != nil {
			return fmt.Errorf("%s: %s: anchor %q: %w", n, what, an, err)
		}
	}
	return nil
}

// elementResolver returns the resolver for element parameters given by
// name: for references (elementref) a path of element names (like a
// reference in a point without anchor, searched at the instance) refers to
// this element of the drawing and is recorded in refs; for element
// specifications the name must be an element type or a component.
func (n *node) elementResolver(refs map[string]*node) spec.ElementResolver {
	return func(ref string, isRef bool) (*yaml.Node, error) {
		if isRef {
			m, err := n.scope.lookupPath(ref, n)
			if err != nil {
				return nil, err
			}
			if m == nil {
				return nil, fmt.Errorf("unknown element %q", ref)
			}
			refs[ref] = m
			return nil, nil
		}
		if !strings.Contains(ref, ".") && (spec.IsElementType(ref) || n.scope.l.component(ref) != nil) {
			return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Tag: "!!str", Value: "type"},
				{Kind: yaml.ScalarNode, Tag: "!!str", Value: ref},
			}}, nil
		}
		if m, _ := n.scope.lookupPath(ref, n); m != nil {
			return nil, fmt.Errorf("unknown element type or component %q (use a parameter of type elementref to refer to %s)", ref, m)
		}
		return nil, fmt.Errorf("unknown element type or component %q", ref)
	}
}

// lookupPath finds the element given by a path of element names in the
// scope (also in enclosing groups and references of enclosing instances).
// It returns nil if the first name is unknown.
func (s *scope) lookupPath(ref string, self *node) (*node, error) {
	comps := strings.Split(ref, ".")
	for _, c := range comps {
		if !isElementName(c) {
			return nil, fmt.Errorf("invalid element name %q", ref)
		}
	}
	m := s.byName[comps[0]]
	if m == nil {
		if o := s.outer(comps[0], self); o != nil {
			m = o.byName[comps[0]]
		} else {
			m = s.refTarget(comps[0])
		}
	}
	if m == nil {
		return nil, nil
	}
	for _, c := range comps[1:] {
		if err := m.ensureBuilt(); err != nil {
			return nil, err
		}
		if m.inner == nil || m.inner.byName[c] == nil {
			return nil, fmt.Errorf("%s has no element %q", m, c)
		}
		m = m.inner.byName[c]
	}
	if m == self {
		return nil, fmt.Errorf("%s: refers to itself", self)
	}
	return m, nil
}

// refTarget returns the element of the drawing an element parameter of the
// enclosing component instance refers to (nil if name is none).
func (s *scope) refTarget(name string) *node {
	for sc := s; ; sc = sc.owner.scope {
		if m := sc.refs[name]; m != nil {
			return m
		}
		if sc.owner == nil || sc.owner.def != "" {
			return nil
		}
	}
}

func isElementName(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)) {
			return false
		}
	}
	return true
}
