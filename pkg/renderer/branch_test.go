package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("branched lines", func() {
	It("draws an arm per start and end with the heads at the ends", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [40, 20], at: 0;0}
  - {name: b, type: box, size: [40, 20], at: -100;-100}
  - {name: c, type: box, size: [40, 20], at: 100;-100}
  - {name: e, type: arrow, from: a.s, to: [b.n, c.n], junction: 0;-50}
  - {name: p, type: point, at: e.junction}
  - {name: q, type: point, at: e.end2}
`)
		e := l.root.byName["e"]
		Expect(e.heads).To(HaveLen(2))
		Expect(e.ends).To(HaveLen(2))
		Expect(e.starts).To(HaveLen(1))
		Expect(e.junction.X).To(BeNumerically("~", 0, 1e-6))
		Expect(e.junction.Y).To(BeNumerically("~", 50, 1e-6)) // y axis down
		p := l.root.byName["p"].frame().Apply(l.root.byName["p"].lc)
		Expect(p.Y).To(BeNumerically("~", 50, 1e-6))
		q := l.root.byName["q"].frame().Apply(l.root.byName["q"].lc)
		Expect(q.X).To(BeNumerically("~", 100, 1e-6))
		Expect(q.Y).To(BeNumerically("~", 90, 1e-6))
	})

	It("draws block arrows as one outline", func() {
		l := layoutOf(`
elements:
  - {name: t, type: arrow, block: 10, from: 0;-50, to: [-80;0, 80;0], junction: 0;0, arrow: both}
`)
		t := l.root.byName["t"]
		Expect(t.path.Closed).To(BeTrue())
		Expect(t.heads).To(BeEmpty())
		r := pathBox(t.path.Flat)
		Expect(r.Min.X).To(BeNumerically("~", -80, 1e-6))
		Expect(r.Max.X).To(BeNumerically("~", 80, 1e-6))
		Expect(r.Max.Y).To(BeNumerically("~", 50, 1e-6))
		// the heads (twice the width) above and the bar below the junction
		Expect(r.Min.Y).To(BeNumerically("~", -10, 1e-6))
	})

	It("distinguishes vectors and lists of points", func() {
		l := layoutOf(`
elements:
  - {name: v, from: [0, 0], to: [10, 20]}
`)
		Expect(l.root.byName["v"].junction).To(BeNil())
	})

	It("reports invalid branched lines", func() {
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {from: a.n, to: [a.s, a.e], via: [a.w]}
`)).To(MatchError(ContainSubstring("via is not possible for branched lines")))
		Expect(renderError(`
elements:
  - {name: a, type: box, at: [a.n, a.s]}
`)).To(MatchError(ContainSubstring("a list of points is only possible for from and to of lines")))
		Expect(renderError(`
elements:
  - {from: [0;0, [1, 2, 3]], to: 10;10}
`)).To(HaveOccurred())
	})
})
