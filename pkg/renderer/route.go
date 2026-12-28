package renderer

import (
	"fmt"
	"math"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// routeStub is the length of the first and last segment of a manhattan
// route leaving or entering an element in the direction of its anchor.
const routeStub = 12.0

// endDir returns the direction of a line end at an element: the direction
// of its compass anchor, else the direction from the center of the element
// to the end point (zero for free points).
func (s *scope) endDir(e *spec.Point, n *node, p geom.Vec) geom.Vec {
	if e == nil || e.Outer > 0 || len(e.Terms) == 0 || e.Terms[0].Kind != spec.TermRef {
		return geom.Vec{}
	}
	m, acc, anchor, err := s.target(e.Terms[0], n)
	if err != nil || m == nil || (m.kind != shapeKind && m.kind != instKind) {
		return geom.Vec{}
	}
	x := acc.Compose(m.frame())
	if d, ok := compass[anchor]; ok && !d.IsZero() {
		v := x.Apply(geom.Vec{X: d.X * m.w / 2, Y: d.Y * m.h / 2}).Sub(x.Apply(geom.Vec{}))
		if !v.IsZero() {
			return v.Norm()
		}
	}
	d := p.Sub(x.Apply(m.lc))
	if d.Len() < 1e-6 {
		return geom.Vec{}
	}
	return d.Norm()
}

// axis snaps a direction to the dominant axis.
func axis(d geom.Vec) geom.Vec {
	switch {
	case d.IsZero():
		return d
	case math.Abs(d.X) >= math.Abs(d.Y):
		return geom.Vec{X: math.Copysign(1, d.X)}
	default:
		return geom.Vec{Y: math.Copysign(1, d.Y)}
	}
}

// manhattan routes a line through its points with horizontal and vertical
// segments. start and end are the directions of the line ends (zero for
// free ends): the line leaves the first point in direction start and
// enters the last point against direction end.
func manhattan(pts []geom.Vec, start, end geom.Vec, closed bool, stub ...float64) []geom.Vec {
	st := routeStub
	if len(stub) > 0 && stub[0] > st {
		st = stub[0]
	}
	if closed {
		pts = append(append([]geom.Vec(nil), pts...), pts[0])
		start, end = geom.Vec{}, geom.Vec{}
	}
	start, end = axis(start), axis(end)
	res := []geom.Vec{pts[0]}
	prev := start
	for i := 0; i+1 < len(pts); i++ {
		p, q := pts[i], pts[i+1]
		var qd geom.Vec
		if i+2 == len(pts) {
			qd = end
		}
		// stubs only at the ends of the line, at via points the direction
		// only rates the routes
		ps := st
		if i > 0 {
			ps = 0
		}
		seg := routeSegment(p, q, prev, qd, ps, st)
		res = append(res, seg[1:]...)
		if len(seg) >= 2 {
			prev = axis(seg[len(seg)-1].Sub(seg[len(seg)-2]))
		}
	}
	res = simplifyRoute(res)
	if closed && len(res) > 1 && res[len(res)-1].Dist(res[0]) < 1e-9 {
		res = res[:len(res)-1]
	}
	return res
}

// routeSegment routes from p (arriving or leaving in direction pd, zero
// for none) to q (entered against direction qd, zero for none): the best
// of the routes with up to three segments between the stubs (pstub and
// qstub: their lengths at p and q).
func routeSegment(p, q, pd, qd geom.Vec, pstub, qstub float64) []geom.Vec {
	// stubs facing each other are shortened if they would cross
	if !pd.IsZero() && !qd.IsZero() && pd.Dot(qd) < -0.5 {
		if d := q.Sub(p).Dot(pd); d > 0 && d < pstub+qstub {
			k := d / (pstub + qstub)
			pstub, qstub = pstub*k, qstub*k
		}
	}
	p1, q1 := p, q
	if !pd.IsZero() {
		p1 = p.Add(pd.Mul(pstub))
	}
	if !qd.IsZero() {
		q1 = q.Add(qd.Mul(qstub))
	}
	mx, my := (p1.X+q1.X)/2, (p1.Y+q1.Y)/2
	cands := [][]geom.Vec{
		{{X: q1.X, Y: p1.Y}},
		{{X: p1.X, Y: q1.Y}},
		{{X: mx, Y: p1.Y}, {X: mx, Y: q1.Y}},
		{{X: p1.X, Y: my}, {X: q1.X, Y: my}},
	}
	if math.Abs(p1.X-q1.X) < 1e-9 || math.Abs(p1.Y-q1.Y) < 1e-9 {
		cands = append(cands, nil)
	}
	var best []geom.Vec
	bestScore := math.Inf(1)
	for _, c := range cands {
		route := []geom.Vec{p, p1}
		route = append(route, c...)
		route = append(route, q1, q)
		route = simplifyRoute(route)
		if sc := routeScore(route, pd, qd); sc < bestScore {
			best, bestScore = route, sc
		}
	}
	return best
}

// routeScore rates a route: its length, with penalties for reversals and
// bends, and for leaving or entering against the directions.
func routeScore(r []geom.Vec, pd, qd geom.Vec) float64 {
	score := 0.0
	prev := pd
	for i := 0; i+1 < len(r); i++ {
		d := r[i+1].Sub(r[i])
		score += d.Len()
		a := axis(d)
		if !prev.IsZero() {
			switch {
			case a.Dot(prev) < -0.5:
				score += 1e4 // reversal
			case a.Dot(prev) < 0.5:
				score += 1 // bend
			}
		}
		if !a.IsZero() && math.Abs(d.X) > 1e-9 && math.Abs(d.Y) > 1e-9 {
			score += 1e6 // not orthogonal
		}
		prev = a
	}
	if !qd.IsZero() && len(r) >= 2 && axis(r[len(r)-1].Sub(r[len(r)-2])).Dot(qd) > -0.5 {
		score += 1e4 // not entering against the direction of the anchor
	}
	return score
}

// simplifyRoute removes duplicate and collinear points.
func simplifyRoute(r []geom.Vec) []geom.Vec {
	var res []geom.Vec
	for _, p := range r {
		if len(res) > 0 && res[len(res)-1].Dist(p) < 1e-9 {
			continue
		}
		if len(res) >= 2 {
			a, b := res[len(res)-2], res[len(res)-1]
			if math.Abs(b.Sub(a).Cross(p.Sub(b))) < 1e-9 && b.Sub(a).Dot(p.Sub(b)) > 0 {
				res[len(res)-1] = p
				continue
			}
		}
		res = append(res, p)
	}
	return res
}

// bendRoute moves the cross bar of a manhattan route over two corners (z
// and u forms): the first segment gets the length given by bend (a number
// or a percentage of the distance of the ends along the first segment).
// Other routes are kept.
func bendRoute(pts []geom.Vec, bend spec.Length) ([]geom.Vec, error) {
	if len(pts) != 4 {
		return pts, nil
	}
	u := axis(pts[1].Sub(pts[0]))
	if u.IsZero() || axis(pts[3].Sub(pts[2])).IsZero() || !axis(pts[2].Sub(pts[1])).IsZero() && math.Abs(axis(pts[2].Sub(pts[1])).Dot(u)) > 0.5 {
		return pts, nil
	}
	l := bend.Apply(pts[3].Sub(pts[0]).Dot(u))
	if l < 0 {
		return nil, fmt.Errorf("bend: the first segment would turn back (%g)", l)
	}
	res := append([]geom.Vec(nil), pts...)
	c := pts[0].Dot(u) + l
	for _, i := range []int{1, 2} {
		res[i] = res[i].Add(u.Mul(c - res[i].Dot(u)))
	}
	return res, nil
}

// maxCornerSize returns the largest absolute corner size of a corner
// specification (relative sizes are ignored).
func maxCornerSize(c spec.Corners) float64 {
	m := 0.0
	for _, s := range c {
		for _, l := range []spec.Length{s.Size.Before, s.Size.After} {
			if !l.Relative {
				m = math.Max(m, l.Value)
			}
		}
	}
	return m
}

// flashRoute returns the route of a flash (lightning) line: each segment
// as a zigzag, forward beyond its middle on one side, back across the
// segment and to its end. The amplitude is given by bend (a number or a
// percentage of the length of the segment, default 15%).
// flashAlong returns a lightning bolt along a polyline: one zigzag with
// two corners (forward beyond the middle on one side, back across the
// line, to the end), following the bends of the line; amp is the
// amplitude (default 15% of the length).
func flashAlong(pts []geom.Vec, amp, width *spec.Length) ([]geom.Vec, error) {
	l := geom.PolylineLength(pts)
	if l < 1e-9 {
		return pts, nil
	}
	a := spec.Percent(9).Apply(l)
	if amp != nil {
		a = amp.Apply(l)
	}
	w := 0.05
	if width != nil {
		w = width.Apply(l) / l
		if w < 0 || w >= 1 {
			return nil, fmt.Errorf("width must be between 0 and the length of the line")
		}
	}
	// the point and the left normal (internal coordinates, y down) at the
	// fraction t of the length
	at := func(t float64) (geom.Vec, geom.Vec) {
		s := t * l
		for i := 1; i < len(pts); i++ {
			d := pts[i].Sub(pts[i-1])
			sl := d.Len()
			if sl < 1e-12 {
				continue
			}
			if s <= sl || i == len(pts)-1 {
				u := d.Mul(1 / sl)
				return pts[i-1].Add(u.Mul(math.Min(s, sl))), geom.Vec{X: u.Y, Y: -u.X}
			}
			s -= sl
		}
		return pts[len(pts)-1], geom.Vec{}
	}
	fwd, back := 0.5+w/2, 0.5-w/2
	var res []geom.Vec
	const steps = 24
	for i := 0; i <= steps; i++ {
		t := fwd * float64(i) / steps
		p, nv := at(t)
		res = append(res, p.Add(nv.Mul(a*t/fwd)))
	}
	for i := 0; i <= steps; i++ {
		t := back + (1-back)*float64(i)/steps
		p, nv := at(t)
		res = append(res, p.Sub(nv.Mul(a*(1-t)/(1-back))))
	}
	return res, nil
}

func flashRoute(pts []geom.Vec, bend *spec.Length) ([]geom.Vec, error) {
	amp := spec.Percent(15)
	if bend != nil {
		amp = *bend
	}
	res := []geom.Vec{pts[0]}
	for i := 1; i < len(pts); i++ {
		p, q := pts[i-1], pts[i]
		d := q.Sub(p)
		l := d.Len()
		if l < 1e-9 {
			continue
		}
		a := amp.Apply(l)
		nv := geom.Vec{X: -d.Y / l, Y: d.X / l}
		res = append(res, p.Add(d.Mul(0.58)).Add(nv.Mul(a)), p.Add(d.Mul(0.42)).Sub(nv.Mul(a)), q)
	}
	return res, nil
}
