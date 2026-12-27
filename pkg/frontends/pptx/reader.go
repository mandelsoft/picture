package pptx

import (
	"encoding/base64"
	"fmt"
	"math"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/internal/ooxml"
	"github.com/mandelsoft/picture/pkg/geom"
)

// reader translates a slide into the YAML representation of a
// description.
type reader struct {
	p       *ooxml.Package
	part    string // the slide part
	slide   *elem
	layout  *elem
	master  *elem
	th      *theme
	height  float64 // slide height (EMU)
	titles  bool
	names   map[string]bool
	ids     map[string]*shapeInfo
	notes   []string
	elems   []*yaml.Node
	idCount int
}

// shapeInfo describes a shape for connectors referring to it.
type shapeInfo struct {
	name  string
	sites []string // anchors of the connection sites
}

func (r *reader) note(format string, args ...any) {
	n := fmt.Sprintf(format, args...)
	for _, o := range r.notes {
		if o == n {
			return
		}
	}
	r.notes = append(r.notes, n)
}

// readSlide reads a slide (1-based) of a presentation.
func readSlide(data []byte, n int, titles, crop bool) (*yaml.Node, error) {
	p, err := ooxml.Open(data)
	if err != nil {
		return nil, err
	}
	slides, size, err := p.Slides()
	if err != nil {
		return nil, err
	}
	if n < 1 || n > len(slides) {
		return nil, fmt.Errorf("slide %d not found (the presentation has %d)", n, len(slides))
	}
	r := &reader{p: p, height: float64(size.H), titles: titles, names: map[string]bool{}, ids: map[string]*shapeInfo{}}
	part := slides[n-1]
	r.part = part
	if r.slide, err = r.load(part); err != nil {
		return nil, err
	}
	layout, _ := p.Related(part, "slideLayout")
	master, _ := p.Related(layout, "slideMaster")
	themePart, _ := p.Related(master, "theme")
	r.layout, _ = r.load(layout)
	r.master, _ = r.load(master)
	th, _ := r.load(themePart)
	r.th = newTheme(th, r.master)

	tree := r.slide.path("cSld", "spTree")
	r.collect(tree)
	if err := r.tree(tree, identity()); err != nil {
		return nil, err
	}

	doc := newMap(false)
	if !crop {
		doc.add("width", units(float64(size.W)))
		doc.add("height", units(r.height))
	}
	if bg := r.background(); bg != "" {
		doc.add("background", bg)
	}
	k := scalar("elements")
	if len(r.notes) > 0 {
		k.HeadComment = "not translated:\n- " + strings.Join(r.notes, "\n- ")
	}
	seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: r.elems}
	doc.Content = append(doc.Content, k, seq)
	return doc.Node, nil
}

func (r *reader) load(part string) (*elem, error) {
	if part == "" {
		return nil, fmt.Errorf("part not found")
	}
	data, err := r.p.Get(part)
	if err != nil {
		return nil, err
	}
	return parseXML(data)
}

////////////////////////////////////////////////////////////////////////////////
// names

var nameExp = regexp.MustCompile(`[^A-Za-z0-9_]+`)

// collect assigns the names of the shapes (for references of connectors).
func (r *reader) collect(tree *elem) {
	for _, k := range tree.kids {
		nv := nvProps(k)
		if nv == nil {
			continue
		}
		c := nv.child("cNvPr")
		if k.name == "grpSp" {
			r.collect(k)
			continue
		}
		name := strings.Trim(nameExp.ReplaceAllString(c.attr("name"), "_"), "_")
		if name == "" || name[0] >= '0' && name[0] <= '9' {
			name = "shape_" + name
		}
		base := name
		for i := 2; r.names[name]; i++ {
			name = base + "_" + strconv.Itoa(i)
		}
		r.names[name] = true
		info := &shapeInfo{name: name}
		if g := k.path("spPr", "prstGeom"); g != nil {
			switch g.attr("prst") {
			case "rect", "roundRect", "flowChartProcess", "flowChartAlternateProcess", "diamond", "flowChartDecision":
				info.sites = []string{"n", "w", "s", "e"}
			case "ellipse", "flowChartConnector":
				info.sites = []string{"n", "nw", "w", "sw", "s", "se", "e", "ne"}
			}
		} else if g := k.path("spPr", "custGeom"); g != nil {
			// the sites of free forms (for example those of the pptx
			// backend) are on the outline: clip mode
			for range g.path("cxnLst").children("cxn") {
				info.sites = append(info.sites, "*")
			}
		}
		r.ids[c.attr("id")] = info
	}
}

func nvProps(e *elem) *elem {
	for _, n := range []string{"nvSpPr", "nvCxnSpPr", "nvGrpSpPr", "nvPicPr", "nvGraphicFramePr"} {
		if c := e.child(n); c != nil {
			return c
		}
	}
	return nil
}

////////////////////////////////////////////////////////////////////////////////
// transformations

// affine is an affine transformation (x' = a x + c y + e, y' = b x + d y + f).
type affine struct{ a, b, c, d, e, f float64 }

func identity() affine { return affine{a: 1, d: 1} }

