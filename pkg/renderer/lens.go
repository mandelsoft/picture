package renderer

import (
	"fmt"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// hasLens reports whether the node is a lens (a shape with magnify) or
// contains one.
func (n *node) hasLens() bool {
	if n.kind == shapeKind && n.el != nil && n.el.Magnify != nil {
		return true
	}
	if n.inner != nil {
		for _, c := range n.inner.nodes {
			if c.hasLens() {
				return true
			}
		}
	}
	return false
}

// lensSteps is the number of rings of a distorted lens.
const lensSteps = 40

// lens draws the content of a lens: the picture without the lenses (the
// group pic-scene) enlarged around the source point, clipped to the outline
// of the lens; with a distortion as rings with decreasing enlargement.
func (r *renderer) lens(nd *node) error {
	m := nd.el.Magnify
	d := nd.drawn()
	if d == nil || r.sceneID == "" {
		return nil
	}
	x := nd.drawXform()
	var pts []geom.Vec
	for _, p := range d.Flat {
		pts = append(pts, x.Apply(p))
	}
	box := pathBox(pts)
	c := box.Min.Lerp(box.Max, 0.5)
	src := c
	if m.Source != nil {
		p, err := nd.scope.eval(m.Source, nd)
		if err != nil {
			return fmt.Errorf("magnify: source: %w", err)
		}
		src = nd.scope.drawXform().Apply(p)
	}
	f := spec.LengthOf(m.Factor, 2, 1)
	if f <= 0 {
		return fmt.Errorf("magnify: the factor must be positive")
	}
	dist := spec.LengthOf(m.Distortion, 0, 1)
	if dist < 0 || dist >= 1 {
		return fmt.Errorf("magnify: the distortion must be at least 0 and less than 100%%")
	}
	under := "#ffffff"
	if bg := r.l.doc.Background; bg != "" {
		if cl, err := color.Parse(bg); err == nil && !cl.None && cl.A == 1 {
			under = cl.Hex()
		}
	}
	steps := 1
	if dist > 0 {
		steps = lensSteps
	}
	b := &r.body
	for i := 0; i < steps; i++ {
		// the ring from the edge (k = 1) inwards, its enlargement
		k := 1 - float64(i)/float64(steps)
		fi := f * (1 - dist*k*k)
		var ring []geom.Vec
		for _, p := range pts {
			ring = append(ring, c.Add(p.Sub(c).Mul(k)))
		}
		cid := r.def("clip", `<clipPath id="@ID@"><path d="`+polyD(ring, true)+`"/></clipPath>`+"\n")
		rb := pathBox(ring)
		fmt.Fprintf(b, `<g clip-path="url(#%s)"><rect x="%s" y="%s" width="%s" height="%s" fill="%s"/>`,
			cid, n(rb.Min.X), n(rb.Min.Y), n(rb.Width()), n(rb.Height()), under)
		fmt.Fprintf(b, `<use href="#%s" transform="matrix(%s 0 0 %s %s %s)"/></g>`+"\n",
			r.sceneID, n(fi), n(fi), n(c.X-fi*src.X), n(c.Y-fi*src.Y))
	}
	return nil
}
