package renderer

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/formula"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Scene is a laid out picture for backends other than SVG: the display
// list of the drawn items in drawing order. Coordinates are canvas
// coordinates (the units of the description, the y axis pointing down,
// like in the SVG).
type Scene struct {
	// Canvas is the drawn area.
	Canvas geom.Rect
	// Background is the background color, nil for none.
	Background *color.Color
	Items      []Item
}

// Item is a drawn item: *Shape, *Line, *Text or *Group.
type Item interface{ item() }

// Group is an element with content: a group, a component instance, an
// align or a table element.
type Group struct {
	Name    string // the qualified name, "" for unnamed elements
	Type    string
	Opacity float64
	Shadow  *Shadow
	Glow    *Glow
	// Blur is the standard deviation of a blur of the element, 0: none.
	Blur   float64
	Items  []Item
	Labels []*Text
}

// Shape is a closed shape.
type Shape struct {
	Name string
	Type string
	// Geometry is rect, ellipse or path: rectangles and ellipses (without
	// rotation in their frame) can be described by Frame and Size.
	Geometry string
	// Outline is the drawn outline in canvas coordinates.
	Outline Path
	// Frame maps the local coordinates of the shape (centered in the
	// local box) into the canvas; Size is the size of the local box.
	Frame   geom.Xform
	Box     geom.Rect // local bounding box of the outline
	Fill    Paint
	Stroke  Stroke
	Opacity float64
	Shadow  *Shadow
	Glow    *Glow
	Blur    float64
	// StrokePath is the stroked part of the outline (shapes with open
	// edges), nil if the whole outline is stroked.
	StrokePath Path
	// Image is the image of an image element.
	Image *Image
	// Labels are the texts of the element: the inner text (Inner set) and
	// the captions.
	Labels []*Text
}

// Line is a line or an arrow.
type Line struct {
	Name string
	Type string
	// Path is the drawn path in canvas coordinates (shortened at the line
	// ends).
	Path Path
	// Points are the end and via points (canvas coordinates), the ends
	// not shortened for the line end symbols.
	Points []geom.Vec
	// Closed is set for closed lines, filled with Fill.
	Closed  bool
	Fill    Paint
	Stroke  Stroke
	Opacity float64
	Shadow  *Shadow
	Glow    *Glow
	Blur    float64
	Heads   []*Head
	// Symbols are the elements used as line end symbols.
	Symbols []Item
	Labels  []*Text
	// From and To are the names of the elements the ends are attached to
	// (an anchor or clip mode), "" for other points.
	From, To string
}

// Image is an image drawn into the box of a shape.
type Image struct {
	Data []byte
	MIME string
	// Fit is contain, cover or fill.
	Fit string
	// Width and Height are the natural size (pixels).
	Width, Height float64
}

// Head is a line end symbol.
type Head struct {
	Type  string // builtin type
	AtEnd bool   // at the end of the line, else at the start
	// Native is set for symbols with their tip at the end of the line
	// pointing in the direction of the line.
	Native        bool
	Tip           geom.Vec
	Length, Width float64
	Polys         []Poly
	Circle        bool
	Center        geom.Vec
	Radius        float64
	Mode          string // solid, outlined or open
	Color         color.Color
	Opacity       float64
	Fill          *color.Color // fill of outlined symbols
}

// Poly is a polygon of a line end symbol.
type Poly struct {
	Points []geom.Vec
	Closed bool
}

