package renderer

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

func spanTexts(spans []span) []string {
	var res []string
	for _, s := range spans {
		res = append(res, s.text)
	}
	return res
}

var _ = Describe("markup", func() {
	It("splits a text into formatted spans", func() {
		spans, err := parseMarkup("a **b** *c* __d__ x^{2}", nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(spanTexts(spans)).To(Equal([]string{"a ", "b", " ", "c", " ", "d", " x", "2"}))
		Expect(*spans[1].set.Bold).To(BeTrue())
		Expect(*spans[3].set.Italic).To(BeTrue())
		Expect(*spans[5].set.Underline).To(BeTrue())
		Expect(spans[7].shifts).To(Equal([]int{1}))
	})

	It("nests formats and scripts", func() {
		spans, err := parseMarkup("***x*** e^{-x_{i}}", nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(spanTexts(spans)).To(Equal([]string{"x", " e", "-x", "i"}))
		Expect(*spans[0].set.Bold && *spans[0].set.Italic).To(BeTrue())
		Expect(spans[3].shifts).To(Equal([]int{1, -1}))
	})

	It("applies settings and named styles", func() {
		doc, err := spec.Parse([]byte(`
styles:
  em: {text: {color: red, bold: true}}
elements: []
`))
		Expect(err).NotTo(HaveOccurred())
		st := doc.RootStyles()
		spans, err := parseMarkup("[a]{size: 20, color: blue} [b]{style: em}", st)
		Expect(err).NotTo(HaveOccurred())
		Expect(spanTexts(spans)).To(Equal([]string{"a", " ", "b"}))
		Expect(*spans[0].set.Size).To(Equal(spec.Absolute(20)))
		Expect(spans[0].set.Color).To(Equal("blue"))
		Expect(spans[2].set.Color).To(Equal("red"))
		Expect(*spans[2].set.Bold).To(BeTrue())
	})

	It("escapes characters", func() {
		spans, err := parseMarkup(`\*a\* \[b\] c\_{d}`, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(spanTexts(spans)).To(Equal([]string{"*a* [b] c_{d}"}))
	})

	It("reports errors", func() {
		_, err := parseMarkup("a **b", nil)
		Expect(err).To(MatchError(ContainSubstring(`missing "**"`)))
		_, err = parseMarkup("a [b] c", nil)
		Expect(err).To(MatchError(ContainSubstring("settings {...} expected")))
		_, err = parseMarkup("[b]{style: none}", nil)
		Expect(err).To(MatchError(ContainSubstring(`unknown style "none"`)))
		_, err = parseMarkup("[b]{colour: red}", nil)
		Expect(err).To(HaveOccurred())
	})

	It("renders formatted runs", func() {
		svg := renderString(`
elements:
  - {type: text, text: {markup: true, value: "H_{2}O is **wet**"}}
`)
		Expect(svg).To(ContainSubstring(`>H</text>`))
		Expect(svg).To(ContainSubstring(`>2</text>`))
		Expect(svg).To(ContainSubstring(`font-weight="bold"`))
		Expect(svg).To(ContainSubstring(`font-size="8.4"`)) // 0.7 * 12
		Expect(svg).To(ContainSubstring(`xml:space="preserve"`))
	})

	It("keeps words of several runs together when wrapping", func() {
		l := layoutOf(`
elements:
  - {name: t, type: text, text: {markup: true, wrap: 30, value: "a H_{2}O b"}}
`)
		b, err := l.layoutText(l.root.byName["t"].el.Text, true, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(b.lines).To(Equal([]string{"a", "H2O", "b"}))
		Expect(b.rich[1]).To(HaveLen(3))
	})

	It("sizes the lines by their largest text", func() {
		l := layoutOf(`
elements:
  - {name: t, type: text, text: {markup: true, value: "[big]{size: 20}\nsmall"}}
`)
		b, err := l.layoutText(l.root.byName["t"].el.Text, true, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(b.lineH).To(HaveLen(2))
		Expect(b.lineH[0]).To(BeNumerically("~", 24, 1e-9))
		Expect(b.lineH[1]).To(BeNumerically("~", 14.4, 1e-9))
	})

	It("passes the runs to the scene", func() {
		doc, err := spec.Parse([]byte(`
elements:
  - {type: rect, text: {markup: true, value: "x^{2}"}}
`))
		Expect(err).NotTo(HaveOccurred())
		sc, err := Layout(doc)
		Expect(err).NotTo(HaveOccurred())
		var txt *Text
		for _, it := range sc.Items {
			if s, ok := it.(*Shape); ok && len(s.Labels) > 0 {
				txt = s.Labels[0]
			}
		}
		Expect(txt).NotTo(BeNil())
		Expect(txt.Runs).To(HaveLen(1))
		Expect(txt.Runs[0][1].Script).To(Equal(1))
		Expect(strings.Join(txt.Lines, "")).To(Equal("x2"))
	})
})

var _ = Describe("stepped gradients", func() {
	It("blend the bands", func() {
		g := &spec.Gradient{Stops: []spec.Stop{{Color: "black"}, {Color: "white"}}, Steps: &spec.Steps{N: 2}, Blend: ptr(0.5)}
		stops, err := gradientStops(g)
		Expect(err).NotTo(HaveOccurred())
		var offs []float64
		for _, s := range stops {
			offs = append(offs, s.Offset)
		}
		Expect(offs).To(Equal([]float64{0, 0.375, 0.625, 1}))
		Expect(stops[1].Color.Hex()).To(Equal("#000000"))
		Expect(stops[2].Color.Hex()).To(Equal("#ffffff"))
	})
	It("give every stop a band with as many steps as stops", func() {
		g := &spec.Gradient{Stops: []spec.Stop{{Color: "red"}, {Color: "lime"}, {Color: "blue"}}, Steps: &spec.Steps{Auto: true}}
		stops, err := gradientStops(g)
		Expect(err).NotTo(HaveOccurred())
		Expect(stops[0].Color.Hex()).To(Equal("#ff0000"))
		Expect(stops[2].Color.Hex()).To(Equal("#00ff00"))
		Expect(stops[4].Color.Hex()).To(Equal("#0000ff"))
	})
	It("reject an invalid blend", func() {
		g := &spec.Gradient{Stops: []spec.Stop{{Color: "red"}, {Color: "blue"}}, Steps: &spec.Steps{N: 2}, Blend: ptr(2.0)}
		_, err := gradientStops(g)
		Expect(err).To(MatchError(ContainSubstring("blend")))
	})
})

var _ = Describe("scaleTexts", func() {
	It("scales the text elements of an instance", func() {
		l := layoutOf(`
components:
  c:
    elements:
      - {name: t, type: text, text: x}
elements:
  - {name: a, type: c, scale: 2}
  - {name: b, type: c, scale: 2, scaleTexts: true}
`)
		Expect(l.root.byName["a"].inner.byName["t"].keepSize).To(BeTrue())
		Expect(l.root.byName["b"].inner.byName["t"].keepSize).To(BeFalse())
	})
})

var _ = Describe("style parameters", func() {
	const badge = `
styles:
  em: {fill: tomato}
components:
  badge:
    params:
      label: ""
      look: {type: style, default: []}
    styles:
      badgeLook: {fill: lightsteelblue, text: {bold: true}}
    elements:
      - {name: r, type: rect, style: [badgeLook, "${look}"], text: "${label}"}
`
	It("use the default look, named styles and specifications", func() {
		svg := renderString(badge + `
elements:
  - {type: badge, params: {label: A}}
  - {type: badge, params: {label: B, look: em}}
  - {type: badge, params: {label: C, look: {fill: gold, text: {color: navy}}}}
`)
		Expect(svg).To(ContainSubstring(`fill="#b0c4de"`))
		Expect(svg).To(ContainSubstring(`fill="#ff6347"`))
		Expect(svg).To(ContainSubstring(`fill="#ffd700"`))
		Expect(svg).To(ContainSubstring(`fill="#000080"`))
		Expect(strings.Count(svg, `font-weight="bold"`)).To(Equal(3))
	})
	It("reject invalid values", func() {
		Expect(renderError(badge + `
elements:
  - {type: badge, params: {look: 42}}
`)).To(MatchError(ContainSubstring("style name or specification expected")))
		Expect(renderError(badge + `
elements:
  - {type: badge, params: {look: {colour: red}}}
`)).To(HaveOccurred())
		Expect(renderError(badge + `
elements:
  - {type: badge, params: {look: none}}
`)).To(MatchError(ContainSubstring(`unknown style "none"`)))
	})
	It("are accepted by elements in place", func() {
		svg := renderString(`
elements:
  - {type: rect, style: [{fill: gold}, {stroke: "2 navy"}]}
`)
		Expect(svg).To(ContainSubstring(`fill="#ffd700"`))
		Expect(svg).To(ContainSubstring(`stroke="#000080"`))
	})
})

var _ = Describe("vertical alignment of parts", func() {
	It("aligns parts at the top, middle and bottom of the line", func() {
		l := layoutOf(`
elements:
  - {name: t, type: text, text: [{text: A, size: 30}, {text: t, valign: top}, {text: m, valign: middle}, {text: b, valign: bottom}]}
`)
		b, err := l.layoutText(l.root.byName["t"].el.Text, true, nil)
		Expect(err).NotTo(HaveOccurred())
		ys := map[string]float64{}
		Expect(b.richLines(geom.Vec{}, func(r run, x, base float64) error {
			ys[r.text] = base - r.fs.central()*r.fs.size // the central baseline
			return nil
		})).To(Succeed())
		h := b.lineH[0]
		Expect(ys["t"]).To(BeNumerically("~", b.pad+1.2*12/2, 1e-9))
		Expect(ys["m"]).To(BeNumerically("~", b.pad+h/2, 1e-9))
		Expect(ys["b"]).To(BeNumerically("~", b.pad+h-1.2*12/2, 1e-9))
	})
	It("rejects invalid values", func() {
		Expect(renderError(`
elements:
  - {type: text, text: [{text: x, valign: up}]}
`)).To(MatchError(ContainSubstring(`invalid valign "up"`)))
	})
})
