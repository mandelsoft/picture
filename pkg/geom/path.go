package geom

import (
	"math"
	"strconv"
	"strings"
)

// Path is an outline consisting of line and circular arc segments.
// It keeps the SVG path data and a flattened polyline approximation
// used for intersection calculations.
type Path struct {
	d      strings.Builder
	Flat   []Vec
	Closed bool
	// Subs are the subpaths (by MoveTo and Append): where their points
	// start in Flat and whether they are closed. Empty for paths of one
	// part built otherwise (Polygon, Ellipse).
	Subs []Subpath
	cur  Vec
}

// Subpath is a part of a path: its points start at Start in Flat.
type Subpath struct {
	Start  int
	Closed bool
}

// Parts returns the points of the subpaths and whether they are closed
// (one part for a path without Subs).
func (p *Path) Parts() ([][]Vec, []bool) {
	if len(p.Subs) == 0 {
		return [][]Vec{p.Flat}, []bool{p.Closed}
	}
	var pts [][]Vec
	var closed []bool
	for i, s := range p.Subs {
		end := len(p.Flat)
		if i+1 < len(p.Subs) {
			end = p.Subs[i+1].Start
		}
		if end > s.Start {
			pts = append(pts, p.Flat[s.Start:end])
			closed = append(closed, s.Closed)
		}
	}
	return pts, closed
}

// D returns the SVG path data.
func (p *Path) D() string { return p.d.String() }

func (p *Path) cmd(c string, args ...float64) {
	if p.d.Len() > 0 {
		p.d.WriteByte(' ')
	}
	p.d.WriteString(c)
	for _, a := range args {
		p.d.WriteByte(' ')
		p.d.WriteString(Num(a))
	}
}

func (p *Path) MoveTo(v Vec) {
	if len(p.Subs) == 0 && len(p.Flat) > 0 {
		p.Subs = append(p.Subs, Subpath{Closed: p.Closed})
	}
	p.Subs = append(p.Subs, Subpath{Start: len(p.Flat)})
	p.cmd("M", v.X, v.Y)
	p.Flat = append(p.Flat, v)
	p.cur = v
}

func (p *Path) LineTo(v Vec) {
	if v.Dist(p.cur) < eps && len(p.Flat) > 0 {
		return
	}
	p.cmd("L", v.X, v.Y)
	p.Flat = append(p.Flat, v)
	p.cur = v
}

// ArcTo draws the shorter circular arc around center c from the current
// point to the point to (both must have the same distance to c).
func (p *Path) ArcTo(c, to Vec) {
	r := p.cur.Dist(c)
	a0 := math.Atan2(p.cur.Y-c.Y, p.cur.X-c.X)
	a1 := math.Atan2(to.Y-c.Y, to.X-c.X)
	d := a1 - a0
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	for d <= -math.Pi {
		d += 2 * math.Pi
	}
	// with the y axis pointing down, increasing raw angles are clockwise,
	// which is the positive sweep direction of SVG arcs.
	sweep := 0.0
	if d > 0 {
		sweep = 1
	}
	p.cmd("A", r, r, 0, 0, sweep, to.X, to.Y)
	steps := int(math.Ceil(math.Abs(d) / (math.Pi / 36)))
	if steps < 1 {
		steps = 1
	}
	for i := 1; i < steps; i++ {
		a := a0 + d*float64(i)/float64(steps)
		p.Flat = append(p.Flat, c.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(r)))
	}
	p.Flat = append(p.Flat, to)
	p.cur = to
}

func (p *Path) Close() {
	p.cmd("Z")
	p.Closed = true
	if len(p.Subs) > 0 {
		p.Subs[len(p.Subs)-1].Closed = true
	}
}

// Ellipse returns the outline of an ellipse centered at the origin.
func Ellipse(rx, ry float64) *Path {
	p := &Path{Closed: true}
	p.cmd("M", rx, 0)
	p.cmd("A", rx, ry, 0, 1, 1, -rx, 0)
	p.cmd("A", rx, ry, 0, 1, 1, rx, 0)
	p.cmd("Z")
	const steps = 144
	for i := 0; i < steps; i++ {
		a := 2 * math.Pi * float64(i) / steps
		p.Flat = append(p.Flat, Vec{rx * math.Cos(a), ry * math.Sin(a)})
	}
	return p
}

// Corner describes the treatment of a polygon vertex. In and Out are the
// distances from the vertex along the edge to the previous and to the next
// vertex where the corner is cut off. Round replaces the cut by a curve
// tangent to both edges: a circular arc for equal distances, otherwise a
// cubic Bézier curve (an elliptic arc for right angles).
type Corner struct {
	In, Out float64
	Round   bool
}

