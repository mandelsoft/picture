package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("classes", func() {
	const doc = "classes:\n  warn: {stroke: {width: 3, color: crimson}}\n  soft: {fill: mistyrose}\ncomponents:\n  legend:\n    elements:\n      - {name: a, type: box, class: warn}\n      - {name: b, type: box, class: [warn, soft]}\n"

	It("applies the styles of the classes and writes the class attribute", func() {
		l := layoutOf(doc + "elements:\n  - {name: x, type: box, class: [warn, soft], fill: white}\n  - {name: y, type: box, class: other}\n")
		x := l.root.byName["x"]
		Expect(x.el.Stroke.Color).To(Equal("crimson"))
		Expect(x.el.Fill.Color).To(Equal("white")) // the own settings win
		svg := renderString(doc + "elements:\n  - {name: x, type: box, class: [warn, soft]}\n  - {name: y, type: box, class: other}\n")
		Expect(svg).To(ContainSubstring(`<g id="x" class="warn soft"`))
		Expect(svg).To(ContainSubstring(`<g id="y" class="other"`))
	})

	It("applies the classes before the styles of the element", func() {
		l := layoutOf(doc + "styles:\n  thin: {stroke: {width: 1}}\nelements:\n  - {name: x, type: box, class: warn, style: thin}\n")
		Expect(l.root.byName["x"].el.Stroke.Width.Value).To(BeNumerically("==", 1))
	})

	It("restyles the elements of a class, of a type and a class and in an element", func() {
		l := layoutOf(doc + "elements:\n  - {name: l, type: legend, restyle: {\"~warn\": {stroke: {color: navy}}}}\n  - {name: m, type: legend, restyle: {box~soft: {fill: lightgreen}}}\n  - {type: group, elements: [{name: n, type: legend}], restyle: {.n~soft: {fill: gold}}}\n")
		inner := func(i, e string) *node { return l.root.byName[i].inner.byName[e] }
		Expect(inner("l", "a").el.Stroke.Color).To(Equal("navy"))
		Expect(inner("l", "b").el.Stroke.Color).To(Equal("navy"))
		Expect(inner("m", "a").el.Fill).To(BeNil())
		Expect(inner("m", "b").el.Fill.Color).To(Equal("lightgreen"))
		var g *node
		for _, c := range l.root.nodes {
			if c.name == "" && c.inner != nil {
				g = c
			}
		}
		Expect(g).NotTo(BeNil())
		n := g.inner.byName["n"]
		Expect(n.inner.byName["b"].el.Fill.Color).To(Equal("gold"))
		Expect(n.inner.byName["a"].el.Fill).To(BeNil())
	})

	It("reports invalid classes and selectors", func() {
		Expect(renderError("elements:\n  - {type: box, class: \"a b\"}\n")).To(MatchError(ContainSubstring("class: invalid name")))
		Expect(renderError("elements:\n  - {type: box, restyle: {\"~\": {fill: red}}}\n")).To(MatchError(ContainSubstring("invalid class")))
		Expect(renderError("elements:\n  - {type: box, restyle: {nope~warn: {fill: red}}}\n")).To(MatchError(ContainSubstring("unknown type")))
	})
})
