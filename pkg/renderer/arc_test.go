package renderer

import (
	"math"
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("arcs", func() {
	layout := func(src string) *Scene {
		return Must(Layout(Must(spec.Parse([]byte(src)))))
	}
	box := func(pts []geom.Vec) geom.Rect {
		var r geom.Rect
		for _, p := range pts {
			r.Add(p)
		}
		return r
	}
	// the distances of the points from the circle through three points
	onCircle := func(pts []geom.Vec) float64 {
		m, r, _, _, ok := circleThrough(pts[0], pts[len(pts)/2], pts[len(pts)-1])
		Expect(ok).To(BeTrue())
		d := 0.0
		for _, p := range pts {
			d = math.Max(d, math.Abs(p.Dist(m)-r))
		}
		return d
	}

	It("closes sectors by their chord", func() {
		sc := layout("elements:\n  - {type: circle, radius: 40, sector: {from: 0, to: 180, chord: true}}\n  - {type: rect, size: [80, 60], sector: {from: 0, to: 90, chord: true}, at: (200;0)}\n")
		half := sc.Items[0].(*Shape)
		// a half circle: the chord is the diameter, no ray to the center
		Expect(half.Box.Height()).To(BeNumerically("~", 40, 1e-6))
		Expect(half.Box.Width()).To(BeNumerically("~", 80, 1e-6))
		// the rectangle: the corner and the chord (a triangle)
		Expect(sc.Items[1].(*Shape).Box.Width()).To(BeNumerically("~", 40, 1e-6))
		Expect(renderError("elements:\n  - {type: circle, sector: {from: 0, to: 90, chord: true, inner: 0.5}}\n")).To(MatchError(ContainSubstring("chord is not possible with inner")))
	})

	It("draws lines as arcs with a height or through a via point", func() {
		sc := layout(`elements:
  - {type: line, from: (0;0), to: (100;0), route: arc}
  - {type: line, from: (0;0), to: (100;0), route: arc, bend: -50}
  - {type: line, from: (0;0), via: [(50;30)], to: (100;0), route: arc}
`)
		a := sc.Items[0].(*Line)
		Expect(onCircle(a.Points)).To(BeNumerically("<", 1e-6))
		// the default height: 25% of the distance, to the left (up)
		Expect(box(a.Points).Min.Y).To(BeNumerically("~", -25, 0.5))
		Expect(box(a.Points).Max.Y).To(BeNumerically("~", 0, 1e-6))
		// bend -50: a half circle to the right (down)
		b := sc.Items[1].(*Line)
		Expect(box(b.Points).Max.Y).To(BeNumerically("~", 50, 0.5))
		Expect(box(b.Points).Min.Y).To(BeNumerically("~", 0, 1e-6))
		c := sc.Items[2].(*Line)
		Expect(onCircle(c.Points)).To(BeNumerically("<", 1e-6))
		Expect(box(c.Points).Min.Y).To(BeNumerically("~", -30, 0.5))
	})

	It("measures gaps along the arc and closes arcs by the chord", func() {
		sc := layout("elements:\n  - {type: line, from: (0;0), to: (100;0), route: arc, bend: 50, gap: 10}\n  - {type: line, from: (0;0), via: [(50;30)], to: (100;0), route: arc, closed: true, fill: gold}\n")
		g := sc.Items[0].(*Line).Points
		// on the half circle of radius 50 around (50;0): 10 along the arc
		Expect(g[0].Dist(geom.Vec{X: 50, Y: 0})).To(BeNumerically("~", 50, 1e-6))
		Expect(math.Acos((g[0].X-50)/-50) * 50).To(BeNumerically("~", 10, 1e-6))
		Expect(sc.Items[1].(*Line).Closed).To(BeTrue())
	})

	It("reports invalid arcs", func() {
		Expect(renderError("elements:\n  - {type: line, from: (0;0), via: [(20;20), (40;20)], to: (100;0), route: arc}\n")).To(MatchError(ContainSubstring("at most one via point")))
		Expect(renderError("elements:\n  - {type: line, from: (0;0), via: [(20;20)], to: (100;0), route: arc, bend: 10}\n")).To(MatchError(ContainSubstring("bend is not possible with via")))
		Expect(renderError("elements:\n  - {type: line, from: (0;0), to: (100;0), route: arc, corners: 5}\n")).To(MatchError(ContainSubstring("corners are not possible for arc routes")))
	})
})

var _ = Describe("relative points of lines", func() {
	It("are relative to the previous point, of element ends to the point before the clipping", func() {
		sc := Must(Layout(Must(spec.Parse([]byte(`elements:
  - {name: a, type: box, size: [60, 30], at: (0;0)}
  - {type: line, from: (100;0), via: [+(0;-30), +60@0], to: +30@90}
  - {type: line, from: a.*, to: +100@0}
`)))))
		p := sc.Items[1].(*Line).Points
		Expect(p).To(HaveLen(4))
		// canvas coordinates: y down
		Expect(p[1].Dist(geom.Vec{X: 100, Y: 30})).To(BeNumerically("<", 1e-9))
		Expect(p[2].Dist(geom.Vec{X: 160, Y: 30})).To(BeNumerically("<", 1e-9))
		Expect(p[3].Dist(geom.Vec{X: 160, Y: 0})).To(BeNumerically("<", 1e-9))
		// from the center of a, clipped at its outline
		q := sc.Items[2].(*Line).Points
		Expect(q[0].Dist(geom.Vec{X: 30, Y: 0})).To(BeNumerically("<", 1e-9))
		Expect(q[1].Dist(geom.Vec{X: 100, Y: 0})).To(BeNumerically("<", 1e-9))
	})

	It("are only possible after the start of lines", func() {
		Expect(renderError("elements:\n  - {type: line, from: +10@0, to: (0;0)}\n")).To(MatchError(ContainSubstring("the start of a line cannot be relative")))
		Expect(renderError("elements:\n  - {type: box, at: +(10;0)}\n")).To(MatchError(ContainSubstring("only possible for via and to of lines")))
	})
})

var _ = Describe("open edges of sectors", func() {
	It("leave parts of the border without stroke", func() {
		svg := renderString("elements:\n  - {type: circle, radius: 40, sector: {from: 0, to: 180, chord: true}, fill: gold, openEdges: [chord]}\n")
		// the fill: the closed segment; the stroke: the arc only (open)
		Expect(svg).To(MatchRegexp(`<path d="M 40 0 A [^"]*Z"[^>]* fill="#ffd700" stroke="none"`))
		Expect(svg).To(MatchRegexp(`<path d="M 40 0 A [^"Z]*"[^>]* fill="none" stroke="#000000"`))
		sc := Must(Layout(Must(spec.Parse([]byte("elements:\n  - {type: circle, radius: 40, sector: {from: 0, to: 90}, openEdges: [rays]}\n  - {type: circle, radius: 40, sector: {from: 0, to: 180, inner: 0.5}, openEdges: [arc, inner], at: (100;0)}\n")))))
		// the arc only: one subpath; the ring segment: the two rays
		ops := func(p Path) string {
			var b strings.Builder
			for _, s := range p {
				b.WriteByte(s.Op)
			}
			return b.String()
		}
		Expect(ops(sc.Items[0].(*Shape).StrokePath)).NotTo(ContainSubstring("Z"))
		Expect(strings.Count(ops(sc.Items[0].(*Shape).StrokePath), "M")).To(Equal(1))
		Expect(strings.Count(ops(sc.Items[1].(*Shape).StrokePath), "M")).To(Equal(2))
	})

	It("reports invalid parts", func() {
		Expect(renderError("elements:\n  - {type: circle, sector: {from: 0, to: 90}, openEdges: [chord]}\n")).To(MatchError(ContainSubstring(`invalid part "chord"`)))
		Expect(renderError("elements:\n  - {type: circle, sector: {from: 0, to: 90, chord: true}, openEdges: [rays]}\n")).To(MatchError(ContainSubstring(`invalid part "rays"`)))
		Expect(renderError("elements:\n  - {type: circle, sector: {from: 0, to: 360, inner: 0.5}, openEdges: [arc]}\n")).To(MatchError(ContainSubstring("not possible for full sectors")))
	})
})

var _ = Describe("flash lines", func() {
	It("draws a routed line as a lightning bolt with two corners", func() {
		l := layoutOf("elements:\n  - {name: a, type: line, from: (0;0), to: (100;0), flash: true}\n  - {name: b, type: line, from: (0;0), to: (100;0), route: arc, flash: 10}\n")
		a := l.root.byName["a"]
		// forward beyond the middle on one side, back to the other side
		var maxY, minY float64
		for _, p := range a.pts {
			maxY, minY = math.Max(maxY, p.Y), math.Min(minY, p.Y)
		}
		Expect(maxY - minY).To(BeNumerically("~", 18, 1e-6))
		Expect(a.pts[0]).To(Equal(geom.Vec{}))
		Expect(a.pts[len(a.pts)-1].X).To(BeNumerically("~", 100, 1e-9))
		Expect(len(l.root.byName["b"].pts)).To(BeNumerically(">", 4))
		// the corners closer together
		c := layoutOf("elements:\n  - {name: c, type: line, from: (0;0), to: (100;0), flash: {amplitude: 10, width: 4%}}\n").root.byName["c"]
		var xs []float64
		for _, p := range c.pts {
			if math.Abs(math.Abs(p.Y)-10) < 1e-9 {
				xs = append(xs, p.X)
			}
		}
		Expect(xs).To(HaveLen(2))
		Expect(xs[0] - xs[1]).To(BeNumerically("~", 4, 1e-9))
		Expect(renderError("elements:\n  - {type: line, from: (0;0), to: (100;0), flash: {width: 120%}}\n")).To(MatchError(ContainSubstring("width must be between")))
		Expect(renderError("elements:\n  - {type: box, flash: true}\n")).To(MatchError(ContainSubstring("flash is only possible for lines")))
		Expect(renderError("elements:\n  - {type: line, from: (0;0), to: (100;0), route: flash, flash: true}\n")).To(MatchError(ContainSubstring("not possible for flash routes")))
	})
})
