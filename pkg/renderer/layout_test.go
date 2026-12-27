package renderer

import (
	"fmt"
	"math"
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

func (n *node) toWorldCenter() geom.Vec { return n.frame().Apply(n.lc) }

// nodeAt returns a nested node by its path of names.
func nodeAt(l *layout, path ...string) *node {
	s := l.root
	var n *node
	for i, p := range path {
		n = s.byName[p]
		ExpectWithOffset(1, n).NotTo(BeNil(), strings.Join(path[:i+1], "."))
		s = n.inner
	}
	return n
}

// fillOf returns the fill color of a node.
func fillOf(n *node) string {
	if n.el.Fill == nil {
		return ""
	}
	return n.el.Fill.Color
}

var _ = Describe("Corners", func() {
	It("use sizes relative to the edges", func() {
		l := layoutOf(`
elements:
  - {name: a, size: [100, 60], corners: {which: [ne], size: [10, 25%]}}
  - {name: b, size: [100, 60], corners: {which: [sw], size: {before: 50%, after: 5}}}
`)
		// ne: 10 along the top edge, 25% of the right edge (15)
		Expect(l.root.byName["a"].outline.D()).To(ContainSubstring("L 40 -30 L 50 -15"))
		// sw: before is the bottom edge (50% of 100, limited to half the edge), after the left edge
		Expect(l.root.byName["b"].outline.D()).To(ContainSubstring("L 0 30 L -50 25"))
	})
})

var _ = Describe("Around", func() {
	It("encloses elements and points", func() {
		l := layoutOf(`
components:
  d:
    elements: [{size: [10, 10], stroke: none}]
elements:
  - {name: a, size: [20, 20], at: 0;0, stroke: none}
  - {name: b, size: [20, 20], at: 100;0, stroke: none}
  - {name: f, type: rect, around: [a, b], gap: 5}
  - {name: c, type: circle, around: [a], gap: [0, 0]}
  - {name: i, type: d, around: [a, b], gap: [0, 10]}
  - {name: p, type: rect, around: [0;0, 10;20]}
`)
		f := l.root.byName["f"]
		Expect(f.w).To(BeNumerically("~", 130, 1e-6))
		Expect(f.h).To(BeNumerically("~", 30, 1e-6))
		Expect(f.center).To(BeNear(geom.Vec{X: 50}))
		Expect(l.root.byName["c"].w).To(BeNumerically("~", 20*math.Sqrt2, 0.05))
		// instance of size 10x10 scaled to cover 120x40
		i := l.root.byName["i"]
		Expect(i.scale).To(BeNumerically("~", 12, 1e-6))
		Expect(i.toWorldCenter()).To(BeNear(geom.Vec{X: 50}))
		p := l.root.byName["p"]
		Expect(p.w).To(BeNumerically("~", 10, 1e-6))
		Expect(p.h).To(BeNumerically("~", 20, 1e-6))
	})
})

var _ = Describe("Labels", func() {
	It("are placed at the centroid of shapes", func() {
		l := layoutOf(`
elements:
  - {name: t, type: triangle, size: [60, 60], text: x}
`)
		t := l.root.byName["t"]
		lb := Must(t.label(geom.Identity(), true))
		// the triangle is placed by its centroid (default anchor): the label
		// lies on the origin, 1/6 of the height below the box center
		Expect(lb.x.T).To(BeNear(geom.Vec{}))
		Expect(lb.x.T.Sub(MustWithOffset(0, R(t.anchor("c"))))).To(BeNear(geom.Vec{Y: 10}))
	})
})

const card = `
components:
  card:
    elements:
      - {name: back, at: 5;-5, layer: {parent: -1}}
      - {name: front, at: 0;0}
`

var _ = Describe("Drawing order", func() {
	It("follows layers, above and below", func() {
		s := renderString(card + `
elements:
  - {name: a}
  - {name: k, type: card}
  - {name: bar, below: k.front}
  - {name: top, layer: 1}
  - {name: z}
  - {name: under, below: a}
`)
		last := -1
		for _, id := range []string{"k.back", "under", "a", "bar", "k.front", "z", "top"} {
			i := strings.Index(s, `id="`+id+`"`)
			Expect(i).To(BeNumerically(">=", 0), id+" not found")
			Expect(i).To(BeNumerically(">", last), id+" drawn too early")
			last = i
		}
	})

	expectOrder := func(s string, ids ...string) {
		last := -1
		for _, id := range ids {
			i := strings.Index(s, `id="`+id+`"`)
			ExpectWithOffset(1, i).To(BeNumerically(">=", 0), id+" not found")
			ExpectWithOffset(1, i).To(BeNumerically(">", last), id+" drawn too early")
			last = i
		}
	}

	It("refers to elements of enclosing scopes", func() {
		s := renderString(`
elements:
  - {name: a}
  - name: g
    elements:
      - {name: x, at: 0;0}
      - {name: under, at: 10;0, below: a}
`)
		expectOrder(s, "g.under", "a", "g.x")
	})

	It("refers to elements given by elementref parameters", func() {
		s := renderString(`
components:
  marker:
    params: {target: {type: elementref}}
    elements:
      - {name: dot, type: circle, radius: 3, at: 0;0, above: target}
      - {name: halo, type: circle, radius: 9, at: 0;0, below: target}
elements:
  - {name: a}
  - {name: b}
  - {name: m, type: marker, params: {target: a}}
`)
		expectOrder(s, "m.halo", "a", "m.dot", "b")
	})

	DescribeTable("reports errors",
		func(src string) {
			renderError(src)
		},
		Entry(nil, card+"elements: [{name: k, type: card, group: closed}, {below: k.front}]"),
		Entry(nil, "elements: [{name: a}, {name: g, group: closed, elements: [{below: a}]}]"),
		Entry(nil, card+"elements: [{name: k, type: card, opacity: 0.5}, {below: k.front}]"),
		Entry(nil, card+"elements: [{name: k, type: card, opacity: 0.5, group: open}]"),
		Entry(nil, "elements: [{name: a, above: b}, {name: b, above: a}]"),
		Entry(nil, "elements: [{name: a, above: x}]"),
		Entry(nil, "elements: [{name: a, above: a}]"),
	)
})

var _ = Describe("Flow", func() {
	It("uses the bounding boxes of the outlines", func() {
		l := layoutOf(`
gap: 10
elements:
  - {name: a, type: triangle, apex: 1, size: [60, 40], at: 0;0, anchor: c}
  - {name: b, type: triangle, apex: 1, size: [60, 40]}
  - {name: c, type: rect, size: [40, 20], rotate: 90}
  - {name: d, type: rect, size: [20, 20], anchor: sw}
`)
		// b: left side of its box 10 right of the right side of a's box
		Expect(user(l, "b", "v3")).To(BeNear(geom.Vec{X: 40, Y: -20}))
		// c: rotated, its box is 20 wide and starts at 110
		p := l.root.byName["c"].center
		Expect(geom.Vec{X: p.X, Y: -p.Y}).To(BeNear(geom.Vec{X: 120}))
		// d: explicit anchor put onto the middle of the right side of c's box plus gap
		Expect(user(l, "d", "sw")).To(BeNear(geom.Vec{X: 140}))
	})
})

var _ = Describe("Captions", func() {
	var l *layout
	box := func(name string) geom.Rect {
		lb := MustWithOffset(1, R(l.root.byName[name].caption(geom.Identity(), true)))
		var r geom.Rect
		for _, p := range lb.corners() {
			r.Add(geom.Vec{X: p.X, Y: -p.Y})
		}
		return r
	}

	BeforeEach(func() {
		l = layoutOf(`
styles:
  small: {caption: {size: 8, color: navy}}
elements:
  - {name: a, type: box, size: [80, 50], at: 0;0, caption: below}
  - {name: b, type: box, size: [80, 50], at: 200;0, rotate: 90, style: small, caption: {value: right, position: e, gap: 10}}
  - {name: g, at: 0;-200, elements: [{type: box, size: [40, 40], caption: inner}], caption: group}
  - {name: l, type: line, from: 0;100, to: 100;100, caption: {value: line, position: n}}
`)
	})

	It("are placed outside of the bounding box", func() {
		r := box("a")
		Expect(r.Max.Y).To(BeNumerically("~", -29, 1e-6))
		Expect((r.Min.X + r.Max.X) / 2).To(BeNumerically("~", 0, 1e-6))
		// rotated: the box of b is 50 wide, the caption starts 10 right of it
		// (and the side leading)
		Expect(box("b").Min.X).To(BeNumerically("~", 225+10+8*sideLeading, 1e-6))
		Expect(box("l").Min.Y).To(BeNumerically("~", 104, 1e-6))
	})

	It("take styles", func() {
		fs := l.root.byName["b"].el.Caption
		Expect(fs.Color).To(Equal("navy"))
		Expect(fs.Size).To(HaveValue(Equal(spec.Absolute(8))))
	})

	It("of groups are placed below the captions of their elements", func() {
		g := l.root.byName["g"]
		ib := Must(g.inner.nodes[0].caption(g.frame(), true))
		innerBottom := math.Inf(1)
		for _, p := range ib.corners() {
			innerBottom = math.Min(innerBottom, -p.Y)
		}
		Expect(box("g").Max.Y).To(BeNumerically("<=", innerBottom-4+1e-6))
	})

	It("reject invalid positions", func() {
		renderError("elements: [{type: box, caption: {value: x, position: center}}]")
	})
})

var _ = Describe("Styles", func() {
	It("are scoped", func() {
		l := layoutOf(`
styles:
  node: {type: box, fill: red, stroke: "1 black"}
  box: {fill: yellow}
components:
  card:
    styleScope: dynamic
    styles:
      node: {style: node, fill: green}      # extends the outer node
    elements:
      - {name: a, style: node}
      - {name: b, style: special}            # found at the instance
elements:
  - {name: top, style: node}
  - name: g
    styles:
      node: {style: node, stroke: "2 blue"} # extends and overrides
      special: {type: circle, fill: purple}
    elements:
      - {name: x, style: node}
      - name: h
        styles: {node: {fill: white}}       # hides without extending
        elements: [{name: y, style: node}]
      - {name: c, type: card}
  - {name: z, type: box}
`)
		check := func(typ, fill, stroke string, path ...string) {
			e := nodeAt(l, path...).el
			name := strings.Join(path, ".")
			if typ != "" {
				ExpectWithOffset(1, e.Type).To(Equal(typ), name)
			}
			ExpectWithOffset(1, e.Fill).NotTo(BeNil(), name)
			ExpectWithOffset(1, e.Fill.Color).To(Equal(fill), name)
			if stroke != "" {
				ExpectWithOffset(1, e.Stroke).NotTo(BeNil(), name)
				ExpectWithOffset(1, e.Stroke.Color).To(Equal(stroke), name)
			}
		}
		check("box", "red", "black", "top")
		check("box", "red", "blue", "g", "x")
		check("", "white", "", "g", "h", "y")
		check("box", "green", "blue", "g", "c", "a")
		check("circle", "purple", "", "g", "c", "b")
		check("box", "yellow", "", "z")
	})

	It("detect cycles", func() {
		renderError("styles: {a: {style: b}, b: {style: a}}\nelements: [{type: box, style: a}]")
	})

	It("of groups are not visible outside", func() {
		renderError("elements: [{name: g, styles: {s: {fill: red}}, elements: [{type: box}]}, {type: box, style: s}]")
	})

	const scopeSrc = `
%s
styles:
  node: {type: box, fill: red}
components:
  dyn:
    %s
    elements: [{name: a, style: node}]
  fixed:
    styleScope: static
    styles: {node: {style: node, stroke: "2 blue"}}
    elements: [{name: a, style: node}]
elements:
  - name: g
    styles: {node: {fill: green}}
    elements:
      - {name: d, type: dyn}
      - {name: f, type: fixed}
`

	DescribeTable("use the static or dynamic scope in components",
		func(doc, def, dyn string) {
			l := layoutOf(fmt.Sprintf(scopeSrc, doc, def))
			Expect(fillOf(nodeAt(l, "g", "d", "a"))).To(Equal(dyn))
			f := nodeAt(l, "g", "f", "a").el
			Expect(f.Fill.Color).To(Equal("red"))
			Expect(f.Stroke).NotTo(BeNil())
			Expect(f.Stroke.Color).To(Equal("blue"))
		},
		Entry("default", "", "", "red"),
		Entry("document dynamic", "styleScope: dynamic", "", "green"),
		Entry("document static", "styleScope: static", "", "red"),
		Entry("component dynamic", "styleScope: static", "styleScope: dynamic", "green"),
		Entry("component static", "styleScope: dynamic", "styleScope: static", "red"),
	)

	It("reject invalid style scopes", func() {
		renderError("components: {d: {styleScope: lexical, elements: [{type: box}]}}\nelements: [{type: d}]")
	})

	It("provide text styles", func() {
		l := layoutOf(`
styles:
  note: {type: text, text: {size: 8, color: gray, italic: true}}
  warn: {style: note, text: {color: red, style: note}}
  big: {text: {size: 20}}
elements:
  - {name: a, type: box, caption: {value: A, style: note}}
  - {name: b, type: box, caption: {value: B, style: note, size: 12}}
  - {name: c, type: box, caption: {value: C, style: warn}}
  - {name: d, type: box, text: {value: D, style: big}}
  - name: g
    styles:
      note: {text: {size: 30}}
    elements:
      - {name: e, type: box, caption: {value: E, style: note}}
`)
		check := func(tx *spec.Text, size float64, color string) {
			ExpectWithOffset(1, tx).NotTo(BeNil())
			ExpectWithOffset(1, tx.Size).To(HaveValue(Equal(spec.Absolute(size))))
			ExpectWithOffset(1, tx.Color).To(Equal(color))
			ExpectWithOffset(1, tx.Style).To(BeEmpty())
		}
		check(l.root.byName["a"].el.Caption, 8, "gray")
		check(l.root.byName["b"].el.Caption, 12, "gray")
		check(l.root.byName["c"].el.Caption, 8, "red")
		check(l.root.byName["d"].el.Text, 20, "")
		Expect(l.root.byName["a"].el.Caption.Italic).To(HaveValue(BeTrue()))
		// inner style scope
		Expect(nodeAt(l, "g", "e").el.Caption.Size).To(HaveValue(Equal(spec.Absolute(30))))
		Expect(renderError(`elements: [{type: box, caption: {value: x, style: nosuch}}]`)).To(MatchError(ContainSubstring(`caption: unknown style "nosuch"`)))
	})

	It("apply type styles for the effective type and its aliases", func() {
		l := layoutOf(`
styles:
  rect: {fill: gold}
  box: {fill: aliceblue}
  line: {stroke: "2 seagreen"}
  oval: {fill: mistyrose}
  disc: {type: ellipse, size: [40, 20]}
elements:
  - {name: a, type: box}
  - {name: b, type: rectangle}
  - {name: c}
  - {name: l1, from: 0;0, to: 50;0}
  - {name: l2, type: connector, from: 0;10, to: 50;10}
  - {name: e, style: disc}
  - name: g
    styles:
      rectangle: {fill: white}
    elements:
      - {name: x, type: box}
`)
		for name, want := range map[string]string{"a": "aliceblue", "b": "gold", "c": "gold", "e": "mistyrose"} {
			Expect(fillOf(l.root.byName[name])).To(Equal(want), name)
		}
		for _, name := range []string{"l1", "l2"} {
			s := l.root.byName[name].el.Stroke
			Expect(s).NotTo(BeNil(), name)
			Expect(s.Color).To(Equal("seagreen"), name)
		}
		// inner scope wins, also with an alias name
		Expect(fillOf(nodeAt(l, "g", "x"))).To(Equal("white"))
	})
})

var _ = Describe("Groups", func() {
	It("allow references to elements outside", func() {
		l := layoutOf(`
components:
  card:
    elements:
      - name: body                 # refers to a later element
        elements:
          - {name: x, type: box, size: [40, 20], anchor: nw, at: head.sw - (0;10)}
          - name: inner
            elements: [{name: y, type: box, size: [40, 20], anchor: w, at: x.e + (10;0)}]
      - {name: head, type: box, size: [100, 30], at: 0;0}
elements:
  - {name: c, type: card, at: 200;0}
`)
		body := nodeAt(l, "c", "body")
		Expect(body.outward).NotTo(BeEmpty(), "positioned by content")
		Expect(body.center).To(Equal(geom.Vec{}))
		p := Must(body.inner.byName["x"].anchor("nw"))
		Expect(body.frame().Apply(p)).To(BeNear(geom.Vec{X: -50, Y: 25}))
		inner := body.inner.byName["inner"]
		p = Must(inner.inner.byName["y"].anchor("w"))
		Expect(inner.frame().Apply(body.frame().Apply(p))).To(BeNear(geom.Vec{X: 0, Y: 35}))
	})

	DescribeTable("report invalid outward references",
		func(src, want string) {
			Expect(renderError(src)).To(MatchError(ContainSubstring(want)))
		},
		Entry("placed group", `elements:
  - {name: a, type: box}
  - {name: g, at: 0;0, elements: [{name: x, type: box, at: a.s}]}
`, `line 3:19: element "g": at not possible: the group is positioned by its content, because element "g.x" refers to element "a"`),
		Entry("own content", `elements:
  - {name: a, type: box, at: g.s}
  - {name: g, elements: [{name: x, type: box, at: a.s}]}
`, `element "g": cyclic position dependency: the element depends on its own content`),
		Entry("component boundary", `components:
  d:
    elements: [{name: x, type: box, at: a.s}]
elements:
  - {name: a, type: box}
  - {name: i, type: d}
`, `element "i.x": at: unknown element "a"`),
	)
})

var _ = Describe("Upright elements", func() {
	const src = `
components:
  d:
    elements:
      - {name: a, type: box, size: [40, 20]}
      - name: g
        rotate: 30
        at: 50;0
        elements:
          - {name: u, type: box, size: [20, 10], at: 20;0, upright: true}
          - {name: v, type: box, size: [20, 10], at: 20;0, upright: true, rotate: 15}
          - {name: w, type: box, size: [20, 10], at: 20;0}
          - {name: n, type: point, at: u.n}
elements:
  - {name: i, type: d, rotate: %d}
`
	var ref *node

	BeforeEach(func() {
		ref = nodeAt(layoutOf(fmt.Sprintf(src, 0)), "i", "g")
	})

	DescribeTable("keep their orientation, the layout does not change",
		func(rot int) {
			g := nodeAt(layoutOf(fmt.Sprintf(src, rot)), "i", "g")
			// drawn orientation relative to the canvas
			for name, want := range map[string]float64{"u": 0, "v": 15, "w": 30 + float64(rot)} {
				Expect(g.inner.byName[name].drawXform().Rot).To(BeNumerically("~", want, 1e-9), name)
			}
			// the layout does not depend on the rotation of the instance
			u, n := g.inner.byName["u"], g.inner.byName["n"]
			Expect(n.center).To(BeNear(ref.inner.byName["n"].center))
			Expect(g.w).To(Equal(ref.w))
			Expect(g.h).To(Equal(ref.h))
			// anchors rotate with the group (orientation of the component)
			Expect(n.center).To(BeNear(geom.Vec{X: 20, Y: -5}))
			// the drawn center is the laid out one
			Expect(u.drawXform().Apply(u.lc)).To(BeNear(u.xform().Apply(u.lc)))
		},
		Entry(nil, 0),
		Entry(nil, 45),
		Entry(nil, 160),
	)
})

var _ = Describe("Compass anchors", func() {
	var l *layout
	at := func(name, anchor string) geom.Vec { return user(l, name, anchor) }

	BeforeEach(func() {
		l = layoutOf(`
elements:
  - {name: r, type: box, size: [80, 40], at: 0;0}
  - {name: f, type: box, size: [80, 40], at: 0;0, compass: fixed}
  - {name: a, type: box, size: [80, 40], at: 0;0, rotate: 30}
  - {name: b, type: box, size: [80, 40], at: 0;0, rotate: 30, compass: fixed}
  - {name: c, type: box, size: [80, 40], rotate: 30, compass: fixed, anchor: s, at: 200;0}
  - {name: e, type: ellipse, size: [80, 40], at: 0;0, rotate: 90, compass: fixed}
`)
	})

	It("are the same for unrotated elements", func() {
		for _, a := range []string{"n", "ne", "e", "se", "s", "sw", "w", "nw", "@30"} {
			Expect(at("f", a)).To(BeNear(at("r", a)), a)
		}
	})

	It("refer to the canvas for fixed compasses", func() {
		// the top corner of the rotated box: the corner (40;20) rotated by 30°
		s, c := math.Sincos(30 * math.Pi / 180)
		Expect(at("b", "n")).To(BeNear(geom.Vec{X: 40*c - 20*s, Y: 40*s + 20*c}))
		Expect(at("a", "n")).NotTo(BeNear(at("b", "n")))
		// own anchor: the lowest point is put onto at
		Expect(at("c", "s")).To(BeNear(geom.Vec{X: 200}))
		// a vertical ellipse: n is its top
		Expect(at("e", "n")).To(BeNear(geom.Vec{Y: 40}))
	})

	It("reject invalid compass modes", func() {
		renderError("elements: [{type: box, compass: north}]")
	})
})

var _ = Describe("Resizable elements", func() {
	It("keep or change their size with enclosing scalings", func() {
		l := layoutOf(`
elements:
  - name: g
    scale: 2
    rotate: 30
    elements:
      - {name: t, type: text, text: T, at: "(10;0)"}
      - {name: u, type: text, text: U, at: "(10;0)", resizable: true}
      - {name: b, type: box, size: [10, 10], at: "(0;10)"}
      - {name: k, type: box, size: [10, 10], at: "(0;10)", resizable: false, scale: 1.5}
`)
		g := l.root.byName["g"]
		for name, want := range map[string]float64{"t": 1, "u": 2, "b": 2, "k": 1.5} {
			n := g.inner.byName[name]
			x := n.drawXform()
			Expect(x.S).To(BeNumerically("~", want, 1e-9), name+": drawn scale")
			// the position (local center) moves with the group
			Expect(x.Apply(n.lc)).To(BeNear(g.drawXform().Apply(n.frame().Apply(n.lc))), name)
		}
	})

	It("are not possible for lines", func() {
		Expect(renderError(`elements: [{type: line, from: 0;0, to: 10;0, resizable: false}]`)).To(MatchError(ContainSubstring("resizable: false is not possible for lines")))
	})
})

var _ = Describe("default reference point", func() {
	It("is the centroid for placement and references without anchor", func() {
		l := layoutOf(`
elements:
  - {name: t, type: triangle, size: [60, 60], at: (100;100)}
  - {name: p, type: point, at: t}
  - {name: q, type: point, at: t.c}
`)
		Expect(pointOf(l, "t.centroid")).To(BeNear(geom.Vec{X: 100, Y: 100}))
		Expect(pointOf(l, "p")).To(BeNear(geom.Vec{X: 100, Y: 100}))
		// c stays the center of the box: 1/6 of the height above the centroid
		Expect(pointOf(l, "q")).To(BeNear(geom.Vec{X: 100, Y: 110}))
	})
	It("is the centroid for align, the box center for table cells", func() {
		l := layoutOf(`
elements:
  - {name: a, type: align, gap: {x: 10}, elements: [{name: t, type: triangle, size: 60}, {name: s, type: square, size: 20}]}
  - {name: b, type: table, rows: [[{name: t, type: triangle, size: 60}, {name: s, type: square, size: 20}]]}
`)
		Expect(pointOf(l, "a.t.centroid").Y).To(BeNumerically("~", pointOf(l, "a.s.c").Y, 1e-6))
		Expect(pointOf(l, "b.t.c").Y).To(BeNumerically("~", pointOf(l, "b.s.c").Y, 1e-6))
	})
})
