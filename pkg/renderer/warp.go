package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/font"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
	"go.yaml.in/yaml/v3"
)

// warp lays the local box of an element over a path: the width of the box
// along the path (stretched to its length), the height across it. By
// default (side center) the horizontal center line of the box becomes the
// path, with side above the box stands on the path (its bottom gap above
// it), with below it hangs below it.
type warp struct {
	base []geom.Vec // the dense path
	cum  []float64  // the arc lengths of its points
	x0   float64    // the left edge of the box
	w    float64    // the width of the box
	yref float64    // the height of the box mapped onto the path
	// mirror maps the left edge of the box to the end of the path
	mirror bool
}

func newWarp(path []geom.Vec, box geom.Rect, side string, gap float64) (*warp, error) {
	base := subPolyline(path, 0, 1, 1)
	cum := make([]float64, len(base))
	for i := 1; i < len(base); i++ {
		cum[i] = cum[i-1] + base[i].Dist(base[i-1])
	}
	m := &warp{base: base, cum: cum, x0: box.Min.X, w: box.Width()}
	switch strings.ToLower(side) {
	case "", "center":
		m.yref = (box.Min.Y + box.Max.Y) / 2
	case "above":
		m.yref = box.Max.Y + gap
	case "below":
		m.yref = box.Min.Y - gap
	default:
		return nil, fmt.Errorf("invalid side %q (use center, above or below)", side)
	}
	return m, nil
}

func (m *warp) length() float64 { return m.cum[len(m.cum)-1] }

// at returns the point and the direction of the path at arc length s
// (extended straight beyond its ends).
func (m *warp) at(s float64) (geom.Vec, geom.Vec) {
	n := len(m.base)
	i := 1
	for i < n-1 && m.cum[i] < s {
		i++
	}
	a, b := m.base[i-1], m.base[i]
	l := m.cum[i] - m.cum[i-1]
	if l < 1e-12 {
		return a, geom.Vec{X: 1}
	}
	d := b.Sub(a).Mul(1 / l)
	return a.Add(d.Mul(s - m.cum[i-1])), d
}

// apply maps a point of the box.
func (m *warp) apply(p geom.Vec) geom.Vec {
	u := (p.X - m.x0) / m.w
	if m.mirror {
		u = 1 - u
	}
	s := u * m.length()
	q, t := m.at(s)
	// local y points down, Perp is left of the direction (up for east)
	return q.Add(t.Perp().Mul(m.yref - p.Y))
}

// routeCurve returns the curve through points for a route: straight,
// curved (a spline) or arc (three points).
func routeCurve(pts []geom.Vec, route string) ([]geom.Vec, error) {
	switch route {
	case "", "straight":
		return pts, nil
	case "curved", "smooth", "spline":
		return geom.Spline(pts, false, geom.Vec{}, geom.Vec{}).Flat, nil
	case "arc":
		if len(pts) != 3 {
			return nil, fmt.Errorf("route arc needs 3 points (start, a point on the arc, end)")
		}
		c := arcThrough(pts[0], pts[1], pts[2])
		if c == nil {
			return nil, fmt.Errorf("route arc: the points are on a line")
		}
		return c, nil
	}
	return nil, fmt.Errorf("invalid route %q (use straight, curved or arc)", route)
}

// dense returns the points of a polyline with segments of at most step.
func dense(pts []geom.Vec, closed bool, step float64) []geom.Vec {
	var res []geom.Vec
	n := len(pts)
	for i, q := range pts {
		if i > 0 {
			res = appendDense(res, pts[i-1], q, step)
		}
		res = append(res, q)
	}
	if closed && n > 1 && pts[0].Dist(pts[n-1]) > 1e-9 {
		res = appendDense(res, pts[n-1], pts[0], step)
	}
	return res
}

func appendDense(res []geom.Vec, a, b geom.Vec, step float64) []geom.Vec {
	if k := int(math.Ceil(a.Dist(b) / step)); k > 1 {
		for j := 1; j < k; j++ {
			res = append(res, a.Lerp(b, float64(j)/float64(k)))
		}
	}
	return res
}

// mapPoints maps (dense) points.
func mapPoints(pts []geom.Vec, closed bool, f func(geom.Vec) geom.Vec) []geom.Vec {
	d := dense(pts, closed, 2)
	res := make([]geom.Vec, len(d))
	for i, p := range d {
		res[i] = f(p)
	}
	return res
}

func mapPath(p *geom.Path, f func(geom.Vec) geom.Vec) *geom.Path {
	if p == nil {
		return nil
	}
	parts, closed := p.Parts()
	if len(parts) > 1 {
		// subpath by subpath
		r := &geom.Path{}
		for i, pts := range parts {
			r.Append(mapPart(pts, closed[i], f))
		}
		r.Closed = p.Closed
		return r
	}
	return mapPart(p.Flat, p.Closed, f)
}

