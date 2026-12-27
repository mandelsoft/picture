package renderer

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("Variables and repeat", func() {
	It("generates elements", func() {
		l := layoutOf(`
vars:
  w: 40
  n: 3
functions:
  xpos(i): i * (w + 10)
elements:
  - repeat: {var: i, count: "${n}"}
    elements:
      - {name: "b${i}", type: box, size: ["${w}", 20], at: "(${xpos(i)};0)"}
  - repeat: {var: c, index: k, values: [red, green]}
    vars: {y: "${-50 - k * 30}"}
    elements:
      - {name: "c${k}", type: circle, radius: 5, fill: "${c}", at: "(0;${y})"}
  - repeat: {var: i, from: 1, to: 9, step: 4}
    if: "${i != 5}"
    elements:
      - {name: "p${i}", type: point, at: "(${i};100)"}
  - name: g
    vars: {d: 7}
    elements:
      - {name: q, type: point, at: "(${d};0)"}
      - if: "${d > 10}"
        name: never
        type: point
`)
		for name, exp := range map[string]geom.Vec{
			"b0": {}, "b2": {X: 100}, "c0": {Y: -50}, "c1": {Y: -80}, "p1": {X: 1, Y: 100}, "p9": {X: 9, Y: 100},
		} {
			Expect(l.root.byName).To(HaveKey(name))
			Expect(user(l, name, "center")).To(BeNear(exp), name)
		}
		Expect(l.root.byName).NotTo(HaveKey("p5"))
		Expect(l.root.byName["c1"].el.Fill.Color).To(Equal("green"))
		Expect(l.root.byName["g"].inner.nodes).To(HaveLen(1))
	})
})

var _ = Describe("Point expressions", func() {
	var l *layout

	BeforeEach(func() {
		l = layoutOf(`
elements:
  - {name: a, type: box, size: [40, 20], at: 0;0}
  - {name: b, type: box, size: [40, 20], at: 100;50}
`)
	})

	DescribeTable("evaluate points",
		func(src string, exp geom.Vec) {
			p := Must(l.root.eval(mustPoint(src), nil))
			Expect(geom.Vec{X: p.X, Y: -p.Y}).To(BeNear(exp, 1e-3))
		},
		Entry(nil, "a.c + 2*(10;5)", geom.Vec{X: 20, Y: 10}),
		Entry(nil, "(a.c - b.c) / 2", geom.Vec{X: -50, Y: -25}),
		Entry(nil, "(x(b.c); y(a.n))", geom.Vec{X: 100, Y: 10}),
		Entry(nil, "mid(a.c, b.c)", geom.Vec{X: 50, Y: 25}),
		Entry(nil, "between(a.c, b.c, 20%)", geom.Vec{X: 20, Y: 10}),
		Entry(nil, "polar(width(b), 90)", geom.Vec{Y: 40}),
		Entry(nil, "a.c + rotate((10;0), 90)", geom.Vec{Y: 10}),
		Entry(nil, "(dist(a.c, (30;40)); height(a))", geom.Vec{X: 50, Y: 20}),
		Entry(nil, "(angle(a.c, b.c); 0) - (26.565;0)", geom.Vec{X: 0.0000511}),
		Entry(nil, "(10;-5) + (1 - 2; 0)", geom.Vec{X: 9, Y: -5}),
		Entry(nil, "(sqrt(16); max(1, 2))", geom.Vec{X: 4, Y: 2}),
		Entry(nil, "border(a, (100;0))", geom.Vec{X: 20}),
		Entry(nil, "border(b, a.c)", geom.Vec{X: 80, Y: 40}),
		Entry(nil, "border(a, b.c + (0;-50))", geom.Vec{X: 20, Y: 0}),
	)

	DescribeTable("report errors",
		func(src string) {
			p, err := spec.ParsePoint(src)
			if err == nil {
				_, err = l.root.eval(p, nil)
			}
			Expect(err).To(HaveOccurred())
		},
		Entry(nil, "x(a.c)"),
		Entry(nil, "a.c * b.c"),
		Entry(nil, "a.c + 1"),
		Entry(nil, "(a.c 1)"),
		Entry(nil, "a.c + (1 -2)"),
		Entry(nil, "nofunc(a.c)"),
		Entry(nil, "width(a.n)"),
		Entry(nil, "mid(a.c)"),
		Entry(nil, "border(a)"),
	)
})

