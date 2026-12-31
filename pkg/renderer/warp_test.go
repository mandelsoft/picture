package renderer

import (
	"math"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"

	. "github.com/mandelsoft/goutils/testutils"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("warped shapes", func() {
	It("lay the outline over the path", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [100, 20], warp: {points: [[0, 0], [50, 50], [100, 0]], route: arc}}
  - {name: s, type: box, size: [100, 20], warp: {points: [[0, 0], [0, 200]]}, at: 300;0}
`)
		a := l.root.byName["a"]
		// the arc through the points: a half circle with radius 50, the
		// outline between the radii 40 and 60
		bb := pathBox(a.outline.Flat)
		Expect(bb.Width()).To(BeNumerically("~", 120, 0.5))
		Expect(bb.Height()).To(BeNumerically("~", 60, 0.5))
		m := geom.Vec{X: 0, Y: bb.Max.Y} // the center of the circle (relative to the centered outline)
		for _, p := range a.outline.Flat {
			Expect(p.Dist(m)).To(BeNumerically(">=", 40-0.5))
			Expect(p.Dist(m)).To(BeNumerically("<=", 60+0.5))
		}
		// a straight vertical path: turned and stretched
		s := l.root.byName["s"]
		Expect(s.w).To(BeNumerically("~", 20, 1e-6))
		Expect(s.h).To(BeNumerically("~", 200, 1e-6))
	})

	It("warps the text, unless warpTexts is false", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [100, 20], text: abc, warp: {points: [[0, 0], [50, 50], [100, 0]], route: arc}}
  - {name: k, type: box, size: [100, 20], text: abc, warpTexts: false, warp: {points: [[0, 0], [50, 50], [100, 0]], route: arc}}
`)
		a := l.root.byName["a"]
		Expect(a.curved).To(HaveLen(3))
		// the characters stand on the arc: the first turned clockwise, the
		// last counterclockwise
		Expect(math.Abs(a.curved[1].rot)).To(BeNumerically("<", 10))
		Expect(a.curved[0].rot * a.curved[2].rot).To(BeNumerically("<", 0))
		Expect(l.root.byName["k"].curved).To(BeNil())
		// a kept text is placed at the mapped point of the original, not at
		// the centroid of the warped outline
		k := l.root.byName["k"]
		Expect(k.keptAt).NotTo(BeNil())
		lb := MustWithOffset(0, R(k.label(geom.Identity(), false)))
		c := k.frameFor(false).Invert(lb.x.Apply(geom.Vec{}))
		Expect(c).To(BeNear(*k.keptAt))
		Expect(c.Dist(MustWithOffset(0, R(k.localAnchor("centroid"))))).To(BeNumerically(">", 5))
	})

	It("warps the outlines of texts as a whole", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [100, 20], text: abc, warpTexts: outline, warp: {points: [[0, 0], [50, 50], [100, 0]], route: arc}}
`)
		a := l.root.byName["a"]
		Expect(a.curved).To(BeNil())
		Expect(a.wholeText).NotTo(BeNil())
		Expect(len(a.wholeText.polys)).To(BeNumerically(">=", 3))
		// the outlines are bent: points of the same height lie on the arc,
		// so the text is higher in the middle than at the ends
		var r geom.Rect
		for _, poly := range a.wholeText.polys {
			for _, p := range poly {
				r.Add(p)
			}
		}
		Expect(r.Width()).To(BeNumerically(">", 15))
		svg := renderString(`
elements:
  - {type: box, size: [100, 20], text: abc, warpTexts: outline, pull: [{at: ne, by: [10, 10]}]}
