package renderer

import (
	"fmt"

	"github.com/mandelsoft/picture/pkg/geom"
)

// isBoolean reports whether the type combines the outlines of its
// elements: union, cut and intersection.
func isBoolean(typ string) bool {
	return typ == "union" || typ == "cut" || typ == "intersection"
}

// buildUnion builds a union, a cut or an intersection: its elements are
// laid out like those of a group (in the coordinates of the element) and
// give only their outlines; the element is the shape of the joined
// outlines (union), of the first one without the others (cut) or of their
// common area (intersection), filled and stroked once. Of instances, the
// elements other than their outline element are drawn above it (like the
// creases of a cloud): for a union of all instances, for a cut of the
// first element.
func (n *node) buildUnion() error {
	el := n.el
	what := map[string]string{"union": "a union", "cut": "a cut", "intersection": "an intersection"}[n.typ]
	switch {
	case len(el.Elements) == 0:
		return fmt.Errorf("%s: %s needs elements", n, what)
	case n.typ != "union" && len(el.Elements) < 2:
		return fmt.Errorf("%s: %s needs at least two elements", n, what)
	case len(el.Params) > 0:
		return fmt.Errorf("%s: %s has no parameters", n, what)
	case len(el.Corners) > 0:
		return fmt.Errorf("%s: %s has no corners", n, what)
	}
	flow := el.Flow
	if flow == "" {
		flow = n.scope.flow
	}
	gap := el.FlowGap
	if gap == nil {
		gap = n.scope.gap
	}
	inner, err := n.scope.l.newScope(n, el.Elements, flow, gap, n.styles, nil)
	if err != nil {
		return err
	}
	var polys [][]geom.Vec
	for _, c := range inner.nodes {
		if c.state == deferred {
			return fmt.Errorf("%s: %s: %s refers to elements outside of the %s", n, n.typ, c, n.typ)
		}
		if err := inner.resolve(c); err != nil {
			return err
		}
		add := func(pts []geom.Vec, x geom.Xform) {
			q := make([]geom.Vec, len(pts))
			for i, p := range pts {
				q[i] = x.Apply(p)
			}
			polys = append(polys, q)
		}
		switch {
		case c.kind == shapeKind && c.drawn() != nil:
			parts, closed := c.drawn().Parts()
			for i, p := range parts {
				if closed[i] || len(parts) == 1 {
					add(p, c.frame())
				}
			}
		case c.kind == instKind && c.outline != nil:
			add(c.outline.Flat, c.frame())
		case c.kind == lineKind && c.path != nil && c.path.Closed:
			add(c.path.Flat, geom.Identity())
		case c.kind == pointKind:
		default:
			return fmt.Errorf("%s: %s: %s has no closed outline (shapes, closed lines and instances)", n, n.typ, c)
		}
		if n.typ == "cut" && len(polys) == 0 {
			return fmt.Errorf("%s: cut: the first element %s has no closed outline", n, c)
		}
	}
	var loops [][]geom.Vec
	switch n.typ {
	case "cut":
		loops = geom.Cut(polys)
	case "intersection":
		loops = geom.Intersection(polys)
	default:
		loops = geom.Union(polys)
	}
	if len(loops) == 0 {
		return fmt.Errorf("%s: %s: the result has no area", n, n.typ)
	}
	p := &geom.Path{}
	var bb geom.Rect
	for _, lp := range loops {
		p.MoveTo(lp[0])
		for _, v := range lp[1:] {
			p.LineTo(v)
		}
		p.Close()
		for _, v := range lp {
			bb.Add(v)
		}
	}
	n.inner = inner
	n.outline = p
	n.w, n.h = bb.Width(), bb.Height()
	n.lc = bb.Min.Lerp(bb.Max, 0.5)
	return n.finishOutline(false)
}

// unionOverlay returns the elements drawn above a union: those of its
// instances other than their outline elements.
func (n *node) unionOverlay() ([]*item, error) {
	if !isBoolean(n.typ) || n.typ == "intersection" || n.inner == nil {
		return nil, nil
	}
	var res []*item
	for i, c := range n.inner.nodes {
		if c.kind != instKind || c.inner == nil || n.typ == "cut" && i > 0 {
			continue
		}
		items, err := order(c.inner)
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			if it.n.name != "" && it.n.name == c.outlineName && !it.label {
				continue
			}
			res = append(res, it)
		}
	}
	return res, nil
}

// unionOverlay draws the elements above a union.
func (r *renderer) unionOverlay(nd *node) error {
	items, err := nd.unionOverlay()
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.label {
			err = r.labels(it.n)
		} else {
			err = r.node(it.n)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