func mapPart(flat []geom.Vec, closed bool, f func(geom.Vec) geom.Vec) *geom.Path {
	if closed && len(flat) > 1 && flat[0].Dist(flat[len(flat)-1]) < 1e-9 {
		flat = flat[:len(flat)-1]
	}
	if len(flat) < 2 {
		// a bare move: only its point
		pts := make([]geom.Vec, len(flat))
		for i, p := range flat {
			pts[i] = f(p)
		}
		return geom.Polygon(pts, false, nil)
	}
	// without the points on straight parts
	return geom.Polygon(simplifyRoute(mapPoints(flat, closed, f)), closed, nil)
}

// applyWarp lays an element over the path given by warp: the outlines of
// shapes (and their vertices) are mapped, also those of the parts of
// groups and component instances and the lines in them; the texts are set
// character by character along their mapped center line (warpTexts,
// default true). Warped shapes are centered at the origin again.
func (n *node) applyWarp() error {
	el := n.el
	if el.Warp == nil && len(el.Pull) == 0 && el.Skew == nil && el.Flip == nil && el.Project == nil {
		if el.AnchorBase != "" {
			return fmt.Errorf("%s: anchorBase is only possible for warped or distorted elements", n)
		}
		return nil
	}
	if n.outline != nil {
		n.pre = &origGeom{outline: n.outline, shape: n.shape, w: n.w, h: n.h, lc: n.lc, verts: append([]geom.Vec(nil), n.verts...)}
	}
	switch strings.ToLower(el.AnchorBase) {
	case "", "result":
	case "original":
		if n.outline != nil {
			// the geometry of the original for its anchors
			n.orig = &origGeom{outline: n.outline, shape: n.shape, w: n.w, h: n.h, lc: n.lc, verts: append([]geom.Vec(nil), n.verts...)}
		}
	default:
		return fmt.Errorf("%s: invalid anchorBase %q (use result or original)", n, el.AnchorBase)
	}
	if err := n.layOver(); err != nil {
		return err
	}
	return n.distort()
}

// layOver lays an element over the path of warp.
func (n *node) layOver() error {
	wp := n.el.Warp
	if wp == nil {
		return nil
	}
	switch {
	case n.kind == pointKind || (n.outline == nil && n.kind != lineKind):
		return fmt.Errorf("%s: warp is not possible for a point", n)
	case len(wp.Points) < 2:
		return fmt.Errorf("%s: warp: at least 2 points (the path) expected", n)
	}
	var pts []geom.Vec
	for _, p := range wp.Points {
		// user coordinates: y axis points up
		pts = append(pts, geom.Vec{X: p.X, Y: -p.Y})
	}
	curve, err := routeCurve(pts, wp.Route)
	if err != nil {
		return fmt.Errorf("%s: warp: %w", n, err)
	}
	if geom.PolylineLength(curve) < 1e-9 {
		return fmt.Errorf("%s: warp: the path has no length", n)
	}
	box := pathBox(n.deformFlat())
	if box.Width() < 1e-9 {
		return fmt.Errorf("%s: warp: the element has no width", n)
	}
	m, err := newWarp(curve, box, wp.Side, spec.LengthOf(wp.Gap, 0, box.Height()))
	if err != nil {
		return fmt.Errorf("%s: warp: %w", n, err)
	}
	m.mirror = wp.Mirror
	if n.kind == lineKind {
		// the line keeps its center
		n.warpLine(geom.Identity(), m.apply)
		c, bb := box.Min.Lerp(box.Max, 0.5), pathBox(n.deformFlat())
		d := c.Sub(bb.Min.Lerp(bb.Max, 0.5))
		n.warpLine(geom.Identity(), func(p geom.Vec) geom.Vec { return p.Add(d) })
		return nil
	}
	tm := textsOf(n.el, textsAlong)
	n.warpPath = m.base
	n.recordMap(m.apply)
	if n.kind == instKind {
		return n.warpContent(m.apply, tm)
	}
	if tm != textsKept && hasText(n.el.Text) {
		t := n.el.Text
		if err := n.checkFollow(t); err != nil {
			return fmt.Errorf("%s: warp: the text is warped (warpTexts: keep keeps it): %w", n, err)
		}
		if t.Position != "" {
			return fmt.Errorf("%s: warp: the warped text is centered (position is possible with warpTexts: keep)", n)
		}
	}
	if err := n.warpShape(m.apply, tm); err != nil {
		return err
	}
	// centered at the origin
	bb := pathBox(n.drawn().Flat)
	c := bb.Min.Lerp(bb.Max, 0.5)
	path := make([]geom.Vec, len(n.warpPath))
	for i, p := range n.warpPath {
		path[i] = p.Sub(c)
	}
	n.warpPath = path
	shift := func(p geom.Vec) geom.Vec { return p.Sub(c) }
	n.recordMap(shift)
	return n.warpShape(shift, textsMoved)
}

