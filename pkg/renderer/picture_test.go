package renderer

import (
	"os"
	"path/filepath"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

var _ = Describe("Placement", func() {
	It("places elements relative to others and by flow", func() {
		l := layoutOf(`
elements:
  - {name: a, type: rect, size: [100, 50], at: 0;0}
  - {name: b, type: rect, size: [80, 40], at: "a.e + (10;0)", anchor: w}
  - {name: c, type: circle, radius: 20, at: a.n, anchor: s}
  - {name: d, type: square, size: 20}
`)
		Expect(user(l, "a", "ne")).To(BeNear(geom.Vec{X: 50, Y: 25}))
		Expect(user(l, "a", "v4")).To(BeNear(geom.Vec{X: -50, Y: -25}))
		Expect(user(l, "b", "center")).To(BeNear(geom.Vec{X: 100, Y: 0}))
		Expect(user(l, "b", "@90")).To(BeNear(geom.Vec{X: 100, Y: 20}))
		Expect(user(l, "c", "center")).To(BeNear(geom.Vec{X: 0, Y: 45}))
		// flow: d follows c to the right
		Expect(user(l, "d", "w")).To(BeNear(geom.Vec{X: 20, Y: 45}))
	})

	It("rotates elements", func() {
		l := layoutOf(`
elements:
  - {name: a, type: rect, size: [100, 50], rotate: 90}
  - {name: b, type: rect, size: [10, 10], at: a.e, anchor: w, rotate: 45}
`)
		// rotated by 90° counterclockwise: the east anchor points up
		Expect(user(l, "a", "e")).To(BeNear(geom.Vec{Y: 50}))
		// b's west anchor is at a.e; its center lies 5 units in direction 45°
		exp := geom.Vec{Y: 50}.Add(geom.Vec{X: 5 * 0.7071067811865476, Y: 5 * 0.7071067811865476})
		Expect(user(l, "b", "c")).To(BeNear(exp))
	})

	It("clips lines at the borders of elements", func() {
		l := layoutOf(`
elements:
  - {name: a, type: rect, size: [80, 40], at: 0;0}
  - {name: b, type: circle, radius: 20, at: 200;0}
  - {name: l, type: line, from: a.*, to: b.*}
  - {name: m, type: line, from: a.*, to: 100;100}
`)
		Expect(user(l, "l", "start")).To(BeNear(geom.Vec{X: 40}))
		Expect(user(l, "l", "end")).To(BeNear(geom.Vec{X: 180}, 0.01))
		// towards (100;100) the line leaves the rect through its top edge
		Expect(user(l, "m", "start")).To(BeNear(geom.Vec{X: 20, Y: 20}))
	})

	It("puts anchors on selected cut corners", func() {
		l := layoutOf(`
elements:
  - {name: a, type: rect, size: [100, 50], corners: {which: [ne], size: 10}, anchor: c}
`)
		// the ne anchor lies on the cut edge, on the ray to the box corner
		ne := user(l, "a", "ne")
		Expect(ne.X).To(BeNumerically("<", 50))
		Expect(ne.X).To(BeNumerically(">", 40))
		Expect(ne.Y).To(BeNumerically("<", 25))
		Expect(user(l, "a", "nw")).To(BeNear(geom.Vec{X: -50, Y: 25}))
	})
})

var _ = Describe("Rendering", func() {
	DescribeTable("reports errors",
		func(src string) {
			renderError(src)
		},
		Entry(nil, "elements: [{type: blob}]"),
		Entry(nil, "elements: [{name: a, at: b.c}]"),
		Entry(nil, "elements: [{name: a, at: a.n}]"),
		Entry(nil, "elements: [{name: a, at: b.n}, {name: b, at: a.n}]"),
		Entry(nil, "elements: [{type: circle, corners: 5}]"),
		Entry(nil, "elements: [{name: a}, {name: a}]"),
		Entry(nil, "elements: [{name: a}, {at: a.*}]"),
		Entry(nil, "elements: [{type: line, from: '0,0'}]"),
		Entry(nil, "elements: [{name: a, anchor: xx}]"),
		Entry(nil, "elements: [{fill: {pattern: unknown}}]"),
		Entry(nil, "elements: [{fill: nocolor}]"),
		Entry(nil, "elements: [{type: line, from: '0,0', to: '1,1', arrow: blob}]"),
	)

	It("renders all examples", func() {
		files, _ := filepath.Glob("../../examples/*.yaml")
		more, _ := filepath.Glob("../../examples/*/*.yaml")
		files = append(files, more...)
		Expect(files).NotTo(BeEmpty())
		for _, file := range files {
			data := Must(os.ReadFile(file))
			svg := Must(renderYAML(data, Options{BaseDir: filepath.Dir(file)}))
			Expect(wellFormed(svg)).To(Succeed(), file)
		}
	})

	It("renders paint servers, filters and escaped texts", func() {
		s := renderString(`
elements:
  - name: a
    fill: {gradient: {type: radial, stops: [white, "red 100%"]}}
    shadow: true
    opacity: 0.5
    text: "a & b <c>"
  - fill: {pattern: pct50, color: blue}
    stroke: "2 dashdot rgba(0,0,0,0.5)"
  - {type: line, from: a.w, to: a.e, arrow: both}
`)
		for _, exp := range []string{"<radialGradient", "<pattern", "<filter", `opacity="0.5"`, "a &amp; b &lt;c&gt;", `stroke-dasharray="8 6 2 6"`, `stroke-opacity="0.5"`} {
			Expect(s).To(ContainSubstring(exp))
		}
	})
})