// Text is a laid out text.
type Text struct {
	Inner bool // the text of the element (inside a shape)
	Lines []string
	// Widths are the computed widths of the lines.
	Widths    []float64
	Family    string
	Size      float64
	Bold      bool
	Italic    bool
	Underline bool
	Color     color.Color
	Opacity   float64
	// Gradient is the color gradient of the text (instead of Color, for
	// the runs in the color of the text), nil: none.
	Gradient   *Gradient
	Align      string // start, middle or end
	LineHeight float64
	// Frame maps text coordinates (y down, the box at TL with size W x H,
	// stretched by ScaleX, ScaleY) into the canvas.
	Frame          geom.Xform
	ScaleX, ScaleY float64
	TL             geom.Vec
	W, H, Pad      float64
	Background     Paint
	Border         Stroke
	Radius         float64
	// Band is the background of a text set along a curve (canvas
	// coordinates, closed), drawn with Background and Border instead of
	// the box.
	Band Path
	// Runs are the parts of the lines of a text with markup (nil for plain
	// texts), LineHeights the heights of the lines.
	Runs        [][]Run
	LineHeights []float64
	// Outline is a text with formulas as filled outlines (canvas
	// coordinates, in the color of the text), Strokes its stroked lines:
	// an alternative to Runs for outputs without formulas.
	Outline Path
	Strokes []OutlineStroke
}

// Run is a part of a line of a text with markup with uniform settings.
type Run struct {
	Text      string
	Family    string
	Size      float64 // drawn size (reduced for scripts)
	BaseSize  float64 // size without script reduction
	Bold      bool
	Italic    bool
	Underline bool
	Color     color.Color
	Opacity   float64
	// Script is >0 for superscripts, <0 for subscripts; Shift is the
	// baseline shift (up, in text units).
	Script int
	Shift  float64
	// Formula is the parsed formula of a run with a formula ($...$, Text
	// is its source).
	Formula formula.Node
}

// Center returns the center of the text box in canvas coordinates.
func (l *Text) Center() geom.Vec {
	return l.Frame.Apply(geom.Vec{X: (l.TL.X + l.W/2) * l.ScaleX, Y: (l.TL.Y + l.H/2) * l.ScaleY})
}

// Paint is a fill.
type Paint struct {
	None     bool
	Color    color.Color
	Opacity  float64
	Gradient *Gradient
	// Pattern is a named pattern with the foreground Color and the
	// background Background.
	Pattern    string
	Background *color.Color
}

// Gradient is a color gradient.
type Gradient struct {
	Radial bool
	// Conic is set for conic gradients: around Center starting at Angle.
	Conic bool
	// Angle is the direction of a linear gradient (degrees, counter
	// clockwise, 0: to the right).
	Angle float64
	// Center, Focus and Radius of radial gradients, fractions of the
	// bounding box (y down).
	Center, Focus geom.Vec
	Radius        float64
	Stops         []Stop
}

// Stop is a color stop of a gradient.
type Stop struct {
	Offset  float64
	Color   color.Color
	Opacity float64
}

// Stroke is the stroke of a shape or line.
type Stroke struct {
	None    bool
	Color   color.Color
	Opacity float64
	Width   float64
	Dash    []float64
	Cap     string
	Join    string
	Align   string // center, inner or outer
	Paint   *Paint // gradient or pattern
}

// Glow is a soft colored light around an element.
type Glow struct {
	Radius  float64
	Color   color.Color
	Opacity float64
}

// Shadow is a drop shadow.
type Shadow struct {
	DX, DY, Blur float64
	Color        color.Color
	Opacity      float64
}

// Path is a path of line and cubic Bézier segments.
type Path []Segment

// Segment is a segment of a path: M (move), L (line), C (cubic Bézier
// with two control points) or Z (close).
type Segment struct {
	Op     byte
	Points []geom.Vec
}

func (*Group) item() {}
func (*Shape) item() {}
func (*Line) item()  {}
func (*Text) item()  {}

// Layout lays out a description and returns its scene.
func Layout(doc *spec.Document, opts ...Options) (*Scene, error) {
	l, err := newLayout(doc, opts...)
	if err != nil {
		return nil, err
	}
	sc := &Scene{}
	if sc.Canvas, err = l.canvasRect(); err != nil {
		return nil, err
	}
	if doc.Background != "" {
		bg, err := color.Parse(doc.Background)
		if err != nil {
			return nil, fmt.Errorf("background: %w", err)
		}
		if !bg.None {
			sc.Background = &bg
		}
	}
	if sc.Items, err = l.sceneContext(l.root); err != nil {
		return nil, err
	}
	return sc, nil
}

