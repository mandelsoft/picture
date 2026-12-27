package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

type hpoly struct {
	pts    []geom.Vec
	closed bool
}

type headMode int

const (
	headSolid    headMode = iota // filled with the head color
	headOutlined                 // outline with optional fill color
	headOpen                     // lines only
)

// head is a line end symbol in scope coordinates.
type head struct {
	polys  []hpoly
	circle bool
	c      geom.Vec
	r      float64
	mode   headMode
	color  *color.Color // nil: line color
	fill   *color.Color // fill of outlined heads, nil: none
	symbol *node        // custom element
	atEnd  bool         // at the end of the line (not the start)
	// for other backends: the type and size of builtin symbols, the tip,
	// and whether the symbol sits with its tip at the end of the line
	// in its direction (native line ends of other formats)
	typ           string
	length, width float64
	tip           geom.Vec
	native        bool
}

// heads returns the effective head specifications for both ends of a line.
func heads(n *node) (*spec.Head, *spec.Head) {
	var start, end *spec.Head
	if n.typ == "arrow" {
		end = &spec.Head{Type: "arrow"}
	}
	a := n.el.Arrow
	if a == nil {
		return start, end
	}
	norm := func(def, h *spec.Head) *spec.Head {
		if h == nil {
			if def == nil {
				return nil
			}
			h = &spec.Head{}
		}
		r := &spec.Head{}
		spec.Merge(r, &spec.Head{Size: a.Size, Width: a.Width})
		spec.Merge(r, h)
		if r.Element == nil && (r.Type == "" || strings.EqualFold(r.Type, "none")) {
			if r.Type == "" && def != nil {
				r.Type = def.Type
			} else if r.Type == "" {
				r.Type = "arrow"
			} else {
				return nil
			}
		}
		return r
	}
	return norm(start, a.Start), norm(end, a.End)
}

// Line end symbols are described in a local coordinate system for a
// horizontal line coming from the left and ending on the right (x axis in
// line direction, y axis pointing down like all internal coordinates, so
// north is on the left side of the line). The hotspot of the symbol is put
// onto the end point of the line, and the symbol is rotated in line
// direction.

// localHead is a built-in symbol in local coordinates.
type localHead struct {
	polys  []hpoly
	circle bool
	c      geom.Vec
	r      float64
	tip    geom.Vec // natural tip (default hotspot of most symbols)
	hot    geom.Vec // default hotspot
	clip   bool     // the line ends at the symbol's border by default
}

func (h *localHead) bbox() geom.Rect {
	var bb geom.Rect
	for _, p := range h.polys {
		for _, q := range p.pts {
			bb.Add(q)
		}
	}
	if h.circle {
		bb.Add(h.c.Sub(geom.Vec{X: h.r, Y: h.r}))
		bb.Add(h.c.Add(geom.Vec{X: h.r, Y: h.r}))
	}
	return bb
}

// builtinHead returns the geometry of a built-in symbol with length L and
// width W.
func builtinHead(typ string, L, W float64) (*localHead, bool) {
	h := &localHead{clip: true}
	v := func(x, y float64) geom.Vec { return geom.Vec{X: x, Y: y} }
	poly := func(closed bool, pts ...geom.Vec) { h.polys = append(h.polys, hpoly{pts: pts, closed: closed}) }
	switch typ {
	case "arrow", "triangle":
		poly(true, v(0, 0), v(-L, -W/2), v(-L, W/2))
	case "stealth":
		poly(true, v(0, 0), v(-L, -W/2), v(-0.65*L, 0), v(-L, W/2))
	case "vee", "open":
		poly(false, v(-L, -W/2), v(0, 0), v(-L, W/2))
		h.clip = false
	case "half", "half-left":
		poly(false, v(0, 0), v(-L, -W/2))
		h.clip = false
	case "half-right":
		poly(false, v(0, 0), v(-L, W/2))
		h.clip = false
	case "diamond":
		// centered on the line end (tip: the front vertex)
		poly(true, v(0, 0), v(-L/2, -W/2), v(-L, 0), v(-L/2, W/2))
		h.hot = v(-L/2, 0)
		return h, true
	case "square":
		// centered on the line end
		poly(true, v(0, -W/2), v(-W, -W/2), v(-W, W/2), v(0, W/2))
		h.hot = v(-W/2, 0)
		return h, true
	case "circle":
		// centered on the line end (tip: the front point)
		h.circle, h.r, h.c = true, W/2, v(-W/2, 0)
		h.hot = h.c
		return h, true
	case "dot":
		h.circle, h.r = true, W/2
	case "bar", "tee":
		poly(false, v(0, -W/2), v(0, W/2))
		h.clip = false
	case "cross":
		c, e := v(-W/2, 0), W/2
		poly(false, c.Add(v(e, e)), c.Sub(v(e, e)))
		poly(false, c.Add(v(e, -e)), c.Sub(v(e, -e)))
		h.hot, h.clip = c, false
		return h, true
	case "fork":
		// crow without the middle prong
		poly(false, v(0, -W/2), v(-L, 0), v(0, W/2))
		h.hot, h.clip = v(-L, 0), false
		return h, true
	case "crow":
		// the hotspot is the point where the prongs meet
		poly(false, v(0, -W/2), v(-L, 0), v(0, W/2))
		poly(false, v(0, 0), v(-L, 0))
		h.hot, h.clip = v(-L, 0), false
		return h, true
	default:
		return nil, false
	}
	h.hot = h.tip
	return h, true
}