`)
		Expect(svg).NotTo(ContainSubstring("<text"))
		Expect(svg).To(MatchRegexp(`<path d="M[^"]+Z" fill="#000000"`))
		// an affine map (skew, flip): the text stays a text with the map
		skewed := renderString(`
elements:
  - {type: box, size: [100, 20], text: abc, warpTexts: outline, skew: [20, 0]}
`)
		Expect(skewed).To(ContainSubstring("<text"))
		Expect(skewed).To(MatchRegexp(`<g transform="[^"]*matrix\(`))
		// texts with markup and formulas, too
		rich := renderString(`
elements:
  - {type: box, text: {value: "*x* $sqrt{y}$", markup: true}, warpTexts: outline, pull: [{at: ne, by: [10, 10]}]}
`)
		Expect(rich).NotTo(ContainSubstring("<text"))
		Expect(rich).To(MatchRegexp(`<path d="M[^"]+Z" fill="#000000"`))
		Expect(renderError(`
elements:
  - {type: box, text: x, warpTexts: round, skew: [20, 0]}
`)).To(MatchError(ContainSubstring("warpTexts: chars, outline, keep")))
	})

	It("passes the mapping of the texts to the parts of instances", func() {
		l := layoutOf(`
components:
  card:
    elements:
      - {name: t, type: box, size: [100, 20], text: abc}
      - {name: o, type: box, size: [100, 20], text: abc, warpTexts: chars, at: t.c + (0;-30)}
elements:
  - {name: a, type: card, warpTexts: outline, warp: {points: [[0, 0], [50, 50], [100, 0]], route: arc}}
  - {name: k, type: card, warpTexts: keep, warp: {points: [[0, 0], [50, 50], [100, 0]], route: arc}}
`)
		a := l.root.byName["a"].inner
		Expect(a.byName["t"].wholeText).NotTo(BeNil())
		Expect(a.byName["o"].wholeText).To(BeNil())
		Expect(a.byName["o"].curved).To(HaveLen(3))
		k := l.root.byName["k"].inner
		Expect(k.byName["t"].curved).To(BeNil())
		Expect(k.byName["t"].keptAt).NotTo(BeNil())
		Expect(k.byName["o"].curved).To(HaveLen(3))
	})

	It("maps element labels like texts", func() {
		l := layoutOf(`
components:
  tag:
    elements:
      - {name: r, type: box, size: [60, 20], text: tag}
elements:
  - {name: o, type: box, size: [160, 56], text: {element: {name: lo, type: tag}}}
  - {name: c, type: box, size: [160, 56], text: {element: {name: lc, type: tag}}, pull: [{at: c + (20;0), by: [0, 28], radius: 55}]}
  - {name: w, type: box, size: [160, 56], text: {element: {name: lw, type: tag}}, warpTexts: outline, pull: [{at: c + (20;0), by: [0, 28], radius: 55}]}
  - {name: k, type: box, size: [160, 56], text: {element: {name: lk, type: tag}}, warpTexts: keep, pull: [{at: c + (20;0), by: [0, 28], radius: 55}]}
`)
		for _, n := range []string{"lo", "lc", "lw", "lk"} {
			Expect(l.root.resolve(l.root.byName[n])).To(Succeed())
		}
		rel := func(label, host string) geom.Vec {
			return l.root.byName[label].center.Sub(l.root.byName[host].center)
		}
		// chars: moved up and turned, keep: moved up only
		Expect(rel("lc", "c").Y).To(BeNumerically("<", rel("lo", "o").Y-5))
		Expect(math.Abs(l.root.byName["lc"].rot)).To(BeNumerically(">", 5))
		Expect(rel("lk", "k").Y).To(BeNumerically("<", rel("lo", "o").Y-5))
		Expect(l.root.byName["lk"].rot).To(BeNumerically("~", 0, 1e-9))
		// outline: the parts are warped, their texts as outlines
		lw := l.root.byName["lw"]
		Expect(lw.rot).To(BeNumerically("~", 0, 1e-9))
		Expect(lw.inner.byName["r"].wholeText).NotTo(BeNil())
	})

	It("places the element above or below the path", func() {
		l := layoutOf(`
elements:
  - {name: u, type: box, size: [100, 20], warp: {points: [[0, 0], [50, 50], [100, 0]], route: arc, side: above}}
  - {name: d, type: box, size: [100, 20], warp: {points: [[0, 0], [50, 50], [100, 0]], route: arc, side: below, gap: 5}}
`)
		// above: between the radii 50 and 70, below: 25 and 45
		for name, r := range map[string][2]float64{"u": {50, 70}, "d": {25, 45}} {
			n := l.root.byName[name]
			bb := pathBox(n.outline.Flat)
			m := geom.Vec{Y: bb.Max.Y}
			for _, p := range n.outline.Flat {
				Expect(p.Dist(m)).To(BeNumerically(">=", r[0]-0.5), name)
				Expect(p.Dist(m)).To(BeNumerically("<=", r[1]+0.5), name)
			}
		}
		Expect(renderError(`
elements:
  - {type: box, warp: {points: [[0, 0], [10, 0]], side: left}}
`)).To(MatchError(ContainSubstring("invalid side")))
	})

	It("warps the parts of groups and component instances", func() {
		l := layoutOf(`
components:
  c:
    elements:
      - {name: r, type: box, size: [100, 20], text: abc}
      - {name: l, type: line, from: r.w, to: r.e}
elements:
  - {name: k, type: c, warp: {points: [[0, 0], [50, 50], [100, 0]], route: arc}}
`)
		k := l.root.byName["k"]
		r, ln := k.inner.byName["r"], k.inner.byName["l"]
		Expect(r.curved).To(HaveLen(3))
		// the box and the line are bent: the middle of the line is 50 above
		// its ends
		Expect(len(r.outline.Flat)).To(BeNumerically(">", 20))
		mid := geom.PolylineAt(ln.track, 0.5)
		Expect(ln.track[0].Y - mid.Y).To(BeNumerically("~", 50, 1.5))
		Expect(k.w).To(BeNumerically("~", 120, 2))
	})

	It("draws the path with warp.stroke", func() {
		svg := string(Must(Render(Must(spec.Parse([]byte(`
elements:
  - {type: box, warp: {points: [[0, 0], [100, 0]], stroke: {color: red, dash: [4, 2]}}}
  - {type: group, elements: [{type: box}], warp: {points: [[0, 0], [100, 20]], stroke: blue}}
`))))))
		Expect(svg).To(MatchRegexp(`<path d="M [^"]*"[^>]* fill="none" stroke="#ff0000"[^>]*stroke-dasharray`))
		Expect(svg).To(ContainSubstring(`stroke="#0000ff"`))
	})

	It("reports invalid warps", func() {
		Expect(renderError(`
elements:
  - {type: box, warp: {points: [[0, 0]]}}
`)).To(MatchError(ContainSubstring("at least 2 points")))
		Expect(renderError(`
elements:
  - {type: box, warp: {points: [[0, 0], [10, 0]], route: zigzag}}
`)).To(MatchError(ContainSubstring("invalid route")))
		Expect(renderError(`
elements:
  - {type: box, text: {value: x, position: n}, warp: {points: [[0, 0], [10, 0]]}}
`)).To(MatchError(ContainSubstring("warpTexts: keep")))
		Expect(renderError(`
elements:
  - {type: point, warp: {points: [[0, 0], [10, 0]]}}
`)).To(MatchError(ContainSubstring("not possible for a point")))
	})
})

