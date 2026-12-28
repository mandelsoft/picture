package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// clipPart is a clip path of an element: a closed path and the transform
// mapping it into scope coordinates (for drawing).
type clipPart struct {
	path *geom.Path
	x    geom.Xform
	// invert: the path contains the outside (even-odd); with a mask the
	// region is dimmed instead of the outside
	invert bool
	// mask: the cut off part is drawn with the opacity (path is the plain
	// region)
	mask    bool
	opacity float64
	// blur is the standard deviation of a soft edge, 0: none
	blur float64
	// border is the region to outline (crop: {border: ...}), nil: none
	border *geom.Path
	// erode shrinks the soft mask before blurring (the soft edge fades
	// out at the region instead of across it)
	erode float64
	// smear is the standard deviation of the blur of the region (crop:
	// {blur: ...}, with invert of the rest), 0: none; the part is drawn
	// blurred with the opacity instead of being cut off
	smear float64
}

// cropGeom is the clipping of a cropped shape or instance: the clip paths
// (local coordinates) and the size of the uncropped element.
type cropGeom struct {
	paths   []*geom.Path
	w, h    float64
	invert  bool
	mask    bool
	opacity float64
	blur    float64
	region  *geom.Path // the region of the crop (for its border)
	erode   float64
	smear   float64 // the blur of the region (crop: {blur: ...})
}

// applyCrop clips a shape or an instance (crop, the sector of a group or
// an instance): the clip paths, and the visible part as outline (anchors,
// clipping of lines, size and labels refer to it, the drawing keeps the
// uncropped outline).
func (n *node) applyCrop() error {
	el := n.el
	groupSector := el.Sector != nil && n.kind == instKind
	if el.Crop == nil && !groupSector {
		return nil
	}
	switch n.kind {
	case pointKind:
		return fmt.Errorf("%s: a point cannot be cropped", n)
	case lineKind:
		return nil // clipped when drawn
	}
	box := geom.Rect{Min: n.lc.Sub(geom.Vec{X: n.w / 2, Y: n.h / 2}), Max: n.lc.Add(geom.Vec{X: n.w / 2, Y: n.h / 2}), Valid: true}
	cg := &cropGeom{w: n.w, h: n.h}
	var vis *geom.Path
	if c := el.Crop; c != nil {
		p, err := n.cropPath(c, box)
		if err != nil {
			return fmt.Errorf("%s: crop: %w", n, err)
		}
		if cg.blur, err = cropBlur(c, box); err != nil {
			return fmt.Errorf("%s: crop: %w", n, err)
		}
		if strings.EqualFold(c.Shape, "outline") {
			// nothing is drawn outside the outline: the soft edge lies inside
			cg.erode = cg.blur
		}
		cg.region = p
		inv := c.Invert != nil && *c.Invert
		switch {
		case c.Transparency != nil || c.Blur != nil:
			// the region (with invert the rest) is transparent or
			// blurred: the anchors stay
			cg.paths = append(cg.paths, p)
			cg.mask, cg.opacity, cg.invert = true, 1-transparency(c), !inv
			if c.Blur != nil {
				v := spec.LengthOf(c.Blur, 0, math.Min(box.Width(), box.Height()))
				if v <= 0 {
					return fmt.Errorf("%s: crop: blur must be positive", n)
				}
				cg.smear, cg.invert = v/2, inv
			}
		case inv:
			// everything except the region: the anchors stay
			cg.paths = append(cg.paths, inverted(p, box))
			cg.invert = true
		default:
			cg.paths = append(cg.paths, p)
			vis = p
			box = pathBox(p.Flat)
		}
	}
	if groupSector {
		// the sector of the (cropped) box
		p, err := n.groupSector(box)
		if err != nil {
			return err
		}
		if p != nil {
			cg.paths = append(cg.paths, p)
			vis = p
		}
	}
	n.crop = cg
	if c := el.Crop; vis == nil || c != nil && (c.AdjustAnchors != nil && !*c.AdjustAnchors || cg.invert || cg.mask) {
		return nil
	}
	if n.shape == nil {
		n.shape = n.outline
	}
	n.outline = vis
	bb := pathBox(vis.Flat)
	n.w, n.h = bb.Width(), bb.Height()
	n.lc = bb.Min.Lerp(bb.Max, 0.5)
	return nil
}

