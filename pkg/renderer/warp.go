package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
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
	if el.Warp == nil && len(el.Pull) == 0 && el.Skew == nil {
		if el.AnchorBase != "" {
			return fmt.Errorf("%s: anchorBase is only possible for warped or distorted elements", n)
		}
		return nil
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
	case n.kind == lineKind || n.kind == pointKind || n.outline == nil:
		return fmt.Errorf("%s: warp is only possible for shapes, groups and component instances", n)
	case n.image != nil:
		return fmt.Errorf("%s: warp is not possible for images", n)
	case n.typ == "text" || n.typ == "curvedtext":
		return fmt.Errorf("%s: warp is not possible for a %s (use curvedtext)", n, n.typ)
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
	box := pathBox(n.drawn().Flat)
	if box.Width() < 1e-9 {
		return fmt.Errorf("%s: warp: the element has no width", n)
	}
	m, err := newWarp(curve, box, wp.Side, spec.LengthOf(wp.Gap, 0, box.Height()))
	if err != nil {
		return fmt.Errorf("%s: warp: %w", n, err)
	}
	m.mirror = wp.Mirror
	warpTexts := n.el.WarpTexts == nil || *n.el.WarpTexts
	n.warpPath = m.base
	n.recordMap(m.apply)
	if n.kind == instKind {
		return n.warpContent(m.apply, warpTexts)
	}
	if warpTexts && hasText(n.el.Text) {
		t := n.el.Text
		if err := n.checkFollow(t); err != nil {
			return fmt.Errorf("%s: warp: the text is warped (warpTexts: false keeps it): %w", n, err)
		}
		if t.Position != "" {
			return fmt.Errorf("%s: warp: the warped text is centered (position is possible with warpTexts: false)", n)
		}
	}
	if err := n.warpShape(m.apply, warpTexts); err != nil {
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
	return n.warpShape(shift, false)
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
	o := n.orig
	if o == nil {
		return
	}
	if prev := o.deform; prev != nil {
		o.deform = func(p geom.Vec) geom.Vec { return f(prev(p)) }
	} else {
		o.deform = f
	}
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
func (n *node) warpShape(f func(geom.Vec) geom.Vec, warpText bool) error {
	if n.image != nil {
		return nil
	}
	if warpText && hasText(n.el.Text) && n.curvedBlock == nil {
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
			n.curved[i].p = f(n.curved[i].p)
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

// warpContent warps the parts of a group or component instance (inner
// coordinates); the outline of the element is the warped box of its
// content.
func (n *node) warpContent(f func(geom.Vec) geom.Vec, warpTexts bool) error {
	// drawn as a whole (with the path)
	n.open = false
	if err := warpScope(n.inner, geom.Identity(), f, warpTexts); err != nil {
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
func warpScope(s *scope, x geom.Xform, f func(geom.Vec) geom.Vec, warpTexts bool) error {
	for _, c := range s.nodes {
		if c.state == deferred {
			continue // lines to elements outside of the component
		}
		if c.kind != lineKind && c.el.Warpable != nil && !*c.el.Warpable {
			// not warpable: moved with its center, its form is kept
			fx := x.Compose(c.frame())
			d := fx.Invert(f(fx.Apply(c.lc))).Sub(c.lc)
			if err := c.translate(d); err != nil {
				return err
			}
			continue
		}
		switch c.kind {
		case lineKind:
			c.warpLine(x, f)
		case shapeKind:
			fx := x.Compose(c.frame())
			if err := c.warpShape(func(p geom.Vec) geom.Vec { return fx.Invert(f(fx.Apply(p))) }, warpTexts); err != nil {
				return err
			}
		case instKind:
			fx := x.Compose(c.frame())
			if err := warpScope(c.inner, fx, f, warpTexts); err != nil {
				return err
			}
			local := func(p geom.Vec) geom.Vec { return fx.Invert(f(fx.Apply(p))) }
			c.outline = mapPath(c.outline, local)
			c.lc = local(c.lc)
			c.verts = nil
			ob := pathBox(c.outline.Flat)
			c.w, c.h = ob.Width(), ob.Height()
		}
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
	if len(el.Pull) == 0 && el.Skew == nil {
		return nil
	}
	switch {
	case n.kind == lineKind || n.kind == pointKind || n.outline == nil:
		return fmt.Errorf("%s: pull and skew are only possible for shapes, groups and component instances", n)
	case n.image != nil:
		return fmt.Errorf("%s: pull and skew are not possible for images", n)
	case n.typ == "text" || n.typ == "curvedtext":
		return fmt.Errorf("%s: pull and skew are not possible for a %s", n, n.typ)
	}
	var maps []func(geom.Vec) geom.Vec
	apply := func(p geom.Vec) geom.Vec {
		for _, g := range maps {
			p = g(p)
		}
		return p
	}
	if sk := el.Skew; sk != nil {
		if math.Abs(sk.X) >= 80 || math.Abs(sk.Y) >= 80 {
			return fmt.Errorf("%s: skew: the angles must be less than 80 degrees", n)
		}
		tx, ty := math.Tan(sk.X*math.Pi/180), math.Tan(sk.Y*math.Pi/180)
		c := n.lc
		maps = append(maps, func(p geom.Vec) geom.Vec {
			// y points down: the top moves right, the right side up
			d := p.Sub(c)
			return c.Add(geom.Vec{X: d.X - d.Y*tx, Y: d.Y - d.X*ty})
		})
	}
	flat := n.drawn().Flat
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
	warpTexts := el.WarpTexts == nil || *el.WarpTexts
	n.recordMap(apply)
	if n.kind == instKind {
		return n.warpContent(apply, warpTexts)
	}
	return n.warpShape(apply, warpTexts)
}

// translate moves the local geometry of an element (and the parts of a
// group or component instance) by a vector of its local coordinates.
func (n *node) translate(d geom.Vec) error {
	move := func(p geom.Vec) geom.Vec { return p.Add(d) }
	switch n.kind {
	case shapeKind:
		return n.warpShape(move, false)
	case instKind:
		fx := n.frame()
		if err := warpScope(n.inner, fx, func(q geom.Vec) geom.Vec { return fx.Apply(fx.Invert(q).Add(d)) }, false); err != nil {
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
