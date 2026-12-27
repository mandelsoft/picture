package renderer

import (
	"math"
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("graphs", func() {
	It("places connected free nodes near the edge length", func() {
		l := layoutOf(`
elements:
  - name: g
    type: graph
    edgeLength: 80
    nodes:
      - {name: a, type: circle, radius: 10}
      - {name: b, type: circle, radius: 10}
      - {name: c, type: circle, radius: 10}
    edges:
      - {from: a, to: b}
      - {from: b, to: c}
`)
		a, b, c := pointOf(l, "g.a"), pointOf(l, "g.b"), pointOf(l, "g.c")
		// ideal: hops * length + mean of the radii (the half diagonals)
		r := math.Hypot(20, 20) / 2
		Expect(a.Dist(b)).To(BeNumerically("~", 80+r, 3))
		Expect(b.Dist(c)).To(BeNumerically("~", 80+r, 3))
		Expect(a.Dist(c)).To(BeNumerically(">", 140))
	})
	It("keeps fixed nodes and moves clusters as a whole", func() {
		l := layoutOf(`
elements:
  - {name: ext, type: box, size: [40, 40], at: (0;0)}
  - name: g
    type: graph
    nodes:
      - {name: x, type: box, size: [20, 20], at: ext.e + (100;0)}
      - {name: a, type: circle, radius: 10}
      - {name: b, type: circle, radius: 10, at: a + (50;0)}
    edges:
      - {from: x, to: a}
`)
		Expect(pointOf(l, "g.x")).To(BeNear(geom.Vec{X: 120, Y: 0}))
		Expect(pointOf(l, "g.b").Sub(pointOf(l, "g.a"))).To(BeNear(geom.Vec{X: 50}))
	})
	It("keeps free nodes out of avoided elements", func() {
		l := layoutOf(`
elements:
  - {name: ext, type: box, size: [200, 200], at: (0;0)}
  - name: g
    type: graph
    avoid: [ext]
    nodes:
      - {name: x, type: box, size: [20, 20], at: ext.e + (20;0)}
      - {name: a, type: circle, radius: 10}
      - {name: b, type: circle, radius: 10}
      - {name: c, type: circle, radius: 10}
    edges:
      - {from: x, to: a}
      - {from: x, to: b}
      - {from: x, to: c}
`)
		for _, n := range []string{"g.a", "g.b", "g.c"} {
			p := pointOf(l, n)
			inside := math.Abs(p.X) < 100+10 && math.Abs(p.Y) < 100+10
			Expect(inside).To(BeFalse(), n)
		}
	})
	It("applies the edge defaults to each edge separately", func() {
		l := layoutOf(`
elements:
  - name: g
    type: graph
    edgeDefaults: {stroke: {width: 2, color: gray}}
    nodes:
      - {name: a, type: box}
      - {name: b, type: box}
      - {name: c, type: box}
    edges:
      - {name: e1, from: a, to: b, stroke: {color: red}}
      - {name: e2, from: b, to: c}
`)
		g := l.root.byName["g"].inner
		Expect(g.byName["e1"].el.Stroke.Color).To(Equal("red"))
		Expect(g.byName["e2"].el.Stroke.Color).To(Equal("gray"))
		Expect(*g.byName["e2"].el.Stroke.Width).To(Equal(spec.Absolute(2)))
	})
	It("lays out groups closed", func() {
		l := layoutOf(`
elements:
  - name: g
    type: graph
    groups:
      - {name: ga, members: [a, b, c]}
    nodes:
      - {name: a, type: circle, radius: 10}
      - {name: x, type: circle, radius: 10}
      - {name: b, type: circle, radius: 10}
      - {name: y, type: circle, radius: 10}
      - {name: c, type: circle, radius: 10}
    edges:
      - {from: a, to: x}
      - {from: x, to: b}
      - {from: b, to: y}
      - {from: y, to: c}
      - {from: c, to: a}
`)
		f := l.root.byName["g"].inner.byName["ga"]
		r := f.flowBox(geom.Xform{S: 1}).Shift(f.center)
		for _, n := range []string{"g.x", "g.y"} {
			p := pointOf(l, n)
			inside := p.X > r.Min.X-10 && p.X < r.Max.X+10 && p.Y > r.Min.Y-10 && p.Y < r.Max.Y+10
			Expect(inside).To(BeFalse(), n)
		}
	})
	It("splits edges between groups", func() {
		l := layoutOf(`
elements:
  - name: g
    type: graph
    groupEdges: split
    groups:
      - {name: ga, members: [a, b]}
      - {name: gb, members: [c]}
    nodes:
      - {name: a, type: circle, radius: 10}
      - {name: b, type: circle, radius: 10}
      - {name: c, type: circle, radius: 10}
      - {name: h, type: circle, radius: 10}
    edges:
      - {from: a.*, to: c.*}
      - {from: b.*, to: c.*}
      - {from: h.*, to: a.*}
      - {from: h.*, to: b.*}
`)
		g := l.root.byName["g"].inner
		lines := 0
		for _, m := range g.nodes {
			if m.kind == lineKind {
				lines++
			}
		}
		// ga->gb, a->port, b->port, port->c, h->ga, port->a, port->b
		Expect(lines).To(Equal(7))
		// the edge to ga ends at its frame
		f := g.byName["ga"]
		r := f.flowBox(geom.Xform{S: 1}).Shift(f.center)
		var end geom.Vec
		for _, m := range g.nodes {
			if m.kind == lineKind && m.el.From.Terms[0].Ref == "h" {
				end = m.track[len(m.track)-1]
			}
		}
		onBorder := math.Abs(end.X-r.Min.X) < 1 || math.Abs(end.X-r.Max.X) < 1 || math.Abs(end.Y-r.Min.Y) < 1 || math.Abs(end.Y-r.Max.Y) < 1
		Expect(onBorder).To(BeTrue(), "%v %v", end, r)
	})
	It("avoids crossings of planar graphs", func() {
		l := layoutOf(`
elements:
  - name: g
    type: graph
    nodes:
      - {name: a, type: circle, radius: 10}
      - {name: b, type: circle, radius: 10}
      - {name: c, type: circle, radius: 10}
      - {name: d, type: circle, radius: 10}
      - {name: e, type: circle, radius: 10}
      - {name: f, type: circle, radius: 10}
    edges:
      - {from: a, to: d}
      - {from: d, to: b}
      - {from: b, to: e}
      - {from: e, to: c}
      - {from: c, to: f}
      - {from: f, to: a}
      - {from: a, to: b}
`)
		edges := [][2]string{{"a", "d"}, {"d", "b"}, {"b", "e"}, {"e", "c"}, {"c", "f"}, {"f", "a"}, {"a", "b"}}
		var segs [][2]geom.Vec
		for _, e := range edges {
			segs = append(segs, [2]geom.Vec{pointOf(l, "g."+e[0]), pointOf(l, "g."+e[1])})
		}
		for i := range segs {
			for j := i + 1; j < len(segs); j++ {
				Expect(crosses(segs[i], segs[j])).To(BeFalse(), "%v %v", edges[i], edges[j])
			}
		}
	})
	It("detects crossings", func() {
		Expect(crosses([2]geom.Vec{{X: 0, Y: 0}, {X: 10, Y: 10}}, [2]geom.Vec{{X: 0, Y: 10}, {X: 10, Y: 0}})).To(BeTrue())
		Expect(crosses([2]geom.Vec{{X: 0, Y: 0}, {X: 10, Y: 10}}, [2]geom.Vec{{X: 10, Y: 10}, {X: 20, Y: 0}})).To(BeFalse())
		Expect(segmentHitsBox([2]geom.Vec{{X: -10, Y: 0}, {X: 10, Y: 0}}, geom.Rect{Min: geom.Vec{X: -1, Y: -1}, Max: geom.Vec{X: 1, Y: 1}})).To(BeTrue())
	})
	It("reports invalid graphs", func() {
		Expect(renderError(`
elements:
  - {type: graph, elements: [{name: a, type: box}]}
`)).To(MatchError(ContainSubstring("a graph has nodes and edges")))
		Expect(renderError(`
elements:
  - {type: graph, nodes: [{name: a, type: box}, {from: a, to: a}]}
`)).To(MatchError(ContainSubstring("lines are edges")))
		Expect(renderError(`
elements:
  - {type: graph, nodes: [{name: a, type: box}], edges: {stroke: red}}
`)).To(MatchError(ContainSubstring("edgeDefaults")))
		Expect(renderError(`
elements:
  - {type: graph, nodes: [{name: a, type: box}], groups: [{around: [a]}]}
`)).To(MatchError(ContainSubstring("the members are given by members")))
		Expect(renderError(`
elements:
  - {type: box, members: [a]}
`)).To(MatchError(ContainSubstring("members are only possible")))
		Expect(renderError(`
elements:
  - {type: graph, groupEdges: x, nodes: [{name: a, type: box}]}
`)).To(MatchError(ContainSubstring("direct or split expected")))
		Expect(renderError(`
elements:
  - {type: graph, edgeLength: -1, nodes: [{type: box}]}
`)).To(MatchError(ContainSubstring("edgeLength must be positive")))
		Expect(renderError(`
elements:
  - {type: box, avoid: [x]}
`)).To(MatchError(ContainSubstring("only possible for graphs")))
		Expect(renderError(`
elements:
  - {type: graph, avoid: [a], nodes: [{name: a, type: box}]}
`)).To(MatchError(ContainSubstring("is a node of the graph")))
		Expect(renderError(`
elements:
  - {type: graph, groups: [{type: box}], nodes: [{name: a, type: box}]}
`)).To(MatchError(ContainSubstring("members expected")))
		Expect(renderError(`
elements:
  - {type: graph, groups: [{members: [z]}], nodes: [{name: a, type: box}]}
`)).To(MatchError(ContainSubstring("z is no node of the graph")))
	})
})

var _ = Describe("nested and closed groups", func() {
	It("places nodes relative to the frames of groups after the layout", func() {
		l := layoutOf(`
elements:
  - name: g
    type: graph
    groupLayout: nested
    groups:
      - {name: p, members: [a, b]}
    nodes:
      - {name: u, type: box, size: [40, 20], anchor: e, at: "(x(p.w) - 50; y(a))"}
      - {name: a, type: box}
      - {name: b, type: box}
      - {name: v, type: box, anchor: w, at: u.e + (0;-40)}
    edges:
      - {from: u.*, to: a.*}
      - {from: a.*, to: b.*}
`)
		g := l.root.byName["g"].inner
		abs := func(name, anchor string) geom.Vec {
			n := g.byName[name]
			return Must(n.anchor(anchor))
		}
		Expect(abs("u", "e").X).To(BeNumerically("~", abs("p", "w").X-50, 1e-6))
		Expect(abs("u", "c").Y).To(BeNumerically("~", abs("a", "c").Y, 1e-6))
		Expect(abs("v", "w").X).To(BeNumerically("~", abs("u", "e").X, 1e-6))
	})
	It("merges opposite parts and counts the edges of pipes", func() {
		l := layoutOf(`
elements:
  - name: g
    type: graph
    groupLayout: nested
    groupEdges: split
    linkCounts: true
    edgeDefaults: {type: arrow}
    groups:
      - {name: p, members: [q, c]}
      - {name: q, members: [a]}
      - {name: r, members: [d]}
    nodes:
      - {name: a, type: box}
      - {name: c, type: box}
      - {name: d, type: box}
    edges:
      - {from: a.*, to: d.*}
      - {from: d.*, to: a.*}
      - {from: c.*, to: d.*}
`)
		g := l.root.byName["g"].inner
		counts := map[string][]string{}
		for _, m := range g.nodes {
			if m.kind != lineKind {
				continue
			}
			key := pointRef(m.el.From) + "-" + pointRef(m.el.To)
			Expect(counts).NotTo(HaveKey(key))
			counts[key] = nil
			for _, t := range m.el.Labels {
				counts[key] = append(counts[key], t.Position+":"+t.Value)
			}
		}
		// the pipes p->r and q->p carry both directions
		Expect(counts).To(HaveKeyWithValue("p-r", ConsistOf("start:2", "end:1")))
		Expect(counts).To(HaveKeyWithValue("q-edge_1", ConsistOf("start:1", "end:1")))
		Expect(g.byName["edge_1"].el.Arrow).NotTo(BeNil())
	})
	It("turns captions at the sides and along tangents", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [40, 20], caption: {value: Left, position: w, orient: side}}
  - {name: b, type: box, size: [40, 20], caption: {value: Right, position: e, orient: side}}
  - {name: c, type: circle, radius: 20, caption: {value: T, position: ne, orient: tangent}}
  - {name: d, type: box, size: [40, 20], at: 0;-200}
  - {name: f, type: box, around: [d], gap: 5, caption: {value: Long caption text, position: w, orient: side, inside: true}}
`)
		rot := func(name string) float64 {
			return Must(l.root.byName[name].caption(geom.Identity(), true)).x.Rot
		}
		Expect(rot("a")).To(BeNumerically("~", 90, 1e-6))
		Expect(rot("b")).To(BeNumerically("~", -90, 1e-6))
		Expect(rot("c")).To(BeNumerically("~", -45, 1))
		f, d := l.root.byName["f"], l.root.byName["d"]
		Expect(f.w).To(BeNumerically(">", d.w+10+10))
		Expect(f.w).To(BeNumerically("<", d.w+40))
		Expect(renderError(`
elements:
  - {type: box, caption: {value: x, orient: diagonal}}
`)).To(MatchError(ContainSubstring("invalid orient")))
	})
	It("makes room for inside captions", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [40, 20], at: 0;0}
  - {name: f, type: box, around: [a], gap: 5, caption: {value: T, position: nw, inside: true, size: 10}}
`)
		f, a := l.root.byName["f"], l.root.byName["a"]
		Expect(f.h).To(BeNumerically(">", a.h+10+10))
		Expect(f.w).To(BeNumerically("<", a.w+12))
	})
	frame := func(l *layout, name string) geom.Rect {
		f := l.root.byName["g"].inner.byName[name]
		return f.flowBox(geom.Xform{S: 1}).Shift(f.center)
	}
	at := func(l *layout, name string) geom.Vec {
		return l.root.byName["g"].inner.byName[name].center
	}
	inside := func(r geom.Rect, p geom.Vec) bool {
		return p.X > r.Min.X && p.X < r.Max.X && p.Y > r.Min.Y && p.Y < r.Max.Y
	}
	src := `
elements:
  - name: g
    type: graph
    groupLayout: nested
    groups:
      - {name: outer, members: [inner, c]}
      - {name: inner, members: [a, b]}
      - {name: other, members: [d, e]}
    nodes:
      - {name: a, type: circle, radius: 10}
      - {name: b, type: circle, radius: 10}
      - {name: c, type: circle, radius: 10}
      - {name: d, type: circle, radius: 10}
      - {name: e, type: circle, radius: 10}
      - {name: x, type: circle, radius: 10}
    edges:
      - {from: a, to: b}
      - {from: b, to: c}
      - {from: c, to: d}
      - {from: d, to: e}
      - {from: x, to: a}
      - {from: x, to: e}
`
	It("lays out nested groups", func() {
		l := layoutOf(src)
		outer, inner, other := frame(l, "outer"), frame(l, "inner"), frame(l, "other")
		for _, n := range []string{"a", "b", "c"} {
			Expect(inside(outer, at(l, n))).To(BeTrue(), n)
			Expect(inside(other, at(l, n))).To(BeFalse(), n)
		}
		for _, n := range []string{"a", "b"} {
			Expect(inside(inner, at(l, n))).To(BeTrue(), n)
		}
		Expect(inside(inner, at(l, "c"))).To(BeFalse())
		Expect(overlaps(outer, other, 0)).To(BeFalse())
		Expect(inside(outer, at(l, "x")) || inside(other, at(l, "x"))).To(BeFalse())
	})
	It("closes groups", func() {
		l := layoutOf(strings.Replace(src, "groupLayout: nested", "collapsed: [outer]", 1))
		g := l.root.byName["g"].inner
		for _, n := range []string{"a", "b", "c", "inner"} {
			Expect(g.byName[n]).To(BeNil(), n)
		}
		Expect(g.byName["outer"].kind).To(Equal(shapeKind))
		var edges []string
		for _, m := range g.nodes {
			if m.kind == lineKind {
				edges = append(edges, pointRef(m.el.From)+"-"+pointRef(m.el.To))
			}
		}
		// b->c inside, a->b inside, x->a redirected
		Expect(edges).To(ConsistOf("outer-d", "d-e", "x-outer", "x-e"))
	})
	It("closes groups given by parameters and at groups", func() {
		l := layoutOf(`
components:
  sys:
    params: {closed: {type: any, default: []}}
    elements:
      - name: g
        type: graph
        collapsed: ${closed}
        groups:
          - {name: p, members: [a, b], caption: {value: P}}
          - {name: q, members: [c], collapsed: true}
        nodes:
          - {name: a, type: box}
          - {name: b, type: box}
          - {name: c, type: box}
        edges:
          - {from: a, to: c}
elements:
  - {name: s, type: sys, params: {closed: [p]}}
`)
		g := l.root.byName["s"].inner.byName["g"].inner
		Expect(g.byName["a"]).To(BeNil())
		Expect(g.byName["c"]).To(BeNil())
		Expect(g.byName["p"].el.Text.Value).To(Equal("P"))
		Expect(g.byName["p"].el.Caption).To(BeNil())
	})
	It("applies group defaults and links", func() {
		l := layoutOf(`
elements:
  - name: g
    type: graph
    groupEdges: split
    groupDefaults: {stroke: {color: red}}
    groupLinks: {stroke: {lines: 2}}
    groups:
      - {name: p, members: [a]}
      - {name: q, members: [b], stroke: {width: 2}}
    nodes:
      - {name: a, type: box}
      - {name: b, type: box}
    edges:
      - {from: a, to: b}
`)
		g := l.root.byName["g"].inner
		Expect(g.byName["p"].el.Stroke.Color).To(Equal("red"))
		Expect(g.byName["q"].el.Stroke.Color).To(Equal("red"))
		Expect(*g.byName["q"].el.Stroke.Width).To(Equal(spec.Absolute(2)))
		links := 0
		for _, m := range g.nodes {
			if m.kind == lineKind && m.el.Stroke != nil && m.el.Stroke.Lines != nil {
				links++
				Expect(pointRef(m.el.From)).To(Equal("p"))
				Expect(pointRef(m.el.To)).To(Equal("q"))
			}
		}
		Expect(links).To(Equal(1))
	})
	It("reports invalid groups", func() {
		Expect(renderError(`
elements:
  - {type: graph, collapsed: [z], groups: [{members: [a]}], nodes: [{name: a, type: box}]}
`)).To(MatchError(ContainSubstring(`unknown group "z"`)))
		Expect(renderError(`
elements:
  - {type: graph, groups: [{name: p, members: [q]}, {name: q, members: [p]}], nodes: [{name: a, type: box}]}
`)).To(MatchError(ContainSubstring("contains itself")))
		Expect(renderError(`
elements:
  - {type: graph, groupLayout: x, nodes: [{name: a, type: box}]}
`)).To(MatchError(ContainSubstring("joint or nested expected")))
		Expect(renderError(`
elements:
  - {type: box, collapsed: true}
`)).To(MatchError(ContainSubstring("only possible for graphs")))
	})
})

