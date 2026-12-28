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

var _ = Describe("wavy strokes", func() {
	layout := func(src string) *Scene {
		return Must(Layout(Must(spec.Parse([]byte(src)))))
	}
	points := func(p Path) []geom.Vec {
		var pts []geom.Vec
		for _, s := range p {
			pts = append(pts, s.Points...)
		}
		return pts
	}

	It("makes the outline of shapes wavy, the corners stay", func() {
		sc := layout("elements:\n  - {type: box, size: [100, 60], stroke: {wave: {amplitude: 4, length: 20}}}\n  - {type: box, size: [100, 60], at: (200;0)}\n")
		w, p := sc.Items[0].(*Shape), sc.Items[1].(*Shape)
		Expect(w.Geometry).To(Equal("path"))
		Expect(p.Geometry).To(Equal("rect"))
		// the waves go out and in by the amplitude
		Expect(w.Box.Width()).To(BeNumerically("~", 108, 0.5))
		Expect(w.Box.Height()).To(BeNumerically("~", 68, 0.5))
		// the corners are points of the outline
		pts := points(w.Outline)
		Expect(pts).To(ContainElement(WithTransform(func(v geom.Vec) bool {
			return v.Dist(geom.Vec{X: -50, Y: -30}) < 1e-6 || v.Dist(geom.Vec{X: -50, Y: 30}) < 1e-6
		}, BeTrue())))
	})

	It("keeps the heights in the interval", func() {
		sc := layout("elements:\n  - {type: circle, radius: 50, stroke: {wave: {length: 10, heights: [2, 3], seed: 7}}}\n")
		for _, v := range points(sc.Items[0].(*Shape).Outline) {
			d := v.Len()
			Expect(d).To(BeNumerically(">=", 50-3-0.1))
			Expect(d).To(BeNumerically("<=", 50+3+0.1))
		}
	})

	It("waves scallops outwards and gives the same picture for the same seed", func() {
		sc := layout("elements:\n  - {type: circle, radius: 50, stroke: {wave: {form: scallop, amplitude: 4}}}\n  - {type: circle, radius: 50, at: (200;0), stroke: {wave: {heights: 50%, seed: 3}}}\n  - {type: circle, radius: 50, at: (400;0), stroke: {wave: {heights: 50%, seed: 3}}}\n")
		for _, v := range points(sc.Items[0].(*Shape).Outline) {
			Expect(v.Len()).To(BeNumerically(">=", 50-0.1))
		}
		p1, p2 := points(sc.Items[1].(*Shape).Outline), points(sc.Items[2].(*Shape).Outline)
		Expect(p1).To(HaveLen(len(p2)))
		for i := range p1 {
			Expect(p1[i].Dist(p2[i].Sub(p2[0]).Add(p1[0]))).To(BeNumerically("<", 1e-6))
		}
	})

	It("makes lines wavy, their ends stay", func() {
		sc := layout("elements:\n  - {type: line, from: (0;0), to: (200;0), stroke: {wave: {amplitude: 5, length: 20}}}\n")
		l := sc.Items[0].(*Line)
		pts := points(l.Path)
		Expect(len(pts)).To(BeNumerically(">", 20))
		Expect(pts[0].Dist(geom.Vec{})).To(BeNumerically("<", 1e-6))
		Expect(pts[len(pts)-1].Dist(geom.Vec{X: 200})).To(BeNumerically("<", 1e-6))
		var r geom.Rect
		for _, p := range pts {
			r.Add(p)
		}
		Expect(r.Height()).To(BeNumerically("~", 10, 0.5))
	})

	It("reports wrong settings", func() {
		Expect(renderError("elements:\n  - {type: box, stroke: {wave: {form: spiral}}}\n")).To(MatchError(ContainSubstring("unknown form \"spiral\"")))
		Expect(renderError("elements:\n  - {type: box, stroke: {wave: {heights: 150%}}}\n")).To(MatchError(ContainSubstring("a variation between 0 and 100%")))
		Expect(renderError("elements:\n  - {type: box, stroke: {wave: {heights: [1, 2, 3]}}}\n")).To(MatchError(ContainSubstring("the interval [min, max] expected")))
		Expect(renderError("elements:\n  - {type: box, openEdges: [n], stroke: {wave: true}}\n")).To(MatchError(ContainSubstring("wave is not possible with open edges")))
	})
})