// hotspot evaluates a hotspot specification: an anchor of the symbol
// (compass anchors of its bounding box, center, tip) optionally with
// vectors added, in the orientation of a horizontal line. anchor returns
// the local point of an anchor name.
func hotspot(hs string, def geom.Vec, anchor func(spec.Term) (geom.Vec, error)) (geom.Vec, error) {
	if strings.TrimSpace(hs) == "" {
		return def, nil
	}
	p, err := spec.ParsePoint(hs)
	if err != nil {
		return geom.Vec{}, err
	}
	var sum geom.Vec
	for _, t := range p.Terms {
		var v geom.Vec
		switch t.Kind {
		case spec.TermVec:
			v = geom.Vec{X: t.X, Y: -t.Y}
		case spec.TermPolar:
			v = geom.Dir(t.Angle).Mul(t.Length)
		case spec.TermRef:
			a, err := anchor(t)
			if err != nil {
				return geom.Vec{}, err
			}
			v = a
		default:
			return geom.Vec{}, fmt.Errorf("hotspot %q: only anchors and vectors are possible", hs)
		}
		sum = sum.Add(v.Mul(t.Sign))
	}
	return sum, nil
}

// boxAnchor returns a compass anchor of a bounding box.
func boxAnchor(bb geom.Rect, name string) (geom.Vec, bool) {
	d, ok := compass[strings.ToLower(name)]
	if !ok {
		return geom.Vec{}, false
	}
	c := bb.Min.Lerp(bb.Max, 0.5)
	return c.Add(geom.Vec{X: d.X * bb.Width() / 2, Y: d.Y * bb.Height() / 2}), true
}

// placement maps local symbol coordinates into scope coordinates: the
// hotspot is put onto the end point, the x axis points in line direction.
func placement(end, d, hot geom.Vec) func(geom.Vec) geom.Vec {
	down := d.Perp().Mul(-1) // local y axis: right of the line direction
	return func(q geom.Vec) geom.Vec {
		q = q.Sub(hot)
		return end.Add(d.Mul(q.X)).Add(down.Mul(q.Y))
	}
}

