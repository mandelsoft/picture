package pptx

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/internal/ooxml"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/renderer"
)

// drawing is the content of a slide as PowerPoint shapes: the elements of
// the scene become shapes (preset geometries for rectangles and
// ellipses, free forms otherwise) with their texts, lines become
// connectors or free form lines with native line ends where possible.
type drawing struct {
	scene *renderer.Scene
	name  string
	// omml: formulas as PowerPoint formulas instead of outlines
	omml bool
}

func (d drawing) size() (float64, float64) {
	return d.scene.Canvas.Width(), d.scene.Canvas.Height()
}

func (d drawing) shapes(p *ooxml.Package, part string, rels *ooxml.Relationships, area ooxml.Rect, id int) ([]byte, error) {
	w := &shapeWriter{
		pkg:    p,
		part:   part,
		rels:   rels,
		k:      float64(area.W) / d.scene.Canvas.Width(),
		origin: d.scene.Canvas.Min,
		off:    geom.Vec{X: float64(area.X), Y: float64(area.Y)},
		id:     id + 1,
		omml:   d.omml,
	}
	w.conn = newConnection(d.scene.Items)
	if bg := d.scene.Background; bg != nil {
		c := d.scene.Canvas
		w.shape("background", rectPath(c.Min, c.Max), "rect", geom.Identity(), 0, c,
			renderer.Paint{Color: *bg, Opacity: bg.A}, renderer.Stroke{None: true}, effects{}, nil, 1)
	}
	if err := w.items(d.scene.Items, 1, effects{}); err != nil {
		return nil, err
	}
	if w.err != nil {
		return nil, w.err
	}
	// all shapes in one group: the picture is moved as a whole
	var b strings.Builder
	fmt.Fprintf(&b, `<p:grpSp><p:nvGrpSpPr><p:cNvPr id="%d" name="%s"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>`, id, esc(d.name))
	fmt.Fprintf(&b, `<p:grpSpPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/><a:chOff x="%[1]d" y="%[2]d"/><a:chExt cx="%[3]d" cy="%[4]d"/></a:xfrm></p:grpSpPr>`,
		area.X, area.Y, area.W, area.H)
	b.WriteString(w.conn.resolve(w.b.String()))
	b.WriteString(`</p:grpSp>`)
	return []byte(b.String()), nil
}

type shapeWriter struct {
	b      strings.Builder
	pkg    *ooxml.Package
	part   string
	rels   *ooxml.Relationships
	err    error
	k      float64 // EMU per canvas unit
	origin geom.Vec
	off    geom.Vec
	id     int
	conn   *connection
	// omml: formulas as PowerPoint formulas, choice: writing the choice
	// of the formulas (else their fallback)
	omml, choice, fallback bool
}

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// emu maps a canvas point to slide coordinates.
func (w *shapeWriter) emu(p geom.Vec) (int64, int64) {
	q := p.Sub(w.origin).Mul(w.k).Add(w.off)
	return int64(math.Round(q.X)), int64(math.Round(q.Y))
}

func (w *shapeWriter) len(v float64) int64 { return int64(math.Round(v * w.k)) }

// pt returns a size in hundredths of a point (font sizes).
func (w *shapeWriter) pt(v float64) int64 { return int64(math.Round(v * w.k / 12700 * 100)) }

func (w *shapeWriter) nextID() int {
	w.id++
	return w.id - 1
}

func (w *shapeWriter) items(items []renderer.Item, opacity float64, shadow effects) error {
	for _, it := range items {
		if err := w.item(it, opacity, shadow); err != nil {
			return err
		}
	}
	return nil
}

// item writes the shapes of an item; the shapes of an element with more
// than one shape (components, groups, shapes and lines with separate
// texts, texts following lines or outlines) are grouped.
func (w *shapeWriter) item(it renderer.Item, opacity float64, shadow effects) error {
	start, id := w.b.Len(), w.id
	if err := w.element(it, opacity, shadow); err != nil {
		return err
	}
	if w.id-id > 1 {
		w.group(start, itemName(it))
	}
	return nil
}

func itemName(it renderer.Item) string {
	switch v := it.(type) {
	case *renderer.Group:
		return v.Name
	case *renderer.Shape:
		return v.Name
	case *renderer.Line:
		return v.Name
	}
	return ""
}

var xfrmRE = regexp.MustCompile(`<a:off x="(-?\d+)" y="(-?\d+)"/><a:ext cx="(\d+)" cy="(\d+)"/>`)

