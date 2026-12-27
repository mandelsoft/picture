package renderer

import (
	"fmt"
	"math"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// placeBetween positions a shape with from and to as a connector: it is
// stretched along the line between its spots (default w and e) and turned
// so that the spots lie on from and to; thickness gives the extent across
// the line. With the clip anchor (a.*) the shape ends at the outline of the
// element without overlapping it; gap moves the ends (negative: into the
// elements).
func (s *scope) placeBetween(n *node) error {
	el := n.el
	switch {
	case el.From == nil || el.To == nil:
		return fmt.Errorf("%s: a shape between two points needs from and to", n)
	case el.At != nil || len(el.Around) > 0 || el.Anchor != "":
		return fmt.Errorf("%s: at, around and anchor are not possible with from and to (the shape is placed between them)", n)
	case el.Rotate != nil:
		return fmt.Errorf("%s: rotate is not possible with from and to (the shape is turned towards to)", n)
	case len(el.Via) > 0 || el.Junction != nil:
		return fmt.Errorf("%s: via and junction are only possible for lines", n)
	}
	spots := []string{"w", "e"}
	if el.Spots != nil {
		if len(el.Spots) != 2 {
			return n.fieldError("spots", fmt.Errorf("%s: spots: two anchors expected (for from and to)", n))
		}
		spots = el.Spots
	}
	var from, to endpoint
	err := n.withField("from", func() (err error) {
		from, err = s.endpoint(el.From, n)
		return err
	})
	if err != nil {
		return err
	}
	err = n.withField("to", func() (err error) {
		to, err = s.endpoint(el.To, n)
		return err
	})
	if err != nil {
		return err
	}
	p, q := from.p, to.p
	if from.clip != nil {
		p = from.clip(to.p)
	}
	if to.clip != nil {
		q = to.clip(from.p)
	}
	if q.Sub(p).Len() < 1e-9 {
		return fmt.Errorf("%s: from and to are the same point", n)
	}
	b := &between{n: n, spots: spots}
	if err := b.init(); err != nil {
		return err
	}
	if err := b.fit(p, q); err != nil {
		return err
	}
	// clip mode: the ends move along the line until the shape does not
	// overlap the elements any more
	for range 2 {
		if len(from.outline) > 2 {
			if p, err = b.clear(p, q, from.outline, false); err != nil {
				return err
			}
		}
		if len(to.outline) > 2 {
			if q, err = b.clear(q, p, to.outline, true); err != nil {
				return err
			}
		}
	}
	if g := el.Gap; g != nil {
		// relative: of the distance of the points
		L := p.Dist(q)
		gs := spec.LengthOf(g.X, 0, L)
		ge := spec.LengthOf(g.Y, gs, L)
		p, q = shorten(p, q, gs), shorten(q, p, ge)
	}
	return b.fit(p, q)
}

// between fits a shape between two points.
type between struct {
	n          *node
	spots      []string
	horizontal bool
}

func (b *between) spot() (geom.Vec, geom.Vec, error) {
	n := b.n
	s, err := n.localAnchor(b.spots[0])
	if err != nil {
		return s, s, n.fieldError("spots", err)
	}
	e, err := n.localAnchor(b.spots[1])
	if err != nil {
		return s, e, n.fieldError("spots", err)
	}
	return s, e, nil
}

// init determines the direction of the stretching, the direction the
// spots are apart most (the other extent is the thickness or kept), and
// applies the thickness.
func (b *between) init() error {
	n := b.n
	s, e, err := b.spot()
	if err != nil {
		return err
	}
	v := e.Sub(s)
	if v.Len() < 1e-9 {
		return n.fieldError("spots", fmt.Errorf("%s: spots: the anchors %s and %s are the same point", n, b.spots[0], b.spots[1]))
	}
	b.horizontal = math.Abs(v.X) >= math.Abs(v.Y)
	if n.el.Thickness == nil {
		return nil
	}
	// relative: of the default, the extent of the shape
	t := n.el.Thickness.Apply(n.h * n.scale)
	if t <= 0 {
		return n.fieldError("thickness", fmt.Errorf("%s: thickness must be positive", n))
	}
	// the extent across the line, without the scale
	t /= n.scale
	w, h := n.w, t
	if !b.horizontal {
		w, h = t, n.h
	}
	return n.resize(w, h)
}

// fit stretches and turns the shape so that its spots lie on p and q. The
// size follows the distance iteratively, as the spots need not scale
// linearly (strokes, shapes keeping proportions).
func (b *between) fit(p, q geom.Vec) error {
	n := b.n
	d := q.Sub(p).Len()
	s, e, err := b.spot()
	if err != nil {
		return err
	}
	v := e.Sub(s)
	for range 12 {
		l := v.Len() * n.scale
		if math.Abs(l-d) < 1e-6*math.Max(1, d) {
			break
		}
		w, h := n.w, n.h
		if b.horizontal {
			w = math.Max(1e-6, w*d/l)
		} else {
			h = math.Max(1e-6, h*d/l)
		}
		if err := n.resize(w, h); err != nil {
			return err
		}
		if s, e, err = b.spot(); err != nil {
			return err
		}
		v = e.Sub(s)
	}
	n.rot = q.Sub(p).Angle() - v.Angle()
	n.center = p.Sub(s.Mul(n.scale).Rotate(n.rot))
	n.between, n.pts, n.track = true, []geom.Vec{p, q}, []geom.Vec{p, q}
	return nil
}

// clear moves the end p towards the other end q until the shape does not
// overlap the outline (bisection), and returns the new end. The shape is
// left fitted to the new end; end tells whether p is the end at to.
func (b *between) clear(p, q geom.Vec, outline []geom.Vec, end bool) (geom.Vec, error) {
	fitAt := func(t float64) error {
		r := p.Add(q.Sub(p).Mul(t))
		if end {
			return b.fit(q, r)
		}
		return b.fit(r, q)
	}
	if err := fitAt(0); err != nil {
		return p, err
	}
	if !b.overlaps(outline) {
		return p, nil
	}
	lo, hi := 0.0, 0.9
	if err := fitAt(hi); err != nil {
		return p, err
	}
	if b.overlaps(outline) {
		return p.Add(q.Sub(p).Mul(hi)), nil
	}
	for range 30 {
		mid := (lo + hi) / 2
		if err := fitAt(mid); err != nil {
			return p, err
		}
		if b.overlaps(outline) {
			lo = mid
		} else {
			hi = mid
		}
	}
	if err := fitAt(hi); err != nil {
		return p, err
	}
	return p.Add(q.Sub(p).Mul(hi)), nil
}

// overlaps reports whether the outline of the shape reaches into the given
// outline (more than a small tolerance; touching is fine).
func (b *between) overlaps(outline []geom.Vec) bool {
	n := b.n
	if n.outline == nil {
		return false
	}
	fr := n.frame()
	pts := n.outline.Flat
	shape := make([]geom.Vec, len(pts))
	for i, v := range pts {
		shape[i] = fr.Apply(v)
	}
	return polygonsOverlap(shape, outline)
}

// polygonsOverlap reports whether a closed shape reaches into a closed
// outline (more than a small tolerance; touching is fine).
func polygonsOverlap(shape, outline []geom.Vec) bool {
	const eps = 0.05
	// corners of the element in the shape
	for _, v := range outline {
		if geom.Inside(shape, v) && polyDist(shape, v) > eps {
			return true
		}
	}
	// points of the shape in the element
	for i := range shape {
		a, c := shape[i], shape[(i+1)%len(shape)]
		k := max(1, int(math.Ceil(a.Dist(c))))
		for j := 0; j < k; j++ {
			x := a.Add(c.Sub(a).Mul(float64(j) / float64(k)))
			if geom.Inside(outline, x) && polyDist(outline, x) > eps {
				return true
			}
		}
	}
	return false
}

// polyDist returns the distance of p from the border of a polygon.
func polyDist(pts []geom.Vec, p geom.Vec) float64 {
	best := math.Inf(1)
	for i := range pts {
		a, c := pts[i], pts[(i+1)%len(pts)]
		d := c.Sub(a)
		t := 0.0
		if l := d.Dot(d); l > 0 {
			t = math.Max(0, math.Min(1, p.Sub(a).Dot(d)/l))
		}
		best = math.Min(best, p.Dist(a.Add(d.Mul(t))))
	}
	return best
}

// outlineHit returns the farthest point where the ray from p in the
// direction u leaves the outline of the shape and the direction of the
// outline there.
func (n *node) outlineHit(p, u geom.Vec) (geom.Vec, geom.Vec, bool) {
	if n.outline == nil {
		return p, geom.Vec{}, false
	}
	fr := n.frame()
	pts := n.outline.Flat
	far := p.Add(u.Mul(1e6))
	best, hit, tan, ok := -1.0, p, geom.Vec{}, false
	for i := range pts {
		a, c := fr.Apply(pts[i]), fr.Apply(pts[(i+1)%len(pts)])
		if x, crossed := segmentCrossing(p, far, a, c); crossed {
			if l := x.Sub(p).Dot(u); l > best && c.Sub(a).Len() > 1e-9 {
				best, hit, tan, ok = l, x, c.Sub(a).Norm(), true
			}
		}
	}
	return hit, tan, ok
}

// outlineExtent returns how far the outline of the shape reaches from p in
// the direction u (0 if the ray misses it).
func (n *node) outlineExtent(p, u geom.Vec) float64 {
	hit, _, ok := n.outlineHit(p, u)
	if !ok {
		return 0
	}
	return hit.Sub(p).Dot(u)
}

// outlineLabel places a text of a shape between two points along its
// outline: at the point hit with the tangent tan, outside of the shape in
// the direction out (gap away), turned to stay readable.
func (n *node) outlineLabel(hit, tan, dir, out geom.Vec, gap float64, lp linePos, off geom.Vec) (geom.Xform, string, error) {
	if tan.Dot(dir) < 0 {
		tan = tan.Mul(-1)
	}
	flipped := tan.X < -1e-9 || (math.Abs(tan.X) <= 1e-9 && tan.Y > 0)
	if flipped {
		tan = tan.Mul(-1)
	}
	// the normal of the outline pointing outwards
	nrm := tan.Perp()
	if nrm.Dot(out) < 0 {
		nrm = nrm.Mul(-1)
	}
	up := geom.Vec{Y: -1}.Rotate(tan.Angle())
	v, d := "s", geom.Vec{Y: -gap}
	if nrm.Dot(up) < 0 {
		v, d = "n", geom.Vec{Y: gap}
	}
	h := lp.h
	if flipped != lp.flipped {
		h = map[string]string{"w": "e", "e": "w"}[h]
	}
	return geom.Xform{T: hit, Rot: tan.Angle(), S: 1}.Compose(geom.Xform{T: d.Add(off), S: 1}), v + h, nil
}
