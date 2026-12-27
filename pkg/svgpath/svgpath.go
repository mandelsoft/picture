// Package svgpath converts SVG images into paths: the image element of
// picture draws an SVG image with vector: true as paths, which can be
// warped, pulled and skewed like other shapes (a flag of flag-icons as cloth
// of the waving flag of the library).
//
// Converted are paths (all commands, arcs as cubic curves), rects, circles,
// ellipses, lines, polygons and polylines, groups and nested svg elements
// with transforms, use and symbol, markers (at the vertices), clip paths
// (convex: a polygon, else its convex hull) and the crop to a window (the
// viewBox, or a part of it). Gradients are replaced by the average color of
// their stops, the opacity of groups by the opacity of their parts. Texts,
// images, masks, patterns and filters are omitted.
package svgpath

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
)

// Seg is a segment of a subpath: a line (L) to P, a quadratic curve (Q,
// control point C1) or a cubic curve (C, control points C1 and C2).
type Seg struct {
	Op     byte
	C1, C2 geom.Vec
	P      geom.Vec
}

// Sub is a subpath.
type Sub struct {
	Start  geom.Vec
	Closed bool
	Segs   []Seg
}

// Paint is a color with opacity (0..1).
type Paint struct {
	Color   string
	Opacity float64
}

// Part is a drawn path: filled (Fill, Rule nonzero or evenodd) or stroked
// (Stroke, Width, Cap, Join), in the coordinates of the SVG (y down).
type Part struct {
	Subs   []Sub
	Fill   *Paint
	Rule   string
	Stroke *Paint
	Width  float64
	Cap    string
	Join   string
}

// Image is a parsed SVG image.
type Image struct {
	// ViewBox is the area of the image in its coordinates.
	ViewBox geom.Rect
	root    *element
	ids     map[string]*element
}

type element struct {
	tag      string
	attrs    map[string]string
	children []*element
}

