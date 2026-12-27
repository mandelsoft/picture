package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Gradients along and across strokes and fades of elements.
//
// SVG has no gradients following a path: a line is drawn in short pieces
// in the color of their position (along) or as nested strokes of
// decreasing width (across). Opacities are drawn as luminance masks of the
// same pieces in gray, so that overlapping pieces do not add up.

var white = color.Color{R: 255, G: 255, B: 255, A: 1}

const (
	modeAlong  = "along"
	modeAcross = "across"
)

// pathMode returns along or across for a gradient of a stroke following
// the line, "" otherwise.
func pathMode(t string) string {
	switch t = strings.ToLower(t); t {
	case modeAlong, modeAcross:
		return t
	}
	return ""
}

// strokeAlong returns the gradient of a stroke following the line, nil if
// there is none.
func strokeAlong(st strokeStyle) *spec.Gradient {
	if st.none || st.paint == nil || st.paint.Gradient == nil || pathMode(st.paint.Gradient.Type) == "" {
		return nil
	}
	return st.paint.Gradient
}

// alongPiece is a piece of a polyline: its points (with an overlap into
// the next piece), its relative position t (middle) and the length of the
// line before it.
type alongPiece struct {
	pts   []geom.Vec
	t     float64
	start float64
	first bool
	last  bool
}

// alongPieces splits a polyline into pieces.
func alongPieces(pts []geom.Vec, closed bool) []alongPiece {
	if closed && len(pts) > 1 {
		pts = append(append([]geom.Vec{}, pts...), pts[0])
	}
	if len(pts) < 2 {
		return nil
	}
	cum := make([]float64, len(pts))
	for i := 1; i < len(pts); i++ {
		cum[i] = cum[i-1] + pts[i].Sub(pts[i-1]).Len()
	}
	total := cum[len(cum)-1]
	if total <= 0 {
		return nil
	}
	cnt := int(math.Ceil(total / 2))
	cnt = max(1, min(cnt, 300))
	at := func(s float64) geom.Vec {
		for i := 1; i < len(pts); i++ {
			if s <= cum[i] || i == len(pts)-1 {
				l := cum[i] - cum[i-1]
				if l <= 0 {
					return pts[i]
				}
				return pts[i-1].Lerp(pts[i], math.Max(0, math.Min(1, (s-cum[i-1])/l)))
			}
		}
		return pts[len(pts)-1]
	}
	between := func(a, b float64) []geom.Vec {
		res := []geom.Vec{at(a)}
		for i, c := range cum {
			if c > a && c < b {
				res = append(res, pts[i])
			}
		}
		return append(res, at(b))
	}
	step := total / float64(cnt)
	var res []alongPiece
	for k := 0; k < cnt; k++ {
		s0, s1 := step*float64(k), step*float64(k+1)
		e := s1
		if k < cnt-1 {
			// overlap into the next piece to cover the joins
			e = math.Min(total, s1+step/2)
		}
		res = append(res, alongPiece{pts: between(s0, e), t: (s0 + s1) / 2 / total, start: s0, first: k == 0, last: k == cnt-1})
	}
	return res
}

// alongT maps a relative position to a gradient offset.
func alongT(t float64, centered bool) float64 {
	if centered {
		return math.Abs(2*t - 1)
	}
	return t
}

// gray returns a gray color with the luminance v (for masks).
func gray(v float64) string {
	return color.Color{R: uint8(math.Round(255 * v)), G: uint8(math.Round(255 * v)), B: uint8(math.Round(255 * v)), A: 1}.Hex()
}

// pathStroke draws a stroke along pts with a gradient along or across it
// (stops: colors and opacities). tr is the transform attribute of the
// paths. It returns a mask for the opacities, "" if all are opaque.
type pathStroke struct {
	r        *renderer
	pts      []geom.Vec
	closed   bool
	tr       string
	st       strokeStyle
	stops    []Stop
	mode     string
	centered bool
	solid    bool // caps in the plain colors of their ends
	// ext0 and ext1 extend the gradient beyond the ends of the line (caps:
	// half the width, heads: up to their tip); cap0 and cap1: the ends
	// draw graded caps
	ext0, ext1 float64
	cap0, cap1 bool
}

