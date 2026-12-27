package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

var _ = Describe("clipped block arrows", func() {
	src := `
elements:
  - {name: a, type: box, size: [60, 40]}
  - {name: s, type: star, radius: 40, at: a.c + (150;60)}
  - {name: l, type: arrow, block: 16, from: a.*, to: s.*, arrow: {width: 50}}
  - {name: g, type: arrow, block: 16, from: a.*, to: s.*, gap: 6, arrow: none, via: [a.c + (60;-40)]}
`
	outlineOf := func(l *layout, name string) []geom.Vec {
		n := l.root.byName[name]
		var res []geom.Vec
		for _, v := range n.outline.Flat {
			res = append(res, n.frame().Apply(v))
		}
		return res
	}

	It("lets heads only touch the outline", func() {
		l := layoutOf(src)
		arrow := l.root.byName["l"].path.Flat
		Expect(polygonsOverlap(arrow, outlineOf(l, "s"))).To(BeFalse())
		Expect(polygonsOverlap(arrow, outlineOf(l, "a"))).To(BeFalse())
	})

	It("gives ends the form of corners of the element", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [70, 40]}
  - {name: b, type: circle, radius: 10, at: a.c + (110;62)}
  - {name: l, type: line, block: 18, from: a.*, to: b.*}
`)
		// the corner is (35;-20) (y down): the end lies on the top and on
		// the right side of the box, the corner of the box is a point of it
		box := outlineOf(l, "a")
		corner := false
		for _, p := range l.root.byName["l"].path.Flat {
			if p.Dist(geom.Vec{X: 35, Y: -20}) < 1e-6 {
				corner = true
			}
			if geom.Inside(box, p) {
				Expect(polyDist(box, p)).To(BeNumerically("<", 0.1))
			}
		}
		Expect(corner).To(BeTrue())
	})

	It("fits flat ends to the outline, without gap on it, with gap at its distance", func() {
		l := layoutOf(src)
		box := outlineOf(l, "a")
		// without gap: the start lies on the outline of the box
		for _, p := range l.root.byName["l"].path.Flat {
			if geom.Inside(box, p) {
				Expect(polyDist(box, p)).To(BeNumerically("<", 0.1))
			}
		}
		// with gap: no point of the arrow is nearer to the box than the gap
		near := 100.0
		for _, p := range l.root.byName["g"].path.Flat {
			near = min(near, polyDist(box, p))
		}
		Expect(near).To(BeNumerically("~", 6, 0.3))
	})
})
