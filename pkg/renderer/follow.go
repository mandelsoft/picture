package renderer

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

func follows(t *spec.Text) bool { return t != nil && t.Follow != nil && *t.Follow }

// checkFollow checks the settings of a text set along a curve.
func (n *node) checkFollow(t *spec.Text) error {
	switch {
	case t.Element != nil:
		return fmt.Errorf("%s: follow is not possible for elements as labels", n)
	case t.Markup != nil && *t.Markup:
		return fmt.Errorf("%s: follow is not possible for texts with markup", n)
	case t.Anchor != "" || t.Offset != nil || t.Rotate != nil || (t.Upright != nil && *t.Upright):
		return fmt.Errorf("%s: anchor, offset, rotate and upright are not possible with follow", n)
	case t.Along != nil && !*t.Along:
		return fmt.Errorf("%s: follow sets the text along the line (along: false is not possible)", n)
	}
	return nil
}

// followLabels sets a text character by character along a curve: the
// track of a line or the outline of a shape between two points. Each
// character is a label of its own, turned along the curve. The lines of
// the text are stacked beside the curve: above it the last line is next to
// it, below it the first one, with side center the curve runs through the
// middle of the lines. The curve is walked in reading direction, so that
// the text never stands on its head. A background or border of the text
// is drawn as band around the text along the curve.
func (n *node) followLabels(t *spec.Text, target geom.Xform) ([]*label, error) {
	shape := n.kind == shapeKind && !n.between
	if n.kind != lineKind && !(n.kind == shapeKind && n.outline != nil && t != n.el.Text) {
		return nil, fmt.Errorf("%s: follow is only possible for texts of lines and labels of shapes", n)
	}
	if err := n.checkFollow(t); err != nil {
		return nil, err
	}
	b, err := n.scope.l.layoutText(t, false, n.styles)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", n, err)
	}
	fc := followCurve{gap: spec.LengthOf(t.Gap, 2, b.fs.size)}
	if shape {
		if err := fc.shape(n, t); err != nil {
			return nil, err
		}
		gs, upper, lower := setCurved(b, &fc)
		return glyphLabels(gs, b, target, bandOf(upper, lower, bandCorners(t, b.bh))), nil
	}
	// placement as for texts along the line
	at := *t
	yes := true
	at.Along = &yes
	lp, err := n.linePlacement(&at)
	if err != nil {
		return nil, err
	}
	if n.between {
		err = fc.outline(n, lp)
	} else {
		fc.track(n, lp)
	}
	if err != nil {
		return nil, err
	}
	gs, upper, lower := setCurved(b, &fc)
	return glyphLabels(gs, b, target, bandOf(upper, lower, bandCorners(t, b.bh))), nil
}

// bandCorners returns the rounded corners of the band of a text (radius).
func bandCorners(t *spec.Text, h float64) []geom.Corner {
	// relative: of the height of the text box
	r := spec.LengthOf(t.Radius, 0, h)
	if r <= 0 {
		return nil
	}
	c := geom.Corner{In: r, Out: r, Round: true}
	return []geom.Corner{c, c, c, c}
}

// curvedGlyph is a character of a text set along a curve: its center and
// rotation.
type curvedGlyph struct {
	ch  string
	w   float64
	p   geom.Vec
	rot float64
}

// mapGlyph maps a character by f: its position and its direction (by the
// derivative of f along the text); its form is kept.
func (g *curvedGlyph) mapGlyph(f func(geom.Vec) geom.Vec) {
	ex := geom.Vec{X: 1}.Rotate(g.rot)
	jx, jy := jacobian(f, g.p)
	g.p = f(g.p)
	if d := jx.Mul(ex.X).Add(jy.Mul(ex.Y)); d.Len() > 1e-9 {
		g.rot = d.Angle()
	}
}

