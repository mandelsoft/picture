package renderer

import (
	"fmt"

	"github.com/mandelsoft/picture/pkg/spec"
)

// endsPlacement are the distance and the direction of the points of an
// instance placed with from and to.
type endsPlacement struct {
	length, angle float64
}

// placeEnds places an instance of a component with ends between from and
// to: it is built again with the distance and the direction of the
// points and placed with its anchor ends.from on from, turned (orient)
// so that its anchor ends.to lies in the direction of to.
func (s *scope) placeEnds(n *node) error {
	el := n.el
	def := s.l.component(n.def)
	switch {
	case def == nil || def.Ends == nil:
		return fmt.Errorf("%s: from and to are only possible for components with ends", n)
	case el.From == nil || el.To == nil:
		return fmt.Errorf("%s: an instance between two points needs from and to", n)
	case el.At != nil || len(el.Around) > 0 || el.Anchor != "":
		return fmt.Errorf("%s: at, around and anchor are not possible with from and to (the instance is placed between them)", n)
	case el.Rotate != nil:
		return fmt.Errorf("%s: rotate is not possible with from and to (the instance is turned towards to)", n)
	case len(el.Via) > 0 || el.Junction != nil || el.Spots != nil || el.Thickness != nil:
		return fmt.Errorf("%s: via, junction, spots and thickness are not possible for instances between two points", n)
	}
	var from, to endpoint
	err := n.withField("from", func() (err error) {
		from, err = s.endpoint(el.From, n)
		return err
	})
	if err != nil {
		return err
	}
	err = n.withField("to", func() (err error) {
		to, err = s.endpoint(el.To, n)
		return err
	})
	if err != nil {
		return err
	}
	p, q := from.p, to.p
	if from.clip != nil {
		p = from.clip(to.p)
	}
	if to.clip != nil {
		q = to.clip(from.p)
	}
	if g := el.Gap; g != nil {
		L := p.Dist(q)
		gs := spec.LengthOf(g.X, 0, L)
		ge := spec.LengthOf(g.Y, gs, L)
		p, q = shorten(p, q, gs), shorten(q, p, ge)
	}
	if q.Sub(p).Len() < 1e-9 {
		return fmt.Errorf("%s: from and to are the same point", n)
	}
	orient := def.Ends.Orient == nil || *def.Ends.Orient
	// in the coordinates of the instance (without its scale and rotation)
	d := q.Sub(p).Mul(1 / n.scale)
	n.endsAt = &endsPlacement{length: d.Len(), angle: d.Angle()}
	if orient {
		n.endsAt.angle = 0
	}
	if err := n.buildInstance(n.def, def); err != nil {
		return err
	}
	a, err := n.localAnchor(def.Ends.From)
	if err != nil {
		return fmt.Errorf("%s: ends: %w", n, err)
	}
	b, err := n.localAnchor(def.Ends.To)
	if err != nil {
		return fmt.Errorf("%s: ends: %w", n, err)
	}
	n.rot = 0
	if orient && b.Sub(a).Len() > 1e-9 {
		n.rot = q.Sub(p).Angle() - b.Sub(a).Angle()
	}
	n.center = p.Sub(a.Mul(n.scale).Rotate(n.rot))
	return nil
}