var _ = Describe("autosize", func() {
	size := func(src string) (float64, float64) {
		n := layoutOf(src).root.byName["a"]
		Expect(n).NotTo(BeNil())
		return n.w, n.h
	}
	It("grows a box with its label, only the free sides", func() {
		w, h := size("elements: [{name: a, type: box, text: x}]")
		Expect(w).To(Equal(80.0))
		Expect(h).To(Equal(50.0))
		w, _ = size("elements: [{name: a, type: box, text: \"a really rather long label\"}]")
		Expect(w).To(BeNumerically(">", 80))
		w, h = size("elements: [{name: a, type: box, width: 60, text: \"a really rather long label\"}]")
		Expect(w).To(Equal(60.0))
		Expect(h).To(Equal(50.0))
		_, h = size("elements: [{name: a, type: box, width: 60, text: {value: \"a really rather long label to wrap\", wrap: true}}]")
		Expect(h).To(BeNumerically(">", 50))
	})
	It("keeps the default size with fit: false", func() {
		w, _ := size("elements: [{name: a, type: box, fit: false, text: \"a really rather long label\"}]")
		Expect(w).To(Equal(80.0))
	})
	It("grows circles on both sides", func() {
		w, h := size("elements: [{name: a, type: circle, text: \"a long circle label\"}]")
		Expect(w).To(BeNumerically(">", 50))
		Expect(w).To(Equal(h))
	})
})

var _ = Describe("stamps and aligned waves", func() {
	box := func(src string) geom.Rect {
		n := layoutOf(src).root.byName["a"]
		Expect(n).NotTo(BeNil())
		var bb geom.Rect
		for _, p := range n.outline.Flat {
			bb.Add(p)
		}
		return bb
	}
	It("bites stamps into the outline", func() {
		bb := box("elements: [{name: a, type: box, size: [100, 60], stroke: {wave: {form: stamp}}}]")
		Expect(bb.Width()).To(BeNumerically("~", 100, 0.01))
		Expect(bb.Height()).To(BeNumerically("~", 60, 0.01))
	})
	It("keeps inner waves inside of the outline and outer ones outside", func() {
		bb := box("elements: [{name: a, type: box, size: [100, 60], stroke: {align: inner, wave: {form: zigzag, amplitude: 4}}}]")
		Expect(bb.Width()).To(BeNumerically("<=", 100.01))
		Expect(bb.Width()).To(BeNumerically(">", 99))
		bb = box("elements: [{name: a, type: box, size: [100, 60], stroke: {align: outer, wave: {form: zigzag, amplitude: 4}}}]")
		// the tips inside on the outline (moved by the stroke width), the
		// waves outside: twice the amplitude on each side
		Expect(bb.Width()).To(BeNumerically("~", 118, 1.5))
	})
})

var _ = Describe("blur gradients", func() {
	It("draws a layer per stop", func() {
		svg := renderString("elements: [{type: box, text: x, blur: [0, 3 30%, 10]}]")
		Expect(strings.Count(svg, "<use href=\"#pic-blur-")).To(Equal(2))
		Expect(svg).To(ContainSubstring("stdDeviation=\"5\""))
	})
	It("reports errors", func() {
		Expect(renderError("elements: [{type: box, blur: {type: radial}}]")).To(MatchError(ContainSubstring("blur: a radius or stops expected")))
		Expect(renderError("elements: [{type: box, blur: [4]}]")).To(MatchError(ContainSubstring("blur: at least two stops required")))
		Expect(renderError("elements: [{type: box, blur: {stops: [4, 0], type: along}}]")).To(MatchError(ContainSubstring("only possible for lines")))
	})
})

var _ = Describe("bowed straight lines", func() {
	layout := func(src string) *Scene {
		return Must(Layout(Must(spec.Parse([]byte(src)))))
	}
	It("bows to the left and the right with the belly at bendAt", func() {
		sc := layout("elements:\n  - {type: line, from: (0;0), to: (100;0), bend: 20}\n  - {type: line, from: (0;0), to: (100;0), bend: -20, bendAt: 25%, bendForm: corner}\n")
		up, down := sc.Items[0].(*Line), sc.Items[1].(*Line)
		// internal coordinates: y down, the left of a line to the east is up
		// a circular arc: all points at the same distance from the center
		// (0;r-20), r = (50² + 20²) / 40
		r := (50.0*50 + 20*20) / 40
		lo := 0.0
		for _, q := range up.Points {
			lo = min(lo, q.Y)
			Expect(q.Dist(geom.Vec{X: 50, Y: r - 20})).To(BeNumerically("~", r, 1e-6))
		}
		Expect(lo).To(BeNumerically("~", -20, 0.05))
		Expect(down.Points).To(HaveLen(3))
		Expect(down.Points[1].X).To(BeNumerically("~", 25, 1e-6))
		Expect(down.Points[1].Y).To(BeNumerically("~", 20, 1e-6))
	})
	It("rejects bendAt without bend and invalid forms", func() {
		_, err := Layout(Must(spec.Parse([]byte("elements:\n  - {type: line, from: (0;0), to: (100;0), bendAt: 30%}\n"))))
		Expect(err).To(MatchError(ContainSubstring("only possible for bowed straight lines")))
		_, err = Layout(Must(spec.Parse([]byte("elements:\n  - {type: line, from: (0;0), to: (100;0), bend: 10, bendForm: round}\n"))))
		Expect(err).To(MatchError(ContainSubstring("invalid bendForm")))
	})
})