func (l *layout) sceneContext(s *scope) ([]Item, error) {
	items, err := order(s)
	if err != nil {
		return nil, err
	}
	var res []Item
	for _, it := range items {
		if it.label {
			lbs, err := sceneLabels(it.n)
			if err != nil {
				return nil, err
			}
			if len(lbs) > 1 {
				// the labels of an element (or the characters of a text
				// following a curve) together
				var items []Item
				for _, lb := range lbs {
					items = append(items, lb)
				}
				res = append(res, &Group{Name: id(it.n) + " labels", Type: it.n.typ, Opacity: 1, Items: items})
				continue
			}
			for _, lb := range lbs {
				res = append(res, lb)
			}
			continue
		}
		item, err := l.sceneNode(it.n)
		if err != nil {
			return nil, it.n.fail(fmt.Errorf("%s: %w", it.n, err))
		}
		if item != nil {
			res = append(res, item)
		}
		if x, ok := it.n.warpXform(); ok {
			// the path of a warped element
			st, err := strokeOf(it.n.el.Warp.Stroke, true)
			if err != nil {
				return nil, fmt.Errorf("%s: warp: %w", it.n, err)
			}
			ln := &Line{Name: id(it.n) + " path", Type: "line", Path: parsePath(polyD(it.n.warpPath, false), x), Stroke: sceneStroke(st), Opacity: 1}
			for _, p := range it.n.warpPath {
				ln.Points = append(ln.Points, x.Apply(p))
			}
			res = append(res, ln)
		}
	}
	return res, nil
}

func (l *layout) sceneNode(nd *node) (Item, error) {
	if fd := nd.el.Fade; fd != nil {
		// PowerPoint shapes have no masks: the mean opacity of the fade
		stops, err := fadeStops(fd)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", nd, err)
		}
		var mean float64
		for i := 1; i < len(stops); i++ {
			mean += (stops[i].Offset - stops[i-1].Offset) * (stops[i].Opacity + stops[i-1].Opacity) / 2
		}
		if span := stops[len(stops)-1].Offset - stops[0].Offset; span > 1e-9 {
			mean /= span
		} else {
			mean = stops[0].Opacity
		}
		el := *nd.el
		o := f(el.Opacity, 1) * mean
		el.Opacity, el.Fade = &o, nil
		orig := nd.el
		nd.el = &el
		defer func() { nd.el = orig }()
	}
	if cs, err := nd.clips(); err != nil || len(cs) > 0 {
		if err != nil {
			return nil, err
		}
		what := "crop"
		if nd.el.Crop == nil {
			what = "the sector of a group or an instance"
		}
		return nil, fmt.Errorf("%s is not possible for PowerPoint shapes", what)
	}
	it, err := l.sceneItem(nd)
	if err != nil || it == nil {
		return it, err
	}
	if nd.el.Blur.IsGradient() {
		return nil, fmt.Errorf("a blur gradient is not possible for PowerPoint shapes")
	}
	if nd.el.Magnify != nil {
		return nil, fmt.Errorf("magnify (a lens) is not possible for PowerPoint shapes (use pptx as image)")
	}
	sigma, err := nd.blurSigma()
	if err != nil {
		return nil, err
	}
	switch v := it.(type) {
	case *Group:
		v.Blur = sigma
	case *Shape:
		v.Blur = sigma
	case *Line:
		v.Blur = sigma
	}
	if !nd.el.Glow.IsEnabled() {
		return it, nil
	}
	gl, err := glowOf(nd.el.Glow)
	if err != nil {
		return nil, err
	}
	g := &Glow{Radius: gl.radius, Color: gl.color, Opacity: gl.opacity}
	switch v := it.(type) {
	case *Group:
		v.Glow = g
	case *Shape:
		v.Glow = g
	case *Line:
		v.Glow = g
	}
	return it, nil
}