// clips returns the clip paths of an element (crop, the sector of a group
// or an instance) with their transforms into scope coordinates, nil
// without.
func (n *node) clips() ([]clipPart, error) {
	if n.crop != nil {
		res := make([]clipPart, len(n.crop.paths))
		for i, p := range n.crop.paths {
			first := i == 0 && n.el.Crop != nil
			res[i] = clipPart{path: p, x: n.drawFrame(), invert: first && n.crop.invert, mask: first && n.crop.mask, opacity: n.crop.opacity}
			if first {
				res[i].blur, res[i].erode, res[i].smear = n.crop.blur, n.crop.erode, n.crop.smear
				if n.el.Crop.Border != nil {
					res[i].border = n.crop.region
				}
			}
		}
		return res, nil
	}
	if n.kind != lineKind || n.el.Crop == nil {
		return nil, nil
	}
	// lines: the box of the drawn line (scope coordinates)
	box := pathBox(n.path.Flat)
	for _, h := range n.heads {
		for _, pl := range h.polys {
			box.Union(pathBox(pl.pts))
		}
	}
	p, err := n.cropPath(n.el.Crop, box)
	if err != nil {
		return nil, fmt.Errorf("%s: crop: %w", n, err)
	}
	c := n.el.Crop
	blur, err := cropBlur(c, box)
	if err != nil {
		return nil, fmt.Errorf("%s: crop: %w", n, err)
	}
	inv := c.Invert != nil && *c.Invert
	var border *geom.Path
	if c.Border != nil {
		border = p
	}
	if c.Blur != nil {
		v := spec.LengthOf(c.Blur, 0, math.Min(box.Width(), box.Height()))
		if v <= 0 {
			return nil, fmt.Errorf("%s: crop: blur must be positive", n)
		}
		op := 1.0
		if c.Transparency != nil {
			op = 1 - *c.Transparency
		}
		return []clipPart{{path: p, x: geom.Identity(), invert: inv, mask: true, opacity: op, blur: blur, border: border, smear: v / 2}}, nil
	}
	if c.Transparency != nil {
		return []clipPart{{path: p, x: geom.Identity(), invert: !inv, mask: true, opacity: 1 - *c.Transparency, blur: blur, border: border}}, nil
	}
	if inv {
		return []clipPart{{path: inverted(p, box), x: geom.Identity(), invert: true, blur: blur, border: border}}, nil
	}
	return []clipPart{{path: p, x: geom.Identity(), blur: blur, border: border}}, nil
}

// cropBlur returns the standard deviation of the soft edge of a crop.
// transparency returns the transparency of a crop that keeps the region
// (transparent or blurred): 0 for blurred regions without transparency.
func transparency(c *spec.Crop) float64 {
	switch {
	case c.Transparency != nil:
		return *c.Transparency
	case c.Blur != nil:
		return 0
	}
	return 1
}

func cropBlur(c *spec.Crop, box geom.Rect) (float64, error) {
	if c.Fade == nil {
		return 0, nil
	}
	v := spec.LengthOf(c.Fade, 0, math.Min(box.Width(), box.Height()))
	if v < 0 {
		return 0, fmt.Errorf("fade must not be negative")
	}
	return v / 3, nil
}

// inverted returns a path of everything except the region p (even-odd):
// the box, enlarged for strokes, labels and effects, and p.
func inverted(p *geom.Path, box geom.Rect) *geom.Path {
	d := math.Max(box.Width(), box.Height()) + 100
	b := box.Expand(d)
	outer := geom.Polygon([]geom.Vec{b.Min, {X: b.Max.X, Y: b.Min.Y}, b.Max, {X: b.Min.X, Y: b.Max.Y}}, true, nil)
	return geom.Join(outer, p)
}

