package renderer

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

var _ = Describe("arrangements", func() {
	Context("align", func() {
		It("align anchors on an axis without gap and pack the boxes", func() {
			l := layoutOf(`
defaults: {stroke: none}
elements:
  - name: a
    type: align
    gap: {x: 10}
    cell: pack
    elements:
      - {name: x, type: square, size: 20, anchor: s}
      - {name: y, type: square, size: 40, anchor: s}
      - {name: z, type: circle, radius: 15, anchor: s}
`)
			xs, ys, zs := pointOf(l, "a.x.s"), pointOf(l, "a.y.s"), pointOf(l, "a.z.s")
			Expect(ys.Y).To(BeNumerically("~", xs.Y, 1e-6))
			Expect(zs.Y).To(BeNumerically("~", xs.Y, 1e-6))
			Expect(pointOf(l, "a.y.w").X - pointOf(l, "a.x.e").X).To(BeNumerically("~", 10, 1e-6))
			Expect(pointOf(l, "a.z.w").X - pointOf(l, "a.y.e").X).To(BeNumerically("~", 10, 1e-6))
		})

		It("use the size of the largest element as cell by default", func() {
			l := layoutOf(`
defaults: {stroke: none}
elements:
  - name: a
    type: align
    gap: 10
    elements:
      - {name: x, type: square, size: 20}
      - {name: y, type: square, size: 40}
      - {name: z, type: square, size: 30}
`)
			x, y, z := pointOf(l, "a.x.c"), pointOf(l, "a.y.c"), pointOf(l, "a.z.c")
			Expect(y.Sub(x)).To(BeNear(geom.Vec{X: 50, Y: -50}))
			Expect(z.Sub(y)).To(BeNear(geom.Vec{X: 50, Y: -50}))
		})

		It("arrange columns downwards", func() {
			l := layoutOf(`
defaults: {stroke: none}
elements:
  - name: a
    type: align
    gap: {y: 5}
    cell: pack
    cellAnchor: w
    elements:
      - {name: x, type: rect, size: [20, 10]}
      - {name: y, type: rect, size: [40, 30]}
`)
			Expect(pointOf(l, "a.x.s").Y - pointOf(l, "a.y.n").Y).To(BeNumerically("~", 5, 1e-6))
			Expect(pointOf(l, "a.x.w").X).To(BeNumerically("~", pointOf(l, "a.y.w").X, 1e-6))
		})

		It("put all anchors onto one point without gap", func() {
			l := layoutOf(`
elements:
  - name: a
    type: align
    elements:
      - {name: x, type: square, size: 20, anchor: ne}
      - {name: y, type: circle, radius: 30, anchor: ne}
`)
			Expect(pointOf(l, "a.x.ne")).To(BeNear(pointOf(l, "a.y.ne")))
		})

		It("compute cells with min, avg and functions", func() {
			src := `
defaults: {stroke: none}
functions:
  "pitch(sizes)": "len(sizes) * 10"
elements:
  - name: a
    type: align
    gap: {x: 0}
    cell: CELL
    elements:
      - {name: x, type: square, size: 20}
      - {name: y, type: square, size: 40}
`
			for cell, d := range map[string]float64{"min": 20, "avg": 30, "max": 40, "pitch": 20} {
				l := layoutOf(strings.ReplaceAll(src, "CELL", cell))
				Expect(pointOf(l, "a.y.c").X-pointOf(l, "a.x.c").X).To(BeNumerically("~", d, 1e-6), cell)
			}
		})

		It("keep elements with at and place the whole", func() {
			l := layoutOf(`
defaults: {stroke: none}
elements:
  - name: a
    type: align
    gap: {x: 0}
    cell: pack
    at: (100;100)
    anchor: sw
    elements:
      - {name: x, type: square, size: 20}
      - {name: m, type: point, at: x.e}
      - {name: y, type: square, size: 20}
`)
			Expect(pointOf(l, "a.sw")).To(BeNear(geom.Vec{X: 100, Y: 100}))
			Expect(pointOf(l, "a.m")).To(BeNear(pointOf(l, "a.y.w")))
		})
	})

	Context("table", func() {
		const table = `
defaults: {stroke: none}
elements:
  - name: t
    type: table
    gap: {x: 10, y: 5}
    rows:
      - [{name: a, type: square, size: 20}, {name: b, type: rect, size: [60, 40]}]
      - [{name: c, type: rect, size: [30, 10], anchor: w}, ~]
      - repeat: {values: [1, 2], var: k}
        rows:
          - - repeat: 2
              elements:
                - {name: "r${k}${i}", type: square, size: 4}
`
		It("put the elements into columns and rows", func() {
			l := layoutOf(table)
			// columns: 30 and 60 wide, rows: 40, 10, 4, 4 high
			nw := pointOf(l, "t.nw")
			Expect(pointOf(l, "t.a.c").Sub(nw)).To(BeNear(geom.Vec{X: 15, Y: -20}))
			Expect(pointOf(l, "t.b.c").Sub(nw)).To(BeNear(geom.Vec{X: 40 + 30, Y: -20}))
			Expect(pointOf(l, "t.c.w").Sub(nw)).To(BeNear(geom.Vec{X: 0, Y: -45 - 5}))
			Expect(pointOf(l, "t.r20.c").Sub(nw)).To(BeNear(geom.Vec{X: 15, Y: -(40 + 5 + 10 + 5 + 4 + 5 + 2)}))
			Expect(pointOf(l, "t.r21.c").Sub(nw)).To(BeNear(geom.Vec{X: 70, Y: -(40 + 5 + 10 + 5 + 4 + 5 + 2)}))
			Expect(pointOf(l, "t.se").Sub(nw)).To(BeNear(geom.Vec{X: 100, Y: -(40 + 10 + 4 + 4 + 3*5)}))
		})

		It("use the same size for all cells", func() {
			l := layoutOf(strings.ReplaceAll(table, "gap: {x: 10, y: 5}", "cell: max\n    cellAnchor: nw"))
			nw := pointOf(l, "t.nw")
			Expect(pointOf(l, "t.b.nw").Sub(nw)).To(BeNear(geom.Vec{X: 60, Y: 0}))
			// c has its own anchor w: the middle of the left side of the cell
			Expect(pointOf(l, "t.c.nw").Sub(nw)).To(BeNear(geom.Vec{X: 0, Y: -55}))
			Expect(pointOf(l, "t.r11.nw").Sub(nw)).To(BeNear(geom.Vec{X: 60, Y: -80}))
		})

		It("turn texts into text elements", func() {
			svg := renderString(`elements: [{type: table, rows: [["one", ~, "two"]]}]`)
			Expect(svg).To(ContainSubstring(">one<"))
			Expect(svg).To(ContainSubstring(">two<"))
		})
	})

	DescribeTable("reject invalid arrangements",
		func(src, want string) {
			Expect(renderError(src)).To(MatchError(ContainSubstring(want)))
		},
		Entry("table without rows", `elements: [{type: table}]`, "a table needs rows"),
		Entry("cell with at", `elements: [{type: table, rows: [[{type: square, at: 0;0}]]}]`, "placed by the table"),
		Entry("rows for align", `elements: [{type: align, rows: [[{type: square}]]}]`, "only possible for a table"),
		Entry("rows for rect", `elements: [{type: rect, rows: [[{type: square}]]}]`, "only possible for align and table"),
		Entry("gap for rect", `elements: [{type: rect, gap: 3}]`, "gap is only possible"),
		Entry("flow", `elements: [{type: align, flow: down, elements: [{type: square}]}]`, "use gap"),
		Entry("cell anchor", `elements: [{type: table, cellAnchor: centroid, rows: [[{type: square}]]}]`, "compass direction"),
		Entry("cell function", `elements: [{type: align, gap: 1, cell: nope, elements: [{type: square}]}]`, "cell nope"),
		Entry("invalid gap", `elements: [{type: align, gap: {z: 1}, elements: [{type: square}]}]`, "z"),
		Entry("invalid row", `elements: [{type: table, rows: [3]}]`, "row (list of cells)"),
	)
})