func (l *layout) sceneItem(nd *node) (Item, error) {
	el := nd.el
	opacity := f(el.Opacity, 1)
	var shadow *Shadow
	if el.Shadow.IsEnabled() {
		sh, err := shadowOf(el.Shadow)
		if err != nil {
			return nil, err
		}
		shadow = &Shadow{DX: sh.dx, DY: sh.dy, Blur: sh.blur, Color: sh.color, Opacity: sh.opacity}
	}
	labels, err := sceneLabels(nd)
	if err != nil {
		return nil, err
	}
	switch nd.kind {
	case shapeKind:
		isText := nd.typ == "text"
		fill, err := scenePaintOf(el.Fill, nd)
		if err != nil {
			return nil, err
		}
		st, err := strokeOf(el.Stroke, nd.stroked())
		if err != nil {
			return nil, err
		}
		x := nd.drawXform()
		s := &Shape{Name: id(nd), Type: nd.typ, Fill: fill, Stroke: sceneStroke(st), Opacity: opacity, Shadow: shadow, Labels: labels, Frame: x}
		if isText && st.none && fill.None {
			s.Geometry = ""
		} else {
			d := nd.drawn()
			s.Outline = parsePath(d.D(), x)
			s.Box = pathBox(d.Flat)
			s.Geometry = geometry(nd, d)
		}
		if nd.strokeRuns != nil {
			s.StrokePath = parsePath(nd.strokeRuns.D(), x)
			if s.StrokePath == nil {
				s.StrokePath = Path{}
			}
		}
		if img := nd.image; img != nil {
			fit := strings.ToLower(el.Fit)
			if fit == "" {
				fit = "contain"
			}
			s.Image = &Image{Data: img.data, MIME: img.mime, Fit: fit, Width: img.w, Height: img.h}
		}
		if par := multiLines(el.Stroke, st.align); par != nil && !st.none && nd.image == nil && nd.strokeRuns == nil && s.Geometry != "" {
			return parallelOutline(s, par, nd, x, opacity, shadow), nil
		}
		if isBoolean(nd.typ) {
			over, err := nd.unionOverlay()
			if err != nil {
				return nil, err
			}
			if len(over) > 0 {
				items := []Item{s}
				for _, it := range over {
					if it.label {
						lbs, err := sceneLabels(it.n)
						if err != nil {
							return nil, err
						}
						for _, lb := range lbs {
							items = append(items, lb)
						}
						continue
					}
					item, err := l.sceneNode(it.n)
					if err != nil {
						return nil, err
					}
					if item != nil {
						items = append(items, item)
					}
				}
				return &Group{Name: id(nd), Type: nd.typ, Opacity: 1, Items: items}, nil
			}
		}
		return s, nil
	case instKind:
		items, err := l.sceneContext(nd.inner)
		if err != nil {
			return nil, err
		}
		if nd.framed {
			// the frame below the elements
			fill, err := scenePaintOf(el.Fill, nd)
			if err != nil {
				return nil, err
			}
			st, err := strokeOf(el.Stroke, false)
			if err != nil {
				return nil, err
			}
			x := nd.drawXform()
			d := nd.outline
			fr := &Shape{Name: id(nd) + ".frame", Type: "box", Fill: fill, Stroke: sceneStroke(st), Opacity: 1, Frame: x,
				Outline: parsePath(d.D(), x), Box: pathBox(d.Flat), Geometry: geometry(nd, d)}
			items = append([]Item{fr}, items...)
		}
		return &Group{Name: id(nd), Type: nd.typ, Opacity: opacity, Shadow: shadow, Items: items, Labels: labels}, nil
	case lineKind:
		st, err := strokeOf(el.Stroke, true)
		if err != nil {
			return nil, err
		}
		if len(nd.arms) > 0 {
			// a branched line: a line per arm
			var items []Item
			for _, a := range nd.arms {
				item, err := l.sceneNode(a)
				if err != nil {
					return nil, err
				}
				if item != nil {
					items = append(items, item)
				}
			}
			return &Group{Name: id(nd), Type: nd.typ, Opacity: opacity, Shadow: shadow, Items: items, Labels: labels}, nil
		}
		x := nd.scope.drawXform()
		par := multiLines(el.Stroke, "")
		ln := &Line{Name: id(nd), Type: nd.typ, Path: parsePath(nd.path.D(), x), Stroke: sceneStroke(st),
			Opacity: opacity, Shadow: shadow, Labels: labels}
		if nd.path.Closed {
			ln.Closed = true
			if ln.Fill, err = scenePaintOf(el.Fill, nd); err != nil {
				return nil, err
			}
		}
		if st.none && (!ln.Closed || ln.Fill.None) {
			ln.Path = nil
		}
		for _, p := range nd.pts {
			ln.Points = append(ln.Points, x.Apply(p))
		}
		if e := nd.attached[0]; e != nil {
			ln.From = id(e)
		}
		if e := nd.attached[1]; e != nil {
			ln.To = id(e)
		}
		for _, h := range nd.heads {
			if h.symbol != nil {
				item, err := l.sceneNode(h.symbol)
				if err != nil {
					return nil, err
				}
				if item != nil {
					ln.Symbols = append(ln.Symbols, item)
				}
				continue
			}
			sh := &Head{Type: h.typ, AtEnd: h.atEnd, Native: h.native, Tip: x.Apply(h.tip), Length: h.length * x.S, Width: h.width * x.S,
				Circle: h.circle, Center: x.Apply(h.c), Radius: h.r * x.S, Color: st.color, Opacity: st.opacity, Fill: h.fill}
			sh.Mode = map[headMode]string{headSolid: "solid", headOutlined: "outlined", headOpen: "open"}[h.mode]
			if h.color != nil {
				sh.Color, sh.Opacity = *h.color, h.color.A
			}
			for _, pl := range h.polys {
				q := Poly{Closed: pl.closed}
				for _, p := range pl.pts {
					q.Points = append(q.Points, x.Apply(p))
				}
				sh.Polys = append(sh.Polys, q)
			}
			ln.Heads = append(ln.Heads, sh)
		}
		if par != nil && ln.Path != nil {
			return parallelLines(ln, par, nd, x, opacity, shadow, labels), nil
		}
		return ln, nil
	}
	return nil, nil
}