var _ = Describe("distorted shapes", func() {
	It("skews shapes", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [100, 50], skew: [45, 0]}
`)
		a := l.root.byName["a"]
		Expect(a.w).To(BeNumerically("~", 150, 1e-6))
		Expect(a.h).To(BeNumerically("~", 50, 1e-6))
		// the top right corner moved right
		Expect(pathBox(a.outline.Flat).Max.X).To(BeNumerically("~", 75, 1e-6))
	})

	It("pulls anchors", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [100, 50], pull: [{at: e, by: [30, 0], radius: 20}]}
  - {name: k, type: group, elements: [{name: r, type: box, size: [100, 50]}], pull: [{at: e, by: [30, 0], radius: 20}]}
`)
		a := l.root.byName["a"]
		bb := pathBox(a.outline.Flat)
		Expect(bb.Max.X).To(BeNumerically("~", 80, 0.5))
		// the corners are not moved
		Expect(bb.Min.Y).To(BeNumerically("~", -25, 1e-6))
		Expect(Must(a.localAnchor("e")).X).To(BeNumerically("~", 80, 0.5))
		r := l.root.byName["k"].inner.byName["r"]
		Expect(pathBox(r.outline.Flat).Max.X).To(BeNumerically("~", 80, 0.5))
	})

	It("pulls at points inside elements and at parts", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [100, 50], pull: [{at: c + (30;0), by: [0, 10], radius: 40}]}
  - {name: k, type: group, elements: [{name: r, type: box, size: [100, 50]}, {name: d, type: circle, radius: 5, at: r.c + (35;0)}], pull: [{at: d.c, by: [-20, 0], radius: 15}]}
