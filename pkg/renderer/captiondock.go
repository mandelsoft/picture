package renderer

import (
	"math"

	"github.com/mandelsoft/picture/pkg/geom"
)

// dockShift moves the caption of the frame of a group of a graph along
// its side (n, s, e or w) away from the edges crossing the frame there:
// the shift with the fewest edges through the caption, preferring small
// shifts. p is the position of the caption, anchor the point of its text
// box put there, rot its rotation. ok is false for other elements, before
// the edges are routed, or if the caption does not collide with edges.
func (n *node) dockShift(b *textBlock, box geom.Rect, d, p geom.Vec, anchor string, rot float64) (geom.Vec, bool) {
	o := n.scope.owner
	if o == nil || o.arranged == nil || o.arranged.graph == nil || !o.arranged.graph.frames[n.name] {
		return geom.Vec{}, false
	}
	if n.rot != 0 || (n.scale != 0 && n.scale != 1) {
		return geom.Vec{}, false
	}
	var tracks [][]geom.Vec
	for _, m := range n.scope.nodes {
		if m.kind == lineKind && len(m.track) > 1 {
			tracks = append(tracks, m.track)
		}
	}
	if len(tracks) == 0 {
		return geom.Vec{}, false
	}
	tl, err := b.topLeft(anchor)
	if err != nil {
		return geom.Vec{}, false
	}
	rect := func(s geom.Vec) geom.Rect {
		var r geom.Rect
		for _, c := range []geom.Vec{tl, tl.Add(geom.Vec{X: b.bw}), tl.Add(geom.Vec{Y: b.bh}), tl.Add(geom.Vec{X: b.bw, Y: b.bh})} {
			r.Add(c.Rotate(rot).Add(p).Add(s))
		}
		return r.Expand(5)
	}
	hits := func(r geom.Rect) int {
		c := 0
		for _, tr := range tracks {
			for i := 0; i+1 < len(tr); i++ {
				if segmentHitsBox([2]geom.Vec{tr[i], tr[i+1]}, r) {
					c++
					break
				}
			}
		}
		return c
	}
	r0 := rect(geom.Vec{})
	if hits(r0) == 0 {
		return geom.Vec{}, false
	}
	// the room along the side: the caption stays within the frame
	tan := geom.Vec{X: math.Abs(d.Y), Y: math.Abs(d.X)}
	lo := (box.Min.X-r0.Min.X)*tan.X + (box.Min.Y-r0.Min.Y)*tan.Y
	hi := (box.Max.X-r0.Max.X)*tan.X + (box.Max.Y-r0.Max.Y)*tan.Y
	best, bestHits := geom.Vec{}, hits(r0)
	const steps = 24
	for k := 1; k <= steps; k++ {
		for _, sgn := range []float64{-1, 1} {
			v := sgn * float64(k) / steps * math.Max(-lo, hi)
			if v < lo || v > hi {
				continue
			}
			s := tan.Mul(v)
			if h := hits(rect(s)); h < bestHits {
				best, bestHits = s, h
			}
		}
		if bestHits == 0 {
			break
		}
	}
	return best, best != geom.Vec{}
}

// sideRotation returns the rotation of a caption with orient side: at the
// left side reading upwards, at the right side downwards.
func sideRotation(d geom.Vec) float64 {
	switch {
	case d.Y != 0:
		return 0
	case d.X < 0:
		return 90
	case d.X > 0:
		return -90
	}
	return 0
}

// readable normalizes a text angle to (-90, 90], texts are not upside
// down.
func readable(a float64) float64 {
	for a > 90 {
		a -= 180
	}
	for a <= -90 {
		a += 180
	}
	return a
}

// snapCompass returns the compass vector nearest to a direction.
func snapCompass(v geom.Vec) geom.Vec {
	v = v.Norm()
	c := func(x float64) float64 {
		switch {
		case x > 0.38:
			return 1
		case x < -0.38:
			return -1
		}
		return 0
	}
	return geom.Vec{X: c(v.X), Y: c(v.Y)}
}

// tangentPoint returns the point of the outline in the direction of the
// compass vector d (toward the point of the bounding box box) and the
// outward normal there (scope coordinates).
func (n *node) tangentPoint(box geom.Rect, d geom.Vec, draw bool) (geom.Vec, geom.Vec, bool) {
	if n.kind == lineKind || n.outline == nil || (draw && (n.upright || n.keepSize)) {
		return geom.Vec{}, geom.Vec{}, false
	}
	c := n.frame().Apply(n.centroid())
	v := edge(box, d).Sub(c)
	if v.IsZero() {
		return geom.Vec{}, geom.Vec{}, false
	}
	q := n.clipToward(c.Add(v))
	t := n.clipToward(c.Add(v.Rotate(1.5))).Sub(n.clipToward(c.Add(v.Rotate(-1.5))))
	if t.IsZero() {
		return geom.Vec{}, geom.Vec{}, false
	}
	nrm := geom.Vec{X: -t.Y, Y: t.X}.Norm()
	if nrm.X*(q.X-c.X)+nrm.Y*(q.Y-c.Y) < 0 {
		nrm = nrm.Mul(-1)
	}
	return q, nrm, true
}