var _ = Describe("autosize of polygons", func() {
	It("grows polygons and stars until the label with its margin lies inside", func() {
		for _, typ := range []string{"hexagon", "triangle", "star", "trapezoid"} {
			l := layoutOf("elements:\n  - {name: a, type: " + typ + ", text: \"a rather long label of text\"}\n")
			a := l.root.byName["a"]
			Expect(a.w).To(BeNumerically(">", 60), typ)
			Expect(boxInConvex([]geom.Vec{{X: -a.w / 2, Y: -a.h / 2}, {X: a.w / 2, Y: -a.h / 2}, {X: a.w / 2, Y: a.h / 2}, {X: -a.w / 2, Y: a.h / 2}}, geom.Vec{}, 1, 1)).To(BeTrue())
		}
		l := layoutOf("elements:\n  - {name: a, type: hexagon, text: x}\n  - {name: b, type: hexagon, width: 60, text: \"a rather long label\"}\n")
		Expect(l.root.byName["a"].w).To(BeNumerically("~", 60, 1e-9))
		// a fixed width: the polygon does not fit, it keeps its size
		Expect(l.root.byName["b"].w).To(BeNumerically("~", 60, 1e-9))
	})
	It("keeps a margin of the padding", func() {
		l := layoutOf("elements:\n  - {name: a, type: box, text: {value: \"a rather long label\", padding: 0}}\n  - {name: b, type: box, text: {value: \"a rather long label\", padding: 10}}\n")
		Expect(l.root.byName["b"].w - l.root.byName["a"].w).To(BeNumerically("~", 20, 0.01))
	})
})

var _ = Describe("autosize of components", func() {
	src := `components:
  tag:
    params:
      w: {type: length, default: 60}
      h: {type: length, default: 30}
      label: {type: any, default: ""}
    elements:
      - {name: b, type: box, size: ["${w}", "${h}"], text: "${label}", fit: false}
  pill:
    fit: {size: s, area: 50%}
    params:
      s: {type: length, default: 20}
      label: {type: any, default: ""}
    elements:
      - {name: b, type: circle, radius: "${s / 2}", text: "${label}", fit: false}
  fixed:
    fit: false
    params:
      w: {type: length, default: 60}
      h: {type: length, default: 30}
      label: {type: any, default: ""}
    elements:
      - {name: b, type: box, size: ["${w}", "${h}"], text: "${label}", fit: false}
elements:
  - {name: a, type: tag, params: {label: x}}
  - {name: b, type: tag, params: {label: "a rather long label of the tag"}}
  - {name: c, type: tag, params: {label: "a rather long label of the tag", w: 70}}
  - {name: d, type: pill, params: {label: "a long label"}}
  - {name: e, type: fixed, params: {label: "a rather long label of the tag"}}
  - {name: f, type: tag, fit: false, params: {label: "a rather long label of the tag"}}
`
	It("sets the size parameters not given so that the label fits", func() {
		l := layoutOf(src)
		w := func(n string) float64 { return l.root.byName[n].inner.byName["b"].w }
		Expect(w("a")).To(BeNumerically("~", 60, 1e-9))
		Expect(w("b")).To(BeNumerically(">", 150))
		Expect(w("c")).To(BeNumerically("~", 70, 1e-9))
		Expect(w("d")).To(BeNumerically(">", 100))
		Expect(w("e")).To(BeNumerically("~", 60, 1e-9))
		Expect(w("f")).To(BeNumerically("~", 60, 1e-9))
	})
})