func (m affine) apply(p geom.Vec) geom.Vec {
	return geom.Vec{X: m.a*p.X + m.c*p.Y + m.e, Y: m.b*p.X + m.d*p.Y + m.f}
}

// then returns the transformation applying m first and then n.
func (m affine) then(n affine) affine {
	return affine{
		a: n.a*m.a + n.c*m.b, b: n.b*m.a + n.d*m.b,
		c: n.a*m.c + n.c*m.d, d: n.b*m.c + n.d*m.d,
		e: n.a*m.e + n.c*m.f + n.e, f: n.b*m.e + n.d*m.f + n.f,
	}
}

func translate(x, y float64) affine { return affine{a: 1, d: 1, e: x, f: y} }
func scale(x, y float64) affine     { return affine{a: x, d: y} }
func rotate(deg float64) affine {
	s, c := math.Sincos(deg * math.Pi / 180)
	return affine{a: c, b: s, c: -s, d: c}
}

// frame is the placement of a shape in slide coordinates (EMU, y down).
type frame struct {
	center geom.Vec
	w, h   float64
	rot    float64 // degrees, clockwise
	flipH  bool
	flipV  bool
}

// local maps a point of the box (0,0)-(w,h) into slide coordinates.
func (f frame) local(p geom.Vec) geom.Vec {
	d := geom.Vec{X: p.X - f.w/2, Y: p.Y - f.h/2}
	if f.flipH {
		d.X = -d.X
	}
	if f.flipV {
		d.Y = -d.Y
	}
	return rotate(f.rot).apply(d).Add(f.center)
}

// frameOf returns the frame of a shape: its xfrm mapped by the
// transformation of the enclosing groups.
func frameOf(x *elem, m affine) (frame, bool) {
	off, ext := x.child("off"), x.child("ext")
	if off == nil || ext == nil {
		return frame{}, false
	}
	w, h := ext.num("cx", 0), ext.num("cy", 0)
	c := geom.Vec{X: off.num("x", 0) + w/2, Y: off.num("y", 0) + h/2}
	sx, sy := math.Hypot(m.a, m.b), math.Hypot(m.c, m.d)
	f := frame{center: m.apply(c), w: w * sx, h: h * sy, rot: x.num("rot", 0)/60000 + math.Atan2(m.b, m.a)*180/math.Pi,
		flipH: x.flag("flipH"), flipV: x.flag("flipV")}
	if m.a*m.d-m.b*m.c < 0 {
		f.flipH = !f.flipH
	}
	return f, true
}

// groupTransform returns the transformation of the child coordinates of a
// group.
func groupTransform(x *elem, m affine) affine {
	off, ext, choff, chext := x.child("off"), x.child("ext"), x.child("chOff"), x.child("chExt")
	if off == nil || ext == nil || choff == nil || chext == nil {
		return m
	}
	w, h := ext.num("cx", 0), ext.num("cy", 0)
	cw, ch := chext.num("cx", 0), chext.num("cy", 0)
	sx, sy := 1.0, 1.0
	if cw > 0 {
		sx = w / cw
	}
	if ch > 0 {
		sy = h / ch
	}
	cx, cy := off.num("x", 0)+w/2, off.num("y", 0)+h/2
	g := translate(-choff.num("x", 0), -choff.num("y", 0)).then(scale(sx, sy)).then(translate(off.num("x", 0), off.num("y", 0)))
	fx, fy := 1.0, 1.0
	if x.flag("flipH") {
		fx = -1
	}
	if x.flag("flipV") {
		fy = -1
	}
	g = g.then(translate(-cx, -cy)).then(scale(fx, fy)).then(rotate(x.num("rot", 0) / 60000)).then(translate(cx, cy))
	return g.then(m)
}

// user maps slide coordinates (EMU, y down) to the coordinates of the
// description (units, y up).
func (r *reader) user(p geom.Vec) geom.Vec {
	return geom.Vec{X: p.X / ooxml.EMUPerUnit, Y: (r.height - p.Y) / ooxml.EMUPerUnit}
}

func units(emu float64) float64 { return emu / ooxml.EMUPerUnit }

////////////////////////////////////////////////////////////////////////////////
// shapes

