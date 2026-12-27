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
	It("are searched where they are written", func() {
		l := layoutOf(`
styles:
  look: {fill: red, stroke: "1 black"}
  box: {fill: yellow}
types:
  node: {type: box, style: look}
components:
  card:
    styles:
      own: {fill: green}
    elements:
      - {name: a, type: node}
      - {name: b, type: box, style: own}
elements:
  - {name: top, type: node}
  - name: g
    styles:
      local: {fill: white}
      box: {fill: orange}                 # type style of the group
    types:
      special: {type: circle, fill: purple}
    elements:
      - {name: x, type: box, style: local}
      - {name: y, type: special}
      - {name: z, type: box}
      - {name: c, type: card}             # boxes of the card: the type style of the document
  - {name: w, type: box}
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
		check("box", "white", "", "g", "x")
		check("circle", "purple", "", "g", "y")
		check("box", "orange", "", "g", "z")
		check("box", "red", "black", "g", "c", "a")
		check("box", "green", "", "g", "c", "b")
		check("box", "yellow", "", "w")
	})

	It("hide the names of enclosing scopes", func() {
		l := layoutOf(`
styles:
  s: {fill: red}
types:
  t: {type: box, fill: red}
components:
  c:
    styles: {s: {fill: green}}
    types: {t: {type: circle, fill: green}}
    elements: [{name: a, type: t}, {name: b, type: box, style: s}]
elements:
  - {name: a, type: t}
  - {name: b, type: box, style: s}
  - name: g
    styles: {s: {style: s, stroke: "2 blue"}}    # based on the outer s
    types: {t: {type: t, stroke: "2 blue"}}      # based on the outer t
    elements: [{name: a, type: t}, {name: b, type: box, style: s}, {name: c, type: c}]
`)
		for _, p := range [][]string{{"a"}, {"b"}} {
			Expect(fillOf(nodeAt(l, p...))).To(Equal("red"), p[0])
		}
		for _, p := range [][]string{{"g", "a"}, {"g", "b"}} {
			Expect(fillOf(nodeAt(l, p...))).To(Equal("red"), p[1])
			Expect(nodeAt(l, p...).el.Stroke.Color).To(Equal("blue"), p[1])
		}
		Expect(nodeAt(l, "g", "a").el.Type).To(Equal("box"))
		Expect(nodeAt(l, "g", "c", "a").el.Type).To(Equal("circle"))
		for _, p := range [][]string{{"g", "c", "a"}, {"g", "c", "b"}} {
			Expect(fillOf(nodeAt(l, p...))).To(Equal("green"), p[2])
		}
		Expect(renderError("types: {t: {type: t}}\nelements: [{type: t}]")).To(MatchError(ContainSubstring(`type "t" is based on a type of its own name, but no enclosing scope defines "t"`)))
	})

	It("detect cycles", func() {
		renderError("styles: {a: {style: b}, b: {style: a}}\nelements: [{type: box, style: a}]")
	})

	It("of groups are not visible outside", func() {
		renderError("elements: [{name: g, styles: {s: {fill: red}}, elements: [{type: box}]}, {type: box, style: s}]")
	})

	It("of instances are not visible in the component", func() {
		Expect(renderError(`
components: {c: {elements: [{type: box, style: s}]}}
elements: [{name: g, styles: {s: {fill: red}}, elements: [{type: c}]}]
`)).To(MatchError(ContainSubstring(`unknown style "s"`)))
	})

	It("provide text styles", func() {
		l := layoutOf(`
styles:
  note: {text: {size: 8, color: gray, italic: true}}
  warn: {style: note, text: {color: red, style: note}}
  big: {text: {size: 20}}
elements:
  - {name: a, type: box, caption: {value: A, style: note}}
  - {name: b, type: box, caption: {value: B, style: note, size: 12}}
  - {name: c, type: box, caption: {value: C, style: warn}}
  - {name: d, type: box, text: {value: D, style: big}}
  - name: g
    restyle:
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
types:
  disc: {type: ellipse, size: [40, 20]}
elements:
  - {name: a, type: box}
  - {name: b, type: rectangle}
  - {name: c}
  - {name: l1, from: 0;0, to: 50;0}
  - {name: l2, type: connector, from: 0;10, to: 50;10}
  - {name: e, type: disc}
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

var _ = Describe("Types", func() {
	It("are built-in types, components or other types with settings and styles", func() {
		l := layoutOf(`
defaults: {fill: gray}
styles:
  look: {fill: gold, stroke: "1 black"}
  node: {stroke: "3 blue"}        # the type style of the type node
  box: {corners: 4}
  label: {text: {size: 20}}
types:
  node: {type: box, style: look, size: [60, 30]}
  warn: {type: node, fill: tomato}
  label: {type: text, anchor: w}
  card: {type: frame, scale: 2}
components:
  frame:
    elements: [{name: r, type: rect, size: [10, 10]}]
elements:
  - {name: a, type: node}
  - {name: b, type: warn, fill: white}
  - {name: t, type: label, text: x}
  - {name: c, type: card}
`)
		a, b := l.root.byName["a"], l.root.byName["b"]
		Expect(a.typ).To(Equal("box"))
		Expect(fillOf(a)).To(Equal("gold"))
		Expect(a.el.Stroke.Color).To(Equal("blue"))
		Expect(a.el.Corners).NotTo(BeEmpty())
		Expect(width(l, "a")).To(BeNumerically("~", 60, 1e-9))
		Expect(b.typ).To(Equal("box"))
		Expect(fillOf(b)).To(Equal("white"))
		Expect(b.el.Stroke.Color).To(Equal("blue"))
		// the defaults of the base type: no fill for texts
		t := l.root.byName["t"]
		Expect(t.typ).To(Equal("text"))
		Expect(t.el.Fill).To(BeNil())
		Expect(t.el.Text.Size).To(HaveValue(Equal(spec.Absolute(20))))
		Expect(t.el.Anchor).To(Equal("w"))
		Expect(width(l, "c.r")).To(BeNumerically("~", 20, 1e-9))
	})

	DescribeTable("report invalid definitions",
		func(src, msg string) {
			Expect(renderError(src)).To(MatchError(ContainSubstring(msg)))
		},
		Entry("style with type", "styles: {s: {type: box}}\nelements: [{style: s}]", `style "s" sets the type "box": a style only sets the look, types are defined in types`),
		Entry("style spec with type", "elements: [{type: box, style: [{type: circle}]}]", "a style only sets the look"),
		Entry("type without base", "types: {t: {fill: red}}\nelements: [{type: t}]", `type "t": the type it is based on is missing`),
		Entry("unknown base", "types: {t: {type: nosuch}}\nelements: [{type: t}]", `unknown element type "nosuch"`),
		Entry("built-in name", "types: {box: {type: rect}}\nelements: [{type: box}]", `type "box": the name is a built-in element type`),
		Entry("component name", "components: {c: {elements: [{type: box}]}}\ntypes: {c: {type: box}}\nelements: [{type: c}]", `type "c": the name is a component`),
		Entry("cycle", "types: {p: {type: q}, q: {type: p}}\nelements: [{type: p}]", "refer to each other"),
	)
})

var _ = Describe("Restyle", func() {
	const src = `
styles:
  look: {fill: red}
  label: {text: {size: 10}}
types:
  node: {type: box, style: look}
components:
  themed:
    elements:
      - {name: a, type: node}
      - {name: b, type: box, caption: {value: B, style: label}}
      - {name: inner, type: deep}
  own:
    types: {ownNode: {type: box, fill: gray}}
    elements: [{name: a, type: ownNode}]
  deep:
    elements: [{name: x, type: node}]
%s
elements:
  - name: g
    %s
    elements:
      - {name: t, type: themed}
      - {name: o, type: own}
      - {name: n, type: node}
  - {name: out, type: node}
`
	render := func(doc, group string) *layout {
		return layoutOf(fmt.Sprintf(src, doc, group))
	}

	It("changes styles and types through instances", func() {
		l := render("", "restyle: {node: {fill: green}, look: {stroke: \"2 blue\"}, box: {corners: 4}, label: {text: {size: 20}}}")
		Expect(fillOf(nodeAt(l, "g", "t", "a"))).To(Equal("green"))
		Expect(nodeAt(l, "g", "t", "a").el.Stroke.Color).To(Equal("blue"))
		Expect(fillOf(nodeAt(l, "g", "t", "inner", "x"))).To(Equal("green"))
		Expect(fillOf(nodeAt(l, "g", "n"))).To(Equal("green"))
		Expect(nodeAt(l, "g", "t", "b").el.Corners).NotTo(BeEmpty())
		Expect(nodeAt(l, "g", "t", "b").el.Caption.Size).To(HaveValue(Equal(spec.Absolute(20))))
		// own types are not changed, outside nothing is changed
		Expect(fillOf(nodeAt(l, "g", "o", "a"))).To(Equal("gray"))
		Expect(fillOf(nodeAt(l, "out"))).To(Equal("red"))
		Expect(nodeAt(l, "out").el.Stroke).To(BeNil())
	})

	It("changes elements given by their path, overriding their settings", func() {
		l := render("restyle: {.g.t.inner.x: {fill: gold}, .out: {fill: white}}", "restyle: {node: {fill: green}, .t.a: {fill: navy, restyle: {node: {fill: pink}}}, .o: {restyle: {.a: {fill: black}}}}")
		Expect(fillOf(nodeAt(l, "g", "t", "a"))).To(Equal("navy"))
		Expect(fillOf(nodeAt(l, "g", "t", "inner", "x"))).To(Equal("gold"))
		Expect(fillOf(nodeAt(l, "g", "o", "a"))).To(Equal("black"))
		Expect(fillOf(nodeAt(l, "g", "n"))).To(Equal("green"))
		Expect(fillOf(nodeAt(l, "out"))).To(Equal("white"))
	})

	It("applies inner restyles after outer ones", func() {
		l := render("restyle: {node: {fill: green, stroke: \"3 blue\"}}", "restyle: {node: {fill: white}}")
		Expect(fillOf(nodeAt(l, "g", "n"))).To(Equal("white"))
		Expect(nodeAt(l, "g", "n").el.Stroke.Color).To(Equal("blue"))
		Expect(fillOf(nodeAt(l, "out"))).To(Equal("green"))
	})

	It("changes inner definitions of the same name only by paths", func() {
		l := layoutOf(`
types:
  node: {type: box, fill: red}
components:
  card:
    types: {node: {type: circle, fill: white}}  # a type of its own of the same name
    elements: [{name: a, type: node}]
elements:
  - {name: c1, type: card, restyle: {node: {fill: green}}}
  - {name: c2, type: card}
  - {name: n, type: node}
restyle:
  .c2: {restyle: {node: {fill: gold}}}   # node of the component card
`)
		Expect(fillOf(nodeAt(l, "c1", "a"))).To(Equal("white"))
		Expect(fillOf(nodeAt(l, "c2", "a"))).To(Equal("gold"))
		Expect(fillOf(nodeAt(l, "n"))).To(Equal("red"))
	})

	DescribeTable("reports errors",
		func(doc, group, msg string) {
			Expect(renderError(fmt.Sprintf(src, doc, group))).To(MatchError(ContainSubstring(msg)))
		},
		Entry("unknown name", "", "restyle: {nosuch: {fill: red}}", `restyle "nosuch": unknown style or type`),
		Entry("type", "", "restyle: {node: {type: circle}}", `restyle "node": the settings set the type "circle": types cannot be changed`),
		Entry("unknown path", "restyle: {.g.nosuch: {fill: red}}", "", `restyle ".g.nosuch": no element with this path`),
		Entry("invalid path", "restyle: {.g..t: {fill: red}}", "", `invalid path`),
	)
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
