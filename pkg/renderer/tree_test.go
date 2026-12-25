package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

var _ = Describe("trees", func() {
	It("put the nodes of a depth on one level and center parents", func() {
		l := layoutOf(`
elements:
  - name: t
    type: tree
    at: (0;0)
    gap: [10, 20]
    elements:
      - name: r
        type: box
        size: [40, 20]
        children:
          - {name: a, type: box, size: [40, 20], children: [{name: a1, type: box, size: [40, 20]}]}
          - {name: b, type: box, size: [40, 60]}
`)
		r, a, b, a1 := pointOf(l, "t.r.c"), pointOf(l, "t.a.c"), pointOf(l, "t.b.c"), pointOf(l, "t.a1.c")
		// level 1: same center line, distance width + gap
		Expect(a.Y).To(BeNumerically("~", b.Y, 1e-9))
		Expect(b.X - a.X).To(BeNumerically("~", 50, 1e-9))
		// the parent is centered over its children
		Expect(r.X).To(BeNumerically("~", (a.X+b.X)/2, 1e-9))
		// levels: half heights + gap (the level is as high as its highest node)
		Expect(r.Y - a.Y).To(BeNumerically("~", 10+20+30, 1e-9))
		Expect(a.Y - a1.Y).To(BeNumerically("~", 30+20+10, 1e-9))
		Expect(a1.X).To(BeNumerically("~", a.X, 1e-9))
	})
	It("connects nodes and children by edges", func() {
		l := layoutOf(`
elements:
  - {name: t, type: tree, flow: right, elements: [{name: r, type: box, size: [40, 20], children: [{name: a, type: box, size: [40, 20]}]}]}
`)
		Expect(pointOf(l, "t.a.c").Sub(pointOf(l, "t.r.c"))).To(BeNear(geom.Vec{X: 80}))
		t := l.root.byName["t"]
		var lines int
		for _, m := range t.inner.nodes {
			if m.kind == lineKind {
				lines++
				Expect(m.pts[0]).To(BeNear(geom.Vec{X: t.inner.byName["r"].center.X + 20, Y: t.inner.byName["r"].center.Y}))
			}
		}
		Expect(lines).To(Equal(1))
	})
	It("reports invalid trees", func() {
		Expect(renderError(`
elements:
  - {type: tree, flow: diagonal, elements: [{type: box}]}
`)).To(MatchError(ContainSubstring("invalid flow")))
		Expect(renderError(`
elements:
  - {type: tree, elements: [{type: box, children: [{type: box, at: (0;0)}]}]}
`)).To(MatchError(ContainSubstring("placed by the tree")))
		Expect(renderError(`
elements:
  - {type: box, children: [{type: box}]}
`)).To(MatchError(ContainSubstring("only possible for the nodes of a tree")))
	})
})
