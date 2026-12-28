package renderer

import (
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("formulas", func() {
	It("set formulas in texts with markup", func() {
		// glyphs of the math font as outlines, quoted texts and other parts as texts
		svg := renderString("elements:\n  - {type: text, text: {markup: true, value: 'with $x = frac{a}{sqrt{b}}$ and $alpha$'}}\n")
		// the fraction bar and the rule of the root
		Expect(strings.Count(svg, `<rect `)).To(Equal(2))
		// the glyphs of the math font as outlines
		Expect(strings.Count(svg, `" fill="#000000"/>`)).To(BeNumerically(">=", 7))
		Expect(svg).NotTo(ContainSubstring(">x</text>"))
		Expect(svg).To(ContainSubstring(">with </text>"))
		Expect(svg).To(ContainSubstring("> and </text>"))
	})

	It("make lines with high formulas higher", func() {
		plain := Must(spec.Parse([]byte("elements:\n  - {name: t, type: text, text: {markup: true, value: 'x'}}\n")))
		high := Must(spec.Parse([]byte("elements:\n  - {name: t, type: text, text: {markup: true, value: '$frac{frac{a}{b}}{frac{c}{d}}$'}}\n")))
		hp := Must(Layout(plain)).Canvas.Height()
		hh := Must(Layout(high)).Canvas.Height()
		Expect(hh).To(BeNumerically(">", hp+10))
	})

	It("keep formulas together when wrapping", func() {
		svg := renderString("elements:\n  - {type: text, text: {markup: true, wrap: 40, value: 'a b $x + y + z$ c'}}\n")
		// the formula on a line of its own, not broken
		Expect(svg).To(ContainSubstring(">a b</text>"))
		Expect(svg).To(MatchRegexp(`>a b</text>(<path [^>]+/>){5}<text [^>]+>c</text>`))
	})

	It("draw formulas as outlines for PowerPoint", func() {
		sc := Must(Layout(Must(spec.Parse([]byte("elements:\n  - {type: text, text: {markup: true, value: '$sqrt{x}$'}}\n")))))
		var t *Text
		for _, it := range sc.Items {
			switch v := it.(type) {
			case *Text:
				t = v
			case *Shape:
				t = v.Labels[0]
			}
		}
		Expect(t).NotTo(BeNil())
		Expect(t.Outline).NotTo(BeEmpty())
		// the radical sign a glyph, its rule a polygon
		Expect(t.Strokes).To(BeEmpty())
		Expect(t.Runs[0][0].Formula).NotTo(BeNil())
	})

	It("escape $ in texts composed of parts", func() {
		Expect(spec.EscapeMarkup("5 $")).To(Equal(`5 \$`))
		svg := renderString("elements:\n  - {type: text, text: {markup: true, value: 'costs 5 \\$'}}\n")
		Expect(svg).To(ContainSubstring("costs 5 $"))
	})

	It("report errors of formulas", func() {
		Expect(renderError("elements:\n  - {type: text, text: {markup: true, value: '$frac{a}$'}}\n")).To(MatchError(ContainSubstring("$frac{a}$")))
		Expect(renderError("elements:\n  - {type: text, text: {markup: true, value: 'open $x'}}\n")).To(MatchError(ContainSubstring("missing $")))
		Expect(strings.Contains(renderString("elements:\n  - {type: text, text: 'no markup $x$'}\n"), "no markup $x$")).To(BeTrue())
	})
})