var _ = Describe("parallel lines", func() {
	It("computes the offsets", func() {
		w := spec.Absolute(1)
		p := multiLines(&spec.Stroke{Width: &w, Lines: &spec.Lines{Widths: []float64{3, 1}}}, "")
		Expect(p.total).To(Equal(6.0))
		Expect(p.offsets).To(Equal([]float64{-1.5, 2.5}))
		p = multiLines(&spec.Stroke{Width: &w, Lines: &spec.Lines{Widths: []float64{3, 1}}}, "inner")
		Expect(p.offsets).To(Equal([]float64{-4.5, -0.5}))
		Expect(multiLines(&spec.Stroke{Width: &w}, "")).To(BeNil())
	})
	It("offsets outlines outwards", func() {
		sq := []geom.Vec{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}, {X: 0, Y: 10}}
		w := spec.Absolute(1)
		p := multiLines(&spec.Stroke{Width: &w, Lines: &spec.Lines{Widths: []float64{1, 1}}}, "outer")
		ls := p.lines(sq, true)
		Expect(math.Abs(signedArea(ls[0]))).To(BeNumerically(">", 100))
		Expect(math.Abs(signedArea(ls[1]))).To(BeNumerically(">", math.Abs(signedArea(ls[0]))))
	})
	It("cuts parallel lines at open line ends", func() {
		l := layoutOf(`
elements:
  - {name: l, type: line, from: (0;0), to: (100;0), arrow: {end: {type: open}}, stroke: {width: 1, lines: 3, spacing: 2}}
`)
		nd := l.root.byName["l"]
		ls := lineParallels(nd, multiLines(nd.el.Stroke, ""))
		Expect(ls).To(HaveLen(3))
		end := func(i int) float64 { return ls[i][len(ls[i])-1].X }
		Expect(end(0)).To(BeNumerically("<", end(1)))
		Expect(end(2)).To(BeNumerically("~", end(0), 1e-9))
	})
})