// jacobian returns the derivatives of f at p in x and y.
func jacobian(f func(geom.Vec) geom.Vec, p geom.Vec) (geom.Vec, geom.Vec) {
	const e = 0.25
	jx := f(p.Add(geom.Vec{X: e})).Sub(f(p.Sub(geom.Vec{X: e}))).Mul(1 / (2 * e))
	jy := f(p.Add(geom.Vec{Y: e})).Sub(f(p.Sub(geom.Vec{Y: e}))).Mul(1 / (2 * e))
	return jx, jy
}

// setCurved sets the lines of a text block along a curve. It returns the
// characters and the band around the text along the curve (a closed
// polygon, including the padding of the text).
func setCurved(b *textBlock, fc *followCurve) ([]curvedGlyph, []geom.Vec, []geom.Vec) {
	fs := b.fs
	k := len(b.lines)
	// a dense curve: the offset curves of the lines and of the band
	// correspond point by point
	base := subPolyline(fc.pts, 0, 1, 2)
	L0 := geom.PolylineLength(base)
	var res []curvedGlyph
	lo, hi := math.Inf(1), math.Inf(-1)
	oMin, oMax := math.Inf(1), math.Inf(-1)
	for i, line := range b.lines {
		// the distance of the center of the line from the curve, in the
		// direction above the text
		var o float64
		switch fc.side {
		case "above":
			o = fc.gap + b.pad + fs.lh/2 + float64(k-1-i)*fs.lh
		case "below":
			o = -(fc.gap + b.pad + fs.lh/2 + float64(i)*fs.lh)
		default:
			o = (float64(k-1)/2 - float64(i)) * fs.lh
		}
		oMin, oMax = math.Min(oMin, o), math.Max(oMax, o)
		curve := offsetCurve(base, o)
		L := geom.PolylineLength(curve)
		if L <= 0 {
			continue
		}
		w := b.widths[i] * fs.sx
		start := fc.start(L, w)
		if w > 0 && L0 > 0 {
			// the ends of the line on the curve itself (the offset curve is
			// not stretched evenly)
			lo = math.Min(lo, baseLength(base, curve, start)/L0)
			hi = math.Max(hi, baseLength(base, curve, start+w)/L0)
		}
		runes := []rune(line)
		for j, r := range runes {
			ch := string(r)
			cw := fs.width(ch) * fs.sx
			if ch == " " || cw <= 0 {
				continue
			}
			sg := start + fs.width(string(runes[:j]))*fs.sx + cw/2
			res = append(res, curvedGlyph{ch: ch, w: cw / fs.sx,
				p: geom.PolylineAt(curve, frac(sg, L)), rot: geom.PolylineDir(curve, frac(sg, L)).Angle()})
		}
	}
	if len(res) == 0 || L0 <= 0 {
		return res, nil, nil
	}
	// the band: along the part of the curve the text covers, around the
	// boxes of the characters (their corners, projected onto the curve)
	top, bottom := oMax+fs.lh/2, oMin-fs.lh/2
	cum := make([]float64, len(base))
	for i := 1; i < len(base); i++ {
		cum[i] = cum[i-1] + base[i].Dist(base[i-1])
	}
	// near the text only: the curve may run around a shape twice
	win0, win1 := lo*L0-2*fs.lh, hi*L0+2*fs.lh
	for _, g := range res {
		x := geom.Xform{T: g.p, Rot: g.rot, S: 1}
		for _, c := range []geom.Vec{{X: -g.w / 2, Y: -fs.lh / 2}, {X: g.w / 2, Y: -fs.lh / 2}, {X: g.w / 2, Y: fs.lh / 2}, {X: -g.w / 2, Y: fs.lh / 2}} {
			sa, o := project(base, cum, x.Apply(c), win0, win1)
			lo, hi = math.Min(lo, sa/L0), math.Max(hi, sa/L0)
			top, bottom = math.Max(top, o), math.Min(bottom, o)
		}
	}
	// a little room around the text without padding
	pad := b.pad
	if pad == 0 {
		pad = 0.15 * fs.size
	}
	lo, hi = math.Max(0, lo-pad/L0), math.Min(1, hi+pad/L0)
	sub := subPolyline(base, lo, hi, math.Inf(1))
	return res, offsetCurve(sub, top+pad), offsetCurve(sub, bottom-pad)
}