// Parse parses an SVG image.
func Parse(data []byte) (*Image, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	var root *element
	var stack []*element
	for {
		t, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("invalid SVG: %w", err)
		}
		switch t := t.(type) {
		case xml.StartElement:
			el := &element{tag: t.Name.Local, attrs: map[string]string{}}
			for _, a := range t.Attr {
				el.attrs[a.Name.Local] = a.Value
			}
			if st, ok := el.attrs["style"]; ok {
				for _, d := range strings.Split(st, ";") {
					if k, v, ok := strings.Cut(d, ":"); ok {
						el.attrs[strings.TrimSpace(k)] = strings.TrimSpace(v)
					}
				}
			}
			if len(stack) > 0 {
				p := stack[len(stack)-1]
				p.children = append(p.children, el)
			} else if root == nil {
				root = el
			}
			stack = append(stack, el)
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if root == nil || root.tag != "svg" {
		return nil, fmt.Errorf("invalid SVG: no svg element")
	}
	img := &Image{root: root, ids: map[string]*element{}}
	collectIDs(root, img.ids)
	if vb := nums(root.attrs["viewBox"]); len(vb) == 4 && vb[2] > 0 && vb[3] > 0 {
		img.ViewBox = rect(vb[0], vb[1], vb[0]+vb[2], vb[1]+vb[3])
	} else {
		w, h := length(root.attrs["width"]), length(root.attrs["height"])
		if w <= 0 || h <= 0 {
			return nil, fmt.Errorf("invalid SVG: no viewBox and no size")
		}
		img.ViewBox = rect(0, 0, w, h)
	}
	return img, nil
}

func rect(x0, y0, x1, y1 float64) geom.Rect {
	return geom.Rect{Min: geom.Vec{X: x0, Y: y0}, Max: geom.Vec{X: x1, Y: y1}, Valid: true}
}

func collectIDs(el *element, ids map[string]*element) {
	if id := el.attrs["id"]; id != "" {
		ids[id] = el
	}
	for _, c := range el.children {
		collectIDs(c, ids)
	}
}

// numbers and transforms ////////////////////////////////////////////////

var numRe = regexp.MustCompile(`[-+]?(?:\d*\.\d+|\d+\.?)(?:[eE][-+]?\d+)?`)

func nums(s string) []float64 {
	var res []float64
	for _, m := range numRe.FindAllString(s, -1) {
		v, _ := strconv.ParseFloat(m, 64)
		res = append(res, v)
	}
	return res
}

func num(s string, d float64) float64 {
	if s == "" {
		return d
	}
	if v := nums(s); len(v) > 0 {
		return v[0]
	}
	return d
}

// length returns a length of the root element (px, pt, mm, cm, in).
func length(s string) float64 {
	v := num(s, 0)
	switch {
	case strings.HasSuffix(s, "pt"):
		v *= 96.0 / 72
	case strings.HasSuffix(s, "mm"):
		v *= 96 / 25.4
	case strings.HasSuffix(s, "cm"):
		v *= 96 / 2.54
	case strings.HasSuffix(s, "in"):
		v *= 96
	case strings.HasSuffix(s, "%"):
		v = 0
	}
	return v
}

type matrix [6]float64

var identity = matrix{1, 0, 0, 1, 0, 0}

func (m matrix) mul(n matrix) matrix {
	return matrix{
		m[0]*n[0] + m[2]*n[1], m[1]*n[0] + m[3]*n[1],
		m[0]*n[2] + m[2]*n[3], m[1]*n[2] + m[3]*n[3],
		m[0]*n[4] + m[2]*n[5] + m[4], m[1]*n[4] + m[3]*n[5] + m[5],
	}
}

func (m matrix) apply(p geom.Vec) geom.Vec {
	return geom.Vec{X: m[0]*p.X + m[2]*p.Y + m[4], Y: m[1]*p.X + m[3]*p.Y + m[5]}
}

func translate(x, y float64) matrix { return matrix{1, 0, 0, 1, x, y} }
func scale(x, y float64) matrix     { return matrix{x, 0, 0, y, 0, 0} }

var transformRe = regexp.MustCompile(`(\w+)\s*\(([^)]*)\)`)

func parseTransform(s string) matrix {
	m := identity
	for _, t := range transformRe.FindAllStringSubmatch(s, -1) {
		a := nums(t[2])
		at := func(i int, d float64) float64 {
			if i < len(a) {
				return a[i]
			}
			return d
		}
		n := identity
		switch t[1] {
		case "matrix":
			if len(a) == 6 {
				n = matrix{a[0], a[1], a[2], a[3], a[4], a[5]}
			}
		case "translate":
			n = translate(at(0, 0), at(1, 0))
		case "scale":
			n = scale(at(0, 1), at(1, at(0, 1)))
		case "rotate":
			r := at(0, 0) * math.Pi / 180
			c, sn := math.Cos(r), math.Sin(r)
			n = matrix{c, sn, -sn, c, 0, 0}
			if len(a) > 2 {
				n = translate(a[1], a[2]).mul(n).mul(translate(-a[1], -a[2]))
			}
		case "skewX":
			n = matrix{1, 0, math.Tan(at(0, 0) * math.Pi / 180), 1, 0, 0}
		case "skewY":
			n = matrix{1, math.Tan(at(0, 0) * math.Pi / 180), 0, 1, 0, 0}
		}
		m = m.mul(n)
	}
	return m
}

// path data /////////////////////////////////////////////////////////////

type pathParser struct {
	d string
	i int
}

func (p *pathParser) space() {
	for p.i < len(p.d) && strings.ContainsRune(" \t\r\n,", rune(p.d[p.i])) {
		p.i++
	}
}

func (p *pathParser) number() (float64, error) {
	p.space()
	loc := numRe.FindStringIndex(p.d[p.i:])
	if loc == nil || loc[0] != 0 {
		return 0, fmt.Errorf("number expected in path data at %d", p.i)
	}
	v, err := strconv.ParseFloat(p.d[p.i:p.i+loc[1]], 64)
	p.i += loc[1]
	return v, err
}

func (p *pathParser) flag() (bool, error) {
	p.space()
	if p.i < len(p.d) && (p.d[p.i] == '0' || p.d[p.i] == '1') {
		p.i++
		return p.d[p.i-1] == '1', nil
	}
	return false, fmt.Errorf("flag expected in path data at %d", p.i)
}

func (p *pathParser) more() bool {
	p.space()
	return p.i < len(p.d) && strings.ContainsRune("-+.0123456789", rune(p.d[p.i]))
}

// parsePath parses SVG path data into subpaths.
func parsePath(d string) ([]Sub, error) {
	p := &pathParser{d: d}
	var subs []*Sub
	var cur, start geom.Vec
	var sub *Sub
	var cmd byte
	var lastC, lastQ *geom.Vec
	begin := func(at geom.Vec) {
		sub = &Sub{Start: at}
		subs = append(subs, sub)
		start = at
	}
	seg := func(s Seg) {
		if sub == nil {
			begin(cur)
		}
		sub.Segs = append(sub.Segs, s)
		cur = s.P
	}
	for {
		p.space()
		if p.i >= len(p.d) {
			break
		}
		if c := p.d[p.i]; (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			cmd = c
			p.i++
		} else if cmd == 0 {
			return nil, fmt.Errorf("command expected in path data")
		}
		for {
			rel := cmd >= 'a'
			C := cmd &^ 0x20
			pt := func() (geom.Vec, error) {
				x, err := p.number()
				if err != nil {
					return geom.Vec{}, err
				}
				y, err := p.number()
				if err != nil {
					return geom.Vec{}, err
				}
				if rel {
					return geom.Vec{X: cur.X + x, Y: cur.Y + y}, nil
				}
				return geom.Vec{X: x, Y: y}, nil
			}
			var pts [3]geom.Vec
			points := func(n int) error {
				for i := 0; i < n; i++ {
					v, err := pt()
					if err != nil {
						return err
					}
					pts[i] = v
				}
				return nil
			}
			var nc, nq *geom.Vec
			switch C {
			case 'M':
				if err := points(1); err != nil {
					return nil, err
				}
				cur = pts[0]
				begin(cur)
				// further pairs are lines
				if rel {
					cmd = 'l'
				} else {
					cmd = 'L'
				}
			case 'L':
				if err := points(1); err != nil {
					return nil, err
				}
				seg(Seg{Op: 'L', P: pts[0]})
			case 'H', 'V':
				v, err := p.number()
				if err != nil {
					return nil, err
				}
				q := cur
				if C == 'H' {
					q.X = v
					if rel {
						q.X = cur.X + v
					}
				} else {
					q.Y = v
					if rel {
						q.Y = cur.Y + v
					}
				}
				seg(Seg{Op: 'L', P: q})
			case 'C':
				if err := points(3); err != nil {
					return nil, err
				}
				seg(Seg{Op: 'C', C1: pts[0], C2: pts[1], P: pts[2]})
				c2 := pts[1]
				nc = &c2
			case 'S':
				c1 := cur
				if lastC != nil {
					c1 = geom.Vec{X: 2*cur.X - lastC.X, Y: 2*cur.Y - lastC.Y}
				}
				if err := points(2); err != nil {
					return nil, err
				}
				seg(Seg{Op: 'C', C1: c1, C2: pts[0], P: pts[1]})
				c2 := pts[0]
				nc = &c2
			case 'Q':
				if err := points(2); err != nil {
					return nil, err
				}
				seg(Seg{Op: 'Q', C1: pts[0], P: pts[1]})
				c := pts[0]
				nq = &c
			case 'T':
				c := cur
				if lastQ != nil {
					c = geom.Vec{X: 2*cur.X - lastQ.X, Y: 2*cur.Y - lastQ.Y}
				}
				if err := points(1); err != nil {
					return nil, err
				}
				seg(Seg{Op: 'Q', C1: c, P: pts[0]})
				nq = &c
			case 'A':
				var a [3]float64
				for i := range a {
					v, err := p.number()
					if err != nil {
						return nil, err
					}
					a[i] = v
				}
				large, err := p.flag()
				if err != nil {
					return nil, err
				}
				sweep, err := p.flag()
				if err != nil {
					return nil, err
				}
				if err := points(1); err != nil {
					return nil, err
				}
				for _, s := range arcToCubics(cur, a[0], a[1], a[2], large, sweep, pts[0]) {
					seg(s)
				}
			case 'Z':
				if sub != nil {
					sub.Closed = true
					cur = start
					sub = nil
				}
			default:
				return nil, fmt.Errorf("unknown path command %c", cmd)
			}
			lastC, lastQ = nc, nq
			if C == 'Z' || !p.more() {
				break
			}
		}
	}
	res := make([]Sub, len(subs))
	for i, s := range subs {
		res[i] = *s
	}
	return res, nil
}

// arcToCubics converts an elliptic arc (SVG endpoint parameters) into cubic
// curves of at most 90 degrees.
func arcToCubics(p0 geom.Vec, rx, ry, rot float64, large, sweep bool, p geom.Vec) []Seg {
	if p0 == p {
		return nil
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	if rx == 0 || ry == 0 {
		return []Seg{{Op: 'L', P: p}}
	}
	phi := rot * math.Pi / 180
	cp, sp := math.Cos(phi), math.Sin(phi)
	dx, dy := (p0.X-p.X)/2, (p0.Y-p.Y)/2
	x1, y1 := cp*dx+sp*dy, -sp*dx+cp*dy
	if l := x1*x1/(rx*rx) + y1*y1/(ry*ry); l > 1 {
		rx *= math.Sqrt(l)
		ry *= math.Sqrt(l)
	}
	n := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	k := math.Sqrt(math.Max(0, n/den))
	if large == sweep {
		k = -k
	}
	cx1, cy1 := k*rx*y1/ry, -k*ry*x1/rx
	cx, cy := cp*cx1-sp*cy1+(p0.X+p.X)/2, sp*cx1+cp*cy1+(p0.Y+p.Y)/2
	ang := func(ux, uy, vx, vy float64) float64 { return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy) }
	t1 := ang(1, 0, (x1-cx1)/rx, (y1-cy1)/ry)
	dt := ang((x1-cx1)/rx, (y1-cy1)/ry, (-x1-cx1)/rx, (-y1-cy1)/ry)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	}
	if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	cnt := int(math.Max(1, math.Ceil(math.Abs(dt)/(math.Pi/2)-1e-9)))
	h := dt / float64(cnt)
	kk := 4.0 / 3 * math.Tan(h/4)
	at := func(t float64) geom.Vec {
		return geom.Vec{X: cx + rx*math.Cos(t)*cp - ry*math.Sin(t)*sp, Y: cy + rx*math.Cos(t)*sp + ry*math.Sin(t)*cp}
	}
	der := func(t float64) geom.Vec {
		return geom.Vec{X: -rx*math.Sin(t)*cp - ry*math.Cos(t)*sp, Y: -rx*math.Sin(t)*sp + ry*math.Cos(t)*cp}
	}
	var res []Seg
	for i := 0; i < cnt; i++ {
		a := t1 + float64(i)*h
		b := a + h
		pa, pb, da, db := at(a), at(b), der(a), der(b)
		if i == cnt-1 {
			pb = p
		}
		res = append(res, Seg{Op: 'C',
			C1: geom.Vec{X: pa.X + kk*da.X, Y: pa.Y + kk*da.Y},
			C2: geom.Vec{X: pb.X - kk*db.X, Y: pb.Y - kk*db.Y}, P: pb})
	}
	return res
}

