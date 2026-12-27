package pptx

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("preset geometries", func() {
	It("knows the block arrows", func() {
		for prst, n := range map[string]int{
			"leftRightArrow": 10, "upDownArrow": 10, "notchedRightArrow": 8, "quadArrow": 24,
			"leftRightUpArrow": 17, "leftUpArrow": 12, "bentUpArrow": 9, "lightningBolt": 11,
		} {
			pts := presetPolygon(prst, &elem{}, 200, 100)
			Expect(pts).To(HaveLen(n), prst)
			for _, p := range pts {
				Expect(p.X).To(BeNumerically(">=", -1e-9), prst)
				Expect(p.X).To(BeNumerically("<=", 200+1e-9), prst)
				Expect(p.Y).To(BeNumerically(">=", -1e-9), prst)
				Expect(p.Y).To(BeNumerically("<=", 100+1e-9), prst)
			}
		}
	})

})