// makeHead creates the symbol for a line end at end for a line coming from
// from. It returns the symbol and the new end point of the drawn line.
func (s *scope) makeHead(n *node, h *spec.Head, end, from geom.Vec, sw float64) (*head, geom.Vec, error) {
	d := end.Sub(from).Norm()
	if d.IsZero() {
		d = geom.Vec{X: 1}
	}
	if h.Element != nil {
		return s.symbolHead(n, h, end, from, d)
	}
	up := d // orientation of the symbol
	if h.Upright != nil && *h.Upright {
		up = geom.Vec{X: 1}.Rotate(-s.drawXform().Rot)
	}

	res := &head{}
	if h.Color != "" {
		c, err := color.Parse(h.Color)
		if err != nil {
			return nil, end, fmt.Errorf("%s: line end: %w", n, err)
		}
		res.color = &c
	}
	switch strings.ToLower(h.Fill) {
	case "":
	case "none", "hollow", "transparent", "false":
		res.mode = headOutlined
	default:
		c, err := color.Parse(h.Fill)
		if err != nil {
			return nil, end, fmt.Errorf("%s: line end fill: %w", n, err)
		}
		res.mode = headOutlined
		if !c.None {
			res.fill = &c
		}
	}
	L := headLength(h, sw)
	W := spec.LengthOf(h.Width, 0.7*L, 0.7*L)
	res.typ, res.length, res.width = strings.ToLower(h.Type), L, W
	if strings.EqualFold(h.Type, "notch") {
		return nil, end, fmt.Errorf("%s: the line end notch is only possible for block arrows (block)", n)
	}
	lh, ok := builtinHead(strings.ToLower(h.Type), L, W)
	if !ok {
		return nil, end, fmt.Errorf("%s: unknown line end %q (use %s or an element)", n, h.Type, strings.Join(spec.HeadTypes, ", "))
	}
	open := len(lh.polys) > 0 && !lh.circle
	for _, p := range lh.polys {
		open = open && !p.closed
	}
	if open {
		res.mode = headOpen
	}
	bb := lh.bbox()
	hot, err := hotspot(h.Hotspot, lh.hot, func(t spec.Term) (geom.Vec, error) {
		if len(t.Path) > 0 || t.Anchor != "" {
			return geom.Vec{}, fmt.Errorf("invalid anchor %q of line end %s", t.Ref, h.Type)
		}
		name := t.Ref
		switch strings.ToLower(name) {
		case "tip":
			return lh.tip, nil
		case "hotspot":
			return lh.hot, nil
		}
		if p, ok := boxAnchor(bb, name); ok {
			return p, nil
		}
		return geom.Vec{}, fmt.Errorf("unknown anchor %q of line end %s (use tip, hotspot or a compass anchor)", name, h.Type)
	})
	if err != nil {
		return nil, end, fmt.Errorf("%s: line end: %w", n, err)
	}
	place := placement(end, up, hot)
	res.tip = place(lh.tip)
	res.native = h.Hotspot == "" && up == d && res.tip.Dist(end) < 1e-6
	for _, p := range lh.polys {
		q := hpoly{closed: p.closed}
		for _, v := range p.pts {
			q.pts = append(q.pts, place(v))
		}
		res.polys = append(res.polys, q)
	}
	if lh.circle {
		res.circle, res.c, res.r = true, place(lh.c), lh.r
	}
	clip := lh.clip
	if h.Clip != nil {
		clip = *h.Clip
	}
	if !clip {
		return res, end, nil
	}
	p, ok := res.clip(from, end)
	if !ok {
		return res, end, nil
	}
	if res.mode == headSolid {
		// solid symbols: the line ends a little inside to avoid seams
		p = p.Add(d.Mul(math.Min(sw/2, p.Sub(end).Len())))
	}
	return res, p, nil
}

// clip returns the first point where the segment from from to end meets
// the symbol.
func (h *head) clip(from, end geom.Vec) (geom.Vec, bool) {
	best, found := 2.0, false
	try := func(t float64) {
		if t >= 0 && t <= 1 && t < best {
			best, found = t, true
		}
	}
	seg := end.Sub(from)
	for _, p := range h.polys {
		pts := p.pts
		if p.closed {
			pts = append(append([]geom.Vec(nil), pts...), pts[0])
		}
		for i := 0; i+1 < len(pts); i++ {
			if t, ok := segmentHit(from, seg, pts[i], pts[i+1]); ok {
				try(t)
			}
		}
	}
	if h.circle {
		// |from + t*seg - c| = r
		f := from.Sub(h.c)
		a, b, c := seg.Dot(seg), 2*f.Dot(seg), f.Dot(f)-h.r*h.r
		if disc := b*b - 4*a*c; a > 0 && disc >= 0 {
			sq := math.Sqrt(disc)
			try((-b - sq) / (2 * a))
			try((-b + sq) / (2 * a))
		}
	}
	if !found {
		return end, false
	}
	return from.Add(seg.Mul(best)), true
}

// segmentHit intersects the segment from p with direction r with the
// segment a-b. It returns the parameter on the first segment.
func segmentHit(p, r, a, b geom.Vec) (float64, bool) {
	s := b.Sub(a)
	den := r.X*s.Y - r.Y*s.X
	if math.Abs(den) < 1e-12 {
		return 0, false
	}
	q := a.Sub(p)
	t := (q.X*s.Y - q.Y*s.X) / den
	u := (q.X*r.Y - q.Y*r.X) / den
	if u < -1e-9 || u > 1+1e-9 {
		return 0, false
	}
	return t, true
}

