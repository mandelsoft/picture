package renderer

import (
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("element patterns", func() {
	It("repeat an element in tiles", func() {
		svg := renderString("elements:\n  - {type: box, size: [100, 60], fill: {pattern: {element: {type: square, size: 10, fill: red}, gap: 10}, background: yellow}}\n")
		// a tile of 21x21 (the square with its stroke and the gap) with the
		// background and the square in its middle
		Expect(svg).To(MatchRegexp(`<pattern id="pic-pattern-1" patternUnits="userSpaceOnUse" width="21" height="21"><rect width="21" height="21" fill="#ffff00"/><g transform="translate\(10.5 10.5\)"><g[^>]*>\n<path d="M -5 -5 [^"]*"[^>]* fill="#ff0000"`))
		Expect(svg).To(ContainSubstring(`fill="url(#pic-pattern-1)"`))
	})

	It("paint strokes", func() {
		svg := renderString("elements:\n  - {type: line, from: (0;0), to: (100;0), stroke: {width: 10, pattern: {element: {type: circle, radius: 3}}}}\n")
		Expect(svg).To(ContainSubstring(`<pattern id="pic-pattern-1"`))
		Expect(svg).To(MatchRegexp(`stroke="url\(#pic-pattern-1\)" stroke-width="10"`))
	})

	It("transform the pattern and shift rows", func() {
		svg := renderString("elements:\n  - {type: box, fill: {pattern: {element: {type: square, size: 10}, size: [20, 10], rotate: 90, scale: 2, offset: 50%}}}\n")
		Expect(svg).To(MatchRegexp(`(?s)<pattern id="pic-pattern-1" patternUnits="userSpaceOnUse" width="20" height="20" patternTransform="[^"]*rotate\(-90\) scale\(2\)"><g transform="translate\(10 5\)">.*</g><g transform="translate\(20 15\)">`))
	})

	It("use components of the document and replace other paints", func() {
		svg := renderString("components:\n  dot:\n    elements: [{type: circle, radius: 3, fill: blue}]\nstyles:\n  s: {fill: red}\nelements:\n  - {type: box, style: s, fill: {pattern: {element: {type: dot}}}}\n")
		Expect(svg).To(ContainSubstring(`fill="url(#pic-pattern-1)"`))
		Expect(svg).NotTo(ContainSubstring(`fill="#ff0000"`))
		sc := Must(Layout(Must(spec.Parse([]byte("elements:\n  - {type: box, fill: {pattern: {element: {type: box}}, background: gold}}\n")))))
		Expect(sc.Items[0].(*Shape).Fill.Color.Hex()).To(Equal("#ffd700"))
		Expect(renderError("elements:\n  - {type: box, fill: {pattern: {size: [10, 10]}}}\n")).To(MatchError(ContainSubstring("element required")))
	})
	It("rotate predefined patterns and bitmaps", func() {
		svg := renderString("elements:\n  - {type: box, fill: {pattern: horzbrick, scale: 2, rotate: 30}, stroke: {width: 8, bitmap: [\"10\", \"01\"], rotate: 45}}\n")
		Expect(svg).To(MatchRegexp(`<pattern id="[^"]+" patternUnits="userSpaceOnUse" width="16" height="16" patternTransform="[^"]+">`))
		Expect(strings.Count(svg, "patternTransform")).To(Equal(2))
		Expect(renderString("elements:\n  - {type: box, fill: {pattern: horzbrick}}\n")).NotTo(ContainSubstring("patternTransform"))
	})
})