`)
		a := l.root.byName["a"]
		bb := pathBox(a.outline.Flat)
		// y down: the top above the point (at the distance 25) follows
		// partly, the corners (farther than the radius) stay
		w := 1 - (25.0/40)*(25.0/40)
		Expect(bb.Min.Y).To(BeNumerically("~", -25-10*w*w, 0.1))
		Expect(bb.Min.X).To(BeNumerically("~", -50, 1e-6))
		d := l.root.byName["k"].inner.byName["d"]
		// local coordinates of the dot: its outline (at the distance 5 of
		// the point) is moved left
		v := 1 - (5.0/15)*(5.0/15)
		Expect(pathBox(d.outline.Flat).Min.X).To(BeNumerically("~", -5-20*v*v, 0.1))
	})

	It("reports invalid distortions", func() {
		Expect(renderError(`
elements:
  - {type: box, pull: [{by: [1, 0]}]}
`)).To(MatchError(ContainSubstring("anchor (at) is missing")))
		Expect(renderError(`
elements:
  - {type: box, pull: [{at: x, by: [1, 0]}]}
`)).To(MatchError(ContainSubstring("unknown anchor")))
		Expect(renderError(`
elements:
  - {type: box, pull: [{at: c + x.c, by: [1, 0]}]}
`)).To(MatchError(ContainSubstring("unknown anchor")))
		Expect(renderError(`
elements:
  - {type: box, skew: [85, 0]}
`)).To(MatchError(ContainSubstring("less than 80")))
		Expect(renderError(`
elements:
  - {type: point, skew: [10, 0]}
`)).To(MatchError(ContainSubstring("not possible for a point")))
	})

	It("keeps the anchors of the original with anchorBase original", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [100, 50], skew: [45, 0]}
  - {name: b, type: box, size: [100, 50], skew: [45, 0], anchorBase: original}
`)
		// the corner of the original moved with the skew
		ne := Must(l.root.byName["b"].localAnchor("@30"))
		Expect(ne.X).To(BeNumerically("~", 25/math.Tan(math.Pi/6)+25, 1e-3))
		Expect(ne.Y).To(BeNumerically("~", -25, 1e-6))
		// the border point of the result in the direction 30°
		Expect(Must(l.root.byName["a"].localAnchor("@30")).X).To(BeNumerically("~", 25/math.Tan(math.Pi/6), 1e-3))
		Expect(renderError(`
elements:
  - {type: box, anchorBase: x, skew: [10, 0]}
`)).To(MatchError(ContainSubstring("invalid anchorBase")))
		Expect(renderError(`
elements:
  - {type: box, anchorBase: original}
`)).To(MatchError(ContainSubstring("only possible for warped")))
	})

	It("takes relative lengths at the place they are used", func() {
		l := layoutOf(`
components:
  tagged:
    params: {gap: 0}
    elements:
      - {name: r, type: box, size: [80, 30], labels: [{value: tag, position: n, anchor: s, gap: "${gap}", size: 20}]}
elements:
  - {name: a, type: box, size: [100, 50], pull: [{at: e, by: [30, 0], radius: "20%"}]}
  - {name: b, type: box, size: [100, 40], warp: {points: [[0, 0], [100, 0]], side: above, gap: "50%"}}
  - {name: t, type: tagged, params: {gap: "50%"}}
`)
		// 20% of the farthest point (the distance to the left corners)
		far := math.Hypot(100, 25)
		bb := pathBox(l.root.byName["a"].outline.Flat)
		Expect(bb.Max.X).To(BeNumerically("~", 80, 0.5))
		// the corners (25 from e) are outside of the radius: not moved
		Expect(far * 0.2).To(BeNumerically("<", 25))
		corner := math.Inf(1)
		for _, p := range l.root.byName["a"].outline.Flat {
			corner = math.Min(corner, p.Dist(geom.Vec{X: 50, Y: -25}))
		}
		Expect(corner).To(BeNumerically("<", 1e-6))
		// the box stands 50% of its height above the path
		b := l.root.byName["b"]
		Expect(b.warpPath[0].Y - pathBox(b.outline.Flat).Max.Y).To(BeNumerically("~", 20, 1e-6))
		// the gap of the label: 50% of the font size
		r := l.root.byName["t"].inner.byName["r"]
		lbs := Must(r.labels(geom.Identity(), false))
		Expect(lbs).To(HaveLen(1))
		bottom := math.Inf(-1)
		for _, p := range lbs[0].corners() {
			bottom = math.Max(bottom, p.Y)
		}
		Expect(bottom).To(BeNumerically("~", -15-10, 1e-6))
	})

	It("takes relative gaps of placements and lines", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [100, 40], at: 0;0}
  - {name: b, type: box, size: [60, 40], at: 300;0}
  - {name: r, type: box, around: [a], gap: [10%, 50%]}
  - {name: l, type: line, from: a.e, to: b.w, gap: 25%}
  - name: g
    type: group
    flow: right
    flowGap: 50%
    at: 0;-200
    elements: [{name: x, type: box, size: [40, 20]}, {name: y, type: box, size: [80, 20]}]