// origGeom is the geometry of a warped or distorted element before, for
// its anchors (anchorBase: original); deform maps them onto the result.
type origGeom struct {
	outline, shape *geom.Path
	w, h           float64
	lc             geom.Vec
	verts          []geom.Vec
	deform         func(geom.Vec) geom.Vec
}

// recordMap records a map of the geometry for the anchors of the original.
func (n *node) recordMap(f func(geom.Vec) geom.Vec) {
	for _, o := range []*origGeom{n.orig, n.pre} {
		if o == nil {
			continue
		}
		if prev := o.deform; prev != nil {
			o.deform = func(p geom.Vec) geom.Vec { return f(prev(p)) }
		} else {
			o.deform = f
		}
	}
}

// withPre calls f with the geometry before the deformation.
func (n *node) withPre(f func() error) error {
	o := n.pre
	cur := origGeom{outline: n.outline, shape: n.shape, w: n.w, h: n.h, lc: n.lc, verts: n.verts}
	orig := n.orig
	n.outline, n.shape, n.w, n.h, n.lc, n.verts, n.orig = o.outline, o.shape, o.w, o.h, o.lc, o.verts, nil
	defer func() {
		n.outline, n.shape, n.w, n.h, n.lc, n.verts, n.orig = cur.outline, cur.shape, cur.w, cur.h, cur.lc, cur.verts, orig
	}()
	return f()
}

// originalAnchor returns a geometric anchor (compass, angle, vertex) of
// the original geometry moved with the deformation, false for others.
func (n *node) originalAnchor(a string) (geom.Vec, bool, error) {
	o := n.orig
	l := strings.ToLower(strings.TrimSpace(a))
	if o == nil || o.deform == nil || l == "" || l == "centroid" || l == "origin" {
		return geom.Vec{}, false, nil
	}
	if _, ok := n.anchors[a]; ok {
		return geom.Vec{}, false, nil
	}
	// the anchor of the original
	cur := origGeom{outline: n.outline, shape: n.shape, w: n.w, h: n.h, lc: n.lc, verts: n.verts}
	n.outline, n.shape, n.w, n.h, n.lc, n.verts = o.outline, o.shape, o.w, o.h, o.lc, o.verts
	n.orig = nil
	p, err := n.localAnchor(a)
	n.outline, n.shape, n.w, n.h, n.lc, n.verts = cur.outline, cur.shape, cur.w, cur.h, cur.lc, cur.verts
	n.orig = o
	if err != nil {
		return p, true, err
	}
	return o.deform(p), true, nil
}

// warpXform returns the transformation of the path of a warped element
// into the canvas, false if the path is not drawn.
func (n *node) warpXform() (geom.Xform, bool) {
	if n.warpPath == nil || n.el.Warp == nil || n.el.Warp.Stroke == nil {
		return geom.Xform{}, false
	}
	if n.kind == instKind {
		return n.inner.drawXform(), true
	}
	return n.drawXform(), true
}

// warpShape maps the local geometry of a shape: the outline, the vertices,
// the center, and the text (if warped: character by character along the
// mapped center line of the text).
func (n *node) warpShape(f func(geom.Vec) geom.Vec, tm textMap) error {
	if n.image != nil {
		return n.warpImage(f)
	}
	if tm == textsKept && n.keptAt == nil && hasText(n.el.Text) && n.el.Text.Position == "" && n.typ != "text" {
		// the point the text is placed at in the original
		p, err := n.localAnchor("centroid")
		if err != nil {
			return err
		}
		n.keptAt = &p
	}
	if n.keptAt != nil {
		p := f(*n.keptAt)
		n.keptAt = &p
	}
	if tm <= textsKept {
		tm = textsKept
	}
	if n.wholeText == nil && tm == textsOutline && hasText(n.el.Text) && n.el.Text.Position == "" {
		// the text as a whole: its outlines mapped point by point
		wt, err := n.outlineText()
		if err != nil {
			return err
		}
		n.wholeText = wt
	}
	if wt := n.wholeText; wt != nil {
		var src, dst []geom.Vec
		for _, poly := range wt.polys {
			for k, p := range poly {
				poly[k] = f(p)
				src, dst = append(src, p), append(dst, poly[k])
			}
		}
		if wt.affine {
			// an affine map (a mirroring, a skew): the text stays a text
			// with this map, else it is drawn as its outlines
			m, ok := geom.FitAffine(src, dst)
			if ok {
				tol := 1e-6 * math.Max(1, wt.b.fs.size)
				for i, p := range src {
					if m.Apply(p).Dist(dst[i]) > tol {
						ok = false
						break
					}
				}
			}
			if ok {
				wt.m = m.Compose(wt.m)
			} else {
				wt.affine = false
			}
		}
	} else if tm >= textsAlong && hasText(n.el.Text) && n.curvedBlock == nil {
		t := n.el.Text
		if n.checkFollow(t) == nil && t.Position == "" {
			b, err := n.scope.l.layoutText(t, false, n.styles, n.w)
			if err != nil {
				return fmt.Errorf("%s: %w", n, err)
			}
			box := pathBox(n.drawn().Flat)
			line := []geom.Vec{{X: box.Min.X, Y: n.lc.Y}, {X: box.Max.X, Y: n.lc.Y}}
			fc := followCurve{pts: mapPoints(line, false, f), side: "center", at: 0.5, align: "middle"}
			n.curved, _, _ = setCurved(b, &fc)
			n.curvedBlock = b
		}
	} else {
		for i := range n.curved {
			if tm >= textsAlong {
				n.curved[i].mapGlyph(f)
			} else {
				n.curved[i].p = f(n.curved[i].p)
			}
		}
	}
	n.outline = mapPath(n.outline, f)
	n.shape = mapPath(n.shape, f)
	n.strokeRuns = mapPath(n.strokeRuns, f)
	verts := make([]geom.Vec, len(n.verts))
	for i, v := range n.verts {
		verts[i] = f(v)
	}
	if n.verts != nil {
		n.verts = verts
	}
	n.lc = f(n.lc)
	ob := pathBox(n.outline.Flat)
	n.w, n.h = ob.Width(), ob.Height()
	return nil
}

