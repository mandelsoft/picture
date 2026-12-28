package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("scopes", func() {
	const doc = "styles:\n  node: {fill: blue}\nelements:\n  - type: scope\n    name: ui\n    styles:\n      node: {fill: gold}\n    classes:\n      warn: {stroke: {color: crimson}}\n    types:\n      button: {type: box, style: node}\n    elements:\n      - {name: b, type: button}\n      - type: scope\n        name: forms\n        types:\n          field: {type: button, stroke: {color: green}}\n        elements:\n          - {name: f, type: field}\n"

	It("uses the local names inside and the qualified names outside", func() {
		l := layoutOf(doc + "  - {name: o, type: box, style: node}\n  - {name: c, type: ui:button, class: ui:warn}\n  - {name: g, type: ui:forms:field}\n")
		Expect(l.root.byName["o"].el.Fill.Color).To(Equal("blue"))
		Expect(l.root.byName["ui"].inner.byName["b"].el.Fill.Color).To(Equal("gold"))
		f := l.root.byName["ui"].inner.byName["forms"].inner.byName["f"]
		Expect(f.el.Fill.Color).To(Equal("gold"))
		Expect(f.el.Stroke.Color).To(Equal("green"))
		Expect(l.root.byName["c"].el.Fill.Color).To(Equal("gold"))
		Expect(l.root.byName["c"].el.Stroke.Color).To(Equal("crimson"))
		Expect(l.root.byName["g"].el.Stroke.Color).To(Equal("green"))
		Expect(renderString(doc + "  - {name: c, type: ui:button, class: ui:warn}\n")).To(ContainSubstring(`class="ui-warn"`))
	})

	It("reports unknown local names outside and invalid scopes", func() {
		Expect(renderError(doc + "  - {type: button}\n")).To(HaveOccurred())
		Expect(renderError("elements:\n  - {type: scope, elements: []}\n")).To(MatchError(ContainSubstring("scope: a name expected")))
		Expect(renderError("elements:\n  - {type: scope, name: x, vars: {a: 1}, elements: []}\n")).To(MatchError(ContainSubstring("vars are not possible in scopes")))
	})
})
