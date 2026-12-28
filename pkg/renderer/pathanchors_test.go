package renderer

import (
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("anchors of paths", func() {
	It("transforms the anchors like the path data", func() {
		l := layoutOf("elements:\n  - {name: p, type: path, size: [200, 100], at: (10;20), path: \"M 0 0 L 10 0 L 10 10 L 0 10 Z\", anchors: {top: (10;10), mid: (5;0)}}\n")
		p := Must(l.root.eval(mustPoint("p.top"), nil))
		Expect(p.X).To(BeNumerically("~", 110, 1e-6))
		Expect(p.Y).To(BeNumerically("~", -70, 1e-6))
		p = Must(l.root.eval(mustPoint("p.mid"), nil))
		Expect(p.X).To(BeNumerically("~", 10, 1e-6))
		Expect(p.Y).To(BeNumerically("~", 30, 1e-6))
	})

	It("accepts only coordinates", func() {
		Expect(renderError("elements:\n  - {name: a, type: box}\n  - {type: path, path: \"M 0 0 L 10 0 Z\", anchors: {x: a.n}}\n")).To(MatchError(ContainSubstring("only coordinates in the path data")))
		Expect(renderError("elements:\n  - {type: box, anchors: {x: (0;0)}}\n")).To(MatchError(ContainSubstring("anchors are only possible for groups and paths")))
	})
})

var _ = Describe("private elements of components", func() {
	const comp = "components:\n  c:\n    private: [hid, a]\n    anchors: {a: hid.n}\n    elements:\n      - {name: hid, type: box}\n      - {name: out, type: box, at: hid.e + (20;0)}\n"

	It("hides private elements outside the instances", func() {
		_, err := renderYAML([]byte(comp + "elements:\n  - {name: x, type: c}\n  - {type: circle, at: x.out.n}\n  - {type: circle, at: x.a}\n"))
		Expect(err).To(Succeed())
		Expect(renderError(comp + "elements:\n  - {name: x, type: c}\n  - {type: circle, at: x.hid.n}\n")).To(MatchError(ContainSubstring(`element "hid" is private`)))
		Expect(renderError(comp + "elements:\n  - {name: x, type: c}\n  - {type: circle, at: x.hid}\n")).To(MatchError(ContainSubstring(`element "hid" is private`)))
	})

	It("allows no restyles of private elements by path", func() {
		Expect(renderError(comp + "elements:\n  - {name: x, type: c, restyle: {.hid: {fill: red}}}\n")).To(HaveOccurred())
		_, err := renderYAML([]byte(comp + "elements:\n  - {name: x, type: c, restyle: {.out: {fill: red}}}\n"))
		Expect(err).To(Succeed())
	})
})

var _ = Describe("rot. and fix. anchors", func() {
	doc := func(compass, at string) string {
		return renderString("elements:\n  - {name: b, type: box, size: [100, 50], rotate: 30" + compass + "}\n  - {type: circle, radius: 2, at: " + at + "}\n")
	}

	It("give the compass anchors rotated and fixed, whatever compass says", func() {
		Expect(doc("", "b.rot.n")).To(Equal(doc("", "b.n")))
		Expect(doc("", "b.fix.ne")).To(Equal(doc(", compass: fixed", "b.ne")))
		Expect(doc(", compass: fixed", "b.rot.e")).To(Equal(doc("", "b.e")))
		Expect(doc(", compass: fixed", "b.fix.@45")).To(Equal(doc(", compass: fixed", "b.@45")))
		Expect(doc("", "b.fix.n")).NotTo(Equal(doc("", "b.n")))
	})
})

var _ = Describe("default anchor of components", func() {
	It("puts the anchor given by the component onto at", func() {
		src := func(anchor, el string) string {
			return renderString("components:\n  m:\n    " + anchor + "anchors: {p: (10;10)}\n    elements: [{type: box, size: [40, 40]}]\nelements:\n  - {type: m, at: (0;0)" + el + "}\n")
		}
		Expect(src("anchor: p\n    ", "")).To(Equal(src("", ", anchor: p")))
		Expect(src("anchor: p\n    ", ", anchor: c")).To(Equal(src("", "")))
	})
})

var _ = Describe("abs. anchors", func() {
	It("give the compass anchors in the directions of the picture", func() {
		grp := func(at string) string {
			return renderString("elements:\n  - {name: g, type: group, rotate: 80, elements: [{name: b, type: box, size: [100, 50], rotate: 20}]}\n  - {type: circle, radius: 2, at: " + at + "}\n")
		}
		top := func(at string) string {
			return renderString("elements:\n  - {name: g, type: group, rotate: 80, elements: [{name: b, type: box, size: [100, 50], rotate: 20}]}\n  - {name: c, type: box, size: [100, 50], rotate: 100, at: g.b}\n  - {type: circle, radius: 2, at: " + at + "}\n")
		}
		Expect(grp("g.b.abs.n")).NotTo(Equal(grp("g.b.fix.n")))
		Expect(top("g.b.abs.n")).To(Equal(top("c.fix.n")))
		Expect(top("g.b.abs.@30")).To(Equal(top("c.fix.@30")))
	})
})

var _ = Describe("restyles of types of nested scopes", func() {
	It("change the types defined in an element or a component", func() {
		svg := renderString(`components:
  m:
    types: {tag: {type: box, fill: yellow}}
    elements: [{type: tag}, {type: tag, class: warn, at: (40;0)}]
elements:
  - {type: m, restyle: {"m:tag": {fill: red}}}
  - {type: m, at: (0;-40), restyle: {"m:tag~warn": {fill: blue}}}
  - {type: group, at: (0;-80), restyle: {".a:tag": {fill: green}}, elements: [{name: a, type: group, types: {tag: {type: box, fill: yellow}}, elements: [{type: tag}]}]}
`)
		Expect(strings.Count(svg, `fill="#ff0000"`)).To(Equal(2))
		Expect(strings.Count(svg, `fill="#0000ff"`)).To(Equal(1))
		Expect(strings.Count(svg, `fill="#ffff00"`)).To(Equal(1))
		Expect(strings.Count(svg, `fill="#008000"`)).To(Equal(1))
	})
})

var _ = Describe("restyles of unknown types of nested scopes", func() {
	const comp = "components:\n  m:\n    types: {tag: {type: box}}\n    elements: [{type: tag}]\nelements:\n"
	It("are errors", func() {
		Expect(renderError(comp + "  - {type: m, restyle: {\"m:tog\": {fill: red}}}\n").Error()).To(ContainSubstring(`the component "m" defines no type "tog"`))
		Expect(renderError(comp + "  - {type: group, restyle: {\".a:tog\": {fill: red}}, elements: [{name: a, type: m}]}\n").Error()).To(ContainSubstring(`no element of the type "tog" defined in the element .a`))
		Expect(renderError(comp + "  - {type: group, restyle: {\".x:tag\": {fill: red}}, elements: [{name: a, type: m}]}\n").Error()).To(ContainSubstring(`no element with this path`))
	})
	It("accept types of instances", func() {
		renderString(comp + "  - {type: group, restyle: {\".a:tag\": {fill: red}}, elements: [{name: a, type: m}]}\n")
	})
})