// wholeText is a text mapped as a whole (warpTexts: outline): the
// outlines of its characters (local coordinates), mapped point by point
// like the outline of the element.
type wholeText struct {
	b     *textBlock
	polys [][]geom.Vec
	// bold is the stroke of a synthesized bold
	bold bool
	// affine is set while all maps of the text are affine (mirrorings,
	// skews): it is drawn as a text (in the font of the viewer) with the map
	// m of the local coordinates, at org (the label point before the
	// mapping) with the upper left corner tl. The outlines are used for
	// other maps and in the outputs without such texts.
	affine bool
	m      geom.Affine
	org    geom.Vec
	tl     geom.Vec
	// grad is the gradient of the text drawn with m (in the coordinates of
	// the text: the map mirrors it)
	grad *spec.Gradient
}

// outlineText returns the text of the element as outlines for warping it
// as a whole. Texts of fonts without outlines (the built-in metrics) are
// drawn with a Go font.
func (n *node) outlineText() (*wholeText, error) {
	b, err := n.scope.l.layoutText(n.el.Text, false, n.styles, n.w)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", n, err)
	}
	if b.rich != nil {
		// a text with markup: the outlines of its parts, the lines of its
		// formulas as filled polygons
		tl, err := b.topLeft("")
		if err != nil {
			return nil, err
		}
		polys, strokes, err := b.outlines(tl)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		for _, s := range strokes {
			polys = append(polys, strokePolys(s, b.fs.size/12)...)
		}
		res := &wholeText{b: b, affine: true, m: geom.IdentityAffine(), org: n.lc, tl: tl, grad: n.textGradient()}
		for _, poly := range polys {
			m := make([]geom.Vec, len(poly))
			for k, p := range poly {
				m[k] = n.lc.Add(geom.Vec{X: p.X * b.fs.sx, Y: p.Y * b.fs.sy})
			}
			res.polys = append(res.polys, m)
		}
		return res, nil
	}
	fs := b.fs
	file, italic, bold := fs.font.File, fs.font.SyntheticItalic, fs.font.SyntheticBold
	if file == nil {
		file, italic, bold = font.Fallback(fs.bold), fs.italic, false
	}
	tl, err := b.topLeft("")
	if err != nil {
		return nil, err
	}
	res := &wholeText{b: b, bold: bold, affine: true, m: geom.IdentityAffine(), org: n.lc, tl: tl, grad: n.textGradient()}
	// the center of the line box corresponds to dominant-baseline central
	shift := (file.Ascent() - file.Descent()) / 2 * fs.size
	maxSeg := math.Max(0.3, fs.size/12)
	for i, line := range b.lines {
		w := file.Width(line) * fs.size
		x0 := tl.X + b.pad
		switch fs.align {
		case "middle":
			x0 = tl.X + b.bw/2 - w/2
		case "end":
			x0 = tl.X + b.bw - b.pad - w
		}
		base := tl.Y + b.pad + (float64(i)+0.5)*fs.lh + shift
		cs, err := file.Contours(line, fs.size, x0, base, maxSeg)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		for _, c := range cs {
			poly := make([]geom.Vec, len(c))
			for k, p := range c {
				x := p[0]
				if italic {
					x -= 0.2 * (p[1] - base)
				}
				poly[k] = n.lc.Add(geom.Vec{X: x * fs.sx, Y: p[1] * fs.sy})
			}
			res.polys = append(res.polys, poly)
		}
	}
	return res, nil
}

// textMap selects how the texts of a warped or distorted element are
// mapped.
type textMap int

