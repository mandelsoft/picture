package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("strict scopes", func() {
	It("are no objects", func() {
		for _, f := range []string{"fill: red", "gap: 10", "at: (0;0)", "padding: 3"} {
			Expect(renderError("elements:\n  - {type: scope, name: x, " + f + ", elements: []}\n")).To(MatchError(ContainSubstring("a scope is a namespace, not an object")))
		}
		Expect(renderError("elements:\n  - {type: scope, name: x, restyle: {.a: {fill: red}}, elements: [{name: a, type: box}]}\n")).To(MatchError(ContainSubstring("paths are not possible in scopes")))
	})

	It("addresses the elements of scopes with qualified names, local names inside", func() {
		l := layoutOf(`elements:
  - {name: a, type: box}
  - type: scope
    name: ui
    elements:
      - {name: b, type: box}
      - {name: l, type: arrow, from: b.*, to: a.*}
      - {type: scope, name: forms, elements: [{name: c, type: box}, {name: m, type: arrow, from: c.*, to: b.*}]}
  - {name: x, type: arrow, from: a.*, to: ui:b.*}
  - {name: y, type: arrow, from: a.*, to: ui:forms:c.n}
  - {type: group, name: g, elements: [{type: scope, name: s, elements: [{name: d, type: box}]}]}
  - {name: z, type: arrow, from: a.*, to: g.s:d.*}
`)
		Expect(l.root.byName["ui:b"]).NotTo(BeNil())
		Expect(l.root.byName["ui:forms:c"]).NotTo(BeNil())
		Expect(l.root.byName["g"].inner.byName["s:d"]).NotTo(BeNil())
		for _, n := range []string{"ui:l", "ui:forms:m", "x", "y", "z"} {
			Expect(l.root.byName[n]).NotTo(BeNil(), n)
		}
		// a local name hides the outer one, local names are not visible outside
		_, err := renderYAML([]byte("elements:\n  - {name: b, type: box}\n  - {type: scope, name: ui, elements: [{name: b, type: circle}, {type: arrow, from: b.*, to: (0;-50)}]}\n"))
		Expect(err).To(Succeed())
		Expect(renderError("elements:\n  - {type: scope, name: ui, elements: [{name: b, type: box}]}\n  - {type: arrow, from: b.*, to: (0;-50)}\n")).To(HaveOccurred())
	})
})

const kitDoc = `components:
  kit:
    params: {color: {type: color, default: red}}
    types:
      dot: {type: circle, radius: 6, fill: "${color}"}
    components:
      chip:
        params: {r: {type: length, default: 10}}
        elements: [{name: c, type: circle, radius: "${r}", fill: "${color}"}]
`

var _ = Describe("scopes with from", func() {
	It("take the definitions of a component with its parameters", func() {
		l := layoutOf(kitDoc + `elements:
  - {type: scope, name: green, from: kit, params: {color: green}, elements: [{name: a, type: chip}, {name: b, type: dot}]}
  - {name: x, type: green:chip, params: {r: 15}}
  - {name: y, type: green:dot}
  - {type: scope, name: blue, from: kit}
  - {name: z, type: blue:chip}
`)
		Expect(l.root.byName["green:a"].inner.byName["c"].el.Fill.Color).To(Equal("green"))
		Expect(l.root.byName["green:b"].el.Fill.Color).To(Equal("green"))
		Expect(l.root.byName["x"].inner.byName["c"].el.Fill.Color).To(Equal("green"))
		Expect(l.root.byName["x"].inner.byName["c"].w).To(BeNumerically("~", 30, 0.01))
		Expect(l.root.byName["y"].el.Fill.Color).To(Equal("green"))
		Expect(l.root.byName["z"].inner.byName["c"].el.Fill.Color).To(Equal("red"))
	})

	It("reports wrong uses", func() {
		Expect(renderError(kitDoc + "elements:\n  - {type: scope, name: g, params: {color: green}}\n")).To(MatchError(ContainSubstring("params are only possible with from")))
		Expect(renderError(kitDoc + "elements:\n  - {type: scope, name: g, from: nokit}\n")).To(MatchError(ContainSubstring(`unknown component "nokit"`)))
		Expect(renderError(kitDoc + "elements:\n  - {type: scope, name: g, from: kit, params: {size: 3}}\n")).To(MatchError(ContainSubstring(`unknown parameter "size"`)))
		Expect(renderError(kitDoc + "elements:\n  - {type: kit:chip}\n")).To(HaveOccurred())
	})
})

var _ = Describe("local components", func() {
	It("are used inside the component and see its parameters", func() {
		l := layoutOf(kitDoc + `    elements: [{name: p, type: chip}, {name: q, type: chip, params: {r: 15}}]
elements:
  - {name: k, type: kit, params: {color: green}}
`)
		k := l.root.byName["k"]
		Expect(k.inner.byName["p"].inner.byName["c"].el.Fill.Color).To(Equal("green"))
		Expect(k.inner.byName["q"].inner.byName["c"].w).To(BeNumerically("~", 30, 0.01))
		Expect(renderError("components:\n  kit:\n    components: {chip: {elements: [{type: box}]}}\n    elements: [{type: chip}]\nelements: [{type: chip}]\n")).To(MatchError(ContainSubstring(`unknown element type "chip"`)))
	})
})
