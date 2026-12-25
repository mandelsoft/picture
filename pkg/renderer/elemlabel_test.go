package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

var _ = Describe("element labels", func() {
	It("place an element like a text box", func() {
		l := layoutOf(`
elements:
  - {name: a, type: rect, size: [100, 60], at: (0;0), labels: [{element: {name: s, type: rect, size: [10, 20]}, position: n, anchor: s}]}
`)
		Expect(pointOf(l, "s.s")).To(BeNear(geom.Vec{X: 0, Y: 30}))
		Expect(pointOf(l, "s.n")).To(BeNear(geom.Vec{X: 0, Y: 50}))
	})
	It("rotate with their element unless upright", func() {
		l := layoutOf(`
elements:
  - {name: a, type: rect, size: [100, 60], at: (0;0), rotate: 90,
     labels: [{element: {name: s, type: rect, size: [10, 20]}, position: c},
              {element: {name: u, type: rect, size: [10, 20]}, position: c, upright: true}]}
`)
		Expect(pointOf(l, "s.n")).To(BeNear(geom.Vec{X: -10, Y: 0}))
		Expect(pointOf(l, "u.n")).To(BeNear(geom.Vec{X: 0, Y: 10}))
	})
	It("are placed at lines", func() {
		l := layoutOf(`
elements:
  - {type: line, from: (0;0), to: (100;0), labels: [{element: {name: s, type: rect, size: [10, 20]}, position: 30%, side: center}]}
`)
		Expect(pointOf(l, "s.c")).To(BeNear(geom.Vec{X: 30, Y: 0}))
	})
	It("report invalid specifications", func() {
		Expect(renderError(`
elements:
  - {type: rect, text: {value: x, element: {type: circle}}}
`)).To(MatchError(ContainSubstring("value and element are not possible together")))
		Expect(renderError(`
elements:
  - {type: rect, labels: [{element: {type: circle, at: (0;0)}}]}
`)).To(MatchError(ContainSubstring("at, around and anchor are not possible")))
		Expect(renderError(`
elements:
  - {type: rect, caption: {element: {type: circle}}}
`)).To(MatchError(ContainSubstring("not possible as caption")))
	})
})