// geometry returns the kind of the outline of a shape.
func geometry(nd *node, d *geom.Path) string {
	if nd.verts == nil && d == nd.outline && strings.Count(d.D(), "A") == 2 && !strings.ContainsAny(d.D(), "LC") {
		return "ellipse"
	}
	segs := parsePath(d.D(), geom.Identity())
	if len(segs) == 6 && segs[5].Op == 'Z' {
		pts := []geom.Vec{segs[0].Points[0]}
		for _, s := range segs[1:5] {
			if s.Op != 'L' {
				return "path"
			}
			pts = append(pts, s.Points[0])
		}
		if pts[4].Dist(pts[0]) < 1e-6 {
			pts = pts[:4]
		}
		if len(pts) == 4 && isAxisRect(pts) {
			return "rect"
		}
	}
	if len(segs) == 5 && segs[4].Op == 'Z' {
		pts := []geom.Vec{segs[0].Points[0]}
		for _, s := range segs[1:4] {
			if s.Op != 'L' {
				return "path"
			}
			pts = append(pts, s.Points[0])
		}
		if isAxisRect(pts) {
			return "rect"
		}
	}
	return "path"
}

func isAxisRect(p []geom.Vec) bool {
	const e = 1e-6
	for i := range p {
		a, b := p[i], p[(i+1)%4]
		if math.Abs(a.X-b.X) > e && math.Abs(a.Y-b.Y) > e {
			return false
		}
	}
	return true
}

