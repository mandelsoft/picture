package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("conditional elements", func() {
	const doc = "vars: {dark: false}\nelements:\n  - if: \"${dark}\"\n    vars: {c: navy}\n    then: [{name: b, type: circle, fill: \"${c}\"}]\n    else:\n      - {name: b, type: box, fill: gold}\n      - {name: x, type: box}\n  - if: \"${!dark}\"\n    then: {name: s, type: star}\n"

	It("adds the elements of then or else to the enclosing list", func() {
		l := layoutOf(doc)
		Expect(l.root.byName["b"].typ).To(Equal("box"))
		Expect(l.root.byName["x"]).NotTo(BeNil())
		Expect(l.root.byName["s"]).NotTo(BeNil())
		l = layoutOf("vars: {dark: true}\n" + doc[len("vars: {dark: false}\n"):])
		Expect(l.root.byName["b"].typ).To(Equal("circle"))
		Expect(l.root.byName["b"].el.Fill.Color).To(Equal("navy"))
		Expect(l.root.byName["x"]).To(BeNil())
		Expect(l.root.byName["s"]).To(BeNil())
	})

	It("keeps the variables of the conditional element inside", func() {
		Expect(renderError("elements:\n  - if: true\n    vars: {c: navy}\n    then: [{type: box}]\n  - {type: box, fill: \"${c}\"}\n")).To(HaveOccurred())
	})

	It("reports invalid conditional elements", func() {
		Expect(renderError("elements:\n  - {then: [{type: box}]}\n")).To(MatchError(ContainSubstring("then and else require if")))
		Expect(renderError("elements:\n  - {if: true, type: box, then: [{type: box}]}\n")).To(MatchError(ContainSubstring(`unknown field "type" in a conditional element`)))
		Expect(renderError("elements:\n  - {if: true, then: 3}\n")).To(MatchError(ContainSubstring("a list of elements or an element expected")))
	})
})
