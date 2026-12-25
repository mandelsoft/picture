package renderer

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// selfLoop returns the points of a loop of a line from an element to
// itself: an arc of a circle around a point of the outline (in the
// direction of loop.at, default n), from the point where it leaves the
// outline to the point where it enters it again (counterclockwise).
func (n *node) selfLoop(e endpoint, defAt string) ([]geom.Vec, error) {
	at, size := "n", 0.0
	if defAt != "" {
		at = defAt
	}
	if l := n.el.Loop; l != nil {
		if l.At != "" {
			at = strings.ToLower(strings.TrimSpace(l.At))
		}
		size = f(l.Size, 0)
	}
	d, ok := compass[at]
	if !ok || d.IsZero() {
		return nil, fmt.Errorf("%s: loop: invalid position %q (use a compass direction)", n, at)
	}
	d = d.Norm()
	c := e.p
	b := e.clip(c.Add(d.Mul(1e4)))
	if size <= 0 {
		// the ends of the loop close to the position: the radius after
		// the extent of the side (half its length across d)
		perp := geom.Vec{X: -d.Y, Y: d.X}
		side := math.Min(e.clip(c.Add(perp.Mul(1e4))).Dist(c), e.clip(c.Sub(perp.Mul(1e4))).Dist(c))
		size = math.Min(25, math.Max(6, 0.45*side))
		if w := n.el.Block; w != nil {
			// room for the band and the head of a block arrow
			size = math.Max(size, 1.5**w+4)
		} else {
			// room for the heads: the circle is clearly larger than them
			sw := strokeWidth(n.el.Stroke, true)
			hs, he := heads(n)
			for _, h := range []*spec.Head{hs, he} {
				if h == nil {
					continue
				}
				L := 6 + 3*sw
				if h.Size != nil {
					L = *h.Size
				}
				size = math.Max(size, 1.6*L)
			}
		}
	}
	// the center outside of the outline: an arc of about 270 degrees with
	// the ends close to the position
	dist := 0.7 * size
	if l := n.el.Loop; l != nil && strings.TrimSpace(l.Center) != "" {
		c := strings.TrimSpace(l.Center)
		rel := strings.HasSuffix(c, "%")
		v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(c, "%")), 64)
		if err != nil {
			return nil, fmt.Errorf("%s: loop: center: a number or a percentage expected, found %q", n, l.Center)
		}
		if rel {
			v = v / 100 * size
		}
		if v <= -size || v >= size {
			return nil, fmt.Errorf("%s: loop: center: the distance of the center (%g) must be smaller than the radius (%g)", n, v, size)
		}
		dist = v
	}
	o := b.Add(d.Mul(dist))
	inside := func(x geom.Vec) bool {
		return x.Dist(c) < e.clip(x).Dist(c)-1e-9
	}
	point := func(t float64) geom.Vec {
		return o.Add(geom.Vec{X: math.Cos(t), Y: -math.Sin(t)}.Mul(size))
	}
	const steps = 180
	out := make([]bool, steps)
	all := true
	for i := range out {
		out[i] = !inside(point(2 * math.Pi * float64(i) / steps))
		all = all && out[i]
	}
	if all {
		return nil, fmt.Errorf("%s: loop: the circle does not meet the outline (use a larger size)", n)
	}
	// the longest cyclic run of points outside of the outline
	best, bestLen := -1, 0
	for i := 0; i < steps; i++ {
		if !out[i] || out[(i-1+steps)%steps] {
			continue
		}
		l := 0
		for out[(i+l)%steps] && l < steps {
			l++
		}
		if l > bestLen {
			best, bestLen = i, l
		}
	}
	if best < 0 {
		return nil, fmt.Errorf("%s: loop: the circle lies inside of the element (use a larger size)", n)
	}
	// the ends refined on the outline by bisection
	edge := func(tIn, tOut float64) float64 {
		for k := 0; k < 40; k++ {
			m := (tIn + tOut) / 2
			if inside(point(m)) {
				tIn = m
			} else {
				tOut = m
			}
		}
		return tOut
	}
	step := 2 * math.Pi / steps
	t0 := edge(float64(best-1)*step, float64(best)*step)
	t1 := edge(float64(best+bestLen)*step, float64(best+bestLen-1)*step)
	pts := []geom.Vec{point(t0)}
	for t := t0 + step; t < t1-step/2; t += step {
		pts = append(pts, point(t))
	}
	return append(pts, point(t1)), nil
}

// sameAnchor reports whether two points are the same compass anchor of an
// element (a.w, a.w): it returns the reference of the element and the
// anchor.
func sameAnchor(a, b *spec.Point) (string, string, bool) {
	if a == nil || b == nil || len(a.Terms) != 1 || len(b.Terms) != 1 || a.Outer != b.Outer || a.Outer != 0 {
		return "", "", false
	}
	ta, tb := a.Terms[0], b.Terms[0]
	if ta.Kind != spec.TermRef || tb.Kind != spec.TermRef || ta.Sign <= 0 || tb.Sign <= 0 || ta.Ref != tb.Ref || ta.Anchor != "" || tb.Anchor != "" {
		return "", "", false
	}
	if len(ta.Path) == 0 || len(ta.Path) != len(tb.Path) {
		return "", "", false
	}
	for i := range ta.Path {
		if ta.Path[i] != tb.Path[i] {
			return "", "", false
		}
	}
	at := strings.ToLower(ta.Path[len(ta.Path)-1])
	if d, ok := compass[at]; !ok || d.IsZero() {
		return "", "", false
	}
	return strings.Join(append([]string{ta.Ref}, ta.Path[:len(ta.Path)-1]...), "."), at, true
}