// group wraps the shapes written since start into a group shape (with the
// bounds of the shapes, without scaling).
func (w *shapeWriter) group(start int, name string) {
	all := w.b.String()
	seg := all[start:]
	x0, y0, x1, y1 := int64(math.MaxInt64), int64(math.MaxInt64), int64(math.MinInt64), int64(math.MinInt64)
	for _, m := range xfrmRE.FindAllStringSubmatch(seg, -1) {
		x, _ := strconv.ParseInt(m[1], 10, 64)
		y, _ := strconv.ParseInt(m[2], 10, 64)
		cx, _ := strconv.ParseInt(m[3], 10, 64)
		cy, _ := strconv.ParseInt(m[4], 10, 64)
		x0, y0 = min(x0, x), min(y0, y)
		x1, y1 = max(x1, x+cx), max(y1, y+cy)
	}
	if x0 > x1 {
		return
	}
	if name == "" {
		name = "group"
	}
	w.b.Reset()
	w.b.WriteString(all[:start])
	fmt.Fprintf(&w.b, `<p:grpSp><p:nvGrpSpPr><p:cNvPr id="%d" name="%s"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>`, w.nextID(), esc(name))
	fmt.Fprintf(&w.b, `<p:grpSpPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/><a:chOff x="%[1]d" y="%[2]d"/><a:chExt cx="%[3]d" cy="%[4]d"/></a:xfrm></p:grpSpPr>`,
		x0, y0, x1-x0, y1-y0)
	w.b.WriteString(seg)
	w.b.WriteString(`</p:grpSp>`)
}

func (w *shapeWriter) element(it renderer.Item, opacity float64, shadow effects) error {
	switch v := it.(type) {
	case *renderer.Group:
		sh := shadow.with(v.Shadow, v.Glow).blurred(v.Blur)
		if err := w.items(v.Items, opacity*v.Opacity, sh); err != nil {
			return err
		}
		for _, t := range v.Labels {
			w.textBox(v.Name, t, opacity*v.Opacity, sh)
		}
	case *renderer.Shape:
		sh := shadow.with(v.Shadow, v.Glow).blurred(v.Blur)
		op := opacity * v.Opacity
		var inner *renderer.Text
		for _, t := range v.Labels {
			if t.Inner && v.Geometry != "" && embeddable(v, t) && !hasFormula(t) {
				inner = t
			}
		}
		switch {
		case v.Image != nil:
			w.image(v, sh, op)
			if inner != nil {
				w.textBox(v.Name, inner, op, sh)
			}
		case v.StrokePath != nil:
			w.openShape(v, sh, inner, op)
		case v.Geometry != "":
			w.shape(v.Name, v.Outline, v.Geometry, v.Frame, v.Frame.Rot, v.Box, v.Fill, v.Stroke, sh, inner, op)
		}
		for _, t := range v.Labels {
			if t != inner {
				w.textBox(v.Name, t, op, sh)
			}
		}
	case *renderer.Line:
		sh := shadow.with(v.Shadow, v.Glow).blurred(v.Blur)
		op := opacity * v.Opacity
		w.line(v, op, sh)
		if err := w.items(v.Symbols, op, sh); err != nil {
			return err
		}
		for _, t := range v.Labels {
			w.textBox(v.Name, t, op, sh)
		}
	case *renderer.Text:
		w.textBox("", it.(*renderer.Text), opacity, shadow)
	}
	return nil
}

// embeddable reports whether the text of a shape can be its text body:
// not rotated or stretched relative to the shape.
func embeddable(s *renderer.Shape, t *renderer.Text) bool {
	return math.Abs(norm(t.Frame.Rot-s.Frame.Rot)) < 1e-6 && t.ScaleX == 1 && t.ScaleY == 1 && math.Abs(t.Frame.S-s.Frame.S) < 1e-9
}

func norm(deg float64) float64 {
	deg = math.Mod(deg, 360)
	if deg > 180 {
		deg -= 360
	}
	if deg < -180 {
		deg += 360
	}
	return deg
}

// rot returns the rotation attribute of a canvas rotation (counter clockwise
// in the coordinates of the description).
func rotAttr(rot float64) string {
	r := int64(math.Round(math.Mod(-rot+360*4, 360) * 60000))
	if r == 0 || r == 21600000 {
		return ""
	}
	return fmt.Sprintf(` rot="%d"`, r)
}

func rectPath(min, max geom.Vec) renderer.Path {
	return renderer.Path{
		{Op: 'M', Points: []geom.Vec{min}}, {Op: 'L', Points: []geom.Vec{{X: max.X, Y: min.Y}}},
		{Op: 'L', Points: []geom.Vec{max}}, {Op: 'L', Points: []geom.Vec{{X: min.X, Y: max.Y}}}, {Op: 'Z'},
	}
}

// box returns the frame of a shape on the slide: the outline is mapped
// into the unrotated local box (in EMU) of the shape.
type box struct {
	x, y, w, h int64
	local      func(geom.Vec) geom.Vec // canvas -> EMU in the box
}

func (w *shapeWriter) box(frame geom.Xform, rot float64, outline renderer.Path, fallback geom.Rect) box {
	// unrotated canvas coordinates around the frame origin
	un := func(p geom.Vec) geom.Vec { return p.Sub(frame.T).Rotate(-rot) }
	var bb geom.Rect
	for _, s := range outline {
		for _, p := range s.Points {
			bb.Add(un(p))
		}
	}
	if !bb.Valid {
		bb = geom.Rect{Min: fallback.Min.Mul(frame.S), Max: fallback.Max.Mul(frame.S), Valid: true}
	}
	c := frame.T.Add(bb.Min.Lerp(bb.Max, 0.5).Rotate(rot))
	cw, ch := bb.Width()*w.k, bb.Height()*w.k
	cx, cy := w.emu(c)
	b := box{x: cx - int64(math.Round(cw/2)), y: cy - int64(math.Round(ch/2)), w: int64(math.Round(cw)), h: int64(math.Round(ch))}
	b.local = func(p geom.Vec) geom.Vec { return un(p).Sub(bb.Min).Mul(w.k) }
	return b
}