const (
	// textsMoved: only the geometry is moved (not a warp of the element)
	textsMoved textMap = iota
	// textsKept: the texts keep their form, only the point they are
	// placed at is mapped (warpTexts: keep)
	textsKept
	// textsAlong: the characters are set along the mapped center line
	// (their positions and directions are mapped, not their form)
	textsAlong
	// textsOutline: the outlines of the characters are mapped
	textsOutline
)

// textsOf returns the mapping of the texts of an element: its own
// warpTexts, else inherited (def).
func textsOf(el *spec.Element, def textMap) textMap {
	if el.WarpTexts == nil {
		return def
	}
	switch *el.WarpTexts {
	case spec.WarpKeep:
		return textsKept
	case spec.WarpOutline:
		return textsOutline
	}
	return textsAlong
}

// warpContent warps the parts of a group or component instance (inner
// coordinates); the outline of the element is the warped box of its
// content.
func (n *node) warpContent(f func(geom.Vec) geom.Vec, tm textMap) error {
	// drawn as a whole (with the path)
	n.open = false
	if err := warpScope(n.inner, geom.Identity(), f, tm); err != nil {
		return err
	}
	n.outline = mapPath(n.outline, f)
	n.verts = nil
	var bb geom.Rect
	for _, c := range n.inner.nodes {
		if c.state == deferred {
			continue
		}
		b, err := c.bbox(geom.Identity(), false)
		if err != nil {
			return err
		}
		bb.Union(b)
	}
	if bb.Valid {
		n.w, n.h = bb.Width(), bb.Height()
		n.lc = bb.Min.Lerp(bb.Max, 0.5)
	}
	return nil
}

// warpScope warps the elements of a scope; x maps the scope coordinates to
// the coordinates of the warped element, f warps them.
// inherited returns the mapping of the texts of a part: its own
// warpTexts, else that of the warped element (internal moves stay).
func inherited(c *node, tm textMap) textMap {
	if tm == textsMoved {
		return tm
	}
	return textsOf(c.el, tm)
}

func warpScope(s *scope, x geom.Xform, f func(geom.Vec) geom.Vec, tm textMap) error {
	for _, c := range s.nodes {
		if c.state == deferred {
			continue // lines to elements outside of the component
		}
		if err := warpPart(c, x, f, tm); err != nil {
			return err
		}
	}
	return nil
}

// warpPart warps an element by f given in the coordinates x maps from.
func warpPart(c *node, x geom.Xform, f func(geom.Vec) geom.Vec, tm textMap) error {
	if c.kind != lineKind && c.el.Warpable != nil && !*c.el.Warpable {
		// not warpable: moved with its center, its form is kept
		fx := x.Compose(c.frame())
		d := fx.Invert(f(fx.Apply(c.lc))).Sub(c.lc)
		return c.translate(d)
	}
	switch c.kind {
	case lineKind:
		c.warpLine(x, f)
	case shapeKind:
		fx := x.Compose(c.frame())
		if err := c.warpShape(func(p geom.Vec) geom.Vec { return fx.Invert(f(fx.Apply(p))) }, inherited(c, tm)); err != nil {
			return err
		}
	case instKind:
		fx := x.Compose(c.frame())
		if err := warpScope(c.inner, fx, f, inherited(c, tm)); err != nil {
			return err
		}
		local := func(p geom.Vec) geom.Vec { return fx.Invert(f(fx.Apply(p))) }
		c.outline = mapPath(c.outline, local)
		c.lc = local(c.lc)
		c.verts = nil
		ob := pathBox(c.outline.Flat)
		c.w, c.h = ob.Width(), ob.Height()
	}
	return nil
}

// warpLine warps the geometry of a line (scope coordinates).
func (n *node) warpLine(x geom.Xform, f func(geom.Vec) geom.Vec) {
	g := func(p geom.Vec) geom.Vec { return x.Invert(f(x.Apply(p))) }
	// new slices: the track may share the points
	mapAll := func(pts []geom.Vec) []geom.Vec {
		if pts == nil {
			return nil
		}
		res := make([]geom.Vec, len(pts))
		for i, p := range pts {
			res[i] = g(p)
		}
		return res
	}
	if n.track != nil {
		n.track = mapPoints(n.track, false, g)
	}
	n.pts = mapAll(n.pts)
	n.path = mapPath(n.path, g)
	for _, h := range n.heads {
		for i := range h.polys {
			h.polys[i].pts = mapAll(h.polys[i].pts)
		}
		h.c, h.tip = g(h.c), g(h.tip)
	}
	n.starts, n.ends = mapAll(n.starts), mapAll(n.ends)
	n.center = g(n.center)
	if n.junction != nil {
		j := g(*n.junction)
		n.junction = &j
	}
	for _, a := range n.arms {
		a.warpLine(x, f)
	}
}

