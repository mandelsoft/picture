package spec

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"go.yaml.in/yaml/v3"
)

var _ = Describe("dimensions", func() {
	DescribeTable("are read as pairs of sizes",
		func(src, w, h string) {
			var e Extent
			Expect(yaml.Unmarshal([]byte(src), &e)).To(Succeed())
			Expect(e.W.String()).To(Equal(w))
			Expect(e.H.String()).To(Equal(h))
		},
		Entry(nil, "100x50", "100", "50"),
		Entry(nil, "5cmx2cm", "5cm", "2cm"),
		Entry(nil, "(10%, 20mm)", "10%", "20mm"),
		Entry(nil, "[1, 2]", "1", "2"),
		Entry(nil, "30", "30", "30"),
		Entry(nil, "{width: 2cm, height: 50%}", "2cm", "50%"),
	)

	It("requires width and height of a mapping", func() {
		var e Extent
		Expect(yaml.Unmarshal([]byte("{width: 2}"), &e)).To(MatchError(ContainSubstring("width and height required")))
		Expect(yaml.Unmarshal([]byte("{w: 2, height: 1}"), &e)).To(MatchError(ContainSubstring(`unknown field "w"`)))
	})

	It("are read as pairs of numbers and coordinates", func() {
		var s Size
		Expect(yaml.Unmarshal([]byte("2x3"), &s)).To(Succeed())
		Expect(s).To(Equal(Size{W: 2, H: 3}))
		Expect(yaml.Unmarshal([]byte("{width: 4, height: 5}"), &s)).To(Succeed())
		Expect(s).To(Equal(Size{W: 4, H: 5}))
		var v Vec2
		Expect(yaml.Unmarshal([]byte("(10, -20)"), &v)).To(Succeed())
		Expect(v).To(Equal(Vec2{X: 10, Y: -20}))
	})

	It("keeps texts", func() {
		var n yaml.Node
		Expect(yaml.Unmarshal([]byte(`\100x50`), &n)).To(Succeed())
		markTexts(n.Content[0])
		var e Extent
		Expect(n.Content[0].Decode(&e)).NotTo(Succeed())
	})
})
