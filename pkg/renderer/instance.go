package renderer

import (
	"fmt"
	"math"
	"strconv"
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

	n.def, n.defPos, n.defComp = name, def.Pos, def
	byPath := map[string]*node{}
	params, err := n.fitParams(def)
	if err != nil {
		return err
	}
	body, err := def.Instantiate(params, n.instanceEnv(def), n.elementResolver(byPath))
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
	styles, err := l.rootStyles.WithRestylesOf(n.styles).With(body.Styles, body.Types, body.Classes)
	if err == nil && len(body.Types) > 0 {
		styles = styles.WithOwner(name)
	}
	styles = styles.WithPrivate(body.Private)
	// the local components (after the restyles: those are given by the
	// static chain)
	styles = styles.WithComponents(body.Components)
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

// component returns the component name for the element: the local
// components of the enclosing components, then those of the document.
func (n *node) component(name string) *spec.Component {
	if n.styles != nil {
		return n.styles.Component(name)
	}
	return n.scope.l.component(name)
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
	// a group with fill or stroke has a frame around its elements
	n.framed = what == "group" && (n.el.Fill != nil || n.el.Stroke != nil)
	if len(n.el.Corners) > 0 && !n.framed {
		return fmt.Errorf("%s: corners are only possible for a %s with fill or stroke (its frame)", n, strings.Fields(what)[0])
	}
	if n.el.Padding != nil && !n.framed {
		return fmt.Errorf("%s: padding is only possible for groups with fill or stroke (the distance of the frame)", n)
	}
	n.kind = instKind
	effects := n.framed || n.el.Opacity != nil || n.el.Shadow.IsEnabled() || n.el.Glow.IsEnabled() || n.el.Crop != nil || n.el.Sector != nil || n.el.Fade != nil || n.el.Blur != nil
	switch strings.ToLower(n.el.Group) {
	case "":
		n.open = !effects
	case "open":
		if effects {
			return fmt.Errorf("%s: an element with fill, stroke, opacity, shadow, glow, crop, sector, fade or blur and nested elements must be a closed group", n)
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
	if n.open && n.hasLens() {
		// the lens shows the picture below the whole instance
		n.open = false
	}
	n.anchors = body.Anchors
	n.anchorsOf = body.AnchorsOf
	n.defAnchor = body.Anchor
	n.private = map[string]bool{}
	for _, p := range body.Private {
		n.private[p] = true
	}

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
	if n.framed {
		px, py := 10.0, 10.0
		if n.el.Padding != nil {
			px, py = n.el.Padding.Apply(10, bb.Width(), bb.Height())
		}
		bb = geom.Rect{Min: bb.Min.Sub(geom.Vec{X: px, Y: py}), Max: bb.Max.Add(geom.Vec{X: px, Y: py}), Valid: true}
	}
	n.w, n.h = bb.Width(), bb.Height()
	n.lc = bb.Min.Lerp(bb.Max, 0.5)
	n.verts = []geom.Vec{bb.Min, {X: bb.Max.X, Y: bb.Min.Y}, bb.Max, {X: bb.Min.X, Y: bb.Max.Y}}
	n.outline = geom.Polygon(n.verts, true, nil)
	if n.framed && len(n.el.Corners) > 0 {
		cs, err := n.cornerList(n.verts, true)
		if err != nil {
			return err
		}
		n.outline = geom.Polygon(n.verts, true, cs)
	}
	if body.Outline != "" {
		n.outlineName = body.Outline
		// a name or a path of names (like shape.bubble)
		c, fr := inner.byName[body.Outline], geom.Identity()
		if strings.Contains(body.Outline, ".") {
			c = nil
			m := n
			for _, part := range strings.Split(body.Outline, ".") {
				if m.inner == nil || m.inner.byName[part] == nil {
					m = nil
					break
				}
				m = m.inner.byName[part]
				fr = fr.Compose(m.frame())
			}
			c = m
		}
		var flat []geom.Vec
		switch {
		case c != nil && c.kind == shapeKind && c.drawn() != nil:
			flat = c.drawn().Flat
		case c != nil && c.inner != nil && c.outline != nil:
			// an instance: its outline
			flat = c.outline.Flat
		default:
			return fmt.Errorf("%s: %s: outline: no shape or instance %q", n, what, body.Outline)
		}
		if !strings.Contains(body.Outline, ".") {
			fr = c.frame()
		}
		var pts []geom.Vec
		for _, p := range flat {
			pts = append(pts, fr.Apply(p))
		}
		n.outline = geom.Polygon(pts, true, nil)
	}
	if body.AnchorsOf != "" {
		if _, _, err := n.anchorsElement(); err != nil {
			return fmt.Errorf("%s: %s: anchorsOf: %w", n, what, err)
		}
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
		if !strings.Contains(ref, ".") && (spec.IsElementType(ref) || n.component(ref) != nil) {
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
	m := s.named(comps[0], self)
	if m == nil {
		if o := s.outer(comps[0], self); o != nil {
			m = o.named(comps[0], self)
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
		if m.private[c] {
			return nil, fmt.Errorf("%s: element %q is private", m, c)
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
	// a name qualified by scopes: outer:inner:name
	for _, part := range strings.Split(s, ":") {
		if part == "" {
			return false
		}
		for _, r := range part {
			if !(r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)) {
				return false
			}
		}
	}
	return true
}

// anchorsElement returns the element given by anchorsOf and the
// transformation of its local coordinates into those of the instance.
func (n *node) anchorsElement() (*node, geom.Xform, error) {
	m, x := n, geom.Identity()
	parts := strings.Split(n.anchorsOf, ".")
	for i, c := range parts {
		if m.inner == nil || m.inner.byName[c] == nil {
			return nil, x, fmt.Errorf("no element %q", strings.Join(parts[:i+1], "."))
		}
		m = m.inner.byName[c]
		x = x.Compose(m.frame())
	}
	return m, x, nil
}

// fitParams returns the parameters of an instance with the size parameters
// of the fit of the component (autosize) set so that the label fits, unless
// they are given (or fit: none, or the label is no plain text): by the
// field fit of the instance per side (shape or none) and in its direction
// (grow, shrink or both).
func (n *node) fitParams(def *spec.Component) (map[string]yaml.Node, error) {
	params := n.el.Params
	f := def.FitOf()
	if f == nil {
		return params, nil
	}
	plan := spec.FitPlanOf(n.el.Fit, given(params, f.Width, f.Size), given(params, f.Height, f.Size))
	if plan.Off() {
		return params, nil
	}
	if plan.Scales() {
		return nil, fmt.Errorf("%s: fit: the label adapts only in shapes, not in instances of components (use shape or none)", n)
	}
	lab, ok := params[f.Label]
	if !ok || (lab.Kind != yaml.ScalarNode && lab.Kind != yaml.MappingNode) || (lab.Kind == yaml.ScalarNode && (lab.Value == "" || strings.Contains(lab.Value, "${"))) {
		return params, nil
	}
	free := func(p string) bool {
		if p == "" || def.Params[p] == nil || def.Params[p].Default == nil {
			return false
		}
		switch {
		case p == f.Width && plan.Width != "shape", p == f.Height && plan.Height != "shape",
			p == f.Size && (plan.Width != "shape" || plan.Height != "shape"):
			return false
		}
		_, given := params[p]
		return !given
	}
	if !free(f.Width) && !free(f.Height) && !free(f.Size) {
		return params, nil
	}
	var cw, ch float64
	if lab.Kind == yaml.MappingNode {
		// an element as label: its size, with a small margin
		var el spec.Element
		if err := lab.Decode(&el); err != nil {
			return params, nil
		}
		w, h, err := n.scope.l.measureElement(&el)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", n, f.Label, err)
		}
		m := 0.1 * math.Max(w, h)
		cw, ch = w+2*m, h+2*m
	} else {
		b, err := n.scope.l.layoutText(&spec.Text{Value: lab.Value}, false, n.styles)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		m := 0.5 * b.fs.size
		cw = (b.bw + 2*m) * b.fs.sx
		ch = (b.bh + 2*m) * b.fs.sy
	}
	if fl := n.el.Flip; fl != nil {
		// a label not mirrored with the flipped instance (a text with
		// warpTexts: keep, an element with warpable: false): the room for
		// the label mirrored back (the box rotated by twice the axis)
		kept := textsOf(n.el, textsOutline) == textsKept
		if lab.Kind == yaml.MappingNode {
			w := mapNode(&lab, "warpable")
			kept = w != nil && w.Value == "false"
		}
		if kept {
			cw, ch = rotatedBox(cw, ch, 2*fl.Axis)
		}
	}
	res := map[string]yaml.Node{}
	for k, v := range params {
		res[k] = v
	}
	def0 := func(p string) (float64, bool) {
		if !free(p) {
			return 0, false
		}
		d, err := spec.ParseLength(def.Params[p].Default.Value)
		if err != nil || d.Relative {
			return 0, false
		}
		return d.Value, true
	}
	put := func(p string, v float64) {
		res[p] = yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: strconv.FormatFloat(math.Ceil(v*10)/10, 'f', -1, 64)}
	}
	if f.LabelOutline != "" {
		if err := n.fitRoom(def, f, plan.Shape, res, cw, ch, def0, put); err != nil {
			return nil, fmt.Errorf("%s: component %q: fit: %w", n, n.el.Type, err)
		}
		return res, nil
	}
	w, h := cw/f.Area[0], ch/f.Area[1]
	set := func(p string, need float64) {
		if d, ok := def0(p); ok && (need > d && plan.Shape != "shrink" || need < d && plan.Shape != "grow") {
			put(p, need)
		}
	}
	set(f.Width, w)
	set(f.Height, h)
	set(f.Size, math.Max(w, h))
	return res, nil
}

// given reports whether a size parameter of an instance is given (the
// parameter of the side or of both sides).
func given(params map[string]yaml.Node, ps ...string) bool {
	for _, p := range ps {
		if _, ok := params[p]; ok && p != "" {
			return true
		}
	}
	return false
}

// fitRoom sets the size parameters so that the box cw x ch of the label
// fits into the element f.LabelOutline of the component: the instance is
// evaluated with trial values and the parameters corrected (secant steps,
// the room needs not to be proportional to the parameters).
func (n *node) fitRoom(def *spec.Component, f *spec.Fit, dir string, res map[string]yaml.Node, cw, ch float64, def0 func(string) (float64, bool), put func(string, float64)) error {
	room := func() (float64, float64, string, error) {
		body, err := def.Instantiate(res, n.instanceEnv(def), n.elementResolver(map[string]*node{}))
		if err != nil {
			return 0, 0, "", err
		}
		for _, e := range body.Elements {
			if e.Name != f.LabelOutline {
				continue
			}
			abs := func(l *spec.Length) (float64, bool) {
				if l == nil || l.Relative {
					return 0, false
				}
				return l.Value, true
			}
			var w, h float64
			ok := false
			if e.Size != nil {
				w, ok = abs(&e.Size.W)
				var ok2 bool
				h, ok2 = abs(&e.Size.H)
				ok = ok && ok2
			} else if r, okr := abs(e.Radius); okr {
				w, h, ok = 2*r, 2*r, true
			} else {
				var ok1, ok2 bool
				w, ok1 = abs(e.Width)
				h, ok2 = abs(e.Height)
				ok = ok1 && ok2
			}
			if !ok {
				return 0, 0, "", fmt.Errorf("labelOutline %q: an absolute size expected", f.LabelOutline)
			}
			return w, h, e.Type, nil
		}
		return 0, 0, "", fmt.Errorf("labelOutline: no element %q", f.LabelOutline)
	}
	ow, oh, typ, err := room()
	if err != nil {
		return err
	}
	// the free axes of the room
	fw, fh := f.Width != "", f.Height != ""
	if f.Size != "" {
		fw, fh = true, true
	}
	if _, ok := def0(f.Width); f.Size == "" && !ok {
		fw = false
	}
	if _, ok := def0(f.Height); f.Size == "" && !ok {
		fh = false
	}
	if _, ok := def0(f.Size); f.Size != "" && !ok {
		return nil
	}
	// the size of the room needed for the label
	tw, th := cw, ch
	switch typ {
	case "ellipse", "oval", "circle", "diamond":
		p := 2.0 // ellipse: (a/A)^2 + (b/B)^2 <= 1, diamond: a/A + b/B <= 1
		if typ == "diamond" {
			p = 1
		}
		switch {
		case fw && fh:
			k := math.Pow(2, 1/p)
			tw, th = k*cw, k*ch
			if typ == "circle" {
				tw = math.Hypot(cw, ch)
				th = tw
			}
		case fw:
			r := math.Pow(ch/oh, p)
			if r >= 1 {
				return nil
			}
			tw = cw / math.Pow(1-r, 1/p)
		case fh:
			r := math.Pow(cw/ow, p)
			if r >= 1 {
				return nil
			}
			th = ch / math.Pow(1-r, 1/p)
		}
	}
	// correct the parameters until the room has the size needed
	solve := func(p string, cur, target func(w, h float64) float64) error {
		x0, _ := def0(p)
		y0 := cur(ow, oh)
		// the direction: grow only to a larger, shrink only to a smaller size
		if y0 >= target(ow, oh) && dir == "grow" || y0 <= target(ow, oh) && dir == "shrink" {
			return nil
		}
		x1 := x0 * target(ow, oh) / math.Max(y0, 1e-9)
		for i := 0; i < 6; i++ {
			put(p, x1)
			w, h, _, err := room()
			if err != nil {
				return err
			}
			y1 := cur(w, h)
			if math.Abs(y1-target(w, h)) < 0.2 {
				break
			}
			if math.Abs(y1-y0) < 1e-9 {
				return nil
			}
			x0, y0, x1 = x1, y1, x1+(target(w, h)-y1)*(x1-x0)/(y1-y0)
		}
		return nil
	}
	if f.Size != "" {
		// both grow: the label box fits if its corner lies in the room
		fits := func(w, h float64) float64 {
			switch typ {
			case "ellipse", "oval":
				return 1 / math.Hypot(cw/w, ch/h)
			case "circle":
				return w / math.Hypot(cw, ch)
			case "diamond":
				return 1 / (cw/w + ch/h)
			}
			return math.Min(w/cw, h/ch)
		}
		return solve(f.Size, fits, func(w, h float64) float64 { return 1 })
	}
	if fw {
		if err := solve(f.Width, func(w, h float64) float64 { return w }, func(w, h float64) float64 { return tw }); err != nil {
			return err
		}
	}
	if fh {
		if err := solve(f.Height, func(w, h float64) float64 { return h }, func(w, h float64) float64 { return th }); err != nil {
			return err
		}
	}
	return nil
}

// measureElement returns the size of the element laid out alone (with the
// components and styles of the document).
func (l *layout) measureElement(el *spec.Element) (float64, float64, error) {
	doc := *l.doc
	doc.Elements = []*spec.Element{el}
	doc.Background = ""
	zero := spec.Absolute(0)
	doc.Margin = &zero
	doc.Restyle = nil
	sub, err := newLayout(&doc, l.opts)
	if err != nil {
		return 0, 0, err
	}
	bb, err := sub.canvasRect()
	if err != nil {
		return 0, 0, err
	}
	return bb.Width(), bb.Height(), nil
}
