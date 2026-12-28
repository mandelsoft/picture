package renderer

import (
	"math"

	"github.com/mandelsoft/picture/pkg/geom"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("lanes", func() {
	It("draws lanes clipped at the outlines separately", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [40, 40], at: 0;0}
  - {name: b, type: box, size: [40, 40], at: 100;20}
  - {name: e, from: a.*, to: b.*, laneGap: 8, lanes: [{type: arrow}, {type: arrow, reverse: true}]}
`)
		e := l.root.byName["e"]
		Expect(e.lanes).To(HaveLen(2))
		up, down := e.lanes[0], e.lanes[1]
		// the first lane at the left (above), the second reversed
		Expect(up.laneOff).To(BeNumerically("~", 4, 1e-9))
		Expect(down.laneOff).To(BeNumerically("~", -4, 1e-9))
		// all ends on the borders of the boxes (scope coordinates, y down)
		for _, ln := range e.lanes {
			s, t := ln.pts[0], ln.pts[len(ln.pts)-1]
			if ln.laneRev {
				s, t = t, s
			}
			Expect(s.X).To(BeNumerically("~", 20, 1e-6))
			Expect(t.X).To(BeNumerically("~", 80, 1e-6))
		}
		Expect(up.pts[0].Y).To(BeNumerically("<", down.pts[len(down.pts)-1].Y))
		// the reversed lane has its head at a
		Expect(down.heads).To(HaveLen(1))
		h := down.heads[0]
		Expect(math.Abs(h.tip.X - 20)).To(BeNumerically("<", 1e-6))
		// the line itself is not drawn
		Expect(e.heads).To(BeEmpty())
	})
	It("keeps the gap from the outlines", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [40, 40], at: 0;0}
  - {name: b, type: box, size: [40, 40], at: 100;20}
  - {name: e, from: a.*, to: b.*, gap: 4, lanes: [{}, {gap: [0, 10]}]}
  - {name: f, from: a.*, to: b.*, gap: [3, 0]}
`)
		e := l.root.byName["e"]
		x0 := func(n *node) float64 { return n.pts[0].X }
		x1 := func(n *node) float64 { return n.pts[len(n.pts)-1].X }
		Expect(x0(e.lanes[0])).To(BeNumerically(">", 23))
		Expect(x1(e.lanes[0])).To(BeNumerically("<", 77))
		Expect(x0(e.lanes[1])).To(BeNumerically("~", 20, 1e-6))
		Expect(x1(e.lanes[1])).To(BeNumerically("<", 71))
		f := l.root.byName["f"]
		Expect(f.pts[0].Dist(f.pts[len(f.pts)-1])).To(BeNumerically(">", 0))
		Expect(x1(f)).To(BeNumerically("~", 80, 1e-6))
	})
	It("defines types of lines with lanes", func() {
		l := layoutOf(`
types:
  eq: {type: line, stroke: "1 gray", lanes: [{type: arrow}, {type: arrow, reverse: true}]}
  eq2: {type: eq, stroke: {dash: dashed}}
elements:
  - {name: a, type: box, at: 0;0}
  - {name: b, type: box, at: 200;0}
  - {name: e, type: eq, from: a.*, to: b.*, stroke: "3 red"}
  - {name: f, type: eq2, from: a.*, to: b.*}
`)
		e, f := l.root.byName["e"], l.root.byName["f"]
		Expect(e.typ).To(Equal("line"))
		Expect(e.lanes).To(HaveLen(2))
		Expect(e.lanes[0].el.Stroke.Color).To(Equal("red"))
		Expect(*e.lanes[0].el.Stroke.Width).To(HaveField("Value", 3.0))
		// the distance grows with the width
		Expect(e.lanes[0].laneOff).To(BeNumerically("~", 6, 1e-9))
		Expect(f.lanes).To(HaveLen(2))
		Expect(f.lanes[1].el.Stroke.Color).To(Equal("gray"))
		Expect(f.lanes[1].el.Stroke.Dash).NotTo(BeNil())
		Expect(renderError(`
types:
  p: {type: q}
  q: {type: p}
elements:
  - {type: p}
`)).To(MatchError(ContainSubstring("refer to each other")))
	})
	It("reports invalid lanes", func() {
		Expect(renderError(`
elements:
  - {type: box, lanes: [{}]}
`)).To(MatchError(ContainSubstring("lanes are only possible for lines")))
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {from: a.n, to: a.s, lanes: [{from: a.e}]}
`)).To(MatchError(ContainSubstring("are given by the line")))
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {from: a.n, to: a.s, reverse: true}
`)).To(MatchError(ContainSubstring("reverse is only possible for lanes")))
	})
})

