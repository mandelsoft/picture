package renderer

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

var _ = Describe("texts following lines", func() {
	glyphs := func(l *layout, name string) []*label {
		return Must(l.root.byName[name].labels(geom.Identity(), true))
	}
	It("sets the characters along the line in reading direction above it", func() {
		l := layoutOf(`
elements:
  - {name: r, type: line, from: 0;0, to: 200;0, text: {value: abc, follow: true}}
  - {name: w, type: line, from: 200;-50, to: 0;-50, text: {value: abc, follow: true}}
`)
		for _, name := range []string{"r", "w"} {
			gs := glyphs(l, name)
			Expect(gs).To(HaveLen(3))
			y := gs[0].x.T.Y
			for i, g := range gs {
				Expect(g.b.lines).To(Equal([]string{string("abc"[i])}))
				Expect(g.x.Rot).To(BeNumerically("~", 0, 1e-6))
				Expect(g.x.T.Y).To(BeNumerically("~", y, 1e-6))
				if i > 0 {
					Expect(g.x.T.X).To(BeNumerically(">", gs[i-1].x.T.X))
				}
			}
		}
		Expect(glyphs(l, "r")[0].x.T.Y).To(BeNumerically("<", 0))
		Expect(glyphs(l, "w")[0].x.T.Y).To(BeNumerically("<", 50))
	})
	It("stacks the lines beside the line, centered with side center", func() {
		l := layoutOf(`
elements:
  - {name: a, type: line, from: 0;0, to: 200;0, text: {value: "x\ny", follow: true}}
  - {name: b, type: line, from: 0;-100, to: 200;-100, text: {value: "x\ny", follow: true, side: below}}
  - {name: c, type: line, from: 0;-200, to: 200;-200, text: {value: "x\ny\nz", follow: true, side: center}}
`)
		a, b, c := glyphs(l, "a"), glyphs(l, "b"), glyphs(l, "c")
		// above: the last line next to the line
		Expect(a[0].x.T.Y).To(BeNumerically("<", a[1].x.T.Y))
		Expect(a[1].x.T.Y).To(BeNumerically("<", 0))
		// below: the first line next to the line
		Expect(b[0].x.T.Y).To(BeNumerically(">", 100))
		Expect(b[1].x.T.Y).To(BeNumerically(">", b[0].x.T.Y))
		// centered: the middle line on the line
		Expect(c[1].x.T.Y).To(BeNumerically("~", 200, 1e-6))
		Expect(c[0].x.T.Y).To(BeNumerically("<", 200))
		Expect(c[2].x.T.Y).To(BeNumerically(">", 200))
	})
	It("follows curves", func() {
		l := layoutOf(`
elements:
  - {name: a, type: line, from: 0;0, to: 200;0, via: [100;60], route: curved, text: {value: abcdefghij, follow: true}}
`)
		gs := glyphs(l, "a")
		Expect(gs[0].x.Rot).To(BeNumerically(">", 1))
		Expect(gs[len(gs)-1].x.Rot).To(BeNumerically("<", -1))
	})
	It("sets labels of shapes between two points along their outline", func() {
		l := layoutOf(`
elements:
  - {name: s, type: oval, from: 0;0, to: 200;0, thickness: 60, labels: [{value: abcdef, follow: true}]}
`)
		s := l.root.byName["s"]
		var out []geom.Vec
		for _, v := range s.outline.Flat {
			out = append(out, s.frame().Apply(v))
		}
		for _, g := range glyphs(l, "s") {
			Expect(geom.Inside(out, g.x.T)).To(BeFalse())
			Expect(g.x.T.Y).To(BeNumerically("<", -30))
		}
	})
	It("draws a background as band around the text", func() {
		l := layoutOf(`
elements:
  - {name: a, type: line, from: 0;0, to: 200;0, via: [100;50], route: curved, text: {value: "ab
cd", follow: true, background: white}}
`)
		gs := glyphs(l, "a")
		Expect(gs[0].band).NotTo(BeEmpty())
		Expect(gs[0].bandText.Background).To(Equal("white"))
		for _, g := range gs {
			Expect(geom.Inside(gs[0].band, g.x.T)).To(BeTrue())
		}
		for _, g := range gs[1:] {
			Expect(g.band).To(BeEmpty())
		}
	})
	It("builds curved texts with the band as outline", func() {
		l := layoutOf(`
elements:
  - {name: t, type: curvedtext, points: [[0, 0], [100, 40], [200, 0]], route: curved, text: {value: "a curved
text"}, fill: yellow}
  - name: c
    type: circle
    at: t.c + (0;-100)
    labels: [{element: {name: l, type: curvedtext, points: [[-40, 0], [0, 20], [40, 0]], route: curved, text: arch}, position: n, anchor: s}]
`)
		t := l.root.byName["t"]
		Expect(t.curved).To(HaveLen(len("acurvedtext")))
		var band []geom.Vec
		for _, v := range t.outline.Flat {
			band = append(band, t.frame().Apply(v))
		}
		for _, g := range glyphs(l, "t") {
			Expect(geom.Inside(band, g.x.T)).To(BeTrue())
		}
		bb := pathBox(band)
		Expect(bb.Width()).To(BeNumerically("~", t.w, 1e-6))
		// as label above the circle
		c, lb := l.root.byName["c"], l.root.byName["l"]
		Expect(Must(lb.anchor("s")).Y).To(BeNumerically("<=", Must(c.anchor("n")).Y))
		Expect(Must(lb.anchor("s")).Y).To(BeNumerically(">", Must(c.anchor("n")).Y-5))
	})
	It("cuts or rounds the corners of the band", func() {
		l := layoutOf(`
elements:
  - {name: p, type: curvedtext, points: [[0, 0], [200, 0]], text: abc}
  - {name: r, type: curvedtext, points: [[0, 0], [200, 0]], text: abc, corners: {size: 5, style: round}}
  - {name: c, type: curvedtext, points: [[0, 0], [200, 0]], text: abc, corners: [{which: [1], size: 5}]}
  - {name: f, type: line, from: 0;-50, to: 200;-50, text: {value: abc, follow: true, background: white, radius: 4}}
`)
		box := func(name string) geom.Rect { return pathBox(l.root.byName[name].curvedBand) }
		Expect(box("r")).To(Equal(box("p")))
		Expect(len(l.root.byName["r"].curvedBand)).To(BeNumerically(">", len(l.root.byName["p"].curvedBand)+20))
		Expect(len(l.root.byName["c"].curvedBand)).To(BeNumerically(">", len(l.root.byName["p"].curvedBand)))
		Expect(len(glyphs(l, "f")[0].band)).To(BeNumerically(">", 20))
	})
	It("reports invalid curved texts", func() {
		Expect(renderError(`
elements:
  - {type: curvedtext, points: [[0, 0]], text: x}
`)).To(MatchError(ContainSubstring("at least 2 points")))
		Expect(renderError(`
elements:
  - {type: curvedtext, points: [[0, 0], [9, 0]]}
`)).To(MatchError(ContainSubstring("needs a text")))
		Expect(renderError(`
elements:
  - {type: curvedtext, points: [[0, 0], [9, 0]], text: x, size: [9, 9]}
`)).To(MatchError(ContainSubstring("size of a curvedtext")))
		Expect(renderError(`
elements:
  - {type: curvedtext, points: [[0, 0], [9, 0]], text: x, route: manhattan}
`)).To(MatchError(ContainSubstring("invalid route")))
	})
	It("sets labels of shapes along their outline at their compass position", func() {
		l := layoutOf(`
elements:
  - {name: c, type: circle, radius: 50, labels: [{value: top, follow: true, gap: 4}, {value: inner, follow: true, inside: true, position: s}]}
`)
		gs := glyphs(l, "c")
		Expect(gs).To(HaveLen(8))
		for _, g := range gs[:3] {
			// above the circle, outside of it
			Expect(g.x.T.Y).To(BeNumerically("<", -50))
			Expect(g.x.T.Len()).To(BeNumerically(">", 54))
		}
		for _, g := range gs[3:] {
			Expect(g.x.T.Y).To(BeNumerically(">", 0))
			Expect(g.x.T.Len()).To(BeNumerically("<", 50))
		}
		Expect(renderError(`
elements:
  - {type: circle, labels: [{value: x, follow: true, position: mid}]}
`)).To(MatchError(ContainSubstring("use a compass direction")))
	})
	It("reports invalid uses", func() {
		Expect(renderError(`
elements:
  - {type: box, text: {value: x, follow: true}}
`)).To(MatchError(ContainSubstring("follow is only possible for texts of lines")))
		Expect(renderError(`
elements:
  - {type: line, from: 0;0, to: 99;0, text: {value: x, follow: true, rotate: 10}}
`)).To(MatchError(ContainSubstring("not possible with follow")))
	})
})
