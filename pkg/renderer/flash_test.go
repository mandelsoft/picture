package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("flash and tapered lines", func() {
	It("routes a flash line as a zigzag per segment", func() {
		l := layoutOf(`
elements:
  - {name: f, type: line, from: 0;0, to: 100;0, route: flash, bend: 10}
`)
		t := l.root.byName["f"].track
		Expect(t).To(HaveLen(4))
		Expect(t[1].X).To(BeNumerically("~", 58, 1e-6))
		Expect(t[2].X).To(BeNumerically("~", 42, 1e-6))
		Expect(t[1].Y).To(BeNumerically("~", -t[2].Y, 1e-6))
		Expect(t[1].Y).To(BeNumerically("~", 10, 1e-6))
	})

	It("draws a tapered line as a shape with the usual heads", func() {
		l := layoutOf(`
elements:
  - {name: t, type: arrow, from: 0;0, to: 100;0, route: flash, block: 20, taper: true}
`)
		t := l.root.byName["t"]
		Expect(t.path.Closed).To(BeTrue())
		Expect(t.heads).To(HaveLen(1))
		r := pathBox(t.path.Flat)
		Expect(r.Max.Y - r.Min.Y).To(BeNumerically(">", 20))
	})

	It("reports invalid flash and tapered lines", func() {
		Expect(renderError(`
elements:
  - {type: line, from: 0;0, to: 10;0, taper: true}
`)).To(MatchError(ContainSubstring("taper is only possible for block arrows")))
		Expect(renderError(`
elements:
  - {type: line, from: 0;0, to: 10;0, via: [5;5], closed: true, route: flash}
`)).To(MatchError(ContainSubstring("a flash route cannot be closed")))
		Expect(renderError(`
elements:
  - {type: line, from: 0;0, to: 10;0, route: flash, bend: x}
`)).To(MatchError(ContainSubstring("bend: invalid length")))
	})
})
