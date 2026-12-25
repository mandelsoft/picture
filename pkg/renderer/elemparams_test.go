package renderer

import (
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

const notes = `
components:
  note:
    params:
      target: {type: elementref}
      text: {type: string, default: note}
    elements:
      - {name: box, type: box, size: [40, 20], text: "${text}"}
      - {name: l, type: arrow, from: box.*, to: target.*}
      - {name: m, type: line, from: box.s, to: "${target}.n"}
  wrap:
    params: {t: {type: elementref}}
    elements:
      - {name: n, type: note, params: {target: t}}
  multi:
    params: {targets: {type: elementrefs}, icon: {type: element, default: circle}}
    elements:
      - {use: "${icon}", name: icon, radius: 5}
      - repeat: {var: t, index: k, values: "${targets}"}
        elements:
          - {name: "l${k}", type: line, from: icon.c, to: "${t}.c"}
  frame:
    params: {content: {type: element}, extra: {type: elements, default: []}}
    elements:
      - {name: head, type: box, size: [60, 20]}
      - {use: "${content}", name: c}
      - {name: tail, type: point, at: c.e}
      - "${extra}"
  outer:
    params: {inner: {type: element}}
    elements:
      - {name: f, type: frame, params: {content: "${inner}"}}
`

// canvas returns the canvas coordinates of a point of a node's scope.
func canvas(n *node, p geom.Vec) geom.Vec {
	return n.scope.drawXform().Apply(p)
}

func anchorOn(l *layout, path ...string) func(anchor string) geom.Vec {
	n := nodeAt(l, path...)
	return func(anchor string) geom.Vec {
		p := MustWithOffset(1, R(n.anchor(anchor)))
		return canvas(n, p)
	}
}

var _ = Describe("Element references", func() {
	It("refer to elements outside of the component", func() {
		l := layoutOf(notes + `
elements:
  - {name: a, type: box, size: [30, 30], at: "(200;100)"}
  - {name: n, type: note, at: "(0;0)", rotate: 30, scale: 1.5, params: {target: a}}
`)
		a := anchorOn(l, "a")
		m := nodeAt(l, "n", "m")
		Expect(canvas(m, m.pts[1])).To(BeNear(a("n")))
		Expect(canvas(m, m.pts[0])).To(BeNear(anchorOn(l, "n", "box")("s")))
		// clip mode: the arrow ends on the border of a
		ln := nodeAt(l, "n", "l")
		Expect(canvas(ln, ln.pts[1]).X).To(BeNumerically("~", a("w").X, 1e-6))
		// the lines do not count for the size of the instance
		Expect(l.root.byName["n"].w).To(BeNumerically("<", 50))
	})

	It("are passed on to nested instances and found in groups", func() {
		l := layoutOf(notes + `
elements:
  - name: g
    elements:
      - {name: b, type: circle, radius: 10, at: "(100;-50)"}
      - {name: w, type: wrap, at: "(0;0)", params: {t: b}}
`)
		m := nodeAt(l, "g", "w", "n", "m")
		Expect(canvas(m, m.pts[1])).To(BeNear(anchorOn(l, "g", "b")("n")))
	})

	It("refer to nested elements and take lists", func() {
		l := layoutOf(notes + `
elements:
  - {name: a, type: box, size: [10, 10], at: "(100;0)"}
  - {name: c, type: note, at: "(0;100)", params: {target: a}}
  - {name: k, type: multi, at: "(-100;0)", params: {targets: [a, c.box], icon: Diamond}}
`)
		Expect(nodeAt(l, "k", "icon").typ).To(Equal("diamond"))
		l0, l1 := nodeAt(l, "k", "l0"), nodeAt(l, "k", "l1")
		Expect(canvas(l0, l0.pts[1])).To(BeNear(anchorOn(l, "a")("c")))
		Expect(canvas(l1, l1.pts[1])).To(BeNear(anchorOn(l, "c", "box")("c")))
	})

	It("position shapes and lines depending on them", func() {
		l := layoutOf(`
components:
  d:
    params: {t: {type: elementref}}
    elements:
      - {name: b, type: box, size: [10, 10], anchor: s, at: t.n + (0;5)}
      - {name: k, type: line, from: b.n, to: 0;50}
elements:
  - {name: a, type: box, at: "(100;0)"}
  - {name: i, type: d, at: "(0;-100)", params: {t: a}}
`)
		b := anchorOn(l, "i", "b")
		Expect(b("s")).To(BeNear(anchorOn(l, "a")("n").Add(geom.Vec{Y: -5})))
		k := nodeAt(l, "i", "k")
		Expect(canvas(k, k.pts[0])).To(BeNear(b("n")))
	})

	It("render", func() {
		s := renderString(notes + `
elements:
  - {name: a, type: box}
  - {name: n, type: note, at: "(0;-80)", params: {target: a}}
`)
		Expect(wellFormed([]byte(s))).To(Succeed())
		Expect(s).To(ContainSubstring(`id="n.l"`))
	})
})

var _ = Describe("Element specifications as parameters", func() {
	It("evaluate their points at the call site", func() {
		l := layoutOf(notes + `
elements:
  - {name: a, type: box, size: [20, 20], at: "(300;0)"}
  - name: f
    type: frame
    at: "(0;0)"
    rotate: 90
    params:
      content: {type: circle, radius: 5, anchor: w, at: a.e + (10;0)}
      extra: [{type: line, from: a.n, to: "(300;100)"}]
`)
		// a.e + (10;0) in the coordinates of the call site
		Expect(anchorOn(l, "f", "c")("w")).To(BeNear(anchorOn(l, "a")("e").Add(geom.Vec{X: 10})))
		// references in the component to the inserted element
		Expect(anchorOn(l, "f", "tail")("c")).To(BeNear(anchorOn(l, "f", "c")("e")))
		ln := nodeAt(l, "f").inner.nodes[3]
		Expect(canvas(ln, ln.pts[1])).To(BeNear(geom.Vec{X: 300, Y: -100}))
		// the inserted elements do not count for the size
		Expect(nodeAt(l, "f").h).To(BeNumerically("<", 70))
	})

	It("keep the fields given by the component", func() {
		l := layoutOf(`
components:
  d:
    params: {e: {type: element}}
    elements:
      - {name: h, type: box, size: [40, 20]}
      - {use: "${e}", name: x, anchor: w, at: h.e}
elements:
  - {name: a, type: box, at: "(300;0)"}
  - {name: i, type: d, at: "(0;0)", params: {e: {type: circle, radius: 4, at: a.e}}}
`)
		Expect(anchorOn(l, "i", "x")("w")).To(BeNear(anchorOn(l, "i", "h")("e")))
	})

	It("are evaluated at the original call site when passed on", func() {
		l := layoutOf(notes + `
elements:
  - {name: a, type: box, size: [20, 20], at: "(300;0)"}
  - {name: o, type: outer, at: "(0;0)", scale: 2, params: {inner: {type: point, at: a.s}}}
`)
		Expect(anchorOn(l, "o", "f", "c")("c")).To(BeNear(anchorOn(l, "a")("s")))
	})

	It("take element types and components by name", func() {
		l := layoutOf(`
components:
  frame:
    params: {content: {type: element}, extra: {type: elements, default: []}}
    elements: [{use: "${content}", name: c}, "${extra}"]
  plain:
    elements: [{type: box}]
elements:
  - {name: f, type: frame, params: {content: square, extra: [Star, plain]}}
`)
		f := nodeAt(l, "f")
		Expect(f.inner.byName["c"].typ).To(Equal("square"))
		Expect(f.inner.nodes[1].typ).To(Equal("star"))
		Expect(f.inner.nodes[2].def).To(Equal("plain"))
	})
})

var _ = Describe("Element parameters", func() {
	DescribeTable("report errors",
		func(src, want string) {
			if !strings.HasPrefix(src, "components:") {
				src = notes + src
			}
			Expect(renderError(src)).To(MatchError(ContainSubstring(want)))
		},
		Entry("unknown", "elements: [{type: note, params: {target: nosuch}}]", `parameter target: unknown element "nosuch"`),
		Entry("unknown in list", "elements: [{name: a}, {type: multi, params: {targets: [a, x.y]}}]", `unknown element "x.y"`),
		Entry("no nested element", "elements: [{name: a}, {type: note, params: {target: a.b}}]", `has no element "b"`),
		Entry("invalid name", "elements: [{name: a}, {type: note, params: {target: a.n + (1;2)}}]", `invalid element name`),
		Entry("itself", "elements: [{name: h, type: note, params: {target: h}}]", `refers to itself`),
		Entry("no name", "elements: [{type: note, params: {target: {type: box}}}]", `parameter target: element name expected`),
		Entry("element name for element", "elements: [{name: a}, {type: frame, params: {content: a}}]", `unknown element type or component "a" (use a parameter of type elementref to refer to element "a")`),
		Entry("unknown type", "elements: [{type: frame, params: {content: nosuch}}]", `unknown element type or component "nosuch"`),
		Entry("use", `components:
  bad:
    params: {t: {type: elementref}}
    elements: [{use: "${t}"}]
elements: [{name: a}, {type: bad, params: {t: a}}]`, `use: element specification expected, found "t"`),
		Entry("name clash", `components:
  bad:
    params: {t: {type: elementref}}
    elements: [{name: t}]
elements: [{name: a}, {type: bad, params: {t: a}}]`, `the name is used by an element parameter`),
		Entry("unknown at call site", "elements: [{type: frame, params: {content: {type: point, at: head.e}}}]", `unknown element "head"`),
	)
})
