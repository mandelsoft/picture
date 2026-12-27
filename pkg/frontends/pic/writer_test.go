package pic_test

import (
	"strings"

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
`)).To(Equal(`a: box "Start" 100x50 fill: gold shadow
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

circle fill: lighten(c, 20%) radius: n * 2 at (n,0)
`))
	})

	It("quotes values read otherwise", func() {
		Expect(toPIC(`
vars: {fill: 1}
elements:
  - {type: rect, caption: "fill the box", text: {value: "a\nb", bold: true}}
`)).To(Equal(`let fill = 1

rect caption: "fill the box" text: {value: "a\nb", bold}
`))
	})

	It("writes texts marked by a backslash as strings and literals as values", func() {
		Expect(toPIC(`
components:
  c:
    params: {v: 0}
    elements:
      - {type: text, text: "${v}"}
elements:
  - {type: c, params: {v: \5mm}}
  - {type: c, params: {v: 5mm}}
  - {type: c, params: {v: {a: \1, b: 2cm}}}
`)).To(ContainSubstring(`c v: "5mm"
c v: 5mm
c v: {a: "1", b: 2cm}
`))
		out := string(MustWithOffset(0, R(pic.FromYAMLText([]byte("elements:\n  - {type: box, opacity: \"0.5\"}\n")))))
		Expect(out).To(Equal("box opacity: 0.5\n"))
	})

	It("marks strings read as values in YAML", func() {
		out := string(MustWithOffset(0, R(pic.YAML([]byte(`component c(v = 0) { text "${v}" }
c v: "5mm"
c v: {a: "1", b: "x", d: 1}
box "\\x"
box "Start"
`)))))
		Expect(out).To(ContainSubstring(`v: \5mm`))
		Expect(out).To(ContainSubstring(`v: {a: \1, b: x, d: 1}`))
		Expect(out).To(ContainSubstring(`text: \\x`))
		Expect(out).To(ContainSubstring(`text: Start`))
	})

	It("does not continue long comment lines", func() {
		long := "# " + strings.Repeat("word ", 30)
		Expect(toPIC(long + "\nelements: [{type: box}]\n")).To(HavePrefix(strings.TrimSpace(long) + "\n"))
	})

	It("keeps templates in angle anchors", func() {
		Expect(toPIC(`
vars:
  a: 30
elements:
  - {name: e, type: ellipse}
  - {type: point, at: "e.@${a}"}
`)).To(ContainSubstring("at e.@${a}"))
	})

	It("orders the fields of elements without type", func() {
		Expect(toPIC(`
styles:
  node: {size: [80, 30]}
  shape: {size: [90, 40], fill: gold}
elements:
  - {style: node, text: A}
  - {style: node, size: [10, 10]}
  - {text: {bold: true}, style: node}
  - {gap: 10, style: node}
`)).To(Equal(`style node: size: (80, 30)
style shape: size: (90, 40) fill: gold

"A" style node
style node size: (10, 10)
text: {bold} style node
style node gap: 10
`))
	})

	It("writes restyles", func() {
		out := toPIC(`
styles:
  look: {fill: gold}
restyle:
  look: {stroke: "2 red"}
  .c.a: {fill: white}
components:
  card:
    restyle: {look: {fill: green}}
    elements: [{name: a, type: box, style: look}]
elements:
  - {name: c, type: card, restyle: {look: {corners: 4}, .a: {fill: navy}}}
`)
		Expect(out).To(ContainSubstring("restyle: {"))
		Expect(out).To(ContainSubstring(`c: card restyle: {look: {corners: 4}, ".a": {fill: navy}}`))
	})

	It("writes types", func() {
		Expect(toPIC(`
styles:
  look: {fill: gold}
types:
  node: {type: box, size: [80, 30], style: look}
  warn: {type: node, fill: tomato}
components:
  card:
    types: {part: {type: circle, radius: 5}}
    elements: [{type: part}]
elements:
  - {name: a, type: node, text: A}
  - {type: warn, text: B}
  - name: g
    types: {node: {type: node, fill: white}}
    elements: [{type: node}]
`)).To(ContainSubstring("type node: box 80x30 style look\ntype warn: node fill: tomato\n"))
		Expect(picError("tree [ \"r\" children [ type t: box ] ]")).To(ContainSubstring("types cannot be declared in a list of elements"))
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
          - {type: circle, at: "(${i} * 20;0)"}
  - type: table
    rows:
      - [~, "x", {type: square}]
      - repeat: {var: r, values: [1, 2]}
        rows:
          - ["${r}"]
`)).To(Equal(`component card(title: string, icon: element = {type: circle, radius: 8}, at: point = (0,0)) {
  frame: rect text: title
}

c: card title: "Hello" at: (1,2)
g: [
  let k = 2
  repeat i count k {
    circle at (i * 20,0)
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

	It("writes points without the templates of declared names", func() {
		out := string(Must(pic.FromYAMLText([]byte(`
vars: {k: 2, w: 10}
elements:
  - {type: box, at: "(${k * 20};${-w})"}
  - {type: box, at: "${p}"}
  - {type: box, at: "(${x(k)};0)"}
  - {type: box, at: "a.e + (${k + w};0)", via: ["(${k};0)", "b${k}.n"]}
`))))
		Expect(out).To(ContainSubstring("box at (k * 20,-w)\n"))
		Expect(out).To(ContainSubstring("box at ${p}\n"))
		Expect(out).To(ContainSubstring("box at (${x(k)},0)\n"))
		Expect(out).To(ContainSubstring("box at a.e + (k + w,0) via (k,0), b${k}.n\n"))
	})

	It("writes the nodes, edges and groups of graphs and the children of trees as blocks", func() {
		src := `
elements:
  - name: g
    type: graph
    nodes:
      - {name: a, type: box, text: a}
      - {name: b, type: circle}
    edges:
      - {from: a.*, to: b.*, arrow: end}
    groups:
      - {members: [a, b], caption: P}
    edgeLength: 80
  - type: tree
    elements:
      - {text: r, children: [{text: c}], fill: gold}
`
		out := string(Must(pic.FromYAMLText([]byte(src))))
		Expect(out).To(Equal(`g: graph [
  a: box "a"
  b: circle
  edges [
    from a.* to b.* ->
  ]
  groups [
    members: ["a", "b"] caption: "P"
  ]
] edgeLength: 80
tree [
  "r" fill: gold children [
    "c"
  ]
]
`))
		Expect(translate(out)).To(YAMLEqual(src))
	})

	It("writes lists with expressions as flow collections", func() {
		out := string(Must(pic.FromYAMLText([]byte(`
elements:
  - {type: tree, elements: [{text: r, children: "${kids}"}]}
`))))
		Expect(out).To(ContainSubstring(`"r" children: kids`))
	})

	It("keeps comments", func() {
		Expect(toPIC(`# a picture
background: white
elements:
  # the box
  - {type: box}  # inline
`)).To(Equal(`# a picture
background: white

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
