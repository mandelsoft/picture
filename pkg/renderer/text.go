package renderer

import (
	"encoding/base64"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/font"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

type fontStyle struct {
	family    string
	size      float64
	color     color.Color
	opacity   float64
	align     string // SVG text-anchor: start, middle, end
	bold      bool
	italic    bool
	underline bool
	lh        float64 // line distance
	sx, sy    float64
	font      *font.Resolved
	// paint is the paint server of a text with a color gradient (url(#id)),
	// "": the color
	paint string
}

// hex returns the paint of the text: its color or its gradient.
func (fs fontStyle) hex() string {
	if fs.paint != "" {
		return fs.paint
	}
	return fs.color.Hex()
}

func (l *layout) fontOf(t *spec.Text) (fontStyle, error) {
	fs := fontStyle{family: "sans-serif", size: 12, color: color.Black, opacity: 1, align: "middle", sx: 1, sy: 1}
	if t != nil {
		if t.Font != "" {
			fs.family = t.Font
		}
		fs.size = spec.LengthOf(t.Size, 12, 12)
		if fs.size <= 0 {
			return fs, fmt.Errorf("text: size must be positive")
		}
		if t.Color != "" {
			c, err := color.Parse(t.Color)
			if err != nil {
				return fs, fmt.Errorf("text: %w", err)
			}
			fs.color = c
		}
		fs.opacity = fs.color.A * f(t.Opacity, 1)
		switch strings.ToLower(t.Align) {
		case "", "center", "middle":
		case "left", "start":
			fs.align = "start"
		case "right", "end":
			fs.align = "end"
		default:
			return fs, fmt.Errorf("text: invalid align %q (use left, center or right)", t.Align)
		}
		fs.bold = t.Bold != nil && *t.Bold
		fs.italic = t.Italic != nil && *t.Italic
		fs.underline = t.Underline != nil && *t.Underline
		if t.Scale != nil {
			fs.sx, fs.sy = t.Scale.W, t.Scale.H
			if fs.sx <= 0 || fs.sy <= 0 {
				return fs, fmt.Errorf("text: scale must be positive")
			}
		}
	}
	fs.lh = 1.2 * fs.size
	if t != nil {
		fs.lh = f(t.LineHeight, 1.2) * fs.size
	}
	r, err := l.fonts.Resolve(fs.family, font.StyleOf(fs.bold, fs.italic))
	if err != nil {
		return fs, fmt.Errorf("text: %w", err)
	}
	fs.font = r
	return fs, nil
}

// outline reports whether texts are rendered as paths.
func (fs fontStyle) outline() bool {
	return fs.font.Family != nil && fs.font.Family.Outline
}

func (fs fontStyle) width(s string) float64 {
	return fs.font.Face.Width(s) * fs.size
}

// textBlock is a laid out text in text coordinates (unscaled, y axis down).
type textBlock struct {
	t      *spec.Text
	fs     fontStyle
	lines  []string
	widths []float64
	w, h   float64 // content
	pad    float64
	bw, bh float64 // box including padding
	// rich are the runs of the lines of a text with markup (nil for plain
	// texts), lineH their heights
	rich [][]run
	// lift is the downwards shift of the baselines of the lines by
	// formulas higher than the line
	lift  []float64
	lineH []float64
}

// layoutText lays out a text. avail is the width of the element used by
// wrap: true (none or 0 if unknown).
func (l *layout) layoutText(t *spec.Text, textElement bool, styles *spec.Styles, avail ...float64) (*textBlock, error) {
	if t != nil && t.Script != "" {
		return nil, fmt.Errorf("text: script is only possible for parts of a text given as list")
	}
	fs, err := l.fontOf(t)
	if err != nil {
		return nil, err
	}
	b := &textBlock{t: t, fs: fs}
	if t != nil && t.Markup != nil && *t.Markup {
		if err := l.layoutRich(b, styles, textElement, avail...); err != nil {
			return nil, err
		}
		return b, nil
	}
	if t != nil {
		b.lines = strings.Split(strings.TrimRight(t.Value, "\n"), "\n")
	}
	if t != nil && t.Wrap != nil {
		width := t.Wrap.Width
		if width == 0 && t.Wrap.Auto && len(avail) > 0 && avail[0] > 0 {
			// inside the padding, at least a margin of the text
			pad := spec.LengthOf(t.Padding, 0.3*fs.size, fs.size)
			width = avail[0] - 2*pad
		}
		if width > 0 {
			b.lines = wrapLines(b.lines, width/fs.sx, fs.width)
		}
	}
	for _, line := range b.lines {
		w := fs.width(line)
		b.widths = append(b.widths, w)
		if w > b.w {
			b.w = w
		}
	}
	b.h = float64(len(b.lines)) * fs.lh
	switch {
	case t != nil && t.Padding != nil:
		b.pad = t.Padding.Apply(fs.size)
	case textElement || (t != nil && (t.Background != "" || t.Border != nil)):
		b.pad = 0.3 * fs.size
	}
	b.bw, b.bh = b.w+2*b.pad, b.h+2*b.pad
	return b, nil
}

// wrapLines breaks the lines at spaces so that they fit into width (a
// word longer than width gets a line of its own).
func wrapLines(lines []string, width float64, measure func(string) float64) []string {
	var res []string
	for _, line := range lines {
		words := strings.Fields(line)
		if len(words) == 0 {
			res = append(res, line)
			continue
		}
		cur := words[0]
		for _, w := range words[1:] {
			if measure(cur+" "+w) <= width {
				cur += " " + w
			} else {
				res = append(res, cur)
				cur = w
			}
		}
		res = append(res, cur)
	}
	return res
}

// textBoxSize is the default size of a text element (avail: its given
// width, 0 for none).
func (l *layout) textBoxSize(t *spec.Text, avail float64, styles *spec.Styles) (float64, float64, error) {
	if t == nil || t.Value == "" {
		return 40, 20, nil
	}
	b, err := l.layoutText(t, true, styles, avail)
	if err != nil {
		return 0, 0, err
	}
	return b.bw * b.fs.sx, b.bh * b.fs.sy, nil
}

// topLeft returns the upper left corner of the box relative to the point
// the box anchor is placed on.
func (b *textBlock) topLeft(anchor string) (geom.Vec, error) {
	d, ok := compass[strings.ToLower(strings.TrimSpace(anchor))]
	if !ok && anchor != "" {
		return geom.Vec{}, fmt.Errorf("text: invalid anchor %q (use center or a compass direction)", anchor)
	}
	return geom.Vec{X: -b.bw/2 - d.X*b.bw/2, Y: -b.bh/2 - d.Y*b.bh/2}, nil
}

// label is a positioned text block.
type label struct {
	b  *textBlock
	x  geom.Xform // text coordinates -> target coordinates (without stretching)
	tl geom.Vec   // upper left corner of the box in text coordinates
	// polys are the outlines of a text warped as a whole (coordinates of
	// x, drawn instead of the text), bold the stroke of a synthesized bold
	polys [][]geom.Vec
	bold  bool
	// whole is the text mapped as a whole: drawn as a text with its affine
	// map if possible (SVG)
	whole *wholeText
	// band is the background of a text set along a curve (target
	// coordinates), drawn with the background and border of bandText
	band     []geom.Vec
	bandText *spec.Text
}

// stretched maps unscaled text coordinates into target coordinates.
func (l *label) apply(p geom.Vec) geom.Vec {
	return l.x.Apply(geom.Vec{X: p.X * l.b.fs.sx, Y: p.Y * l.b.fs.sy})
}

func (l *label) corners() []geom.Vec {
	if l.polys != nil {
		var r geom.Rect
		for _, poly := range l.polys {
			for _, p := range poly {
				r.Add(p)
			}
		}
		return []geom.Vec{l.x.Apply(r.Min), l.x.Apply(geom.Vec{X: r.Max.X, Y: r.Min.Y}), l.x.Apply(r.Max), l.x.Apply(geom.Vec{X: r.Min.X, Y: r.Max.Y})}
	}
	b := l.b
	return []geom.Vec{
		l.apply(l.tl), l.apply(l.tl.Add(geom.Vec{X: b.bw})),
		l.apply(l.tl.Add(geom.Vec{X: b.bw, Y: b.bh})), l.apply(l.tl.Add(geom.Vec{Y: b.bh})),
	}
}

// label lays out the text of an element. target maps scope coordinates
// into the requested coordinate system.
func (n *node) label(target geom.Xform, draw bool) (*label, error) {
	return n.labelFor(n.el.Text, target, draw)
}

// labelFor lays out a text (the text or one of the labels) of an element.
func (n *node) labelFor(t *spec.Text, target geom.Xform, draw bool) (*label, error) {
	if n.kind == lineKind && t.Align == "" {
		if a := n.lineTextAlign(t); a != "" {
			c := *t
			c.Align = a
			t = &c
		}
	}
	isText := n.typ == "text"
	w := n.w
	if n.crop != nil && isText {
		w = n.crop.w // the text of a text element is laid out uncropped
	}
	b, err := n.scope.l.layoutText(t, isText, n.styles, w)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", n, err)
	}
	return n.placeBlock(t, b, target, draw)
}

