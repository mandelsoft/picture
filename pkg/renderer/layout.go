package renderer

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"github.com/mandelsoft/picture/pkg/datauri"
	"github.com/mandelsoft/picture/pkg/font"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

type layout struct {
	doc  *spec.Document
	root *scope
	// rootStyles is the style scope of the document (without restyles)
	rootStyles *spec.Styles
	// stack of components currently instantiated (cycle detection)
	defStack []string
	fonts    *font.Registry
	opts     Options
	// lines referring to elements outside of their component, resolved
	// after the layout of the drawing (final)
	deferred  []*node
	deferHits int
	final     bool
}

// scope is a namespace of elements: the picture itself or the inside of
// a component instance.
type scope struct {
	l      *layout
	owner  *node // instance owning the scope, nil for the picture
	nodes  []*node
	byName map[string]*node
	flow   string
	gap    *spec.Length
	styles *spec.Styles // style scope of the elements
	// refs are the elements of the drawing given by name for element
	// parameters of the instance owning the scope (alias -> element)
	refs map[string]*node
	// positions are the centers of the elements arranged by an align or
	// table element owning the scope
	positions map[*node]geom.Vec
}

// Options are rendering options.
type Options struct {
	// BaseDir is used to resolve relative font file paths.
	BaseDir string
	// FontCheck embeds a script that checks the text sizes when the SVG
	// is displayed (also enabled by the document field fontCheck).
	FontCheck bool
	// SourcePositions adds the source positions of the elements to their
	// SVG groups (for editors, see web/editor.html): data-src="line:column"
	// and further attributes (see renderer.sourceAttrs): the include of
	// the position, the type, the component, the anchors and the nesting
	// stack (data-stack, JSON).
	SourcePositions bool
}