// polyLen returns the length of a polyline.
func polyLen(pts []geom.Vec, closed bool) float64 {
	l := 0.0
	for i := 1; i < len(pts); i++ {
		l += pts[i].Dist(pts[i-1])
	}
	if closed && len(pts) > 1 {
		l += pts[0].Dist(pts[len(pts)-1])
	}
	return l
}

// tAt returns the relative position of the length s from the start of
// the line, including the extensions beyond its ends.
func (p pathStroke) tAt(s float64) float64 {
	t := polyLen(p.pts, p.closed) + p.ext0 + p.ext1
	if t <= 0 {
		return 0
	}
	return (s + p.ext0) / t
}

// headExt is a head graded along the line: its base and tip and their
// lengths from the start of the line.
type headExt struct {
	h         *head
	base, tip geom.Vec
	s0, s1    float64
}

// extend sets the extensions of a gradient along an open line beyond its
// ends (caps: half the width, heads: up to their tip) and returns the
// heads to grade.
func (p *pathStroke) extend(heads []*head) []headExt {
	k := len(p.pts) - 1
	if p.mode != modeAlong || p.closed || k < 1 {
		return nil
	}
	p.cap0, p.cap1 = true, true
	if p.solid {
		// the gradient covers the line only, the caps get the plain colors
		// of the ends (ends with heads have none)
		for _, h := range heads {
			if h.symbol == nil {
				if h.atEnd {
					p.cap1 = false
				} else {
					p.cap0 = false
				}
			}
		}
		return nil
	}
	if p.st.cap == "round" || p.st.cap == "square" {
		p.ext0, p.ext1 = p.st.width/2, p.st.width/2
	}
	var res []headExt
	for _, h := range heads {
		if h.symbol != nil {
			continue
		}
		e, d := p.pts[0], p.pts[0].Sub(p.pts[1]).Norm()
		if h.atEnd {
			e, d = p.pts[k], p.pts[k].Sub(p.pts[k-1]).Norm()
		}
		// the extent of the head in the direction of the line
		lo, hi := 0.0, h.tip.Sub(e).Dot(d)
		for _, pl := range h.polys {
			for _, v := range pl.pts {
				lo = math.Min(lo, v.Sub(e).Dot(d))
				hi = math.Max(hi, v.Sub(e).Dot(d))
			}
		}
		if h.circle {
			lo = math.Min(lo, h.c.Sub(e).Dot(d)-h.r)
			hi = math.Max(hi, h.c.Sub(e).Dot(d)+h.r)
		}
		hi = math.Max(0, hi)
		if hi-lo < 1e-9 {
			continue
		}
		if h.atEnd {
			p.ext1, p.cap1 = hi, false
		} else {
			p.ext0, p.cap0 = hi, false
		}
		res = append(res, headExt{h: h, base: e.Add(d.Mul(lo)), tip: e.Add(d.Mul(hi))})
	}
	total := polyLen(p.pts, false)
	for i := range res {
		x := &res[i]
		l := x.base.Dist(x.tip)
		if x.h.atEnd {
			x.s1 = total + p.ext1
			x.s0 = x.s1 - l
		} else {
			x.s1 = -p.ext0
			x.s0 = x.s1 + l
		}
	}
	return res
}

// capPieces draws a graded cap beyond the end e of the line in direction
// d, s0 the length of the line at e and sign the direction of lengths
// beyond e.
func (p pathStroke) capPieces(b *strings.Builder, paint func(t float64) string, extra float64, e, d geom.Vec, s0, sign float64) {
	st := p.st
	st.url, st.opacity, st.dash = "", 1, nil
	w := st.width + extra
	l := st.width / 2
	cnt := max(1, int(math.Ceil(l/1.5)))
	step := l / float64(cnt)
	closing := ""
	if st.cap == "round" {
		id := p.r.def("clipPath", fmt.Sprintf(`<clipPath id="@ID@"><circle cx="%s" cy="%s" r="%s"%s/></clipPath>`+"\n", n(e.X), n(e.Y), n(w/2), p.tr))
		fmt.Fprintf(b, `<g clip-path="url(#%s)">`+"\n", id)
		closing = "</g>\n"
	}
	for k := 0; k < cnt; k++ {
		a, z := step*float64(k), step*float64(k+1)+step/2
		if k == 0 {
			// overlap into the line (inside the cap clip) against seams
			a = -step
		}
		if k == cnt-1 {
			z = l + extra/2
		}
		ls := st
		ls.width, ls.cap = w, "butt"
		fmt.Fprintf(b, `<path d="%s"%s fill="none"%s/>`+"\n", polyD([]geom.Vec{e.Add(d.Mul(a)), e.Add(d.Mul(z))}, false), p.tr, strokeWith(ls, paint(alongT(p.tAt(s0+sign*(a+step/2)), p.centered))))
	}
	b.WriteString(closing)
}