func sceneLabels(nd *node) ([]*Text, error) {
	lbs, err := nd.labels(nd.scope.drawXform(), true)
	if err != nil {
		return nil, err
	}
	var res []*Text
	for _, lb := range lbs {
		b := lb.b
		fs := b.fs
		if lb.polys != nil {
			// a text warped as a whole: its outlines as filled shape
			l := &Text{Frame: lb.x, ScaleX: 1, ScaleY: 1, Border: Stroke{None: true},
				Background: Paint{Color: fs.color, Opacity: fs.opacity}}
			for _, poly := range lb.polys {
				for k, p := range poly {
					op := byte('L')
					if k == 0 {
						op = 'M'
					}
					l.Band = append(l.Band, Segment{Op: op, Points: []geom.Vec{lb.x.Apply(p)}})
				}
				l.Band = append(l.Band, Segment{Op: 'Z'})
			}
			res = append(res, l)
			continue
		}
		l := &Text{Lines: b.lines, Widths: b.widths, Family: fs.family, Size: fs.size, Bold: fs.bold, Italic: fs.italic,
			Underline: fs.underline, Color: fs.color, Opacity: fs.opacity, Align: fs.align, LineHeight: fs.lh,
			Frame: lb.x, ScaleX: fs.sx, ScaleY: fs.sy, TL: lb.tl, W: b.bw, H: b.bh, Pad: b.pad,
			Inner: nd.kind == shapeKind && b.t == nd.el.Text}
		if b.t.Gradient != nil {
			g, err := sceneGradient(b.t.Gradient, nil)
			if err != nil {
				return nil, fmt.Errorf("%s: text: %w", nd, err)
			}
			l.Gradient = g
		}
		for _, line := range b.rich {
			var rs []Run
			for _, r := range line {
				rs = append(rs, Run{Text: r.text, Family: r.fs.family, Size: r.fs.size, BaseSize: r.base, Bold: r.fs.bold,
					Italic: r.fs.italic, Underline: r.fs.underline, Color: r.fs.color, Opacity: r.fs.opacity, Script: r.level, Shift: r.shift,
					Formula: r.formula})
			}
			l.Runs = append(l.Runs, rs)
		}
		if b.rich != nil {
			l.LineHeights = b.lineH
		}
		if b.hasMath() {
			polys, strokes, err := b.outlines(lb.tl)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", nd, err)
			}
			canvas := func(p geom.Vec) geom.Vec { return lb.x.Apply(geom.Vec{X: p.X * fs.sx, Y: p.Y * fs.sy}) }
			for _, poly := range polys {
				for k, p := range poly {
					op := byte('L')
					if k == 0 {
						op = 'M'
					}
					l.Outline = append(l.Outline, Segment{Op: op, Points: []geom.Vec{canvas(p)}})
				}
				l.Outline = append(l.Outline, Segment{Op: 'Z'})
			}
			for _, s := range strokes {
				var p Path
				for _, sg := range s.Path {
					pts := make([]geom.Vec, len(sg.Points))
					for i, q := range sg.Points {
						pts[i] = canvas(q)
					}
					p = append(p, Segment{Op: sg.Op, Points: pts})
				}
				l.Strokes = append(l.Strokes, OutlineStroke{Path: p, Width: s.Width * lb.x.S * fs.sx})
			}
		}
		t := b.t
		if lb.band != nil {
			t = lb.bandText
			for i, p := range lb.band {
				op := byte('L')
				if i == 0 {
					op = 'M'
				}
				l.Band = append(l.Band, Segment{Op: op, Points: []geom.Vec{p}})
			}
			l.Band = append(l.Band, Segment{Op: 'Z'})
		}
		l.Background.None = true
		if t.Background != "" {
			c, err := color.Parse(t.Background)
			if err != nil {
				return nil, fmt.Errorf("text background: %w", err)
			}
			l.Background = Paint{None: c.None, Color: c, Opacity: c.A}
		}
		st, err := strokeOf(t.Border, false)
		if err != nil {
			return nil, fmt.Errorf("text border: %w", err)
		}
		l.Border = sceneStroke(st)
		l.Radius = spec.LengthOf(t.Radius, 0, math.Min(b.bw, b.bh))
		res = append(res, l)
	}
	return res, nil
}

func scenePaint(fl *spec.Fill) (Paint, error) { return scenePaintOf(fl, nil) }

