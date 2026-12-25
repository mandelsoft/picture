package geom

import "math"

// Spline returns a smooth curve through the points (a Catmull-Rom spline
// drawn as cubic Bézier curves). A closed spline returns to the first
// point. The directions start and end (unit vectors, zero for none) set
// the tangents at the ends of an open spline: the curve leaves the first
// point in direction start and enters the last point against direction
// end (end points out of the last point, like the direction of an anchor).
func Spline(pts []Vec, closed bool, start, end Vec) *Path {
	p := &Path{}
	n := len(pts)
	if n == 0 {
		return p
	}
	p.MoveTo(pts[0])
	if n == 1 {
		return p
	}
	for i, c := range SplineControls(pts, closed, start, end) {
		j := (i + 1) % n
		p.CubicTo(c[0], c[1], pts[j])
	}
	if closed {
		p.Close()
	}
	return p
}

// SplineControls returns the control points of the cubic Bézier segments
// of a spline (see Spline): one pair per segment.
func SplineControls(pts []Vec, closed bool, start, end Vec) [][2]Vec {
	n := len(pts)
	if n < 2 {
		return nil
	}
	tangent := func(i int) Vec {
		switch {
		case closed:
			return pts[(i+1)%n].Sub(pts[(i+n-1)%n]).Mul(0.5)
		case i == 0:
			d := pts[1].Dist(pts[0])
			if !start.IsZero() {
				return start.Norm().Mul(d * 1.5)
			}
			if n == 2 && !end.IsZero() {
				// the other end is directed: bend towards it
				return pts[1].Sub(pts[0]).Mul(2).Add(end.Norm().Mul(d * 1.5)).Mul(0.5)
			}
			return pts[1].Sub(pts[0])
		case i == n-1:
			d := pts[n-1].Dist(pts[n-2])
			if !end.IsZero() {
				return end.Norm().Mul(-d * 1.5)
			}
			if n == 2 && !start.IsZero() {
				return pts[1].Sub(pts[0]).Mul(2).Sub(start.Norm().Mul(d * 1.5)).Mul(0.5)
			}
			return pts[n-1].Sub(pts[n-2])
		default:
			return pts[i+1].Sub(pts[i-1]).Mul(0.5)
		}
	}
	segs := n - 1
	if closed {
		segs = n
	}
	res := make([][2]Vec, segs)
	for i := 0; i < segs; i++ {
		j := (i + 1) % n
		res[i] = [2]Vec{pts[i].Add(tangent(i).Mul(1.0 / 3)), pts[j].Sub(tangent(j).Mul(1.0 / 3))}
	}
	return res
}

// QuadTo draws a quadratic Bézier curve from the current point.
func (p *Path) QuadTo(c, to Vec) {
	p0 := p.cur
	p.CubicTo(p0.Add(c.Sub(p0).Mul(2.0/3)), to.Add(c.Sub(to).Mul(2.0/3)), to)
}

// Current returns the current point of the path.
func (p *Path) Current() Vec { return p.cur }

// Join returns the paths as one path with several sub paths.
func Join(paths ...*Path) *Path {
	res := &Path{}
	for _, p := range paths {
		if p == nil || p.d.Len() == 0 {
			continue
		}
		if res.d.Len() > 0 {
			res.d.WriteByte(' ')
		}
		res.d.WriteString(p.d.String())
		res.Flat = append(res.Flat, p.Flat...)
		res.cur = p.cur
		res.Closed = res.Closed || p.Closed
	}
	return res
}

// EllipseArc draws an arc of the axis aligned ellipse with center c and
// radii rx, ry from the current point (the point of the ellipse in
// direction from) to the point in direction to (degrees as for Dir: from
// the center, counterclockwise on the screen for increasing angles).
func (p *Path) EllipseArc(c Vec, rx, ry, from, to float64) {
	at := func(a float64) Vec {
		d := Dir(a)
		r := 1 / math.Sqrt(d.X*d.X/(rx*rx)+d.Y*d.Y/(ry*ry))
		return c.Add(d.Mul(r))
	}
	end := at(to)
	large, sweep := 0.0, 0.0
	if math.Abs(to-from) > 180 {
		large = 1
	}
	if to < from {
		sweep = 1
	}
	p.cmd("A", rx, ry, 0, large, sweep, end.X, end.Y)
	steps := int(math.Ceil(math.Abs(to-from) / 3))
	for i := 1; i <= steps; i++ {
		p.Flat = append(p.Flat, at(from+(to-from)*float64(i)/float64(steps)))
	}
	p.cur = end
}