// placeBlock places a laid out block (a text or the box of an element
// label) for the text settings t at the element.
func (n *node) placeBlock(t *spec.Text, b *textBlock, target geom.Xform, draw bool) (*label, error) {
	isText := n.typ == "text"
	var off geom.Vec
	if t.Offset != nil {
		off = geom.Vec{X: t.Offset.X, Y: -t.Offset.Y}
	}
	anchor := t.Anchor
	var x geom.Xform
	if n.kind == lineKind || (n.between && t != n.el.Text) {
		var err error
		if x, anchor, err = n.lineLabel(t, b, off); err != nil {
			return nil, err
		}
	} else {
		pos := t.Position
		if anchor == "" && isText {
			anchor = map[string]string{"start": "w", "end": "e"}[b.fs.align]
		}
		if pos == "" {
			if isText {
				pos = anchor
			} else {
				// visually centered, e.g. for triangles
				pos = "centroid"
			}
		}
		lp, err := n.localAnchor(pos)
		if err != nil {
			return nil, err
		}
		if n.keptAt != nil && t == n.el.Text && t.Position == "" {
			// a kept text of a warped element: at the mapped point
			lp = *n.keptAt
		}
		if d, ok := compass[strings.ToLower(strings.TrimSpace(anchor))]; ok && t.Gap != nil && !d.IsZero() {
			// the distance from the position, away from the anchor of the
			// text box (at the sides with the leading, see caption)
			dir := d.Mul(-1).Norm()
			off = off.Add(dir.Mul(t.Gap.Apply(b.fs.size)))
			off.X += dir.X * sideLeading * b.fs.size
		}
		x = n.frameFor(draw).Compose(geom.Xform{T: lp.Add(off), S: 1})
	}
	x = target.Compose(x)
	if t.Upright != nil && *t.Upright {
		x.Rot = 0
	}
	if draw && t.Resizable != nil && !*t.Resizable && !n.keepSize {
		// the scaling of the enclosing groups and instances is cancelled
		// around the position of the label
		if k := n.scope.drawXform().S; k != 0 {
			x.S /= k
		}
	}
	x.Rot += spec.AngleOf(t.Rotate, 0)
	tl, err := b.topLeft(anchor)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", n, err)
	}
	return &label{b: b, x: x, tl: tl}, nil
}