// the outlines of the basic shapes as subpaths

func ellipseSubs(cx, cy, rx, ry float64) []Sub {
	if rx <= 0 || ry <= 0 {
		return nil
	}
	const k = 0.5522847498
	pt := func(x, y float64) geom.Vec { return geom.Vec{X: cx + x, Y: cy + y} }
	return []Sub{{Start: pt(rx, 0), Closed: true, Segs: []Seg{
		{Op: 'C', C1: pt(rx, k*ry), C2: pt(k*rx, ry), P: pt(0, ry)},
		{Op: 'C', C1: pt(-k*rx, ry), C2: pt(-rx, k*ry), P: pt(-rx, 0)},
		{Op: 'C', C1: pt(-rx, -k*ry), C2: pt(-k*rx, -ry), P: pt(0, -ry)},
		{Op: 'C', C1: pt(k*rx, -ry), C2: pt(rx, -k*ry), P: pt(rx, 0)},
	}}}
}

func rectSubs(a map[string]string) []Sub {
	x, y, w, h := num(a["x"], 0), num(a["y"], 0), num(a["width"], 0), num(a["height"], 0)
	if w <= 0 || h <= 0 {
		return nil
	}
	rx, ry := num(a["rx"], -1), num(a["ry"], -1)
	switch {
	case rx < 0 && ry < 0:
		rx, ry = 0, 0
	case rx < 0:
		rx = ry
	case ry < 0:
		ry = rx
	}
	rx, ry = math.Min(rx, w/2), math.Min(ry, h/2)
	if rx <= 0 || ry <= 0 {
		return []Sub{{Start: geom.Vec{X: x, Y: y}, Closed: true, Segs: []Seg{
			{Op: 'L', P: geom.Vec{X: x + w, Y: y}}, {Op: 'L', P: geom.Vec{X: x + w, Y: y + h}}, {Op: 'L', P: geom.Vec{X: x, Y: y + h}}}}}
	}
	f := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
	d := "M" + f(x+rx) + " " + f(y) + "H" + f(x+w-rx) + "A" + f(rx) + " " + f(ry) + " 0 0 1 " + f(x+w) + " " + f(y+ry) +
		"V" + f(y+h-ry) + "A" + f(rx) + " " + f(ry) + " 0 0 1 " + f(x+w-rx) + " " + f(y+h) +
		"H" + f(x+rx) + "A" + f(rx) + " " + f(ry) + " 0 0 1 " + f(x) + " " + f(y+h-ry) +
		"V" + f(y+ry) + "A" + f(rx) + " " + f(ry) + " 0 0 1 " + f(x+rx) + " " + f(y) + "Z"
	subs, _ := parsePath(d)
	return subs
}

