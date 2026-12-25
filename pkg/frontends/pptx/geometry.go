package pptx

import (
	"math"
	"strconv"

	"github.com/mandelsoft/picture/pkg/geom"
)

// adj returns an adjust value of a preset geometry (fraction, default def
// in 1/100000).
func adj(g *elem, name string, def float64) float64 {
	for _, gd := range g.path("avLst").children("gd") {
		if gd.attr("name") == name {
			var v float64
			if _, err := fmtSscan(gd.attr("fmla"), &v); err == nil {
				return v / 100000
			}
		}
	}
	return def / 100000
}

func fmtSscan(fmla string, v *float64) (int, error) {
	// formula "val 12345"
	if len(fmla) > 4 && fmla[:4] == "val " {
		f, err := strconv.ParseFloat(fmla[4:], 64)
		*v = f
		return 1, err
	}
	return 0, strconv.ErrSyntax
}

func v(x, y float64) geom.Vec { return geom.Vec{X: x, Y: y} }

// ellipsePoints returns n points on an ellipse starting at the top
// (screen angles, clockwise), alternating between two radii.
func starPoints(n int, cx, cy, rx, ry, irx, iry float64) []geom.Vec {
	var pts []geom.Vec
	for i := 0; i < 2*n; i++ {
		a := -math.Pi/2 + float64(i)*math.Pi/float64(n)
		x, y := rx, ry
		if i%2 == 1 {
			x, y = irx, iry
		}
		pts = append(pts, v(cx+x*math.Cos(a), cy+y*math.Sin(a)))
	}
	return pts
}

// presetPolygon returns the outline of a preset geometry as polygon in
// the box (0,0)-(w,h), y down, or nil if it is not known.
func presetPolygon(prst string, g *elem, w, h float64) []geom.Vec {
	ss := math.Min(w, h)
	hc, vc := w/2, h/2
	switch prst {
	case "triangle", "flowChartExtract":
		a := adj(g, "adj", 50000)
		return []geom.Vec{v(w*a, 0), v(w, h), v(0, h)}
	case "flowChartMerge":
		return []geom.Vec{v(0, 0), v(w, 0), v(w/2, h)}
	case "rtTriangle":
		return []geom.Vec{v(0, 0), v(w, h), v(0, h)}
	case "parallelogram", "flowChartInputOutput":
		x := ss * adj(g, "adj", 25000)
		if prst == "flowChartInputOutput" {
			x = w / 5
		}
		return []geom.Vec{v(x, 0), v(w, 0), v(w-x, h), v(0, h)}
	case "trapezoid", "flowChartManualOperation":
		x := ss * adj(g, "adj", 25000)
		if prst == "flowChartManualOperation" {
			return []geom.Vec{v(0, 0), v(w, 0), v(w*4/5, h), v(w/5, h)}
		}
		return []geom.Vec{v(0, h), v(x, 0), v(w-x, 0), v(w, h)}
	case "pentagon":
		rx, ry := hc*1.05146, vc*1.10557
		cy := vc * 1.10557
		var pts []geom.Vec
		for i := 0; i < 5; i++ {
			a := -math.Pi/2 + float64(i)*2*math.Pi/5
			pts = append(pts, v(hc+rx*math.Cos(a), cy+ry*math.Sin(a)))
		}
		return pts
	case "hexagon", "flowChartPreparation":
		x := ss * adj(g, "adj", 25000)
		if prst == "flowChartPreparation" {
			x = w / 5
		}
		return []geom.Vec{v(0, vc), v(x, 0), v(w-x, 0), v(w, vc), v(w-x, h), v(x, h)}
	case "octagon":
		x := ss * adj(g, "adj", 29289)
		return []geom.Vec{v(x, 0), v(w-x, 0), v(w, x), v(w, h-x), v(w-x, h), v(x, h), v(0, h-x), v(0, x)}
	case "star4":
		a := adj(g, "adj", 12500) * 2
		pts := starPoints(4, hc, vc, hc, vc, hc*a, vc*a)
		return pts
	case "star5":
		a := adj(g, "adj", 19098) * 2
		rx, ry := hc*1.05146, vc*1.10557
		return starPoints(5, hc, vc*1.10557, rx, ry, rx*a, ry*a)
	case "star6":
		a := adj(g, "adj", 28868) * 2
		rx := hc * 1.1547
		return starPoints(6, hc, vc, rx, vc, rx*a, vc*a)
	case "star8":
		a := adj(g, "adj", 38250) * 2
		return starPoints(8, hc, vc, hc, vc, hc*a, vc*a)
	case "plus", "flowChartSummingJunction":
		x := ss * adj(g, "adj", 25000)
		return []geom.Vec{v(x, 0), v(w-x, 0), v(w-x, x), v(w, x), v(w, h-x), v(w-x, h-x), v(w-x, h), v(x, h),
			v(x, h-x), v(0, h-x), v(0, x), v(x, x)}
	case "rightArrow", "leftArrow":
		dy := h * adj(g, "adj1", 50000) / 2
		x := w - ss*adj(g, "adj2", 50000)
		pts := []geom.Vec{v(0, vc-dy), v(x, vc-dy), v(x, 0), v(w, vc), v(x, h), v(x, vc+dy), v(0, vc+dy)}
		if prst == "leftArrow" {
			return mirrorX(pts, w)
		}
		return pts
	case "upArrow", "downArrow":
		dx := w * adj(g, "adj1", 50000) / 2
		y := ss * adj(g, "adj2", 50000)
		pts := []geom.Vec{v(hc-dx, h), v(hc-dx, y), v(0, y), v(hc, 0), v(w, y), v(hc+dx, y), v(hc+dx, h)}
		if prst == "downArrow" {
			return mirrorY(pts, h)
		}
		return pts
	case "chevron":
		x := ss * adj(g, "adj", 50000)
		return []geom.Vec{v(0, 0), v(w-x, 0), v(w, vc), v(w-x, h), v(0, h), v(x, vc)}
	case "homePlate", "flowChartOffpageConnector":
		x := ss * adj(g, "adj", 50000)
		if prst == "flowChartOffpageConnector" {
			return []geom.Vec{v(0, 0), v(w, 0), v(w, h*4/5), v(hc, h), v(0, h*4/5)}
		}
		return []geom.Vec{v(0, 0), v(w-x, 0), v(w, vc), v(w-x, h), v(0, h)}
	}
	return nil
}

