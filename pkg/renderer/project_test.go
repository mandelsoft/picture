package renderer

import (
	"math"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("projections", func() {
	box := geom.Rect{Min: geom.Vec{X: -60, Y: -30}, Max: geom.Vec{X: 60, Y: 30}, Valid: true}
	deg := func(v float64) *spec.Angle { return &spec.Angle{Value: v} }

	It("wrap around a cylinder", func() {
		f, err := projectMap(&spec.Project{Shape: "cylinder", Wrap: deg(180)}, box)
		Expect(err).NotTo(HaveOccurred())
		// the middle stays, the edges are at the radius 120/pi
		Expect(f(geom.Vec{})).To(Equal(geom.Vec{}))
		r := 120 / math.Pi
		e := f(geom.Vec{X: 60, Y: 10})
		Expect(e.X).To(BeNumerically("~", r, 1e-9))
		Expect(e.Y).To(BeNumerically("~", 10, 1e-9))
	})

	It("raise the back of tilted cylinders and narrow cones", func() {
		f, _ := projectMap(&spec.Project{Shape: "cylinder", Tilt: deg(30)}, box)
		Expect(f(geom.Vec{X: 60}).Y).To(BeNumerically("<", 0))
		g, _ := projectMap(&spec.Project{Shape: "cone", Top: func() *float64 { v := 0.0; return &v }()}, box)
		Expect(g(geom.Vec{X: 60, Y: -30}).X).To(BeNumerically("~", 0, 1e-9))
		Expect(g(geom.Vec{X: 60, Y: 30}).X).To(BeNumerically(">", 30))
	})

	It("map spheres in both directions", func() {
		f, _ := projectMap(&spec.Project{Shape: "sphere", Wrap: deg(180)}, box)
		p := f(geom.Vec{X: 60, Y: 30})
		Expect(p.X).To(BeNumerically("<", 120/math.Pi))
		Expect(p.Y).To(BeNumerically("<", 30))
	})

	It("project shapes and instances", func() {
		svg := renderString("elements:\n  - {type: box, size: [120, 60], project: sphere}\n")
		Expect(svg).To(MatchRegexp(`<path d="M [^"]{200,}"`))
		Expect(renderString("components:\n  c:\n    elements: [{type: box}, {type: text, text: A}]\nelements:\n  - {type: c, project: {shape: cone, tilt: 10}}\n")).To(ContainSubstring("<path"))
	})

	It("report invalid projections", func() {
		Expect(renderError("elements:\n  - {type: box, project: cube}\n")).To(MatchError(ContainSubstring(`invalid shape "cube"`)))
		Expect(renderError("elements:\n  - {type: box, project: {shape: cylinder, axis: diagonal}}\n")).To(MatchError(ContainSubstring("invalid axis")))
		Expect(renderError("elements:\n  - {type: box, project: {shape: cylinder, wrap: 400}}\n")).To(MatchError(ContainSubstring("at most 360")))
		Expect(renderError("elements:\n  - {type: box, project: {shape: cylinder, tilt: 85}}\n")).To(MatchError(ContainSubstring("less than 80")))
		Expect(renderError("elements:\n  - {type: box, project: {shape: cone, top: 2}}\n")).To(MatchError(ContainSubstring("between 0 and 1")))
		Expect(renderError("elements:\n  - {type: point, project: sphere}\n")).To(MatchError(ContainSubstring("not possible for a point")))
	})
})
