package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("gradients along lines and fades", func() {
	It("draw gradients along lines in pieces", func() {
		svg := renderString("elements:\n  - {type: arrow, from: (0;0), to: (100;0), stroke: {width: 4, gradient: {type: along, stops: [red, blue]}}}\n")
		// the first piece nearly red
		Expect(svg).To(MatchRegexp(`<path d="M 0 0 [^"]*" fill="none" stroke="#f[0-9a-f]0{3}[0-9a-f]"`))
		// the head graded up to its tip, which gets the color of the end
		Expect(svg).To(MatchRegexp(`<path d="[^"]*Z" fill="url\(#[^)]+\)"`))
		Expect(svg).To(MatchRegexp(`<linearGradient [^>]*gradientUnits="userSpaceOnUse"[^>]*>.*<stop offset="1" stop-color="#0000ff"/></linearGradient>`))
	})

	It("grade the caps of gradients along lines", func() {
		svg := renderString("elements:\n  - {type: line, from: (0;0), to: (100;0), stroke: {width: 20, cap: round, gradient: {type: along, stops: [red, blue]}}}\n")
		// the pieces of the line are butt, the caps are clipped to circles
		Expect(svg).NotTo(ContainSubstring(`stroke-linecap="round"`))
		Expect(svg).To(MatchRegexp(`<clipPath id="[^"]+"><circle cx="100" cy="0" r="10"/></clipPath>`))
		// the outer edge of the end cap in (nearly) the color of the end
		Expect(svg).To(MatchRegexp(`<path d="M 10[0-9.]* 0 L 110 0" fill="none" stroke="#0[0-9a-f]00f[0-9a-f]"`))
		solid := renderString("elements:\n  - {type: line, from: (0;0), to: (100;0), stroke: {width: 20, cap: round, gradient: {type: along, caps: solid, stops: [red, blue]}}}\n")
		// the outer edge of the end cap in the plain color of the end
		Expect(solid).To(MatchRegexp(`<path d="M 10[0-9.]* 0 L 110 0" fill="none" stroke="#0000ff"`))
	})

	It("measure centered gradients from the middle", func() {
		svg := renderString("elements:\n  - {type: line, from: (0;0), to: (100;0), stroke: {width: 4, gradient: {type: along, centered: true, stops: [red, blue]}}}\n")
		// both ends blue-ish, the middle red
		Expect(svg).To(MatchRegexp(`<path d="M 0 0 [^"]*" fill="none" stroke="#0[0-9a-f]{3}f[0-9a-f]`))
		Expect(svg).To(MatchRegexp(`<path d="M 50 0 [^"]*" fill="none" stroke="#f`))
	})

	It("draw gradients across lines as nested strokes", func() {
		svg := renderString("elements:\n  - {type: line, from: (0;0), to: (100;0), stroke: {width: 16, gradient: {type: across, stops: [white, black]}}}\n")
		Expect(svg).To(ContainSubstring(`stroke-width="16"`))
		Expect(svg).To(ContainSubstring(`stroke-width="1"`))
	})

	It("mask transparent gradients and fades", func() {
		svg := renderString("elements:\n  - {type: line, from: (0;0), to: (100;0), stroke: {width: 4, gradient: {type: along, stops: [red, \"blue\"]}, opacity: 0.5}}\n")
		Expect(svg).To(ContainSubstring(`<mask id="pic-mask-`))
		svg = renderString("elements:\n  - {type: box, fade: [1, 0]}\n")
		Expect(svg).To(MatchRegexp(`<linearGradient id="pic-grad-\d+" gradientUnits="userSpaceOnUse" gradientTransform="matrix\(80 0 0 50 -40 -25\)" x1="0" y1="0.5" x2="1" y2="0.5"><stop offset="0" stop-color="#ffffff"/><stop offset="1" stop-color="#ffffff" stop-opacity="0"/>`))
		svg = renderString("elements:\n  - {type: box, fade: {type: radial, stops: [1, \"0.5 50%\"]}}\n")
		Expect(svg).To(ContainSubstring(`<stop offset="0.5" stop-color="#ffffff" stop-opacity="0.5"/>`))
		svg = renderString("elements:\n  - {type: arrow, from: (0;0), to: (100;0), fade: {type: along, stops: [1, 0]}}\n")
		Expect(svg).To(MatchRegexp(`<mask id="pic-mask-\d+"[^>]*>\n<path [^>]*stroke="#[0-9a-f]{6}"`))
	})

	It("give crops a soft edge", func() {
		svg := renderString("elements:\n  - {type: box, crop: {shape: circle, fade: 12}}\n")
		Expect(svg).To(ContainSubstring(`<feGaussianBlur stdDeviation="4"/>`))
		Expect(svg).To(MatchRegexp(`<mask id="pic-mask-\d+"[^>]*><path d="[^"]*" fill="white" filter="url\(#pic-blur-\d+\)"/></mask>`))
	})

	It("report invalid fades", func() {
		Expect(renderError("elements:\n  - {type: box, fade: {type: along, stops: [1, 0]}}\n")).To(MatchError(ContainSubstring("along is only possible for lines")))
		Expect(renderError("elements:\n  - {type: box, fade: [1]}\n")).To(MatchError(ContainSubstring("at least two stops")))
		Expect(renderError("elements:\n  - {type: box, fade: [2, 0]}\n")).To(MatchError(ContainSubstring("between 0 and 1")))
		Expect(renderError("elements:\n  - {type: box, fill: {gradient: {type: along, stops: [red, blue]}}}\n")).To(MatchError(ContainSubstring("only possible for strokes")))
	})
})