func (r *renderer) label(lb *label) error {
	if wt := lb.whole; wt != nil && wt.affine {
		// a text with an affine map (mirrored, skewed): a text in the
		// local coordinates, mapped by the transformation
		fmt.Fprintf(&r.body, `<g transform="%s %s">`, strings.TrimSpace(lb.x.SVG()), wt.m.SVG())
		t := *lb.b.t
		t.Gradient = wt.grad
		b := *lb.b
		b.t = &t
		local := &label{b: &b, x: geom.Xform{T: wt.org, S: 1, Rot: spec.AngleOf(lb.b.t.Rotate, 0)}, tl: wt.tl}
		if err := r.label(local); err != nil {
			return err
		}
		r.body.WriteString("</g>")
		return nil
	}
	b := lb.b
	if g := b.t.Gradient; g != nil && b.fs.paint == "" {
		// the color gradient over the text (its content box)
		box := geom.Rect{Min: lb.tl.Add(geom.Vec{X: b.pad, Y: b.pad}), Valid: true}
		box.Max = box.Min.Add(geom.Vec{X: b.w, Y: b.h})
		if lb.polys != nil {
			box = geom.Rect{}
			for _, p := range lb.polys {
				for _, v := range p {
					box.Add(v)
				}
			}
		}
		url, err := r.gradientFrame(g, box, math.Max(box.Width(), box.Height()), nil)
		if err != nil {
			return fmt.Errorf("text: %w", err)
		}
		b.fs.paint = "url(#" + url + ")"
		defer func() { b.fs.paint = "" }()
	}
	fs := b.fs
	out := &r.body
	if lb.band != nil {
		if err := r.band(lb); err != nil {
			return err
		}
	}
	if lb.polys != nil {
		return r.outlinePolys(lb)
	}
	tr := lb.x.SVG()
	if fs.sx != 1 || fs.sy != 1 {
		tr += fmt.Sprintf(" scale(%s %s)", n(fs.sx), n(fs.sy))
	}
	out.WriteString("<g")
	if tr != "" {
		fmt.Fprintf(out, ` transform="%s"`, strings.TrimSpace(tr))
	}
	out.WriteString(">")
	t := b.t
	if t.Background != "" || t.Border != nil {
		fill := ` fill="none"`
		if t.Background != "" {
			c, err := color.Parse(t.Background)
			if err != nil {
				return fmt.Errorf("text background: %w", err)
			}
			if !c.None {
				fill = fmt.Sprintf(` fill="%s"%s`, c.Hex(), opacityAttr("fill-opacity", c.A))
			}
		}
		st, err := strokeOf(t.Border, false)
		if err != nil {
			return fmt.Errorf("text border: %w", err)
		}
		if err := r.strokePaint(&st, geom.Rect{Min: lb.tl, Max: lb.tl.Add(geom.Vec{X: b.bw, Y: b.bh}), Valid: true}); err != nil {
			return fmt.Errorf("text border: %w", err)
		}
		rad := ""
		if t.Radius != nil {
			rad = fmt.Sprintf(` rx="%s"`, n(t.Radius.Apply(math.Min(b.bw, b.bh))))
		}
		fmt.Fprintf(out, `<rect x="%s" y="%s" width="%s" height="%s"%s%s%s/>`,
			n(lb.tl.X), n(lb.tl.Y), n(b.bw), n(b.bh), rad, fill, st.attrs())
	}
	x := lb.tl.X + b.pad
	switch fs.align {
	case "middle":
		x = lb.tl.X + b.bw/2
	case "end":
		x = lb.tl.X + b.bw - b.pad
	}
	if b.rich != nil {
		if err := r.richText(b, lb.tl); err != nil {
			return err
		}
		out.WriteString("</g>\n")
		return nil
	}
	if fs.outline() {
		if err := r.outlineText(b, lb.tl, x); err != nil {
			return err
		}
		out.WriteString("</g>\n")
		return nil
	}
	if fs.font.Family != nil && fs.font.Family.Embed {
		if err := r.embedFont(fs.font); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, `<text font-family="%s" font-size="%s" fill="%s"%s text-anchor="%s" dominant-baseline="central"`,
		esc(fs.family), n(fs.size), fs.hex(), opacityAttr("fill-opacity", fs.opacity), fs.align)
	if fs.bold {
		out.WriteString(` font-weight="bold"`)
	}
	if fs.italic {
		out.WriteString(` font-style="italic"`)
	}
	if fs.underline {
		out.WriteString(` text-decoration="underline"`)
	}
	out.WriteString(">")
	for i, l := range b.lines {
		y := lb.tl.Y + b.pad + (float64(i)+0.5)*fs.lh
		fmt.Fprintf(out, `<tspan x="%s" y="%s"%s>%s</tspan>`, n(x), n(y), r.lineAttrs(b, i), esc(l))
	}
	out.WriteString("</text></g>\n")
	return nil
}