`)
		r := l.root.byName["r"]
		// the box of a includes the stroke (101 x 41)
		Expect(r.w).To(BeNumerically("~", 101+2*10.1, 1e-6))
		Expect(r.h).To(BeNumerically("~", 41+2*20.5, 1e-6))
		// 25% of the distance of the ends (220) at both ends
		ln := l.root.byName["l"]
		Expect(ln.pts[0].X).To(BeNumerically("~", 50+55, 1e-6))
		Expect(ln.pts[len(ln.pts)-1].X).To(BeNumerically("~", 270-55, 1e-6))
		// 50% of the larger neighbour (80)
		g := l.root.byName["g"]
		x, y := g.inner.byName["x"], g.inner.byName["y"]
		Expect(pathBox(y.drawn().Flat).Min.X + y.center.X - (pathBox(x.drawn().Flat).Max.X + x.center.X)).To(BeNumerically("~", 40, 1e-6))
	})

	It("takes relative sizes of the enclosing element", func() {
		l := layoutOf(`
width: 400
height: 200
components:
  card:
    elements:
      - {name: r, type: box, size: [140, 60]}
elements:
  - {name: a, type: box, size: [50%, 25%]}
  - {name: c, type: circle, radius: 10%}
  - {name: g, type: group, size: [120, 80], elements: [{name: x, type: ellipse, size: 50%}]}
`)
		a := l.root.byName["a"]
		Expect([]float64{a.w, a.h}).To(Equal([]float64{200, 50}))
		// 10% of half of the smaller side (100)
		Expect(l.root.byName["c"].w).To(BeNumerically("~", 2*10, 1e-9))
		x := l.root.byName["g"].inner.byName["x"]
		Expect([]float64{x.w, x.h}).To(Equal([]float64{60, 40}))
		Expect(renderError(`
elements:
  - {name: g, type: group, elements: [{type: box, width: 50%}]}
`)).To(MatchError(ContainSubstring("a relative size needs a size of the enclosing element")))
	})

	It("takes relative font, head and loop sizes", func() {
		l := layoutOf(`
styles:
  big: {text: {size: 20}}
elements:
  - {name: a, type: box, style: big, text: {value: x, size: 50%}}
  - {name: b, type: box, text: {value: x, size: 50%}}
  - {name: c, type: box, caption: {value: x, size: 200%}}
  - {name: l, type: arrow, from: 0;0, to: 100;0, arrow: {end: {type: stealth, size: 200%}}}
`)
		Expect(l.root.byName["a"].el.Text.Size).To(HaveValue(Equal(spec.Absolute(10))))
		fs := Must(l.fontOf(l.root.byName["b"].el.Text))
		Expect(fs.size).To(BeNumerically("~", 6, 1e-9))
		Expect(captionSize(l.root.byName["c"].el.Caption.Size).Value).To(BeNumerically("~", 20, 1e-9))
		_, he := heads(l.root.byName["l"])
		Expect(headLength(he, 1)).To(BeNumerically("~", 2*(6+3), 1e-9))
	})

	It("takes relative stroke widths and paddings", func() {
		l := layoutOf(`