var _ = Describe("block arrows", func() {
	It("draws lines as closed outlines with heads", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [40, 40], at: 0;0}
  - {name: b, type: box, size: [40, 40], at: 200;0}
  - {name: e, type: arrow, from: a.*, to: b.*, block: 10, arrow: {start: notch}}
  - {name: f, from: a.*, to: b.*, block: 10, arrow: {end: {type: arrow, width: 30, size: 20}}}
`)
		e := l.root.byName["e"]
		Expect(e.heads).To(BeEmpty())
		Expect(e.path.Closed).To(BeTrue())
		r := pathBox(e.path.Flat)
		// the head is twice as wide as the block, the tip at b
		Expect(r.Height()).To(BeNumerically("~", 20, 1e-6))
		Expect(r.Max.X).To(BeNumerically("~", 180, 1e-6))
		Expect(r.Min.X).To(BeNumerically("~", 20, 1e-6))
		f := l.root.byName["f"]
		rf := pathBox(f.path.Flat)
		Expect(rf.Height()).To(BeNumerically("~", 30, 1e-6))
		// the notch: a point of the outline inside the start
		notched := false
		for _, p := range e.path.Flat {
			if math.Abs(p.X-25) < 1e-6 && math.Abs(p.Y) < 1e-6 {
				notched = true
			}
		}
		Expect(notched).To(BeTrue())
	})
	It("reports invalid block arrows", func() {
		Expect(renderError(`
elements:
  - {type: box, block: 5}
`)).To(MatchError(ContainSubstring("block is only possible for lines")))
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {from: a.n, to: a.s, block: -1}
`)).To(MatchError(ContainSubstring("a positive width expected")))
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {from: a.n, to: a.s, arrow: notch}
`)).To(MatchError(ContainSubstring("only possible for block arrows")))
	})
})

var _ = Describe("loops", func() {
	It("draws a line from an element to itself as a loop outside", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [60, 40], at: 0;0}
  - {name: e, type: arrow, from: a.*, to: a.*, loop: {at: e, size: 10}}
`)
		e := l.root.byName["e"]
		Expect(len(e.track)).To(BeNumerically(">", 10))
		s, t := e.track[0], e.track[len(e.track)-1]
		// both ends on the right side of the box, the arc outside of it
		Expect(s.X).To(BeNumerically("~", 30, 1e-3))
		Expect(t.X).To(BeNumerically("~", 30, 1e-3))
		maxX := 0.0
		for _, p := range e.track {
			maxX = math.Max(maxX, p.X)
		}
		Expect(maxX).To(BeNumerically("~", 30+7+10, 1e-3))
		// the ends close to the position (an arc of about 270 degrees)
		Expect(math.Abs(s.Y - t.Y)).To(BeNumerically("<", 2*10*0.72))
		Expect(e.heads).To(HaveLen(1))
	})
	It("moves the center of a loop", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [60, 40], at: 0;0}
  - {name: e, type: arrow, from: a.*, to: a.*, loop: {at: e, size: 10, center: 0}}
  - {name: f, type: arrow, from: a.*, to: a.*, loop: {at: w, size: 10, center: 5}}