// draw writes the stroke with paint(t) giving the color (or the gray
// level of masks) of an offset, w the extra width (masks).
func (p pathStroke) draw(b *strings.Builder, paint func(t float64) string, extra float64, mask bool) {
	st := p.st
	st.url, st.opacity = "", 1
	switch p.mode {
	case modeAcross:
		const bands = 16
		for k := 0; k < bands; k++ {
			frac := 1 - float64(k)/bands
			ls := st
			ls.width = st.width*frac + extra
			if mask {
				ls.dash = nil
			}
			fmt.Fprintf(b, `<path d="%s"%s fill="none"%s/>`, polyD(p.pts, p.closed), p.tr, strokeWith(ls, paint(frac-0.5/bands)))
			b.WriteString("\n")
		}
	default:
		pieces := alongPieces(p.pts, p.closed)
		total := polyLen(p.pts, p.closed)
		for _, pc := range pieces {
			ls := st
			ls.width += extra
			switch {
			case mask && (pc.first && p.cap0 || pc.last && p.cap1 || !pc.first && !pc.last):
				ls.dash, ls.cap = nil, "square"
			case mask:
				ls.dash, ls.cap = nil, "butt"
			case p.closed:
				ls.cap = "butt"
			case !pc.first && !pc.last:
				ls.cap = "butt"
			default:
				// the caps are drawn separately
				ls.cap = "butt"
			}
			if ls.join == "" {
				ls.join = "round"
			}
			off := ""
			if len(ls.dash) > 0 {
				off = fmt.Sprintf(` stroke-dashoffset="%s"`, n(pc.start))
			}
			fmt.Fprintf(b, `<path d="%s"%s fill="none"%s%s/>`+"\n", polyD(pc.pts, false), p.tr, strokeWith(ls, paint(alongT(p.tAt(pc.t*total), p.centered))), off)
		}
		if k := len(p.pts) - 1; !p.closed && k > 0 && (st.cap == "round" || st.cap == "square") {
			cp := func(t float64) func(float64) string {
				if !p.solid {
					return paint
				}
				// solid caps: the plain color of the end
				c := paint(alongT(t, p.centered))
				return func(float64) string { return c }
			}
			if p.cap0 {
				p.capPieces(b, cp(0), extra, p.pts[0], p.pts[0].Sub(p.pts[1]).Norm(), 0, -1)
			}
			if p.cap1 {
				p.capPieces(b, cp(1), extra, p.pts[k], p.pts[k].Sub(p.pts[k-1]).Norm(), total, 1)
			}
		}
	}
}

// strokeWith returns the stroke attributes with a paint.
func strokeWith(st strokeStyle, paint string) string {
	return strings.Replace(st.attrs(), ` stroke="`+st.color.Hex()+`"`, ` stroke="`+paint+`"`, 1)
}

// opaque reports whether all stops and the stroke are opaque.
func (p pathStroke) opaque() bool {
	if p.st.opacity < 1 {
		return false
	}
	for _, s := range p.stops {
		if s.Opacity < 1 {
			return false
		}
	}
	return true
}