// distort skews an element and pulls anchors of it (pull): the anchor
// moves by the vector, the points around it within the radius follow, the
// less the farther they are (smoothly). The outline, the parts of groups and
// component instances and the texts (warpTexts) are mapped.
func (n *node) distort() error {
	el := n.el
	if len(el.Pull) == 0 && el.Skew == nil && el.Flip == nil && el.Project == nil {
		return nil
	}
	if n.kind == pointKind || (n.outline == nil && n.kind != lineKind) {
		return fmt.Errorf("%s: pull, skew, flip and project are not possible for a point", n)
	}
	flat := n.deformFlat()
	center := n.lc
	if n.kind == lineKind {
		b := pathBox(flat)
		center = b.Min.Lerp(b.Max, 0.5)
	}
	var maps []func(geom.Vec) geom.Vec
	apply := func(p geom.Vec) geom.Vec {
		for _, g := range maps {
			p = g(p)
		}
		return p
	}
	if fl := el.Flip; fl != nil {
		omit := map[string]bool{}
		for _, o := range el.OmitFlip {
			for _, w := range strings.Split(o, ",") {
				w = strings.TrimSpace(w)
				switch w {
				case "fill", "stroke", "text", "fade", "blur":
					omit[w] = true
				default:
					return fmt.Errorf("%s: omitFlip: fill, stroke, text, fade or blur expected, found %q", n, w)
				}
			}
		}
		n.flipPaints(fl.Axis, omit)
		// the axis through the center (y points down)
		a := fl.Axis * math.Pi / 180
		u := geom.Vec{X: math.Cos(a), Y: -math.Sin(a)}
		c := center
		maps = append(maps, func(p geom.Vec) geom.Vec {
			d := p.Sub(c)
			return c.Add(u.Mul(2 * d.Dot(u)).Sub(d))
		})
	}
	if sk := el.Skew; sk != nil {
		if math.Abs(sk.X) >= 80 || math.Abs(sk.Y) >= 80 {
			return fmt.Errorf("%s: skew: the angles must be less than 80 degrees", n)
		}
		tx, ty := math.Tan(sk.X*math.Pi/180), math.Tan(sk.Y*math.Pi/180)
		c := center
		maps = append(maps, func(p geom.Vec) geom.Vec {
			// y points down: the top moves right, the right side up
			d := p.Sub(c)
			return c.Add(geom.Vec{X: d.X - d.Y*tx, Y: d.Y - d.X*ty})
		})
	}
	for i, pl := range el.Pull {
		if pl == nil || strings.TrimSpace(pl.At) == "" {
			return fmt.Errorf("%s: pull[%d]: the anchor (at) is missing", n, i+1)
		}
		a, err := n.pullPoint(pl.At)
		if err != nil {
			return fmt.Errorf("pull[%d]: %w", i+1, err)
		}
		// the anchor as moved by the previous maps
		a = apply(a)
		// default: the whole shape follows, the farthest point stays
		var far float64
		for _, p := range flat {
			far = math.Max(far, apply(p).Dist(a))
		}
		r := spec.LengthOf(pl.Radius, far, far)
		if r <= 0 {
			return fmt.Errorf("%s: pull[%d]: the radius must be positive", n, i+1)
		}
		by := geom.Vec{X: pl.By.X, Y: -pl.By.Y}
		maps = append(maps, func(p geom.Vec) geom.Vec {
			d := p.Dist(a) / r
			if d >= 1 {
				return p
			}
			w := 1 - d*d
			return p.Add(by.Mul(w * w))
		})
	}
	if pr := el.Project; pr != nil {
		// the box after skew and pulls
		var box geom.Rect
		for _, p := range flat {
			box.Add(apply(p))
		}
		g, err := projectMap(pr, box)
		if err != nil {
			return fmt.Errorf("%s: project: %w", n, err)
		}
		maps = append(maps, g)
	}
	def := textsAlong
	if el.Project != nil || el.Flip != nil {
		// projected and mirrored texts are mapped as a whole by default
		def = textsOutline
	}
	tm := textsOf(el, def)
	if n.kind == lineKind {
		n.warpLine(geom.Identity(), apply)
		return nil
	}
	n.recordMap(apply)
	if n.kind == instKind {
		return n.warpContent(apply, tm)
	}
	return n.warpShape(apply, tm)
}

// translate moves the local geometry of an element (and the parts of a
// group or component instance) by a vector of its local coordinates.
func (n *node) translate(d geom.Vec) error {
	move := func(p geom.Vec) geom.Vec { return p.Add(d) }
	switch n.kind {
	case shapeKind:
		return n.warpShape(move, textsMoved)
	case instKind:
		fx := n.frame()
		if err := warpScope(n.inner, fx, func(q geom.Vec) geom.Vec { return fx.Apply(fx.Invert(q).Add(d)) }, textsMoved); err != nil {
			return err
		}
		n.outline = mapPath(n.outline, move)
		n.lc = move(n.lc)
		n.verts = nil
	}
	return nil
}