// cropPath returns the clip path of a crop specification for the box of
// an element (in its coordinates).
func (n *node) cropPath(c *spec.Crop, box geom.Rect) (*geom.Path, error) {
	if t := c.Transparency; t != nil && (*t < 0 || *t > 1) {
		return nil, fmt.Errorf("transparency must be in [0,1] (100%%: the cut off part is removed)")
	}
	m := box.Min.Lerp(box.Max, 0.5)
	if len(c.Points) > 0 {
		if c.Inset != nil || c.N != nil || c.E != nil || c.S != nil || c.W != nil || c.Shape != "" || c.Corners != nil {
			return nil, fmt.Errorf("points cannot be combined with insets, shape and corners")
		}
		if len(c.Points) < 3 {
			return nil, fmt.Errorf("at least three points required")
		}
		// vectors relative to the center of the box
		pts := make([]geom.Vec, len(c.Points))
		for i, p := range c.Points {
			for _, t := range p.Terms {
				if t.Ref != "" || p.Relative || len(p.List) > 0 {
					return nil, fmt.Errorf("the points are vectors relative to the center of the element, like (-20;10) or 30@45: found %q", p.Src)
				}
			}
			v, err := n.scope.eval(p, nil)
			if err != nil {
				return nil, err
			}
			pts[i] = m.Add(geom.Vec{X: v.X, Y: v.Y})
		}
		switch strings.ToLower(c.Route) {
		case "", "straight":
			return geom.Polygon(pts, true, nil), nil
		case "curved", "smooth":
			return geom.Spline(pts, true, geom.Vec{}, geom.Vec{}), nil
		default:
			return nil, fmt.Errorf("invalid route %q (use straight or curved)", c.Route)
		}
	}
	if c.Route != "" {
		return nil, fmt.Errorf("route requires points")
	}
	if strings.EqualFold(c.Shape, "outline") {
		// the outline of the element itself (a soft edge along it with fade)
		if c.Inset != nil || c.N != nil || c.E != nil || c.S != nil || c.W != nil || c.Corners != nil {
			return nil, fmt.Errorf("shape outline cannot have insets or corners")
		}
		if n.kind == lineKind || n.outline == nil || !n.outline.Closed {
			return nil, fmt.Errorf("shape outline requires an element with a closed outline")
		}
		return n.outline, nil
	}
	w, h := box.Width(), box.Height()
	side := func(l *spec.Length, base float64) float64 {
		if l == nil {
			l = c.Inset
		}
		return spec.LengthOf(l, 0, base)
	}
	r := geom.Rect{
		Min: geom.Vec{X: box.Min.X + side(c.W, w), Y: box.Min.Y + side(c.N, h)},
		Max: geom.Vec{X: box.Max.X - side(c.E, w), Y: box.Max.Y - side(c.S, h)},
	}
	if r.Width() <= 0 || r.Height() <= 0 {
		return nil, fmt.Errorf("the insets leave nothing of the element")
	}
	m = r.Min.Add(r.Max).Mul(0.5)
	switch strings.ToLower(c.Shape) {
	case "", "rect", "box":
		pts := []geom.Vec{r.Min, {X: r.Max.X, Y: r.Min.Y}, r.Max, {X: r.Min.X, Y: r.Max.Y}}
		var cs []geom.Corner
		if c.Corners != nil {
			k := math.Min(c.Corners.Apply(math.Min(r.Width(), r.Height())), math.Min(r.Width(), r.Height())/2)
			cs = []geom.Corner{{In: k, Out: k, Round: true}, {In: k, Out: k, Round: true}, {In: k, Out: k, Round: true}, {In: k, Out: k, Round: true}}
		}
		return geom.Polygon(pts, true, cs), nil
	case "circle", "ellipse", "oval":
		if c.Corners != nil {
			return nil, fmt.Errorf("a %s has no corners", c.Shape)
		}
		rx, ry := r.Width()/2, r.Height()/2
		if strings.ToLower(c.Shape) == "circle" {
			rx = math.Min(rx, ry)
			ry = rx
		}
		e := geom.Ellipse(rx, ry)
		p := &geom.Path{Closed: true}
		p.MoveTo(m.Add(geom.Vec{X: rx}))
		p.EllipseArc(m, rx, ry, 0, 180)
		p.EllipseArc(m, rx, ry, 180, 360)
		p.Close()
		p.Flat = nil
		for _, v := range e.Flat {
			p.Flat = append(p.Flat, v.Add(m))
		}
		return p, nil
	default:
		return nil, fmt.Errorf("invalid shape %q (use rect, circle, ellipse or outline)", c.Shape)
	}
}

// groupSector returns the sector of the box of a group or an instance
// (local coordinates), nil for a full sector.
func (n *node) groupSector(box geom.Rect) (*geom.Path, error) {
	if len(n.el.OpenEdges) > 0 {
		return nil, fmt.Errorf("%s: openEdges is not possible for groups and instances", n)
	}
	sec := *n.el.Sector
	c := box.Min.Add(box.Max).Mul(0.5)
	if sec.Center != "" {
		p, err := n.localAnchor(sec.Center)
		if err != nil {
			return nil, fmt.Errorf("%s: sector: %w", n, err)
		}
		c = p
	}
	sec.Center = ""
	el := *n.el
	el.Sector = &sec
	el.OpenEdges = nil
	m := box.Min.Add(box.Max).Mul(0.5)
	verts := []geom.Vec{box.Min, {X: box.Max.X, Y: box.Min.Y}, box.Max, {X: box.Min.X, Y: box.Max.Y}}
	// the sector of a rectangle around the center c
	t := &node{el: &el, scope: n.scope, name: n.name, typ: "rect", kind: shapeKind, w: box.Width(), h: box.Height(), lc: geom.Vec{}}
	shift := m.Sub(c)
	for i := range verts {
		verts[i] = verts[i].Sub(m).Add(shift)
	}
	t.verts = verts
	t.outline = geom.Polygon(verts, true, nil)
	if err := t.sector(false); err != nil {
		return nil, err
	}
	if t.outline == nil || t.outline.Flat == nil {
		return nil, nil
	}
	// back from the center c to local coordinates
	p := &geom.Path{Closed: true}
	for i, v := range t.outline.Flat {
		v = v.Add(c)
		if i == 0 {
			p.MoveTo(v)
		} else {
			p.LineTo(v)
		}
	}
	p.Close()
	return p, nil
}