// write draws the stroke, with heads drawn by heads(paint).
func (p pathStroke) write(heads func(b *strings.Builder, paint func(t float64) string, extra float64, mask bool)) {
	b := &p.r.body
	if !p.opaque() {
		var m strings.Builder
		op := func(t float64) string { return gray(colorAt(p.stops, t).Opacity * p.st.opacity) }
		p.draw(&m, op, 2, true)
		if heads != nil {
			heads(&m, op, 2, true)
		}
		id := p.r.def("mask", `<mask id="@ID@" maskUnits="userSpaceOnUse" x="-100000" y="-100000" width="200000" height="200000">`+"\n"+m.String()+"</mask>\n")
		fmt.Fprintf(b, `<g mask="url(#%s)">`+"\n", id)
		defer b.WriteString("</g>\n")
	}
	col := func(t float64) string { return colorAt(p.stops, t).Color.Hex() }
	p.draw(b, col, 0, false)
	if heads != nil {
		heads(b, col, 0, false)
	}
}

// alongLine draws a line with a gradient along or across its stroke.
func (r *renderer) alongLine(nd *node, st strokeStyle, g *spec.Gradient) error {
	stops, err := gradientStops(g)
	if err != nil {
		return fmt.Errorf("stroke: %w", err)
	}
	mode := pathMode(g.Type)
	centered := g.Centered != nil && *g.Centered
	p := pathStroke{r: r, pts: nd.path.Flat, closed: nd.path.Closed, st: st, stops: stops, mode: mode, centered: centered, solid: strings.EqualFold(g.Caps, "solid")}
	hx := p.extend(nd.heads)
	p.write(func(b *strings.Builder, paint func(t float64) string, extra float64, mask bool) {
		for _, h := range nd.heads {
			if h.symbol != nil {
				continue
			}
			if mode == modeAcross && h.color == nil {
				e, d := p.pts[0], p.pts[0].Sub(p.pts[min(1, len(p.pts)-1)])
				if h.atEnd {
					k := len(p.pts) - 1
					e, d = p.pts[k], p.pts[k].Sub(p.pts[max(0, k-1)])
				}
				r.acrossHead(b, h, st, paint, extra, mask, e, d.Norm())
				continue
			}
			with := ""
			for _, x := range hx {
				if x.h != h {
					continue
				}
				// a gradient from the base of the head to its tip
				var sb strings.Builder
				const cnt = 8
				for j := 0; j <= cnt; j++ {
					f := float64(j) / cnt
					fmt.Fprintf(&sb, `<stop offset="%s" stop-color="%s"/>`, n(f), paint(alongT(p.tAt(x.s0+(x.s1-x.s0)*f), centered)))
				}
				id := r.def("linearGradient", fmt.Sprintf(`<linearGradient id="@ID@" gradientUnits="userSpaceOnUse" x1="%s" y1="%s" x2="%s" y2="%s">%s</linearGradient>`+"\n", n(x.base.X), n(x.base.Y), n(x.tip.X), n(x.tip.Y), sb.String()))
				with = "url(#" + id + ")"
			}
			if with == "" {
				t := 0.0
				if mode == modeAlong {
					if h.atEnd {
						t = 1
					}
					t = alongT(t, centered)
				}
				with = paint(t)
			}
			r.head(b, h, st, with, extra, mask)
		}
	})
	return nil
}

// alongShape draws the outline of a shape with a gradient along or across
// its stroke.
func (r *renderer) alongShape(nd *node, st strokeStyle, g *spec.Gradient, tr string) error {
	if st.align != "center" && st.align != "" {
		return fmt.Errorf("%s: only centered strokes are possible for gradients along and across", nd)
	}
	stops, err := gradientStops(g)
	if err != nil {
		return fmt.Errorf("stroke: %w", err)
	}
	path := nd.drawn()
	if nd.strokeRuns != nil {
		// open edges: each run on its own
		path = nd.strokeRuns
	}
	parts, closed := path.Parts()
	for i, pts := range parts {
		p := pathStroke{r: r, pts: pts, closed: closed[i], tr: tr, st: st, stops: stops, mode: pathMode(g.Type), centered: g.Centered != nil && *g.Centered}
		p.write(nil)
	}
	return nil
}

////////////////////////////////////////////////////////////////////////////////
// fades

// fadeStops returns the opacity stops of a fade.
func fadeStops(f *spec.Fade) ([]Stop, error) {
	if len(f.Stops) < 2 {
		return nil, fmt.Errorf("fade: at least two stops required")
	}
	var res []Stop
	for i, s := range f.Stops {
		off := float64(i) / float64(len(f.Stops)-1)
		if s.Offset != nil {
			off = *s.Offset
		}
		if s.Opacity < 0 || s.Opacity > 1 {
			return nil, fmt.Errorf("fade: an opacity must be between 0 and 1")
		}
		res = append(res, Stop{Offset: math.Max(0, math.Min(1, off)), Color: white, Opacity: s.Opacity})
	}
	return res, nil
}