// symbolHead uses an element (or component instance) as line end symbol.
// The element is described for a horizontal line ending on the right: it
// is rotated in line direction, and its hotspot (default: its center) is
// put onto the line end.
func (s *scope) symbolHead(n *node, h *spec.Head, end, from, d geom.Vec) (*head, geom.Vec, error) {
	el, st, err := s.l.doc.Expand(h.Element, n.styles)
	if err != nil {
		return nil, end, fmt.Errorf("%s: line end: %w", n, err)
	}
	if el.At != nil {
		return nil, end, fmt.Errorf("%s: line end symbols are positioned by the line, at is not possible", n)
	}
	sym := &node{idx: n.idx, scope: s, el: el, state: resolving, styles: st}
	if err := sym.build(); err != nil {
		return nil, end, err
	}
	if sym.kind == lineKind || sym.kind == pointKind {
		return nil, end, fmt.Errorf("%s: a %s cannot be used as line end symbol", n, sym.typ)
	}
	sym.name = ""
	// the hotspot is given in the symbol's own orientation (before the
	// rotation of the element), for a horizontal line
	hs := h.Hotspot
	if hs == "" {
		hs = h.Anchor
	}
	// default: the centroid (the visual center)
	def, err := sym.localAnchor("centroid")
	if err != nil {
		return nil, end, err
	}
	hot, err := hotspot(hs, def, func(t spec.Term) (geom.Vec, error) {
		if len(t.Path) == 0 && t.Anchor == "" {
			return sym.localAnchor(t.Ref)
		}
		if sym.kind != instKind {
			return geom.Vec{}, fmt.Errorf("%s has no nested elements", sym)
		}
		m, acc, anchor, err := sym.inner.target(t, nil)
		if err != nil {
			return geom.Vec{}, err
		}
		p, err := m.anchor(anchor)
		if err != nil {
			return geom.Vec{}, err
		}
		return acc.Apply(p), nil
	})
	if err != nil {
		return nil, end, fmt.Errorf("%s: line end: %w", n, err)
	}
	sym.rot = d.Angle() + spec.AngleOf(h.Rotate, 0) + spec.AngleOf(el.Rotate, 0)
	if sym.upright || (h.Upright != nil && *h.Upright) {
		// symbols are placed by the line: the orientation is set here
		sym.rot = spec.AngleOf(h.Rotate, 0) + spec.AngleOf(el.Rotate, 0) - s.drawXform().Rot
		sym.upright = false
	}
	sym.center = end.Sub(hot.Mul(sym.scale).Rotate(sym.rot))
	sym.state = resolved
	if h.Clip != nil && !*h.Clip {
		return &head{symbol: sym}, end, nil
	}
	// the line ends where it meets the outline of the symbol
	fr := sym.frame()
	var outline []geom.Vec
	if sym.outline != nil {
		for _, p := range sym.outline.Flat {
			outline = append(outline, fr.Apply(p))
		}
	}
	probe := &head{polys: []hpoly{{pts: outline, closed: true}}}
	if len(outline) == 0 {
		return &head{symbol: sym}, end, nil
	}
	p, _ := probe.clip(from, end)
	return &head{symbol: sym}, p, nil
}

// headLength returns the length of a builtin line end symbol (relative:
// of the default 6 + 3 times the stroke width).
func headLength(h *spec.Head, sw float64) float64 {
	def := 6 + 3*sw
	return spec.LengthOf(h.Size, def, def)
}

// chordEnd replaces the points of a polyline closer to its end (or start)
// than l along the line by the point at the distance l, so that the head
// at this end follows the chord over its length. Polylines with a last
// segment of at least l are kept.
func chordEnd(pts []geom.Vec, l float64, atEnd bool) []geom.Vec {
	n := len(pts)
	if n < 3 || l <= 0 {
		return pts
	}
	p := append([]geom.Vec(nil), pts...)
	if !atEnd {
		for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
			p[i], p[j] = p[j], p[i]
		}
	}
	tip := p[n-1]
	if p[n-2].Dist(tip) >= l {
		return pts
	}
	k := n - 2
	for k > 0 && p[k].Dist(tip) < l {
		k--
	}
	if p[k].Dist(tip) < l {
		return pts
	}
	// the point at the distance l from the tip on the segment k, k+1
	a, b := p[k], p[k+1]
	lo, hi := 0.0, 1.0
	for it := 0; it < 40; it++ {
		m := (lo + hi) / 2
		if a.Lerp(b, m).Dist(tip) >= l {
			lo = m
		} else {
			hi = m
		}
	}
	res := append(append(p[:k+1:k+1], a.Lerp(b, lo)), tip)
	if !atEnd {
		for i, j := 0, len(res)-1; i < j; i, j = i+1, j-1 {
			res[i], res[j] = res[j], res[i]
		}
	}
	return res
}