func shapeSubs(el *element) []Sub {
	a := el.attrs
	switch el.tag {
	case "path":
		// the valid part of invalid path data is drawn (like browsers)
		subs, _ := parsePath(a["d"])
		return subs
	case "rect":
		return rectSubs(a)
	case "circle":
		r := num(a["r"], 0)
		return ellipseSubs(num(a["cx"], 0), num(a["cy"], 0), r, r)
	case "ellipse":
		return ellipseSubs(num(a["cx"], 0), num(a["cy"], 0), num(a["rx"], 0), num(a["ry"], 0))
	case "line":
		return []Sub{{Start: geom.Vec{X: num(a["x1"], 0), Y: num(a["y1"], 0)}, Segs: []Seg{{Op: 'L', P: geom.Vec{X: num(a["x2"], 0), Y: num(a["y2"], 0)}}}}}
	case "polygon", "polyline":
		n := nums(a["points"])
		var pts []geom.Vec
		for i := 0; i+1 < len(n); i += 2 {
			pts = append(pts, geom.Vec{X: n[i], Y: n[i+1]})
		}
		if len(pts) < 2 {
			return nil
		}
		s := Sub{Start: pts[0], Closed: el.tag == "polygon"}
		for _, p := range pts[1:] {
			s.Segs = append(s.Segs, Seg{Op: 'L', P: p})
		}
		return []Sub{s}
	}
	return nil
}