func (r *reader) tree(tree *elem, m affine) error {
	for _, k := range tree.kids {
		nv := nvProps(k)
		if nv != nil && nv.child("cNvPr").flag("hidden") {
			continue
		}
		var err error
		switch k.name {
		case "grpSp":
			err = r.tree(k, groupTransform(k.path("grpSpPr", "xfrm"), m))
		case "sp":
			err = r.shape(k, m)
		case "cxnSp":
			err = r.connector(k, m)
		case "pic":
			err = r.picture(k, m)
		case "graphicFrame":
			r.note("tables, charts and diagrams (%s)", nv.child("cNvPr").attr("name"))
		case "contentPart":
			r.note("ink")
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *reader) info(e *elem) *shapeInfo {
	return r.ids[nvProps(e).child("cNvPr").attr("id")]
}

// placeholder returns the placeholder of a shape: type and index.
func placeholder(sp *elem) (*elem, string) {
	ph := nvProps(sp).path("nvPr", "ph")
	if ph == nil {
		return nil, ""
	}
	t := ph.attr("type")
	if t == "" {
		t = "body"
	}
	return ph, t
}

// inheritedXfrm returns the position of a placeholder from the layout or
// the master.
func (r *reader) inheritedXfrm(ph *elem, typ string) *elem {
	for _, doc := range []*elem{r.layout, r.master} {
		if sp := r.placeholderIn(doc, ph, typ); sp != nil {
			if x := sp.path("spPr", "xfrm"); x != nil {
				return x
			}
		}
	}
	return nil
}

// inherited returns the placeholder of the layout or master matching a
// placeholder of the slide.
func (r *reader) inherited(ph *elem, typ string) *elem {
	for _, doc := range []*elem{r.layout, r.master} {
		if sp := r.placeholderIn(doc, ph, typ); sp != nil {
			return sp
		}
	}
	return nil
}

// mergeBody returns a placeholder with the body properties of a layout
// placeholder merged with those of the master placeholder.
func mergeBody(layout, master *elem) *elem {
	if layout == nil {
		return master
	}
	b := &elem{name: "bodyPr", attrs: map[string]string{}}
	for _, s := range []*elem{master, layout} {
		if sb := s.path("txBody", "bodyPr"); sb != nil {
			for k, v := range sb.attrs {
				b.attrs[k] = v
			}
			b.kids = append(b.kids, sb.kids...)
		}
	}
	body := &elem{name: "txBody", kids: []*elem{b}}
	if p := layout.path("txBody", "p"); p != nil {
		body.kids = append(body.kids, p)
	}
	return &elem{name: "sp", kids: []*elem{layout.child("nvSpPr"), layout.child("spPr"), body}}
}

// placeholderIn returns the placeholder of a layout or master matching a
// placeholder: by index, else by type.
func (r *reader) placeholderIn(doc, ph *elem, typ string) *elem {
	var byType *elem
	for _, sp := range doc.path("cSld", "spTree").children("sp") {
		p, t := placeholder(sp)
		if p == nil {
			continue
		}
		if ph.has("idx") && p.attr("idx") == ph.attr("idx") {
			return sp
		}
		if byType == nil && t == typ {
			byType = sp
		}
	}
	return byType
}

func (r *reader) shape(sp *elem, m affine) error {
	info := r.info(sp)
	spPr := sp.child("spPr")
	xfrm := spPr.child("xfrm")
	ph, phType := placeholder(sp)
	var inh *elem
	if ph != nil {
		switch phType {
		case "title", "ctrTitle", "subTitle":
			if !r.titles {
				return nil
			}
		case "dt", "ftr", "sldNum", "hdr", "pic", "chart", "tbl", "dgm", "media", "clipArt":
			return nil
		}
		inh = r.inherited(ph, phType)
		if m := r.placeholderIn(r.master, ph, phType); m != nil && m != inh {
			inh = mergeBody(inh, m)
		}
		if xfrm == nil {
			xfrm = r.inheritedXfrm(ph, phType)
		}
	}
	f, ok := frameOf(xfrm, m)
	if !ok {
		r.note("shapes without position (%s)", info.name)
		return nil
	}
	style := sp.child("style")
	el := newMap(true)
	el.add("name", info.name)

	geo := spPr.child("prstGeom")
	prst := geo.attr("prst")
	if geo == nil && spPr.child("custGeom") == nil {
		prst = "rect"
	}
	switch prst {
	case "line", "straightConnector1", "bentConnector2", "bentConnector3", "bentConnector4",
		"curvedConnector2", "curvedConnector3", "curvedConnector4":
		return r.line(sp, info, f, prst, geo)
	}

	fill := r.fill(spPr, style)
	stroke := r.stroke(spPr, style)
	textOnly := fill == nil && stroke == nil && (sp.path("nvSpPr", "cNvSpPr").flag("txBox") || ph != nil)
	txt := r.text(sp, style, inh, f, !textOnly)
	textOnly = textOnly && txt != nil

	if textOnly {
		el.add("type", "text")
		at, anchor := r.textAnchor(sp, inh, f)
		el.add("at", point(r.user(at)))
		if anchor != "" {
			el.add("anchor", anchor)
		}
		r.rotation(el, f)
		// the alignment in the box follows the anchor (the box is measured with
		// the metrics of the font, the text may be rendered with another one)
		if !hasKey(txt.node, "align") {
			switch {
			case strings.HasSuffix(anchor, "w"):
				(&mapping{txt.node}).add("align", "left")
			case strings.HasSuffix(anchor, "e"):
				(&mapping{txt.node}).add("align", "right")
			}
		}
		el.add("text", txt.node)
		r.add(el, sp)
		return nil
	}

	var extra *mapping // a further element (stroke of open edges)
	// geometry
	switch {
	case prst == "rect" || prst == "flowChartProcess":
		r.box(el, "rect", f)
	case prst == "roundRect" || prst == "flowChartAlternateProcess" || prst == "flowChartTerminator":
		r.box(el, "rect", f)
		a := adj(geo, "adj", 16667)
		if prst == "flowChartTerminator" {
			a = 0.5
		}
		corners := newMap(true)
		corners.add("size", math.Min(units(f.w), units(f.h))*a)
		corners.add("style", "round")
		el.add("corners", corners.Node)
	case prst == "ellipse" || prst == "flowChartConnector":
		r.box(el, "ellipse", f)
	case prst == "diamond" || prst == "flowChartDecision":
		r.box(el, "diamond", f)
	case prst == "pie" || prst == "blockArc" || prst == "donut":
		from, to, inner, _ := presetSector(prst, geo, f.w, f.h)
		r.box(el, "ellipse", f)
		el.add("anchor", "c") // the center of the ellipse, not of the sector
		if f.flipH != f.flipV {
			// mirrored: the angles are mirrored at the vertical axis
			from, to = 180-to, 180-from
		}
		if f.flipV {
			from, to = from+180, to+180
		}
		sec := newMap(true)
		sec.add("from", normDeg(from))
		sec.add("to", normDeg(to))
		if inner > 0 {
			sec.add("inner", inner)
		}
		el.add("sector", sec.Node)
	case prst == "" && spPr.child("custGeom") != nil:
		segs, flat, closed, _, ok := customSegments(spPr.child("custGeom"), f.w, f.h)
		if !ok || len(flat) < 2 {
			r.note("free forms with guides (%s, drawn as rectangle)", info.name)
			r.box(el, "rect", f)
			break
		}
		if !closed && r.arrows(r.lineProps(spPr, style)) != nil {
			// open free forms with line ends: lines
			return r.polyline(sp, info, f, flat)
		}
		if parts, _ := customPaths(spPr.child("custGeom"), f.w, f.h); len(parts) > 1 && stroke != nil {
			// paths only filled and paths only stroked (e.g. open edges):
			// a filled element and a stroked one
			var fs, ss []segment
			var ff, sf []geom.Vec
			split := false
			for _, p := range parts {
				if p.filled {
					fs, ff = append(fs, p.segs...), append(ff, p.flat...)
				}
				if p.stroked {
					ss, sf = append(ss, p.segs...), append(sf, p.flat...)
				}
				split = split || p.filled != p.stroked
			}
			if split && len(ff) > 0 && len(sf) > 0 {
				r.pathElement(el, f, fs, ff)
				extra = newMap(true)
				extra.add("name", info.name+"_stroke")
				r.pathElement(extra, f, ss, sf)
				extra.add("fill", "none")
				extra.add("stroke", stroke)
				stroke = nil
				break
			}
		}
		r.pathElement(el, f, segs, flat)
	default:
		pts := presetPolygon(prst, geo, f.w, f.h)
		if pts == nil {
			r.note("preset shapes %s (drawn as rectangles)", prst)
			r.box(el, "rect", f)
			break
		}
		r.polygon(el, f, pts)
	}
	if fill != nil {
		el.add("fill", fill)
	}
	if stroke != nil {
		el.add("stroke", stroke)
	} else {
		el.add("stroke", "none")
	}
	if sh := r.shadow(spPr, style); sh != nil {
		el.add("shadow", sh)
	}
	if txt != nil {
		el.add("text", txt.node)
	}
	r.add(el, sp)
	if extra != nil {
		r.elems = append(r.elems, extra.Node)
	}
	return nil
}

func (r *reader) add(el *mapping, e *elem) {
	if e.child("spPr").child("scene3d") != nil || e.child("spPr").child("sp3d") != nil {
		r.note("3D effects")
	}
	r.elems = append(r.elems, el.Node)
}

// box sets type, position, size and rotation of a shape.
func (r *reader) box(el *mapping, typ string, f frame) {
	el.add("type", typ)
	el.add("at", point(r.user(f.center)))
	el.add("size", pair(units(f.w), units(f.h)))
	r.rotation(el, f)
}

func (r *reader) rotation(el *mapping, f frame) {
	if rot := normDeg(-f.rot); math.Abs(rot) > 1e-3 {
		el.add("rotate", rot)
	}
}

func normDeg(d float64) float64 {
	d = math.Mod(d, 360)
	if d > 180 {
		d -= 360
	}
	if d <= -180 {
		d += 360
	}
	return d
}

// polygon sets a polygon outline (points of the box, y down).
func (r *reader) polygon(el *mapping, f frame, pts []geom.Vec) {
	// points relative to the center of the frame, flipped, unrotated
	var bb geom.Rect
	loc := make([]geom.Vec, len(pts))
	for i, p := range pts {
		d := geom.Vec{X: p.X - f.w/2, Y: p.Y - f.h/2}
		if f.flipH {
			d.X = -d.X
		}
		if f.flipV {
			d.Y = -d.Y
		}
		loc[i] = d
		bb.Add(d)
	}
	o := bb.Min.Lerp(bb.Max, 0.5)
	el.add("type", "polygon")
	el.add("at", point(r.user(rotate(f.rot).apply(o).Add(f.center))))
	seq := flowSeq()
	for _, d := range loc {
		seq.Content = append(seq.Content, pair(units(d.X-o.X), -units(d.Y-o.Y)))
	}
	el.add("points", seq)
	el.add("anchor", "c") // the center of the box, not the centroid
	r.rotation(el, f)
}

////////////////////////////////////////////////////////////////////////////////
// lines

func (r *reader) connector(cx *elem, m affine) error {
	info := r.info(cx)
	spPr := cx.child("spPr")
	f, ok := frameOf(spPr.child("xfrm"), m)
	if !ok {
		r.note("connectors without position (%s)", info.name)
		return nil
	}
	geo := spPr.child("prstGeom")
	return r.line(cx, info, f, geo.attr("prst"), geo)
}

// line writes a line or connector.
func (r *reader) line(e *elem, info *shapeInfo, f frame, prst string, geo *elem) error {
	w, h := f.w, f.h
	var pts []geom.Vec
	switch prst {
	case "bentConnector2", "curvedConnector2":
		pts = []geom.Vec{v(0, 0), v(w, 0), v(w, h)}
	case "bentConnector3", "curvedConnector3":
		x := w * adj(geo, "adj1", 50000)
		pts = []geom.Vec{v(0, 0), v(x, 0), v(x, h), v(w, h)}
	case "bentConnector4", "curvedConnector4":
		x, y := w*adj(geo, "adj1", 50000), h*adj(geo, "adj2", 50000)
		pts = []geom.Vec{v(0, 0), v(x, 0), v(x, y), v(w, y), v(w, h)}
	default:
		pts = []geom.Vec{v(0, 0), v(w, h)}
	}
	route := ""
	switch {
	case strings.HasPrefix(prst, "curved"):
		route = "curved"
	case strings.HasPrefix(prst, "bent"):
		route = "manhattan"
	}
	abs := make([]geom.Vec, len(pts))
	for i, p := range pts {
		abs[i] = f.local(p)
	}
	return r.lineElement(e, info, abs, route)
}

// polyline writes an open free form as line.
func (r *reader) polyline(e *elem, info *shapeInfo, f frame, pts []geom.Vec) error {
	abs := make([]geom.Vec, len(pts))
	for i, p := range pts {
		abs[i] = f.local(p)
	}
	return r.lineElement(e, info, abs, "")
}

func (r *reader) lineElement(e *elem, info *shapeInfo, pts []geom.Vec, route string) error {
	spPr := e.child("spPr")
	style := e.child("style")
	el := newMap(true)
	el.add("name", info.name)
	el.add("type", "line")
	cn := e.path("nvCxnSpPr", "cNvCxnSpPr")
	from, to := r.endpoint(cn.child("stCxn"), pts[0]), r.endpoint(cn.child("endCxn"), pts[len(pts)-1])
	el.add("from", from)
	// curved connectors between shapes: the curve follows the anchors
	connected := !strings.HasPrefix(from, "(") && !strings.HasPrefix(to, "(")
	if len(pts) > 2 && !(route == "curved" && connected) {
		seq := flowSeq()
		for _, p := range pts[1 : len(pts)-1] {
			seq.Content = append(seq.Content, scalar(point(r.user(p))))
		}
		el.add("via", seq)
	}
	el.add("to", to)
	if route != "" {
		el.add("route", route)
	}
	ln := r.lineProps(spPr, style)
	if s := r.strokeOf(ln, style); s != nil {
		el.add("stroke", s)
	} else {
		el.add("stroke", "none")
	}
	if a := r.arrows(ln); a != nil {
		el.add("arrow", a)
	}
	if sh := r.shadow(spPr, style); sh != nil {
		el.add("shadow", sh)
	}
	r.add(el, e)
	return nil
}

// endpoint returns a line end: the anchor of a connected shape or the
// point.
func (r *reader) endpoint(cxn *elem, p geom.Vec) string {
	if cxn != nil {
		if info := r.ids[cxn.attr("id")]; info != nil {
			idx, err := strconv.Atoi(cxn.attr("idx"))
			if err == nil && idx >= 0 && idx < len(info.sites) {
				return info.name + "." + info.sites[idx]
			}
		}
	}
	return point(r.user(p))
}

var lineEnds = map[string]string{"triangle": "triangle", "stealth": "stealth", "arrow": "vee", "diamond": "diamond", "oval": "circle"}

func (r *reader) arrows(ln *elem) *yaml.Node {
	if ln == nil {
		return nil
	}
	width := units(ln.num("w", 9525))
	res := newMap(true)
	for _, e := range []struct{ tag, key string }{{"headEnd", "start"}, {"tailEnd", "end"}} {
		he := ln.child(e.tag)
		typ := lineEnds[he.attr("type")]
		if typ == "" {
			continue
		}
		h := newMap(true)
		h.add("type", typ)
		factor := map[string]float64{"sm": 2, "med": 3, "lg": 5}
		l, wd := factor[he.attr("len")], factor[he.attr("w")]
		if l == 0 {
			l = 3
		}
		if wd == 0 {
			wd = 3
		}
		h.add("size", math.Max(l*width, 4))
		h.add("width", math.Max(wd*width, 3))
		res.add(e.key, h.Node)
	}
	if len(res.Content) == 0 {
		return nil
	}
	return res.Node
}

////////////////////////////////////////////////////////////////////////////////
// fill, stroke, shadow

// fillOf translates the fill of a list of properties (spPr children); ok
// reports whether a fill is given.
func (r *reader) fillOf(props []*elem, phClr *rgba) (*yaml.Node, bool) {
	res := &resolver{th: r.th, phClr: phClr}
	for _, e := range props {
		switch e.name {
		case "noFill":
			return scalar("none"), true
		case "solidFill":
			c, ok := res.color(e.kids)
			if !ok {
				return nil, true
			}
			return colorValue(c, "color"), true
		case "gradFill":
			return r.gradient(e, res), true
		case "pattFill":
			fg, _ := res.color(e.path("fgClr").kids)
			bg, okb := res.color(e.path("bgClr").kids)
			m := newMap(true)
			m.add("pattern", strings.ToLower(e.attr("prst")))
			m.add("color", fg.hex())
			if okb {
				m.add("background", bg.hex())
			}
			return m.Node, true
		case "blipFill":
			r.note("picture fills")
			return nil, true
		case "grpFill":
			r.note("group fills")
			return nil, true
		}
	}
	return nil, false
}

func (r *reader) fill(spPr, style *elem) *yaml.Node {
	if n, ok := r.fillOf(spPr.kids, nil); ok {
		if n != nil && n.Value == "none" {
			return nil
		}
		return n
	}
	ref := style.child("fillRef")
	idx := int(ref.num("idx", 0))
	if ref == nil || idx == 0 {
		return nil
	}
	c, ok := (&resolver{th: r.th}).color(ref.kids)
	var list []*elem
	switch {
	case idx >= 1001 && idx-1001 < len(r.th.bgs):
		list = r.th.bgs[idx-1001 : idx-1000]
	case idx >= 1 && idx-1 < len(r.th.fills):
		list = r.th.fills[idx-1 : idx]
	}
	var ph *rgba
	if ok {
		ph = &c
	}
	n, _ := r.fillOf(list, ph)
	if n != nil && n.Value == "none" {
		return nil
	}
	return n
}

func (r *reader) gradient(g *elem, res *resolver) *yaml.Node {
	gr := newMap(true)
	type stop struct {
		pos float64
		c   rgba
	}
	var stops []stop
	for _, gs := range g.path("gsLst").children("gs") {
		if c, ok := res.color(gs.kids); ok {
			stops = append(stops, stop{gs.num("pos", 0) / 100000, c})
		}
	}
	sort.SliceStable(stops, func(i, j int) bool { return stops[i].pos < stops[j].pos })
	if p := g.child("path"); p != nil {
		gr.add("type", "radial")
		fr := p.child("fillToRect")
		cx := (fr.num("l", 50000) + 100000 - fr.num("r", 50000)) / 200000
		cy := (fr.num("t", 50000) + 100000 - fr.num("b", 50000)) / 200000
		if math.Abs(cx-0.5) > 1e-3 || math.Abs(cy-0.5) > 1e-3 {
			gr.add("center", pair(cx, 1-cy))
		}
		gr.add("radius", 0.71) // the path gradient reaches the corners
	} else {
		ang := g.child("lin").num("ang", 0) / 60000
		if a := normDeg(-ang); a != 0 {
			gr.add("angle", a)
		}
	}
	seq := flowSeq()
	for _, s := range stops {
		m := newMap(true)
		m.add("color", s.c.hex())
		m.add("offset", s.pos)
		if s.c.a < 1 {
			m.add("opacity", s.c.a)
		}
		seq.Content = append(seq.Content, m.Node)
	}
	gr.add("stops", seq)
	f := newMap(true)
	f.add("gradient", gr.Node)
	return f.Node
}

// lineProps returns the line properties of a shape, the line style of
// the theme as default.
func (r *reader) lineProps(spPr, style *elem) *elem {
	ln := spPr.child("ln")
	ref := style.child("lnRef")
	idx := int(ref.num("idx", 0))
	if ref == nil || idx < 1 || idx > len(r.th.lines) {
		return ln
	}
	def := r.th.lines[idx-1]
	if ln == nil {
		return def
	}
	// merge: attributes and children of the shape override the style
	m := &elem{name: "ln", attrs: map[string]string{}}
	for k, v := range def.attrs {
		m.attrs[k] = v
	}
	for k, v := range ln.attrs {
		m.attrs[k] = v
	}
	m.kids = append(m.kids, ln.kids...)
	have := map[string]bool{}
	for _, k := range ln.kids {
		have[fillGroup(k.name)] = true
	}
	for _, k := range def.kids {
		if !have[fillGroup(k.name)] {
			m.kids = append(m.kids, k)
		}
	}
	return m
}

func fillGroup(n string) string {
	switch n {
	case "noFill", "solidFill", "gradFill", "pattFill":
		return "fill"
	case "prstDash", "custDash":
		return "dash"
	case "round", "bevel", "miter":
		return "join"
	}
	return n
}

func (r *reader) stroke(spPr, style *elem) *yaml.Node {
	return r.strokeOf(r.lineProps(spPr, style), style)
}

var dashes = map[string][]float64{
	"dash": {4, 3}, "dashDot": {4, 3, 1, 3}, "dot": {1, 3}, "lgDash": {8, 3}, "lgDashDot": {8, 3, 1, 3},
	"lgDashDotDot": {8, 3, 1, 3, 1, 3}, "sysDash": {3, 1}, "sysDot": {1, 1}, "sysDashDot": {3, 1, 1, 1},
	"sysDashDotDot": {3, 1, 1, 1, 1, 1},
}

func (r *reader) strokeOf(ln, style *elem) *yaml.Node {
	if ln == nil {
		return nil
	}
	var phClr *rgba
	if ref := style.child("lnRef"); ref != nil {
		if c, ok := (&resolver{th: r.th}).color(ref.kids); ok {
			phClr = &c
		}
	}
	res := &resolver{th: r.th, phClr: phClr}
	var c rgba
	found := false
	for _, k := range ln.kids {
		switch k.name {
		case "noFill":
			return nil
		case "solidFill":
			c, found = res.color(k.kids)
		case "gradFill", "pattFill":
			if gs := k.path("gsLst", "gs"); gs != nil {
				c, found = res.color(gs.kids)
			} else {
				c, found = res.color(k.path("fgClr").kids)
			}
		}
	}
	if !found {
		return nil
	}
	m := newMap(true)
	width := units(ln.num("w", 9525))
	m.add("width", width)
	m.add("color", c.hex())
	if c.a < 1 {
		m.add("opacity", c.a)
	}
	var dash []float64
	if d := dashes[ln.child("prstDash").attr("val")]; d != nil {
		for _, x := range d {
			dash = append(dash, x*width)
		}
	} else if cd := ln.child("custDash"); cd != nil {
		for _, ds := range cd.children("ds") {
			dash = append(dash, ds.num("d", 100000)/100000*width, ds.num("sp", 100000)/100000*width)
		}
	}
	if len(dash) > 0 {
		// PowerPoint includes round and square caps in the dashes, SVG adds them
		if c := ln.attr("cap"); c == "rnd" || c == "sq" {
			for i := 0; i+1 < len(dash); i += 2 {
				dash[i], dash[i+1] = math.Max(dash[i]-width, 0.01), dash[i+1]+math.Min(dash[i], width)
			}
		}
		seq := flowSeq()
		for _, x := range dash {
			seq.Content = append(seq.Content, number(x))
		}
		m.add("dash", seq)
	}
	if cap := map[string]string{"rnd": "round", "sq": "square"}[ln.attr("cap")]; cap != "" {
		m.add("cap", cap)
	}
	switch {
	case ln.child("round") != nil:
		m.add("join", "round")
	case ln.child("bevel") != nil:
		m.add("join", "bevel")
	}
	return m.Node
}

func (r *reader) shadow(spPr, style *elem) *yaml.Node {
	eff := spPr.child("effectLst")
	var phClr *rgba
	if eff == nil {
		ref := style.child("effectRef")
		idx := int(ref.num("idx", 0))
		if ref == nil || idx < 1 || idx > len(r.th.effs) {
			return nil
		}
		eff = r.th.effs[idx-1].child("effectLst")
		if c, ok := (&resolver{th: r.th}).color(ref.kids); ok {
			phClr = &c
		}
	}
	for _, k := range eff.kids {
		switch k.name {
		case "innerShdw", "glow", "softEdge", "reflection", "prstShdw":
			r.note("effects %s", k.name)
		}
	}
	sh := eff.child("outerShdw")
	if sh == nil {
		return nil
	}
	c, ok := (&resolver{th: r.th, phClr: phClr}).color(sh.kids)
	if !ok {
		c = rgba{0, 0, 0, 1}
	}
	dist := units(sh.num("dist", 0))
	dir := sh.num("dir", 0) / 60000 * math.Pi / 180
	m := newMap(true)
	m.add("dx", dist*math.Cos(dir))
	m.add("dy", -dist*math.Sin(dir))
	m.add("blur", units(sh.num("blurRad", 0))/2)
	m.add("color", c.hex())
	m.add("opacity", c.a)
	return m.Node
}

func colorValue(c rgba, key string) *yaml.Node {
	if c.a >= 1 {
		return scalar(c.hex())
	}
	m := newMap(true)
	m.add(key, c.hex())
	m.add("opacity", c.a)
	return m.Node
}

// background returns the background color of the slide.
func (r *reader) background() string {
	for _, doc := range []*elem{r.slide, r.layout, r.master} {
		bg := doc.path("cSld", "bg")
		if bg == nil {
			continue
		}
		if pr := bg.child("bgPr"); pr != nil {
			if n, ok := r.fillOf(pr.kids, nil); ok {
				if n != nil && n.Kind == yaml.ScalarNode && n.Value != "none" {
					return n.Value
				}
				return ""
			}
		}
		if ref := bg.child("bgRef"); ref != nil {
			if c, ok := (&resolver{th: r.th}).color(ref.kids); ok {
				return c.hex()
			}
		}
		return ""
	}
	return ""
}

////////////////////////////////////////////////////////////////////////////////
// YAML nodes

type mapping struct{ *yaml.Node }

func newMap(flow bool) *mapping {
	n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	if flow {
		n.Style = yaml.FlowStyle
	}
	return &mapping{n}
}

func (m *mapping) add(key string, value any) {
	var v *yaml.Node
	switch x := value.(type) {
	case *yaml.Node:
		v = x
	case string:
		v = scalar(x)
	case float64:
		v = number(x)
	case int:
		v = number(float64(x))
	case bool:
		v = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(x)}
	}
	m.Content = append(m.Content, scalar(key), v)
}

func hasKey(n *yaml.Node, key string) bool {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return true
		}
	}
	return false
}