// shape writes a closed shape with an optional inner text.
func (w *shapeWriter) shape(name string, outline renderer.Path, geometry string, frame geom.Xform, rot float64, local geom.Rect,
	fill renderer.Paint, st renderer.Stroke, sh effects, text *renderer.Text, opacity float64) {
	bx := w.box(frame, rot, outline, local)
	if name == "" {
		name = "shape"
	}
	b := &w.b
	id := w.nextID()
	fmt.Fprintf(b, `<p:sp><p:nvSpPr><p:cNvPr id="%d" name="%s"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr>`, id, esc(name))
	fmt.Fprintf(b, `<a:xfrm%s><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`, rotAttr(rot), bx.x, bx.y, bx.w, bx.h)
	switch geometry {
	case "rect", "ellipse":
		w.sites(name, geometry, id, bx)
		fmt.Fprintf(b, `<a:prstGeom prst="%s"><a:avLst/></a:prstGeom>`, geometry)
	default:
		w.custGeomParts(bx, w.sites(name, "", id, bx), geomPart{outline, ""})
	}
	b.WriteString(w.paint(fill, opacity))
	b.WriteString(w.stroke(st, opacity, "", ""))
	b.WriteString(w.shadow(sh, opacity))
	b.WriteString(`</p:spPr>`)
	if text != nil {
		w.textBody(text, bx, frame, rot, opacity)
	}
	b.WriteString(`</p:sp>`)
}

func (w *shapeWriter) custGeom(path renderer.Path, bx box, closed bool) {
	attrs := ""
	if !closed {
		attrs = ` fill="none"`
	}
	w.custGeomParts(bx, "", geomPart{path, attrs})
}

// geomPart is a path of a custom geometry with its attributes (fill,
// stroke).
type geomPart struct {
	path  renderer.Path
	attrs string
}

// custGeomParts writes a free form with its connection sites (cxn: the
// children of cxnLst).
func (w *shapeWriter) custGeomParts(bx box, cxn string, parts ...geomPart) {
	b := &w.b
	b.WriteString(`<a:custGeom><a:avLst/><a:gdLst/><a:ahLst/>`)
	if cxn == "" {
		b.WriteString(`<a:cxnLst/>`)
	} else {
		b.WriteString(`<a:cxnLst>` + cxn + `</a:cxnLst>`)
	}
	b.WriteString(`<a:rect l="0" t="0" r="r" b="b"/><a:pathLst>`)
	for _, part := range parts {
		w.pathPart(part, bx)
	}
	b.WriteString(`</a:pathLst></a:custGeom>`)
}

func (w *shapeWriter) pathPart(part geomPart, bx box) {
	b := &w.b
	path := part.path
	fmt.Fprintf(b, `<a:path w="%d" h="%d"%s>`, max(bx.w, 1), max(bx.h, 1), part.attrs)
	pt := func(p geom.Vec) string {
		q := bx.local(p)
		return fmt.Sprintf(`<a:pt x="%d" y="%d"/>`, int64(math.Round(q.X)), int64(math.Round(q.Y)))
	}
	for _, s := range path {
		switch s.Op {
		case 'M':
			b.WriteString(`<a:moveTo>` + pt(s.Points[0]) + `</a:moveTo>`)
		case 'L':
			b.WriteString(`<a:lnTo>` + pt(s.Points[0]) + `</a:lnTo>`)
		case 'C':
			b.WriteString(`<a:cubicBezTo>` + pt(s.Points[0]) + pt(s.Points[1]) + pt(s.Points[2]) + `</a:cubicBezTo>`)
		case 'Z':
			b.WriteString(`<a:close/>`)
		}
	}
	b.WriteString(`</a:path>`)
}

////////////////////////////////////////////////////////////////////////////////
// texts

// hasFormula reports whether a text contains formulas.
func hasFormula(t *renderer.Text) bool {
	return len(t.Outline) > 0 || len(t.Strokes) > 0
}

