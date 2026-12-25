package geom

import (
	"math"

	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

// BeNear matches a vector near the expected one.
func BeNear(exp Vec) types.GomegaMatcher {
	return WithTransform(func(v Vec) float64 { return v.Dist(exp) }, BeNumerically("<", 1e-6))
}

var _ = ginkgo.Describe("Vectors", func() {
	ginkgo.It("rotates counterclockwise on the screen (y axis down)", func() {
		Expect(Vec{1, 0}.Rotate(90)).To(BeNear(Vec{0, -1}))
		Expect(Dir(90)).To(BeNear(Vec{0, -1}))
		Expect(Vec{0, -1}.Angle()).To(BeNumerically("~", 90, 1e-9))
	})
})

var _ = ginkgo.Describe("RayHit", func() {
	sq := []Vec{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}

	ginkgo.It("hits the border of a polygon", func() {
		t, ok := RayHit(Vec{}, Vec{1, 0}, sq, true)
		Expect(ok).To(BeTrue())
		Expect(t).To(BeNumerically("~", 1, 1e-9))
	})

	ginkgo.It("hits a corner diagonally", func() {
		t, ok := RayHit(Vec{}, Vec{1, 1}, sq, true)
		Expect(ok).To(BeTrue())
		Expect(t).To(BeNumerically("~", 1, 1e-9))
	})
})

var _ = ginkgo.Describe("Polygon", func() {
	sq := []Vec{{-10, -10}, {10, -10}, {10, 10}, {-10, 10}}
	p := Polygon(sq, true, []Corner{{In: 4, Out: 4}, {}, {In: 4, Out: 4, Round: true}, {}})

	ginkgo.It("cuts corners", func() {
		t, _ := RayHit(Vec{}, Vec{-1, -1}, p.Flat, true)
		// the diagonal hits the cut line at (-8,-8)
		Expect(Vec{-1, -1}.Mul(t)).To(BeNear(Vec{-8, -8}))
	})

	ginkgo.It("rounds corners", func() {
		t, _ := RayHit(Vec{}, Vec{1, 1}, p.Flat, true)
		// circle with radius 4 around (6,6)
		Expect(Vec{1, 1}.Mul(t).X).To(BeNumerically("~", 6+4/math.Sqrt2, 0.05))
	})
})

var _ = ginkgo.Describe("Num", func() {
	ginkgo.DescribeTable("formats numbers for SVG",
		func(v float64, s string) {
			Expect(Num(v)).To(Equal(s))
		},
		ginkgo.Entry(nil, 0.0, "0"),
		ginkgo.Entry(nil, -0.0000001, "0"),
		ginkgo.Entry(nil, 1.5, "1.5"),
		ginkgo.Entry(nil, 2.00049, "2"),
		ginkgo.Entry(nil, -3.1416, "-3.142"),
	)
})

var _ = ginkgo.Describe("Offset", func() {
	sq := []Vec{{0, 0}, {10, 0}, {10, 10}, {0, 10}}

	ginkgo.DescribeTable("miter joins in both orientations",
		func(p []Vec) {
			o := Offset(p, 2, "", 4)
			Expect(o).To(HaveLen(4))
			for _, q := range o {
				Expect(math.Abs(q.X - 5)).To(BeNumerically("~", 7, 1e-9))
				Expect(math.Abs(q.Y - 5)).To(BeNumerically("~", 7, 1e-9))
			}
		},
		ginkgo.Entry("clockwise", sq),
		ginkgo.Entry("counterclockwise", []Vec{sq[3], sq[2], sq[1], sq[0]}),
	)

	ginkgo.It("bevels corners", func() {
		Expect(Offset(sq, 2, "bevel", 4)).To(HaveLen(8))
	})

	ginkgo.It("rounds corners", func() {
		for _, q := range Offset(sq, 2, "round", 4) {
			if q.X < 0 && q.Y < 0 {
				Expect(q.Dist(Vec{})).To(BeNumerically("~", 2, 1e-9))
			}
		}
	})

	ginkgo.It("bevels instead of miters beyond the miter limit", func() {
		Expect(Offset([]Vec{{0, 0}, {100, 5}, {0, 10}}, 1, "miter", 4)).To(HaveLen(4))
	})
})
