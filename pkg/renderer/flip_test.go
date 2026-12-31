package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
	"go.yaml.in/yaml/v3"
)

var _ = Describe("flip", func() {
	vertex := func(flip string) geom.Vec {
		f := ""
		if flip != "" {
			f = ", flip: " + flip
		}
		l := layoutOf("elements:\n  - {name: p, type: polygon, points: [[0, 0], [40, 0], [0, 20]]" + f + "}\n")
		p, err := l.root.byName["p"].localAnchor("v2")
		Expect(err).To(Succeed())
		return p.Sub(l.root.byName["p"].lc)
	}
	near := func(p geom.Vec, x, y float64) {
		Expect(p.X).To(BeNumerically("~", x, 1e-6))
		Expect(p.Y).To(BeNumerically("~", y, 1e-6))
	}
	It("mirrors at the named axes and angles (named anchors follow)", func() {
		// v2 (40;0): the right lower corner, y down in local coordinates
		o := vertex("")
		h := vertex("horizontal")
		near(h, -o.X, o.Y)
		v := vertex("vertical")
		near(v, o.X, -o.Y)
		d := vertex("diagonal")
		near(d, -o.Y, -o.X)
		a := vertex("antidiagonal")
		near(a, o.Y, o.X)
		near(vertex("90"), h.X, h.Y)
		near(vertex("0"), v.X, v.Y)
	})
	It("rejects unknown axes", func() {
		var f spec.Flip
		Expect(yaml.Unmarshal([]byte("sideways"), &f)).To(MatchError(ContainSubstring("flip: horizontal, vertical")))
	})
})

var _ = Describe("labels of flipped shapes", func() {
	size := func(el string) (float64, float64) {
		n := layoutOf("elements:\n  - " + el + "\n").root.byName["a"]
		return n.w, n.h
	}
	It("fit a label not mirrored into the mirrored shape", func() {
		w, h := size(`{name: a, type: box, text: "a long label of a box"}`)
		fw, fh := size(`{name: a, type: box, text: "a long label of a box", flip: diagonal, warpTexts: keep}`)
		// after the mirroring the box is as wide as the unmirrored one
		Expect(fw).To(BeNumerically("~", w, 0.5))
		Expect(fh).To(BeNumerically(">=", h-0.5))
		mw, mh := size(`{name: a, type: box, text: "a long label of a box", flip: diagonal}`)
		// mirrored with the shape: the sides swap
		Expect(mw).To(BeNumerically("~", h, 0.5))
		Expect(mh).To(BeNumerically("~", w, 0.5))
	})
})

var _ = Describe("gradients of flipped elements", func() {
	It("mirrors the angle, the center and reverses conic gradients", func() {
		g := &spec.Gradient{Type: "conic", Angle: spec.Angle{Value: 30}, Center: &spec.GradientPoint{Frac: &spec.Vec2{X: 0.2, Y: 0.7}},
			Stops: []spec.Stop{{Color: "red", Offset: f64(0)}, {Color: "blue", Offset: f64(0.25)}}}
		m := flipGradient(g, 90)
		Expect(m.Angle.Degrees()).To(BeNumerically("~", 150, 1e-9))
		Expect(m.Center.Frac.X).To(BeNumerically("~", 0.8, 1e-9))
		Expect(m.Center.Frac.Y).To(BeNumerically("~", 0.7, 1e-9))
		Expect(m.Stops[0].Color).To(Equal("blue"))
		Expect(*m.Stops[0].Offset).To(BeNumerically("~", 0.75, 1e-9))
		Expect(g.Angle.Degrees()).To(Equal(30.0))
	})
	It("rejects unknown paints to omit", func() {
		Expect(renderError("elements:\n  - {type: box, flip: horizontal, omitFlip: color}\n")).To(MatchError(ContainSubstring("omitFlip: fill, stroke, text, fade or blur expected")))
	})
})

func f64(v float64) *float64 { return &v }

var _ = Describe("texts of flipped elements", func() {
	It("keeps them texts with the mirroring as map", func() {
		svg := renderString("elements:\n  - {type: box, text: abc, flip: horizontal}\n")
		Expect(svg).To(ContainSubstring("<text"))
		Expect(svg).To(ContainSubstring("matrix(-1 "))
	})
	It("draws them as outlines with a projection", func() {
		svg := renderString("elements:\n  - {type: box, text: abc, flip: horizontal, project: {shape: cylinder, axis: vertical}}\n")
		Expect(svg).NotTo(ContainSubstring("<text"))
	})
})