// outlineText renders the lines of a text block as paths. x is the
// alignment position of the lines.
// outlinePolys draws the outlines of a text warped as a whole.
func (r *renderer) outlinePolys(lb *label) error {
	fs := lb.b.fs
	out := &r.body
	var d strings.Builder
	for _, poly := range lb.polys {
		for k, p := range poly {
			q := lb.x.Apply(p)
			if k == 0 {
				d.WriteString("M")
			} else {
				d.WriteString("L")
			}
			d.WriteString(n(q.X) + " " + n(q.Y))
		}
		d.WriteString("Z")
	}
	fmt.Fprintf(out, `<path d="%s" fill="%s"%s`, d.String(), fs.hex(), opacityAttr("fill-opacity", fs.opacity))
	if lb.bold {
		fmt.Fprintf(out, ` stroke="%s" stroke-width="%s" stroke-linejoin="round"%s`, fs.hex(), n(fs.size*0.03), opacityAttr("stroke-opacity", fs.opacity))
	}
	out.WriteString("/>\n")
	return nil
}

func (r *renderer) outlineText(b *textBlock, tl geom.Vec, x float64) error {
	fs := b.fs
	file := fs.font.File
	out := &r.body
	paint := fmt.Sprintf(` fill="%s"%s`, fs.hex(), opacityAttr("fill-opacity", fs.opacity))
	if fs.font.SyntheticBold {
		paint += fmt.Sprintf(` stroke="%s" stroke-width="%s" stroke-linejoin="round"%s`, fs.hex(), n(fs.size*0.03), opacityAttr("stroke-opacity", fs.opacity))
	}
	// the center of the line box corresponds to dominant-baseline central
	shift := (file.Ascent() - file.Descent()) / 2 * fs.size
	for i, line := range b.lines {
		w := b.widths[i]
		x0 := x
		switch fs.align {
		case "middle":
			x0 = x - w/2
		case "end":
			x0 = x - w
		}
		base := tl.Y + b.pad + (float64(i)+0.5)*fs.lh + shift
		d, err := file.Outline(line, fs.size, x0, base)
		if err != nil {
			return err
		}
		skew := ""
		if fs.font.SyntheticItalic {
			skew = fmt.Sprintf(` transform="translate(%s %s) skewX(-12) translate(%s %s)"`, n(x0), n(base), n(-x0), n(-base))
		}
		if d != "" {
			fmt.Fprintf(out, `<path d="%s"%s%s/>`, d, paint, skew)
		}
		if fs.underline {
			fmt.Fprintf(out, `<rect x="%s" y="%s" width="%s" height="%s" fill="%s"%s%s/>`,
				n(x0), n(base+0.1*fs.size), n(w), n(0.06*fs.size), fs.hex(), opacityAttr("fill-opacity", fs.opacity), skew)
		}
	}
	return nil
}