func scalar(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }

func number(f float64) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Value: num(f)}
}

func flowSeq() *yaml.Node {
	return &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: yaml.FlowStyle}
}

// num formats a number with at most two decimals.
func num(f float64) string {
	s := strconv.FormatFloat(math.Round(f*100)/100, 'f', -1, 64)
	if s == "-0" {
		return "0"
	}
	return s
}

func point(p geom.Vec) string { return fmt.Sprintf("(%s;%s)", num(p.X), num(p.Y)) }

func pair(w, h float64) *yaml.Node {
	s := flowSeq()
	s.Content = append(s.Content, number(w), number(h))
	return s
}

// pathElement sets the outline of a free form: a path element with the
// segments (box coordinates, y down) relative to the center of the
// bounding box, flipped, unrotated.
func (r *reader) pathElement(el *mapping, f frame, segs []segment, flat []geom.Vec) {
	loc := func(p geom.Vec) geom.Vec {
		d := geom.Vec{X: p.X - f.w/2, Y: p.Y - f.h/2}
		if f.flipH {
			d.X = -d.X
		}
		if f.flipV {
			d.Y = -d.Y
		}
		return d
	}
	var bb geom.Rect
	for _, p := range flat {
		bb.Add(loc(p))
	}
	o := bb.Min.Lerp(bb.Max, 0.5)
	// user coordinates: units, y up
	us := func(p geom.Vec) string {
		d := loc(p)
		return num(units(d.X-o.X)) + " " + num(-units(d.Y-o.Y))
	}
	mirrored := f.flipH != f.flipV
	var b strings.Builder
	for _, s := range segs {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		switch s.op {
		case 'M', 'L':
			b.WriteString(string(s.op) + " " + us(s.pts[0]))
		case 'C':
			b.WriteString("C " + us(s.pts[0]) + " " + us(s.pts[1]) + " " + us(s.pts[2]))
		case 'A':
			// the sweep flag means clockwise on the screen
			sweep := s.sweep
			if mirrored {
				sweep = !sweep
			}
			fmt.Fprintf(&b, "A %s %s 0 %d %d %s", num(units(s.rx)), num(units(s.ry)), bit(s.large), bit(sweep), us(s.pts[0]))
		case 'Z':
			b.WriteString("Z")
		}
	}
	el.add("type", "path")
	el.add("at", point(r.user(rotate(f.rot).apply(o).Add(f.center))))
	el.add("anchor", "c")
	el.add("path", b.String())
	r.rotation(el, f)
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

var mimeTypes = map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".svg": "image/svg+xml", ".bmp": "image/bmp"}

