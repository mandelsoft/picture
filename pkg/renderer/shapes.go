package renderer

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/datauri"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// stroked reports whether the element has a stroke by default.
func (n *node) stroked() bool {
	return n.typ != "text" && n.typ != "image" && n.typ != "curvedtext"
}

// finishOutline applies the sector and the open edges to the outline of a
// shape.
func (n *node) finishOutline(ellipse bool) error {
	el := n.el
	if el.Sector != nil {
		// open edges of sectors are its parts (arc, inner, rays, chord)
		return n.sector(ellipse)
	}
	if len(el.OpenEdges) > 0 {
		return n.openEdges()
	}
	return nil
}

// sector cuts the outline to a sector.
func (n *node) sector(ellipse bool) error {
	sec := n.el.Sector
	c := n.lc
	if sec.Center != "" {
		p, err := n.localAnchor(sec.Center)
		if err != nil {
			return fmt.Errorf("%s: sector: %w", n, err)
		}
		c = p
	}
	a0, a1 := sec.From.Degrees(), sec.To.Degrees()
	for a1 <= a0 {
		a1 += 360
	}
	for a1-a0 > 360 {
		a1 -= 360
	}
	inner := 0.0
	if sec.Inner != nil {
		inner = *sec.Inner
		if inner < 0 || inner >= 1 {
			return fmt.Errorf("%s: sector: inner must be in [0,1)", n)
		}
	}
	full := a1-a0 >= 360-1e-9
	chord := sec.Chord != nil && *sec.Chord
	if chord && inner > 0 {
		return fmt.Errorf("%s: sector: chord is not possible with inner", n)
	}
	open, err := n.sectorOpen(inner, chord, full)
	if err != nil {
		return err
	}
	if full && inner == 0 {
		return nil
	}
	if ellipse && c.Dist(geom.Vec{}) < 1e-9 && !full {
		rx, ry := n.w/2, n.h/2
		p := &geom.Path{Closed: true}
		at := func(a, k float64) geom.Vec {
			d := geom.Dir(a)
			return d.Mul(k / math.Sqrt(d.X*d.X/(rx*rx)+d.Y*d.Y/(ry*ry)))
		}
		p.MoveTo(at(a0, 1))
		p.EllipseArc(c, rx, ry, a0, a1)
		switch {
		case inner > 0:
			p.LineTo(at(a1, inner))
			p.EllipseArc(c, rx*inner, ry*inner, a1, a0)
		case !chord:
			p.LineTo(c)
		}
		p.Close()
		n.outline = p
		n.verts = []geom.Vec{at(a0, 1), at(a1, 1)}
		if inner == 0 && !chord {
			n.verts = append(n.verts, c)
		}
		if open != nil {
			n.strokeRuns = sectorRuns(open, inner, chord,
				func(q *geom.Path) { q.EllipseArc(c, rx, ry, a0, a1) },
				func(q *geom.Path) { q.EllipseArc(c, rx*inner, ry*inner, a1, a0) },
				at(a0, 1), at(a1, 1), at(a1, inner), at(a0, inner), c)
		}
		return nil
	}
	// other shapes: the outline sampled in the directions seen from the
	// center (the shape must be star shaped seen from the center)
	flat := n.outline.Flat
	angles := []float64{}
	for a := a0; a < a1; a += 2 {
		angles = append(angles, a)
	}
	angles = append(angles, a1)
	for _, v := range flat {
		a := v.Sub(c).Angle()
		for a < a0 {
			a += 360
		}
		if a < a1 {
			angles = append(angles, a)
		}
	}
	sort.Float64s(angles)
	var outer []geom.Vec
	for _, a := range angles {
		d := geom.Dir(a)
		if t, ok := geom.RayHit(c, d, flat, true); ok {
			outer = append(outer, c.Add(d.Mul(t)))
		}
	}
	if len(outer) < 2 {
		return fmt.Errorf("%s: sector: the center is outside of the shape", n)
	}
	var pts []geom.Vec
	polyline := func(ps []geom.Vec) func(*geom.Path) {
		return func(q *geom.Path) {
			for _, v := range ps[1:] {
				q.LineTo(v)
			}
		}
	}
	innerPts := func() []geom.Vec {
		in := make([]geom.Vec, len(outer))
		for i, q := range outer {
			in[len(outer)-1-i] = c.Add(q.Sub(c).Mul(inner))
		}
		return in
	}
	if open != nil && !full {
		in := innerPts()
		var inStart, inEnd geom.Vec
		if inner > 0 {
			inStart, inEnd = in[0], in[len(in)-1]
		}
		n.strokeRuns = sectorRuns(open, inner, chord, polyline(outer), polyline(in),
			outer[0], outer[len(outer)-1], inStart, inEnd, c)
	}
	switch {
	case full:
		// ring: outer and inner outline
		p := geom.Polygon(outer, true, nil)
		in := make([]geom.Vec, len(outer))
		for i, q := range outer {
			in[len(outer)-1-i] = c.Add(q.Sub(c).Mul(inner))
		}
		n.outline = geom.Join(p, geom.Polygon(in, true, nil))
		return nil
	case inner > 0:
		pts = append(pts, outer...)
		for i := len(outer) - 1; i >= 0; i-- {
			pts = append(pts, c.Add(outer[i].Sub(c).Mul(inner)))
		}
		n.verts = []geom.Vec{outer[0], outer[len(outer)-1], c.Add(outer[len(outer)-1].Sub(c).Mul(inner)), c.Add(outer[0].Sub(c).Mul(inner))}
	case chord:
		pts = outer
		n.verts = []geom.Vec{outer[0], outer[len(outer)-1]}
	default:
		pts = append([]geom.Vec{c}, outer...)
		n.verts = []geom.Vec{c, outer[0], outer[len(outer)-1]}
	}
	n.outline = geom.Polygon(pts, true, nil)
	return nil
}

