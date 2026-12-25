package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

var _ = Describe("Percentages", func() {
	const src = `
components:
  d:
    params: {f: {type: number}}
    elements:
      - {name: l, type: line, from: 0;0, to: 100;0, text: {value: x, position: "${f}"}}
      - {name: p, type: point, at: "l.${f}"}
elements:
  - {name: a, type: d, at: "(0;0)", anchor: origin, params: {f: 30%}}
  - {name: b, type: d, at: "(0;0)", anchor: origin, params: {f: 0.3}}
  - {name: l, type: line, from: 0;0, to: 200;0}
  - {name: q, type: point, at: l.0.25}
  - {name: r, type: point, at: l.25%}
`

	It("are another notation of fractions", func() {
		l := layoutOf(src)
		for _, n := range []string{"a", "b"} {
			Expect(pointOf(l, n+".p")).To(BeNear(geom.Vec{X: 30}), n)
			lb := labelsOf(nodeAt(l, n, "l"))[0]
			c := lb.corners()
			Expect(c[0].Lerp(c[2], 0.5).X).To(BeNumerically("~", 30, 1e-6), n)
		}
		Expect(user(l, "q", "c")).To(BeNear(geom.Vec{X: 50}))
		Expect(user(l, "r", "c")).To(BeNear(geom.Vec{X: 50}))
	})

	It("are accepted for number fields", func() {
		s := renderString(`elements: [{type: box, opacity: 50%}, {type: box, opacity: "${40%}"}]`)
		Expect(s).To(ContainSubstring(`opacity="0.5"`))
		Expect(s).To(ContainSubstring(`opacity="0.4"`))
	})

	It("are relative for lengths", func() {
		l := layoutOf(`
elements:
  - {name: a, type: rect, size: [100, 100], corners: {which: [ne], size: 30%}}
  - {name: b, type: rect, size: [100, 100], corners: {which: [ne], size: 0.3}}
`)
		Expect(l.root.byName["a"].outline.D()).To(ContainSubstring("L 20 -50 L 50 -20"))
		Expect(l.root.byName["b"].outline.D()).To(ContainSubstring("L 49.7 -50 L 50 -49.7"))
	})
})
