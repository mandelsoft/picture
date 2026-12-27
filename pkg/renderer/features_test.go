package renderer

import (
	"math"
	"os"
	"path/filepath"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

const defs = `
components:
  pair:
    params: {w: 40, gap: 20, label: x}
    anchors: {mid: "a.e + (${gap/2};0)"}
    elements:
      - {name: a, type: rect, size: ["${w}", 20], at: 0;0, text: "${label}-a"}
      - {name: b, type: rect, size: ["${w}", 20], at: "a.e + (${gap};0)", anchor: w}
  quad:
    elements:
      - {name: p1, type: pair, at: 0;0, anchor: origin}
      - {name: p2, type: pair, params: {w: 10}, at: 0;-60, anchor: origin}
`

var _ = Describe("Components", func() {
	It("provide anchors of instances and nested elements", func() {
		l := layoutOf(defs + `
elements:
  - {name: i, type: pair, at: 100;0, anchor: origin}
  - {name: j, type: pair, params: {gap: 40}, at: 0;0, anchor: origin, rotate: 90}
  - {name: q, type: quad, at: 0;0, anchor: origin, scale: 2}
  - {name: l, type: line, from: i.a.*, to: i.b.*}
`)
		for src, exp := range map[string]geom.Vec{
			"i.a.center": {X: 100},
			"i.b.e":      {X: 180},
			"i.center":   {X: 130},
			"i.mid":      {X: 130},
			"i.e":        {X: 180.5},
			"j.b.w":      {Y: 60},
			"q.p2.b.e":   {X: 70, Y: -120},
			"l.start":    {X: 120},
			"l.end":      {X: 140},
			"l.25%":      {X: 125},
		} {
			Expect(pointOf(l, src)).To(BeNear(exp), src)
		}
	})

	DescribeTable("report errors",
		func(src string) {
			renderError(src)
		},
		Entry(nil, defs+"elements: [{type: pair, params: {unknown: 1}}]"),
		Entry(nil, defs+"elements: [{name: i, type: pair}, {at: i.c.n}]"),
		Entry(nil, defs+"elements: [{name: i, type: pair}, {at: i.a.b}]"),
		Entry(nil, "components: {loop: {elements: [{type: loop}]}}\nelements: [{type: loop}]"),
		Entry(nil, "components: {d: {params: {w: abc}, elements: [{width: '${w*2}'}]}}\nelements: [{type: d}]"),
		Entry(nil, "components: {d: {elements: [{width: '${x}'}]}}\nelements: [{type: d}]"),
		Entry(nil, "components: {d: {unknown: 1}}"),
	)
})

var _ = Describe("Line ends", func() {
	It("renders symbols and clips the line", func() {
		s := renderString(`
elements:
  - {name: a, type: line, from: 0;0, to: 100;0, arrow: {start: hollow circle, end: red diamond}}
  - {type: line, from: 0;50, to: 100;50, arrow: {end: {element: {type: square, size: 10, fill: blue}}}}
  - {type: line, from: 0;80, to: 100;80, arrow: {end: {element: {type: square, size: 10}, hotspot: e}}}
  - {type: line, from: 0;20, to: 100;20, arrow: {start: {type: circle, hotspot: tip}, end: {type: diamond, hotspot: tip}}}
`)
		// circle and diamond are centered on the end points, the line ends at
		// their borders; with hotspot tip they lie in front of the end points
		for _, exp := range []string{`<circle`, `fill="#ff0000"`, `fill="#0000ff"`, `M 3.15 0 L 95.5 0`, `M 5.8 -20 L 91.5 -20`, `cx="3.15" cy="-20"`} {
			Expect(s).To(ContainSubstring(exp))
		}
		// the line to the square symbol (centered on the end) ends at the
		// square's back side; with hotspot e the square ends at the end point
		Expect(s).To(ContainSubstring(`M 0 -50 L 95 -50`))
		Expect(s).To(ContainSubstring(`M 0 -80 L 90 -80`))
	})

	Context("hotspots", func() {
		var l *layout
		get := func(name string) (*node, *head) {
			n := l.root.byName[name]
			return n, n.heads[len(n.heads)-1]
		}

		BeforeEach(func() {
			l = layoutOf(`
components:
  plug:
    elements:
      - {name: body, type: box, size: [14, 10]}
      - {name: pin, type: box, size: [6, 2], anchor: w, at: body.e}
elements:
  - {name: cross, type: line, from: 0;0, to: 100;0, arrow: cross}
  - {name: crow, type: line, from: 0;0, to: 100;0, arrow: {end: {type: crow, size: 10}}}
  - {name: fork, type: line, from: 0;0, to: 100;0, arrow: {end: {type: fork, size: 10}}}
  - {name: below, type: line, from: 0;0, to: 100;0, arrow: {end: {type: circle, width: 10, hotspot: n}}}
  - {name: square, type: line, from: 0;0, to: 100;0, arrow: {end: {type: square, width: 10}}}
  - {name: noclip, type: line, from: 0;0, to: 100;0, arrow: {end: {type: arrow, clip: false}}}
  - {name: back, type: line, from: 0;0, to: 100;0, arrow: {end: {type: arrow, size: 10, hotspot: w, clip: false}}}
  - {name: left, type: line, from: 0;0, to: 100;0, arrow: {end: {type: half-left, size: 10, width: 8}}}
  - {name: right, type: line, from: 0;0, to: 0;100, arrow: {end: {type: half-right, size: 10, width: 8}}}
  - {name: elem, type: line, from: 0;0, to: 100;0, arrow: {end: {element: {type: plug}, hotspot: pin.e}}}
`)
		})

		// internal coordinates: y down
		It("center cross, crow, fork and square on the end point", func() {
			_, h := get("cross")
			Expect(h.polys[0].pts[0].Lerp(h.polys[0].pts[1], 0.5)).To(BeNear(geom.Vec{X: 100}))
			_, h = get("crow")
			Expect(h.polys[1].pts[1]).To(BeNear(geom.Vec{X: 100}), "the prongs meet at the end point")
			_, h = get("fork")
			Expect(h.polys).To(HaveLen(1))
			Expect(h.polys[0].pts[1]).To(BeNear(geom.Vec{X: 100}))
			_, h = get("square")
			Expect(h.polys[0].pts[0].Lerp(h.polys[0].pts[2], 0.5)).To(BeNear(geom.Vec{X: 100}))
		})

		It("move symbols by relative hotspots", func() {
			_, h := get("below")
			Expect(h.c).To(BeNear(geom.Vec{X: 100, Y: 5}), "hotspot n: below the line")
			n, _ := get("noclip")
			Expect(n.path.Flat[len(n.path.Flat)-1]).To(BeNear(geom.Vec{X: 100}))
			_, h = get("back")
			Expect(h.polys[0].pts[0]).To(BeNear(geom.Vec{X: 110}), "hotspot w: tip behind the end point")
		})

		It("distinguish half-left and half-right", func() {
			_, h := get("left")
			Expect(h.polys[0].pts[1]).To(BeNear(geom.Vec{X: 90, Y: -4}), "left of the line, above")
			// line upwards: right of the direction is east
			_, h = get("right")
			Expect(h.polys[0].pts[1]).To(BeNear(geom.Vec{X: 4, Y: -90}))
		})

		It("use anchors of element symbols", func() {
			n, h := get("elem")
			p := Must(h.symbol.inner.byName["pin"].anchor("e"))
			Expect(h.symbol.frame().Apply(p)).To(BeNear(geom.Vec{X: 100}))
			// the line is clipped at the outline of the symbol: the plug's back
			// (20 wide, the outline of instances includes half the stroke width)
			Expect(n.path.Flat[len(n.path.Flat)-1]).To(BeNear(geom.Vec{X: 79.5}))
		})

		It("reject invalid hotspots", func() {
			renderError(`elements: [{type: line, from: 0;0, to: 9;0, arrow: {end: {type: arrow, hotspot: zz}}}]`)
		})
	})

	It("clip lines on the line through the centroids", func() {
		l := layoutOf(`
elements:
  - {name: a, type: triangle, size: [60, 52], at: 0;0}
  - {name: b, type: triangle, size: [60, 52], at: 80;40}
  - {name: l, type: line, from: a.*, to: b.*}
`)
		ca, _ := l.root.byName["a"].anchor("centroid")
		cb, _ := l.root.byName["b"].anchor("centroid")
		d := cb.Sub(ca)
		for _, p := range l.root.byName["l"].pts {
			q := p.Sub(ca)
			Expect(math.Abs(q.X*d.Y - q.Y*d.X)).To(BeNumerically("<", 1e-6*d.Len()))
		}
	})

	It("put hotspots onto clipped end points", func() {
		l := layoutOf(`
elements:
  - {name: a, type: triangle, size: [60, 52]}
  - {name: b, type: triangle, size: [60, 52], at: a.c + (80;40)}
  - {name: m, type: line, from: a.*, to: b.*}
  - {name: sq, type: line, from: a.*, to: b.*, arrow: {size: 10, start: {type: square, hotspot: e}, end: {type: square, hotspot: e}}}
  - {name: ar, type: line, from: a.*, to: b.*, arrow: {end: {type: arrow, size: 10, hotspot: e}}}
`)
		m := l.root.byName["m"].pts
		sq := l.root.byName["sq"]
		for i, end := range []geom.Vec{m[0], m[1]} {
			p := sq.heads[i].polys[0].pts
			// the east side of the square (first and last point) is centered on the end point
			Expect(p[0].Lerp(p[3], 0.5)).To(BeNear(end))
		}
		Expect(l.root.byName["ar"].heads[0].polys[0].pts[0]).To(BeNear(m[1]))
	})

	It("keep upright symbols axis parallel", func() {
		l := layoutOf(`
elements:
  - {name: r, type: line, from: 0;0, to: 30;30, arrow: {size: 10, end: {type: square, upright: true, clip: false}}}
  - {name: h, type: line, from: 0;0, to: 30;30, arrow: {size: 10, end: {type: square, upright: true, hotspot: e, clip: false}}}
  - {name: s, type: line, from: 0;0, to: 30;30, arrow: "upright square"}
  - {name: g, type: group, rotate: 30, elements: [{name: x, type: line, from: 0;0, to: 30;0, arrow: {end: {type: square, upright: true}}}]}
`)
		r := l.root.byName["r"]
		p := r.heads[0].polys[0].pts
		Expect(axisParallel(p)).To(BeTrue())
		Expect(p[0].Lerp(p[2], 0.5)).To(BeNear(r.pts[1]))
		// hotspot e: east side (canvas) on the end point
		h := l.root.byName["h"]
		ph := h.heads[0].polys[0].pts
		Expect(ph[0].Lerp(ph[3], 0.5)).To(BeNear(h.pts[1]))
		Expect(l.root.byName["s"].heads[0]).NotTo(BeNil())
		// inside a rotated group: axis parallel on the canvas
		g := l.root.byName["g"]
		xf := g.drawFrame()
		var canvas []geom.Vec
		for _, q := range g.inner.byName["x"].heads[0].polys[0].pts {
			canvas = append(canvas, xf.Apply(q))
		}
		Expect(axisParallel(canvas)).To(BeTrue())
	})
})

var _ = Describe("Texts", func() {
	It("place texts at anchors of elements", func() {
		l := layoutOf(`
elements:
  - {name: b, type: rect, size: [100, 50], text: {value: x, position: n, anchor: s}}
  - {name: t, type: text, at: b.e, anchor: w, text: {value: hello, padding: 5}}
`)
		lb := Must(l.root.byName["b"].label(geom.Identity(), true))
		// the text box sits on top of the rect
		for _, c := range lb.corners() {
			Expect(c.Y).To(BeNumerically("<=", -25+1e-9))
		}
		Expect(user(l, "t", "w")).To(BeNear(geom.Vec{X: 50}))
		Expect(l.root.byName["t"].h).To(Equal(12*1.2 + 10))
	})

	It("compute the width from font metrics", func() {
		l := layoutOf(`
elements:
  - {name: t, type: text, text: {value: Hello, size: 10, padding: 0}}
`)
		// Helvetica: H 722, e 556, l 222, l 222, o 556
		Expect(l.root.byName["t"].w).To(BeNumerically("~", 22.78, 1e-9))
	})

	DescribeTable("embed the font check script",
		func(opts Options, prefix string, script bool) {
			svg := Must(renderYAML([]byte(prefix+"elements: [{type: text, text: {value: Hello, size: 10}}]"), opts))
			Expect(wellFormed(svg)).To(Succeed())
			check := Or(ContainSubstring(`<script`), ContainSubstring(`data-w="22.78"`))
			if script {
				check = And(ContainSubstring(`<script`), ContainSubstring(`data-w="22.78"`))
				Expect(string(svg)).To(check)
			} else {
				Expect(string(svg)).NotTo(check)
			}
		},
		Entry("default", Options{}, "", false),
		Entry("option", Options{FontCheck: true}, "", true),
		Entry("document", Options{}, "fontCheck: true\n", true),
	)

	It("fit texts to the computed width", func() {
		s := renderString("fontCheck: true\nelements: [{type: text, text: {value: Hello, size: 10, fit: true}}]")
		Expect(s).To(ContainSubstring(`textLength="22.78" lengthAdjust="spacingAndGlyphs"`))
		Expect(s).NotTo(ContainSubstring("data-w"))
	})

	Context("font files", func() {
		georgia := filepath.Join(os.Getenv("WINDIR"), "Fonts", "georgia.ttf")
		dir := filepath.Dir(georgia)

		BeforeEach(func() {
			if _, err := os.Stat(georgia); err != nil {
				Skip("georgia.ttf not available")
			}
		})

		DescribeTable("render texts with file fonts",
			func(src, exp, not string) {
				svg := Must(renderYAML([]byte(src+"\nelements: [{type: text, text: {value: Hello, font: 'G, Georgia'}}]"), Options{BaseDir: dir}))
				Expect(wellFormed(svg)).To(Succeed())
				Expect(string(svg)).To(ContainSubstring(exp))
				if not != "" {
					Expect(string(svg)).NotTo(ContainSubstring(not))
				}
			},
			Entry("outline", "fonts: {G: {regular: georgia.ttf, outline: true}}", `<path d="M`, "<text"),
			Entry("embed", "fonts: {G: {regular: georgia.ttf, embed: true}}", "@font-face{font-family:\"G\"", ""),
			Entry("system fonts", "fonts: {Georgia: {outline: true}}\nsystemFonts: true", `<path d="M`, "<text"),
		)

		DescribeTable("report errors",
			func(src string) {
				ExpectError(renderYAML([]byte(src), Options{BaseDir: dir})).To(HaveOccurred())
			},
			Entry(nil, "fonts: {G: missing.ttf}\nelements: []"),
			Entry(nil, "fonts: {G: {outline: true}}\nelements: []"),
		)
	})
})

var _ = Describe("Groups", func() {
	It("lay out nested elements", func() {
		l := layoutOf(`
gap: 10
elements:
  - name: g
    type: group
    at: 0;0
    anchors: {in: a.w}
    elements:
      - {name: a, type: box, size: [100, 50], at: 0;0}
      - {name: b, type: box, size: [100, 50], anchor: n, at: a.s}
  - name: r
    at: 200;0
    anchor: origin
    rotate: 90
    scale: 2
    elements:
      - {name: a, type: box, size: [100, 50], at: 10;0}
      - name: in
        flow: down
        flowGap: 5
        at: 0;0
        anchor: origin
        elements:
          - {name: x, type: point, at: 0;0}
          - {name: y, type: box, size: [20, 20], anchor: n, at: x}
          - {name: z, type: box, size: [20, 20]}
`)
		for src, exp := range map[string]geom.Vec{
			"g.a.c":    {Y: 25},
			"g.b.c":    {Y: -25},
			"g.c":      {},
			"g.in":     {X: -50, Y: 25},
			"r.a.c":    {X: 200, Y: 20},
			"r.in.z.n": {X: 200 + 2*25},
		} {
			Expect(pointOf(l, src)).To(BeNear(exp), src)
		}
	})

	DescribeTable("report errors",
		func(src string) {
			renderError(src)
		},
		Entry(nil, "elements: [{type: group, params: {a: 1}, elements: [{type: box}]}]"),
		Entry(nil, "elements: [{type: box, elements: [{type: box}]}]"),
		Entry(nil, "elements: [{type: box, anchors: {x: '0,0'}}]"),
		Entry(nil, "elements: [{type: box, flowGap: 5}]"),
		Entry(nil, "elements: [{type: group, corners: all, elements: [{type: box}]}]"),
		Entry(nil, "elements: [{name: g, elements: [{name: a}]}, {at: g.b.n}]"),
		Entry(nil, "elements: [{type: group, anchors: {x: a.n}, elements: [{name: b}]}]"),
		Entry(nil, "elements: [{type: group, opacity: 0.5, group: open, elements: [{type: box}]}]"),
	)
})

var _ = Describe("Strokes", func() {
	DescribeTable("align strokes",
		func(stroke string, width float64, svg string) {
			src := "elements: [{name: b, type: box, size: [80, 50], fill: white, stroke: " + stroke + "}]"
			bb := Must(layoutOf(src).root.byName["b"].bbox(geom.Xform{S: 1}, false))
			Expect(bb.Max.X-bb.Min.X).To(BeNumerically("~", width, 1e-6), "drawn width of the 80 wide box")
			out := renderString(src)
			Expect(out).To(ContainSubstring(svg))
			if width != 90 {
				Expect(out).To(ContainSubstring(`stroke-width="20"`), "doubled stroke")
			}
		},
		Entry("default", "10 steelblue", 90.0, `stroke-width="10"`),
		Entry("center", "{width: 10, align: center}", 90.0, `stroke-width="10"`),
		Entry("inner", "10 steelblue inner", 80.0, `clip-path="url(#`),
		Entry("outer", "{width: 10, align: outer}", 100.0, `mask="url(#`),
	)

	It("rejects invalid alignments", func() {
		Expect(renderError(`elements: [{type: box, stroke: {width: 2, align: inside}}]`)).To(MatchError(ContainSubstring("invalid align")))
	})

	It("uses the outer edge of outer strokes as outline", func() {
		l := layoutOf(`
flow: right
elements:
  - {name: a, type: box, size: [80, 50], stroke: {width: 10, align: outer}}
  - {name: b, type: box, size: [80, 50], stroke: "10 inner"}
  - {name: c, type: box, size: [80, 50], at: "(0;-200)", stroke: "10 outer"}
  - {name: l, type: line, from: "(-200;-200)", to: c.*}
`)
		a, b, c := l.root.byName["a"], l.root.byName["b"], l.root.byName["c"]
		e := Must(a.anchor("e"))
		Expect(e.X-a.frame().Apply(a.lc).X).To(BeNumerically("~", 50, 1e-6), "outer edge 50 from the center")
		// flow: b starts at the outer edge of a
		bw, _ := b.anchor("w")
		Expect(bw.X).To(BeNumerically("~", e.X, 1e-6))
		// clipped line ends at the outer edge of c
		cw, _ := c.anchor("w")
		Expect(l.root.byName["l"].pts[1]).To(BeNear(cw))
	})

	It("paints strokes with patterns and gradients", func() {
		s := renderString(`
elements:
  - {type: box, stroke: {width: 6, pattern: wdupdiag, color: red}}
  - {type: line, from: 0;0, to: 100;0, stroke: {width: 4, gradient: [red, blue]}, arrow: end}
`)
		for _, want := range []string{`<pattern id="pic-pattern-`, `stroke="url(#pic-pattern-`, `gradientUnits="userSpaceOnUse"`, `stroke="url(#pic-grad-`, `fill="url(#pic-grad-`} {
			Expect(s).To(ContainSubstring(want))
		}
		// the gradient of the horizontal line spans its length
		Expect(s).To(ContainSubstring(`x1="-2" y1="0" x2="102" y2="0"`))
		Expect(renderError(`elements: [{type: box, stroke: {width: 2, pattern: nosuch}}]`)).To(MatchError(ContainSubstring("unknown pattern")))
	})
})

var _ = Describe("Around", func() {
	It("respects minimal sizes", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [40, 20]}
  - {name: f1, type: rect, around: [a], gap: 5}
  - {name: f2, type: rect, around: [a], gap: 5, minWidth: 120}
  - {name: f3, type: rect, around: [a], gap: 5, minSize: [30, 60]}
  - {name: f4, type: rect, around: [a], gap: 5, minSize: 100, minHeight: 10}
  - {name: f5, type: ellipse, around: [a], minHeight: 80}
  - {name: f6, type: circle, around: [a], minWidth: 90}
  - {name: f7, type: rect, around: [a], minWidth: 100, stroke: "10 outer"}
`)
		a := l.root.byName["a"]
		ac := a.frame().Apply(a.lc)
		// a with stroke: 41x21
		for name, want := range map[string][2]float64{
			"f1": {51, 31}, "f2": {120, 31}, "f3": {51, 60}, "f4": {100, 31}, "f6": {90, 90}, "f7": {100, 41},
		} {
			n := l.root.byName[name]
			Expect(n.w).To(BeNumerically("~", want[0], 1e-6), name)
			Expect(n.h).To(BeNumerically("~", want[1], 1e-6), name)
			Expect(n.frame().Apply(n.centroid())).To(BeNear(ac), name+": centered on the content")
		}
		e := l.root.byName["f5"]
		Expect(e.h).To(BeNumerically("~", 80, 1e-6))
		Expect(e.w).To(BeNumerically(">=", 40))
		Expect(renderError(`elements: [{type: box, minWidth: 10}]`)).To(MatchError(ContainSubstring("only possible with around")))
	})
})

var _ = Describe("Line texts", func() {
	center := func(lb *label) geom.Vec {
		c := lb.corners()
		return c[0].Lerp(c[2], 0.5)
	}
	extent := func(lb *label) (float64, float64) {
		c := lb.corners()
		return math.Min(c[0].X, c[2].X), math.Max(c[0].X, c[2].X)
	}

	It("place texts along the line", func() {
		l := layoutOf(`
elements:
  - {name: r, type: line, from: 0;0, to: 100;0, text: {value: x, along: true}}
  - {name: lft, type: line, from: 100;50, to: 0;50, text: {value: x, along: true, side: below}}
  - {name: up, type: line, from: 0;0, to: 0;100, text: {value: x, along: true}}
  - name: m
    type: line
    from: 0;-50
    to: 100;-50
    arrow: {end: {type: arrow, size: 10}}
    labels:
      - {value: s, along: true, position: start}
      - {value: e, along: true, position: end}
      - {value: c, along: true, side: center, position: 25%}
`)
		// rightwards: horizontal, above the line (internal y is down)
		r := labelsOf(l.root.byName["r"])[0]
		Expect(r.x.Rot).To(BeNumerically("~", 0, 1e-9))
		Expect(center(r).Y).To(BeNumerically("<", 0))
		// leftwards: turned to stay readable, below the line on the canvas
		lf := labelsOf(l.root.byName["lft"])[0]
		Expect(math.Remainder(lf.x.Rot, 360)).To(BeNumerically("~", 0, 1e-9))
		Expect(center(lf).Y).To(BeNumerically(">", -50))
		// upwards: reading from bottom to top, left of the line
		u := labelsOf(l.root.byName["up"])[0]
		Expect(math.Remainder(u.x.Rot-90, 360)).To(BeNumerically("~", 0, 1e-9))
		Expect(center(u).X).To(BeNumerically("<", 0))

		m := labelsOf(l.root.byName["m"])
		Expect(m).To(HaveLen(3))
		// start: the text extends into the line; end: behind the arrow head
		Expect(m[0].corners()[0].X).To(BeNumerically("~", 4, 1e-6))
		Expect(m[1].corners()[1].X).To(BeNumerically("~", 100-10-4, 1e-6))
		Expect(center(m[2])).To(BeNear(geom.Vec{X: 25, Y: 50}))
	})

	It("align texts at the ends and keep them inside the line", func() {
		l := layoutOf(`
elements:
  - name: l
    type: line
    from: 0;0
    to: 200;0
    arrow: {end: {type: arrow, size: 10}}
    text: {value: "a long text at the end", position: 99%}
    labels:
      - {value: "start\nx", position: start}
      - {value: "end\nx", position: end}
      - {value: "back", position: start, along: true}
  - {name: r, type: line, from: 200;-50, to: 0;-50, text: {value: s, position: start}}
`)
		lbs := labelsOf(l.root.byName["l"])
		// the long text is kept inside the line, before the arrow head
		lo, hi := extent(lbs[0])
		Expect(lo).To(BeNumerically(">=", 4-1e-6))
		Expect(hi).To(BeNumerically("<=", 200-10-4+1e-6))
		// start: left aligned, end: right aligned
		lo, _ = extent(lbs[1])
		Expect(lo).To(BeNumerically("~", 4, 1e-6))
		Expect(lbs[1].b.fs.align).To(Equal("start"))
		_, hi = extent(lbs[2])
		Expect(hi).To(BeNumerically("~", 186, 1e-6))
		Expect(lbs[2].b.fs.align).To(Equal("end"))
		// right to left: the start text extends to the left into the line
		_, hi = extent(labelsOf(l.root.byName["r"])[0])
		Expect(hi).To(BeNumerically("~", 196, 1e-6))
	})

	It("rejects invalid sides", func() {
		Expect(renderError(`elements: [{type: line, from: 0;0, to: 9;0, text: {value: x, side: diagonal}}]`)).To(MatchError(ContainSubstring("invalid side")))
	})
})

var _ = Describe("element line end symbols", func() {
	It("put the centroid onto the line end by default", func() {
		l := layoutOf(`elements: [{name: l, type: line, from: 0;0, to: 100;0, arrow: {end: {element: {type: triangle, size: 20}, clip: false}}}]`)
		sym := l.root.byName["l"].heads[0].symbol
		c := MustWithOffset(0, R(sym.anchor("centroid")))
		Expect(c).To(BeNear(geom.Vec{X: 100, Y: 0}))
		bc := MustWithOffset(0, R(sym.anchor("c")))
		Expect(bc).NotTo(BeNear(geom.Vec{X: 100, Y: 0}))
	})
})
