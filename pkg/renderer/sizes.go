package renderer

import (
	"fmt"
	"math"

	"github.com/mandelsoft/picture/pkg/spec"
)

// resolveSizes replaces the relative sizes of an element (size, width,
// height, radius, minSize, minWidth, minHeight) by absolute ones: relative
// to the size of the enclosing element (top level: the canvas), the radius
// to half of its smaller side.
func (n *node) resolveSizes() error {
	el := n.el
	rel := func(l *spec.Length) bool { return l != nil && l.Relative }
	if !(rel(el.Width) || rel(el.Height) || rel(el.Radius) || rel(el.MinWidth) || rel(el.MinHeight) ||
		el.Size != nil && (el.Size.W.Relative || el.Size.H.Relative) ||
		el.MinSize != nil && (el.MinSize.W.Relative || el.MinSize.H.Relative)) {
		return nil
	}
	rw, rh, what := n.scope.sizeRef()
	var err error
	abs := func(field string, l spec.Length, ref float64) spec.Length {
		if !l.Relative || err != nil {
			return l
		}
		if math.IsNaN(ref) {
			err = n.fieldError(field, fmt.Errorf("%s: %s: a relative size needs %s", n, field, what))
			return l
		}
		return spec.Absolute(l.Apply(ref))
	}
	absp := func(field string, l *spec.Length, ref float64) *spec.Length {
		if l == nil {
			return nil
		}
		v := abs(field, *l, ref)
		return &v
	}
	c := *el
	c.Width = absp("width", el.Width, rw)
	c.Height = absp("height", el.Height, rh)
	c.Radius = absp("radius", el.Radius, math.Min(rw, rh)/2)
	c.MinWidth = absp("minWidth", el.MinWidth, rw)
	c.MinHeight = absp("minHeight", el.MinHeight, rh)
	if el.Size != nil {
		c.Size = &spec.Extent{W: abs("size", el.Size.W, rw), H: abs("size", el.Size.H, rh)}
	}
	if el.MinSize != nil {
		c.MinSize = &spec.Extent{W: abs("minSize", el.MinSize.W, rw), H: abs("minSize", el.MinSize.H, rh)}
	}
	if err != nil {
		return err
	}
	n.el = &c
	return nil
}

// sizeRef returns the size relative sizes of the elements of a scope refer
// to: the size given for the enclosing element, at the top level the width
// and height of the document (NaN for an axis without size, what describes
// the missing size).
func (s *scope) sizeRef() (float64, float64, string) {
	if s.owner == nil {
		d := s.l.doc
		w, h := math.NaN(), math.NaN()
		if d.Width != nil {
			w = *d.Width
		}
		if d.Height != nil {
			h = *d.Height
		}
		return w, h, "the width and height of the document"
	}
	o := s.owner
	w, h := math.NaN(), math.NaN()
	el := o.el
	if el.Size != nil {
		w, h = el.Size.W.Value, el.Size.H.Value
	}
	if el.Radius != nil {
		w, h = 2*el.Radius.Value, 2*el.Radius.Value
	}
	if el.Width != nil {
		w = el.Width.Value
	}
	if el.Height != nil {
		h = el.Height.Value
	}
	return w, h, fmt.Sprintf("a size of the enclosing element %s", o)
}
