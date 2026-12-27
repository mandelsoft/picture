package renderer

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Render renders a picture description to SVG.
func Render(doc *spec.Document, opts ...Options) ([]byte, error) {
	l, err := newLayout(doc, opts...)
	if err != nil {
		return nil, err
	}
	return l.svg()
}

type renderer struct {
	l *layout
	// paintBox is the box of the painted element (local coordinates) for
	// conic gradients, nil if unknown
	paintBox *geom.Rect
	defs     strings.Builder
	body     strings.Builder
	ids      map[string]string
	count    int
	canvas   geom.Rect
}

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func n(v float64) string { return geom.Num(v) }

func (l *layout) svg() ([]byte, error) {
	r := &renderer{l: l, ids: map[string]string{}}
	doc := l.doc
	var err error
	if r.canvas, err = l.canvasRect(); err != nil {
		return nil, err
	}

	if err := r.context(l.root); err != nil {
		return nil, err
	}

	c := r.canvas
	var out strings.Builder
	out.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	fmt.Fprintf(&out, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="%s %s %s %s">`+"\n",
		n(c.Width()), n(c.Height()), n(c.Min.X), n(c.Min.Y), n(c.Width()), n(c.Height()))
	if l.opts.SourcePositions {
		out.WriteString(componentsMetadata(doc))
	}
	if r.defs.Len() > 0 {
		out.WriteString("<defs>\n")
		out.WriteString(r.defs.String())
		out.WriteString("</defs>\n")
	}
	if doc.Background != "" {
		bg, err := color.Parse(doc.Background)
		if err != nil {
			return nil, fmt.Errorf("background: %w", err)
		}
		if !bg.None {
			fmt.Fprintf(&out, `<rect x="%s" y="%s" width="%s" height="%s" fill="%s"%s/>`+"\n",
				n(c.Min.X), n(c.Min.Y), n(c.Width()), n(c.Height()), bg.Hex(), opacityAttr("fill-opacity", bg.A))
		}
	}
	out.WriteString(r.body.String())
	if l.fontCheck() && strings.Contains(r.body.String(), "data-w=") {
		out.WriteString(fontCheckScript)
	}
	out.WriteString("</svg>\n")
	return []byte(out.String()), nil
}

// def registers a definition. tmpl uses @ID@ as placeholder for the id.
// Identical definitions are shared.
func (r *renderer) def(prefix, tmpl string) string {
	if id, ok := r.ids[tmpl]; ok {
		return id
	}
	r.count++
	id := fmt.Sprintf("pic-%s-%d", prefix, r.count)
	r.ids[tmpl] = id
	r.defs.WriteString(strings.ReplaceAll(tmpl, "@ID@", id))
	return id
}

////////////////////////////////////////////////////////////////////////////////
// bounding boxes

// bbox returns the bounding box of a node; x maps the node's scope
// coordinates into the target coordinates.
// With draw, the drawn geometry is used (upright elements), otherwise the
// layout.
func (nd *node) bbox(x geom.Xform, shadow bool, draw ...bool) (geom.Rect, error) {
	dr := len(draw) > 0 && draw[0]
	var bb geom.Rect
	switch nd.kind {
	case pointKind:
		return bb, nil
	case shapeKind:
		fx := x.Compose(nd.frameFor(dr))
		for _, p := range nd.outline.Flat {
			bb.Add(fx.Apply(p))
		}
		st, err := strokeOf(nd.el.Stroke, nd.stroked())
		if err != nil {
			return bb, err
		}
		bb = bb.Expand(st.extent() * fx.S)
	case instKind:
		fx := x.Compose(nd.frameFor(dr))
		for _, c := range nd.inner.nodes {
			if c.state == deferred {
				continue // not yet laid out
			}
			b, err := c.bbox(fx, shadow, dr)
			if err != nil {
				return bb, err
			}
			bb.Union(b)
		}
	case lineKind:
		for _, p := range nd.path.Flat {
			bb.Add(x.Apply(p))
		}
		for _, h := range nd.heads {
			for _, pl := range h.polys {
				for _, p := range pl.pts {
					bb.Add(x.Apply(p))
				}
			}
			if h.circle {
				bb.Add(x.Apply(h.c.Sub(geom.Vec{X: h.r, Y: h.r})))
				bb.Add(x.Apply(h.c.Add(geom.Vec{X: h.r, Y: h.r})))
			}
			if h.symbol != nil {
				b, err := h.symbol.bbox(x, shadow, dr)
				if err != nil {
					return bb, err
				}
				bb.Union(b)
			}
		}
		bb = bb.Expand(strokeWidth(nd.el.Stroke, true) / 2 * x.S)
	}
	if nd.warpPath != nil && nd.el.Warp != nil && nd.el.Warp.Stroke != nil {
		// the drawn path of a warped element
		fx := x.Compose(nd.frameFor(dr))
		for _, p := range nd.warpPath {
			bb.Add(fx.Apply(p))
		}
	}
	clips, err := nd.clips()
	if err != nil {
		return bb, err
	}
	for _, c := range clips {
		if c.invert || c.mask {
			continue
		}
		// the drawing is clipped: at most the box of the clip path
		var cb geom.Rect
		cx := x.Compose(c.x)
		for _, p := range c.path.Flat {
			cb.Add(cx.Apply(p))
		}
		if !bb.Valid {
			continue
		}
		bb = geom.Rect{
			Min:   geom.Vec{X: math.Max(bb.Min.X, cb.Min.X), Y: math.Max(bb.Min.Y, cb.Min.Y)},
			Max:   geom.Vec{X: math.Min(bb.Max.X, cb.Max.X), Y: math.Min(bb.Max.Y, cb.Max.Y)},
			Valid: true,
		}
		if bb.Max.X < bb.Min.X || bb.Max.Y < bb.Min.Y {
			bb = geom.Rect{}
		}
	}
	lbs, err := nd.labels(x, dr)
	if err != nil {
		return bb, err
	}
	for _, lb := range lbs {
		for _, p := range lb.corners() {
			bb.Add(p)
		}
	}
	if shadow && nd.el.Shadow.IsEnabled() {
		sh, err := shadowOf(nd.el.Shadow)
		if err != nil {
			return bb, fmt.Errorf("%s: %w", nd, err)
		}
		bb.Union(bb.Shift(geom.Vec{X: sh.dx, Y: sh.dy}).Expand(2 * sh.blur))
	}
	if shadow && nd.el.Glow.IsEnabled() {
		gl, err := glowOf(nd.el.Glow)
		if err != nil {
			return bb, fmt.Errorf("%s: %w", nd, err)
		}
		bb = bb.Expand(gl.radius)
	}
	return bb, nil
}

////////////////////////////////////////////////////////////////////////////////
// elements

func (r *renderer) node(nd *node) error {
	if nd.kind == pointKind {
		return nil
	}
	err := r.element(nd)
	if err != nil && !strings.Contains(err.Error(), "element ") {
		err = fmt.Errorf("%s: %w", nd, err)
	}
	return nd.fail(err)
}

// id returns the SVG id of a node: the dot separated path of names.
func id(nd *node) string {
	if nd.name == "" {
		return ""
	}
	if nd.scope.owner != nil {
		p := id(nd.scope.owner)
		if p == "" {
			return ""
		}
		return p + "." + nd.name
	}
	return nd.name
}

func attr(name, value string) string {
	if value == "" {
		return ""
	}
	return fmt.Sprintf(` %s="%s"`, name, esc(value))
}

func (r *renderer) element(nd *node) error {
	el := nd.el
	b := &r.body
	b.WriteString("<g" + attr("id", id(nd)))
	if r.l.opts.SourcePositions {
		b.WriteString(r.sourceAttrs(nd))
	}
	if el.Opacity != nil {
		b.WriteString(opacityAttr("opacity", *el.Opacity))
	}
	if el.Glow.IsEnabled() {
		id, err := r.glowFilter(el.Glow, el.Shadow)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, ` filter="url(#%s)"`, id)
	} else if el.Shadow.IsEnabled() {
		id, err := r.shadowFilter(el.Shadow)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, ` filter="url(#%s)"`, id)
	}
	b.WriteString(">\n")
	fadeAll := false
	fade := ""
	if el.Fade != nil {
		var err error
		if fade, fadeAll, err = r.fadeMask(nd); err != nil {
			return fmt.Errorf("%s: %w", nd, err)
		}
		fmt.Fprintf(b, `<g mask="url(#%s)">`+"\n", fade)
	}
	clips, err := nd.clips()
	if err != nil {
		return err
	}
	for _, c := range clips {
		x := nd.scope.drawXform().Compose(c.x)
		blur := ""
		if c.blur > 0 {
			erode := ""
			if c.erode > 0 {
				erode = fmt.Sprintf(`<feMorphology operator="erode" radius="%s"/>`, n(c.erode))
			}
			blur = fmt.Sprintf(` filter="url(#%s)"`, r.def("blur", fmt.Sprintf(`<filter id="@ID@" filterUnits="userSpaceOnUse" x="-100000" y="-100000" width="200000" height="200000">%s<feGaussianBlur stdDeviation="%s"/></filter>`+"\n", erode, n(c.blur))))
		}
		if c.mask || blur != "" {
			// the cut off part dimmed: the outside (or with invert the
			// region) with the opacity
			const big = ` x="-100000" y="-100000" width="200000" height="200000"`
			var m string
			switch {
			case !c.mask:
				// a clip with a soft edge
				rule := ""
				if c.invert {
					rule = ` fill-rule="evenodd"`
				}
				m = `<path d="` + c.path.D() + `"` + attr("transform", x.SVG()) + ` fill="white"` + rule + blur + `/>`
			case c.invert:
				m = `<rect` + big + ` fill="white"/><path d="` + c.path.D() + `"` + attr("transform", x.SVG()) + ` fill="black"` + opacityAttr("fill-opacity", 1-c.opacity) + blur + `/>`
			default:
				m = `<rect` + big + ` fill="white"` + opacityAttr("fill-opacity", c.opacity) + `/><path d="` + c.path.D() + `"` + attr("transform", x.SVG()) + ` fill="white"` + blur + `/>`
			}
			mid := r.def("mask", `<mask id="@ID@" maskUnits="userSpaceOnUse"`+big+`>`+m+`</mask>`+"\n")
			fmt.Fprintf(b, `<g mask="url(#%s)">`+"\n", mid)
			continue
		}
		rule := ""
		if c.invert {
			rule = ` clip-rule="evenodd"`
		}
		cid := r.def("clip", `<clipPath id="@ID@"><path d="`+c.path.D()+`"`+attr("transform", x.SVG())+rule+`/></clipPath>`+"\n")
		fmt.Fprintf(b, `<g clip-path="url(#%s)">`+"\n", cid)
	}

	switch nd.kind {
	case shapeKind:
		isText := nd.typ == "text"
		if d := nd.drawn(); d != nil {
			box := pathBox(d.Flat)
			r.paintBox = &box
		}
		fill, err := r.fillAttrs(el.Fill)
		r.paintBox = nil
		if err != nil {
			return err
		}
		st, err := strokeOf(el.Stroke, nd.stroked())
		if err != nil {
			return err
		}
		if !isText || !st.none || fill != ` fill="none"` {
			if err := r.shape(nd, fill, st); err != nil {
				return err
			}
		}
	case instKind:
		if err := r.context(nd.inner); err != nil {
			return err
		}
	case lineKind:
		st, err := strokeOf(el.Stroke, true)
		if err != nil {
			return err
		}
		box := pathBox(nd.path.Flat)
		for _, h := range nd.heads {
			for _, pl := range h.polys {
				box.Union(pathBox(pl.pts))
			}
		}
		if err := r.strokePaint(&st, box); err != nil {
			return err
		}
		fill := ` fill="none"`
		if nd.path.Closed {
			// closed lines can be filled
			pb := pathBox(nd.path.Flat)
			r.paintBox = &pb
			if fill, err = r.fillAttrs(el.Fill); err != nil {
				return err
			}
			r.paintBox = nil
		}
		if !st.none || fill != ` fill="none"` {
			b.WriteString("<g" + attr("transform", nd.scope.drawXform().SVG()) + ">")
			d := nd.path.D()
			if par := multiLines(el.Stroke, ""); par != nil && !st.none {
				if fill != ` fill="none"` {
					fmt.Fprintf(b, `<path d="%s"%s stroke="none"/>`+"\n", d, fill)
				}
				for i, pts := range lineParallels(nd, par) {
					ls := st
					ls.width = par.widths[i]
					fmt.Fprintf(b, `<path d="%s" fill="none"%s/>`+"\n", polyD(pts, nd.path.Closed), ls.attrs())
				}
				r.heads(nd, st)
			} else if g := strokeAlong(st); g != nil {
				if fill != ` fill="none"` {
					fmt.Fprintf(b, `<path d="%s"%s stroke="none"/>`+"\n", d, fill)
				}
				if err := r.alongLine(nd, st, g); err != nil {
					return err
				}
			} else {
				fmt.Fprintf(b, `<path d="%s"%s%s/>`+"\n", d, fill, st.attrs())
				r.heads(nd, st)
			}
			b.WriteString("</g>\n")
		}
		for _, h := range nd.heads {
			if h.symbol != nil {
				if err := r.node(h.symbol); err != nil {
					return err
				}
			}
		}
	}
	if x, ok := nd.warpXform(); ok {
		// the path of a warped element
		st, err := strokeOf(el.Warp.Stroke, true)
		if err != nil {
			return fmt.Errorf("%s: warp: %w", nd, err)
		}
		fmt.Fprintf(b, `<path d="%s"%s fill="none"%s/>`+"\n", polyD(nd.warpPath, false), attr("transform", x.SVG()), st.attrs())
	}
	for range clips {
		b.WriteString("</g>\n")
	}
	for _, c := range clips {
		if c.border == nil {
			continue
		}
		// the edge of the crop region
		st, err := strokeOf(el.Crop.Border, true)
		if err != nil {
			return fmt.Errorf("%s: crop: border: %w", nd, err)
		}
		x := nd.scope.drawXform().Compose(c.x)
		fmt.Fprintf(b, `<path d="%s"%s fill="none"%s/>`+"\n", c.border.D(), attr("transform", x.SVG()), st.attrs())
	}
	if fade != "" && !fadeAll {
		b.WriteString("</g>\n")
	}
	if err := r.labels(nd); err != nil {
		return err
	}
	if fade != "" && fadeAll {
		b.WriteString("</g>\n")
	}
	b.WriteString("</g>\n")
	return nil
}

func polyD(pts []geom.Vec, closed bool) string {
	var b strings.Builder
	for i, p := range pts {
		if i == 0 {
			b.WriteString("M ")
		} else {
			b.WriteString(" L ")
		}
		b.WriteString(n(p.X) + " " + n(p.Y))
	}
	if closed {
		b.WriteString(" Z")
	}
	return b.String()
}

func (r *renderer) heads(nd *node, st strokeStyle) {
	b := &r.body
	for _, h := range nd.heads {
		if h.symbol != nil {
			continue
		}
		r.head(b, h, st, "", 0, false)
	}
}

// head draws a head of a line; paint replaces the paint of the line (for
// gradients along a line), extra widens outlined heads, with mask the head
// is drawn filled and stroked (masks).
func (r *renderer) head(b *strings.Builder, h *head, st strokeStyle, with string, extra float64, mask bool) {
	{
		if mask {
			for _, pl := range h.polys {
				fmt.Fprintf(b, `<path d="%s" fill="%s" stroke="%[2]s" stroke-width="%s" stroke-linejoin="round"/>`+"\n", polyD(pl.pts, pl.closed), with, n(st.width+extra))
			}
			if h.circle {
				fmt.Fprintf(b, `<circle cx="%s" cy="%s" r="%s" fill="%s" stroke="%[4]s" stroke-width="%s"/>`+"\n", n(h.c.X), n(h.c.Y), n(h.r), with, n(st.width+extra))
			}
			return
		}
		col, op := st.color, st.opacity
		if strings.HasPrefix(with, "url(#") && h.color == nil {
			// a paint server
			st.url, op = strings.TrimSuffix(strings.TrimPrefix(with, "url(#"), ")"), 1
		} else if with != "" && h.color == nil {
			c, _ := color.Parse(with)
			col, op = c, 1
			st.url = ""
		}
		if h.color != nil {
			col, op = *h.color, h.color.A
		}
		url := st.url
		if h.color != nil {
			url = ""
		}
		var paint string
		switch h.mode {
		case headSolid:
			if url != "" {
				paint = fmt.Sprintf(` fill="url(#%s)"%s`, url, opacityAttr("fill-opacity", op))
			} else {
				paint = fmt.Sprintf(` fill="%s"%s`, col.Hex(), opacityAttr("fill-opacity", op))
			}
		default:
			hs := st
			hs.url = url
			hs.color, hs.opacity, hs.dash, hs.join = col, op, nil, "miter"
			paint = ` fill="none"`
			if h.mode == headOutlined && h.fill != nil {
				paint = fmt.Sprintf(` fill="%s"%s`, h.fill.Hex(), opacityAttr("fill-opacity", h.fill.A))
			}
			paint += hs.attrs()
		}
		if h.circle {
			fmt.Fprintf(b, `<circle cx="%s" cy="%s" r="%s"%s/>`+"\n", n(h.c.X), n(h.c.Y), n(h.r), paint)
		}
		for _, pl := range h.polys {
			fmt.Fprintf(b, `<path d="%s"%s/>`+"\n", polyD(pl.pts, pl.closed), paint)
		}
	}
}

////////////////////////////////////////////////////////////////////////////////
// paint servers and filters

func (r *renderer) fillAttrs(fl *spec.Fill) (string, error) {
	s, err := r.fillPaint(fl)
	if err == nil && fl != nil && s != ` fill="none"` {
		switch strings.ToLower(fl.Rule) {
		case "", "nonzero":
		case "evenodd":
			s += ` fill-rule="evenodd"`
		default:
			return "", fmt.Errorf("fill: invalid rule %q (use nonzero or evenodd)", fl.Rule)
		}
	}
	return s, err
}

func (r *renderer) fillPaint(fl *spec.Fill) (string, error) {
	none := ` fill="none"`
	if fl == nil || (fl.None != nil && *fl.None) {
		return none, nil
	}
	op := f(fl.Opacity, 1)
	switch {
	case fl.Gradient != nil:
		id, err := r.gradient(fl.Gradient)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(` fill="url(#%s)"%s`, id, opacityAttr("fill-opacity", op)), nil
	case fl.Tile != nil:
		id, err := r.tile(fl)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(` fill="url(#%s)"%s`, id, opacityAttr("fill-opacity", op)), nil
	case fl.Pattern != "" || len(fl.Bitmap) > 0:
		id, err := r.pattern(fl)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(` fill="url(#%s)"%s`, id, opacityAttr("fill-opacity", op)), nil
	case fl.Color == "":
		return none, nil
	}
	c, err := color.Parse(fl.Color)
	if err != nil {
		return "", fmt.Errorf("fill: %w", err)
	}
	if c.None {
		return none, nil
	}
	return fmt.Sprintf(` fill="%s"%s`, c.Hex(), opacityAttr("fill-opacity", c.A*op)), nil
}

func (r *renderer) gradient(g *spec.Gradient) (string, error) {
	return r.gradientIn(g, nil)
}

// gradientIn creates a gradient. With box, it is given in user space
// coordinates of the box instead of the bounding box of the painted element
// (which may be empty for strokes of straight lines).
func (r *renderer) gradientIn(g *spec.Gradient, box *geom.Rect) (string, error) {
	units := ""
	px := func(v float64) string { return n(v) }
	py := px
	pr := px
	if box != nil {
		w, h := box.Max.X-box.Min.X, box.Max.Y-box.Min.Y
		units = ` gradientUnits="userSpaceOnUse"`
		px = func(v float64) string { return n(box.Min.X + v*w) }
		py = func(v float64) string { return n(box.Min.Y + v*h) }
		pr = func(v float64) string { return n(v * (w + h) / 2) }
	}
	stops, err := gradientStops(g)
	if err != nil {
		return "", err
	}
	typ, err := gradientType(g)
	if err != nil {
		return "", err
	}
	if pathMode(typ) != "" {
		return "", fmt.Errorf("gradient: %s is only possible for strokes", typ)
	}
	if typ == "conic" {
		if box == nil {
			box = r.paintBox
		}
		return r.conic(g, stops, box), nil
	}
	var b strings.Builder
	var end string
	switch typ {
	case "linear":
		d := geom.Dir(g.Angle.Degrees())
		fmt.Fprintf(&b, `<linearGradient id="@ID@"%s x1="%s" y1="%s" x2="%s" y2="%s">`, units,
			px(0.5-d.X/2), py(0.5-d.Y/2), px(0.5+d.X/2), py(0.5+d.Y/2))
		end = "</linearGradient>\n"
	case "radial":
		c := geom.Vec{X: 0.5, Y: 0.5}
		if g.Center != nil {
			c = geom.Vec{X: g.Center.X, Y: 1 - g.Center.Y}
		}
		fmt.Fprintf(&b, `<radialGradient id="@ID@"%s cx="%s" cy="%s" r="%s"`, units, px(c.X), py(c.Y), pr(f(g.Radius, 0.5)))
		if g.Focus != nil {
			fmt.Fprintf(&b, ` fx="%s" fy="%s"`, px(g.Focus.X), py(1-g.Focus.Y))
		}
		b.WriteString(">")
		end = "</radialGradient>\n"
	}
	for _, s := range stops {
		fmt.Fprintf(&b, `<stop offset="%s" stop-color="%s"%s/>`, n(s.Offset), s.Color.Hex(), opacityAttr("stop-opacity", s.Opacity))
	}
	b.WriteString(end)
	return r.def("grad", b.String()), nil
}

func (r *renderer) pattern(fl *spec.Fill) (string, error) {
	bits, err := patternBitmap(fl)
	if err != nil {
		return "", fmt.Errorf("fill: %w", err)
	}
	fg := color.Black
	if fl.Color != "" {
		if fg, err = color.Parse(fl.Color); err != nil {
			return "", fmt.Errorf("fill: %w", err)
		}
	}
	var bg color.Color
	bg.None = true
	if fl.Background != "" {
		if bg, err = color.Parse(fl.Background); err != nil {
			return "", fmt.Errorf("fill: background: %w", err)
		}
	}
	s := f(fl.Scale, 1)
	if s <= 0 {
		return "", fmt.Errorf("fill: scale must be positive")
	}
	w, h := float64(len(bits[0]))*s, float64(len(bits))*s
	var b strings.Builder
	tr := ""
	if rot := spec.AngleOf(fl.Rotate, 0); rot != 0 {
		tr = attr("patternTransform", geom.Xform{Rot: rot, S: 1}.SVG())
	}
	fmt.Fprintf(&b, `<pattern id="@ID@" patternUnits="userSpaceOnUse" width="%s" height="%s"%s>`, n(w), n(h), tr)
	if !bg.None {
		fmt.Fprintf(&b, `<rect width="%s" height="%s" fill="%s"%s/>`, n(w), n(h), bg.Hex(), opacityAttr("fill-opacity", bg.A))
	}
	if !fg.None {
		var d strings.Builder
		for y, row := range bits {
			for x := 0; x < len(row); x++ {
				if !row[x] {
					continue
				}
				start := x
				for x < len(row) && row[x] {
					x++
				}
				fmt.Fprintf(&d, "M%s %sh%sv%sh%sz", n(float64(start)*s), n(float64(y)*s), n(float64(x-start)*s), n(s), n(-float64(x-start)*s))
			}
		}
		if d.Len() > 0 {
			fmt.Fprintf(&b, `<path d="%s" fill="%s"%s shape-rendering="crispEdges"/>`, d.String(), fg.Hex(), opacityAttr("fill-opacity", fg.A))
		}
	}
	b.WriteString("</pattern>\n")
	return r.def("pattern", b.String()), nil
}

func (r *renderer) shadowFilter(s *spec.Shadow) (string, error) {
	sh, err := shadowOf(s)
	if err != nil {
		return "", err
	}
	// the filter region covers the whole canvas, so it also works for
	// elements with an empty bounding box, like horizontal lines.
	region := r.canvas.Expand(math.Abs(sh.dx) + math.Abs(sh.dy) + 3*sh.blur + 10)
	var b strings.Builder
	fmt.Fprintf(&b, `<filter id="@ID@" filterUnits="userSpaceOnUse" x="%s" y="%s" width="%s" height="%s" color-interpolation-filters="sRGB">`,
		n(region.Min.X), n(region.Min.Y), n(region.Width()), n(region.Height()))
	if sh.blur > 0 {
		fmt.Fprintf(&b, `<feGaussianBlur in="SourceAlpha" stdDeviation="%s"/><feOffset dx="%s" dy="%s" result="off"/>`, n(sh.blur), n(sh.dx), n(sh.dy))
	} else {
		fmt.Fprintf(&b, `<feOffset in="SourceAlpha" dx="%s" dy="%s" result="off"/>`, n(sh.dx), n(sh.dy))
	}
	fmt.Fprintf(&b, `<feFlood flood-color="%s" flood-opacity="%s"/><feComposite in2="off" operator="in"/>`, sh.color.Hex(), n(sh.opacity))
	b.WriteString(`<feMerge><feMergeNode/><feMergeNode in="SourceGraphic"/></feMerge></filter>` + "\n")
	return r.def("shadow", b.String()), nil
}

// glowFilter returns the filter of a glow, together with the shadow of the
// element if it has one: the glow is a widened and blurred copy of the
// element in the color of the glow behind it (and behind the shadow).
func (r *renderer) glowFilter(g *spec.Glow, s *spec.Shadow) (string, error) {
	gl, err := glowOf(g)
	if err != nil {
		return "", err
	}
	var sh *shadowStyle
	if s.IsEnabled() {
		v, err := shadowOf(s)
		if err != nil {
			return "", err
		}
		sh = &v
	}
	ext := 2*gl.radius + 10
	if sh != nil {
		ext += math.Abs(sh.dx) + math.Abs(sh.dy) + 3*sh.blur
	}
	region := r.canvas.Expand(ext)
	var b strings.Builder
	fmt.Fprintf(&b, `<filter id="@ID@" filterUnits="userSpaceOnUse" x="%s" y="%s" width="%s" height="%s" color-interpolation-filters="sRGB">`,
		n(region.Min.X), n(region.Min.Y), n(region.Width()), n(region.Height()))
	// widened by a third of the radius, blurred over the rest
	fmt.Fprintf(&b, `<feMorphology in="SourceAlpha" operator="dilate" radius="%s"/><feGaussianBlur stdDeviation="%s" result="glowa"/>`, n(gl.radius/3), n(gl.radius/3))
	fmt.Fprintf(&b, `<feFlood flood-color="%s" flood-opacity="%s"/><feComposite in2="glowa" operator="in" result="glow"/>`, gl.color.Hex(), n(gl.opacity))
	if sh != nil {
		if sh.blur > 0 {
			fmt.Fprintf(&b, `<feGaussianBlur in="SourceAlpha" stdDeviation="%s"/><feOffset dx="%s" dy="%s" result="off"/>`, n(sh.blur), n(sh.dx), n(sh.dy))
		} else {
			fmt.Fprintf(&b, `<feOffset in="SourceAlpha" dx="%s" dy="%s" result="off"/>`, n(sh.dx), n(sh.dy))
		}
		fmt.Fprintf(&b, `<feFlood flood-color="%s" flood-opacity="%s"/><feComposite in2="off" operator="in" result="shadow"/>`, sh.color.Hex(), n(sh.opacity))
		b.WriteString(`<feMerge><feMergeNode in="glow"/><feMergeNode in="shadow"/><feMergeNode in="SourceGraphic"/></feMerge></filter>` + "\n")
	} else {
		b.WriteString(`<feMerge><feMergeNode in="glow"/><feMergeNode in="SourceGraphic"/></feMerge></filter>` + "\n")
	}
	return r.def("glow", b.String()), nil
}

// shape draws the outline of a closed shape. SVG strokes are centered on
// the outline: inner and outer strokes are drawn with doubled width and
// clipped to the inside or masked to the outside of the outline.
func (r *renderer) shape(nd *node, fill string, st strokeStyle) error {
	if err := r.strokePaint(&st, pathBox(nd.drawn().Flat).Expand(st.width)); err != nil {
		return err
	}
	b := &r.body
	d := nd.drawn().D()
	tr := attr("transform", nd.drawXform().SVG())
	if g := strokeAlong(st); g != nil && nd.image == nil {
		if fill != ` fill="none"` {
			fmt.Fprintf(b, `<path d="%s"%s%s stroke="none"/>`+"\n", d, tr, fill)
		}
		return r.alongShape(nd, st, g, tr)
	}
	if par := multiLines(nd.el.Stroke, st.align); par != nil && !st.none && nd.image == nil && nd.strokeRuns == nil {
		// the outline drawn as parallel lines
		if fill != ` fill="none"` {
			fmt.Fprintf(b, `<path d="%s"%s%s stroke="none"/>`+"\n", d, tr, fill)
		}
		for i, pts := range par.lines(nd.drawn().Flat, true) {
			ls := st
			ls.width, ls.align = par.widths[i], "center"
			fmt.Fprintf(b, `<path d="%s"%s fill="none"%s/>`+"\n", polyD(pts, true), tr, ls.attrs())
		}
		return nil
	}
	if nd.image != nil || nd.strokeRuns != nil {
		if !st.none && st.align != "center" && st.align != "" {
			return fmt.Errorf("%s: only centered strokes are possible for images and open edges", nd)
		}
		if fill != ` fill="none"` {
			fmt.Fprintf(b, `<path d="%s"%s%s stroke="none"/>`+"\n", d, tr, fill)
		}
		if img := nd.image; img != nil {
			rect, par := nd.imageRect()
			clip, mx := "", ""
			if iw := nd.imgWarp; iw != nil {
				// the clip in the coordinates of the deformed image
				mx = attr("transform", iw.m.SVG())
				rect, par = nd.imageRectOf(pathBox(iw.outline.Flat))
			}
			if len(nd.el.Corners) > 0 || nd.el.Sector != nil || strings.EqualFold(nd.el.Fit, "cover") {
				clip = fmt.Sprintf(` clip-path="url(#%s)"`, r.def("clip", `<clipPath id="@ID@"><path d="`+d+`"/></clipPath>`+"\n"))
			}
			fmt.Fprintf(b, `<g%s%s><image href="%s" x="%s" y="%s" width="%s" height="%s" preserveAspectRatio="%s"%s/></g>`+"\n",
				tr, clip, img.uri(), n(rect.Min.X), n(rect.Min.Y), n(rect.Width()), n(rect.Height()), par, mx)
		}
		if !st.none {
			sd := d
			if nd.strokeRuns != nil {
				sd = nd.strokeRuns.D()
			}
			if sd != "" {
				fmt.Fprintf(b, `<path d="%s"%s fill="none"%s/>`+"\n", sd, tr, st.attrs())
			}
		}
		return nil
	}
	switch {
	case st.none || st.align == "center":
		fmt.Fprintf(b, `<path d="%s"%s%s%s/>`+"\n", d, tr, fill, st.attrs())
	case st.align == "inner":
		id := r.def("clip", `<clipPath id="@ID@"><path d="`+d+`"/></clipPath>`+"\n")
		fmt.Fprintf(b, `<path d="%s"%s%s%s clip-path="url(#%s)"/>`+"\n", d, tr, fill, st.doubled().attrs(), id)
	default: // outer
		var bb geom.Rect
		for _, p := range nd.drawn().Flat {
			bb.Add(p)
		}
		bb = bb.Expand(2*st.width + 1)
		id := r.def("mask", fmt.Sprintf(`<mask id="@ID@" maskUnits="userSpaceOnUse" x="%s" y="%s" width="%s" height="%s">`+
			`<rect x="%[1]s" y="%[2]s" width="%[3]s" height="%[4]s" fill="white"/><path d="%[5]s" fill="black"/></mask>`+"\n",
			geom.Num(bb.Min.X), geom.Num(bb.Min.Y), geom.Num(bb.Max.X-bb.Min.X), geom.Num(bb.Max.Y-bb.Min.Y), d))
		if fill != ` fill="none"` {
			fmt.Fprintf(b, `<path d="%s"%s%s stroke="none"/>`+"\n", d, tr, fill)
		}
		fmt.Fprintf(b, `<path d="%s"%s fill="none"%s mask="url(#%s)"/>`+"\n", d, tr, st.doubled().attrs(), id)
	}
	return nil
}

// strokePaint creates the paint server of a stroke painted with a pattern
// or a gradient. box is the extent of the stroked geometry in the user
// space of the painted element.
func (r *renderer) strokePaint(st *strokeStyle, box geom.Rect) error {
	if st.none || st.paint == nil || strokeAlong(*st) != nil {
		return nil
	}
	var id string
	var err error
	if st.paint.Tile != nil {
		id, err = r.tile(st.paint)
	} else if st.paint.Gradient != nil {
		box = box.Expand(st.width / 2)
		id, err = r.gradientIn(st.paint.Gradient, &box)
	} else {
		id, err = r.pattern(st.paint)
	}
	if err != nil {
		return fmt.Errorf("stroke: %w", err)
	}
	st.url = id
	return nil
}

func pathBox(pts []geom.Vec) geom.Rect {
	var bb geom.Rect
	for _, p := range pts {
		bb.Add(p)
	}
	return bb
}

// canvasRect returns the drawn area: given by width and height, otherwise
// the bounding box of the elements with the margin.
func (l *layout) canvasRect() (geom.Rect, error) {
	doc := l.doc
	switch {
	case doc.Width != nil && doc.Height != nil:
		// user coordinates have their origin at the bottom left corner
		return geom.Rect{Min: geom.Vec{Y: -*doc.Height}, Max: geom.Vec{X: *doc.Width}, Valid: true}, nil
	case doc.Width != nil || doc.Height != nil:
		return geom.Rect{}, fmt.Errorf("width and height must be specified together")
	}
	var bb geom.Rect
	for _, nd := range l.root.nodes {
		b, err := nd.bbox(geom.Identity(), true, true)
		if err != nil {
			return bb, err
		}
		bb.Union(b)
	}
	if !bb.Valid {
		bb.Add(geom.Vec{})
	}
	// relative: of the larger side of the bounding box
	return bb.Expand(spec.LengthOf(doc.Margin, 10, math.Max(bb.Width(), bb.Height()))), nil
}

// sourceFrame is an entry of the nesting stack of an element (see
// sourceAttrs).
type sourceFrame struct {
	Src       string   `json:"src"`                 // line:column
	In        string   `json:"in,omitempty"`        // the included description of the position
	ID        string   `json:"id,omitempty"`        // the qualified name
	Type      string   `json:"type,omitempty"`      // the element type
	Component string   `json:"component,omitempty"` // the component of instances
	Anchors   []string `json:"anchors,omitempty"`   // the additional anchors
	Line      bool     `json:"line,omitempty"`      // set for lines
}

// frame returns the source frame of a node, false if its position is
// unknown.
func (r *renderer) frame(nd *node) (sourceFrame, bool) {
	p := nd.pos("")
	if !p.IsValid() || nd.scope == nil {
		return sourceFrame{}, false
	}
	f := sourceFrame{Src: fmt.Sprintf("%d:%d", p.Line, p.Column), ID: id(nd), Type: nd.typ, Component: nd.def}
	for n := range nd.anchors {
		f.Anchors = append(f.Anchors, n)
	}
	sort.Strings(f.Anchors)
	f.Line = nd.kind == lineKind
	// the innermost instance: the element is a part of its component
	for o := nd.scope.owner; o != nil; o = o.scope.owner {
		if o.def != "" {
			if c := r.l.component(o.def); c != nil {
				f.In = c.Source
			}
			break
		}
		if o.scope == nil {
			break
		}
	}
	return f, true
}

// sourceAttrs returns the attributes with the source position of an element
// (see Options.SourcePositions): data-src="line:column", for the parts of
// components defined in included descriptions data-src-in (the entry of
// include: the position is in it), data-type (the element type), for
// component instances data-component (the component name), for elements
// with additional anchors data-anchors (their names), for lines data-line,
// and data-stack: the frames (see sourceFrame) of
// the enclosing groups and instances, outermost first, as JSON.
func (r *renderer) sourceAttrs(nd *node) string {
	f, ok := r.frame(nd)
	if !ok {
		return ""
	}
	res := ` data-src="` + f.Src + `"` + attr("data-src-in", f.In) + attr("data-type", f.Type) + attr("data-component", f.Component)
	if f.Line {
		res += ` data-line="true"`
	}
	if len(f.Anchors) > 0 {
		res += attr("data-anchors", strings.Join(f.Anchors, " "))
	}
	var stack []sourceFrame
	for o := nd.scope.owner; o != nil && o.scope != nil; o = o.scope.owner {
		if of, ok := r.frame(o); ok {
			stack = append([]sourceFrame{of}, stack...)
		}
	}
	if len(stack) > 0 {
		data, _ := json.Marshal(stack)
		res += attr("data-stack", string(data))
	}
	return res
}

// componentInfo describes a component available to the description, for
// the completion of editors.
type componentInfo struct {
	Name        string `json:"name"`
	In          string `json:"in,omitempty"` // the included description
	Description string `json:"description,omitempty"`
}

// componentsMetadata returns the metadata element listing the components
// of the description, its own and the included ones (qualified names of
// named includes), see Options.SourcePositions.
func componentsMetadata(doc *spec.Document) string {
	if len(doc.Components) == 0 {
		return ""
	}
	list := make([]componentInfo, 0, len(doc.Components))
	for name, c := range doc.Components {
		list = append(list, componentInfo{Name: name, In: c.Source, Description: c.Description})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	data, err := json.Marshal(list)
	if err != nil {
		return ""
	}
	return `<metadata id="picture-components">` + esc(string(data)) + "</metadata>\n"
}