// glyphLabels returns the labels of the characters of a text set along a
// curve (x maps the coordinates of the curve into the target). With a
// background or border the band is drawn behind the first character.
func glyphLabels(gs []curvedGlyph, b *textBlock, x geom.Xform, band []geom.Vec) []*label {
	t := b.t
	fs := b.fs
	fs.align = "middle"
	glyph := *t
	glyph.Background, glyph.Border = "", nil
	var res []*label
	for _, g := range gs {
		gb := &textBlock{t: &glyph, fs: fs, lines: []string{g.ch}, widths: []float64{g.w},
			w: g.w, h: fs.lh, bw: g.w, bh: fs.lh}
		res = append(res, &label{b: gb, x: x.Compose(geom.Xform{T: g.p, Rot: g.rot, S: 1}), tl: geom.Vec{X: -gb.bw / 2, Y: -gb.bh / 2}})
	}
	if len(res) > 0 && band != nil && (t.Background != "" || t.Border != nil) {
		for _, p := range band {
			res[0].band = append(res[0].band, x.Apply(p))
		}
		res[0].bandText = t
	}
	return res
}

// subPolyline returns the part of a polyline between the fractions f0 and
// f1 of its length, with segments of at most step.
func subPolyline(pts []geom.Vec, f0, f1, step float64) []geom.Vec {
	L := geom.PolylineLength(pts)
	s0, s1 := f0*L, f1*L
	var res []geom.Vec
	add := func(p geom.Vec) {
		if len(res) > 0 {
			q := res[len(res)-1]
			if d := q.Dist(p); d > step {
				k := int(math.Ceil(d / step))
				for j := 1; j < k; j++ {
					res = append(res, q.Lerp(p, float64(j)/float64(k)))
				}
			} else if d < 1e-9 {
				return
			}
		}
		res = append(res, p)
	}
	add(geom.PolylineAt(pts, f0))
	acc := 0.0
	for i := 1; i < len(pts); i++ {
		acc += pts[i].Dist(pts[i-1])
		if acc > s0 && acc < s1 {
			add(pts[i])
		}
	}
	add(geom.PolylineAt(pts, f1))
	return res
}

// followCurve is the curve a text follows, in reading direction.
type followCurve struct {
	pts  []geom.Vec
	side string // above, below or center (relative to the reading direction)
	gap  float64
	// the position of the text as fractions of the curve: the start (left
	// aligned), the end (right aligned) or the center
	at    float64
	align string // start, end or middle
	// the parts at the ends kept free (line end symbols), as fractions
	in0, in1 float64
}

// start returns the start of a text of width w on a curve of length L.
func (fc *followCurve) start(L, w float64) float64 {
	lo, hi := fc.in0*L, L-fc.in1*L
	var s float64
	switch fc.align {
	case "start":
		s = math.Max(lo, fc.at*L)
	case "end":
		s = math.Min(hi, fc.at*L) - w
	default:
		s = fc.at*L - w/2
	}
	// within the free part of the curve if possible
	if hi-lo >= w {
		s = math.Max(lo, math.Min(hi-w, s))
	} else {
		s = (lo+hi)/2 - w/2
	}
	return s
}

// track uses the track of a line.
func (fc *followCurve) track(n *node, lp linePos) {
	pts := slices.Clone(n.track)
	L := geom.PolylineLength(pts)
	in0 := 4 + n.headLength(false, n.pts[0], geom.PolylineDir(n.track, 0))
	in1 := 4 + n.headLength(true, n.pts[len(n.pts)-1], geom.PolylineDir(n.track, 1).Mul(-1))
	at := frac(lp.s, L)
	align := map[string]string{"start": "start", "end": "end"}[lp.end]
	if lp.flipped {
		slices.Reverse(pts)
		at = 1 - at
		in0, in1 = in1, in0
		align = map[string]string{"start": "end", "end": "start"}[align]
	}
	fc.pts, fc.side, fc.at, fc.align = pts, lp.side, at, align
	if L > 0 {
		fc.in0, fc.in1 = in0/L, in1/L
	}
}