// fadeMode returns the normalized type of a fade.
func fadeMode(f *spec.Fade) (string, error) {
	switch t := strings.ToLower(f.Type); t {
	case "", "linear":
		return "linear", nil
	case "radial", modeAlong, modeAcross:
		return t, nil
	default:
		return "", fmt.Errorf("fade: invalid type %q (use linear, radial, along or across)", f.Type)
	}
}

// fadeMask returns the mask of a fading element and whether it covers the
// labels, too: the drawing, for text elements their text.
func (r *renderer) fadeMask(nd *node) (string, bool, error) {
	f := nd.el.Fade
	mode, err := fadeMode(f)
	if err != nil {
		return "", false, err
	}
	stops, err := fadeStops(f)
	if err != nil {
		return "", false, err
	}
	centered := f.Centered != nil && *f.Centered
	const big = ` x="-100000" y="-100000" width="200000" height="200000"`
	var m strings.Builder
	switch mode {
	case modeAlong, modeAcross:
		if nd.kind != lineKind {
			return "", false, fmt.Errorf("fade: %s is only possible for lines", mode)
		}
		st, err := strokeOf(nd.el.Stroke, true)
		if err != nil {
			return "", false, err
		}
		st.color, st.opacity = white, 1
		tr := attr("transform", nd.scope.drawXform().SVG())
		p := pathStroke{r: r, pts: nd.path.Flat, closed: nd.path.Closed, tr: tr, st: st, stops: stops, mode: mode, centered: centered}
		op := func(t float64) string { return gray(colorAt(stops, t).Opacity) }
		p.draw(&m, op, 2, true)
		for _, h := range nd.heads {
			t := 0.0
			if mode == modeAlong {
				if h.atEnd {
					t = 1
				}
				t = alongT(t, centered)
			}
			m.WriteString("<g" + tr + ">")
			r.head(&m, h, st, op(t), 2, true)
			m.WriteString("</g>\n")
		}
		return r.def("mask", `<mask id="@ID@" maskUnits="userSpaceOnUse"`+big+">\n"+m.String()+"</mask>\n"), false, nil
	}
	// linear and radial: in the frame of the element, padded beyond it
	var box geom.Rect
	x := nd.scope.drawXform()
	if nd.kind == lineKind {
		box = pathBox(nd.path.Flat)
		for _, h := range nd.heads {
			for _, pl := range h.polys {
				box.Union(pathBox(pl.pts))
			}
		}
	} else {
		x = x.Compose(nd.drawFrame())
		box = geom.Rect{Min: nd.lc.Sub(geom.Vec{X: nd.w / 2, Y: nd.h / 2}), Max: nd.lc.Add(geom.Vec{X: nd.w / 2, Y: nd.h / 2}), Valid: true}
	}
	c := box.Min.Lerp(box.Max, 0.5)
	w, h := math.Max(box.Width(), 1e-6), math.Max(box.Height(), 1e-6)
	var g strings.Builder
	if mode == "radial" {
		fmt.Fprintf(&g, `<radialGradient id="@ID@" gradientUnits="userSpaceOnUse" cx="0" cy="0" r="1" gradientTransform="translate(%s %s) scale(%s %s)">`, n(c.X), n(c.Y), n(w/2), n(h/2))
	} else {
		a := 0.0
		if f.Angle != nil {
			a = f.Angle.Degrees() * math.Pi / 180
		}
		d := geom.Vec{X: math.Cos(a), Y: -math.Sin(a)}
		e := math.Abs(d.X)*w/2 + math.Abs(d.Y)*h/2
		p1, p2 := c.Sub(d.Mul(e)), c.Add(d.Mul(e))
		fmt.Fprintf(&g, `<linearGradient id="@ID@" gradientUnits="userSpaceOnUse" x1="%s" y1="%s" x2="%s" y2="%s">`, n(p1.X), n(p1.Y), n(p2.X), n(p2.Y))
		if centered {
			// from the middle to both ends
			var cs []Stop
			for i := len(stops) - 1; i >= 0; i-- {
				s := stops[i]
				s.Offset = 0.5 - s.Offset/2
				cs = append(cs, s)
			}
			for _, s := range stops {
				s.Offset = 0.5 + s.Offset/2
				cs = append(cs, s)
			}
			stops = cs
		}
	}
	for _, s := range stops {
		fmt.Fprintf(&g, `<stop offset="%s" stop-color="white"%s/>`, n(s.Offset), opacityAttr("stop-opacity", s.Opacity))
	}
	if mode == "radial" {
		g.WriteString("</radialGradient>\n")
	} else {
		g.WriteString("</linearGradient>\n")
	}
	gid := r.def("fade", g.String())
	fmt.Fprintf(&m, `<g%s><rect%s fill="url(#%s)"/></g>`, attr("transform", x.SVG()), big, gid)
	return r.def("mask", `<mask id="@ID@" maskUnits="userSpaceOnUse"`+big+">"+m.String()+"</mask>\n"), nd.typ == "text", nil
}