styles:
  thick: {stroke: {width: 4}}
elements:
  - {name: a, type: box, style: thick, stroke: {width: 50%}}
  - {name: b, type: box, stroke: "200% red"}
  - {name: t, type: text, text: {value: x, size: 20, padding: 50%}}
`)
		Expect(l.root.byName["a"].el.Stroke.Width).To(HaveValue(Equal(spec.Absolute(2))))
		st := Must(strokeOf(l.root.byName["b"].el.Stroke, true))
		Expect(st.width).To(BeNumerically("~", 2, 1e-9))
		b := Must(l.layoutText(l.root.byName["t"].el.Text, true, nil))
		Expect(b.pad).To(BeNumerically("~", 10, 1e-9))
	})

	It("takes relative margins and spacings", func() {
		l := layoutOf(`
margin: 10%
elements:
  - {name: a, type: box, size: [200, 50], stroke: none, at: 0;0}
`)
		bb := Must(l.canvasRect())
		Expect(bb.Width()).To(BeNumerically("~", 200+2*20, 1e-6))
		p := multiLines(&spec.Stroke{Width: ptr(spec.Absolute(2)), Spacing: ptr(spec.Percent(50)), Lines: &spec.Lines{Widths: []float64{1, 1}}}, "")
		Expect(p.total).To(BeNumerically("~", 2+1+2, 1e-9))
	})

	It("takes relative block widths, shadows and text radii", func() {
		l := layoutOf(`
elements:
  - {name: l, type: arrow, from: 0;0, to: 200;0, block: 10%}
  - {name: t, type: text, text: {value: x, size: 20, background: gold, radius: 50%}}
`)
		Expect(l.root.byName["l"].el.Block).To(HaveValue(Equal(spec.Absolute(20))))
		sh := Must(shadowOf(&spec.Shadow{DX: ptr(spec.Percent(200)), Blur: ptr(spec.Percent(50))}))
		Expect(sh.dx).To(BeNumerically("~", 6, 1e-9))
		Expect(sh.dy).To(BeNumerically("~", 3, 1e-9))
		Expect(sh.blur).To(BeNumerically("~", 1, 1e-9))
		svg := string(Must(Render(Must(spec.Parse([]byte(`
elements:
  - {type: text, text: {value: x, size: 20, background: gold, padding: 0, radius: 50%}}
`))))))
		// the box is 10 x 24: 50% of the smaller side
		Expect(svg).To(ContainSubstring(`width="10" height="24" rx="5"`))
	})

	It("keeps the form of not warpable parts, only their center is moved", func() {
		l := layoutOf(`
elements:
  - name: g
    skew: [30, 0]
    elements:
      - {name: f, type: box, size: [100, 60]}
      - {name: a, type: box, size: [20, 20], at: f.c + (0;20)}
      - {name: b, type: box, size: [20, 20], at: f.c + (0;20), warpable: false}
`)
		g := l.root.byName["g"]
		a, b := g.inner.byName["a"], g.inner.byName["b"]
		// the warped one is a parallelogram, the other one keeps its square
		Expect(pathBox(a.outline.Flat).Width()).To(BeNumerically(">", 25))
		bb := pathBox(b.outline.Flat)
		Expect(bb.Width()).To(BeNumerically("~", 20, 1e-6))
		Expect(bb.Height()).To(BeNumerically("~", 20, 1e-6))
		// both centers are moved alike
		ca, cb := a.frame().Apply(a.lc), b.frame().Apply(b.lc)
		Expect(ca.Dist(cb)).To(BeNumerically("<", 1e-6))
	})

	It("reports not warpable lines", func() {
		err := renderError(`
elements:
  - {type: line, from: (0;0), to: (10;0), warpable: false}
`)
		Expect(err).To(MatchError(ContainSubstring("warpable: false is not possible for lines")))
	})
})