// embedFont embeds the font file of a resolved font as @font-face rule.
func (r *renderer) embedFont(f *font.Resolved) error {
	data, format, err := f.File.Data()
	if err != nil {
		return err
	}
	weight, style := "normal", "normal"
	if f.File.Style.IsBold() {
		weight = "bold"
	}
	if f.File.Style.IsItalic() {
		style = "italic"
	}
	mime := map[string]string{"truetype": "font/ttf", "opentype": "font/otf", "woff": "font/woff", "woff2": "font/woff2"}[format]
	r.def("font", fmt.Sprintf("<style>@font-face{font-family:\"%s\";font-weight:%s;font-style:%s;src:url(data:%s;base64,%s) format(\"%s\")}</style>\n",
		esc(f.Family.Name), weight, style, mime, base64.StdEncoding.EncodeToString(data), format))
	return nil
}

func hasText(t *spec.Text) bool { return t != nil && t.Value != "" }

// hasLabels reports whether the element has a text label or a caption.
func (n *node) hasLabels() bool {
	if hasText(n.el.Text) || hasText(n.el.Caption) {
		return true
	}
	for _, t := range n.el.Labels {
		if hasText(t) {
			return true
		}
	}
	return false
}

// labels returns the text label and the caption of an element (if given).
func (n *node) labels(target geom.Xform, draw bool) ([]*label, error) {
	var res []*label
	if hasText(n.el.Text) && n.wholeText != nil {
		res = append(res, &label{b: n.wholeText.b, x: target.Compose(n.frameFor(draw)), polys: n.wholeText.polys, bold: n.wholeText.bold, whole: n.wholeText})
	} else if hasText(n.el.Text) && n.curvedBlock != nil {
		res = append(res, glyphLabels(n.curved, n.curvedBlock, target.Compose(n.frameFor(draw)), n.curvedBand)...)
	} else if hasText(n.el.Text) {
		if follows(n.el.Text) {
			lbs, err := n.followLabels(n.el.Text, target)
			if err != nil {
				return nil, err
			}
			res = append(res, lbs...)
		} else {
			lb, err := n.label(target, draw)
			if err != nil {
				return nil, err
			}
			res = append(res, lb)
		}
	}
	for i, t := range n.el.Labels {
		if !hasText(t) {
			continue
		}
		if follows(t) {
			lbs, err := n.followLabels(t, target)
			if err != nil {
				return nil, fmt.Errorf("labels[%d]: %w", i+1, err)
			}
			res = append(res, lbs...)
			continue
		}
		lb, err := n.labelFor(t, target, draw)
		if err != nil {
			return nil, fmt.Errorf("labels[%d]: %w", i+1, err)
		}
		res = append(res, lb)
	}
	if hasText(n.el.Caption) {
		lb, err := n.caption(target, draw)
		if err != nil {
			return nil, err
		}
		res = append(res, lb)
	}
	return res, nil
}