// outline uses the outline of a shape between two points: the text is
// centered at the point of the outline beside its position.
func (fc *followCurve) outline(n *node, lp linePos) error {
	L := geom.PolylineLength(n.track)
	p := geom.PolylineAt(n.track, frac(lp.s, L))
	dir := geom.PolylineDir(n.track, frac(lp.s, L))
	a := dir
	if lp.flipped {
		a = a.Mul(-1)
	}
	up := geom.Vec{Y: -1}.Rotate(a.Angle())
	out := up
	if lp.side == "below" {
		out = up.Mul(-1)
	}
	side := "outside"
	if lp.side == "center" {
		side = "center"
	}
	if !fc.around(n, p, out, dir, side) {
		fc.track(n, lp)
	}
	return nil
}

// around uses the outline of a shape: the text is centered at the point
// where the ray from p in the direction out leaves the outline, outside
// of it, inside or centered on it (side). dir hints the reading
// direction. It reports false if the ray misses the outline.
func (fc *followCurve) around(n *node, p, out, dir geom.Vec, side string) bool {
	hit, tan, ok := n.outlineHit(p, out)
	if !ok || n.outline == nil {
		return false
	}
	fr := n.frame()
	var poly []geom.Vec
	for _, v := range n.outline.Flat {
		poly = append(poly, fr.Apply(v))
	}
	if len(poly) > 1 && poly[0].Dist(poly[len(poly)-1]) < 1e-9 {
		poly = poly[:len(poly)-1]
	}
	// the reading direction at the hit point
	if tan.Dot(dir) < 0 {
		tan = tan.Mul(-1)
	}
	if tan.X < -1e-9 || (math.Abs(tan.X) <= 1e-9 && tan.Y > 0) {
		tan = tan.Mul(-1)
	}
	// the corners of the outline are rounded a little, so that texts bend
	// smoothly around them (like at the tip of a diamond)
	cs := make([]geom.Corner, len(poly))
	for i := range cs {
		cs[i] = geom.Corner{In: 8, Out: 8, Round: true}
	}
	poly = geom.Polygon(poly, true, cs).Flat
	if len(poly) > 1 && poly[0].Dist(poly[len(poly)-1]) < 1e-9 {
		poly = poly[:len(poly)-1]
	}
	// the outline starting at the hit point, in reading direction, twice
	// around (the text is centered at the hit point in the middle)
	idx, best := 0, math.Inf(1)
	for i := range poly {
		c := poly[(i+1)%len(poly)]
		if d := pointSegmentDist(hit, poly[i], c); d < best {
			idx, best = i, d
		}
	}
	hit = nearestOnSegment(hit, poly[idx], poly[(idx+1)%len(poly)])
	forward := poly[(idx+1)%len(poly)].Sub(poly[idx]).Dot(tan) >= 0
	loop := []geom.Vec{hit}
	m := len(poly)
	for k := 1; k <= m; k++ {
		var v geom.Vec
		if forward {
			v = poly[(idx+k)%m]
		} else {
			v = poly[((idx-k+1)%m+m)%m]
		}
		loop = append(loop, v)
	}
	loop = append(loop, hit)
	fc.pts = append(slices.Clone(loop), loop[1:]...)
	fc.at, fc.align = 0.5, "middle"
	// above the text in reading direction is outside or inside
	outside := tan.Perp().Dot(out) >= 0
	switch {
	case side == "center":
		fc.side = "center"
	case outside == (side == "outside"):
		fc.side = "above"
	default:
		fc.side = "below"
	}
	return true
}

