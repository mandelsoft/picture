package renderer

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// the kinds of elements and the fields of the consistency matrix: a field
// of an element either has an effect or is reported as error, it is never
// silently ignored.
var (
	matrixKinds = map[string]string{
		"box":        "{type: box, size: [60, 40], fill: gold, stroke: \"2 red\"}",
		"circle":     "{type: circle, radius: 20, fill: gold, stroke: \"2 red\"}",
		"line":       "{type: arrow, from: (0;0), via: [(40;30)], to: (80;20)}",
		"text":       "{type: text, text: Hello, fill: gold, stroke: \"2 red\"}",
		"image":      "{type: image, src: \"data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxMCIgaGVpZ2h0PSIxMCI+PHJlY3Qgd2lkdGg9IjEwIiBoZWlnaHQ9IjEwIiBmaWxsPSJyZWQiLz48L3N2Zz4=\", size: [40, 40], stroke: \"2 red\"}",
		"path":       "{type: path, path: \"M 0 0 L 40 0 L 20 30 Z\", fill: gold, stroke: \"2 red\"}",
		"curvedtext": "{type: curvedtext, text: Hello, points: [[0, 0], [60, 30], [120, 0]], route: curved, fill: gold, stroke: \"2 red\"}",
		"group":      "{type: group, elements: [{type: box, size: [30, 20], fill: gold}, {type: arrow, from: (0;0), to: (40;10)}]}",
		"instance":   "{type: c}",
	}
	matrixFields = []string{
		"opacity: 0.5", "shadow: true", "glow: true", "fade: [1, 0]", "crop: 5", "crop: {shape: outline, fade: 5}",
		"sector: {from: 0, to: 90}", "warp: {points: [[0, 0], [50, 30], [100, 0]], route: arc}", "skew: [20, 0]",
		"pull: [{at: c, by: [5, 5]}]", "project: sphere", "rotate: 30", "scale: 1.5", "corners: 5",
		"smooth: true", "openEdges: [n]", "blur: 3", "crop: {inset: 5, blur: 4}", "flash: true",
	}
)

func matrixDoc(e string) string {
	return "components:\n  c:\n    elements: [{type: box, size: [30, 20], fill: gold}]\nelements:\n  - " + e + "\n"
}

var _ = Describe("consistency of the fields of elements", func() {
	for kind, e := range matrixKinds {
		kind, e := kind, e
		It(fmt.Sprintf("applies or rejects every field for a %s", kind), func() {
			base, err := renderYAML([]byte(matrixDoc(e)))
			Expect(err).NotTo(HaveOccurred())
			for _, f := range matrixFields {
				el := strings.TrimSuffix(e, "}") + ", " + f + "}"
				svg, err := renderYAML([]byte(matrixDoc(el)))
				if err != nil {
					continue
				}
				Expect(string(svg)).NotTo(Equal(string(base)), "%s: %s has no effect and is not reported", kind, f)
			}
		})
	}
})
