package renderer

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// blockArrow draws a line as a block arrow: a closed outline of the given
// width around the track of the line with wide heads at its ends.
func (n *node) blockArrow(start, end *spec.Head) error {
	w := n.el.Block.Value
	if w <= 0 {
		return n.withField("block", func() error {
			return fmt.Errorf("%s: block: a positive width expected", n)
		})
	}
	type cap struct {
		kind          string // head, notch or flat
		length, width float64
	}
	capOf := func(h *spec.Head, what string) (cap, error) {
		if h == nil {
			return cap{kind: "flat"}, nil
		}
		if h.Element != nil {
			return cap{}, fmt.Errorf("%s: block: %s: elements are not possible as heads of block arrows", n, what)
		}
		switch t := strings.ToLower(strings.TrimSpace(h.Type)); t {
		case "", "none":
			return cap{kind: "flat"}, nil
		case "notch", "notched":
			return cap{kind: "notch", length: spec.LengthOf(h.Size, w/2, w/2)}, nil
		default:
			hw := spec.LengthOf(h.Width, 2*w, 2*w)
			if hw < w {
				hw = w
			}
			return cap{kind: "head", width: hw, length: spec.LengthOf(h.Size, 0.8*hw, 0.8*hw)}, nil
		}
	}
	cs, err := capOf(start, "start")
	if err != nil {
		return err
	}
	ce, err := capOf(end, "end")
	if err != nil {
		return err
	}
	track := n.track
	if len(n.el.Corners) > 0 && len(track) > 2 {
		// rounded or cut corners of the route
		corners, err := n.cornerList(track, false)
		if err != nil {
			return err
		}
		track = geom.Polygon(track, false, corners).Flat
	}
	L := geom.PolylineLength(track)
	if L < 1e-9 || len(track) < 2 {
		return fmt.Errorf("%s: block: the line has no length", n)
	}
	// heads take at most 45% of the length each
	for _, c := range []*cap{&cs, &ce} {
		if c.kind == "head" && c.length > 0.45*L {
			c.length = 0.45 * L
		}
		if c.kind == "notch" && c.length > 0.45*L {
			c.length = 0.45 * L
		}
	}
	// build returns the outline of the block arrow with its ends moved back
	// along the track by ds and de; a flat end at an element in clip mode
	// follows the outline of the element (grown by the gap)
	build := func(ds, de float64) []geom.Vec {
		tr := track
		if de > 0 {
			tr = trimPolyline(tr, de, true)
		}
		if ds > 0 {
			tr = trimPolyline(tr, ds, false)
		}
		body := tr
		if ce.kind == "head" {
			body = trimPolyline(body, ce.length, true)
		}
		if cs.kind == "head" {
			body = trimPolyline(body, cs.length, false)
		}
		left := offsetPolyline(append([]geom.Vec(nil), body...), false, w/2)
		right := offsetPolyline(append([]geom.Vec(nil), body...), false, -w/2)
		var out []geom.Vec
		out = append(out, left...)
		// the end
		nb := len(body)
		switch ce.kind {
		case "head":
			// the head in the direction of the end of the line, its base
			// connected to the end of the body
			tip := tr[len(tr)-1]
			b := body[nb-1]
			dir := chord(b, tip, endDirection(tr, true))
			nv := geom.Vec{X: -dir.Y, Y: dir.X}
			out = append(out, b.Add(nv.Mul(ce.width/2)), tip, b.Sub(nv.Mul(ce.width/2)))
		case "notch":
			d := body[nb-1].Sub(body[nb-2]).Norm()
			out = append(out, body[nb-1].Sub(d.Mul(ce.length)))
		case "flat":
			if g := n.blockEnds[1]; g != nil {
				// the conformed end replaces the corners of the body
				out = append(out[:len(out)-1], g.conform(left[len(left)-1], right[len(right)-1], endDirection(tr, true), w)...)
				right = right[:len(right)-1]
			}
		}
		out = append(out, reversed(right)...)
		// the start
		switch cs.kind {
		case "head":
			tip := tr[0]
			b := body[0]
			dir := chord(b, tip, endDirection(tr, false))
			nv := geom.Vec{X: dir.Y, Y: -dir.X}
			out = append(out, b.Sub(nv.Mul(cs.width/2)), tip, b.Add(nv.Mul(cs.width/2)))
		case "notch":
			d := body[1].Sub(body[0]).Norm()
			out = append(out, body[0].Add(d.Mul(cs.length)))
		case "flat":
			if g := n.blockEnds[0]; g != nil {
				// the conformed start replaces the corners of the body
				out = append(out[:len(out)-1], g.conform(right[0], left[0], endDirection(tr, false), w)...)
				out = out[1:]
			}
		}
		return out
	}
	// heads at elements in clip mode move back until they only touch the
	// outline (grown by the gap)
	ds, de := 0.0, 0.0
	if g := n.blockEnds[0]; g != nil && cs.kind == "head" {
		ds = clearEnd(func(d float64) []geom.Vec { return build(d, 0) }, g.grown, 0.4*L)
	}
	if g := n.blockEnds[1]; g != nil && ce.kind == "head" {
		de = clearEnd(func(d float64) []geom.Vec { return build(ds, d) }, g.grown, 0.4*L)
	}
	out := build(ds, de)
	n.heads = nil
	n.path = geom.Polygon(out, true, nil)
	return nil
}