// sectorOpen returns the open parts of a sector (openEdges: arc, inner,
// rays, chord), nil without open edges.
func (n *node) sectorOpen(inner float64, chord, full bool) (map[string]bool, error) {
	if len(n.el.OpenEdges) == 0 {
		return nil, nil
	}
	if full {
		return nil, fmt.Errorf("%s: openEdges: not possible for full sectors (rings)", n)
	}
	res := map[string]bool{}
	for _, e := range n.el.OpenEdges {
		e = strings.ToLower(strings.TrimSpace(e))
		switch {
		case e == "arc":
		case e == "inner" && inner > 0:
		case e == "rays" && !chord:
		case e == "chord" && chord:
		default:
			return nil, fmt.Errorf("%s: openEdges: invalid part %q of the sector (use arc, rays, chord with chord: true, inner with inner)", n, e)
		}
		res[e] = true
	}
	return res, nil
}

// sectorRuns returns the stroked parts of a sector with open parts: the
// parts around the outline (the arc from p0 to p1, then the rays and the
// inner arc from i1 to i0, or the chord, or the rays through the center c),
// consecutive ones joined.
func sectorRuns(open map[string]bool, inner float64, chord bool, arc, innerArc func(*geom.Path), p0, p1, i1, i0, c geom.Vec) *geom.Path {
	type part struct {
		name     string
		from, to geom.Vec
		draw     func(*geom.Path)
	}
	line := func(v geom.Vec) func(*geom.Path) { return func(q *geom.Path) { q.LineTo(v) } }
	parts := []part{{"arc", p0, p1, arc}}
	switch {
	case inner > 0:
		parts = append(parts, part{"rays", p1, i1, line(i1)}, part{"inner", i1, i0, innerArc}, part{"rays", i0, p0, line(p0)})
	case chord:
		parts = append(parts, part{"chord", p1, p0, line(p0)})
	default:
		parts = append(parts, part{"rays", p1, c, line(c)}, part{"rays", c, p0, line(p0)})
	}
	first := -1
	for i, p := range parts {
		if open[p.name] {
			first = i
			break
		}
	}
	if first < 0 {
		return nil
	}
	var runs []*geom.Path
	var cur *geom.Path
	for k := 1; k <= len(parts); k++ {
		p := parts[(first+k)%len(parts)]
		if open[p.name] {
			if cur != nil {
				runs = append(runs, cur)
				cur = nil
			}
			continue
		}
		if cur == nil {
			cur = &geom.Path{}
			cur.MoveTo(p.from)
		}
		p.draw(cur)
	}
	if cur != nil {
		runs = append(runs, cur)
	}
	return geom.Join(runs...)
}

