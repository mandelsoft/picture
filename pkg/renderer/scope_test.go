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
		// a scope is a namespace: its elements are elements of the enclosing
		// level with qualified names
		Expect(l.root.byName["ui"]).To(BeNil())
		Expect(l.root.byName["ui:b"].el.Fill.Color).To(Equal("gold"))
		f := l.root.byName["ui:forms:f"]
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

var _ = Describe("scopes of instances", func() {
	const kit = "components:\n  kit:\n    params: {color: {type: color, default: crimson}}\n    types: {dot: {type: circle, radius: 5, fill: \"${color}\"}}\n    elements: [{type: box, size: [20, 10], fill: \"${color}\"}]\n"

	It("draws the instance and makes its definitions usable", func() {
		l := layoutOf(kit + "elements:\n  - {name: p, type: kit, params: {color: green}, scope: s}\n  - {name: d, type: \"s:dot\"}\n  - {type: group, elements: [{type: kit, scope: t}]}\n  - {name: e, type: \"t:dot\"}\n")
		Expect(l.root.byName["p"]).NotTo(BeNil())
		Expect(l.root.byName["d"].el.Fill.Color).To(Equal("green"))
		Expect(l.root.byName["e"].el.Fill.Color).To(Equal("crimson"))
	})

	It("reports scopes of other elements and in components", func() {
		Expect(renderError("elements:\n  - {type: box, scope: s}\n")).To(MatchError(ContainSubstring("only possible for instances of components")))
		Expect(renderError(kit + "  o:\n    elements: [{type: kit, scope: s}]\nelements:\n  - {type: o}\n")).To(MatchError(ContainSubstring("not in components")))
	})
})