var _ = Describe("autosize by a label outline", func() {
	It("grows until the label, also an element, fits into the element", func() {
		l := layoutOf(`components:
  sign:
    fit: {size: s, labelOutline: room}
    params:
      s: {type: length, default: 40}
      label: {type: any, default: ""}
    elements:
      - {name: ring, type: circle, radius: "${s / 2}", at: (0;0), fit: false}
      - {name: room, type: circle, radius: "${s / 2 - 10}", at: (0;0), fit: false}
elements:
  - {name: a, type: sign, params: {label: {type: box, size: [60, 60]}}}
  - {name: b, type: sign, params: {label: {type: box, size: [5, 5]}}}
`)
		room := l.root.byName["a"].inner.byName["room"]
		// the box (with its stroke) with a margin of 10% inside the circle:
		// the diagonal
		Expect(room.w).To(BeNumerically("~", math.Hypot(73.2, 73.2), 0.5))
		Expect(l.root.byName["b"].inner.byName["ring"].w).To(BeNumerically("~", 40, 1e-9))
	})
})

var _ = Describe("cut and intersection", func() {
	It("cuts holes and notches and intersects outlines", func() {
		l := layoutOf(`elements:
  - {name: a, type: cut, elements: [{type: box, size: [100, 60], at: (0;0)}, {type: circle, radius: 10, at: (0;0)}, {type: box, size: [40, 40], at: (50;30)}]}
  - {name: b, type: intersection, at: (300;0), elements: [{type: box, size: [100, 100], at: (0;0)}, {type: box, size: [100, 100], at: (50;50)}]}
`)
		a := l.root.byName["a"]
		// the outer loop and the hole
		parts, _ := a.outline.Parts()
		Expect(parts).To(HaveLen(2))
		Expect(a.w).To(BeNumerically("~", 100, 1e-6))
		b := l.root.byName["b"]
		Expect(b.w).To(BeNumerically("~", 50, 1e-6))
		Expect(b.h).To(BeNumerically("~", 50, 1e-6))
		Expect(geom.Cut([][]geom.Vec{{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}, {X: 0, Y: 10}}, {{X: 20, Y: 20}, {X: 30, Y: 20}, {X: 30, Y: 30}}})).To(HaveLen(1))
	})
	It("needs two elements", func() {
		Expect(renderError("elements:\n  - {type: cut, elements: [{type: box}]}\n")).To(MatchError(ContainSubstring("at least two elements")))
	})
})

var _ = Describe("shared gradient geometry", func() {
	It("paints texts with color gradients", func() {
		svg := renderString("elements:\n  - {type: text, text: {value: Hi, gradient: [navy, red]}}\n")
		Expect(svg).To(MatchRegexp(`<linearGradient[^>]*>.*stop-color="#000080"`))
		Expect(svg).To(MatchRegexp(`<text [^>]*fill="url\(#`))
		sc := Must(Layout(Must(spec.Parse([]byte("elements:\n  - {type: text, text: {value: Hi, gradient: {type: radial, stops: [navy, red]}}}\n")))))
		var t *Text
		for _, it := range sc.Items {
			if s, ok := it.(*Shape); ok && len(s.Labels) > 0 {
				t = s.Labels[0]
			}
		}
		Expect(t).NotTo(BeNil())
		Expect(t.Gradient).NotTo(BeNil())
		Expect(t.Gradient.Radial).To(BeTrue())
	})
	It("accepts conic fades and blurs with the fields of gradients", func() {
		renderString("elements: [{type: box, fade: {type: conic, stops: [1, 0], center: [0.3, 0.5], cyclic: true}}]")
		renderString("elements: [{type: box, fade: {type: radial, stops: [1, 0], steps: 3}}]")
		renderString("elements: [{type: box, blur: {type: conic, stops: [\"0\", \"4\"], cyclic: true}}]")
		renderString("elements: [{type: box, blur: {type: radial, stops: [\"0\", \"4\"], center: [0.2, 0.5], extent: 0.8}}]")
	})
	It("keeps the shadow of a cropped element inside the crop", func() {
		svg := renderString("elements:\n  - {type: box, shadow: true, crop: {shape: circle, n: 10, s: 10, w: 10, e: 10, invert: true}}\n")
		Expect(svg).To(MatchRegexp(`<g clip-path="url\(#[^"]*\)">\s*<g filter="url\(#pic-shadow`))
		svg = renderString("elements:\n  - {type: box, shadow: true}\n")
		Expect(svg).To(MatchRegexp(`<g filter="url\(#pic-shadow`))
	})
})