// picture translates a picture into an image element (the image as data
// URI, the SVG image if given).
func (r *reader) picture(pic *elem, m affine) error {
	info := r.info(pic)
	f, ok := frameOf(pic.path("spPr", "xfrm"), m)
	if !ok {
		r.note("pictures without position (%s)", info.name)
		return nil
	}
	blip := pic.path("blipFill", "blip")
	id := blip.attr("r:embed")
	for _, e := range blip.path("extLst").children("ext") {
		if s := e.child("svgBlip"); s != nil && s.attr("r:embed") != "" {
			id = s.attr("r:embed")
		}
	}
	rels, err := r.p.Rels(r.part)
	if err != nil {
		return err
	}
	var target string
	for _, rel := range rels.Rels {
		if rel.ID == id {
			target = ooxml.Target(r.part, rel)
		}
	}
	data, err := r.p.Get(target)
	if target == "" || err != nil {
		r.note("pictures without image (%s)", info.name)
		return nil
	}
	mime := mimeTypes[strings.ToLower(path.Ext(target))]
	if mime == "" || mime == "image/bmp" {
		r.note("pictures of type %s (%s)", path.Ext(target), info.name)
		return nil
	}
	if pic.path("blipFill", "srcRect") != nil {
		r.note("cropped pictures (%s, the whole image is shown)", info.name)
	}
	el := newMap(true)
	el.add("name", info.name)
	el.add("type", "image")
	el.add("at", point(r.user(f.center)))
	el.add("size", pair(units(f.w), units(f.h)))
	el.add("fit", "fill")
	r.rotation(el, f)
	if st := r.stroke(pic.child("spPr"), pic.child("style")); st != nil {
		el.add("stroke", st)
	}
	if sh := r.shadow(pic.child("spPr"), pic.child("style")); sh != nil {
		el.add("shadow", sh)
	}
	el.add("src", "data:"+mime+";base64,"+base64.StdEncoding.EncodeToString(data))
	r.add(el, pic)
	return nil
}

// set replaces the value of a key added before.
func (m *mapping) set(key, value string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = scalar(value)
			return
		}
	}
	m.add(key, value)
}