// shape uses the outline of a shape at the compass position of a label
// (default n), outside of it with the gap, with inside: true inside.
func (fc *followCurve) shape(n *node, t *spec.Text) error {
	pos := strings.ToLower(strings.TrimSpace(t.Position))
	if pos == "" {
		pos = "n"
	}
	d, ok := compass[pos]
	if !ok || d.IsZero() {
		return fmt.Errorf("%s: invalid position %q of a text following the outline (use a compass direction)", n, t.Position)
	}
	if !n.fixedCompass {
		d = d.Rotate(n.rot)
	}
	side := "outside"
	switch {
	case t.Inside != nil && *t.Inside:
		side = "inside"
	case strings.EqualFold(t.Side, "center"):
		side = "center"
	}
	c := n.frame().Apply(n.centroid())
	if !fc.around(n, c, d.Norm(), d.Norm().Perp().Mul(-1), side) {
		return fmt.Errorf("%s: the text cannot follow the outline at %s", n, pos)
	}
	return nil
}

func pointSegmentDist(p, a, c geom.Vec) float64 {
	d := c.Sub(a)
	t := 0.0
	if l := d.Dot(d); l > 0 {
		t = math.Max(0, math.Min(1, p.Sub(a).Dot(d)/l))
	}
	return p.Dist(a.Add(d.Mul(t)))
}

// offsetCurve moves the points of a polyline by o in the direction of the
// left normal (above a text in reading direction).
func offsetCurve(pts []geom.Vec, o float64) []geom.Vec {
	if o == 0 || len(pts) < 2 {
		return pts
	}
	res := make([]geom.Vec, len(pts))
	for i, p := range pts {
		var nv geom.Vec
		if i > 0 {
			nv = nv.Add(pts[i].Sub(pts[i-1]).Norm().Perp())
		}
		if i < len(pts)-1 {
			nv = nv.Add(pts[i+1].Sub(pts[i]).Norm().Perp())
		}
		if l := nv.Len(); l > 1e-9 {
			nv = nv.Mul(1 / l)
		}
		res[i] = p.Add(nv.Mul(o))
	}
	return res
}

// band draws the background of a text set along a curve.
func (r *renderer) band(lb *label) error {
	t := lb.bandText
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
	if err := r.strokePaint(&st, pathBox(lb.band)); err != nil {
		return fmt.Errorf("text border: %w", err)
	}
	d := geom.Polygon(lb.band, true, nil).D()
	fmt.Fprintf(&r.body, `<path d="%s"%s%s/>`+"\n", d, fill, st.attrs())
	return nil
}

// buildCurvedText builds a text set along a path (type curvedtext): the
// path is given by points (route straight or curved), the text by text
// (side default center, position, gap). The outline is the band around
// the text along the path, centered at the origin.
func (n *node) buildCurvedText() error {
	el := n.el
	switch {
	case len(el.Points) < 2:
		return fmt.Errorf("%s: a curvedtext needs at least 2 points (the path)", n)
	case !hasText(el.Text):
		return fmt.Errorf("%s: a curvedtext needs a text", n)
	case el.Size != nil || el.Width != nil || el.Height != nil || el.Radius != nil:
		return fmt.Errorf("%s: the size of a curvedtext follows from its text and path (size, width, height and radius are not possible)", n)
	}
	t := el.Text
	if err := n.checkFollow(t); err != nil {
		return err
	}
	var pts []geom.Vec
	for _, p := range el.Points {
		// user coordinates: y axis points up
		pts = append(pts, geom.Vec{X: p.X, Y: -p.Y})
	}
	curve := pts
	switch el.Route {
	case "", "straight":
	case "curved", "smooth", "spline":
		curve = geom.Spline(pts, false, geom.Vec{}, geom.Vec{}).Flat
	case "arc":
		if len(pts) != 3 {
			return fmt.Errorf("%s: route arc needs 3 points (start, a point on the arc, end)", n)
		}
		curve = arcThrough(pts[0], pts[1], pts[2])
		if curve == nil {
			return fmt.Errorf("%s: route arc: the points are on a line", n)
		}
	default:
		return fmt.Errorf("%s: invalid route %q for a curvedtext (use straight, curved or arc)", n, el.Route)
	}
	b, err := n.scope.l.layoutText(t, false, n.styles)
	if err != nil {
		return fmt.Errorf("%s: %w", n, err)
	}
	// placement as for texts along a line, by default on the path
	at := *t
	yes := true
	at.Along = &yes
	if at.Side == "" {
		at.Side = "center"
	}
	n.pts, n.track = pts, curve
	lp, err := n.linePlacement(&at)
	if err == nil {
		fc := followCurve{gap: spec.LengthOf(t.Gap, 2, b.fs.size)}
		fc.track(n, lp)
		var upper, lower []geom.Vec
		n.curved, upper, lower = setCurved(b, &fc)
		if upper != nil {
			var corners []geom.Corner
			corners, err = n.cornerList([]geom.Vec{upper[0], upper[len(upper)-1], lower[len(lower)-1], lower[0]}, true)
			n.curvedBand = bandOf(upper, lower, corners)
		}
	}
	n.pts, n.track = nil, nil
	if err != nil {
		return err
	}
	if n.curvedBand == nil {
		return fmt.Errorf("%s: the text does not fit on the path", n)
	}
	// centered at the origin
	bb := pathBox(n.curvedBand)
	c := bb.Min.Lerp(bb.Max, 0.5)
	for i := range n.curved {
		n.curved[i].p = n.curved[i].p.Sub(c)
	}
	for i := range n.curvedBand {
		n.curvedBand[i] = n.curvedBand[i].Sub(c)
	}
	n.curvedBlock = b
	n.w, n.h = bb.Width(), bb.Height()
	n.outline = geom.Polygon(n.curvedBand, true, nil)
	return n.finishOutline(false)
}