// caption lays out the caption of an element: the text box is put outside
// of the bounding box of the element's outline (in scope coordinates) at
// the side given by position (default s), with distance gap.
func (n *node) caption(target geom.Xform, draw bool) (*label, error) {
	t := *n.el.Caption
	t.Size = captionSize(t.Size)
	if t.Color == "" {
		t.Color = "dimgray"
	}
	b, err := n.scope.l.layoutText(&t, false, n.styles)
	if err != nil {
		return nil, fmt.Errorf("%s: caption: %w", n, err)
	}
	pos := strings.ToLower(strings.TrimSpace(t.Position))
	if pos == "" {
		pos = "s"
	}
	d, ok := compass[pos]
	if !ok || d.IsZero() {
		return nil, fmt.Errorf("%s: caption: invalid position %q (use a compass direction)", n, t.Position)
	}
	var box geom.Rect
	if n.kind == lineKind {
		for _, p := range n.track {
			box.Add(p)
		}
	} else {
		box = n.flowBox(n.frameFor(draw))
	}
	gap := spec.LengthOf(t.Gap, 4, b.fs.size)
	inside := t.Inside != nil && *t.Inside
	p := edge(box, d).Add(geom.Vec{X: d.X, Y: d.Y}.Norm().Mul(gap))
	if !inside && (t.Orient == "" || strings.EqualFold(strings.TrimSpace(t.Orient), "horizontal")) {
		// the text box is tight at the left and right of the glyphs but
		// has the leading and ascent above and below them: the same
		// visual distance at the sides
		p.X += d.X * sideLeading * b.fs.size
	}
	if inside {
		p = edge(box, d).Sub(d.Mul(gap))
	}
	// the orientation: the rotation of the text and the direction from
	// the text to the element
	rot, facing := 0.0, d.Mul(-1)
	switch strings.ToLower(strings.TrimSpace(t.Orient)) {
	case "", "horizontal":
	case "side":
		rot = sideRotation(d)
	case "tangent":
		if q, nrm, ok := n.tangentPoint(box, d, draw); ok {
			p = q.Add(nrm.Mul(gap))
			if inside {
				p = q.Sub(nrm.Mul(gap))
			}
			rot = readable(geom.Vec{X: -nrm.Y, Y: nrm.X}.Angle())
			facing = nrm.Mul(-1)
		}
	default:
		return nil, fmt.Errorf("%s: caption: invalid orient %q (use horizontal, side or tangent)", n, t.Orient)
	}
	if inside {
		facing = facing.Mul(-1)
	}
	if t.Offset != nil {
		p = p.Add(geom.Vec{X: t.Offset.X, Y: -t.Offset.Y})
	}
	anchor := t.Anchor
	if anchor == "" {
		// the side of the text box facing the element (inside: facing
		// the outline)
		anchor = directionName(snapCompass(facing.Rotate(-rot)))
	}
	if t.Offset == nil && t.Rotate == nil && (d.X == 0 || d.Y == 0) {
		if s, ok := n.dockShift(b, box, d, p, anchor, rot); ok {
			p = p.Add(s)
		}
	}
	x := target.Compose(geom.Xform{T: p, S: 1})
	if t.Upright != nil && *t.Upright {
		x.Rot = 0
	}
	x.Rot += rot + spec.AngleOf(t.Rotate, 0)
	tl, err := b.topLeft(anchor)
	if err != nil {
		return nil, fmt.Errorf("%s: caption: %w", n, err)
	}
	return &label{b: b, x: x, tl: tl}, nil
}

// directionName returns the compass name of a compass vector.
func directionName(d geom.Vec) string {
	for _, name := range []string{"n", "s", "e", "w", "ne", "nw", "se", "sw"} {
		if compass[name] == d {
			return name
		}
	}
	return "c"
}

