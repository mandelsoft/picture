package pptx

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/renderer"
)

// Lines attached to elements (an anchor or clip mode) become connectors
// attached to the connection sites of their shapes, so that they follow
// the shapes moved in PowerPoint: the end points become connection sites of
// the shapes, for rectangles and ellipses (preset geometries with fixed
// sites) only if they are at one of their sites, for free forms always (a
// site of their own). PowerPoint does not clip: the line keeps ending at
// the site on the outline.

// site is a requested connection site: a line end at a point of a shape.
type site struct {
	shape string
	p     geom.Vec
	// id and idx are the shape id and the index of the site, set when the
	// shape is written (idx -1: no site)
	id, idx int
}

// connection collects the connection sites requested by the lines.
type connection struct {
	sites  []*site
	shapes map[string][]*site
	ends   map[*renderer.Line][2]*site
}

func newConnection(items []renderer.Item) *connection {
	c := &connection{shapes: map[string][]*site{}, ends: map[*renderer.Line][2]*site{}}
	shapes := map[string]bool{}
	var collect func(items []renderer.Item)
	collect = func(items []renderer.Item) {
		for _, it := range items {
			switch v := it.(type) {
			case *renderer.Group:
				collect(v.Items)
			case *renderer.Shape:
				if v.Name != "" && v.Image == nil && v.StrokePath == nil {
					shapes[v.Name] = true
				}
			}
		}
	}
	collect(items)
	var lines func(items []renderer.Item)
	lines = func(items []renderer.Item) {
		for _, it := range items {
			switch v := it.(type) {
			case *renderer.Group:
				lines(v.Items)
			case *renderer.Line:
				if connectorRoute(v) == "" || len(v.Points) < 2 {
					continue
				}
				var ends [2]*site
				for i, name := range []string{v.From, v.To} {
					if name == "" || !shapes[name] {
						continue
					}
					p := v.Points[0]
					if i == 1 {
						p = v.Points[len(v.Points)-1]
					}
					s := &site{shape: name, p: p, idx: -1}
					c.sites = append(c.sites, s)
					c.shapes[name] = append(c.shapes[name], s)
					ends[i] = s
				}
				if ends[0] != nil || ends[1] != nil {
					c.ends[v] = ends
				}
			}
		}
	}
	lines(items)
	return c
}

// connectorRoute returns the kind of connector for a line: straight, bent
// (manhattan with one to three bends), or "" if it cannot be a connector.
func connectorRoute(l *renderer.Line) string {
	if l.Closed {
		return ""
	}
	pts, ok := polyline(l.Path)
	switch {
	case !ok:
		return ""
	case len(pts) == 2:
		return "straight"
	case len(pts) > 5:
		return ""
	}
	for i := 1; i < len(pts); i++ {
		if d := pts[i].Sub(pts[i-1]); math.Abs(d.X) > 1e-6 && math.Abs(d.Y) > 1e-6 {
			return ""
		}
	}
	return "bent"
}

// presetSites returns the connection sites of a preset geometry in the
// box (0,0)-(w,h).
func presetSites(geometry string, w, h float64) []geom.Vec {
	switch geometry {
	case "rect":
		return []geom.Vec{{X: w / 2}, {Y: h / 2}, {X: w / 2, Y: h}, {X: w, Y: h / 2}}
	case "ellipse":
		dx, dy := w/2*math.Cos(math.Pi/4), h/2*math.Sin(math.Pi/4)
		hc, vc := w/2, h/2
		return []geom.Vec{{X: hc}, {X: hc - dx, Y: vc - dy}, {Y: vc}, {X: hc - dx, Y: vc + dy},
			{X: hc, Y: h}, {X: hc + dx, Y: vc + dy}, {X: w, Y: vc}, {X: hc + dx, Y: vc - dy}}
	}
	return nil
}

// sites assigns the connection sites requested for a shape and returns
// the connection site list of a free form (geometry "").
func (w *shapeWriter) sites(name, geometry string, id int, bx box) string {
	if w.conn == nil {
		return ""
	}
	req := w.conn.shapes[name]
	if len(req) == 0 {
		return ""
	}
	var cxn strings.Builder
	n := 0
	tol := 1.5 * w.k
	for _, s := range req {
		q := bx.local(s.p)
		s.id = id
		if geometry != "" {
			for i, p := range presetSites(geometry, float64(bx.w), float64(bx.h)) {
				if p.Dist(q) <= tol {
					s.idx = i
					break
				}
			}
			continue
		}
		// a site of its own, directed away from the center
		d := q.Sub(geom.Vec{X: float64(bx.w) / 2, Y: float64(bx.h) / 2})
		ang := int64(math.Round(math.Mod(math.Atan2(d.Y, d.X)*180/math.Pi+360, 360) * 60000))
		fmt.Fprintf(&cxn, `<a:cxn ang="%d"><a:pos x="%d" y="%d"/></a:cxn>`, ang, int64(math.Round(q.X)), int64(math.Round(q.Y)))
		s.idx = n
		n++
	}
	return cxn.String()
}

// connectorEnds returns the connection of a connector (the children of
// cNvCxnSpPr), resolved after all shapes are written.
func (w *shapeWriter) connectorEnds(l *renderer.Line, p0, p1 geom.Vec) string {
	if w.conn == nil {
		return ""
	}
	ends, ok := w.conn.ends[l]
	if !ok {
		return ""
	}
	res := ""
	for i, s := range ends {
		p := p0
		if i == 1 {
			p = p1
		}
		// the end of the drawn line must be at the site (not shortened
		// for a line end symbol drawn separately)
		if s == nil || s.p.Dist(p) > 0.5 {
			continue
		}
		res += fmt.Sprintf("\x00%d:%d\x00", i, w.conn.index(s))
	}
	return res
}