func mapSub(m matrix, s Sub) Sub {
	r := Sub{Start: m.apply(s.Start), Closed: s.Closed, Segs: make([]Seg, len(s.Segs))}
	for i, g := range s.Segs {
		r.Segs[i] = Seg{Op: g.Op, C1: m.apply(g.C1), C2: m.apply(g.C2), P: m.apply(g.P)}
	}
	return r
}

func subPoints(s Sub) []geom.Vec {
	pts := []geom.Vec{s.Start}
	for _, g := range s.Segs {
		switch g.Op {
		case 'L':
			pts = append(pts, g.P)
		case 'Q':
			pts = append(pts, g.C1, g.P)
		default:
			pts = append(pts, g.C1, g.C2, g.P)
		}
	}
	return pts
}

// Flatten approximates a subpath by a polyline.
func Flatten(s Sub) []geom.Vec {
	pts := []geom.Vec{s.Start}
	cur := s.Start
	for _, g := range s.Segs {
		if g.Op == 'L' {
			pts = append(pts, g.P)
			cur = g.P
			continue
		}
		ctl := []geom.Vec{cur, g.C1, g.C2, g.P}
		if g.Op == 'Q' {
			ctl = []geom.Vec{cur, g.C1, g.P}
		}
		l := 0.0
		for i := 1; i < len(ctl); i++ {
			l += math.Hypot(ctl[i].X-ctl[i-1].X, ctl[i].Y-ctl[i-1].Y)
		}
		n := int(math.Max(4, math.Min(64, math.Ceil(l/3))))
		for k := 1; k <= n; k++ {
			t := float64(k) / float64(n)
			u := 1 - t
			if g.Op == 'Q' {
				pts = append(pts, geom.Vec{
					X: u*u*cur.X + 2*u*t*g.C1.X + t*t*g.P.X,
					Y: u*u*cur.Y + 2*u*t*g.C1.Y + t*t*g.P.Y})
			} else {
				pts = append(pts, geom.Vec{
					X: u*u*u*cur.X + 3*u*u*t*g.C1.X + 3*u*t*t*g.C2.X + t*t*t*g.P.X,
					Y: u*u*u*cur.Y + 3*u*u*t*g.C1.Y + 3*u*t*t*g.C2.Y + t*t*t*g.P.Y})
			}
		}
		cur = g.P
	}
	return pts
}

// clipping by convex windows ////////////////////////////////////////////

// a convex window: its edges as half planes (inside: h(p) >= 0)
type window []func(geom.Vec) float64

func convexHull(pts []geom.Vec) []geom.Vec {
	p := append([]geom.Vec(nil), pts...)
	sortVecs(p)
	cross := func(o, a, b geom.Vec) float64 { return (a.X-o.X)*(b.Y-o.Y) - (a.Y-o.Y)*(b.X-o.X) }
	var lo, up []geom.Vec
	for _, q := range p {
		for len(lo) >= 2 && cross(lo[len(lo)-2], lo[len(lo)-1], q) <= 0 {
			lo = lo[:len(lo)-1]
		}
		lo = append(lo, q)
	}
	for i := len(p) - 1; i >= 0; i-- {
		q := p[i]
		for len(up) >= 2 && cross(up[len(up)-2], up[len(up)-1], q) <= 0 {
			up = up[:len(up)-1]
		}
		up = append(up, q)
	}
	if len(lo) == 0 {
		return nil
	}
	return append(lo[:len(lo)-1], up[:len(up)-1]...)
}

func sortVecs(p []geom.Vec) {
	// insertion sort is too slow for large clip paths: a simple merge sort
	if len(p) < 2 {
		return
	}
	m := len(p) / 2
	a, b := append([]geom.Vec(nil), p[:m]...), append([]geom.Vec(nil), p[m:]...)
	sortVecs(a)
	sortVecs(b)
	less := func(u, v geom.Vec) bool { return u.X < v.X || (u.X == v.X && u.Y < v.Y) }
	i, j := 0, 0
	for k := range p {
		if j >= len(b) || (i < len(a) && !less(b[j], a[i])) {
			p[k] = a[i]
			i++
		} else {
			p[k] = b[j]
			j++
		}
	}
}