// baseLength maps the arc length s on an offset curve of base (same
// vertices) to the arc length of the corresponding point on base.
func baseLength(base, off []geom.Vec, s float64) float64 {
	acc, bacc := 0.0, 0.0
	for i := 1; i < len(off) && i < len(base); i++ {
		l := off[i].Dist(off[i-1])
		bl := base[i].Dist(base[i-1])
		if acc+l >= s || i == len(off)-1 {
			t := 0.0
			if l > 0 {
				t = (s - acc) / l
			}
			return bacc + t*bl
		}
		acc += l
		bacc += bl
	}
	return bacc
}

// project returns the arc length of the point of a polyline nearest to p
// within the arc lengths s0 to s1 (cum: the arc lengths of its points) and the distance of p from it in
// the direction of the left normal.
func project(pts []geom.Vec, cum []float64, p geom.Vec, s0, s1 float64) (float64, float64) {
	best, bs, bo := math.Inf(1), 0.0, 0.0
	for i := 1; i < len(pts); i++ {
		if cum[i] < s0 || cum[i-1] > s1 {
			continue
		}
		a, c := pts[i-1], pts[i]
		d := c.Sub(a)
		l := d.Len()
		if l < 1e-12 {
			continue
		}
		u := d.Mul(1 / l)
		t := math.Max(0, math.Min(l, p.Sub(a).Dot(u)))
		q := a.Add(u.Mul(t))
		if dist := p.Dist(q); dist < best {
			best, bs, bo = dist, cum[i-1]+t, p.Sub(q).Dot(u.Perp())
		}
	}
	return bs, bo
}

// arcThrough returns the circular arc from a through b to c as polyline
// (nil if the points are on a line).
func arcThrough(a, b, c geom.Vec) []geom.Vec {
	m, r, a0, sweep, ok := circleThrough(a, b, c)
	if !ok {
		return nil
	}
	return arcPoints(m, r, a0, sweep)
}

// arcPoints samples the arc of the circle m, r from the angle a0 (radians)
// by sweep.
func arcPoints(m geom.Vec, r, a0, sweep float64) []geom.Vec {
	k := max(8, int(math.Ceil(math.Abs(sweep)*r/2)))
	res := make([]geom.Vec, 0, k+1)
	for i := 0; i <= k; i++ {
		t := a0 + sweep*float64(i)/float64(k)
		res = append(res, geom.Vec{X: m.X + r*math.Cos(t), Y: m.Y + r*math.Sin(t)})
	}
	return res
}