// pullPoint returns the point a pull is applied at (local coordinates): an
// anchor of the element, else a point expression of its anchors and
// vectors (c + (20;10)), for groups and component instances also of the
// anchors of their parts (core.c, core.ne + (0;5)): any point, also inside
// the element.
func (n *node) pullPoint(at string) (geom.Vec, error) {
	if n.kind == lineKind {
		return n.lineAnchor(at)
	}
	p, err := n.localAnchor(at)
	if err == nil {
		return p, nil
	}
	if _, perr := spec.ParsePoint(at); perr != nil {
		return geom.Vec{}, err
	}
	return hotspot(at, geom.Vec{}, func(t spec.Term) (geom.Vec, error) {
		if len(t.Path) == 0 {
			name := t.Ref
			if name == "" {
				name = t.Anchor
			}
			if p, err := n.localAnchor(name); err == nil {
				return p, nil
			}
		}
		if n.kind == instKind && n.inner != nil {
			// a part of a group or instance (inner coordinates are the
			// local coordinates of the element)
			return n.inner.eval(&spec.Point{Terms: []spec.Term{{Sign: 1, Kind: t.Kind, Ref: t.Ref, Path: t.Path, Anchor: t.Anchor}}}, nil)
		}
		return geom.Vec{}, fmt.Errorf("%s: unknown anchor %q", n, t.Ref)
	})
}

// deformFlat returns the points of the drawing of an element for the box
// of a deformation: the outline, for lines the path and the heads.
func (n *node) deformFlat() []geom.Vec {
	if n.kind != lineKind {
		return n.drawn().Flat
	}
	var res []geom.Vec
	var add func(l *node)
	add = func(l *node) {
		if l.path != nil {
			res = append(res, l.path.Flat...)
		}
		res = append(res, l.track...)
		for _, h := range l.heads {
			for _, p := range h.polys {
				res = append(res, p.pts...)
			}
		}
		for _, a := range l.arms {
			add(a)
		}
	}
	add(n)
	return res
}

// imageWarp is the geometry of an image before deformations: images are
// drawn with the affine map fitting the deformation best (SVG cannot
// bend raster images), the samples follow the deformations.
type imageWarp struct {
	outline, shape *geom.Path
	lc             geom.Vec
	verts          []geom.Vec
	src, dst       []geom.Vec
	m              geom.Affine
}

// warpImage maps an image with the affine map fitting f best.
func (n *node) warpImage(f func(geom.Vec) geom.Vec) error {
	iw := n.imgWarp
	if iw == nil {
		iw = &imageWarp{outline: n.outline, shape: n.shape, lc: n.lc, verts: append([]geom.Vec(nil), n.verts...)}
		b := pathBox(n.drawn().Flat)
		for i := 0; i <= 4; i++ {
			for j := 0; j <= 4; j++ {
				p := geom.Vec{X: b.Min.X + b.Width()*float64(i)/4, Y: b.Min.Y + b.Height()*float64(j)/4}
				iw.src = append(iw.src, p)
				iw.dst = append(iw.dst, p)
			}
		}
		n.imgWarp = iw
	}
	for i, p := range iw.dst {
		iw.dst[i] = f(p)
	}
	m, ok := geom.FitAffine(iw.src, iw.dst)
	if !ok {
		return fmt.Errorf("%s: the deformation of the image is degenerate", n)
	}
	iw.m = m
	n.outline = mapPath(iw.outline, m.Apply)
	n.shape = mapPath(iw.shape, m.Apply)
	n.lc = m.Apply(iw.lc)
	if n.verts != nil {
		n.verts = make([]geom.Vec, len(iw.verts))
		for i, v := range iw.verts {
			n.verts[i] = m.Apply(v)
		}
	}
	ob := pathBox(n.outline.Flat)
	n.w, n.h = ob.Width(), ob.Height()
	return nil
}

// rotatedBox returns the size of the box around a box of the size w x h
// rotated by an angle (degrees).
func rotatedBox(w, h, deg float64) (float64, float64) {
	a := deg * math.Pi / 180
	c, s := math.Abs(math.Cos(a)), math.Abs(math.Sin(a))
	return c*w + s*h, s*w + c*h
}

