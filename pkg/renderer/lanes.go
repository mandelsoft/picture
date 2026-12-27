package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// addLanes adds the lanes of a line as lines of the scope. The line itself
// keeps its labels and anchors, but is not drawn.
func (s *scope) addLanes(host *node) error {
	el := host.el
	if len(el.Lanes) == 0 {
		if el.LaneGap != nil {
			return host.fail(fmt.Errorf("%s: laneGap is only possible with lanes", host))
		}
		if el.Reverse != nil {
			return host.fail(fmt.Errorf("%s: reverse is only possible for lanes", host))
		}
		return nil
	}
	if t := strings.ToLower(spec.InferType(el)); t != "line" && t != "arrow" && t != "connector" {
		return host.fail(fmt.Errorf("%s: lanes are only possible for lines", host))
	}
	if el.Closed != nil && *el.Closed {
		return host.fail(fmt.Errorf("%s: lanes are not possible for closed lines", host))
	}
	// the base of the lanes: the line without its texts and lanes
	base := *el
	base.Name, base.Text, base.Labels, base.Caption = "", nil, nil, nil
	base.Lanes, base.LaneGap, base.Style = nil, nil, nil
	// the default distance grows with the width of the lines
	// relative: of the width of the line
	sw := strokeWidth(el.Stroke, true)
	gap := spec.LengthOf(el.LaneGap, math.Max(6, 4*sw), sw)
	var pos []float64
	p := 0.0
	for i, l := range el.Lanes {
		if l == nil {
			return host.fail(fmt.Errorf("%s: lanes[%d] is empty", host, i+1))
		}
		le, st, err := s.l.doc.Expand(l, host.styles)
		if err != nil {
			return host.fail(fmt.Errorf("%s: lanes[%d]: %w", host, i+1, err))
		}
		if le.From != nil || le.To != nil || le.Via != nil || le.Route != "" || le.Name != "" || len(le.Lanes) > 0 || le.At != nil {
			return host.fail(fmt.Errorf("%s: lanes[%d]: name, from, to, via, route, at and lanes are given by the line", host, i+1))
		}
		if t := strings.ToLower(le.Type); t != "" && t != "line" && t != "arrow" && t != "connector" {
			return host.fail(fmt.Errorf("%s: lanes[%d]: a lane is a line", host, i+1))
		}
		if i > 0 {
			p += spec.LengthOf(le.LaneGap, gap, sw)
		}
		pos = append(pos, p)
		// a deep copy of the line, overridden by the lane
		c := spec.Element{}
		spec.Merge(&c, &base)
		spec.Merge(&c, le)
		if c.Type == "" {
			c.Type = "line"
		}
		c.LaneGap, c.Reverse = nil, nil
		n := &node{idx: len(s.nodes), scope: s, el: &c, styles: st, laneHost: host, laneRev: le.Reverse != nil && *le.Reverse}
		host.lanes = append(host.lanes, n)
		s.nodes = append(s.nodes, n)
	}
	// centered on the line, the first lane at the left
	for i, n := range host.lanes {
		off := p/2 - pos[i]
		n.laneOff = off
	}
	// the line itself is not drawn
	h := *el
	zero := spec.Absolute(0)
	h.Stroke = &spec.Stroke{Width: &zero}
	h.Arrow = &spec.Arrows{Start: &spec.Head{Type: "none"}, End: &spec.Head{Type: "none"}}
	h.Fill = nil
	host.el = &h
	return nil
}

// lanePoints returns the points of a lane of the line: the points of the
// line shifted to the left by the offset of the lane, with the ends clipped
// at the outlines of the elements of the line ends separately.
func (h *node) lanePoints(n *node) ([]geom.Vec, string, bool, geom.Vec, geom.Vec) {
	pts := screenLeft(h.pts, n.laneOff)
	cnt := len(pts)
	if cnt >= 2 {
		if c := h.laneEnds[0]; c.clip != nil {
			pts[0] = clipLane(c, pts[0], pts[1])
		}
		if c := h.laneEnds[1]; c.clip != nil {
			pts[cnt-1] = clipLane(c, pts[cnt-1], pts[cnt-2])
		}
	}
	d0, dn := h.laneDirs[0], h.laneDirs[1]
	if n.laneRev {
		pts = reversed(pts)
		d0, dn = dn, d0
	}
	return pts, h.laneRoute, h.laneClosed, d0, dn
}

// screenLeft shifts a polyline by d to the left of its direction (on the
// screen).
func screenLeft(pts []geom.Vec, d float64) []geom.Vec {
	res := offsetPolyline(append([]geom.Vec(nil), pts...), false, -d)
	return append([]geom.Vec(nil), res...)
}

// clipLane moves the end point p of a lane (shifted from the clipped end of
// the line) along the lane (toward q) to the outline of the element of the
// end: the point where the lane leaves the outline. If the lane passes
// beside the element, p is kept.
func clipLane(e endpoint, p, q geom.Vec) geom.Vec {
	u := q.Sub(p)
	l := u.Len()
	if l < 1e-9 {
		return p
	}
	u = u.Mul(1 / l)
	c := e.p
	inside := func(x geom.Vec) bool {
		b := e.clip(x)
		return x.Dist(c) < b.Dist(c)-1e-9
	}
	// the point of the lane nearest to the center of the element
	t0 := c.Sub(p).X*u.X + c.Sub(p).Y*u.Y
	if !inside(p.Add(u.Mul(t0))) {
		return p
	}
	// bisection between the inside point and the outside end of the lane
	lo, hi := t0, math.Max(t0, 0)+l
	if inside(p.Add(u.Mul(hi))) {
		return p
	}
	for i := 0; i < 50; i++ {
		m := (lo + hi) / 2
		if inside(p.Add(u.Mul(m))) {
			lo = m
		} else {
			hi = m
		}
	}
	return p.Add(u.Mul(hi))
}
