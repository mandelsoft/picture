package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("components between two points", func() {
	const doc = "components:\n  bar:\n    ends: {from: s, to: e}\n    anchors: {s: (0;0), e: \"(${lineLength};0)\"}\n    elements:\n      - {type: line, from: (0;0), to: \"(${lineLength};0)\"}\n  ptr:\n    ends: {from: c, to: t, orient: false}\n    anchors: {c: (0;0), t: \"(0;0) + ${lineLength}@${lineAngle}\"}\n    elements:\n      - {type: circle, radius: 5, at: (0;0)}\n"

	It("builds the instances with the distance and turns them", func() {
		l := layoutOf(doc + "elements:\n  - {name: b, type: bar, from: (10;10), to: (40;50)}\n  - {name: p, type: ptr, from: (0;0), to: (30;40)}\n")
		b := l.root.byName["b"]
		Expect(b.endsAt.length).To(BeNumerically("~", 50, 1e-9))
		e, err := b.scope.eval(mustPoint("b.e"), nil)
		Expect(err).NotTo(HaveOccurred())
		want, _ := b.scope.eval(mustPoint("(40;50)"), nil)
		Expect(e.Dist(want)).To(BeNumerically("<", 1e-6))
		p := l.root.byName["p"]
		Expect(p.rot).To(BeNumerically("==", 0))
		t, err := p.scope.eval(mustPoint("p.t"), nil)
		Expect(err).NotTo(HaveOccurred())
		want, _ = p.scope.eval(mustPoint("(30;40)"), nil)
		Expect(t.Dist(want)).To(BeNumerically("<", 1e-6))
	})

	It("reports from and to for components without ends and at with from", func() {
		Expect(renderError("components:\n  k: {elements: [{type: box}]}\nelements:\n  - {type: k, from: (0;0), to: (10;0)}\n")).To(MatchError(ContainSubstring("only possible for components with ends")))
		Expect(renderError(doc + "elements:\n  - {type: bar, from: (0;0), to: (10;0), at: (5;5)}\n")).To(MatchError(ContainSubstring("not possible with from and to")))
	})
})

var _ = Describe("unions", func() {
	It("joins the outlines and offers the parts", func() {
		l := layoutOf("elements:\n  - name: u\n    type: union\n    elements:\n      - {name: a, type: box, size: [40, 20], at: (0;0)}\n      - {name: b, type: box, size: [20, 40], at: (0;0)}\n")
		u := l.root.byName["u"]
		Expect(u.outline.Flat).To(HaveLen(12))
		Expect(u.w).To(BeNumerically("~", 40, 1e-6))
		Expect(u.h).To(BeNumerically("~", 40, 1e-6))
		p, err := u.scope.eval(mustPoint("u.b.n"), nil)
		Expect(err).NotTo(HaveOccurred())
		q, _ := u.scope.eval(mustPoint("u.n"), nil)
		Expect(p.Dist(q)).To(BeNumerically("<", 1e-6))
	})
	It("reports open lines", func() {
		Expect(renderError("elements:\n  - {type: union, elements: [{type: line, from: (0;0), to: (10;0)}]}\n")).To(MatchError(ContainSubstring("has no closed outline")))
	})
	It("offers the named anchors of anchorsOf", func() {
		l := layoutOf("components:\n  s:\n    anchors: {hook: p.n}\n    elements: [{name: p, type: box}]\n  w:\n    anchorsOf: x.y\n    elements:\n      - {name: x, type: group, at: (30;0), elements: [{name: y, type: s}]}\nelements:\n  - {name: i, type: w}\n")
		i := l.root.byName["i"]
		a, err := i.scope.eval(mustPoint("i.hook"), nil)
		Expect(err).NotTo(HaveOccurred())
		b, _ := i.scope.eval(mustPoint("i.x.y.hook"), nil)
		Expect(a.Dist(b)).To(BeNumerically("<", 1e-6))
	})
})