// textBox writes a text as text box.
func (w *shapeWriter) textBox(owner string, t *renderer.Text, opacity float64, sh effects) {
	if hasFormula(t) {
		if !w.omml {
			// the formulas as outlines: the box without text, the text as
			// filled outlines and the lines of the formulas
			c := *t
			c.Outline, c.Strokes, c.Runs, c.Lines = nil, nil, nil, make([]string, len(t.Lines))
			if !c.Background.None || !c.Border.None || len(c.Band) > 0 {
				w.textBox(owner, &c, opacity, sh)
			}
			name := "text"
			if owner != "" {
				name = owner + " text"
			}
			paint := renderer.Paint{Color: t.Color, Opacity: t.Opacity}
			if len(t.Outline) > 0 {
				w.shape(name, t.Outline, "", geom.Identity(), 0, geom.Rect{}, paint, renderer.Stroke{None: true}, sh, nil, opacity)
			}
			for _, s := range t.Strokes {
				w.shape(name+" line", s.Path, "", geom.Identity(), 0, geom.Rect{}, renderer.Paint{None: true},
					renderer.Stroke{Color: t.Color, Opacity: t.Opacity, Width: s.Width, Cap: "round", Join: "round"}, sh, nil, opacity)
			}
			return
		}
		if !w.choice && !w.fallback {
			// editable formulas, the source texts as fallback
			id := w.id
			w.b.WriteString(`<mc:AlternateContent xmlns:mc="` + nsMC + `"><mc:Choice xmlns:a14="` + nsA14 + `" Requires="a14">`)
			w.choice = true
			w.textBox(owner, t, opacity, sh)
			w.choice = false
			w.b.WriteString(`</mc:Choice><mc:Fallback>`)
			end := w.id
			w.id = id
			w.fallback = true
			w.textBox(owner, t, opacity, sh)
			w.fallback = false
			w.id = end
			w.b.WriteString(`</mc:Fallback></mc:AlternateContent>`)
			return
		}
	}
	if len(t.Band) > 0 {
		// the background of a text set along a curve: a shape of its own
		name := "text band"
		if owner != "" {
			name = owner + " text band"
		}
		w.shape(name, t.Band, "", geom.Identity(), 0, geom.Rect{}, t.Background, t.Border, sh, nil, opacity)
		c := *t
		c.Band, c.Background, c.Border = nil, renderer.Paint{None: true}, renderer.Stroke{None: true}
		t = &c
	}
	// the box in canvas coordinates: TL..TL+W,H in text coordinates
	sx, sy := t.ScaleX, t.ScaleY
	corners := []geom.Vec{t.TL, t.TL.Add(geom.Vec{X: t.W}), t.TL.Add(geom.Vec{X: t.W, Y: t.H}), t.TL.Add(geom.Vec{Y: t.H})}
	outline := renderer.Path{}
	for i, c := range corners {
		op := byte('L')
		if i == 0 {
			op = 'M'
		}
		outline = append(outline, renderer.Segment{Op: op, Points: []geom.Vec{t.Frame.Apply(geom.Vec{X: c.X * sx, Y: c.Y * sy})}})
	}
	outline = append(outline, renderer.Segment{Op: 'Z'})
	bx := w.box(t.Frame, t.Frame.Rot, outline, geom.Rect{})
	name := "text"
	if owner != "" {
		name = owner + " text"
	}
	b := &w.b
	fmt.Fprintf(b, `<p:sp><p:nvSpPr><p:cNvPr id="%d" name="%s"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr><p:spPr>`, w.nextID(), esc(name))
	fmt.Fprintf(b, `<a:xfrm%s><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`, rotAttr(t.Frame.Rot), bx.x, bx.y, bx.w, bx.h)
	if t.Radius > 0 {
		adj := int64(math.Round(math.Min(50000, t.Radius/math.Min(t.W, t.H)*100000)))
		fmt.Fprintf(b, `<a:prstGeom prst="roundRect"><a:avLst><a:gd name="adj" fmla="val %d"/></a:avLst></a:prstGeom>`, adj)
	} else {
		b.WriteString(`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom>`)
	}
	b.WriteString(w.paint(t.Background, opacity))
	b.WriteString(w.stroke(t.Border, opacity, "", ""))
	if !t.Background.None || !t.Border.None {
		b.WriteString(w.shadow(sh, opacity))
	}
	b.WriteString(`</p:spPr>`)
	pad := t.Pad * t.Frame.S
	w.paragraphs(t, opacity, [4]int64{w.len(pad * sx), w.len(pad * sy), w.len(pad * sx), w.len(pad * sy)}, sy, sh)
	b.WriteString(`</p:sp>`)
}

// textBody writes the text of a shape: the insets place the text box of
// the description in the box of the shape.
func (w *shapeWriter) textBody(t *renderer.Text, bx box, frame geom.Xform, rot float64, opacity float64) {
	c := bx.local(t.Center())
	hw, hh := t.W*w.k*t.Frame.S/2, t.H*w.k*t.Frame.S/2
	pad := t.Pad * w.k * t.Frame.S
	ins := [4]int64{
		int64(math.Round(c.X - hw + pad)), int64(math.Round(c.Y - hh + pad)),
		int64(math.Round(float64(bx.w) - c.X - hw + pad)), int64(math.Round(float64(bx.h) - c.Y - hh + pad)),
	}
	if ins[0] < 0 || ins[1] < 0 || ins[2] < 0 || ins[3] < 0 {
		// the text exceeds the shape: centered, the text box around
		// the center of the shape
		d := c.Sub(geom.Vec{X: float64(bx.w) / 2, Y: float64(bx.h) / 2})
		ins = [4]int64{0, 0, 0, 0}
		if d.X > 0 {
			ins[0] = int64(2 * d.X)
		} else {
			ins[2] = int64(-2 * d.X)
		}
		if d.Y > 0 {
			ins[1] = int64(2 * d.Y)
		} else {
			ins[3] = int64(-2 * d.Y)
		}
	}
	w.paragraphs(t, opacity, ins, 1, effects{})
}