func mirrorX(pts []geom.Vec, w float64) []geom.Vec {
	res := make([]geom.Vec, len(pts))
	for i, p := range pts {
		res[i] = v(w-p.X, p.Y)
	}
	return res
}

func mirrorY(pts []geom.Vec, h float64) []geom.Vec {
	res := make([]geom.Vec, len(pts))
	for i, p := range pts {
		res[i] = v(p.X, h-p.Y)
	}
	return res
}

func bezier(p0, p1, p2, p3 geom.Vec, t float64) geom.Vec {
	u := 1 - t
	return p0.Mul(u * u * u).Add(p1.Mul(3 * u * u * t)).Add(p2.Mul(3 * u * t * t)).Add(p3.Mul(t * t * t))
}

// segment is a segment of a free form in box coordinates (y down): M, L
// and C with their points, A with the radii, the flags and the end point,
// Z.
type segment struct {
	op           byte
	pts          []geom.Vec
	rx, ry       float64
	large, sweep bool // sweep: clockwise on the screen
}

// customSegments returns the paths of a custom geometry as segments in
// the box (0,0)-(w,h), the flattened outline (for the bounding box),
// whether the paths are closed and whether they are filled. ok is false
// for paths using guides.
// cpath is a path of a custom geometry.
type cpath struct {
	segs            []segment
	flat            []geom.Vec
	closed          bool
	filled, stroked bool
}

// customPaths returns the paths of a custom geometry (see customSegments).
func customPaths(g *elem, w, h float64) ([]cpath, bool) {
	var res []cpath
	ok := true
	for _, p := range g.path("pathLst").children("path") {
		segs, flat, closed, filled, good := customSegments(&elem{kids: []*elem{{name: "pathLst", kids: []*elem{p}}}}, w, h)
		ok = ok && good
		res = append(res, cpath{segs, flat, closed, filled, p.attr("stroke") != "0" && p.attr("stroke") != "false"})
	}
	return res, ok && len(res) > 0
}

