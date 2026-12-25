// Package geom provides the basic 2D geometry used to lay out pictures.
//
// Coordinates are SVG user coordinates: the x axis points right and the
// y axis points down. Angles, however, follow the mathematical convention
// as seen on screen: 0° points east, 90° points north (up), and positive
// rotations are counterclockwise.
package geom

import (
	"math"
	"strings"
)

const eps = 1e-9

// Vec is a 2D vector or point.
type Vec struct {
	X, Y float64
}

func V(x, y float64) Vec { return Vec{x, y} }

func (a Vec) Add(b Vec) Vec             { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec             { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Mul(f float64) Vec         { return Vec{a.X * f, a.Y * f} }
func (a Vec) Dot(b Vec) float64         { return a.X*b.X + a.Y*b.Y }
func (a Vec) Cross(b Vec) float64       { return a.X*b.Y - a.Y*b.X }
func (a Vec) Len() float64              { return math.Hypot(a.X, a.Y) }
func (a Vec) IsZero() bool              { return a.Len() < eps }
func (a Vec) Dist(b Vec) float64        { return a.Sub(b).Len() }
func (a Vec) Lerp(b Vec, t float64) Vec { return a.Add(b.Sub(a).Mul(t)) }

// Norm returns the unit vector for a (or the zero vector).
func (a Vec) Norm() Vec {
	l := a.Len()
	if l < eps {
		return Vec{}
	}
	return a.Mul(1 / l)
}

// Perp returns a rotated by 90° counterclockwise (on screen).
func (a Vec) Perp() Vec { return Vec{a.Y, -a.X} }

// Rotate rotates a counterclockwise (on screen) by deg degrees.
func (a Vec) Rotate(deg float64) Vec {
	if deg == 0 {
		return a
	}
	s, c := math.Sincos(deg * math.Pi / 180)
	return Vec{a.X*c + a.Y*s, -a.X*s + a.Y*c}
}

// Angle returns the screen angle of a in degrees (0 = east, 90 = north).
func (a Vec) Angle() float64 {
	return math.Atan2(-a.Y, a.X) * 180 / math.Pi
}

// Dir returns the unit vector for the given screen angle.
func Dir(deg float64) Vec {
	s, c := math.Sincos(deg * math.Pi / 180)
	return Vec{c, -s}
}

// Rect is an axis-aligned bounding box. The zero value is empty.
type Rect struct {
	Min, Max Vec
	Valid    bool
}

func (r *Rect) Add(v Vec) {
	if !r.Valid {
		r.Min, r.Max, r.Valid = v, v, true
		return
	}
	r.Min.X = math.Min(r.Min.X, v.X)
	r.Min.Y = math.Min(r.Min.Y, v.Y)
	r.Max.X = math.Max(r.Max.X, v.X)
	r.Max.Y = math.Max(r.Max.Y, v.Y)
}

func (r *Rect) Union(o Rect) {
	if o.Valid {
		r.Add(o.Min)
		r.Add(o.Max)
	}
}

func (r Rect) Expand(d float64) Rect {
	if !r.Valid {
		return r
	}
	return Rect{Min: r.Min.Sub(Vec{d, d}), Max: r.Max.Add(Vec{d, d}), Valid: true}
}

func (r Rect) Shift(d Vec) Rect {
	if !r.Valid {
		return r
	}
	return Rect{Min: r.Min.Add(d), Max: r.Max.Add(d), Valid: true}
}

func (r Rect) Width() float64  { return r.Max.X - r.Min.X }
func (r Rect) Height() float64 { return r.Max.Y - r.Min.Y }

// RayHit intersects the ray o + t*d (t >= 0) with the polyline pts (closed
// if requested) and returns the largest t found, i.e. the outermost border
// point in the given direction.
func RayHit(o, d Vec, pts []Vec, closed bool) (float64, bool) {
	n := len(pts)
	if n < 2 || d.IsZero() {
		return 0, false
	}
	m := n - 1
	if closed {
		m = n
	}
	best := -1.0
	for i := 0; i < m; i++ {
		a := pts[i]
		e := pts[(i+1)%n].Sub(a)
		den := d.Cross(e)
		if math.Abs(den) < 1e-12 {
			continue
		}
		w := a.Sub(o)
		t := w.Cross(e) / den
		u := w.Cross(d) / den
		if t >= 0 && u >= -1e-9 && u <= 1+1e-9 && t > best {
			best = t
		}
	}
	return best, best >= 0
}

// PolylineLength returns the total length of a polyline.
func PolylineLength(pts []Vec) float64 {
	l := 0.0
	for i := 1; i < len(pts); i++ {
		l += pts[i].Dist(pts[i-1])
	}
	return l
}

// PolylineAt returns the point at the given fraction of the length of a polyline.
func PolylineAt(pts []Vec, frac float64) Vec {
	if len(pts) == 0 {
		return Vec{}
	}
	rest := PolylineLength(pts) * frac
	for i := 1; i < len(pts); i++ {
		l := pts[i].Dist(pts[i-1])
		if rest <= l && l > 0 {
			return pts[i-1].Lerp(pts[i], rest/l)
		}
		rest -= l
	}
	return pts[len(pts)-1]
}

// Offset returns the closed polygon pts offset outwards by d. Corners are
// joined like SVG strokes: join is miter (default, falling back to bevel
// beyond miterLimit), round or bevel. Inner (concave) corners use the
// intersection of the offset edges.
func Offset(pts []Vec, d float64, join string, miterLimit float64) []Vec {
	var p []Vec
	for _, q := range pts {
		if len(p) == 0 || p[len(p)-1].Dist(q) > 1e-9 {
			p = append(p, q)
		}
	}
	for len(p) > 1 && p[0].Dist(p[len(p)-1]) <= 1e-9 {
		p = p[:len(p)-1]
	}
	n := len(p)
	if n < 3 || d == 0 {
		return p
	}
	area := 0.0
	for i := range p {
		j := (i + 1) % n
		area += p[i].X*p[j].Y - p[j].X*p[i].Y
	}
	s := 1.0
	if area < 0 {
		s = -1
	}
	normal := func(a, b Vec) Vec {
		e := b.Sub(a).Norm()
		return Vec{X: e.Y, Y: -e.X}.Mul(s)
	}
	var res []Vec
	for i := range p {
		prev, v, next := p[(i+n-1)%n], p[i], p[(i+1)%n]
		na, nb := normal(prev, v), normal(v, next)
		ea, eb := v.Sub(prev), next.Sub(v)
		cross := (ea.X*eb.Y - ea.Y*eb.X) * s
		dot := na.X*nb.X + na.Y*nb.Y
		if dot > 1-1e-12 {
			// collinear
			res = append(res, v.Add(na.Mul(d)))
			continue
		}
		miter := v.Add(na.Add(nb).Mul(d / (1 + dot)))
		if cross <= 0 {
			// inner corner
			res = append(res, miter)
			continue
		}
		switch strings.ToLower(join) {
		case "round":
			a0 := math.Atan2(na.Y, na.X)
			da := math.Atan2(nb.Y, nb.X) - a0
			for da > math.Pi {
				da -= 2 * math.Pi
			}
			for da < -math.Pi {
				da += 2 * math.Pi
			}
			steps := int(math.Ceil(math.Abs(da) / (math.Pi / 18)))
			for k := 0; k <= steps; k++ {
				a := a0 + da*float64(k)/float64(steps)
				res = append(res, v.Add(Vec{X: math.Cos(a), Y: math.Sin(a)}.Mul(d)))
			}
		case "bevel":
			res = append(res, v.Add(na.Mul(d)), v.Add(nb.Mul(d)))
		default:
			if 2/math.Sqrt(2*(1+dot)) > miterLimit {
				res = append(res, v.Add(na.Mul(d)), v.Add(nb.Mul(d)))
			} else {
				res = append(res, miter)
			}
		}
	}
	return res
}

// PolylineDir returns the direction (unit vector) of the polyline at the
// fraction frac of its length: the direction of the segment containing
// the point.
func PolylineDir(pts []Vec, frac float64) Vec {
	rest := PolylineLength(pts) * frac
	var last Vec
	for i := 1; i < len(pts); i++ {
		l := pts[i].Dist(pts[i-1])
		if l <= 0 {
			continue
		}
		last = pts[i].Sub(pts[i-1]).Norm()
		if rest <= l {
			return last
		}
		rest -= l
	}
	if last.IsZero() {
		return Vec{X: 1}
	}
	return last
}