// labels renders the text label and the caption of an element.
func (r *renderer) labels(n *node) error {
	lbs, err := n.labels(n.scope.drawXform(), true)
	if err != nil {
		return err
	}
	for _, lb := range lbs {
		if err := r.label(lb); err != nil {
			return err
		}
	}
	return nil
}

// lineLabel places a text of a line: at its position (start, mid, end,
// v<n>, <n>%), above, below or centered on the line (side, distance gap),
// horizontal or along the line (turned to stay readable). Texts at the
// start are aligned to the start (extending into the line), at the end to
// the end, others are centered; if possible, texts do not extend beyond
// the ends of the line and its line end symbols. It returns the
// transformation of the text (scope coordinates) and the anchor of the
// text box put onto the position.
func (n *node) lineLabel(t *spec.Text, b *textBlock, off geom.Vec) (geom.Xform, string, error) {
	lp, err := n.linePlacement(t)
	if err != nil {
		return geom.Xform{}, "", err
	}
	L := geom.PolylineLength(n.track)
	s := lp.s
	if t.Anchor == "" {
		const inset = 4.0
		in0 := inset + n.headLength(false, n.pts[0], geom.PolylineDir(n.track, 0))
		in1 := inset + n.headLength(true, n.pts[len(n.pts)-1], geom.PolylineDir(n.track, 1).Mul(-1))
		switch lp.end {
		case "start":
			s = math.Min(in0, L)
		case "end":
			s = math.Max(L-in1, 0)
		default:
			// extent of the text box in line direction
			ext := b.bw
			if !lp.along {
				d := geom.PolylineDir(n.track, frac(s, L))
				ext = math.Abs(d.X)*b.bw + math.Abs(d.Y)*b.bh
			}
			lo, hi := in0+ext/2, L-in1-ext/2
			if lo <= hi {
				s = math.Max(lo, math.Min(hi, s))
			} else {
				s = (in0 + L - in1) / 2
			}
		}
	}
	p := geom.PolylineAt(n.track, frac(s, L))
	dir := geom.PolylineDir(n.track, frac(s, L))

	anchor, d := t.Anchor, geom.Vec{}
	if anchor == "" {
		gap := spec.LengthOf(t.Gap, 2, b.fs.size)
		v := ""
		switch lp.side {
		case "above":
			v, d = "s", geom.Vec{Y: -gap}
		case "below":
			v, d = "n", geom.Vec{Y: gap}
		}
		anchor = v + lp.h
		switch lp.side {
		case "w":
			anchor, d = "e", geom.Vec{X: -gap}
		case "e":
			anchor, d = "w", geom.Vec{X: gap}
		}
		if anchor == "" {
			anchor = "c"
		}
		if t.Offset != nil && !lp.along {
			d = geom.Vec{}
		}
		if n.between && !d.IsZero() {
			// the distance from the outline of the shape
			sd := d
			if lp.along {
				a := dir
				if lp.flipped {
					a = a.Mul(-1)
				}
				sd = d.Rotate(a.Angle())
			}
			hit, tan, ok := n.outlineHit(p, sd.Norm())
			if ok && lp.along && t.Anchor == "" {
				// along the outline at the point of the text, outside of it
				return n.outlineLabel(hit, tan, dir, sd.Norm(), d.Len(), lp, off)
			}
			if ok {
				d = d.Mul((d.Len() + hit.Sub(p).Len()) / d.Len())
			}
		}
	}
	if !lp.along {
		return geom.Xform{T: p.Add(d).Add(off), S: 1}, anchor, nil
	}
	if lp.flipped {
		dir = dir.Mul(-1)
	}
	return geom.Xform{T: p, Rot: dir.Angle(), S: 1}.Compose(geom.Xform{T: d.Add(off), S: 1}), anchor, nil
}

func frac(s, l float64) float64 {
	if l <= 0 {
		return 0
	}
	return math.Max(0, math.Min(1, s/l))
}

// linePos describes the placement of a text of a line.
type linePos struct {
	s       float64 // position as length along the line
	end     string  // start, end or empty
	side    string  // above, below, center; w, e: beside steep lines
	along   bool
	flipped bool   // along: the text is turned to stay readable
	h       string // horizontal side of the text box at the position: w, e or empty
}

