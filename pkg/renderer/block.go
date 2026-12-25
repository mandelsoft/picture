package renderer

import (
	"fmt"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// blockArrow draws a line as a block arrow: a closed outline of the given
// width around the track of the line with wide heads at its ends.
func (n *node) blockArrow(start, end *spec.Head) error {
	w := *n.el.Block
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
			return cap{kind: "notch", length: f(h.Size, w/2)}, nil
		default:
			hw := f(h.Width, 2*w)
			if hw < w {
				hw = w
			}
			return cap{kind: "head", width: hw, length: f(h.Size, 0.8*hw)}, nil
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
	body := track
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
		// the head in the direction of the end of the line
		// the head in the direction of the end of the line, its base
		// connected to the end of the body
		tip := track[len(track)-1]
		b := body[nb-1]
		dir := chord(b, tip, endDirection(track, true))
		nv := geom.Vec{X: -dir.Y, Y: dir.X}
		out = append(out, b.Add(nv.Mul(ce.width/2)), tip, b.Sub(nv.Mul(ce.width/2)))
	case "notch":
		d := body[nb-1].Sub(body[nb-2]).Norm()
		out = append(out, body[nb-1].Sub(d.Mul(ce.length)))
	}
	out = append(out, reversed(right)...)
	// the start
	switch cs.kind {
	case "head":
		tip := track[0]
		b := body[0]
		dir := chord(b, tip, endDirection(track, false))
		nv := geom.Vec{X: dir.Y, Y: -dir.X}
		out = append(out, b.Sub(nv.Mul(cs.width/2)), tip, b.Add(nv.Mul(cs.width/2)))
	case "notch":
		d := body[1].Sub(body[0]).Norm()
		out = append(out, body[0].Add(d.Mul(cs.length)))
	}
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
