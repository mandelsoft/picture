package geom_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

func square(x, y, s float64) []geom.Vec {
	return []geom.Vec{{X: x, Y: y}, {X: x + s, Y: y}, {X: x + s, Y: y + s}, {X: x, Y: y + s}}
}

func area(p []geom.Vec) float64 {
	a := 0.0
	for i := range p {
		j := (i + 1) % len(p)
		a += p[i].X*p[j].Y - p[j].X*p[i].Y
	}
	return a / 2
}

var _ = Describe("union", func() {
	It("joins overlapping polygons to one outline", func() {
		res := geom.Union([][]geom.Vec{square(0, 0, 2), square(1, 1, 2)})
		Expect(res).To(HaveLen(1))
		Expect(res[0]).To(HaveLen(8))
		Expect(area(res[0])).To(BeNumerically("~", 7, 1e-9))
	})
	It("joins polygons sharing an edge", func() {
		res := geom.Union([][]geom.Vec{square(0, 0, 1), square(1, 0, 1)})
		Expect(res).To(HaveLen(1))
		Expect(res[0]).To(HaveLen(4))
		Expect(area(res[0])).To(BeNumerically("~", 2, 1e-9))
	})
	It("keeps separate polygons and drops contained ones", func() {
		Expect(geom.Union([][]geom.Vec{square(0, 0, 1), square(3, 0, 1)})).To(HaveLen(2))
		res := geom.Union([][]geom.Vec{square(0, 0, 4), square(1, 1, 1)})
		Expect(res).To(HaveLen(1))
		Expect(area(res[0])).To(BeNumerically("~", 16, 1e-9))
	})
	It("joins a triangle reaching into a polygon", func() {
		tri := []geom.Vec{{X: 1, Y: 0.5}, {X: 3, Y: -2}, {X: 1.5, Y: 0.5}}
		res := geom.Union([][]geom.Vec{square(0, 0, 2), tri})
		Expect(res).To(HaveLen(1))
		Expect(area(res[0])).To(BeNumerically(">", 4))
	})
})