// openEdges computes the stroked edges of a polygonal shape with open
// edges: the drawn stroke is the chain of the other edges.
func (n *node) openEdges() error {
	if n.verts == nil || n.el.Smooth != nil && *n.el.Smooth || n.typ == "path" {
		return fmt.Errorf("%s: openEdges is only possible for polygonal shapes", n)
	}
	cnt := len(n.verts)
	open := make([]bool, cnt)
	for _, sel := range n.el.OpenEdges {
		sel = strings.ToLower(strings.TrimSpace(sel))
		if i, err := strconv.Atoi(sel); err == nil {
			if i < 1 || i > cnt {
				return fmt.Errorf("%s: openEdges: edge %d out of range (1..%d)", n, i, cnt)
			}
			open[i-1] = true
			continue
		}
		d, ok := compass[sel]
		if !ok || d.IsZero() {
			return fmt.Errorf("%s: openEdges: invalid edge %q (use a compass direction or an edge number)", n, sel)
		}
		dir := geom.Vec{X: d.X * n.w / 2, Y: d.Y * n.h / 2}.Norm()
		best, bestDot := -1, -2.0
		for i := range n.verts {
			m := n.verts[i].Lerp(n.verts[(i+1)%cnt], 0.5).Sub(n.lc)
			if dot := m.Norm().Dot(dir); dot > bestDot+1e-9 {
				best, bestDot = i, dot
			}
		}
		open[best] = true
	}
	corners, err := n.cornerList(n.verts, true)
	if err != nil {
		return err
	}
	// start after an open edge: the runs of stroked edges
	first := -1
	for i, o := range open {
		if o {
			first = i
			break
		}
	}
	var runs []*geom.Path
	var chain []geom.Vec
	var cs []geom.Corner
	flush := func() {
		if len(chain) >= 2 {
			if cs != nil {
				cs[0], cs[len(cs)-1] = geom.Corner{}, geom.Corner{}
			}
			runs = append(runs, geom.Polygon(chain, false, cs))
		}
		chain, cs = nil, nil
	}
	for k := 1; k <= cnt; k++ {
		i := (first + k) % cnt // edge i from vertex i to i+1
		if open[i] {
			flush()
			continue
		}
		if len(chain) == 0 {
			chain = append(chain, n.verts[i])
			if corners != nil {
				cs = append(cs, corners[i])
			}
		}
		j := (i + 1) % cnt
		chain = append(chain, n.verts[j])
		if corners != nil {
			cs = append(cs, corners[j])
		}
	}
	flush()
	n.strokeRuns = geom.Join(runs...)
	return nil
}

// imageData is the loaded image of an image element.
type imageData struct {
	data []byte
	mime string
	w, h float64 // natural size (pixels)
}

func (d *imageData) uri() string {
	return "data:" + d.mime + ";base64," + base64.StdEncoding.EncodeToString(d.data)
}

var (
	svgSizeExp    = regexp.MustCompile(`<svg[^>]*?\swidth="([0-9.]+)(px)?"[^>]*?\sheight="([0-9.]+)(px)?"`)
	svgViewBoxExp = regexp.MustCompile(`<svg[^>]*?\sviewBox="[-0-9.]+[ ,]+[-0-9.]+[ ,]+([0-9.]+)[ ,]+([0-9.]+)"`)
)

