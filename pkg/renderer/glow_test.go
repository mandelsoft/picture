package renderer

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("glow", func() {
	It("draws a glow behind shapes, also with a shadow", func() {
		svg := renderString(`
elements:
  - {name: a, type: box, glow: true}
  - {name: b, type: circle, glow: deepskyblue, shadow: true, at: a.c + (100;0)}
  - {name: c, type: box, glow: {radius: 200%, color: red, opacity: 0.5}, at: b.c + (100;0)}
`)
		Expect(svg).To(MatchRegexp(`<filter id="[^"]*glow-\d+"[^>]*><feMorphology in="SourceAlpha" operator="dilate" radius="2.667"/><feGaussianBlur stdDeviation="2.667" result="glowa"/><feFlood flood-color="#ffd700" flood-opacity="0.8"/>`))
		// with the shadow: glow, shadow, element
		Expect(svg).To(ContainSubstring(`flood-color="#00bfff"`))
		Expect(svg).To(ContainSubstring(`<feMergeNode in="glow"/><feMergeNode in="shadow"/><feMergeNode in="SourceGraphic"/>`))
		// relative radius: of the default 8
		Expect(svg).To(ContainSubstring(`radius="5.333"`))
		Expect(svg).To(ContainSubstring(`flood-color="#ff0000" flood-opacity="0.5"`))
		Expect(svg).To(MatchRegexp(`<g id="a"[^>]* filter="url\(#[^)]*glow-\d+\)"`))
	})

	It("switches off a glow and closes instances", func() {
		Expect(renderString("elements:\n  - {type: box, glow: {enabled: false}}\n")).NotTo(ContainSubstring("feMorphology"))
		Expect(renderError(`
components:
  c:
    elements: [{type: box}]
elements:
  - {type: c, glow: true, group: open}
`)).To(MatchError(ContainSubstring("an element with fill, stroke, opacity, shadow, glow, crop, sector, fade or blur and nested elements must be a closed group")))
		Expect(renderError("elements:\n  - {type: box, glow: nocolor}\n")).To(MatchError(ContainSubstring("glow:")))
	})

	It("describes the glow in the scene", func() {
		doc := Must(spec.Parse([]byte("elements:\n  - {name: a, type: box, glow: {color: red, radius: 4}}\n  - {name: l, type: line, from: (0;-40), to: (50;-40), glow: true}\n")))
		sc := Must(Layout(doc))
		a := sc.Items[0].(*Shape)
		Expect(a.Glow).NotTo(BeNil())
		Expect(a.Glow.Radius).To(Equal(4.0))
		Expect(a.Glow.Color.R).To(Equal(uint8(255)))
		Expect(a.Glow.Opacity).To(Equal(0.8))
		Expect(sc.Items[1].(*Line).Glow).NotTo(BeNil())
	})
})
