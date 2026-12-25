package pic_test

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/frontends/pic"
)

// toPIC translates YAML into PIC and checks that the result is translated
// back into the same YAML.
func toPIC(src string) string {
	out := string(MustWithOffset(1, R(pic.FromYAMLText([]byte(src)))))
	ExpectWithOffset(1, MustWithOffset(1, R(pic.YAML([]byte(out))))).To(YAMLEqual(src), out)
	return out
}

var _ = Describe("PIC writer", func() {
	It("writes elements with types, texts, sizes and anchors", func() {
		Expect(toPIC(`
elements:
  - {name: a, type: box, text: Start, size: [100, 50], fill: gold, shadow: true}
  - {name: b, type: diamond, text: "Check?", anchor: w, at: a.e + (60;0)}
  - {type: arrow, from: a.*, to: b.*}
`)).To(Equal(`a: box "Start" 100x50 fill gold shadow
b: diamond "Check?" with w at a.e + (60,0)
arrow from a.* to b.*
`))
	})

	It("writes expressions without templates where possible", func() {
		Expect(toPIC(`
vars: {c: steelblue, n: 3}
elements:
  - {type: circle, fill: "${lighten(c, 20%)}", radius: "${n * 2}", at: "(${n};0)"}
`)).To(Equal(`let c = steelblue
let n = 3

circle fill lighten(c, 20%) radius n * 2 at (n,0)
`))
	})

	It("quotes values read otherwise", func() {
		Expect(toPIC(`
vars: {fill: 1}
elements:
  - {type: rect, caption: "fill the box", text: {value: "a\nb", bold: true}, opacity: "0.5"}
`)).To(Equal(`let fill = 1

rect caption "fill the box" text {value: "a\nb", bold: true} opacity "0.5"
`))
	})

	It("orders the fields of elements without type", func() {
		Expect(toPIC(`
styles:
  node: {type: box, size: [80, 30]}
  shape: {size: [90, 40], fill: gold}
elements:
  - {style: node, text: A}
  - {style: node, size: [10, 10]}
  - {text: {bold: true}, style: node}
`)).To(Equal(`style node: box 80x30
style shape: size [90, 40] fill gold

"A" style node
style node size [10, 10]
style node text {bold: true}
`))
	})

	It("writes components, groups, repetitions and tables", func() {
		Expect(toPIC(`
components:
  card:
    params:
      title: {type: string}
      icon: {type: element, default: {type: circle, radius: 8}}
      at: {type: point, default: (0;0)}
    elements:
      - {name: frame, type: rect, text: "${title}"}
elements:
  - {name: c, type: card, params: {title: Hello, at: (1;2)}}
  - name: g
    vars: {k: 2}
    elements:
      - repeat: {var: i, count: "${k}"}
        elements:
          - {type: circle, at: "(${i * 20};0)"}
  - type: table
    rows:
      - [~, "x", {type: square}]
      - repeat: {var: r, values: [1, 2]}
        rows:
          - ["${r}"]
`)).To(Equal(`component card(title: string, icon: element = {type: circle, radius: 8}, at: point = (0;0)) {
  frame: rect "${title}"
}

c: card title Hello at (1,2)
g: [
  let k = 2
  repeat i count k {
    circle at (${i * 20},0)
  }
]
table [
  [~; "x"; square]
  repeat r in [1, 2] {
    ["${r}"]
  }
]
`))
	})

	It("keeps comments", func() {
		Expect(toPIC(`# a picture
background: white
elements:
  # the box
  - {type: box}  # inline
`)).To(Equal(`# a picture
background white

# the box
box  # inline
`))
	})

	DescribeTable("reports descriptions that cannot be expressed",
		func(src, msg string) {
			ExpectError(pic.FromYAMLText([]byte(src))).To(MatchError(ContainSubstring(msg)))
		},
		Entry("element expressions", "elements: [\"${items}\"]", "given by an expression"),
		Entry("unknown fields", "elements: [{type: box, nope: 1}]", `unknown field "nope"`),
		Entry("fields named like parameters", "components: {c: {params: {fill: ~}, elements: []}}\nelements: [{type: c, fill: red, params: {fill: blue}}]", "name of a parameter"),
	)
})