func newWindow(pts []geom.Vec) window {
	hull := convexHull(pts)
	if len(hull) < 3 {
		return nil
	}
	res := make(window, len(hull))
	for i := range hull {
		a, b := hull[i], hull[(i+1)%len(hull)]
		res[i] = func(p geom.Vec) float64 { return (b.X-a.X)*(p.Y-a.Y) - (b.Y-a.Y)*(p.X-a.X) }
	}
	return res
}

const eps = 0.01

func (w window) inside(p geom.Vec) bool {
	for _, h := range w {
		if h(p) < -eps {
			return false
		}
	}
	return true
}

func lerp(a, b geom.Vec, t float64) geom.Vec {
	return geom.Vec{X: a.X + t*(b.X-a.X), Y: a.Y + t*(b.Y-a.Y)}
}

func clipPolygon(pts []geom.Vec, w window) []geom.Vec {
	for _, h := range w {
		var out []geom.Vec
		for i := range pts {
			a, b := pts[i], pts[(i+1)%len(pts)]
			ha, hb := h(a), h(b)
			if ha >= 0 {
				out = append(out, a)
			}
			if (ha >= 0) != (hb >= 0) {
				out = append(out, lerp(a, b, ha/(ha-hb)))
			}
		}
		pts = out
		if len(pts) < 3 {
			return nil
		}
	}
	return pts
}

func clipPolyline(pts []geom.Vec, w window) [][]geom.Vec {
	var runs [][]geom.Vec
	var run []geom.Vec
	flush := func() {
		if len(run) > 1 {
			runs = append(runs, run)
		}
		run = nil
	}
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		t0, t1, ok := 0.0, 1.0, true
		for _, h := range w {
			ha, hb := h(a), h(b)
			if ha < 0 && hb < 0 {
				ok = false
				break
			}
			if ha < 0 {
				t0 = math.Max(t0, ha/(ha-hb))
			} else if hb < 0 {
				t1 = math.Min(t1, ha/(ha-hb))
			}
		}
		if !ok || t0 >= t1 {
			flush()
			continue
		}
		if run == nil || t0 > 0 {
			flush()
			run = []geom.Vec{lerp(a, b, t0)}
		}
		run = append(run, lerp(a, b, t1))
		if t1 < 1 {
			flush()
		}
	}
	flush()
	return runs
}

func polySub(pts []geom.Vec, closed bool) Sub {
	s := Sub{Start: pts[0], Closed: closed}
	for _, p := range pts[1:] {
		s.Segs = append(s.Segs, Seg{Op: 'L', P: p})
	}
	return s
}

// clipSubs clips subpaths: kept if inside, else flattened and clipped (as
// polygons for fills, as polylines for strokes).
func clipSubs(subs []Sub, windows []window, filled bool) []Sub {
	var res []Sub
	for _, s := range subs {
		in := true
		for _, w := range windows {
			for _, p := range subPoints(s) {
				if !w.inside(p) {
					in = false
					break
				}
			}
		}
		if in {
			res = append(res, s)
			continue
		}
		flat := Flatten(s)
		if filled {
			for _, w := range windows {
				flat = clipPolygon(flat, w)
			}
			if len(flat) >= 3 {
				res = append(res, polySub(flat, true))
			}
			continue
		}
		if s.Closed {
			flat = append(flat, s.Start)
		}
		runs := [][]geom.Vec{flat}
		for _, w := range windows {
			var next [][]geom.Vec
			for _, r := range runs {
				next = append(next, clipPolyline(r, w)...)
			}
			runs = next
		}
		for _, r := range runs {
			res = append(res, polySub(r, false))
		}
	}
	return res
}

// colors ////////////////////////////////////////////////////////////////

var colorNames = map[string]string{
	"black": "#000000", "white": "#ffffff", "red": "#ff0000", "green": "#008000", "blue": "#0000ff", "yellow": "#ffff00",
	"gray": "#808080", "grey": "#808080", "navy": "#000080", "gold": "#ffd700", "silver": "#c0c0c0", "maroon": "#800000",
	"orange": "#ffa500", "purple": "#800080", "lime": "#00ff00", "aqua": "#00ffff", "teal": "#008080", "olive": "#808000",
}

var (
	hex3Re = regexp.MustCompile(`^#([0-9a-f])([0-9a-f])([0-9a-f])$`)
	hex6Re = regexp.MustCompile(`^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$`)
	rgbRe  = regexp.MustCompile(`^rgb\(([^)]*)\)$`)
)

func rgb(c string) ([3]float64, bool) {
	c = strings.ToLower(strings.TrimSpace(c))
	if n, ok := colorNames[c]; ok {
		c = n
	}
	h := func(s string) float64 { v, _ := strconv.ParseUint(s, 16, 8); return float64(v) }
	if m := hex3Re.FindStringSubmatch(c); m != nil {
		return [3]float64{h(m[1] + m[1]), h(m[2] + m[2]), h(m[3] + m[3])}, true
	}
	if m := hex6Re.FindStringSubmatch(c); m != nil {
		return [3]float64{h(m[1]), h(m[2]), h(m[3])}, true
	}
	if m := rgbRe.FindStringSubmatch(c); m != nil {
		if v := nums(m[1]); len(v) >= 3 {
			return [3]float64{v[0], v[1], v[2]}, true
		}
	}
	return [3]float64{}, false
}

