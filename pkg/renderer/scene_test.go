package renderer_test

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("scene", func() {
	It("describes the laid out picture", func() {
		doc := Must(spec.Parse([]byte(`
background: white
elements:
  - {name: a, type: box, size: [100, 50], text: Start, fill: gold, shadow: true}
  - {name: b, type: circle, radius: 20, anchor: w, at: a.e + (60;0), caption: done}
  - {name: t, type: triangle, at: b.e + (60;0)}
  - {type: arrow, from: a.*, to: b.*}
  - {name: g, elements: [{type: rect, size: [10, 10], rotate: 30}], at: (0;-80)}
`)))
		sc := Must(renderer.Layout(doc))
		Expect(sc.Background).NotTo(BeNil())
		Expect(sc.Items).To(HaveLen(5))

		a := sc.Items[0].(*renderer.Shape)
		Expect(a.Name).To(Equal("a"))
		Expect(a.Geometry).To(Equal("rect"))
		Expect(a.Box.Width()).To(BeNumerically("~", 100, 1e-6))
		Expect(a.Shadow).NotTo(BeNil())
		Expect(a.Labels).To(HaveLen(1))
		Expect(a.Labels[0].Inner).To(BeTrue())
		Expect(a.Labels[0].Lines).To(Equal([]string{"Start"}))
		Expect(a.Labels[0].Center().Dist(a.Frame.Apply(a.Box.Min.Lerp(a.Box.Max, 0.5)))).To(BeNumerically("<", 1e-6))

		b := sc.Items[1].(*renderer.Shape)
		Expect(b.Geometry).To(Equal("ellipse"))
		Expect(b.Labels[0].Inner).To(BeFalse())
		Expect(sc.Items[2].(*renderer.Shape).Geometry).To(Equal("path"))

		ln := sc.Items[3].(*renderer.Line)
		Expect(ln.Heads).To(HaveLen(1))
		Expect(ln.Heads[0].Type).To(Equal("arrow"))
		Expect(ln.Heads[0].Native).To(BeTrue())
		Expect(ln.Heads[0].Tip.Dist(ln.Points[1])).To(BeNumerically("<", 1e-6))

		// the elements of groups are ordered in the enclosing context
		Expect(sc.Items[4].(*renderer.Shape).Frame.Rot).To(BeNumerically("~", 30, 1e-6))
	})
})