// mapNode returns the value of a key of a mapping node.
func mapNode(m *yaml.Node, key string) *yaml.Node {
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

// flipPaints mirrors the gradients of a node and its parts at an axis (an
// angle): those of the fill, the stroke, the text, the fade and the blur
// (except the omitted ones), their angles and the centers and focuses given
// by fractions (anchors follow the mirrored outline anyway). The element is
// copied: it may be shared.
func (n *node) flipPaints(axis float64, omit map[string]bool) {
	if n.inner != nil {
		for _, c := range n.inner.nodes {
			if c.state == deferred || c.kind != lineKind && c.el.Warpable != nil && !*c.el.Warpable {
				continue
			}
			c.flipPaints(axis, omit)
		}
	}
	el := *n.el
	changed := false
	follows := func(what string) bool { return !omit[what] }
	if el.Fill != nil && el.Fill.Gradient != nil && follows("fill") {
		f := *el.Fill
		f.Gradient = flipGradient(f.Gradient, axis)
		el.Fill, changed = &f, true
	}
	if el.Stroke != nil && el.Stroke.Gradient != nil && follows("stroke") {
		st := *el.Stroke
		st.Gradient = flipGradient(st.Gradient, axis)
		el.Stroke, changed = &st, true
	}
	if el.Text != nil && el.Text.Gradient != nil && textsOf(n.el, textsOutline) != textsKept {
		// drawn as a text with the mirroring: its gradient is mirrored by
		// it, drawn as outlines: the gradient of the box is mirrored here
		orig := el.Text.Gradient
		n.textGradSet = true
		if follows("text") {
			n.textGrad = orig
			t := *el.Text
			t.Gradient = flipGradient(orig, axis)
			el.Text, changed = &t, true
		} else {
			n.textGrad = flipGradient(orig, axis)
		}
	}
	if f := el.Fade; f != nil && follows("fade") {
		m := *f
		a := 0.0
		if f.Angle != nil {
			a = f.Angle.Degrees()
		}
		ang := spec.Angle{Value: 2*axis - a}
		m.Angle = &ang
		m.Center, m.Focus = flipPoint(f.Center, axis), flipPoint(f.Focus, axis)
		if f.Type == "conic" {
			m.Stops = reverseStops(f.Stops, func(s *spec.FadeStop) **float64 { return &s.Offset })
		}
		el.Fade, changed = &m, true
	}
	if b := el.Blur; b.IsGradient() && follows("blur") {
		m := *b
		a := 0.0
		if b.Angle != nil {
			a = b.Angle.Degrees()
		}
		ang := spec.Angle{Value: 2*axis - a}
		m.Angle = &ang
		m.Center, m.Focus = flipPoint(b.Center, axis), flipPoint(b.Focus, axis)
		if b.Type == "conic" {
			m.Stops = reverseStops(b.Stops, func(s *spec.BlurStop) **float64 { return &s.Offset })
		}
		el.Blur, changed = &m, true
	}
	if changed {
		n.el = &el
	}
}

// flipGradient returns a gradient mirrored at an axis through the center of
// its box. A conic gradient runs the other way round: its stops are
// reversed.
func flipGradient(g *spec.Gradient, axis float64) *spec.Gradient {
	m := *g
	mirror := func(deg float64) float64 { return 2*axis - deg }
	m.Angle = spec.Angle{Value: mirror(g.Angle.Degrees())}
	m.Center, m.Focus = flipPoint(g.Center, axis), flipPoint(g.Focus, axis)
	stops := make([]spec.Stop, len(g.Stops))
	copy(stops, g.Stops)
	for i := range stops {
		if stops[i].Angle != nil {
			v := spec.Angle{Value: mirror(stops[i].Angle.Degrees())}
			stops[i].Angle = &v
		}
	}
	if typ, _ := gradientType(g); typ == "conic" {
		for i, j := 0, len(stops)-1; i < j; i, j = i+1, j-1 {
			stops[i], stops[j] = stops[j], stops[i]
		}
		for i := range stops {
			if o := stops[i].Offset; o != nil {
				v := 1 - *o
				stops[i].Offset = &v
			}
		}
	}
	m.Stops = stops
	return &m
}

// flipPoint mirrors a point of a gradient given by fractions at an axis
// through the center of the box (anchors follow the mirrored outline).
func flipPoint(p *spec.GradientPoint, axis float64) *spec.GradientPoint {
	if p == nil || p.Frac == nil {
		return p
	}
	a := axis * math.Pi / 180
	u := geom.Vec{X: math.Cos(a), Y: math.Sin(a)}
	d := geom.Vec{X: p.Frac.X - 0.5, Y: p.Frac.Y - 0.5}
	r := u.Mul(2 * d.Dot(u)).Sub(d)
	return &spec.GradientPoint{Frac: &spec.Vec2{X: 0.5 + r.X, Y: 0.5 + r.Y}}
}

// reverseStops reverses the stops of a mirrored conic gradient: it runs
// the other way round (offsets o become 1-o).
func reverseStops[S any](stops []S, offset func(*S) **float64) []S {
	r := make([]S, len(stops))
	for i, s := range stops {
		r[len(stops)-1-i] = s
	}
	for i := range r {
		if o := offset(&r[i]); *o != nil {
			v := 1 - **o
			*o = &v
		}
	}
	return r
}

// textGradient returns the gradient of the text of a node in the
// coordinates of the text (drawn with the map of a mirroring).
func (n *node) textGradient() *spec.Gradient {
	if n.textGradSet {
		return n.textGrad
	}
	if n.el.Text != nil {
		return n.el.Text.Gradient
	}
	return nil
}