// Polygon builds the outline of a (closed) polygon or an (open) polyline,
// optionally cutting or rounding vertices. corners may be nil; otherwise
// it must have one entry per vertex. The end points of open polylines
// are never modified.
func Polygon(pts []Vec, closed bool, corners []Corner) *Path {
	p := &Path{}
	n := len(pts)
	if n == 0 {
		return p
	}
	type cv struct {
		in, out, c, c1, c2 Vec
		mode               int // 0 plain, 1 cut, 2 arc, 3 bezier
	}
	cvs := make([]cv, n)
	for i, v := range pts {
		cvs[i] = cv{in: v, out: v}
		if corners == nil || i >= len(corners) || (corners[i].In <= 0 && corners[i].Out <= 0) {
			continue
		}
		if !closed && (i == 0 || i == n-1) {
			continue
		}
		prev := pts[(i-1+n)%n]
		next := pts[(i+1)%n]
		u1, u2 := prev.Sub(v), next.Sub(v)
		l1, l2 := u1.Len(), u2.Len()
		if l1 < eps || l2 < eps {
			continue
		}
		lim1, lim2 := l1/2, l2/2
		if !closed && i == 1 {
			lim1 = l1
		}
		if !closed && i == n-2 {
			lim2 = l2
		}
		s1 := math.Max(0, math.Min(corners[i].In, lim1))
		s2 := math.Max(0, math.Min(corners[i].Out, lim2))
		u1, u2 = u1.Norm(), u2.Norm()
		cosT := math.Max(-1, math.Min(1, u1.Dot(u2)))
		theta := math.Acos(cosT)
		if theta > math.Pi-1e-6 || theta < 1e-6 {
			continue // straight or degenerated
		}
		cvs[i].in = v.Add(u1.Mul(s1))
		cvs[i].out = v.Add(u2.Mul(s2))
		cvs[i].mode = 1
		if !corners[i].Round || s1 < eps || s2 < eps {
			continue
		}
		if math.Abs(s1-s2) < 1e-9 {
			cvs[i].mode = 2
			cvs[i].c = v.Add(u1.Add(u2).Norm().Mul(s1 / math.Cos(theta/2)))
		} else {
			// control points of the Bézier approximation of a circular arc
			// with turning angle phi, scaled per edge
			phi := math.Pi - theta
			k := 4.0 / 3 * math.Tan(phi/4) * math.Tan(theta/2)
			cvs[i].mode = 3
			cvs[i].c1 = cvs[i].in.Lerp(v, k)
			cvs[i].c2 = cvs[i].out.Lerp(v, k)
		}
	}
	corner := func(c cv) {
		p.LineTo(c.in)
		switch c.mode {
		case 1:
			p.LineTo(c.out)
		case 2:
			p.ArcTo(c.c, c.out)
		case 3:
			p.CubicTo(c.c1, c.c2, c.out)
		}
	}
	if closed {
		p.MoveTo(cvs[0].out)
		for i := 1; i < n; i++ {
			corner(cvs[i])
		}
		corner(cvs[0])
		p.Close()
	} else {
		p.MoveTo(pts[0])
		for i := 1; i < n; i++ {
			corner(cvs[i])
		}
	}
	return p
}

// CubicTo draws a cubic Bézier curve from the current point.
func (p *Path) CubicTo(c1, c2, to Vec) {
	p.cmd("C", c1.X, c1.Y, c2.X, c2.Y, to.X, to.Y)
	p0 := p.cur
	const steps = 24
	for i := 1; i <= steps; i++ {
		t := float64(i) / steps
		u := 1 - t
		q := p0.Mul(u * u * u).Add(c1.Mul(3 * u * u * t)).Add(c2.Mul(3 * u * t * t)).Add(to.Mul(t * t * t))
		p.Flat = append(p.Flat, q)
	}
	p.Flat[len(p.Flat)-1] = to
	p.cur = to
}

// Centroid returns the area centroid of a polygon (or the mean of the
// points for degenerated polygons).
func Centroid(pts []Vec) Vec {
	var a float64
	var c Vec
	n := len(pts)
	for i := 0; i < n; i++ {
		p, q := pts[i], pts[(i+1)%n]
		cr := p.Cross(q)
		a += cr
		c = c.Add(p.Add(q).Mul(cr))
	}
	if math.Abs(a) < 1e-9 {
		var m Vec
		for _, p := range pts {
			m = m.Add(p)
		}
		if n > 0 {
			m = m.Mul(1 / float64(n))
		}
		return m
	}
	return c.Mul(1 / (3 * a))
}

// CentroidOf returns the centroid of an area given by closed loops: a
// loop inside another one is a hole (its area counts negative), whatever
// its direction.
func CentroidOf(loops [][]Vec) Vec {
	var a float64
	var c Vec
	for i, pts := range loops {
		n := len(pts)
		if n < 3 {
			continue
		}
		var la float64
		var lc Vec
		for k := 0; k < n; k++ {
			p, q := pts[k], pts[(k+1)%n]
			cr := p.Cross(q)
			la += cr
			lc = lc.Add(p.Add(q).Mul(cr))
		}
		if la < 0 {
			la, lc = -la, lc.Mul(-1)
		}
		for j, o := range loops {
			if j != i && len(o) >= 3 && Inside(o, pts[0]) {
				la, lc = -la, lc.Mul(-1)
				break
			}
		}
		a += la
		c = c.Add(lc)
	}
	if math.Abs(a) < 1e-9 {
		return Centroid(loops[0])
	}
	return c.Mul(1 / (3 * a))
}

// Inside reports whether p lies inside the polygon (even-odd rule).
func Inside(pts []Vec, p Vec) bool {
	in := false
	n := len(pts)
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		a, b := pts[i], pts[j]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			in = !in
		}
	}
	return in
}

// Num formats a number for SVG output.
func Num(v float64) string {
	v = math.Round(v*1000) / 1000
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// Append appends the subpaths of q (a path with several subpaths, like the
// arms of a branched line). Flat gets the points of q: it is no polyline
// then, only the points of the path.
func (p *Path) Append(q *Path) {
	if p.d.Len() > 0 {
		p.d.WriteByte(' ')
	}
	p.d.WriteString(q.d.String())
	if len(p.Subs) == 0 && len(p.Flat) > 0 {
		p.Subs = append(p.Subs, Subpath{Closed: p.Closed})
	}
	if len(q.Subs) == 0 {
		p.Subs = append(p.Subs, Subpath{Start: len(p.Flat), Closed: q.Closed})
	}
	for _, s := range q.Subs {
		p.Subs = append(p.Subs, Subpath{Start: len(p.Flat) + s.Start, Closed: s.Closed})
	}
	p.Flat = append(p.Flat, q.Flat...)
	p.cur = q.cur
}