// scenePaintOf returns the paint of a fill of the element nd (nil: none,
// the anchors of gradients are not possible).
func scenePaintOf(fl *spec.Fill, nd *node) (Paint, error) {
	p := Paint{None: true, Opacity: 1}
	if fl == nil || (fl.None != nil && *fl.None) {
		return p, nil
	}
	op := f(fl.Opacity, 1)
	if fl.Color != "" {
		c, err := color.Parse(fl.Color)
		if err != nil {
			return p, fmt.Errorf("fill: %w", err)
		}
		p.Color, p.Opacity, p.None = c, c.A*op, c.None
	}
	switch {
	case fl.Tile != nil:
		// PowerPoint has no element patterns: the color, else the
		// background, else light gray
		c, _ := color.Parse("lightgray")
		for _, s := range []string{fl.Color, fl.Background} {
			if s != "" {
				v, err := color.Parse(s)
				if err != nil {
					return p, fmt.Errorf("fill: %w", err)
				}
				c = v
				break
			}
		}
		p.Color, p.Opacity, p.None = c, c.A*op, c.None
	case fl.Gradient != nil:
		g, err := sceneGradient(fl.Gradient, nd)
		if err != nil {
			return p, err
		}
		p.Gradient, p.None, p.Opacity = g, false, op
	case fl.Pattern != "" || len(fl.Bitmap) > 0:
		p.Pattern, p.None = fl.Pattern, false
		if fl.Pattern == "" {
			p.Pattern = "bitmap"
		}
		if fl.Color == "" {
			p.Color, p.Opacity = color.Black, op
		}
		if fl.Background != "" {
			c, err := color.Parse(fl.Background)
			if err != nil {
				return p, fmt.Errorf("fill background: %w", err)
			}
			if !c.None {
				p.Background = &c
			}
		}
	}
	return p, nil
}

func sceneGradient(g *spec.Gradient, nd *node) (*Gradient, error) {
	stops, err := gradientStops(g)
	if err != nil {
		return nil, err
	}
	typ, err := gradientType(g)
	if err != nil {
		return nil, err
	}
	res := &Gradient{Angle: g.Angle.Degrees(), Center: geom.Vec{X: 0.5, Y: 0.5}, Radius: 0.5, Stops: stops}
	switch typ {
	case "linear", modeAlong, modeAcross:
		// PowerPoint: gradients along and across lines are linear
	case "radial", "conic":
		res.Radial = typ == "radial"
		res.Conic = typ == "conic"
		// the geometry in fractions of the box (anchors need the element)
		box := geom.Rect{Max: geom.Vec{X: 1, Y: 1}, Valid: true}
		var el *node
		if nd != nil {
			if d := nd.drawn(); d != nil && nd.kind == shapeKind {
				box, el = pathBox(d.Flat), nd
			} else if nd.path != nil {
				box, el = pathBox(nd.path.Flat), nd
			}
		}
		gg := *g
		if el == nil {
			// fractions only
			if gg.Center != nil && gg.Center.Anchor != "" {
				gg.Center = nil
			}
			if gg.Focus != nil && gg.Focus.Anchor != "" {
				gg.Focus = nil
			}
			if gg.Radius != nil && !gg.Radius.Relative {
				gg.Radius = nil
			}
		}
		c, fo, rx, ry, err := gradientGeometry(&gg, box, el)
		if err != nil {
			return nil, err
		}
		w, h := math.Max(box.Width(), 1e-6), math.Max(box.Height(), 1e-6)
		res.Center = geom.Vec{X: (c.X - box.Min.X) / w, Y: (c.Y - box.Min.Y) / h}
		res.Focus = geom.Vec{X: (fo.X - box.Min.X) / w, Y: (fo.Y - box.Min.Y) / h}
		res.Radius = (rx/w + ry/h) / 2
	}
	return res, nil
}

func sceneStroke(st strokeStyle) Stroke {
	s := Stroke{None: st.none, Color: st.color, Opacity: st.opacity, Width: st.width, Dash: st.dash, Cap: st.cap, Join: st.join, Align: st.align}
	if st.paint != nil {
		if p, err := scenePaint(st.paint); err == nil {
			s.Paint = &p
		}
	}
	return s
}

////////////////////////////////////////////////////////////////////////////////
// paths

