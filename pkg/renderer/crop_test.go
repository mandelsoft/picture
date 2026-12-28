package renderer

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("crop", func() {
	It("clips the drawing of an element, not its labels", func() {
		svg := renderString("elements:\n  - {type: box, size: [100, 60], crop: {n: 10, e: 20%}, caption: below}\n")
		// the box reduced: x from -50 to 30, y from -20 to 30
		Expect(svg).To(MatchRegexp(`<clipPath id="pic-clip-1"><path d="M -50 -20 L 30 -20 L 30 30 L -50 30 [^"]*Z"`))
		Expect(svg).To(MatchRegexp(`<g clip-path="url\(#pic-clip-1\)">\n<path [^>]*/>\n</g>\n<g transform="[^"]*"><text`))
	})

	It("clips to circles, ellipses and curves through points", func() {
		svg := renderString("elements:\n  - {type: box, size: [100, 60], crop: {shape: circle}}\n  - {name: s, type: star, at: (200;0), crop: {points: [(-30;30), (30;30), (0;-30)], route: curved}}\n")
		Expect(svg).To(ContainSubstring(`<clipPath id="pic-clip-1"><path d="M 30 0 A 30 30 0 0 0 -30 0 A 30 30 0 0 0 30 0 Z"`))
		Expect(svg).To(MatchRegexp(`<clipPath id="pic-clip-2"><path d="M [^"]* C [^"]*Z"[^>]*/>`))
	})

	It("clips groups and instances to their sector and closes them", func() {
		svg := renderString("components:\n  c:\n    elements: [{type: box, size: [80, 40]}, {type: circle, radius: 10, at: (40;20)}]\nelements:\n  - {name: i, type: c, sector: {from: 0, to: 90}}\n")
		Expect(svg).To(MatchRegexp(`<g id="i"[^>]*>\n<g clip-path="url\(#pic-clip-1\)">\n<g`))
		Expect(renderError("components:\n  c:\n    elements: [{type: box}]\nelements:\n  - {type: c, crop: 5, group: open}\n")).To(MatchError(ContainSubstring("crop, sector, fade or blur and nested elements must be a closed group")))
	})

	It("makes the visible part the outline, or keeps the uncropped one", func() {
		l := layoutOf("elements:\n  - {name: a, type: box, size: [100, 60], crop: {s: 50%}}\n  - {name: b, type: box, size: [100, 60], crop: {s: 50%, adjustAnchors: false}}\n")
		a, b := l.root.byName["a"], l.root.byName["b"]
		Expect(a.w).To(BeNumerically("~", 100, 1e-9))
		Expect(a.h).To(BeNumerically("~", 30, 1e-9))
		Expect(Must(a.localAnchor("s")).Y).To(BeNumerically("~", 0, 1e-9))
		Expect(Must(a.localAnchor("e")).Y).To(BeNumerically("~", -15, 1e-9))
		Expect(b.h).To(BeNumerically("~", 60, 1e-9))
		Expect(Must(b.localAnchor("s")).Y).To(BeNumerically("~", 30, 1e-9))
		Expect(renderError("elements:\n  - {name: a, type: box, crop: {points: [a.nw, a.ne, a.s]}}\n")).To(MatchError(ContainSubstring("vectors relative to the center")))
	})

	It("inverts the region and keeps the anchors", func() {
		svg := renderString("elements:\n  - {name: a, type: box, size: [100, 60], crop: {shape: circle, invert: true}}\n")
		Expect(svg).To(MatchRegexp(`<clipPath id="pic-clip-1"><path d="M -250 -230 L 250 -230 L 250 230 L -250 230 L -250 -230 Z M 30 0 A [^"]*Z" clip-rule="evenodd"/>`))
		a := layoutOf("elements:\n  - {name: a, type: box, size: [100, 60], crop: {shape: circle, invert: true}}\n").root.byName["a"]
		Expect(a.w).To(BeNumerically("~", 100, 1e-9))
	})

	It("keeps the cut off part partly visible with a transparency and keeps the anchors", func() {
		svg := renderString("elements:\n  - {type: box, size: [100, 60], crop: {inset: 10, transparency: 70%}}\n  - {type: box, size: [100, 60], at: (200;0), crop: {inset: 10, transparency: 70%, invert: true}}\n")
		// the region transparent, with invert the rest
		Expect(svg).To(MatchRegexp(`<mask id="pic-mask-1" maskUnits="userSpaceOnUse"[^>]*><rect [^>]* fill="white"/><path d="M -40 -20 [^"]*Z" fill="black" fill-opacity="0.7"/></mask>`))
		Expect(svg).To(MatchRegexp(`<mask id="pic-mask-2" [^>]*><rect [^>]* fill="white" fill-opacity="0.3"/><path [^>]* fill="white"/></mask>`))
		Expect(svg).To(ContainSubstring(`<g mask="url(#pic-mask-1)">`))
		a := layoutOf("elements:\n  - {name: a, type: box, size: [100, 60], crop: {inset: 10, transparency: 70%}}\n").root.byName["a"]
		Expect(a.w).To(BeNumerically("~", 100, 1e-9))
		Expect(renderError("elements:\n  - {type: box, crop: {inset: 10, transparency: 2}}\n")).To(MatchError(ContainSubstring("transparency must be in [0,1]")))
	})

	It("reports invalid crops", func() {
		Expect(renderError("elements:\n  - {type: box, crop: {shape: star}}\n")).To(MatchError(ContainSubstring(`invalid shape "star"`)))
		Expect(renderError("elements:\n  - {type: box, crop: 50%}\n")).To(MatchError(ContainSubstring("leave nothing")))
		Expect(renderError("elements:\n  - {type: box, crop: {points: [(0;0), (10;0)]}}\n")).To(MatchError(ContainSubstring("at least three points")))
		Expect(renderError("elements:\n  - {type: box, crop: {inset: 2, points: [(0;0), (10;0), (0;10)]}}\n")).To(MatchError(ContainSubstring("cannot be combined")))
		_, err := Layout(Must(spec.Parse([]byte("elements:\n  - {type: box, crop: 5}\n"))))
		Expect(err).To(MatchError(ContainSubstring("crop is not possible for PowerPoint shapes")))
	})
	It("crop to the outline and draw the border", func() {
		svg := renderString("elements:\n  - {type: star, size: 80, fill: gold, crop: {shape: outline, fade: 10, border: \"2 red\"}}\n")
		Expect(svg).To(ContainSubstring("feGaussianBlur"))
		// the soft edge inside the outline: the mask is eroded first
		Expect(svg).To(ContainSubstring(`<feMorphology operator="erode"`))
		Expect(svg).To(MatchRegexp(`<path d="[^"]+"[^>]* fill="none" stroke="#ff0000" stroke-width="2"`))
		Expect(renderError("elements:\n  - {type: box, crop: {shape: outline, inset: 5}}\n")).To(MatchError(ContainSubstring("cannot have insets")))
		Expect(renderError("elements:\n  - {type: line, from: (0;0), to: (10;0), crop: {shape: outline}}\n")).To(MatchError(ContainSubstring("closed outline")))
	})
})

