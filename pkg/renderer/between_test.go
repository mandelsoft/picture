package renderer

import (
	"math"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("shapes between two points", func() {
	abs := func(n *node, anchor string) geom.Vec {
		return Must(n.anchor(anchor))
	}
	It("stretches and turns a shape so that its spots lie on from and to", func() {
		l := layoutOf(`
elements:
  - {name: s, type: oval, from: 0;0, to: 60;-80, thickness: 10}
`)
		s := l.root.byName["s"]
		Expect(abs(s, "w").Dist(geom.Vec{})).To(BeNumerically("<", 1e-6))
		Expect(abs(s, "e").Dist(geom.Vec{X: 60, Y: 80})).To(BeNumerically("<", 1e-6))
		Expect(s.w).To(BeNumerically("~", 100, 1e-6))
		Expect(s.h).To(BeNumerically("~", 10, 1e-6))
	})
	It("uses the given spots and ends at outlines with the clip anchor", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [40, 40]}
  - {name: b, type: box, size: [40, 40], at: a.c + (0;-140)}
  - {name: s, type: diamond, from: a.*, to: b.*, spots: [n, s], thickness: 20}
`)
		s := l.root.byName["s"]
		Expect(abs(s, "n").Dist(abs(l.root.byName["a"], "s"))).To(BeNumerically("<", 1e-6))
		Expect(abs(s, "s").Dist(abs(l.root.byName["b"], "n"))).To(BeNumerically("<", 1e-6))
		Expect(s.w).To(BeNumerically("~", 20, 1e-6))
		Expect(s.h).To(BeNumerically("~", 100, 1e-6))
	})
	It("makes shapes between nodes edges of graphs", func() {
		l := layoutOf(`
elements:
  - name: g
    type: graph
    nodes:
      - {name: a, type: circle}
      - {name: b, type: circle}
    edges:
      - {name: s, type: oval, from: a.*, to: b.*, thickness: 8}
`)
		g := l.root.byName["g"].inner
		s, a, b := g.byName["s"], g.byName["a"], g.byName["b"]
		gap := abs(b, "c").Dist(abs(a, "c")) - a.w/2 - b.w/2
		Expect(s.w).To(BeNumerically("~", gap, 0.1))
	})
	It("does not overlap the elements with the clip anchor", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [40, 40]}
  - {name: b, type: box, size: [40, 40], at: a.c + (150;-60)}
  - {name: s, type: triangle, from: a.*, to: b.*, spots: [s, n], thickness: 40}
`)
		s := l.root.byName["s"]
		var out []geom.Vec
		a := l.root.byName["a"]
		for _, v := range a.outline.Flat {
			out = append(out, a.frame().Apply(v))
		}
		b := &between{n: s}
		Expect(b.overlaps(out)).To(BeFalse())
		// the base touches the element
		var tri []geom.Vec
		for _, v := range s.outline.Flat {
			tri = append(tri, s.frame().Apply(v))
		}
		dist := math.Inf(1)
		for _, v := range tri {
			dist = math.Min(dist, polyDist(out, v))
		}
		for _, v := range out {
			dist = math.Min(dist, polyDist(tri, v))
		}
		Expect(dist).To(BeNumerically("<", 0.1))
	})
	It("moves the ends by the gap, negative into the elements", func() {
		l := layoutOf(`
elements:
  - {name: s, type: oval, from: 0;0, to: 100;0, thickness: 10, gap: [10, -20]}
  - {name: l, type: line, from: 0;-50, to: 100;-50, gap: -5}
`)
		s := l.root.byName["s"]
		Expect(abs(s, "w").Dist(geom.Vec{X: 10})).To(BeNumerically("<", 1e-6))
		Expect(abs(s, "e").Dist(geom.Vec{X: 120})).To(BeNumerically("<", 1e-6))
		pts := l.root.byName["l"].pts
		Expect(pts[0].X).To(BeNumerically("~", -5, 1e-6))
		Expect(pts[len(pts)-1].X).To(BeNumerically("~", 105, 1e-6))
	})
	It("places labels left and right in the direction of the line", func() {
		l := layoutOf(`
elements:
  - {name: r, type: line, from: 0;0, to: 100;0}
  - {name: w, type: line, from: 100;-50, to: 0;-50}
  - {name: u, type: line, from: 0;-200, to: 0;-100}
  - {name: s, type: oval, from: 0;-300, to: 100;-300, thickness: 20}
`)
		yes := true
		side := func(name, side string, along *bool) string {
			lp := Must(l.root.byName[name].linePlacement(&spec.Text{Side: side, Along: along}))
			return lp.side
		}
		Expect(side("r", "left", nil)).To(Equal("above"))
		Expect(side("r", "right", nil)).To(Equal("below"))
		// from right to left the text is turned: left is below it
		Expect(side("w", "left", &yes)).To(Equal("below"))
		Expect(side("w", "left", nil)).To(Equal("below"))
		// horizontal texts beside steep lines
		Expect(side("u", "left", nil)).To(Equal("w"))
		Expect(side("u", "right", nil)).To(Equal("e"))
		Expect(side("u", "left", &yes)).To(Equal("above"))
		// shapes: along by default, the distance from the outline
		s := l.root.byName["s"]
		Expect(Must(s.linePlacement(&spec.Text{})).along).To(BeTrue())
		Expect(s.outlineExtent(abs(s, "c"), geom.Vec{Y: -1})).To(BeNumerically("~", 10, 1e-6))
	})
	It("reports invalid combinations", func() {
		Expect(renderError(`
elements:
  - {type: oval, from: 0;0, to: 10;0, at: 0;0}
`)).To(MatchError(ContainSubstring("not possible with from and to")))
		Expect(renderError(`
elements:
  - {type: oval, from: 0;0, to: 10;0, rotate: 10}
`)).To(MatchError(ContainSubstring("rotate is not possible")))
		Expect(renderError(`
elements:
  - {type: oval, from: 0;0, to: 10;0, spots: [w]}
`)).To(MatchError(ContainSubstring("two anchors expected")))
		Expect(renderError(`
elements:
  - {type: oval, thickness: 10}
`)).To(MatchError(ContainSubstring("only possible for shapes with from and to")))
		Expect(renderError(`
elements:
  - {type: line, from: 0;0, to: 10;0, spots: [w, e]}
`)).To(MatchError(ContainSubstring("only possible for shapes with from and to")))
		Expect(renderError(`
elements:
  - {type: oval, from: 0;0, to: 0;0}
`)).To(MatchError(ContainSubstring("the same point")))
	})
})
