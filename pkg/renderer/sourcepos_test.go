package renderer_test

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("source positions", func() {
	src := `components:
  tile:
    params: {label: ""}
    elements:
      - {name: r, type: rect, text: "${label}"}
elements:
  - {name: a, type: tile, params: {label: A}}
  - {type: circle, at: a.e + (40;0)}
`
	It("are only added on request", func() {
		svg := string(Must(renderer.Render(Must(spec.Parse([]byte(src))))))
		Expect(svg).NotTo(ContainSubstring("data-src"))
	})

	It("give the positions of the elements, the parts of components and the components of instances", func() {
		svg := string(Must(renderer.Render(Must(spec.Parse([]byte(src))), renderer.Options{SourcePositions: true})))
		Expect(svg).To(ContainSubstring(`data-stack="[{&#34;src&#34;:&#34;7:5&#34;,&#34;id&#34;:&#34;a&#34;,&#34;type&#34;:&#34;tile&#34;,&#34;component&#34;:&#34;tile&#34;}]"`))
		Expect(svg).To(ContainSubstring(`id="a.r" data-src="5:9"`))
		Expect(svg).To(ContainSubstring(`data-src="8:5"`))
		Expect(svg).NotTo(ContainSubstring("data-src-in"))
	})
})