func newLayout(doc *spec.Document, opts ...Options) (*layout, error) {
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	l := &layout{doc: doc, fonts: font.NewRegistry(), opts: o}
	if err := l.setupFonts(o); err != nil {
		return nil, err
	}
	if err := doc.ScopeDefinitions(doc.Env()); err != nil {
		return nil, err
	}
	l.rootStyles = doc.RootStyles()
	styles, err := l.rootStyles.Restyled(doc.Restyle)
	if err != nil {
		return nil, err
	}
	s, err := l.newScope(nil, doc.Elements, doc.Flow, doc.Gap, styles, nil)
	if err != nil {
		return nil, err
	}
	l.root = s
	l.final = true
	for _, n := range l.deferred {
		n.state = unresolved
	}
	for _, n := range l.deferred {
		if err := n.scope.resolve(n); err != nil {
			return nil, err
		}
	}
	if err := styles.UnusedRestylesError(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *layout) setupFonts(o Options) error {
	path := func(p string) string {
		if p == "" || filepath.IsAbs(p) || o.BaseDir == "" || datauri.Is(p) {
			return p
		}
		return filepath.Join(o.BaseDir, p)
	}
	for name, fs := range l.doc.Fonts {
		if fs == nil {
			return fmt.Errorf("font %q: no font files", name)
		}
		files := map[font.Style]string{font.Regular: fs.Regular, font.Bold: fs.Bold, font.Italic: fs.Italic, font.BoldItalic: fs.BoldItalic}
		found := false
		for st, p := range files {
			if p == "" {
				continue
			}
			found = true
			if err := l.fonts.Add(name, st, path(p)); err != nil {
				return err
			}
		}
		if !found && len(l.doc.FontDirs) == 0 && (l.doc.SystemFonts == nil || !*l.doc.SystemFonts) {
			return fmt.Errorf("font %q: no font files given and no font directories enabled (systemFonts, fontDirs)", name)
		}
		l.fonts.SetOptions(name, fs.Embed, fs.Outline)
	}
	for _, d := range l.doc.FontDirs {
		l.fonts.AddDirs(path(d))
	}
	if l.doc.SystemFonts != nil && *l.doc.SystemFonts {
		l.fonts.AddDirs(font.SystemDirs()...)
	}
	return nil
}

func (l *layout) component(name string) *spec.Component {
	if d, ok := l.doc.Components[name]; ok {
		return d
	}
	for k, d := range l.doc.Components {
		if strings.EqualFold(k, name) {
			return d
		}
	}
	return nil
}

func (l *layout) newScope(owner *node, elems []*spec.Element, flow string, gap *spec.Length, styles *spec.Styles, refs map[string]*node) (*scope, error) {
	s := &scope{l: l, owner: owner, byName: map[string]*node{}, flow: "right", gap: gap, styles: styles, refs: refs}
	if flow != "" {
		s.flow = strings.ToLower(flow)
		if _, ok := flowDirs[s.flow]; !ok {
			return nil, fmt.Errorf("invalid flow %q (use right, left, up or down)", flow)
		}
	}
	for i, e := range elems {
		n := &node{idx: i, scope: s}
		if e == nil {
			return nil, fmt.Errorf("%s is empty", n)
		}
		n.el = e
		// the restyles of the scopes of an element given in a scope
		est := s.styles
		for _, r := range e.ScopeRestyle {
			var err error
			if est, err = est.Restyled(r); err != nil {
				return nil, n.fail(fmt.Errorf("%s: %w", n, err))
			}
		}
		el, st, err := l.doc.Expand(e, est)
		if err != nil {
			return nil, n.fail(fmt.Errorf("%s: %w", n, err))
		}
		n.el = el
		n.styles = st
		n.name = el.Name
		if n.name != "" && e.Namespace != "" {
			// an element of a scope: its name in the namespace
			n.name = e.Namespace + spec.QualifierSeparator + n.name
		}
		if n.name != "" {
			if strings.ContainsAny(n.name, ".+-*@(),% ") {
				return nil, fmt.Errorf("%s: invalid name (use letters, digits and _)", n)
			}
			if _, ok := s.byName[n.name]; ok {
				return nil, fmt.Errorf("duplicate element name %q", n.qualified())
			}
			if refs[n.name] != nil {
				return nil, n.fail(fmt.Errorf("%s: the name is used by an element parameter", n))
			}
			s.byName[n.name] = n
		}
		s.nodes = append(s.nodes, n)
	}
	// element labels: elements of the scope (after the others), placed at
	// their element
	for _, host := range append([]*node(nil), s.nodes...) {
		if err := s.addElementLabels(host); err != nil {
			return nil, err
		}
		if err := s.addLanes(host); err != nil {
			return nil, err
		}
	}
	// elements are built after all of them are known: the elements of a
	// group may refer to later elements of the enclosing scope.
	for _, n := range s.nodes {
		if err := n.ensureBuilt(); err != nil {
			return nil, err
		}
	}
	if owner != nil && owner.arranged != nil {
		if err := s.arrange(); err != nil {
			return nil, err
		}
	}
	for _, n := range s.nodes {
		if err := s.resolve(n); err != nil && n.state != deferred {
			return nil, err
		}
	}
	return s, nil
}

// xform maps scope coordinates into canvas coordinates.
func (s *scope) xform() geom.Xform {
	if s.owner == nil {
		return geom.Identity()
	}
	return s.owner.xform()
}

func (s *scope) resolve(n *node) error {
	if n.building {
		return n.fail(fmt.Errorf("%s: cyclic position dependency: the element depends on its own content", n))
	}
	switch n.state {
	case resolved:
		return nil
	case resolving:
		return n.fail(fmt.Errorf("%s: cyclic position dependency", n))
	case deferred:
		s.l.deferHits++
		return fmt.Errorf("%s refers to an element outside of its component", n)
	}
	n.state = resolving
	hits := s.l.deferHits
	var err error
	if n.kind == lineKind {
		err = s.resolveLine(n)
	} else {
		err = s.place(n)
	}
	if err != nil && !s.l.final && s.l.deferHits > hits {
		// the element depends on an element outside of its component: it is
		// laid out after the drawing and does not count for the size of
		// enclosing instances
		n.state = deferred
		s.l.deferred = append(s.l.deferred, n)
		return fmt.Errorf("%s refers to an element outside of its component", n)
	}
	if err != nil {
		return n.fail(err)
	}
	n.state = resolved
	return nil
}

func (s *scope) ref(name string, self *node) (*node, error) {
	m := s.named(name, self)
	if m == nil {
		if o := s.outer(name, self); o != nil {
			return o.resolveOuter(name, self)
		}
		if self == nil {
			return nil, fmt.Errorf("unknown element %q", name)
		}
		return nil, fmt.Errorf("%s: unknown element %q", self, name)
	}
	if m == self {
		return nil, fmt.Errorf("%s: refers to itself", self)
	}
	if err := s.resolve(m); err != nil {
		return nil, self.neededBy(err, "")
	}
	return m, nil
}

// target resolves a reference term. It returns the referenced (possibly
// nested) node, the transformation from the node's scope into this scope
// and the anchor name.
func (s *scope) target(t spec.Term, self *node) (*node, geom.Xform, string, error) {
	m, acc, err := s.refOrOuter(t.Ref, self)
	if err != nil {
		return nil, geom.Xform{}, "", err
	}
	comps := t.Path
	for len(comps) > 0 && (m.kind == instKind || isBoolean(m.typ) && m.inner != nil) {
		c, ok := m.inner.byName[comps[0]]
		if !ok {
			break
		}
		if m.private[comps[0]] {
			if _, anchor := m.anchors[comps[0]]; anchor && len(comps) == 1 && t.Anchor == "" {
				// not the element: the anchor of the same name
				break
			}
			return nil, geom.Xform{}, "", fmt.Errorf("%s: element %q is private", m, comps[0])
		}
		acc = acc.Compose(m.frame())
		m = c
		comps = comps[1:]
	}
	anchor := t.Anchor
	switch {
	case len(comps) == 0:
	case len(comps) == 1 && anchor == "":
		anchor = comps[0]
	case len(comps) == 1 && isCompassMode(comps[0]):
		// x.rot.n, x.fix.n
		anchor = comps[0] + "." + anchor
	case len(comps) == 2 && anchor == "" && isCompassMode(comps[0]):
		anchor = comps[0] + "." + comps[1]
	case m.kind == instKind:
		return nil, geom.Xform{}, "", fmt.Errorf("%s has no element %q", m, comps[0])
	default:
		return nil, geom.Xform{}, "", fmt.Errorf("invalid reference %s.%s: %s is no component instance", t.Ref, strings.Join(t.Path, "."), m)
	}
	return m, acc, anchor, nil
}

func (s *scope) eval(p *spec.Point, self *node) (geom.Vec, error) {
	if len(p.List) > 0 {
		return geom.Vec{}, errList(self, p)
	}
	if p.Relative {
		return geom.Vec{}, fmt.Errorf("%s: the relative point %q (+...) is only possible for via and to of lines", self, p.Src)
	}
	cs, acc, caller, err := s.pointScope(p, self)
	if err != nil {
		return geom.Vec{}, err
	}
	v, err := cs.evalTerms(p.Terms, caller)
	return acc.Apply(v), err
}

// offset evaluates a relative point (+...): its offset, the point minus the
// origin of the scope it is evaluated in.
func (s *scope) offset(p *spec.Point, self *node) (geom.Vec, error) {
	local := *p
	local.Relative = false
	v, err := s.eval(&local, self)
	if err != nil {
		return v, err
	}
	zero, err := spec.ParsePoint("(0;0)")
	if err != nil {
		return v, err
	}
	zero.Outer = p.Outer
	o, err := s.eval(zero, self)
	return v.Sub(o), err
}

// pointScope returns the scope a point is evaluated in, the transformation
// from this scope into s and the node to evaluate it for: s itself for
// points of the component, the call site for points of element
// specifications given as parameter values (spec.Point.Outer). Those are
// evaluated after the layout of the drawing.
func (s *scope) pointScope(p *spec.Point, self *node) (*scope, geom.Xform, *node, error) {
	if p.Outer == 0 {
		return s, geom.Identity(), self, nil
	}
	cs, caller := s, self
	for i := 0; i < p.Outer; i++ {
		for cs.owner != nil && cs.owner.def == "" {
			cs = cs.owner.scope
		}
		if cs.owner == nil {
			return nil, geom.Xform{}, nil, fmt.Errorf("%s: no call site for point %q", self, p.Src)
		}
		caller = cs.owner
		cs = cs.owner.scope
	}
	if !s.l.final {
		s.l.deferHits++
		return nil, geom.Xform{}, nil, fmt.Errorf("%s is placed relative to the call site of %s", self, caller)
	}
	return cs, s.drawXform().Inverse().Compose(cs.drawXform()), caller, nil
}

func (s *scope) evalTerms(terms []spec.Term, self *node) (geom.Vec, error) {
	var sum geom.Vec
	for _, t := range terms {
		var v geom.Vec
		switch t.Kind {
		case spec.TermVec:
			v = geom.Vec{X: t.X, Y: -t.Y} // user coordinates: y axis points up
		case spec.TermPolar:
			v = geom.Dir(t.Angle).Mul(t.Length)
		case spec.TermExpr:
			r, err := s.evalPExpr(t.Expr, self)
			if err != nil {
				return geom.Vec{}, fmt.Errorf("%s: %w", self, err)
			}
			if !r.vec {
				return geom.Vec{}, fmt.Errorf("%s: point expected, found number %s (vector components are separated by ';': (x;y))", self, geom.Num(r.n))
			}
			v = r.v
		case spec.TermRef:
			m, acc, anchor, err := s.target(t, self)
			if err != nil {
				return geom.Vec{}, err
			}
			if spec.IsClipAnchor(anchor) {
				return geom.Vec{}, fmt.Errorf("%s: clip mode (%s) is only possible for the first term of line end points", self, anchor)
			}
			p, err := m.anchor(anchor)
			if err != nil {
				return geom.Vec{}, err
			}
			v = acc.Apply(p)
		}
		sum = sum.Add(v.Mul(t.Sign))
	}
	return sum, nil
}

// place positions a shape or instance: the element's own anchor is put
// onto the point given by at. Without at, the element follows the previous
// one in flow direction.
func (s *scope) place(n *node) error {
	if n.labelHost != nil {
		return s.placeLabel(n)
	}
	if p, ok := s.positions[n]; ok {
		n.center = p
		return nil
	}
	if n.outward != "" {
		return s.placeByContent(n)
	}
	if n.kind == shapeKind && (n.el.From != nil || n.el.To != nil) {
		return s.placeBetween(n)
	}
	if n.kind == instKind && n.def != "" && (n.el.From != nil || n.el.To != nil) {
		return s.placeEnds(n)
	}
	if len(n.el.Around) > 0 {
		return n.withField("around", func() error { return s.placeAround(n) })
	}
	anchor := n.el.Anchor
	if anchor == "" && n.el.At != nil {
		anchor = n.defAnchor
	}
	var target geom.Vec
	if n.el.At != nil {
		var t geom.Vec
		err := n.withField("at", func() (err error) {
			t, err = s.eval(n.el.At, n)
			return err
		})
		if err != nil {
			return err
		}
		target = t
	} else if n.idx > 0 {
		prev := s.nodes[n.idx-1]
		if err := s.resolve(prev); err != nil {
			return n.neededBy(err, "flow placement")
		}
		// flow: the bounding boxes of the outlines (in the scope's
		// coordinates, respecting rotation and scale) are put side by side,
		// centered on each other.
		dir := flowDirs[s.flow]
		d := compass[dir]
		// a relative gap: of the larger of both elements in the direction
		ext := func(r geom.Rect) float64 { return math.Abs(d.X)*r.Width() + math.Abs(d.Y)*r.Height() }
		largest := 0.0
		if prev.kind == lineKind {
			target = prev.pts[len(prev.pts)-1]
		} else {
			pb := prev.flowBox(geom.Xform{T: prev.center, Rot: prev.rot, S: prev.scale})
			target = edge(pb, d)
			largest = ext(pb)
		}
		if s.gap != nil && s.gap.Relative && n.kind != lineKind && n.kind != pointKind {
			largest = math.Max(largest, ext(n.flowBox(geom.Xform{Rot: n.rot, S: n.scale})))
		}
		target = target.Add(d.Mul(spec.LengthOf(s.gap, 0, largest)))
		if anchor == "" {
			own := n.flowBox(geom.Xform{Rot: n.rot, S: n.scale})
			n.center = target.Sub(edge(own, d.Mul(-1)))
			return nil
		}
	}
	p, err := n.localAnchor(anchor)
	if err != nil {
		return err
	}
	n.center = target.Sub(p.Mul(n.scale).Rotate(n.rot))
	return nil
}

// endpoint is a resolved line end point. clip is set for clip mode.
type endpoint struct {
	p    geom.Vec
	clip func(toward geom.Vec) geom.Vec
	// outline is the outline of the element for clip mode
	outline []geom.Vec
	// target is the element the end is attached to (an anchor of it or
	// clip mode), nil for other points
	target *node
}

func (s *scope) endpoint(e *spec.Point, n *node) (endpoint, error) {
	if len(e.List) > 0 {
		return endpoint{}, errList(n, e)
	}
	if e.Outer > 0 {
		cs, acc, caller, err := s.pointScope(e, n)
		if err != nil {
			return endpoint{}, err
		}
		local := *e
		local.Outer = 0
		ep, err := cs.endpoint(&local, caller)
		if err != nil || ep.clip == nil {
			return endpoint{p: acc.Apply(ep.p), target: ep.target}, err
		}
		var outline []geom.Vec
		for _, v := range ep.outline {
			outline = append(outline, acc.Apply(v))
		}
		return endpoint{p: acc.Apply(ep.p), outline: outline, target: ep.target, clip: func(q geom.Vec) geom.Vec {
			return acc.Apply(ep.clip(acc.Invert(q)))
		}}, nil
	}
	if e.Terms[0].MayClip() {
		m, acc, anchor, err := s.target(e.Terms[0], n)
		if err != nil {
			return endpoint{}, err
		}
		if spec.IsClipAnchor(anchor) {
			if m.kind == lineKind {
				return endpoint{}, fmt.Errorf("%s: clip mode is not possible for line %s", n, m)
			}
			if e.Terms[0].Sign < 0 {
				return endpoint{}, fmt.Errorf("%s: clip mode reference must not be negated", n)
			}
			off, err := s.evalTerms(e.Terms[1:], n)
			if err != nil {
				return endpoint{}, err
			}
			c := acc.Apply(m.frame().Apply(m.centroid()))
			var outline []geom.Vec
			if m.outline != nil {
				for _, v := range m.outline.Flat {
					outline = append(outline, acc.Apply(m.frame().Apply(v)))
				}
			}
			return endpoint{p: c, outline: outline, target: m, clip: func(q geom.Vec) geom.Vec {
				return acc.Apply(m.clipToward(acc.Invert(q))).Add(off)
			}}, nil
		}
	}
	p, err := s.eval(e, n)
	if err != nil {
		return endpoint{}, err
	}
	ep := endpoint{p: p}
	if len(e.Terms) == 1 && e.Terms[0].Kind == spec.TermRef && e.Terms[0].Sign >= 0 {
		// an anchor of an element
		if m, _, _, err := s.target(e.Terms[0], n); err == nil && m.kind != lineKind {
			ep.target = m
		}
	}
	return ep, nil
}

func (s *scope) resolveLine(n *node) error {
	if err := s.resolveLinePoints(n); err != nil {
		return err
	}
	if err := n.applyWave(); err != nil {
		return err
	}
	return n.applyWarp()
}

func (s *scope) resolveLinePoints(n *node) error {
	el := n.el
	if branched(el) {
		return s.resolveBranched(n)
	}
	var (
		pts    []geom.Vec
		route  string
		closed bool
		d0, dn geom.Vec
		err    error
	)
	if h := n.laneHost; h != nil {
		if err := s.resolve(h); err != nil {
			return n.neededBy(err, "lane")
		}
		pts, route, closed, d0, dn = h.lanePoints(n)
	} else {
		var eps []endpoint
		pts, eps, route, closed, d0, dn, err = s.linePoints(n)
		if err != nil {
			return err
		}
		if len(eps) > 1 {
			n.attached = [2]*node{eps[0].target, eps[len(eps)-1].target}
			// not for loops (both ends at the same element)
			if el.Block != nil && (el.FitEnds == nil || *el.FitEnds) && len(pts) >= 2 && (eps[0].target == nil || eps[0].target != eps[len(eps)-1].target) {
				gs, ge := lineGaps(el.Gap, pts[0].Dist(pts[len(pts)-1]))
				n.blockEnds = [2]*blockEnd{newBlockEnd(eps[0].outline, gs), newBlockEnd(eps[len(eps)-1].outline, ge)}
			}
		}
		if len(n.lanes) > 0 {
			n.laneEnds = [2]endpoint{eps[0], eps[len(eps)-1]}
			n.laneRoute, n.laneClosed, n.laneDirs = route, closed, [2]geom.Vec{d0, dn}
		}
	}
	if b := el.Block; b != nil && b.Relative {
		// relative: of the distance of the ends
		w := spec.Absolute(blockWidth(b, pts))
		c := *n.el
		c.Block = &w
		n.el = &c
		el = n.el
	}
	if g := el.Gap; g != nil && !closed && len(pts) >= 2 && route != "arc" {
		// the distance of the ends from their points (the outlines)
		pts = append([]geom.Vec(nil), pts...)
		c := len(pts)
		gs, ge := lineGaps(g, pts[0].Dist(pts[c-1]))
		pts[0] = shorten(pts[0], pts[1], gs)
		pts[c-1] = shorten(pts[c-1], pts[c-2], ge)
	}
	if f := el.Flash; f != nil && f.Enabled {
		if route == "flash" {
			return n.withField("flash", func() error {
				return fmt.Errorf("%s: flash is not possible for flash routes (they zigzag each segment)", n)
			})
		}
		if closed {
			return fmt.Errorf("%s: a closed line cannot flash", n)
		}
		track := pts
		if route == "curved" {
			track = geom.Spline(pts, false, d0, dn).Flat
		}
		if pts, err = flashAlong(track, f.Amplitude, f.Width); err != nil {
			return n.withField("flash", func() error { return fmt.Errorf("%s: flash: %w", n, err) })
		}
		route = ""
	}
	cnt := len(pts)
	n.pts = pts
	n.track = pts
	if route == "curved" {
		n.track = geom.Spline(pts, closed, d0, dn).Flat
	}
	n.center = geom.PolylineAt(n.track, 0.5)
	if n.trackOnly {
		return nil
	}

	draw := append([]geom.Vec(nil), pts...)
	start, end := heads(n)
	if closed && (start != nil || end != nil) {
		return fmt.Errorf("%s: a closed line has no line ends", n)
	}
	taper := el.Taper != nil && *el.Taper
	if el.Block != nil {
		if closed {
			return fmt.Errorf("%s: a closed line cannot be a block arrow", n)
		}
		if !taper {
			return n.blockArrow(start, end)
		}
		if el.Block.Value <= 0 {
			return n.withField("block", func() error {
				return fmt.Errorf("%s: block: a positive width expected", n)
			})
		}
	}
	if route != "curved" && !closed && cnt >= 3 {
		// heads on short segments (like the arc of a loop) follow the chord
		// over their length: the middle of their base lies on the line
		hsw := strokeWidth(el.Stroke, true)
		if start != nil && start.Element == nil {
			pts = chordEnd(pts, headLength(start, hsw), false)
		}
		if end != nil && end.Element == nil {
			pts = chordEnd(pts, headLength(end, hsw), true)
		}
		cnt = len(pts)
		draw = append([]geom.Vec(nil), pts...)
	}
	// the directions of the line ends: towards the neighbour points or
	// the control points of the curve
	startFrom, endFrom := pts[1], pts[cnt-2]
	if route == "curved" && cnt >= 2 {
		cs := geom.SplineControls(pts, false, d0, dn)
		startFrom, endFrom = cs[0][0], cs[len(cs)-1][1]
	}
	sw := strokeWidth(el.Stroke, true)
	if p := multiLines(el.Stroke, ""); p != nil {
		// the heads of parallel lines cover all of them
		sw = math.Max(sw, (1.6*p.total/0.7-6)/3)
	}
	if taper {
		// the usual line ends at the pointed ends of a tapered line
		sw = math.Max(sw, el.Block.Value/4)
	}
	if start != nil {
		h, p, err := s.makeHead(n, start, pts[0], startFrom, sw)
		if err != nil {
			return err
		}
		n.heads = append(n.heads, h)
		draw[0] = p
	}
	if end != nil {
		h, p, err := s.makeHead(n, end, pts[cnt-1], endFrom, sw)
		if err != nil {
			return err
		}
		h.atEnd = true
		n.heads = append(n.heads, h)
		draw[cnt-1] = p
	}
	if route == "curved" {
		if len(el.Corners) > 0 {
			return fmt.Errorf("%s: a curved line has no corners", n)
		}
		// keep the directions of the ends for the shortened curve
		if d0.IsZero() && cnt >= 2 && start != nil {
			d0 = startFrom.Sub(pts[0]).Norm()
		}
		if dn.IsZero() && cnt >= 2 && end != nil {
			dn = endFrom.Sub(pts[cnt-1]).Norm()
		}
		n.path = geom.Spline(draw, closed, d0, dn)
		return n.taper()
	}
	corners, err := n.cornerList(draw, closed)
	if err != nil {
		return err
	}
	n.path = geom.Polygon(draw, closed, corners)
	return n.taper()
}

// linePoints returns the points of a line (clipped and routed), its
// resolved end points, its route, whether it is closed and the directions
// of its ends.
func (s *scope) linePoints(n *node) ([]geom.Vec, []endpoint, string, bool, geom.Vec, geom.Vec, error) {
	el := n.el
	fail := func(err error) ([]geom.Vec, []endpoint, string, bool, geom.Vec, geom.Vec, error) {
		return nil, nil, "", false, geom.Vec{}, geom.Vec{}, err
	}
	if el.From == nil || el.To == nil {
		return fail(fmt.Errorf("%s: a line requires from and to", n))
	}
	exprs := append([]*spec.Point{el.From}, el.Via...)
	exprs = append(exprs, el.To)
	cnt := len(exprs)

	eps := make([]endpoint, cnt)
	for i, e := range exprs {
		if e == nil || len(e.Terms) == 0 {
			return fail(fmt.Errorf("%s: empty point", n))
		}
		field := "via"
		switch i {
		case 0:
			field = "from"
		case cnt - 1:
			field = "to"
		}
		err := n.withField(field, func() (err error) {
			switch {
			case e.Relative:
				// relative to the previous point (of an element end: its
				// point before the clipping, the anchor or the center)
				if i == 0 {
					return fmt.Errorf("%s: the start of a line cannot be relative (+...)", n)
				}
				eps[i].p, err = s.offset(e, n)
				eps[i].p = eps[i].p.Add(eps[i-1].p)
			case i == 0 || i == cnt-1:
				eps[i], err = s.endpoint(e, n)
			default:
				eps[i].p, err = s.eval(e, n)
			}
			return err
		})
		if err != nil {
			return fail(err)
		}
	}
	if cnt == 2 {
		// a line from an anchor of an element to the same anchor: a loop at
		// this side
		if ref, at, ok := sameAnchor(exprs[0], exprs[1]); ok {
			p, err := spec.ParsePoint(ref + ".*")
			if err == nil {
				if ep, err := s.endpoint(p, n); err == nil && ep.clip != nil {
					loop, err := n.selfLoop(ep, at)
					if err != nil {
						return fail(n.withField("loop", func() error { return err }))
					}
					return loop, []endpoint{ep, ep}, "", false, geom.Vec{}, geom.Vec{}, nil
				}
			}
		}
	}
	if cnt == 2 && eps[0].clip != nil && eps[1].clip != nil && eps[0].p.Dist(eps[1].p) < 1e-9 {
		// a line from an element to itself: a loop
		loop, err := n.selfLoop(eps[0], "")
		if err != nil {
			return fail(n.withField("loop", func() error { return err }))
		}
		return loop, eps, "", false, geom.Vec{}, geom.Vec{}, nil
	}
	if el.Loop != nil {
		return fail(n.withField("loop", func() error {
			return fmt.Errorf("%s: loop is only possible for lines from an element to itself (from: a.*, to: a.*)", n)
		}))
	}
	pts := make([]geom.Vec, cnt)
	for i, e := range eps {
		pts[i] = e.p
	}
	route := strings.ToLower(strings.TrimSpace(el.Route))
	// manhattan routes are routed between the centers of clipped ends and
	// clipped afterwards: toward the next point of the route
	lateClip := route == "manhattan" || route == "orthogonal"
	if !lateClip {
		if eps[0].clip != nil {
			pts[0] = eps[0].clip(eps[1].p)
		}
		if eps[cnt-1].clip != nil {
			pts[cnt-1] = eps[cnt-1].clip(eps[cnt-2].p)
		}
	}
	closed := el.Closed != nil && *el.Closed
	if closed && cnt > 2 && pts[0].Dist(pts[cnt-1]) < 1e-9 {
		pts = pts[:cnt-1] // the chain returns to the start anyway
		cnt--
	}
	var d0, dn geom.Vec
	if !closed {
		d0, dn = s.endDir(exprs[0], n, pts[0]), s.endDir(exprs[cnt-1], n, pts[cnt-1])
	}
	if (el.BendAt != nil || el.BendForm != "") && (el.Bend == nil || (route != "" && route != "straight")) {
		return fail(n.withField("bendAt", func() error {
			return fmt.Errorf("%s: bendAt and bendForm are only possible for bowed straight lines (with bend)", n)
		}))
	}
	switch route {
	case "", "straight":
		if el.Bend != nil {
			// a bow: through the belly at bendAt, bend to the left
			if cnt != 2 {
				return fail(n.withField("bend", func() error {
					return fmt.Errorf("%s: bend is not possible with via for straight lines", n)
				}))
			}
			if closed {
				return fail(n.withField("bend", func() error { return fmt.Errorf("%s: a closed line cannot bow", n) }))
			}
			form := strings.ToLower(strings.TrimSpace(el.BendForm))
			if form != "" && form != "soft" && form != "corner" {
				return fail(n.withField("bendForm", func() error {
					return fmt.Errorf("%s: invalid bendForm %q (use soft or corner)", n, el.BendForm)
				}))
			}
			at := spec.Percent(50)
			if el.BendAt != nil {
				at = *el.BendAt
			}
			belly := func(a, b geom.Vec) geom.Vec {
				d := b.Sub(a)
				l := d.Len()
				if l < 1e-9 {
					return a
				}
				t := at.Apply(l) / l
				// the left normal in the internal coordinates (y down)
				return a.Lerp(b, t).Add(geom.Vec{X: d.Y, Y: -d.X}.Mul(el.Bend.Apply(l) / l))
			}
			// the ends of elements are clipped toward the belly
			m := belly(eps[0].p, eps[1].p)
			if eps[0].clip != nil {
				pts[0] = eps[0].clip(m)
			}
			if eps[1].clip != nil {
				pts[1] = eps[1].clip(m)
			}
			pts = []geom.Vec{pts[0], belly(pts[0], pts[1]), pts[1]}
			clipped := pts
			if form != "corner" {
				// the arc runs between the centers (the points) of the ends
				// and is cut at the outlines of the elements, so that it
				// leaves them in the direction of the arc
				c0, c1 := eps[0].p, eps[1].p
				pts = []geom.Vec{c0, belly(c0, c1), c1}
				// a circular arc with the belly in the middle, sheared along
				// the line for other positions (an elliptic arc, its tangent at
				// the belly parallel to the line between the ends)
				a, b := pts[0], pts[2]
				l := a.Dist(b)
				h := el.Bend.Apply(l)
				if l > 1e-9 && math.Abs(h) > 1e-9 {
					u := b.Sub(a).Mul(1 / l)
					nv := geom.Vec{X: u.Y, Y: -u.X} // the left normal (y down)
					m, r, s0, sweep, ok := circleThrough(a, a.Lerp(b, 0.5).Add(nv.Mul(h)), b)
					if ok {
						shift := pts[1].Sub(a).Dot(u) - l/2
						arc := arcPoints(m, r, s0, sweep)
						for i, q := range arc {
							x, y := q.Sub(a).Dot(u), q.Sub(a).Dot(nv)
							arc[i] = a.Add(u.Mul(x + shift*y/h)).Add(nv.Mul(y))
						}
						arc[0], arc[len(arc)-1] = a, b
						arc = cutArc(arc, eps[0].p, eps[0].clip, false)
						arc = cutArc(arc, eps[1].p, eps[1].clip, true)
						if el.Gap != nil {
							gs, ge := lineGaps(el.Gap, l)
							arc = trimPolyline(trimPolyline(arc, gs, false), ge, true)
						}
						pts = arc
						// the gaps are cut along the arc
						route = "arc"
					}
				}
				if route != "arc" {
					pts = clipped
				}
			}
		}
	case "manhattan", "orthogonal":
		// the stubs at the ends are long enough for the heads of block
		// arrows (and the gap)
		stub := 0.0
		if el.Block != nil {
			stub = 3*blockWidth(el.Block, pts) + 6
			gs, ge := lineGaps(el.Gap, pts[0].Dist(pts[len(pts)-1]))
			stub += math.Max(gs, ge)
		}
		if el.Block == nil {
			// the last straight segments hold the heads (and the gap)
			sw := strokeWidth(el.Stroke, true)
			hs, he := heads(n)
			for _, h := range []*spec.Head{hs, he} {
				if h == nil {
					continue
				}
				L := headLength(h, sw)
				gs, ge := lineGaps(el.Gap, pts[0].Dist(pts[len(pts)-1]))
				g := math.Max(gs, ge)
				stub = math.Max(stub, math.Max(routeStub, L+g+6))
			}
		}
		// rounded or cut corners keep a straight end for the heads
		if cs := maxCornerSize(el.Corners); cs > 0 {
			if stub == 0 {
				stub = routeStub
			}
			stub += cs
		}
		pts = manhattan(pts, d0, dn, closed, stub)
		cnt = len(pts)
		if cnt >= 2 {
			if eps[0].clip != nil {
				pts[0] = eps[0].clip(pts[1])
			}
			if eps[len(eps)-1].clip != nil {
				pts[cnt-1] = eps[len(eps)-1].clip(pts[cnt-2])
			}
		}
		if el.Bend != nil {
			if len(el.Via) > 0 {
				return fail(n.withField("bend", func() error {
					return fmt.Errorf("%s: bend is not possible with via", n)
				}))
			}
			var err error
			if pts, err = bendRoute(pts, *el.Bend); err != nil {
				return fail(n.withField("bend", func() error { return fmt.Errorf("%s: %w", n, err) }))
			}
		}
	case "arc":
		// a circular arc: through the via point, or between the ends with
		// the height bend (default 25% of the distance, positive: to the
		// left)
		if el.Corners != nil {
			return fail(n.withField("corners", func() error { return fmt.Errorf("%s: corners are not possible for arc routes", n) }))
		}
		var mid func([]geom.Vec) geom.Vec
		switch cnt {
		case 2:
			bend := spec.Percent(25)
			if el.Bend != nil {
				bend = *el.Bend
			}
			mid = func(p []geom.Vec) geom.Vec {
				d := p[1].Sub(p[0])
				l := d.Len()
				if l < 1e-9 {
					return p[0]
				}
				// the left normal in the internal coordinates (y down)
				return p[0].Lerp(p[1], 0.5).Add(geom.Vec{X: d.Y, Y: -d.X}.Mul(bend.Apply(l) / l))
			}
			// the ends of elements are clipped toward the middle of the arc
			c := []geom.Vec{eps[0].p, eps[1].p}
			m := mid(c)
			if eps[0].clip != nil {
				pts[0] = eps[0].clip(m)
			}
			if eps[1].clip != nil {
				pts[1] = eps[1].clip(m)
			}
		case 3:
			if el.Bend != nil {
				return fail(n.withField("bend", func() error {
					return fmt.Errorf("%s: bend is not possible with via for arc routes (the arc runs through the via point)", n)
				}))
			}
			mid = func(p []geom.Vec) geom.Vec { return p[1] }
		default:
			return fail(n.withField("via", func() error {
				return fmt.Errorf("%s: an arc route has at most one via point (a point on the arc)", n)
			}))
		}
		a, b := pts[0], pts[len(pts)-1]
		m, r, a0, sweep, ok := circleThrough(a, mid(pts), b)
		if !ok {
			// on a line (bend 0): a straight line
			pts = []geom.Vec{a, b}
			route = ""
			break
		}
		if el.Gap != nil && !closed {
			// the gaps along the arc
			gs, ge := lineGaps(el.Gap, a.Dist(b))
			dir := math.Copysign(1, sweep)
			a0 += dir * gs / r
			sweep -= dir * (gs + ge) / r
		}
		pts = arcPoints(m, r, a0, sweep)
		route = "arc"
	case "flash", "lightning":
		// a zigzag per segment, bend is the amplitude
		route = "flash"
		if closed {
			return fail(fmt.Errorf("%s: a flash route cannot be closed", n))
		}
		var err error
		if pts, err = flashRoute(pts, el.Bend); err != nil {
			return fail(n.withField("bend", func() error { return fmt.Errorf("%s: %w", n, err) }))
		}
	case "curved", "curve", "smooth", "spline":
		route = "curved"
		if len(pts) == 2 && !d0.IsZero() && !dn.IsZero() && !closed {
			// between anchors with directions: a smooth version of the
			// manhattan route (through the middles of its inner segments)
			m := manhattan(pts, d0, dn, false)
			if el.Bend != nil {
				var err error
				if m, err = bendRoute(m, *el.Bend); err != nil {
					return fail(n.withField("bend", func() error { return fmt.Errorf("%s: %w", n, err) }))
				}
			}
			// (without bend the curve between the ends is kept)
			if len(m) > 3 && el.Bend != nil {
				c := []geom.Vec{m[0]}
				for i := 1; i+2 < len(m); i++ {
					c = append(c, m[i].Lerp(m[i+1], 0.5))
				}
				pts = append(c, m[len(m)-1])
			}
		} else if el.Bend != nil {
			return fail(n.withField("bend", func() error {
				return fmt.Errorf("%s: bend is only possible for manhattan and flash routes and curved routes between anchors", n)
			}))
		}
	default:
		return fail(n.withField("route", func() error {
			return fmt.Errorf("%s: invalid route %q (use straight, manhattan, curved, arc or flash)", n, el.Route)
		}))
	}
	return pts, eps, route, closed, d0, dn, nil
}

// shorten moves p towards q by s (but not beyond 90% of the distance).
func shorten(p, q geom.Vec, s float64) geom.Vec {
	if s == 0 {
		return p
	}
	d := q.Sub(p)
	l := d.Len()
	if l == 0 {
		return p
	}
	// negative: the end is moved beyond its point (away from q)
	if s > 0.9*l {
		s = 0.9 * l
	}
	return p.Add(d.Mul(s / l))
}

// flowBox returns the bounding box of the node's outline mapped by x.
func (n *node) flowBox(x geom.Xform) geom.Rect {
	var r geom.Rect
	if n.outline != nil {
		for _, p := range n.outline.Flat {
			r.Add(x.Apply(p))
		}
	}
	if !r.Valid {
		r.Add(x.Apply(geom.Vec{}))
	}
	return r
}

// edge returns the point of the box border in direction d (a compass
// vector): for example the middle of the right edge for east.
func edge(r geom.Rect, d geom.Vec) geom.Vec {
	c := r.Min.Lerp(r.Max, 0.5)
	return geom.Vec{X: c.X + d.X*r.Width()/2, Y: c.Y + d.Y*r.Height()/2}
}

// named returns the element name of the scope s as seen by the element
// self: names of scopes are qualified (ui:b), self finds those of its
// namespaces (innermost first) by their local names, then the others.
func (s *scope) named(name string, self *node) *node {
	x := self
	for x != nil && x.scope != s {
		x = x.scope.owner
	}
	if x != nil && x.el != nil {
		for ns := x.el.Namespace; ns != ""; {
			if m := s.byName[ns+spec.QualifierSeparator+name]; m != nil {
				return m
			}
			i := strings.LastIndex(ns, spec.QualifierSeparator)
			if i < 0 {
				break
			}
			ns = ns[:i]
		}
	}
	return s.byName[name]
}

// outer returns the enclosing scope defining name for the elements of a
// group (nil if there is none). Components are self-contained: names are
// not searched outside of a component instance.
func (s *scope) outer(name string, self *node) *scope {
	for sc := s; sc.owner != nil && sc.owner.def == ""; {
		sc = sc.owner.scope
		if sc.named(name, self) != nil {
			return sc
		}
	}
	return nil
}

// resolveOuter resolves an element of an enclosing scope for an element of
// a nested group. The groups in between are positioned by their content,
// so their coordinates are the coordinates of the enclosing scope.
func (s *scope) resolveOuter(name string, self *node) (*node, error) {
	m := s.named(name, self)
	for sc := self.scope; self != nil && sc != s && sc.owner != nil; sc = sc.owner.scope {
		if sc.owner.outward == "" {
			sc.owner.outward = fmt.Sprintf("%s refers to %s", self, m)
		}
	}
	if err := m.ensureBuilt(); err != nil {
		return nil, self.neededBy(err, "")
	}
	if err := s.resolve(m); err != nil {
		return nil, self.neededBy(err, "")
	}
	return m, nil
}

// placeByContent positions a group whose elements refer to elements
// outside of the group: its coordinate system is the one of the enclosing
// scope.
func (s *scope) placeByContent(n *node) error {
	el := n.el
	var fields []string
	if el.At != nil {
		fields = append(fields, "at")
	}
	if len(el.Around) > 0 {
		fields = append(fields, "around")
	}
	if el.Anchor != "" {
		fields = append(fields, "anchor")
	}
	if n.rot != 0 {
		fields = append(fields, "rotate")
	}
	if n.scale != 1 {
		fields = append(fields, "scale")
	}
	if len(fields) > 0 {
		n.field = fields[0]
		return fmt.Errorf("%s: %s not possible: the group is positioned by its content, because %s", n, strings.Join(fields, ", "), n.outward)
	}
	n.center = geom.Vec{}
	return nil
}

// refOrOuter resolves the first name of a reference. It returns the node
// and the transformation from its scope into this scope: the identity for
// elements of this and enclosing group scopes, the drawn transformation for
// elements outside of the component given for element parameters.
// References to those are only resolved after the layout of the drawing.
func (s *scope) refOrOuter(name string, self *node) (*node, geom.Xform, error) {
	if s.named(name, self) == nil && s.outer(name, self) == nil {
		if r := s.refTarget(name); r != nil {
			if !s.l.final {
				s.l.deferHits++
				return nil, geom.Xform{}, fmt.Errorf("%s refers to %s outside of its component", self, r)
			}
			if err := r.scope.resolve(r); err != nil {
				return nil, geom.Xform{}, self.neededBy(err, "")
			}
			return r, s.drawXform().Inverse().Compose(r.scope.drawXform()), nil
		}
	}
	m, err := s.ref(name, self)
	return m, geom.Identity(), err
}

// lineGaps returns the distances of the ends of a line from their points
// (the end defaults to the start), relative ones of the distance L of the
// ends.
func lineGaps(g *spec.Gap, L float64) (float64, float64) {
	if g == nil {
		return 0, 0
	}
	gs := spec.LengthOf(g.X, 0, L)
	return gs, spec.LengthOf(g.Y, gs, L)
}

// grown returns a closed outline offset outwards by d (nil for none).
func grown(outline []geom.Vec, d float64) []geom.Vec {
	if len(outline) < 3 || math.Abs(d) < 1e-9 {
		return outline
	}
	// sharp corners stay sharp (miter): the ends of block arrows take them
	return geom.Offset(outline, d, "miter", 4)
}

// blockWidth returns the width of a block arrow (relative: of the distance
// of the ends).
func blockWidth(b *spec.Length, pts []geom.Vec) float64 {
	if !b.Relative {
		return b.Value
	}
	if len(pts) < 2 {
		return 0
	}
	return b.Apply(pts[0].Dist(pts[len(pts)-1]))
}

// dirTo returns the unit vector from a toward b (zero if they are equal).
func dirTo(a, b geom.Vec) geom.Vec {
	d := b.Sub(a)
	l := d.Len()
	if l < 1e-9 {
		return geom.Vec{}
	}
	return d.Mul(1 / l)
}

// cutArc cuts the part of a polyline inside the outline of an end (given by
// its center c and the clip function, the point of the outline toward a
// point) at the start or at the end: the polyline then begins (ends) at the
// point where it leaves the outline.
func cutArc(arc []geom.Vec, c geom.Vec, clip func(geom.Vec) geom.Vec, atEnd bool) []geom.Vec {
	if clip == nil || len(arc) < 2 {
		return arc
	}
	if atEnd {
		r := make([]geom.Vec, len(arc))
		for i, q := range arc {
			r[len(arc)-1-i] = q
		}
		r = cutArc(r, c, clip, false)
		for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
			r[i], r[j] = r[j], r[i]
		}
		return r
	}
	inside := func(q geom.Vec) bool {
		d := q.Dist(c)
		return d < 1e-9 || d < clip(q).Dist(c)
	}
	for i := 1; i < len(arc); i++ {
		if inside(arc[i]) {
			continue
		}
		// the crossing between arc[i-1] (inside) and arc[i] (outside)
		lo, hi := arc[i-1], arc[i]
		for k := 0; k < 40; k++ {
			m := lo.Lerp(hi, 0.5)
			if inside(m) {
				lo = m
			} else {
				hi = m
			}
		}
		return append([]geom.Vec{hi}, arc[i:]...)
	}
	return arc
}