// linePlacement evaluates the placement fields of a text of a line.
func (n *node) linePlacement(t *spec.Text) (linePos, error) {
	var lp linePos
	pos := strings.ToLower(strings.TrimSpace(t.Position))
	if pos == "" {
		pos = "mid"
	}
	if _, err := n.lineAnchor(pos); err != nil {
		return lp, err
	}
	L := geom.PolylineLength(n.track)
	lp.s = L / 2
	switch pos {
	case "start", "from", "begin":
		lp.end, lp.s = "start", 0
	case "end", "to":
		lp.end, lp.s = "end", L
	default:
		if v, err := spec.ParseOffset(pos); err == nil {
			lp.s = math.Max(0, math.Min(1, v)) * L
		} else if strings.HasPrefix(pos, "v") {
			if i, err := strconv.Atoi(pos[1:]); err == nil && i >= 1 && i <= len(n.pts) {
				lp.s = geom.PolylineLength(n.pts[:i])
			}
		}
	}
	switch strings.ToLower(t.Side) {
	case "", "above":
		lp.side = "above"
	case "below":
		lp.side = "below"
	case "center", "centered", "on":
		lp.side = "center"
	case "left", "right":
		lp.side = strings.ToLower(t.Side)
	default:
		return lp, fmt.Errorf("%s: invalid side %q (use above, below, left, right or center)", n, t.Side)
	}
	// shapes between two points: along the line by default
	lp.along = (t.Along != nil && *t.Along) || (t.Along == nil && n.between)
	dir := geom.PolylineDir(n.track, frac(lp.s, L))
	lp.flipped = dir.X < -1e-9 || (math.Abs(dir.X) <= 1e-9 && dir.Y > 0)
	if lp.side == "left" || lp.side == "right" {
		// left and right in the direction of the line: above or below the
		// text, for horizontal texts at steep lines beside it (w, e)
		nrm := dir.Perp()
		if lp.side == "right" {
			nrm = nrm.Mul(-1)
		}
		up := geom.Vec{Y: -1}
		if lp.along {
			a := dir
			if lp.flipped {
				a = a.Mul(-1)
			}
			up = up.Rotate(a.Angle())
		}
		switch c := nrm.Dot(up); {
		case c > 0.5 || (lp.along && c > 0):
			lp.side = "above"
		case c < -0.5 || lp.along:
			lp.side = "below"
		case nrm.X < 0:
			lp.side = "w"
		default:
			lp.side = "e"
		}
	}
	// the text extends into the line: in reading direction to the right at
	// the start, to the left at the end
	right := lp.end == "start"
	if lp.along {
		if lp.flipped {
			right = !right
		}
	} else {
		const steep = 0.1 // nearly vertical lines: centered
		switch {
		case math.Abs(dir.X) < steep:
			return lp, nil // centered at the position
		case dir.X < 0:
			right = !right
		}
	}
	if lp.end != "" {
		if right {
			lp.h = "w"
		} else {
			lp.h = "e"
		}
	}
	return lp, nil
}

// lineTextAlign returns the default alignment of the lines of a text of a
// line: left at the start, right at the end, else centered.
func (n *node) lineTextAlign(t *spec.Text) string {
	lp, err := n.linePlacement(t)
	if err != nil || t.Anchor != "" {
		return ""
	}
	switch lp.h {
	case "w":
		return "left"
	case "e":
		return "right"
	}
	return ""
}

// headLength returns how far the symbol at an end of the line extends
// from the end point into the line (inward: unit vector into the line).
func (n *node) headLength(atEnd bool, p, inward geom.Vec) float64 {
	res := 0.0
	add := func(q geom.Vec) { res = math.Max(res, q.Sub(p).Dot(inward)) }
	for _, h := range n.heads {
		if h.atEnd != atEnd {
			continue
		}
		for _, pl := range h.polys {
			for _, q := range pl.pts {
				add(q)
			}
		}
		if h.circle {
			add(h.c.Add(inward.Mul(h.r)))
		}
		if h.symbol != nil && h.symbol.outline != nil {
			fr := h.symbol.frame()
			for _, q := range h.symbol.outline.Flat {
				add(fr.Apply(q))
			}
		}
	}
	return res
}

// sideLeading is the additional distance of a caption at the left or right
// of an element, relative to the font size: the visual space above and
// below the glyphs within the text box.
const sideLeading = 0.25

// captionSize returns the absolute font size of a caption (default 10, a
// relative size refers to it).
func captionSize(l *spec.Length) *spec.Length {
	v := spec.Absolute(spec.LengthOf(l, 10, 10))
	return &v
}