// loadImage loads an image: a file, a data URI or a URL (http, https,
// loaded by spec.URLLoader, which may also return a data URI).
func loadImage(src string) (*imageData, error) {
	var data []byte
	var mime string
	if spec.IsURL(src) {
		if spec.URLLoader == nil {
			return nil, fmt.Errorf("images given by URLs cannot be loaded (no loader)")
		}
		b, err := spec.URLLoader(src)
		if err != nil {
			return nil, err
		}
		data, mime = b, datauri.TypeOf(strings.SplitN(src, "?", 2)[0])
		if datauri.Is(string(b[:min(len(b), 5)])) {
			if data, mime, err = datauri.Decode(string(b)); err != nil {
				return nil, err
			}
		}
	} else if datauri.Is(src) {
		b, m, err := datauri.Decode(src)
		if err != nil {
			return nil, err
		}
		data, mime = b, m
	} else {
		b, err := os.ReadFile(src)
		if err != nil {
			return nil, err
		}
		data, mime = b, datauri.TypeOf(src)
	}
	img := &imageData{data: data, mime: mime}
	if bytes.Contains(data[:min(len(data), 512)], []byte("<svg")) || mime == "image/svg+xml" {
		img.mime = "image/svg+xml"
		if m := svgSizeExp.FindSubmatch(data); m != nil {
			img.w, _ = strconv.ParseFloat(string(m[1]), 64)
			img.h, _ = strconv.ParseFloat(string(m[3]), 64)
		} else if m := svgViewBoxExp.FindSubmatch(data); m != nil {
			img.w, _ = strconv.ParseFloat(string(m[1]), 64)
			img.h, _ = strconv.ParseFloat(string(m[2]), 64)
		}
		if img.w <= 0 || img.h <= 0 {
			img.w, img.h = 100, 100
		}
		return img, nil
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("unknown image format: %w", err)
	}
	img.mime = "image/" + format
	img.w, img.h = float64(cfg.Width), float64(cfg.Height)
	return img, nil
}

// buildImage loads the image of an image element and determines its size.
func (n *node) buildImage() error {
	el := n.el
	if el.Src == "" {
		return fmt.Errorf("%s: an image requires src", n)
	}
	img, err := loadImage(el.Src)
	if err != nil {
		return n.withField("src", func() error { return fmt.Errorf("%s: %w", n, err) })
	}
	switch strings.ToLower(el.Fit) {
	case "", "contain", "cover", "fill":
	default:
		return n.withField("fit", func() error {
			return fmt.Errorf("%s: invalid fit %q (use contain, cover or fill)", n, el.Fit)
		})
	}
	n.image = img
	w, h := img.w, img.h
	switch {
	case el.Size != nil:
		w, h = dims(el, w, h)
	case el.Width != nil && el.Height != nil:
		w, h = el.Width.Value, el.Height.Value
	case el.Width != nil:
		w, h = el.Width.Value, el.Width.Value*img.h/img.w
	case el.Height != nil:
		w, h = el.Height.Value*img.w/img.h, el.Height.Value
	}
	if el.Vector != nil && *el.Vector {
		return n.buildVector(img, w, h)
	}
	n.w, n.h = w, h
	n.verts = rectVerts(w, h)
	return nil
}

// imageRect returns the local rectangle of the drawn image and the
// preserveAspectRatio of SVG.
func (n *node) imageRect() (geom.Rect, string) {
	return n.imageRectOf(geom.Rect{Min: geom.Vec{X: -n.w / 2, Y: -n.h / 2}, Max: geom.Vec{X: n.w / 2, Y: n.h / 2}, Valid: true})
}

// imageRectOf returns the rectangle and the aspect mode of an image drawn
// into a box.
func (n *node) imageRectOf(r geom.Rect) (geom.Rect, string) {
	switch strings.ToLower(n.el.Fit) {
	case "cover":
		return r, "xMidYMid slice"
	case "fill":
		return r, "none"
	}
	return r, "xMidYMid meet"
}
