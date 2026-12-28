package font

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("math font", func() {
	It("reads the MATH table", func() {
		m := Math()
		Expect(m.Load()).To(Succeed())
		Expect(m.Constants.AxisHeight).To(BeNumerically("~", 0.258, 0.001))
		Expect(m.Constants.ScriptScale).To(BeNumerically("~", 0.7, 0.001))
		Expect(m.Constants.FractionRuleThickness).To(BeNumerically(">", 0))
		// size variants and the assembly of a bracket
		vs, parts := m.Variants(m.Glyph('('), true)
		Expect(len(vs)).To(BeNumerically(">", 5))
		Expect(vs[len(vs)-1].Size).To(BeNumerically(">", vs[0].Size))
		Expect(parts).To(ContainElement(HaveField("Extender", true)))
		// math italic letters, an outline
		Expect(m.Glyph(0x1D44E)).NotTo(BeZero())
		Expect(m.GlyphOutline(m.Glyph('∑'), 10, 0, 0)).To(HavePrefix("M"))
		asc, desc, _, _ := m.Bounds(m.Glyph('('))
		Expect(asc).To(BeNumerically(">", 0.5))
		Expect(desc).To(BeNumerically(">", 0.1))
	})
})
