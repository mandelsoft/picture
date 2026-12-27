package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// placeAround positions and sizes an element so that it encloses the
// elements or points listed in around, keeping the distance gap. The
// enclosed box is computed in the (rotated) coordinate system of the
// element. Shapes get a new size (keeping their kind, not their aspect
// ratio), component instances are scaled uniformly.
func (s *scope) placeAround(n *node) error {
	el := n.el
	switch {
	case n.kind != shapeKind && n.kind != instKind:
		return fmt.Errorf("%s: around is not possible for a %s", n, n.typ)
	case el.At != nil:
		return fmt.Errorf("%s: at and around exclude each other", n)
	}
	toFrame := geom.Xform{Rot: -n.rot, S: 1}
	var bb geom.Rect
	for _, p := range el.Around {
		if p == nil || len(p.Terms) == 0 {
			return fmt.Errorf("%s: empty around entry", n)
		}
		if len(p.Terms) == 1 && p.Terms[0].Kind == spec.TermRef && p.Terms[0].Sign > 0 {
			cs, cacc, caller, err := s.pointScope(p, n)
			if err != nil {
				return err
			}
			m, acc, anchor, err := cs.target(p.Terms[0], caller)
			if err != nil {
				return err
			}
			if anchor == "" {
				b, err := m.bbox(toFrame.Compose(cacc.Compose(acc)), false)
				if err != nil {
					return err
				}
				bb.Union(b)
				continue
			}
		}
		v, err := s.eval(p, n)
		if err != nil {
			return err
		}
		bb.Add(toFrame.Apply(v))
	}
	if t := el.Caption; t != nil && t.Inside != nil && *t.Inside {
		if err := n.captionRoom(&bb); err != nil {
			return err
		}
	}
	// relative: of the size of the enclosed elements
	gx, gy := el.Gap.Apply(0, bb.Width(), bb.Height())
	W, H := bb.Width()+2*gx, bb.Height()+2*gy
	box := geom.Xform{Rot: n.rot, S: 1}.Apply(bb.Min.Lerp(bb.Max, 0.5))
	mw, mh, err := minSize(n)
	if err != nil {
		return err
	}

	if n.kind == instKind {
		k := 1.0
		if n.w > 0 && n.h > 0 {
			k = math.Max(W/n.w, H/n.h)
			k = math.Max(k, math.Max(mw/n.w, mh/n.h))
		} else if n.w > 0 {
			k = W / n.w
		} else if n.h > 0 {
			k = H / n.h
		}
		if k <= 0 {
			k = 1
		}
		n.scale = k
		n.center = box.Sub(n.lc.Mul(k).Rotate(n.rot))
		return nil
	}

	// build the shape with the size of the box, then scale it until the
	// box fits into the outline (centered at the centroid)
	bw, bh := math.Max(W, 1e-6), math.Max(H, 1e-6)
	if n.typ == "circle" || n.typ == "square" {
		bw = math.Max(bw, bh)
		bh = bw
	}
	if err := n.resize(bw, bh); err != nil {
		return err
	}
	c := n.centroid()
	k := fitScale(n.drawn().Flat, c, W, H)
	if err := n.resize(k*bw, k*bh); err != nil {
		return err
	}
	n.scale = 1
	if n.w < mw || n.h < mh {
		// enlarge to the minimal size, the box stays centered at the centroid
		nw, nh := k*bw+math.Max(0, mw-n.w), k*bh+math.Max(0, mh-n.h)
		if n.typ == "circle" || n.typ == "square" {
			nw = math.Max(nw, nh)
			nh = nw
		}
		if err := n.resize(nw, nh); err != nil {
			return err
		}
		n.center = box.Sub(n.centroid().Rotate(n.rot))
		return nil
	}
	n.center = box.Sub(c.Mul(k).Rotate(n.rot))
	return nil
}

// resize rebuilds a shape with the given size.
func (n *node) resize(w, h float64) error {
	el := n.el
	el.Size, el.Radius = nil, nil
	wl, hl := spec.Absolute(w), spec.Absolute(h)
	el.Width, el.Height = &wl, &hl
	return n.build()
}

// fitScale returns the smallest factor k such that the polygon scaled by k
// (around the origin) contains a box of size w x h centered at k*c.
// Equivalently: the box scaled by 1/k centered at c lies inside the polygon.
func fitScale(poly []geom.Vec, c geom.Vec, w, h float64) float64 {
	const samples = 8
	inside := func(k float64) bool {
		hw, hh := w/(2*k), h/(2*k)
		for i := 0; i <= samples; i++ {
			t := -1 + 2*float64(i)/samples
			for _, p := range []geom.Vec{{X: t * hw, Y: -hh}, {X: t * hw, Y: hh}, {X: -hw, Y: t * hh}, {X: hw, Y: t * hh}} {
				if !geom.Inside(poly, c.Add(p)) {
					return false
				}
			}
		}
		return true
	}
	hi := 1.0
	for !inside(hi) {
		hi *= 2
		if hi > 1e6 {
			return hi
		}
	}
	lo := 0.0
	for i := 0; i < 50; i++ {
		m := (lo + hi) / 2
		if m > 0 && inside(m) {
			hi = m
		} else {
			lo = m
		}
	}
	return hi
}

// minSize returns the minimal outer size of an element placed by around.
func minSize(n *node) (float64, float64, error) {
	el := n.el
	var w, h float64
	if el.MinSize != nil {
		w, h = el.MinSize.W.Value, el.MinSize.H.Value
	}
	if el.MinWidth != nil {
		w = el.MinWidth.Value
	}
	if el.MinHeight != nil {
		h = el.MinHeight.Value
	}
	if w < 0 || h < 0 {
		return 0, 0, fmt.Errorf("%s: the minimal size must not be negative", n)
	}
	return w, h, nil
}

// captionRoom extends the enclosed box of an element by the room of its
// caption inside of it: at the top or bottom for positions with n or s,
// else at the left or right side.
func (n *node) captionRoom(bb *geom.Rect) error {
	t := *n.el.Caption
	if t.Value == "" {
		return nil
	}
	t.Size = captionSize(t.Size)
	b, err := n.scope.l.layoutText(&t, false, n.styles)
	if err != nil {
		return fmt.Errorf("%s: caption: %w", n, err)
	}
	w, h := b.bw, b.bh
	if o := strings.ToLower(strings.TrimSpace(t.Orient)); o == "side" || o == "tangent" {
		// turned at the left and right side
		if d, ok := compass[strings.ToLower(strings.TrimSpace(t.Position))]; ok && d.Y == 0 {
			w = h
		}
	}
	gap := spec.LengthOf(t.Gap, 4, b.fs.size)
	pos := strings.ToLower(strings.TrimSpace(t.Position))
	if pos == "" {
		pos = "s"
	}
	d, ok := compass[pos]
	if !ok {
		return fmt.Errorf("%s: caption: invalid position %q (use a compass direction)", n, t.Position)
	}
	switch {
	case d.Y < 0:
		bb.Min.Y -= h + gap
	case d.Y > 0:
		bb.Max.Y += h + gap
	case d.X < 0:
		bb.Min.X -= w + gap
	case d.X > 0:
		bb.Max.X += w + gap
	}
	return nil
}
