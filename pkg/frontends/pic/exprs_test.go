package pic_test

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("expressions", func() {
	It("evaluates values that are expressions", func() {
		Expect(translate(`
let c = steelblue
box fill: c stroke: "1 ${c}" size: 2 * 30 corners: 5
box fill: lighten(gold, 20%) text: {font: "sans-serif"} stroke: "1 c"
`)).To(YAMLEqual(`
vars: {c: steelblue}
elements:
  - {type: box, fill: "${c}", stroke: "1 ${c}", size: "${2 * 30}", corners: 5}
  - {type: box, fill: "${lighten(gold, 20%)}", text: {font: sans-serif}, stroke: 1 c}
`))
	})

	It("evaluates variables", func() {
		Expect(translate(`
let num = 2 * 3
let t = "hello world"
let s = steelblue
let u = mix(s, white)
`)).To(YAMLEqual(`
vars: {num: "${2 * 3}", t: hello world, s: steelblue, u: "${mix(s, white)}"}
`))
	})

	It("inserts names into point expressions", func() {
		Expect(translate(`
let e = 10
repeat k in [1, 2] { box at a.e + (k * 30, -e) }
`)).To(YAMLEqual(`
vars: {e: 10}
elements:
  - repeat: {var: k, values: [1, 2]}
    elements:
      - {type: box, at: "a.e + (${k} * 30; -${e})"}
`))
	})

	It("evaluates repetitions, conditions and flow values", func() {
		Expect(translate(`
let sizes = [20, 40]
let show = true
repeat s in sizes if show {
  square size: s fill: {color: lighten(red, s * 1%), opacity: 50%}
  text "${s}" with .n
}
`)).To(YAMLEqual(`
vars: {sizes: [20, 40], show: true}
elements:
  - repeat: {var: s, values: "${sizes}"}
    if: "${show}"
    elements:
      - {type: square, size: "${s}", fill: {color: "${lighten(red, s * 1%)}", opacity: 50%}}
      - {type: text, text: "${s}", anchor: n}
`))
	})

	It("knows the parameters of components", func() {
		Expect(translate(`
component card(title: string, icon: element = "circle", target: point = a.c, items: elements = []) {
  let h = 34 + len(items) * 20
  frame: rect size: [130, h] text: title
  icon: use icon at target + (h, 0)
  anchors: {in: frame.w}
}
card title: "X" target: b.n + (1, 2)
`)).To(YAMLEqual(`
components:
  card:
    params:
      title: {type: string}
      icon: {type: element, default: circle}
      target: {type: point, default: a.c}
      items: {type: elements, default: []}
    anchors: {in: frame.w}
    vars: {h: "${34 + len(items) * 20}"}
    elements:
      - {name: frame, type: rect, size: [130, "${h}"], text: "${title}"}
      - {name: icon, use: "${icon}", at: "${target} + (${h}; 0)"}
elements:
  - {type: card, params: {title: X, target: b.n + (1; 2)}}
`))
	})

	It("keeps names after dots and in strings", func() {
		Expect(translate(`
let e = 1
let w = 2
box at a.e text: "w" fill: {color: "w"}
`)).To(YAMLEqual(`
vars: {e: 1, w: 2}
elements:
  - {type: box, at: a.e, text: w, fill: {color: w}}
`))
	})

	It("uses variables before their declaration", func() {
		Expect(translate("box fill: c\nlet c = red")).To(YAMLEqual(`
vars: {c: red}
elements:
  - {type: box, fill: "${c}"}
`))
	})
})