func (c *connection) index(s *site) int {
	for i, t := range c.sites {
		if t == s {
			return i
		}
	}
	return -1
}

// resolve replaces the connection placeholders with the attachments.
func (c *connection) resolve(xml string) string {
	if c == nil || !strings.Contains(xml, "\x00") {
		return xml
	}
	var b strings.Builder
	for {
		i := strings.IndexByte(xml, 0)
		if i < 0 {
			b.WriteString(xml)
			return b.String()
		}
		b.WriteString(xml[:i])
		xml = xml[i+1:]
		j := strings.IndexByte(xml, 0)
		var end, k int
		fmt.Sscanf(xml[:j], "%d:%d", &end, &k)
		xml = xml[j+1:]
		if k < 0 || k >= len(c.sites) || c.sites[k].idx < 0 || c.sites[k].id == 0 {
			continue
		}
		tag := "a:stCxn"
		if end == 1 {
			tag = "a:endCxn"
		}
		fmt.Fprintf(&b, `<%s id="%d" idx="%d"/>`, tag, c.sites[k].id, c.sites[k].idx)
	}
}

// polyline returns the points of a path of lines only (M L L ...), without
// collinear inner points.
func polyline(path renderer.Path) ([]geom.Vec, bool) {
	if len(path) < 2 || path[0].Op != 'M' {
		return nil, false
	}
	pts := []geom.Vec{path[0].Points[0]}
	for _, s := range path[1:] {
		if s.Op != 'L' {
			return nil, false
		}
		p := s.Points[0]
		if p.Dist(pts[len(pts)-1]) < 1e-9 {
			continue
		}
		if n := len(pts); n >= 2 {
			a, b := pts[n-2], pts[n-1]
			if math.Abs(b.Sub(a).Cross(p.Sub(b))) < 1e-6*b.Sub(a).Len()*p.Sub(b).Len() && b.Sub(a).Dot(p.Sub(b)) > 0 {
				pts[n-1] = p
				continue
			}
		}
		pts = append(pts, p)
	}
	return pts, true
}

// bent describes a bent connector: the preset, its adjust values and the
// transformation of its box.
type bent struct {
	prst         string
	av           string
	x, y, w, h   int64
	rot          int
	flipH, flipV bool
}

// bentConnector maps a manhattan polyline (EMU) with one to three bends
// onto a bent connector of PowerPoint: in its box the connector starts at
// the top left corner horizontally and ends at the bottom right corner
// (the bends can be outside of the box);
// rotations by multiples of 90° and flips map it onto the polyline.
func bentConnector(pts []geom.Vec) (bent, bool) {
	n := len(pts) - 1
	if n < 2 || n > 4 {
		return bent{}, false
	}
	for i := 1; i <= n; i++ {
		d := pts[i].Sub(pts[i-1])
		if math.Abs(d.X) > 0.5 && math.Abs(d.Y) > 0.5 {
			return bent{}, false
		}
	}
	// the box spans from the start to the end (the bends may be outside of
	// it: adjust values beyond 0..100%)
	c := pts[0].Lerp(pts[n], 0.5)
	for _, rot := range []int{0, 90, 180, 270} {
		d := pts[n].Sub(pts[0]).Rotate(float64(rot))
		bw, bh := math.Abs(d.X), math.Abs(d.Y)
		for _, fl := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
			// the points in the local box of the connector
			loc := make([]geom.Vec, len(pts))
			for i, p := range pts {
				q := p.Sub(c).Rotate(float64(rot)) // inverse of the clockwise rotation (y down)
				if fl[0] {
					q.X = -q.X
				}
				if fl[1] {
					q.Y = -q.Y
				}
				loc[i] = q.Add(geom.Vec{X: bw / 2, Y: bh / 2})
			}
			av, ok := bentAdjust(loc, bw, bh)
			if !ok {
				continue
			}
			return bent{
				prst: fmt.Sprintf("bentConnector%d", n), av: av,
				x: int64(math.Round(c.X - bw/2)), y: int64(math.Round(c.Y - bh/2)), w: int64(math.Round(bw)), h: int64(math.Round(bh)),
				rot: rot, flipH: fl[0], flipV: fl[1],
			}, true
		}
	}
	return bent{}, false
}

// bentAdjust checks the local points of a bent connector and returns its
// adjust values.
func bentAdjust(q []geom.Vec, w, h float64) (string, bool) {
	const tol = 1.0
	at := func(p geom.Vec, x, y float64) bool { return math.Abs(p.X-x) <= tol && math.Abs(p.Y-y) <= tol }
	n := len(q) - 1
	if !at(q[0], 0, 0) || !at(q[n], w, h) || math.Abs(q[1].Y) > tol {
		return "", false
	}
	gd := func(name string, v float64) string {
		return fmt.Sprintf(`<a:gd name="%s" fmla="val %d"/>`, name, int64(math.Round(v*100000)))
	}
	switch n {
	case 2:
		return "", at(q[1], w, 0)
	case 3:
		x1 := q[1].X
		if w < tol || !at(q[2], x1, h) {
			return "", false
		}
		return gd("adj1", x1/w), true
	case 4:
		x1, y2 := q[1].X, q[2].Y
		if w < tol || h < tol || !at(q[2], x1, y2) || !at(q[3], w, y2) {
			return "", false
		}
		return gd("adj1", x1/w) + gd("adj2", y2/h), true
	}
	return "", false
}
