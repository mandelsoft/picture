package renderer

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
	"github.com/mandelsoft/picture/pkg/svgpath"
)

// buildVector builds an image element with vector: true, an SVG image of
// the size w x h, as group of path elements (see package svgpath): they
// can be warped, pulled and skewed like other shapes. fit places the image
// like an image: contain (centered), cover (cropped) or fill (stretched).
func (n *node) buildVector(img *imageData, w, h float64) error {
	if img.mime != "image/svg+xml" {
		return n.withField("vector", func() error {
			return fmt.Errorf("%s: vector requires an SVG image (not %s)", n, img.mime)
		})
	}
	svg, err := svgpath.Parse(img.data)
	if err != nil {
		return n.withField("src", func() error { return fmt.Errorf("%s: %w", n, err) })
	}
	vb := svg.ViewBox
	vw, vh := vb.Width(), vb.Height()
	c := vb.Min.Lerp(vb.Max, 0.5)
	sx, sy := w/vw, h/vh
	win := vb
	switch strings.ToLower(n.el.Fit) {
	case "fill":
	case "cover":
		s := math.Max(sx, sy)
		sx, sy = s, s
		// the visible part
		hw, hh := w/2/s, h/2/s
		win = svgpath.Rect(c.X-hw, c.Y-hh, c.X+hw, c.Y+hh)
	default:
		s := math.Min(sx, sy)
		sx, sy = s, s
	}
	// the coordinates of the picture: centered, y up
	tr := func(p geom.Vec) geom.Vec { return geom.Vec{X: (p.X - c.X) * sx, Y: -(p.Y - c.Y) * sy} }
	none := true
	box := func(fill *spec.Fill, stroke *spec.Stroke) *spec.Element {
		if fill == nil {
			fill = &spec.Fill{None: &none}
		}
		if stroke == nil {
			stroke = &spec.Stroke{Color: "none"}
		}
		return &spec.Element{Type: "box", Width: &spec.Length{Value: w}, Height: &spec.Length{Value: h}, At: spec.NewPoint(0, 0), Fill: fill, Stroke: stroke}
	}
	// the background (fill of the element) and the size of the group
	els := []*spec.Element{box(n.el.Fill, nil)}
	for _, part := range svg.Paths(win) {
		d := pathData(part.Subs, tr)
		segs, err := parsePathData(d)
		if err != nil {
			return fmt.Errorf("%s: %w", n, err)
		}
		// a path is centered on the bounding box of its curve: at is its
		// center
		var bb geom.Rect
		for _, p := range buildPath(segs, func(p geom.Vec) geom.Vec { return p }).Flat {
			bb.Add(p)
		}
		if !bb.Valid {
			continue
		}
		at := bb.Min.Lerp(bb.Max, 0.5)
		el := &spec.Element{Type: "path", Path: spec.PathData(d), At: spec.NewPoint(at.X, at.Y), Anchor: "c",
			Fill: &spec.Fill{None: &none}, Stroke: &spec.Stroke{Color: "none"}}
		if f := part.Fill; f != nil {
			el.Fill = &spec.Fill{Color: f.Color, Rule: part.Rule}
			if f.Opacity < 1 {
				o := f.Opacity
				el.Fill.Opacity = &o
			}
		}
		if s := part.Stroke; s != nil {
			el.Stroke = &spec.Stroke{Color: s.Color, Width: &spec.Length{Value: part.Width * math.Sqrt(sx*sy)}, Cap: part.Cap, Join: part.Join}
			if s.Opacity < 1 {
				o := s.Opacity
				el.Stroke.Opacity = &o
			}
		}
		els = append(els, el)
	}
	if n.el.Stroke != nil {
		// the frame (stroke of the element)
		els = append(els, box(nil, n.el.Stroke))
	}
	el := *n.el
	el.Type, el.Src, el.Fit, el.Vector = "group", "", "", nil
	el.Width, el.Height, el.Size, el.Fill, el.Stroke = nil, nil, nil, nil, nil
	el.Elements = els
	n.el = &el
	n.typ = "group"
	n.image = nil
	return n.buildContent("image", &spec.ComponentBody{Elements: els}, n.styles, nil)
}

// pathData returns the path data of subpaths, mapped by tr.
func pathData(subs []svgpath.Sub, tr func(geom.Vec) geom.Vec) string {
	var b strings.Builder
	p := func(op string, v geom.Vec) {
		v = tr(v)
		b.WriteString(op)
		b.WriteString(strconv.FormatFloat(math.Round(v.X*1000)/1000, 'f', -1, 64))
		b.WriteByte(' ')
		b.WriteString(strconv.FormatFloat(math.Round(v.Y*1000)/1000, 'f', -1, 64))
	}
	for _, s := range subs {
		p(" M ", s.Start)
		for _, g := range s.Segs {
			switch g.Op {
			case 'L':
				p(" L ", g.P)
			case 'Q':
				p(" Q ", g.C1)
				p(" ", g.P)
			default:
				p(" C ", g.C1)
				p(" ", g.C2)
				p(" ", g.P)
			}
		}
		if s.Closed {
			b.WriteString(" Z")
		}
	}
	return strings.TrimSpace(b.String())
}