// acrossHead draws a head with a gradient across: from its edge (the last
// stop) to its inside (the first stop), solid heads as nested shrinking
// copies, outlined heads as nested strokes.
func (r *renderer) acrossHead(b *strings.Builder, h *head, st strokeStyle, paint func(t float64) string, extra float64, mask bool, e, dir geom.Vec) {
	const bands = 16
	// the center of the head
	var c geom.Vec
	cnt := 0
	for _, pl := range h.polys {
		for _, v := range pl.pts {
			c = c.Add(v)
			cnt++
		}
	}
	if h.circle {
		c, cnt = h.c, 1
	}
	if cnt == 0 {
		return
	}
	c = c.Mul(1 / float64(cnt))
	for k := 0; k < bands; k++ {
		frac := 1 - float64(k)/bands
		col := paint(frac - 0.5/bands)
		if h.mode != headSolid {
			// a stroked head: nested strokes
			ls := st
			ls.url, ls.opacity, ls.dash, ls.join = "", 1, nil, "miter"
			ls.width = st.width*frac + extra
			for _, pl := range h.polys {
				fmt.Fprintf(b, `<path d="%s" fill="none"%s/>`+"\n", polyD(pl.pts, pl.closed), strokeWith(ls, col))
			}
			if h.circle {
				fmt.Fprintf(b, `<circle cx="%s" cy="%s" r="%s" fill="none"%s/>`+"\n", n(h.c.X), n(h.c.Y), n(h.r), strokeWith(ls, col))
			}
			continue
		}
		// the inset of the band: from the edge up to half the stroke width
		d := st.width / 2 * float64(k) / bands
		for _, pl := range h.polys {
			if !pl.closed {
				continue
			}
			fmt.Fprintf(b, `<path d="%s" fill="%s"/>`+"\n", polyD(headOutline(pl.pts, e, dir, st.width, d), true), col)
		}
		if h.circle {
			fmt.Fprintf(b, `<circle cx="%s" cy="%s" r="%s" fill="%s"/>`+"\n", n(h.c.X), n(h.c.Y), n(math.Max(0, h.r-d)), col)
		}
	}
}

// insetPoly returns a closed polygon shrunk by d (inward offset).
func insetPoly(pts []geom.Vec, d float64) []geom.Vec {
	if d <= 0 {
		return pts
	}
	a, b := offsetPolyline(pts, true, d), offsetPolyline(pts, true, -d)
	if math.Abs(polyArea(a)) < math.Abs(polyArea(b)) {
		return a
	}
	return b
}

// polyArea returns the signed area of a polygon.
func polyArea(pts []geom.Vec) float64 {
	s := 0.0
	for i := range pts {
		j := (i + 1) % len(pts)
		s += pts[i].X*pts[j].Y - pts[j].X*pts[i].Y
	}
	return s / 2
}