var fontNames = map[string]string{
	"sans-serif": "Arial", "serif": "Times New Roman", "monospace": "Courier New", "cursive": "Comic Sans MS",
	"helvetica": "Arial", "system-ui": "Segoe UI",
}

// fontName returns the first family of a CSS font family list.
func fontName(family string) string {
	first := strings.TrimSpace(strings.Split(family, ",")[0])
	first = strings.Trim(first, `"'`)
	if n, ok := fontNames[strings.ToLower(first)]; ok {
		return n
	}
	if first == "" {
		return "Arial"
	}
	return first
}

func (w *shapeWriter) paragraphs(t *renderer.Text, opacity float64, ins [4]int64, sy float64, sh effects) {
	b := &w.b
	fmt.Fprintf(b, `<p:txBody><a:bodyPr wrap="none" lIns="%d" tIns="%d" rIns="%d" bIns="%d" anchor="ctr" rtlCol="0"><a:noAutofit/></a:bodyPr><a:lstStyle/>`,
		ins[0], ins[1], ins[2], ins[3])
	algn := map[string]string{"start": "l", "middle": "ctr", "end": "r"}[t.Align]
	if algn == "" {
		algn = "ctr"
	}
	// rprOf returns the run properties (without the element name)
	rprOf := func(family string, size float64, bold, italic, underline bool, c color.Color, op float64, script int) string {
		var rpr strings.Builder
		fmt.Fprintf(&rpr, `lang="en-US" sz="%d" b="%d" i="%d"`, max(w.pt(size*sy*t.Frame.S), 100), bit(bold), bit(italic))
		if underline {
			rpr.WriteString(` u="sng"`)
		}
		// PowerPoint reduces the size of super- and subscripts itself
		switch {
		case script > 0:
			rpr.WriteString(` baseline="30000"`)
		case script < 0:
			rpr.WriteString(` baseline="-25000"`)
		}
		fill := solid(c, op*opacity)
		if t.Gradient != nil && c == t.Color {
			fill = gradient(t.Gradient, op*opacity)
		}
		rpr.WriteString(` dirty="0">` + fill)
		if !sh.empty() {
			rpr.WriteString(w.shadow(sh, opacity))
		}
		fmt.Fprintf(&rpr, `<a:latin typeface="%s"/><a:cs typeface="%[1]s"/>`, esc(fontName(family)))
		return rpr.String()
	}
	rpr := rprOf(t.Family, t.Size, t.Bold, t.Italic, t.Underline, t.Color, t.Opacity, 0)
	for i, l := range t.Lines {
		lh := w.pt(t.LineHeight * sy * t.Frame.S)
		if t.Runs != nil {
			lh = w.pt(t.LineHeights[i] * sy * t.Frame.S)
		}
		fmt.Fprintf(b, `<a:p><a:pPr algn="%s"><a:lnSpc><a:spcPts val="%d"/></a:lnSpc><a:spcBef><a:spcPts val="0"/></a:spcBef><a:spcAft><a:spcPts val="0"/></a:spcAft></a:pPr>`, algn, lh)
		switch {
		case t.Runs != nil:
			for _, r := range t.Runs[i] {
				size := r.Size
				if r.Script != 0 {
					size = r.BaseSize
				}
				rp := rprOf(r.Family, size, r.Bold, r.Italic, r.Underline, r.Color, r.Opacity, r.Script)
				switch {
				case r.Formula != nil && w.choice:
					b.WriteString(`<a14:m>` + omml(r.Formula, strings.Replace(rp, `<a:latin typeface=`, `<a:latin typeface="Cambria Math"/><a:ea typeface=`, 1)) + `</a14:m>`)
				case r.Formula != nil:
					fmt.Fprintf(b, `<a:r><a:rPr %s</a:rPr><a:t>%s</a:t></a:r>`, rp, esc(r.Text))
				default:
					fmt.Fprintf(b, `<a:r><a:rPr %s</a:rPr><a:t>%s</a:t></a:r>`, rp, esc(r.Text))
				}
			}
		case l != "":
			fmt.Fprintf(b, `<a:r><a:rPr %s</a:rPr><a:t>%s</a:t></a:r>`, rpr, esc(l))
		}
		fmt.Fprintf(b, `<a:endParaRPr %s</a:endParaRPr></a:p>`, rpr)
	}
	b.WriteString(`</p:txBody>`)
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

////////////////////////////////////////////////////////////////////////////////
// lines

// native line ends: builtin types and their DrawingML type
var lineEnds = map[string]string{
	"arrow": "triangle", "triangle": "triangle", "stealth": "stealth", "vee": "arrow", "open": "arrow",
	"diamond": "diamond", "circle": "oval", "dot": "oval",
}

func (w *shapeWriter) line(l *renderer.Line, opacity float64, sh effects) {
	if len(l.Path) == 0 {
		w.heads(l, l.Heads, opacity)
		return
	}
	path := append(renderer.Path(nil), l.Path...)
	var head, tail string
	var drawn []*renderer.Head
	for _, h := range l.Heads {
		typ, ok := lineEnds[h.Type]
		// closed lines (tapered lines) have no native line ends
		ok = ok && !l.Closed && h.Native && h.Color == l.Stroke.Color && h.Opacity == l.Stroke.Opacity &&
			(h.Mode == "solid" || (h.Mode == "open" && typ == "arrow"))
		if !ok {
			drawn = append(drawn, h)
			continue
		}
		e := lineEnd(typ, h, l.Stroke.Width)
		// the line ends at the tip
		if h.AtEnd {
			tail = "<a:tailEnd" + e + "/>"
			last := &path[len(path)-1]
			if last.Op == 'Z' {
				drawn = append(drawn, h)
				tail = ""
				continue
			}
			pts := append([]geom.Vec(nil), last.Points...)
			pts[len(pts)-1] = h.Tip
			last.Points = pts
		} else {
			head = "<a:headEnd" + e + "/>"
			path[0] = renderer.Segment{Op: 'M', Points: []geom.Vec{h.Tip}}
		}
	}
	name := l.Name
	if name == "" {
		name = l.Type
	}
	b := &w.b
	ln := w.stroke(l.Stroke, opacity, head, tail)
	if pts, ok := polyline(path); ok && len(pts) > 2 && !l.Closed {
		var emu []geom.Vec
		for _, p := range pts {
			x, y := w.emu(p)
			emu = append(emu, geom.Vec{X: float64(x), Y: float64(y)})
		}
		if bc, ok := bentConnector(emu); ok {
			// manhattan line: a bent connector
			cnv := `<p:cNvCxnSpPr/>`
			if ends := w.connectorEnds(l, pts[0], pts[len(pts)-1]); ends != "" {
				cnv = `<p:cNvCxnSpPr>` + ends + `</p:cNvCxnSpPr>`
			}
			attrs := rotAttr(-float64(bc.rot))
			if bc.flipH {
				attrs += ` flipH="1"`
			}
			if bc.flipV {
				attrs += ` flipV="1"`
			}
			fmt.Fprintf(b, `<p:cxnSp><p:nvCxnSpPr><p:cNvPr id="%d" name="%s"/>%s<p:nvPr/></p:nvCxnSpPr><p:spPr>`, w.nextID(), esc(name), cnv)
			fmt.Fprintf(b, `<a:xfrm%s><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="%s"><a:avLst>%s</a:avLst></a:prstGeom>`,
				attrs, bc.x, bc.y, bc.w, bc.h, bc.prst, bc.av)
			b.WriteString(ln + w.shadow(sh, opacity) + `</p:spPr></p:cxnSp>`)
			w.heads(l, drawn, opacity)
			return
		}
	}
	if len(path) == 2 && path[0].Op == 'M' && path[1].Op == 'L' {
		// straight line: a connector
		x1, y1 := w.emu(path[0].Points[0])
		x2, y2 := w.emu(path[1].Points[0])
		flip := ""
		if x2 < x1 {
			flip += ` flipH="1"`
		}
		if y2 < y1 {
			flip += ` flipV="1"`
		}
		cnv := `<p:cNvCxnSpPr/>`
		if ends := w.connectorEnds(l, path[0].Points[0], path[1].Points[0]); ends != "" {
			cnv = `<p:cNvCxnSpPr>` + ends + `</p:cNvCxnSpPr>`
		}
		fmt.Fprintf(b, `<p:cxnSp><p:nvCxnSpPr><p:cNvPr id="%d" name="%s"/>%s<p:nvPr/></p:nvCxnSpPr><p:spPr>`, w.nextID(), esc(name), cnv)
		fmt.Fprintf(b, `<a:xfrm%s><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="line"><a:avLst/></a:prstGeom>`,
			flip, min(x1, x2), min(y1, y2), abs(x2-x1), abs(y2-y1))
		b.WriteString(ln + w.shadow(sh, opacity) + `</p:spPr></p:cxnSp>`)
	} else {
		bx := w.box(geom.Identity(), 0, path, geom.Rect{})
		fmt.Fprintf(b, `<p:sp><p:nvSpPr><p:cNvPr id="%d" name="%s"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr>`, w.nextID(), esc(name))
		fmt.Fprintf(b, `<a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`, bx.x, bx.y, bx.w, bx.h)
		if l.Closed {
			// closed lines: free forms with fill
			w.custGeom(path, bx, true)
			b.WriteString(w.paint(l.Fill, opacity) + ln + w.shadow(sh, opacity) + `</p:spPr></p:sp>`)
		} else {
			w.custGeom(path, bx, false)
			b.WriteString(`<a:noFill/>` + ln + w.shadow(sh, opacity) + `</p:spPr></p:sp>`)
		}
	}
	w.heads(l, drawn, opacity)
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// lineEnd returns the attributes of a native line end: its size relative
// to the line width (sm 2, med 3, lg 5 times the width).
func lineEnd(typ string, h *renderer.Head, width float64) string {
	size := func(v float64) string {
		r := v / math.Max(width, 0.1)
		switch {
		case r < 2.5:
			return "sm"
		case r < 4:
			return "med"
		}
		return "lg"
	}
	return fmt.Sprintf(` type="%s" w="%s" len="%s"`, typ, size(h.Width), size(h.Length))
}

// heads draws line end symbols as free forms.
func (w *shapeWriter) heads(l *renderer.Line, heads []*renderer.Head, opacity float64) {
	for _, h := range heads {
		fill := renderer.Paint{None: true}
		st := l.Stroke
		st.Color, st.Opacity, st.Dash, st.Join = h.Color, h.Opacity, nil, "miter"
		switch h.Mode {
		case "solid":
			fill = renderer.Paint{Color: h.Color, Opacity: h.Opacity}
			st.None = true
		case "outlined":
			if h.Fill != nil {
				fill = renderer.Paint{Color: *h.Fill, Opacity: h.Fill.A}
			}
		}
		if h.Circle {
			c, r := h.Center, h.Radius
			w.shape("line end", rectPath(c.Sub(geom.Vec{X: r, Y: r}), c.Add(geom.Vec{X: r, Y: r})), "ellipse", geom.Identity(), 0, geom.Rect{}, fill, st, effects{}, nil, opacity)
		}
		for _, pl := range h.Polys {
			var p renderer.Path
			for i, v := range pl.Points {
				op := byte('L')
				if i == 0 {
					op = 'M'
				}
				p = append(p, renderer.Segment{Op: op, Points: []geom.Vec{v}})
			}
			if pl.Closed {
				p = append(p, renderer.Segment{Op: 'Z'})
				w.shape("line end", p, "path", geom.Identity(), 0, geom.Rect{}, fill, st, effects{}, nil, opacity)
			} else {
				st.None = false
				bx := w.box(geom.Identity(), 0, p, geom.Rect{})
				b := &w.b
				fmt.Fprintf(b, `<p:sp><p:nvSpPr><p:cNvPr id="%d" name="line end"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr>`, w.nextID())
				fmt.Fprintf(b, `<a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`, bx.x, bx.y, bx.w, bx.h)
				w.custGeom(p, bx, false)
				b.WriteString(`<a:noFill/>` + w.stroke(st, opacity, "", "") + `</p:spPr></p:sp>`)
			}
		}
	}
}

////////////////////////////////////////////////////////////////////////////////
// paint

func alpha(op float64) string {
	if op >= 1 {
		return ""
	}
	return fmt.Sprintf(`<a:alpha val="%d"/>`, int64(math.Round(math.Max(0, op)*100000)))
}

func clr(c color.Color, op float64) string {
	return fmt.Sprintf(`<a:srgbClr val="%02X%02X%02X">%s</a:srgbClr>`, c.R, c.G, c.B, alpha(op))
}

func solid(c color.Color, op float64) string {
	return `<a:solidFill>` + clr(c, op) + `</a:solidFill>`
}

// DrawingML preset patterns, by lower case name
var patterns = func() map[string]string {
	m := map[string]string{}
	for _, p := range strings.Fields(`pct5 pct10 pct20 pct25 pct30 pct40 pct50 pct60 pct70 pct75 pct80 pct90
		horz vert ltHorz ltVert dkHorz dkVert narHorz narVert dashHorz dashVert cross dnDiag upDiag ltDnDiag ltUpDiag
		dkDnDiag dkUpDiag wdDnDiag wdUpDiag dashDnDiag dashUpDiag diagCross smCheck lgCheck smGrid lgGrid dotGrid
		smConfetti lgConfetti horzBrick diagBrick solidDmnd openDmnd dotDmnd plaid sphere weave divot shingle wave
		trellis zigZag`) {
		m[strings.ToLower(p)] = p
	}
	return m
}()

func (w *shapeWriter) paint(p renderer.Paint, opacity float64) string {
	switch {
	case p.None:
		return `<a:noFill/>`
	case p.Gradient != nil:
		return gradient(p.Gradient, p.Opacity*opacity)
	case p.Pattern != "":
		prst, ok := patterns[strings.ToLower(p.Pattern)]
		if !ok {
			// no corresponding preset: the foreground half transparent
			return solid(p.Color, p.Opacity*opacity*0.5)
		}
		bg := `<a:srgbClr val="FFFFFF"><a:alpha val="0"/></a:srgbClr>`
		if p.Background != nil {
			bg = clr(*p.Background, p.Background.A*opacity)
		}
		return fmt.Sprintf(`<a:pattFill prst="%s"><a:fgClr>%s</a:fgClr><a:bgClr>%s</a:bgClr></a:pattFill>`, prst, clr(p.Color, p.Opacity*opacity), bg)
	}
	return solid(p.Color, p.Opacity*opacity)
}

func gradient(g *renderer.Gradient, opacity float64) string {
	var b strings.Builder
	b.WriteString(`<a:gradFill rotWithShape="1"><a:gsLst>`)
	// path gradients run from the center (0) to the border, like SVG
	for _, s := range g.Stops {
		fmt.Fprintf(&b, `<a:gs pos="%d">%s</a:gs>`, int64(math.Round(s.Offset*100000)), clr(s.Color, s.Opacity*opacity))
	}
	b.WriteString(`</a:gsLst>`)
	if g.Radial {
		c := g.Focus
		fmt.Fprintf(&b, `<a:path path="circle"><a:fillToRect l="%d" t="%d" r="%d" b="%d"/></a:path>`,
			int64(c.X*100000), int64(c.Y*100000), int64((1-c.X)*100000), int64((1-c.Y)*100000))
	} else {
		d := geom.Dir(g.Angle)
		ang := math.Mod(math.Atan2(d.Y, d.X)*180/math.Pi+360, 360)
		fmt.Fprintf(&b, `<a:lin ang="%d" scaled="1"/>`, int64(math.Round(ang*60000)))
	}
	b.WriteString(`</a:gradFill>`)
	return b.String()
}

func (w *shapeWriter) stroke(st renderer.Stroke, opacity float64, head, tail string) string {
	if st.None {
		return `<a:ln><a:noFill/></a:ln>`
	}
	var b strings.Builder
	cap := map[string]string{"round": "rnd", "square": "sq"}[st.Cap]
	if cap == "" {
		cap = "flat"
	}
	algn := ""
	if st.Align == "inner" {
		algn = ` algn="in"`
	}
	fmt.Fprintf(&b, `<a:ln w="%d" cap="%s"%s>`, max(w.len(st.Width), 1), cap, algn)
	if st.Paint != nil && !st.Paint.None {
		b.WriteString(w.paint(*st.Paint, opacity*st.Opacity))
	} else {
		b.WriteString(solid(st.Color, st.Opacity*opacity))
	}
	if len(st.Dash) > 0 {
		b.WriteString(`<a:custDash>`)
		for i := 0; i < len(st.Dash); i += 2 {
			d, sp := st.Dash[i], st.Dash[i%len(st.Dash)]
			if i+1 < len(st.Dash) {
				sp = st.Dash[i+1]
			}
			width := math.Max(st.Width, 0.1)
			fmt.Fprintf(&b, `<a:ds d="%d" sp="%d"/>`, int64(d/width*100000), int64(sp/width*100000))
		}
		b.WriteString(`</a:custDash>`)
	}
	switch st.Join {
	case "round":
		b.WriteString(`<a:round/>`)
	case "bevel":
		b.WriteString(`<a:bevel/>`)
	default:
		b.WriteString(`<a:miter lim="800000"/>`)
	}
	b.WriteString(head + tail + `</a:ln>`)
	return b.String()
}

// effects are the shadow and the glow of an element, also given to its
// parts.
type effects struct {
	shadow *renderer.Shadow
	glow   *renderer.Glow
	blur   float64
}

// with returns the effects with those of an element.
func (fx effects) with(sh *renderer.Shadow, gl *renderer.Glow) effects {
	if sh != nil {
		fx.shadow = sh
	}
	if gl != nil {
		fx.glow = gl
	}
	return fx
}

func (fx effects) empty() bool { return fx.shadow == nil && fx.glow == nil && fx.blur == 0 }

// blurred returns the effects with the blur of an element.
func (fx effects) blurred(sigma float64) effects {
	if sigma > 0 {
		fx.blur = sigma
	}
	return fx
}

// shadow returns the effect list of the shadow and the glow.
func (w *shapeWriter) shadow(fx effects, opacity float64) string {
	if fx.empty() {
		return ""
	}
	var b strings.Builder
	b.WriteString("<a:effectLst>")
	if fx.blur > 0 {
		fmt.Fprintf(&b, `<a:blur rad="%d" grow="1"/>`, w.len(2*fx.blur))
	}
	if gl := fx.glow; gl != nil {
		fmt.Fprintf(&b, `<a:glow rad="%d">%s</a:glow>`, w.len(gl.Radius), clr(gl.Color, gl.Opacity*opacity))
	}
	if sh := fx.shadow; sh != nil {
		dist := w.len(math.Hypot(sh.DX, sh.DY))
		dir := int64(math.Round(math.Mod(math.Atan2(sh.DY, sh.DX)*180/math.Pi+360, 360) * 60000))
		fmt.Fprintf(&b, `<a:outerShdw blurRad="%d" dist="%d" dir="%d" algn="ctr" rotWithShape="0">%s</a:outerShdw>`,
			w.len(2*sh.Blur), dist, dir, clr(sh.Color, sh.Opacity*opacity))
	}
	b.WriteString("</a:effectLst>")
	return b.String()
}