func hexColor(c [3]float64) string {
	var b strings.Builder
	b.WriteByte('#')
	for _, v := range c {
		fmt.Fprintf(&b, "%02x", int(math.Round(math.Max(0, math.Min(255, v)))))
	}
	return b.String()
}

var urlRe = regexp.MustCompile(`^url\(\s*#([^)\s]+)\s*\)`)

// paint resolves a fill or stroke: "" for none.
func (img *Image) paint(v string, st style) string {
	switch v {
	case "", "none", "transparent":
		return ""
	case "currentColor":
		v = st["color"]
		if v == "" {
			v = "black"
		}
	}
	if m := urlRe.FindStringSubmatch(v); m != nil {
		stops := img.gradientStops(img.ids[m[1]])
		var sum [3]float64
		n := 0
		for _, s := range stops {
			if c, ok := rgb(s); ok {
				for i := range sum {
					sum[i] += c[i]
				}
				n++
			}
		}
		if n == 0 {
			if len(stops) > 0 {
				return stops[0]
			}
			return ""
		}
		for i := range sum {
			sum[i] /= float64(n)
		}
		return hexColor(sum)
	}
	if c, ok := rgb(v); ok {
		return hexColor(c)
	}
	return v
}

func (img *Image) gradientStops(g *element) []string {
	for i := 0; g != nil && i < 10; i++ {
		var stops []string
		for _, c := range g.children {
			if c.tag == "stop" {
				s := c.attrs["stop-color"]
				if s == "" {
					s = "black"
				}
				stops = append(stops, s)
			}
		}
		if len(stops) > 0 {
			return stops
		}
		g = img.ref(g)
	}
	return nil
}

// ref returns the element referred to by href.
func (img *Image) ref(el *element) *element {
	h := el.attrs["href"]
	if !strings.HasPrefix(h, "#") {
		return nil
	}
	return img.ids[h[1:]]
}

// conversion ////////////////////////////////////////////////////////////

type style map[string]string

var inherited = []string{"fill", "stroke", "stroke-width", "fill-rule", "fill-opacity", "stroke-opacity", "stroke-linecap", "stroke-linejoin", "color"}

var skipped = map[string]bool{
	"defs": true, "clipPath": true, "linearGradient": true, "radialGradient": true, "marker": true, "symbol": true,
	"title": true, "desc": true, "metadata": true, "mask": true, "pattern": true, "style": true, "text": true,
	"image": true, "filter": true, "script": true, "foreignObject": true,
}

func styleOf(el *element, parent style) style {
	st := style{}
	for _, k := range inherited {
		if v, ok := el.attrs[k]; ok && v != "inherit" {
			st[k] = v
		} else if v, ok := parent[k]; ok {
			st[k] = v
		}
	}
	// the opacity of groups is approximated by the opacity of their parts
	op := num(parent["opacity"], 1) * num(el.attrs["opacity"], 1)
	st["opacity"] = strconv.FormatFloat(op, 'g', -1, 64)
	for _, k := range []string{"marker-start", "marker-mid", "marker-end"} {
		if v := el.attrs[k]; v != "" {
			st[k] = v
		}
	}
	return st
}

type converter struct {
	img   *Image
	parts []Part
	depth int
}

// Paths returns the parts of the image cropped to win (in the coordinates
// of the image, like its ViewBox).
func (img *Image) Paths(win geom.Rect) []Part {
	c := &converter{img: img}
	frame := newWindow([]geom.Vec{win.Min, {X: win.Max.X, Y: win.Min.Y}, win.Max, {X: win.Min.X, Y: win.Max.Y}})
	st := styleOf(img.root, style{})
	for _, ch := range img.root.children {
		c.walk(ch, identity, st, []window{frame})
	}
	return c.parts
}

func (c *converter) clipWindow(ref string, ctm matrix) window {
	cp := c.img.ids[ref]
	if cp == nil {
		return nil
	}
	var pts []geom.Vec
	var collect func(el *element, m matrix, depth int)
	collect = func(el *element, m matrix, depth int) {
		if depth > 20 {
			return
		}
		mm := m.mul(parseTransform(el.attrs["transform"]))
		if el.tag == "use" {
			if r := c.img.ref(el); r != nil {
				collect(r, mm.mul(translate(num(el.attrs["x"], 0), num(el.attrs["y"], 0))), depth+1)
			}
			return
		}
		for _, s := range shapeSubs(el) {
			pts = append(pts, Flatten(mapSub(mm, s))...)
		}
		for _, ch := range el.children {
			collect(ch, mm, depth+1)
		}
	}
	for _, ch := range cp.children {
		collect(ch, ctm, 0)
	}
	return newWindow(pts)
}

