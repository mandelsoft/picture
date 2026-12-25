package renderer

import (
	"fmt"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// addElementLabels adds the element labels of an element (text and labels
// given by element) as elements of the scope.
func (s *scope) addElementLabels(host *node) error {
	if c := host.el.Caption; c != nil && c.Element != nil {
		return host.fail(fmt.Errorf("%s: caption: an element is not possible as caption (use labels)", host))
	}
	texts := []*spec.Text{host.el.Text}
	what := []string{"text"}
	for i, t := range host.el.Labels {
		texts = append(texts, t)
		what = append(what, fmt.Sprintf("labels[%d]", i+1))
	}
	for i, t := range texts {
		if t == nil || t.Element == nil {
			continue
		}
		if t.Value != "" {
			return host.fail(fmt.Errorf("%s: %s: value and element are not possible together", host, what[i]))
		}
		el, st, err := s.l.doc.Expand(t.Element, host.styles)
		if err != nil {
			return host.fail(fmt.Errorf("%s: %s: element: %w", host, what[i], err))
		}
		if el.At != nil || len(el.Around) > 0 || el.Anchor != "" {
			return host.fail(fmt.Errorf("%s: %s: element: the label is placed by the text settings (position, anchor, offset): at, around and anchor are not possible", host, what[i]))
		}
		if spec.InferType(el) == "line" {
			return host.fail(fmt.Errorf("%s: %s: element: lines are not possible as label", host, what[i]))
		}
		n := &node{idx: len(s.nodes), scope: s, el: el, styles: st, name: el.Name, labelHost: host, labelText: t}
		if n.name != "" {
			if strings.ContainsAny(n.name, ".+-*@(),% ") {
				return fmt.Errorf("%s: invalid name (use letters, digits and _)", n)
			}
			if _, ok := s.byName[n.name]; ok {
				return fmt.Errorf("duplicate element name %q", n.qualified())
			}
			s.byName[n.name] = n
		}
		s.nodes = append(s.nodes, n)
	}
	return nil
}

// placeLabel places an element label like a text box of its size at its
// element.
func (s *scope) placeLabel(n *node) error {
	host := n.labelHost
	if err := s.resolve(host); err != nil {
		return n.neededBy(err, "label")
	}
	// the box of the label (unrotated, unscaled) around its center
	own := n.flowBox(geom.Xform{S: 1})
	c0 := own.Min.Add(own.Max).Mul(0.5)
	t := *n.labelText
	t.Element = nil
	b := &textBlock{t: &t, fs: fontStyle{align: "middle"}, w: own.Width(), h: own.Height(), bw: own.Width(), bh: own.Height()}
	lb, err := host.placeBlock(&t, b, geom.Identity(), false)
	if err != nil {
		return err
	}
	// the box center in text coordinates (y down)
	p := lb.x.Apply(lb.tl.Add(geom.Vec{X: b.bw / 2, Y: b.bh / 2}))
	n.rot += lb.x.Rot
	n.scale *= lb.x.S
	if t.Upright != nil && *t.Upright {
		n.upright = true
	}
	n.center = p.Sub(c0.Mul(n.scale).Rotate(n.rot))
	return nil
}