var _ = Describe("blur", func() {
	It("blurs elements and closes groups", func() {
		svg := renderString("elements:\n  - {name: a, type: box, blur: 4}\n  - {name: g, type: group, blur: 2, elements: [{type: box}]}\n")
		Expect(svg).To(ContainSubstring(`<feGaussianBlur stdDeviation="2"/>`))
		Expect(svg).To(ContainSubstring(`<feGaussianBlur stdDeviation="1"/>`))
		Expect(svg).To(MatchRegexp(`<g id="a">\n<g filter="url\(#pic-blur-\d+\)">`))
		Expect(renderError("elements:\n  - {type: group, blur: 2, group: open, elements: [{type: box}]}\n")).To(MatchError(ContainSubstring("fade or blur and nested elements must be a closed group")))
		Expect(renderError("elements:\n  - {type: box, blur: -2}\n")).To(MatchError(ContainSubstring("blur must not be negative")))
	})

	It("blurs the crop region, or with invert the rest", func() {
		svg := renderString("elements:\n  - {name: a, type: box, size: [100, 60], crop: {shape: circle, blur: 6}}\n")
		Expect(svg).To(MatchRegexp(`<g mask="url\(#pic-mask-\d+\)"><g id="pic-smear-\d+">`))
		Expect(svg).To(MatchRegexp(`<use href="#pic-smear-\d+" filter="url\(#pic-blur-\d+\)"/>`))
		// the anchors stay those of the element
		l := layoutOf("elements:\n  - {name: a, type: box, size: [100, 60], crop: {inset: 10, blur: 6, invert: true}}\n")
		Expect(l.root.byName["a"].h).To(BeNumerically("~", 60, 1e-9))
		Expect(renderError("elements:\n  - {type: box, crop: {blur: 0}}\n")).To(MatchError(ContainSubstring("blur must be positive")))
	})
})