// endDirection returns the direction of a polyline at its end (atEnd) or
// at its start, pointing out of the line.
func endDirection(pts []geom.Vec, atEnd bool) geom.Vec {
	if !atEnd {
		pts = reversed(pts)
	}
	n := len(pts)
	for i := n - 2; i >= 0; i-- {
		if d := pts[n-1].Sub(pts[i]); d.Len() > 1e-9 {
			return d.Norm()
		}
	}
	return geom.Vec{X: 1}
}

// chord returns the direction from a to b, def if they coincide.
func chord(a, b, def geom.Vec) geom.Vec {
	if d := b.Sub(a); d.Len() > 1e-9 {
		return d.Norm()
	}
	return def
}

// taper replaces the path of a tapered line (taper, block) by its outline:
// thin at the ends, as wide as block in the middle. The heads are the usual
// line ends.
func (n *node) taper() error {
	if n.el.Taper == nil || !*n.el.Taper || n.el.Block == nil {
		return nil
	}
	flat := n.path.Flat
	if len(flat) < 2 || geom.PolylineLength(flat) < 1e-9 {
		return fmt.Errorf("%s: block: the line has no length", n)
	}
	_, left, right := taperSides(flat, n.el.Block.Value)
	n.path = geom.Polygon(append(left, reversed(right)...), true, nil)
	return nil
}

// taperSides returns the sides of a tapered block of width w along a
// polyline: thin at its ends, w in the middle (a sine profile over the
// length). The polyline is resampled for a smooth outline.
func taperSides(pts []geom.Vec, w float64) (body, left, right []geom.Vec) {
	L := geom.PolylineLength(pts)
	step := math.Max(L/48, 0.5)
	body = []geom.Vec{pts[0]}
	for i := 1; i < len(pts); i++ {
		p, q := pts[i-1], pts[i]
		k := int(math.Ceil(p.Dist(q) / step))
		for j := 1; j <= k; j++ {
			body = append(body, p.Lerp(q, float64(j)/float64(k)))
		}
	}
	off := offsetPolyline(append([]geom.Vec(nil), body...), false, w/2)
	pos := 0.0
	for i, p := range body {
		if i > 0 {
			pos += p.Dist(body[i-1])
		}
		k := 0.08 + 0.92*math.Sin(math.Pi*pos/L)
		nv := off[i].Sub(p).Mul(k)
		left = append(left, p.Add(nv))
		right = append(right, p.Sub(nv))
	}
	// the inner sides of sharp corners (flash) cross themselves
	return body, removeLoops(left), removeLoops(right)
}