// headOutline returns the outline of a closed head polygon joined with a
// stub of the line (end e, direction dir into the head, width w) where the
// line enters it, moved inward by d: the whole silhouette of the arrow is
// the outer edge, except the cut through the line (the stub continues the
// gradient of the line into the head).
func headOutline(pts []geom.Vec, e, dir geom.Vec, w, d float64) []geom.Vec {
	k := len(pts)
	if k < 3 {
		return pts
	}
	perp := geom.Vec{X: -dir.Y, Y: dir.X}
	// hit returns where the line through o in direction -dir leaves the
	// head through edge i (parameter along -dir), ok if it does
	hit := func(o geom.Vec, i int) (geom.Vec, float64, bool) {
		a, b := pts[i], pts[(i+1)%k]
		ev := b.Sub(a)
		rv := dir.Mul(-1)
		det := rv.X*ev.Y - rv.Y*ev.X
		if math.Abs(det) < 1e-12 {
			return geom.Vec{}, 0, false
		}
		w := a.Sub(o)
		t := (w.X*ev.Y - w.Y*ev.X) / det
		u := (w.X*rv.Y - w.Y*rv.X) / det
		if u < -1e-9 || u > 1+1e-9 || t < -w.Len()-1 {
			return geom.Vec{}, 0, false
		}
		return o.Add(rv.Mul(t)), t, true
	}
	// the edge the line leaves the head through (backwards from its end)
	best, bt := -1, math.Inf(1)
	for i := range pts {
		if _, t, ok := hit(e, i); ok && t >= -1e-9 && t < bt {
			best, bt = i, t
		}
	}
	var out []geom.Vec
	var offs []float64
	for i := range pts {
		out = append(out, pts[i])
		offs = append(offs, d)
		if i != best {
			continue
		}
		ja, _, oka := hit(e.Add(perp.Mul(w/2)), i)
		jb, _, okb := hit(e.Sub(perp.Mul(w/2)), i)
		if !oka || !okb {
			continue
		}
		a, b := pts[i], pts[(i+1)%k]
		if ja.Dist(a) > jb.Dist(a) {
			ja, jb = jb, ja
		}
		_ = b
		// the stub of the line behind the edge
		l := w/2 + d + 1
		sa, sb := ja.Sub(dir.Mul(l)), jb.Sub(dir.Mul(l))
		out = append(out, ja, sa, sb, jb)
		// the edges from ja: a line edge (outer), the cut through the line
		// (no edge), the other line edge and jb to b (outer)
		offs = append(offs, d, 0, d, d)
	}
	return insetEdges(out, offs)
}

// segDist returns the distance of p to the segment a b.
func segDist(p, a, b geom.Vec) float64 {
	ab := b.Sub(a)
	l := ab.Dot(ab)
	if l < 1e-12 {
		return p.Dist(a)
	}
	t := math.Max(0, math.Min(1, p.Sub(a).Dot(ab)/l))
	return p.Dist(a.Add(ab.Mul(t)))
}

// insetEdges moves each edge i (pts[i] to pts[i+1]) of a closed polygon
// inward by offs[i] and returns the polygon of the intersections.
func insetEdges(pts []geom.Vec, offs []float64) []geom.Vec {
	k := len(pts)
	area := polyArea(pts)
	type line struct{ p, n geom.Vec }
	ls := make([]line, k)
	for i := range pts {
		a, b := pts[i], pts[(i+1)%k]
		ev := b.Sub(a)
		if ev.Len() < 1e-12 {
			ev = geom.Vec{X: 1}
		}
		nv := geom.Vec{X: -ev.Y, Y: ev.X}.Norm()
		if area < 0 {
			nv = nv.Mul(-1)
		}
		ls[i] = line{p: a.Add(nv.Mul(offs[i])), n: nv}
	}
	res := make([]geom.Vec, k)
	for i := range pts {
		l1, l2 := ls[(i+k-1)%k], ls[i]
		c1, c2 := l1.n.Dot(l1.p), l2.n.Dot(l2.p)
		det := l1.n.X*l2.n.Y - l1.n.Y*l2.n.X
		if math.Abs(det) < 1e-9 {
			res[i] = pts[i].Add(l2.n.Mul(offs[i]))
			continue
		}
		res[i] = geom.Vec{X: (c1*l2.n.Y - c2*l1.n.Y) / det, Y: (l1.n.X*c2 - l2.n.X*c1) / det}
	}
	return res
}