// circleThrough returns the circle through three points (center, radius)
// and the arc from a through b to c: the angle of a and the sweep
// (radians), false if the points are on a line.
func circleThrough(a, b, c geom.Vec) (geom.Vec, float64, float64, float64, bool) {
	d := 2 * (a.X*(b.Y-c.Y) + b.X*(c.Y-a.Y) + c.X*(a.Y-b.Y))
	if math.Abs(d) < 1e-9 {
		return geom.Vec{}, 0, 0, 0, false
	}
	sq := func(p geom.Vec) float64 { return p.Dot(p) }
	m := geom.Vec{
		X: (sq(a)*(b.Y-c.Y) + sq(b)*(c.Y-a.Y) + sq(c)*(a.Y-b.Y)) / d,
		Y: (sq(a)*(c.X-b.X) + sq(b)*(a.X-c.X) + sq(c)*(b.X-a.X)) / d,
	}
	r := a.Dist(m)
	ang := func(p geom.Vec) float64 { return math.Atan2(p.Y-m.Y, p.X-m.X) }
	a0, a1, a2 := ang(a), ang(b), ang(c)
	norm := func(x float64) float64 {
		for x < 0 {
			x += 2 * math.Pi
		}
		for x >= 2*math.Pi {
			x -= 2 * math.Pi
		}
		return x
	}
	// the sweep from a to c that passes b
	sweep := norm(a2 - a0)
	if norm(a1-a0) > sweep {
		sweep -= 2 * math.Pi
	}
	return m, r, a0, sweep, true
}

// bandOf returns the band around a text set along a curve: the upper and
// the lower curve, joined at their ends. corners (nil or 4: the start and
// the end of the upper curve, the end and the start of the lower one) cut
// or round the corners of the band.
func bandOf(upper, lower []geom.Vec, corners []geom.Corner) []geom.Vec {
	if upper == nil {
		return nil
	}
	rev := slices.Clone(lower)
	slices.Reverse(rev)
	// the sides: upper, end, lower (backwards), start
	sides := [][]geom.Vec{slices.Clone(upper), {upper[len(upper)-1], lower[len(lower)-1]}, rev, {lower[0], upper[0]}}
	if corners == nil {
		var res []geom.Vec
		for _, sd := range sides {
			res = append(res, sd[:len(sd)-1]...)
		}
		return res
	}
	// corner i joins the end of side (i+3)%4 and the start of side i
	trimmed := make([][]geom.Vec, 4)
	for i, sd := range sides {
		in := corners[i]
		out := corners[(i+1)%4]
		L := geom.PolylineLength(sd)
		s0, s1 := math.Min(in.Out, L/2), math.Max(L-out.In, L/2)
		if L <= 0 {
			trimmed[i] = sd
			continue
		}
		trimmed[i] = subPolyline(sd, s0/L, s1/L, math.Inf(1))
	}
	var res []geom.Vec
	for i := range 4 {
		c := corners[i]
		prev := trimmed[(i+3)%4]
		p, q, v := prev[len(prev)-1], trimmed[i][0], sides[i][0]
		res = append(res, p)
		if c.Round && (c.In > 0 || c.Out > 0) {
			// a quadratic curve with the corner as control point
			for k := 1; k < 8; k++ {
				t := float64(k) / 8
				res = append(res, p.Mul((1-t)*(1-t)).Add(v.Mul(2*(1-t)*t)).Add(q.Mul(t*t)))
			}
		}
		res = append(res, trimmed[i][:len(trimmed[i])-1]...)
	}
	return res
}

func nearestOnSegment(p, a, c geom.Vec) geom.Vec {
	d := c.Sub(a)
	t := 0.0
	if l := d.Dot(d); l > 0 {
		t = math.Max(0, math.Min(1, p.Sub(a).Dot(d)/l))
	}
	return a.Add(d.Mul(t))
}
