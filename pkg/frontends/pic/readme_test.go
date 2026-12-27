package pic_test

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/frontends/pic"
	"github.com/mandelsoft/picture/pkg/renderer"
)

func renders(src string) {
	doc := MustWithOffset(1, R(pic.Parse([]byte(src))))
	_ = MustWithOffset(1, R(renderer.Render(doc)))
}

var _ = Describe("README examples", func() {
	It("translates the introduction example", func() {
		Expect(translate(`
background: white
style node: fill: {gradient: [lightsteelblue, white]} shadow

a: rect "Start" 100x50 style node corners: {size: 10, round}
b: diamond "Check?" with .w at a.e + (60,0) fill: {color: gold, opacity: 0.6}
arrow from a.* to b.*
`)).To(YAMLEqual(`
background: white
styles:
  node: {fill: {gradient: [lightsteelblue, white]}, shadow: true}
elements:
  - {name: a, type: rect, text: Start, size: [100, 50], style: node, corners: {size: 10, style: round}}
  - {name: b, type: diamond, text: "Check?", anchor: w, at: a.e + (60;0), fill: {color: gold, opacity: 0.6}}
  - {type: arrow, from: a.*, to: b.*}
`))
	})
	It("renders the snippets", func() {
		renders(`
a: box
b: box with .w at a.e + (60,0)
d: box at (0, -100)
line from b.s to d.n <->
line "go" from a.e to b.w ->
g: [ x: circle radius: 5; y: box 20x20 with .n at x.s ] with .nw at a.sw - (0, 40)
let main = steelblue
func shade(i) = mix(main, white, i * 20%)
style node: fill: gold stroke: "1 black" shadow
let show = true
let items = [{type: "circle", radius: 3}]
repeat 3 { circle }
repeat i from 0 to 4 step 2 { box text: str(i) }
repeat item, k in items { use item at (0, -k * 20) }
repeat v in ["a", "b"] if show { box "value ${v}" }
c1: card title: "Services" icon: {type: star, radius: 8} at (0, 0)
component card(title: string, icon: element = {type: circle}, items: elements = [], color = steelblue) {
  let h = 34 + len(items) * 20
  frame: rect size: (130, h) fill: lighten(color, 85%) stroke: color
  head:  rect 130x24 text: title with .n at frame.n fill: color
  icon:  use icon with .w at head.w + (6, 0)
}
`)
	})

	It("renders the graph and tree snippet", func() {
		renders(`
g: graph [
  a: box "a" 60x26
  b: circle "b"
  repeat i count 3 { circle "n${i}" }
  edges [
    from a.* to b.*
    from b.* to a.* <-> stroke: {color: crimson} minLength: 90
  ]
  groups [ members: ["a", "b"] caption: "team" ]
] edgeLength: 80 edgeDefaults: {type: arrow}

tree [
  "Root" children [
    "A" children [ "A1"; "A2" ]
    "B"
  ]
] edges: {manhattan}
`)
	})
})

var _ = Describe("README expressions", func() {
	It("translates the example", func() {
		Expect(translate(`
let c = steelblue
box fill: c size: 2 * 30 stroke: "1 ${c}"
box fill: lighten(gold, 20%) text: {font: "sans-serif"}
repeat s, k in [20, 40] { square size: s at (k * 50, 0) text: "size ${s}" }
`)).To(YAMLEqual(`
vars: {c: steelblue}
elements:
  - {type: box, fill: "${c}", size: "${2 * 30}", stroke: "1 ${c}"}
  - {type: box, fill: "${lighten(gold, 20%)}", text: {font: sans-serif}}
  - repeat: {var: s, index: k, values: [20, 40]}
    elements:
      - {type: square, size: "${s}", at: "(${k} * 50; 0)", text: "size ${s}"}
`))
		renders(`
let c = steelblue
box fill: c size: 2 * 30 stroke: "1 ${c}"
box fill: lighten(gold, 20%) text: {font: "sans-serif"}
repeat s, k in [20, 40] { square size: s at (k * 50, 0) text: "size ${s}" }
`)
	})
})