`)
		maxX := 0.0
		for _, p := range l.root.byName["e"].track {
			maxX = math.Max(maxX, p.X)
		}
		Expect(maxX).To(BeNumerically("~", 30+10, 1e-3))
		minX := 0.0
		for _, p := range l.root.byName["f"].track {
			minX = math.Min(minX, p.X)
		}
		Expect(minX).To(BeNumerically("~", -30-5-10, 1e-3))
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {from: a.*, to: a.*, loop: {at: e, size: 10, center: 120%}}
`)).To(MatchError(ContainSubstring("must be smaller than the radius")))
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {from: a.*, to: a.*, loop: {at: e, center: x}}
`)).To(MatchError(ContainSubstring("loop: center: invalid length")))
	})
	It("reports invalid loops", func() {
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {name: b, type: box}
  - {from: a.*, to: b.*, loop: n}
`)).To(MatchError(ContainSubstring("loop is only possible")))
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {from: a.*, to: a.*, loop: up}
`)).To(MatchError(ContainSubstring("invalid position")))
	})
})

var _ = Describe("minimal edge lengths", func() {
	It("keeps the outlines of the nodes of an edge apart", func() {
		l := layoutOf(`
elements:
  - name: g
    type: graph
    edgeLength: 30
    nodes:
      - {name: a, type: box, size: [40, 20]}
      - {name: b, type: box, size: [40, 20]}
      - {name: c, type: box, size: [40, 20]}
    edges:
      - {from: a.*, to: b.*, minLength: 120}
      - {from: b.*, to: c.*}
`)
		e := l.root.byName["g"].inner.byName["edge_1"]
		if e == nil {
			for _, m := range l.root.byName["g"].inner.nodes {
				if m.kind == lineKind && pointRef(m.el.From) == "a" {
					e = m
				}
			}
		}
		Expect(geom.PolylineLength(e.track)).To(BeNumerically(">=", 119))
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {from: a.n, to: a.s, minLength: 3}
`)).To(MatchError(ContainSubstring("minLength is only possible for the edges of graphs")))
	})
})

var _ = Describe("routes over two corners", func() {
	It("moves the cross bar with bend", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [40, 20], at: 0;0}
  - {name: b, type: box, size: [40, 20], at: 200;-100}
  - {name: z, from: a.e, to: b.w, route: manhattan, bend: 25%}
  - {name: u, from: a.e, to: b.e, route: manhattan, bend: 250}
  - {name: l, from: a.w, to: a.w}
  - {name: k, from: a.e, to: b.w, route: manhattan, block: 8, corners: {size: 6, style: round}}
`)
		z := l.root.byName["z"]
		Expect(z.pts).To(HaveLen(4))
		Expect(z.pts[1].X).To(BeNumerically("~", 20+0.25*160, 1e-6))
		u := l.root.byName["u"]
		Expect(u.pts[1].X).To(BeNumerically("~", 20+250, 1e-6))
		lp := l.root.byName["l"]
		Expect(len(lp.track)).To(BeNumerically(">", 10))
		for _, p := range lp.track {
			Expect(p.X).To(BeNumerically("<=", -20+1e-6))
		}
		k := l.root.byName["k"]
		Expect(len(k.path.Flat)).To(BeNumerically(">", 20))
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {name: b, type: box, at: 100;0}
  - {from: a.e, to: b.w, bend: 30%, via: [(50;40)]}
`)).To(MatchError(ContainSubstring("bend is not possible with via")))
		Expect(renderError(`
elements:
  - {name: a, type: box}
  - {name: b, type: box, at: 100;-50}
  - {from: a.e, to: b.w, route: manhattan, bend: x}
`)).To(MatchError(ContainSubstring("bend: invalid length")))
	})
})

var _ = Describe("manhattan routes through via points", func() {
	It("have no stubs at the via points", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [80, 50], at: 0;0}
  - {name: b, type: box, size: [80, 50], at: 200;-120}
  - {name: l, from: a.e, via: [200;0], to: b.n, route: manhattan}
`)
		pts := l.root.byName["l"].pts
		Expect(pts).To(HaveLen(3))
		Expect(pts[1].X).To(BeNumerically("~", 200, 1e-6))
		Expect(pts[2].X).To(BeNumerically("~", 200, 1e-6))
	})
})