func (c *converter) emit(subs []Sub, ctm matrix, st style, windows []window) {
	det := math.Abs(ctm[0]*ctm[3] - ctm[1]*ctm[2])
	fv, ok := st["fill"]
	if !ok {
		fv = "black"
	}
	fill := c.img.paint(fv, st)
	stroke := c.img.paint(st["stroke"], st)
	var tsubs []Sub
	for _, s := range subs {
		// without degenerate subpaths (a move only)
		if len(s.Segs) > 0 {
			tsubs = append(tsubs, mapSub(ctm, s))
		}
	}
	op := num(st["opacity"], 1)
	if fill != "" {
		closed := make([]Sub, len(tsubs))
		for i, s := range tsubs {
			s.Closed = true
			closed[i] = s
		}
		if fs := clipSubs(closed, windows, true); len(fs) > 0 {
			c.parts = append(c.parts, Part{Subs: fs, Fill: &Paint{Color: fill, Opacity: num(st["fill-opacity"], 1) * op}, Rule: st["fill-rule"]})
		}
	}
	if stroke != "" {
		w := num(st["stroke-width"], 1) * math.Sqrt(det)
		if ss := clipSubs(tsubs, windows, false); len(ss) > 0 && w > 0 {
			c.parts = append(c.parts, Part{Subs: ss, Stroke: &Paint{Color: stroke, Opacity: num(st["stroke-opacity"], 1) * op},
				Width: w, Cap: st["stroke-linecap"], Join: st["stroke-linejoin"]})
		}
	}
	// markers at the vertices
	for _, mk := range []struct{ key, which string }{{"marker-start", "start"}, {"marker-mid", "mid"}, {"marker-end", "end"}} {
		m := urlRe.FindStringSubmatch(st[mk.key])
		if m == nil {
			continue
		}
		marker := c.img.ids[m[1]]
		if marker == nil {
			continue
		}
		var verts []geom.Vec
		for _, s := range subs {
			verts = append(verts, s.Start)
			for _, g := range s.Segs {
				verts = append(verts, g.P)
			}
		}
		if len(verts) == 0 {
			continue
		}
		switch mk.which {
		case "start":
			verts = verts[:1]
		case "end":
			verts = verts[len(verts)-1:]
		default:
			if len(verts) < 3 {
				continue
			}
			verts = verts[1 : len(verts)-1]
		}
		sw := 1.0
		if u := marker.attrs["markerUnits"]; u == "" || u == "strokeWidth" {
			sw = num(st["stroke-width"], 1)
		}
		for _, v := range verts {
			mm := ctm.mul(translate(v.X, v.Y)).mul(scale(sw, sw)).mul(translate(-num(marker.attrs["refX"], 0), -num(marker.attrs["refY"], 0)))
			for _, ch := range marker.children {
				c.walk(ch, mm, styleOf(marker, style{}), windows)
			}
		}
	}
}

func (c *converter) walk(el *element, ctm matrix, parent style, windows []window) {
	if skipped[el.tag] || el.attrs["display"] == "none" || el.attrs["visibility"] == "hidden" {
		return
	}
	c.depth++
	defer func() { c.depth-- }()
	if c.depth > 50 {
		return // cyclic references
	}
	st := styleOf(el, parent)
	m := ctm.mul(parseTransform(el.attrs["transform"]))
	if r := urlRe.FindStringSubmatch(el.attrs["clip-path"]); r != nil {
		if w := c.clipWindow(r[1], m); w != nil {
			windows = append(append([]window(nil), windows...), w)
		}
	}
	switch el.tag {
	case "svg", "g", "a", "switch":
		if el.tag == "svg" && el != c.img.root {
			m = m.mul(translate(num(el.attrs["x"], 0), num(el.attrs["y"], 0)))
		}
		for _, ch := range el.children {
			c.walk(ch, m, st, windows)
		}
	case "use":
		r := c.img.ref(el)
		if r == nil {
			return
		}
		m = m.mul(translate(num(el.attrs["x"], 0), num(el.attrs["y"], 0)))
		if r.tag == "symbol" {
			rs := styleOf(r, st)
			for _, ch := range r.children {
				c.walk(ch, m, rs, windows)
			}
		} else {
			c.walk(r, m, st, windows)
		}
	default:
		if subs := shapeSubs(el); len(subs) > 0 {
			c.emit(subs, m, st, windows)
		}
	}
}

// Rect returns the rectangle from (x0,y0) to (x1,y1).
func Rect(x0, y0, x1, y1 float64) geom.Rect { return rect(x0, y0, x1, y1) }