var _ = Describe("cyclic fades", func() {
	It("leave room for the return to the first stop", func() {
		cyclic := true
		g, err := fadeGradient(&spec.Fade{Stops: []spec.FadeStop{{Opacity: 1}, {Opacity: 0}}, Cyclic: &cyclic}, "conic")
		Expect(err).To(BeNil())
		Expect(*g.Stops[1].Offset).To(BeNumerically("~", 0.5, 1e-9))
		st, err := gradientStops(g)
		Expect(err).To(BeNil())
		Expect(st[len(st)-1].Opacity).To(BeNumerically("~", 1, 1e-9))
	})
})

var _ = Describe("gradients at anchors", func() {
	It("put the center onto an anchor, the radius as length", func() {
		svg := renderString("elements:\n  - {type: box, size: [80, 40], fill: {gradient: {type: radial, center: ne, radius: 30, stops: [red, blue]}}}\n")
		Expect(svg).To(ContainSubstring(`gradientTransform="matrix(30 0 0 30 40 -20)" cx="0" cy="0" r="1"`))
		svg = renderString("elements:\n  - {type: box, size: [80, 40], fill: {gradient: {type: radial, center: \"c + (10;5)\", radius: 50%, stops: [red, blue]}}}\n")
		Expect(svg).To(ContainSubstring(`gradientTransform="matrix(40 0 0 20 10 -5)"`))
	})
	It("report anchors of texts", func() {
		Expect(renderError("elements:\n  - {type: text, text: {value: x, gradient: {type: radial, center: ne, stops: [red, blue]}}}\n")).To(MatchError(ContainSubstring("only possible for elements")))
	})
})

var _ = Describe("frames of groups", func() {
	It("draw a frame around the elements with fill or stroke", func() {
		sc := Must(Layout(Must(spec.Parse([]byte("elements:\n  - {name: g, type: group, fill: red, padding: 5, elements: [{type: box, size: [40, 20]}]}\n")))))
		g := sc.Items[0].(*Group)
		fr := g.Items[0].(*Shape)
		// the box of the content includes the stroke of the box (1)
		Expect(fr.Box.Width()).To(BeNumerically("~", 51, 1e-6))
		Expect(fr.Box.Height()).To(BeNumerically("~", 31, 1e-6))
		svg := renderString("elements:\n  - {type: group, elements: [{type: box}]}\n")
		Expect(strings.Count(svg, "<path")).To(Equal(1))
	})
	It("report padding and corners without a frame", func() {
		Expect(renderError("elements:\n  - {type: group, padding: 5, elements: [{type: box}]}\n")).To(MatchError(ContainSubstring("padding is only possible")))
		Expect(renderError("elements:\n  - {type: group, corners: {size: 5}, elements: [{type: box}]}\n")).To(MatchError(ContainSubstring("corners are only possible")))
	})
})

var _ = Describe("lenses", func() {
	It("show the picture drawn before them enlarged", func() {
		svg := renderString("background: white\nelements:\n  - {name: a, type: box}\n  - {type: circle, radius: 20, magnify: 300%}\n  - {type: box, at: (0;-80)}\n")
		Expect(svg).To(ContainSubstring(`<g id="pic-scene-1">`))
		Expect(svg).To(MatchRegexp(`<use href="#pic-scene-1" transform="matrix\(3 0 0 3 `))
		// the background inside the picture shown, the later box after it
		Expect(strings.Index(svg, `<g id="pic-scene-1">`)).To(BeNumerically("<", strings.Index(svg, `fill="#ffffff"`)))
		Expect(strings.Count(svg[strings.Index(svg, "</g>"):], "<path")).To(BeNumerically(">=", 2))
	})
	It("are distorted in rings", func() {
		svg := renderString("elements:\n  - {type: box}\n  - {type: circle, radius: 20, magnify: {factor: 2, distortion: 50%}}\n")
		Expect(strings.Count(svg, `<use href="#pic-scene-1"`)).To(Equal(40))
	})
	It("report wrong values", func() {
		Expect(renderError("elements:\n  - {type: circle, magnify: {factor: 2, distortion: 100%}}\n")).To(MatchError(ContainSubstring("distortion")))
		Expect(renderError("elements:\n  - {type: text, text: a, magnify: 2}\n")).To(MatchError(ContainSubstring("only possible for shapes")))
		Expect(renderError("elements:\n  - {type: group, magnify: 2, elements: [{type: box}]}\n")).To(MatchError(ContainSubstring("magnify is only possible for shapes")))
		Expect(renderError("elements:\n  - {type: line, from: (0;0), to: (50;0), magnify: 2}\n")).To(MatchError(ContainSubstring("magnify is only possible for shapes")))
		Expect(renderError("elements:\n  - {type: box, padding: 5}\n")).To(MatchError(ContainSubstring("padding is only possible")))
	})
})