// removeLoops removes the loops of a polyline crossing itself: the points
// between two crossing segments are replaced by the crossing.
func removeLoops(pts []geom.Vec) []geom.Vec {
	res := append([]geom.Vec(nil), pts...)
	for i := 0; i+1 < len(res); i++ {
		for j := len(res) - 2; j > i+1; j-- {
			if x, ok := segmentCrossing(res[i], res[i+1], res[j], res[j+1]); ok {
				res = append(append(res[:i+1:i+1], x), res[j+1:]...)
				break
			}
		}
	}
	return res
}

// segmentCrossing returns the crossing of the segments ab and cd.
func segmentCrossing(a, b, c, d geom.Vec) (geom.Vec, bool) {
	r, q := b.Sub(a), d.Sub(c)
	den := cross(r, q)
	if math.Abs(den) < 1e-12 {
		return geom.Vec{}, false
	}
	t := cross(c.Sub(a), q) / den
	u := cross(c.Sub(a), r) / den
	if t < 0 || t > 1 || u < 0 || u > 1 {
		return geom.Vec{}, false
	}
	return a.Add(r.Mul(t)), true
}

// blockEnd is the element an end of a block arrow is clipped at.
type blockEnd struct {
	outline []geom.Vec // the outline of the element
	grown   []geom.Vec // the outline grown by the gap
	gap     float64
}

func newBlockEnd(outline []geom.Vec, gap float64) *blockEnd {
	if len(outline) < 3 {
		return nil
	}
	return &blockEnd{outline: outline, grown: grown(outline, gap), gap: gap}
}

// conform returns the points of a flat end of a block arrow from a to b
// (the corners of the end) following the outline (grown by the gap): din
// is the direction of the line into the element, ext the maximal extension
// of the end beyond the line from a to b. Where the outline is not hit the
// end stays at the line from a to b. At corners of the element the end
// takes their form (grown by the gap: at its distance).
func (e *blockEnd) conform(a, b, din geom.Vec, ext float64) []geom.Vec {
	outline := e.grown
	const k = 32
	back := ext
	// the parameters across the end: equidistant and at the corners of the
	// outline (exact corners of the end)
	ab := b.Sub(a)
	l2 := ab.Dot(ab)
	us := make([]float64, 0, k+1+len(outline))
	for i := 0; i <= k; i++ {
		us = append(us, float64(i)/k)
	}
	if l2 > 1e-12 {
		for _, v := range outline {
			if u := v.Sub(a).Dot(ab) / l2; u > 0 && u < 1 {
				us = append(us, u)
			}
		}
	}
	sort.Float64s(us)
	var res []geom.Vec
	for _, u := range us {
		base := a.Add(ab.Mul(u))
		o := base.Sub(din.Mul(back))
		if geom.Inside(outline, o) {
			res = append(res, o)
			continue
		}
		if t, ok := firstHit(o, din, outline); ok && t <= back+ext {
			res = append(res, o.Add(din.Mul(t)))
		} else {
			res = append(res, base)
		}
	}
	return res
}

// firstHit returns the smallest t >= 0 of the ray o + t*d hitting a closed
// outline.
func firstHit(o, d geom.Vec, pts []geom.Vec) (float64, bool) {
	best, ok := math.Inf(1), false
	for i := range pts {
		a, c := pts[i], pts[(i+1)%len(pts)]
		e := c.Sub(a)
		den := d.X*e.Y - d.Y*e.X
		if math.Abs(den) < 1e-12 {
			continue
		}
		w := a.Sub(o)
		t := (w.X*e.Y - w.Y*e.X) / den
		u := (w.X*d.Y - w.Y*d.X) / den
		if t >= 0 && u >= 0 && u <= 1 && t < best {
			best, ok = t, true
		}
	}
	return best, ok
}

// clearEnd returns the distance an end of a block arrow moves back along
// its track until its outline only touches the outline of the element
// (bisection, at most max).
func clearEnd(build func(d float64) []geom.Vec, outline []geom.Vec, max float64) float64 {
	if !polygonsOverlap(build(0), outline) {
		return 0
	}
	if polygonsOverlap(build(max), outline) {
		return max
	}
	lo, hi := 0.0, max
	for range 30 {
		mid := (lo + hi) / 2
		if polygonsOverlap(build(mid), outline) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return hi
}
