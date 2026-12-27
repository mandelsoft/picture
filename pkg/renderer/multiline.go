package renderer

import (
	"math"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// parallel describes the parallel lines of a stroke: their widths and the
// offsets of their centers from the drawn path.
type parallel struct {
	widths  []float64
	offsets []float64
	total   float64 // the width of all lines
}

// multiLines returns the parallel lines of a stroke (nil for simple
// strokes). align places the lines of outlines: center, inner or outer.
func multiLines(s *spec.Stroke, align string) *parallel {
	if s == nil || s.Lines == nil || len(s.Lines.Widths) < 2 {
		return nil
	}
	w := spec.LengthOf(s.Width, 1, 1)
	gap := spec.LengthOf(s.Spacing, 2*w, w)
	p := &parallel{}
	for i, k := range s.Lines.Widths {
		p.widths = append(p.widths, k*w)
		if i > 0 {
			p.total += gap
		}
		p.total += k * w
	}
	start := -p.total / 2
	switch align {
	case "inner": // inside of the outline (negative offsets)
		start = -p.total
	case "outer":
		start = 0
	}
	pos := start
	for i, lw := range p.widths {
		if i > 0 {
			pos += gap
		}
		p.offsets = append(p.offsets, pos+lw/2)
		pos += lw
	}
	return p
}

// offsetPolyline returns the polyline shifted by d to the left (miter
// joins, limited to 4 times the distance).
func offsetPolyline(pts []geom.Vec, closed bool, d float64) []geom.Vec {
	n := len(pts)
	if closed && n > 1 && pts[0].Dist(pts[n-1]) < 1e-9 {
		pts = pts[:n-1]
		n--
	}
	if n < 2 || d == 0 {
		return pts
	}
	normal := func(a, b geom.Vec) geom.Vec {
		v := b.Sub(a)
		l := v.Len()
		if l < 1e-12 {
			return geom.Vec{}
		}
		return geom.Vec{X: -v.Y / l, Y: v.X / l}
	}
	res := make([]geom.Vec, n)
	for i := range pts {
		var n1, n2 geom.Vec
		switch {
		case closed:
			n1 = normal(pts[(i-1+n)%n], pts[i])
			n2 = normal(pts[i], pts[(i+1)%n])
		case i == 0:
			n1 = normal(pts[0], pts[1])
			n2 = n1
		case i == n-1:
			n1 = normal(pts[n-2], pts[n-1])
			n2 = n1
		default:
			n1 = normal(pts[i-1], pts[i])
			n2 = normal(pts[i], pts[i+1])
		}
		if n1.IsZero() {
			n1 = n2
		}
		if n2.IsZero() {
			n2 = n1
		}
		m := n1.Add(n2)
		l := m.Len()
		if l < 1e-9 {
			res[i] = pts[i].Add(n1.Mul(d))
			continue
		}
		m = m.Mul(1 / l)
		k := d / math.Max(m.X*n1.X+m.Y*n1.Y, 0.25)
		res[i] = pts[i].Add(m.Mul(k))
	}
	return res
}

// signedArea returns the signed area of a polygon.
func signedArea(pts []geom.Vec) float64 {
	a := 0.0
	for i := range pts {
		p, q := pts[i], pts[(i+1)%len(pts)]
		a += p.X*q.Y - q.X*p.Y
	}
	return a / 2
}

// lines returns the parallel polylines of a path. For closed outlines
// positive offsets point outwards.
func (p *parallel) lines(pts []geom.Vec, closed bool) [][]geom.Vec {
	sign := 1.0
	if closed && len(pts) > 2 {
		// the left normal points outwards if the offset polygon grows
		if math.Abs(signedArea(offsetPolyline(pts, true, 1e-3))) < math.Abs(signedArea(pts)) {
			sign = -1
		}
	}
	var res [][]geom.Vec
	for _, d := range p.offsets {
		res = append(res, offsetPolyline(pts, closed, sign*d))
	}
	return res
}

// parallelLines returns the scene items of a line drawn as parallel
// lines: a group of lines, the first one with the line ends.
func parallelLines(ln *Line, par *parallel, nd *node, x geom.Xform, opacity float64, shadow *Shadow, labels []*Text) Item {
	g := &Group{Name: ln.Name, Type: ln.Type, Opacity: opacity, Shadow: shadow, Labels: labels}
	closed := nd.path.Closed
	if closed && !ln.Fill.None {
		base := &Line{Type: ln.Type, Path: ln.Path, Closed: true, Fill: ln.Fill, Stroke: Stroke{None: true}, Opacity: 1}
		g.Items = append(g.Items, base)
	}
	for i, pts := range lineParallels(nd, par) {
		l := &Line{Type: ln.Type, Path: parsePath(polyD(pts, closed), x), Stroke: ln.Stroke, Closed: closed,
			Fill: Paint{None: true}, Opacity: 1, Points: ln.Points}
		l.Stroke.Width = par.widths[i]
		if i == 0 {
			l.Heads, l.Symbols = ln.Heads, ln.Symbols
		}
		g.Items = append(g.Items, l)
	}
	return g
}

// parallelOutline returns the scene items of a shape whose outline is
// drawn as parallel lines: the shape without stroke and the lines.
func parallelOutline(s *Shape, par *parallel, nd *node, x geom.Xform, opacity float64, shadow *Shadow) Item {
	g := &Group{Name: s.Name, Type: s.Type, Opacity: opacity, Shadow: shadow}
	st := s.Stroke
	s.Stroke = Stroke{None: true}
	s.Name, s.Opacity, s.Shadow = "", 1, nil
	g.Items = append(g.Items, s)
	labels := s.Labels
	s.Labels = nil
	for i, pts := range par.lines(nd.drawn().Flat, true) {
		l := &Line{Type: s.Type, Path: parsePath(polyD(pts, true), x), Stroke: st, Closed: true, Fill: Paint{None: true}, Opacity: 1}
		l.Stroke.Width = par.widths[i]
		l.Stroke.Align = ""
		g.Items = append(g.Items, l)
	}
	g.Labels = labels
	return g
}

// lineParallels returns the parallel polylines of a line. At open line
// ends (V shaped, the line reaches the tip) the outer lines end at the
// arms of the symbol.
func lineParallels(nd *node, par *parallel) [][]geom.Vec {
	pts := nd.path.Flat
	res := par.lines(pts, nd.path.Closed)
	if nd.path.Closed || len(pts) < 2 {
		return res
	}
	for _, h := range nd.heads {
		if h.mode != headOpen || h.width <= 0 {
			continue
		}
		end := pts[0]
		if h.atEnd {
			end = pts[len(pts)-1]
		}
		c := h.tip.Dist(end)
		for k, d := range par.offsets {
			// the outer edge of the line ends at the arm of the V
			cut := (math.Abs(d)+par.widths[k]/2)*h.length/(h.width/2) - c
			if cut > 0 {
				res[k] = trimPolyline(res[k], cut, h.atEnd)
			}
		}
	}
	return res
}

// trimPolyline shortens a polyline by l at its end (or its start).
func trimPolyline(pts []geom.Vec, l float64, atEnd bool) []geom.Vec {
	if !atEnd {
		r := trimPolyline(reversed(pts), l, true)
		return reversed(r)
	}
	res := append([]geom.Vec(nil), pts...)
	for len(res) >= 2 && l > 0 {
		a, b := res[len(res)-2], res[len(res)-1]
		s := a.Dist(b)
		if s > l {
			res[len(res)-1] = b.Add(a.Sub(b).Mul(l / s))
			return res
		}
		l -= s
		res = res[:len(res)-1]
	}
	return res
}

func reversed(pts []geom.Vec) []geom.Vec {
	r := make([]geom.Vec, len(pts))
	for i, p := range pts {
		r[len(pts)-1-i] = p
	}
	return r
}