const typedDefs = `
components:
  card:
    params:
      title: {type: string}
      icon: {type: element, default: {type: circle, radius: 5}}
      items: {type: elements, default: []}
      n: {type: int, default: 2}
      c: {type: color, default: red}
      p: {type: point, default: 0;0}
      flag: {type: bool, default: false}
      any: [1, 2]
    vars:
      h: "${20 + len(items) * 10}"
    functions:
      twice(x): 2 * x
    elements:
      - {name: frame, type: rect, size: ["${twice(50)}", "${h}"], at: "${p}", fill: "${c}"}
      - {use: "${icon}", name: icon, at: frame.w}
      - name: list
        elements: ["${items}"]
`

var _ = Describe("Typed parameters", func() {
	It("instantiates components", func() {
		l := layoutOf(typedDefs + `
elements:
  - name: k
    type: card
    params:
      title: hello
      icon: {type: star, radius: 8}
      items: [{name: x, type: point}, {name: y, type: point}]
`)
		k := l.root.byName["k"]
		frame := k.inner.byName["frame"]
		Expect(frame.w).To(Equal(100.0))
		Expect(frame.h).To(Equal(40.0))
		Expect(k.inner.byName["icon"].typ).To(Equal("star"))
		Expect(k.inner.byName["list"].inner.nodes).To(HaveLen(2))
	})

	DescribeTable("check parameter values",
		func(params string) {
			renderError(typedDefs + "elements: [{type: card, params: " + params + "}]")
		},
		Entry("title required", "{}"),
		Entry("int", "{title: x, n: 1.5}"),
		Entry("color", "{title: x, c: nocolor}"),
		Entry("point", "{title: x, p: '1,'}"),
		Entry("bool", "{title: x, flag: maybe}"),
		Entry("element", "{title: x, icon: [1]}"),
		Entry("elements", "{title: x, items: [1]}"),
		Entry("invalid element", "{title: x, items: [{bad: 1}]}"),
		Entry("string", "{title: [1]}"),
	)
})

var _ = Describe("Templates", func() {
	DescribeTable("report errors",
		func(src string) {
			renderError(src)
		},
		Entry(nil, "vars: {a: '${b}'}\nelements: []"),
		Entry(nil, "vars: [1]\nelements: []"),
		Entry(nil, "functions: {'f(x': x}\nelements: []"),
		Entry(nil, "elements: [{repeat: {count: 2}}]"),
		Entry(nil, "elements: [{repeat: {var: i}, elements: []}]"),
		Entry(nil, "elements: [{repeat: 2, elements: [], bogus: 1}]"),
		Entry(nil, "elements: [{type: box, if: maybe}]"),
		Entry(nil, "elements: [{use: 1, type: box}]"),
		Entry(nil, "elements: ['${1}']"),
		Entry(nil, "elements: [{type: box, width: '${1 +}'}]"),
		Entry(nil, "elements: [{type: box, bogus: '${1}'}]"),
	)

	It("report the line of generated elements", func() {
		err := renderError("vars: {w: 10}\nelements:\n  - {type: box}\n  - {type: box, size: '${w}', colour: red}\n")
		Expect(err).To(MatchError(ContainSubstring("line 4")))
	})
})

var _ = Describe("Length parameters", func() {
	const defs = `
components:
  bar:
    params: {w: {type: length, default: 10}}
    elements:
      - {name: frame, type: box, size: ["${w}", "${w / 2}"]}
`
	It("take numbers and lengths as px", func() {
		l := layoutOf(defs + "elements:\n  - {name: a, type: bar}\n  - {name: b, type: bar, params: {w: 1in}}\n")
		Expect(l.root.byName["a"].inner.byName["frame"].w).To(Equal(10.0))
		Expect(l.root.byName["b"].inner.byName["frame"].w).To(BeNumerically("~", 96, 1e-9))
		Expect(l.root.byName["b"].inner.byName["frame"].h).To(BeNumerically("~", 48, 1e-9))
	})

	It("reject other values", func() {
		Expect(renderError(defs + "elements: [{type: bar, params: {w: 30%}}]")).To(MatchError(ContainSubstring("length expected")))
		Expect(renderError(defs + "elements: [{type: bar, params: {w: 90deg}}]")).To(MatchError(ContainSubstring("length expected")))
	})
})