// parsePath parses SVG path data with absolute commands (M, L, A, C, Z,
// as written by geom.Path) and maps it by x; arcs are converted to cubic
// Bézier curves.
func parsePath(d string, x geom.Xform) Path {
	f := strings.Fields(d)
	var res Path
	var cur, start geom.Vec
	num := func(i int) float64 {
		v, _ := strconv.ParseFloat(f[i], 64)
		return v
	}
	add := func(op byte, pts ...geom.Vec) {
		m := make([]geom.Vec, len(pts))
		for i, p := range pts {
			m[i] = x.Apply(p)
		}
		res = append(res, Segment{Op: op, Points: m})
	}
	for i := 0; i < len(f); {
		switch f[i] {
		case "M":
			cur = geom.Vec{X: num(i + 1), Y: num(i + 2)}
			start = cur
			add('M', cur)
			i += 3
		case "L":
			cur = geom.Vec{X: num(i + 1), Y: num(i + 2)}
			add('L', cur)
			i += 3
		case "C":
			c1, c2 := geom.Vec{X: num(i + 1), Y: num(i + 2)}, geom.Vec{X: num(i + 3), Y: num(i + 4)}
			cur = geom.Vec{X: num(i + 5), Y: num(i + 6)}
			add('C', c1, c2, cur)
			i += 7
		case "A":
			to := geom.Vec{X: num(i + 6), Y: num(i + 7)}
			for _, c := range arcCubics(cur, to, num(i+1), num(i+2), num(i+3), num(i+4) != 0, num(i+5) != 0) {
				add('C', c[0], c[1], c[2])
			}
			cur = to
			i += 8
		case "Z":
			add('Z')
			cur = start
			i++
		default:
			i++
		}
	}
	return res
}

// arcCubics converts an SVG elliptical arc into cubic Bézier curves (SVG
// implementation notes, F.6.5).
func arcCubics(p0, p1 geom.Vec, rx, ry, phiDeg float64, large, sweep bool) [][3]geom.Vec {
	if rx == 0 || ry == 0 || p0.Dist(p1) < 1e-12 {
		return [][3]geom.Vec{{p0, p1, p1}}
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	phi := phiDeg * math.Pi / 180
	sin, cos := math.Sincos(phi)
	dx, dy := (p0.X-p1.X)/2, (p0.Y-p1.Y)/2
	x1 := cos*dx + sin*dy
	y1 := -sin*dx + cos*dy
	if l := x1*x1/(rx*rx) + y1*y1/(ry*ry); l > 1 {
		rx, ry = rx*math.Sqrt(l), ry*math.Sqrt(l)
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	k := math.Sqrt(math.Max(0, num/den))
	if large == sweep {
		k = -k
	}
	cx1, cy1 := k*rx*y1/ry, -k*ry*x1/rx
	cx := cos*cx1 - sin*cy1 + (p0.X+p1.X)/2
	cy := sin*cx1 + cos*cy1 + (p0.Y+p1.Y)/2
	ang := func(ux, uy, vx, vy float64) float64 {
		return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
	}
	t1 := ang(1, 0, (x1-cx1)/rx, (y1-cy1)/ry)
	dt := ang((x1-cx1)/rx, (y1-cy1)/ry, (-x1-cx1)/rx, (-y1-cy1)/ry)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	} else if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	n := int(math.Ceil(math.Abs(dt) / (math.Pi / 2)))
	if n < 1 {
		n = 1
	}
	step := dt / float64(n)
	alpha := 4.0 / 3 * math.Tan(step/4)
	pt := func(t float64) (geom.Vec, geom.Vec) {
		st, ct := math.Sincos(t)
		p := geom.Vec{X: cx + rx*ct*cos - ry*st*sin, Y: cy + rx*ct*sin + ry*st*cos}
		d := geom.Vec{X: -rx*st*cos - ry*ct*sin, Y: -rx*st*sin + ry*ct*cos}
		return p, d
	}
	var res [][3]geom.Vec
	for i := 0; i < n; i++ {
		a, b := t1+float64(i)*step, t1+float64(i+1)*step
		pa, da := pt(a)
		pb, db := pt(b)
		if i == n-1 {
			pb = p1
		}
		res = append(res, [3]geom.Vec{pa.Add(da.Mul(alpha)), pb.Sub(db.Mul(alpha)), pb})
	}
	return res
}
