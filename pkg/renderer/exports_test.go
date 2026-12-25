package renderer

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/geom"
)

var _ = Describe("component exports, measuring and recursion", func() {
	It("measures element specifications and exports values", func() {
		l := layoutOf(`
styles:
  big: {type: box, size: [90, 70]}
components:
  frame:
    params: {content: {type: element}}
    exports:
      w: "${width(content) + 20}"
      dims: "${[width(content), height(content)]}"
    elements:
      - {name: r, type: box, size: ["${width(content) + 20}", "${height(content) + 20}"]}
      - {use: "${content}", at: r.c}
elements:
  - {name: f, type: frame, params: {content: {style: big}}}
  - {name: p, type: point, at: "(f.w; f.dims.1)"}
`)
		Expect(pointOf(l, "p")).To(BeNear(geom.Vec{X: 110, Y: 70}))
		Expect(width(l, "f.r")).To(BeNumerically("~", 110, 1e-9))
	})
	It("reads the exports of element specifications", func() {
		l := layoutOf(`
components:
  inner:
    exports: {v: 7}
    elements: [{type: box}]
  outer:
    params: {e: {type: element}}
    elements: [{name: b, type: box, width: "${exports(e).v * 10}"}]
elements:
  - {name: o, type: outer, params: {e: {type: inner}}}
`)
		Expect(width(l, "o.b")).To(BeNumerically("~", 70, 1e-9))
	})
	It("allows recursion over the arguments", func() {
		l := layoutOf(`
components:
  nest:
    params: {n: {type: number}}
    exports: {depth: "${n}"}
    elements:
      - {name: c, type: circle, radius: "${5 + 4 * n}"}
      - {if: "${n > 0}", name: m, type: nest, params: {n: "${n - 1}"}, at: (0;0)}
elements:
  - {name: x, type: nest, params: {n: 3}}
  - {name: p, type: point, at: "(x.m.m.depth; x.depth)"}
`)
		Expect(pointOf(l, "p")).To(BeNear(geom.Vec{X: 1, Y: 3}))
	})
	It("reports endless recursion and invalid exports", func() {
		Expect(renderError(`
components:
  loop:
    elements: [{type: loop}]
elements:
  - {type: loop}
`)).To(MatchError(ContainSubstring("nested too deeply")))
		Expect(renderError(`
components:
  c:
    exports: {x: abc}
    elements: [{type: box}]
elements:
  - {type: c}
`)).To(MatchError(ContainSubstring("a number or a list of numbers expected")))
		Expect(renderError(`
components:
  c:
    exports: {l: [1, 2]}
    elements: [{type: box}]
elements:
  - {name: i, type: c}
  - {type: point, at: "(i.l.5; 0)"}
`)).To(MatchError(ContainSubstring("invalid index")))
	})
	It("aligns crosswise subtrees of trees at their roots", func() {
		l := layoutOf(`
elements:
  - name: t
    type: tree
    elements:
      - name: r
        type: box
        size: [40, 20]
        children:
          - {name: a, type: box, size: [40, 20]}
          - {name: s, type: tree, flow: right, elements: [{name: sr, type: box, size: [40, 20], children: [{type: box, size: [40, 20]}, {type: box, size: [40, 20]}, {type: box, size: [40, 20]}]}]}
`)
		Expect(pointOf(l, "t.s.sr.c").Y).To(BeNumerically("~", pointOf(l, "t.a.c").Y, 1e-9))
	})
})

// width returns the width of an element given by its path.
func width(l *layout, path string) float64 {
	p := MustWithOffset(1, R(l.root.eval(mustPoint("("+"width("+path+"); 0)"), nil)))
	return p.X
}
