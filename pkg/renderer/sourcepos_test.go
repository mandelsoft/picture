package renderer_test

import (
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/frontends/pic"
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

	It("give the positions of the elements of styles and types, in the stack of the element using them", func() {
		doc := Must(spec.Parse([]byte(`styles:
  shapes:
    elements: [{type: box}]
types:
  pair:
    type: align
    elements: [{type: circle}]
elements:
  - {type: align, style: shapes}
  - {type: pair, at: (0;80)}
`)))
		svg := string(Must(renderer.Render(doc, renderer.Options{SourcePositions: true})))
		Expect(svg).To(ContainSubstring(`data-src="3:16" data-type="box" data-stack="[{&#34;src&#34;:&#34;9:5&#34;,&#34;type&#34;:&#34;align&#34;}]"`))
		Expect(svg).To(ContainSubstring(`data-src="7:16" data-type="circle" data-stack="[{&#34;src&#34;:&#34;10:5&#34;,&#34;type&#34;:&#34;align&#34;}]"`))
	})

	It("list the components, also those of named includes, for the completion", func() {
		svg := string(Must(renderer.Render(Must(spec.Parse([]byte(`
include: [{name: flags, ref: std/flags}]
components:
  tile: {description: a tile, elements: [{type: box}]}
elements:
  - {type: tile}
`))), renderer.Options{SourcePositions: true})))
		Expect(svg).To(ContainSubstring(`<metadata id="picture-components">`))
		Expect(svg).To(ContainSubstring(`{&#34;name&#34;:&#34;flags:germany&#34;,&#34;in&#34;:&#34;std/flags&#34;,&#34;description&#34;:&#34;the flag of Germany&#34;}`))
		Expect(svg).To(ContainSubstring(`{&#34;name&#34;:&#34;tile&#34;,&#34;description&#34;:&#34;a tile&#34;}`))
		Expect(string(Must(renderer.Render(Must(spec.Parse([]byte("elements: [{type: box}]"))))))).NotTo(ContainSubstring("metadata"))
	})

	It("give the positions of the nodes, edges and groups of graphs", func() {
		src := `elements:
  - name: g
    type: graph
    groups: [{name: p, members: [a, b]}]
    nodes:
      - {name: a, type: box}
      - {name: b, type: circle}
    edges:
      - {from: a.*, to: b.*}
`
		svg := string(Must(renderer.Render(Must(spec.Parse([]byte(src))), renderer.Options{SourcePositions: true})))
		Expect(svg).To(ContainSubstring(`id="g.a" data-src="6:9"`))
		Expect(svg).To(ContainSubstring(`id="g.b" data-src="7:9"`))
		Expect(svg).To(ContainSubstring(`id="g.p" data-src="4:14"`))
		Expect(svg).To(ContainSubstring(`data-src="9:9" data-type="line"`))
	})

	It("give the positions of the nodes and edges of graphs in PIC", func() {
		src := "g: graph nodes: [{name: \"a\", type: box},\n  {name: \"b\", type: circle}] \\\n  edges: [{from: a.*, to: b.*}]\n"
		svg := string(Must(renderer.Render(Must(pic.Parse([]byte(src))), renderer.Options{SourcePositions: true})))
		Expect(svg).To(ContainSubstring(`id="g.a" data-src="1:18"`))
		Expect(svg).To(ContainSubstring(`id="g.b" data-src="2:3"`))
		Expect(svg).To(ContainSubstring(`data-src="3:11" data-type="line"`))
	})

	It("give the positions of the nodes and edges of graph blocks in PIC", func() {
		src := "g: graph [\n  a: box\n  b: circle\n  edges [\n    from a.* to b.*\n  ]\n]\n"
		svg := string(Must(renderer.Render(Must(pic.Parse([]byte(src))), renderer.Options{SourcePositions: true})))
		Expect(svg).To(ContainSubstring(`id="g.a" data-src="2:3"`))
		Expect(svg).To(ContainSubstring(`id="g.b" data-src="3:3"`))
		Expect(svg).To(ContainSubstring(`data-src="5:5" data-type="line"`))
	})

	It("repeat the nodes of graphs and the children of trees", func() {
		src := `elements:
  - type: graph
    nodes:
      - repeat: {var: i, count: 2}
        elements:
          - {name: "n${i}", type: box}
    edges:
      - {from: n0.*, to: n1.*}
  - type: tree
    elements:
      - text: r
        children:
          - repeat: {var: k, count: 3}
            elements:
              - {type: circle, text: "${str(k)}"}
`
		svg := string(Must(renderer.Render(Must(spec.Parse([]byte(src))), renderer.Options{SourcePositions: true})))
		Expect(strings.Count(svg, `data-src="6:13" data-type="box"`)).To(Equal(2))
		Expect(strings.Count(svg, `data-src="15:17" data-type="circle"`)).To(Equal(3))
	})

	It("give the positions of the nodes of trees", func() {
		src := `elements:
  - type: tree
    elements:
      - name: r
        type: box
        children:
          - {name: c, type: circle}
`
		svg := string(Must(renderer.Render(Must(spec.Parse([]byte(src))), renderer.Options{SourcePositions: true})))
		Expect(svg).To(ContainSubstring(`data-src="4:9" data-type="box"`))
		Expect(svg).To(ContainSubstring(`data-src="7:13" data-type="circle"`))
	})
})