func customSegments(g *elem, w, h float64) (segs []segment, flat []geom.Vec, closed, filled, ok bool) {
	paths := g.path("pathLst").children("path")
	if len(paths) == 0 {
		return nil, nil, false, false, false
	}
	ok, closed = true, true
	for _, p := range paths {
		pw, ph := p.num("w", w), p.num("h", h)
		sx, sy := 1.0, 1.0
		if pw > 0 {
			sx = w / pw
		}
		if ph > 0 {
			sy = h / ph
		}
		pt := func(e *elem) geom.Vec {
			x, err1 := strconv.ParseFloat(e.attr("x"), 64)
			y, err2 := strconv.ParseFloat(e.attr("y"), 64)
			ok = ok && err1 == nil && err2 == nil
			return v(x*sx, y*sy)
		}
		if p.attr("fill") != "none" {
			filled = true
		}
		var cur, start geom.Vec
		pathClosed := false
		for _, c := range p.kids {
			switch c.name {
			case "moveTo":
				cur = pt(c.child("pt"))
				start = cur
				segs = append(segs, segment{op: 'M', pts: []geom.Vec{cur}})
				flat = append(flat, cur)
			case "lnTo":
				cur = pt(c.child("pt"))
				segs = append(segs, segment{op: 'L', pts: []geom.Vec{cur}})
				flat = append(flat, cur)
			case "cubicBezTo", "quadBezTo":
				var cs []geom.Vec
				for _, e := range c.children("pt") {
					cs = append(cs, pt(e))
				}
				if len(cs) == 2 { // quadratic: as cubic
					cs = []geom.Vec{cur.Add(cs[0].Sub(cur).Mul(2.0 / 3)), cs[1].Add(cs[0].Sub(cs[1]).Mul(2.0 / 3)), cs[1]}
				}
				if len(cs) != 3 {
					ok = false
					continue
				}
				for i := 1; i <= 12; i++ {
					flat = append(flat, bezier(cur, cs[0], cs[1], cs[2], float64(i)/12))
				}
				segs = append(segs, segment{op: 'C', pts: cs})
				cur = cs[2]
			case "arcTo":
				wr, hr := c.num("wR", 0)*sx, c.num("hR", 0)*sy
				st, sw := c.num("stAng", 0)/60000*math.Pi/180, c.num("swAng", 0)/60000*math.Pi/180
				// the angles are parametric angles of the ellipse
				center := cur.Sub(v(wr*math.Cos(st), hr*math.Sin(st)))
				n := int(math.Ceil(math.Abs(sw) / (math.Pi / 36)))
				for i := 1; i <= n; i++ {
					a := st + sw*float64(i)/float64(n)
					flat = append(flat, center.Add(v(wr*math.Cos(a), hr*math.Sin(a))))
				}
				end := center.Add(v(wr*math.Cos(st+sw), hr*math.Sin(st+sw)))
				if math.Abs(sw) >= 2*math.Pi-1e-6 {
					// full ellipse: two halves
					mid := center.Add(v(wr*math.Cos(st+sw/2), hr*math.Sin(st+sw/2)))
					segs = append(segs, segment{op: 'A', pts: []geom.Vec{mid}, rx: wr, ry: hr, sweep: sw > 0})
				}
				segs = append(segs, segment{op: 'A', pts: []geom.Vec{end}, rx: wr, ry: hr, large: math.Abs(sw) > math.Pi && math.Abs(sw) < 2*math.Pi-1e-6, sweep: sw > 0})
				cur = end
			case "close":
				segs = append(segs, segment{op: 'Z'})
				cur = start
				pathClosed = true
			}
		}
		closed = closed && pathClosed
	}
	return segs, flat, closed, filled, ok
}

// presetSector returns the sector of the preset shapes pie, block arc and
// donut: the angles (user coordinates: counterclockwise) and the inner
// fraction.
func presetSector(prst string, g *elem, w, h float64) (from, to, inner float64, ok bool) {
	// the ring has a constant thickness (fraction of the shorter side): the
	// inner fraction relative to the mean radius
	ring := func(a float64) float64 { return math.Max(0, 1-a*math.Min(w, h)/((w+h)/4)) }
	ang := func(name string, def float64) float64 {
		for _, gd := range g.path("avLst").children("gd") {
			if gd.attr("name") == name {
				var x float64
				if _, err := fmtSscan(gd.attr("fmla"), &x); err == nil {
					return x / 60000
				}
			}
		}
		return def
	}
	switch prst {
	case "pie":
		// clockwise on the screen from adj1 to adj2
		return -ang("adj2", 270), -ang("adj1", 0), 0, true
	case "blockArc":
		return -ang("adj2", 0), -ang("adj1", 180), ring(adj(g, "adj3", 25000)), true
	case "donut":
		return 0, 360, ring(adj(g, "adj", 25000)), true
	}
	return 0, 0, 0, false
}
