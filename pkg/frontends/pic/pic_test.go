package pic_test

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/frontends/pic"
	"github.com/mandelsoft/picture/pkg/renderer"
)

// translate returns the YAML representation of a description.
func translate(src string) []byte {
	return MustWithOffset(1, R(pic.YAML([]byte(src))))
}

func picError(src string) string {
	doc, err := pic.Parse([]byte(src))
	if err == nil {
		_, err = renderer.Render(doc)
	}
	ExpectWithOffset(1, err).To(HaveOccurred())
	return err.Error()
}

var _ = Describe("PIC format", func() {
	Context("elements", func() {
		It("translates type, name, text, size and attributes", func() {
			Expect(translate(`a: box "Start" 100x50 fill: gold corners: 10 shadow`)).To(YAMLEqual(`
elements:
  - {name: a, type: box, text: Start, size: [100, 50], fill: gold, corners: 10, shadow: true}
`))
		})
		It("translates with .anchor at point", func() {
			Expect(translate(`b: circle radius: 5 with .w at a.e + (60,0)`)).To(YAMLEqual(`
elements:
  - {name: b, type: circle, radius: 5, anchor: w, at: a.e + (60;0)}
`))
		})
		It("joins several texts to lines", func() {
			Expect(translate(`box "one" "two"`)).To(YAMLEqual(`
elements:
  - {type: box, text: "one\ntwo"}
`))
		})
		It("merges a quoted text with a text mapping", func() {
			Expect(translate(`box "Done" text: {bold}`)).To(YAMLEqual(`
elements:
  - {type: box, text: {value: Done, bold: true}}
`))
		})
		It("translates lines with arrows and lists", func() {
			Expect(translate(`line from a.e via a.e + (0, 20), b.w - (0, 20) to b.w <->`)).To(YAMLEqual(`
elements:
  - {type: line, from: a.e, via: [a.e + (0; 20), b.w - (0; 20)], to: b.w, arrow: both}
`))
		})
		It("accepts flow collections and continued lines", func() {
			Expect(translate("box fill: {color: red, opacity: 50%} \\\n  stroke: [1, blue]")).To(YAMLEqual(`
elements:
  - {type: box, fill: {color: red, opacity: 50%}, stroke: [1, blue]}
`))
		})
		It("separates statements by ; and reads comments", func() {
			Expect(translate(`box fill: "#ff0000"; circle # a comment`)).To(YAMLEqual(`
elements:
  - {type: box, fill: "#ff0000"}
  - {type: circle}
`))
		})
		It("translates values: literals, expressions, texts and words of fields", func() {
			Expect(translate("let w = 10\nbox width: 2 * w height: 5mm fill: lighten(gold, 20%) text: {value: str(w), font: \"sans-serif\"} down pack")).To(YAMLEqual(`
vars: {w: 10}
elements:
  - {type: box, width: "${2 * w}", height: 5mm, fill: "${lighten(gold, 20%)}", text: {value: "${str(w)}", font: sans-serif}, flow: down, cell: pack}
`))
		})
		It("reports texts that are not quoted", func() {
			Expect(picError("box stroke: 1 dashed gray")).To(ContainSubstring("texts are quoted"))
		})
		It("translates groups", func() {
			Expect(translate(`g: [ x: circle; y: box with .n at x.s ] at (0, -100)`)).To(YAMLEqual(`
elements:
  - name: g
    elements:
      - {name: x, type: circle}
      - {name: y, type: box, anchor: n, at: x.s}
    at: (0; -100)
`))
		})
	})

	Context("document", func() {
		It("translates settings, variables, functions and styles", func() {
			Expect(translate(`
background: white
gap: 10
let c = steelblue
func f(x) = x * 2
style node: fill: gold stroke: "1 black"
`)).To(YAMLEqual(`
background: white
gap: 10
vars: {c: steelblue}
functions: {"f(x)": "x * 2"}
styles:
  node: {fill: gold, stroke: 1 black}
`))
		})
		It("translates components with parameters", func() {
			Expect(translate(`
component card(title: string, color = steelblue, n) {
  gap: 5
  frame: rect text: title fill: color
}
card title: "X" n: 3 at (0, 0)
`)).To(YAMLEqual(`
components:
  card:
    params:
      title: {type: string}
      color: steelblue
      n: ~
    gap: 5
    elements:
      - {name: frame, type: rect, text: "${title}", fill: "${color}"}
elements:
  - {type: card, params: {title: X, n: 3}, at: (0; 0)}
`))
		})
		It("translates repetitions", func() {
			Expect(translate(`
repeat i, k from 0 to 4 step 2 if 1 < 2 {
  box text: str(i) at (${k * 30}, 0)
}
repeat 3 { circle }
repeat v in ["a", "b"] { box text: v }
`)).To(YAMLEqual(`
elements:
  - repeat: {var: i, index: k, from: 0, to: 4, step: 2}
    if: ${1 < 2}
    elements:
      - {type: box, text: "${str(i)}", at: "(${k * 30}; 0)"}
  - repeat: {count: 3}
    elements: [{type: circle}]
  - repeat: {var: v, values: [a, b]}
    elements: [{type: box, text: "${v}"}]
`))
		})
	})

	Context("errors", func() {
		It("reports unknown attributes with position", func() {
			Expect(picError("box\nbox foo: 3")).To(ContainSubstring(`line 2:5: unknown attribute "foo"`))
		})
		It("reports unknown component parameters", func() {
			Expect(picError("component c(a) { box }\nc b: 1")).To(ContainSubstring(`no element field and no parameter of component "c"`))
		})
		It("reports unterminated strings", func() {
			Expect(picError(`box "abc`)).To(ContainSubstring("line 1:5: unterminated string"))
		})
		It("reports errors of the picture with the source position", func() {
			Expect(picError("\n  box fill: nocolor")).To(ContainSubstring("line 2:"))
		})
	})

})

var _ = Describe("vectors", func() {
	It("rewrites commas of vectors, not of function calls, strings and templates", func() {
		Expect(translate(`box at (x(mid(a.c, b.c)), y(b.n) + 10) text: "(1, 2)" fill: f(1, 2)`)).To(YAMLEqual(`
elements:
  - {type: box, at: "(x(mid(a.c, b.c)); y(b.n) + 10)", text: "(1, 2)", fill: "${f(1, 2)}"}
`))
	})
	It("rewrites vectors in points of flow values", func() {
		Expect(translate(`box use {type: "circle", at: a.e + (10, -5)}`)).To(YAMLEqual(`
elements:
  - {type: box, use: {type: circle, at: a.e + (10; -5)}}
`))
	})
})

var _ = Describe("arrangements", func() {
	It("translates align with elements", func() {
		Expect(translate("align [\n  square size: 20 with s\n  circle radius: 5\n] gap: {x: 10} pack")).To(YAMLEqual(`
elements:
  - type: align
    elements:
      - {type: square, size: 20, anchor: s}
      - {type: circle, radius: 5}
    gap: {x: 10}
    cell: pack
`))
	})
	It("translates tables with texts, empty cells and repetitions", func() {
		Expect(translate(`t: table [
  [ square size: 20; "label"; ~ ]
  [ repeat v in [1, 2] { circle radius: v } ]
  repeat k in 2 { [ "row ${k}" ] }
] cellAnchor: w gap: 5`)).To(YAMLEqual(`
elements:
  - name: t
    type: table
    rows:
      - [{type: square, size: 20}, label, ~]
      - - repeat: {var: v, values: [1, 2]}
          elements:
            - {type: circle, radius: "${v}"}
      - repeat: {var: k, values: 2}
        rows:
          - ["row ${k}"]
    cellAnchor: w
    gap: 5
`))
	})
	It("reports invalid rows and cells", func() {
		Expect(picError("table [ box ]")).To(ContainSubstring("table row ([ cells ]) or repeat expected"))
		Expect(picError("table [ [ let x = 1 ] ]")).To(ContainSubstring("table cell expected"))
	})
})

var _ = Describe("syntax details", func() {
	It("gives component parameters precedence over element fields", func() {
		Expect(translate("component c(size = 10) { box size: [size, size] }\nc size: 30 fill: red")).To(YAMLEqual(`
components:
  c:
    params: {size: 10}
    elements:
      - {type: box, size: ["${size}", "${size}"]}
elements:
  - {type: c, params: {size: 30}, fill: red}
`))
	})
	It("accepts anchors after with without dot", func() {
		Expect(translate(`box with sw at (0, 0)`)).To(YAMLEqual(`
elements:
  - {type: box, anchor: sw, at: (0; 0)}
`))
	})
	It("accepts single quoted strings and escapes in double quoted ones", func() {
		Expect(translate(`box 'a\n' "b\tc\"d"`)).To(YAMLEqual(`
elements:
  - {type: box, text: "a\\n\nb\tc\"d"}
`))
	})
	It("reports a repeat without count, range or values", func() {
		Expect(picError("repeat x { circle }")).To(ContainSubstring("x is no declared variable"))
	})

	It("reads the nodes, edges and groups of a graph from its block", func() {
		Expect(translate(`g: graph [
  a: box "a"
  b: circle
  repeat i count 2 { box "n${i}" }
  edges [
    from a.* to b.* ->
    line from b.* to a.* stroke: red
  ]
  groups [ members: ["a", "b"] caption: "P" ]
] edgeLength: 80
`)).To(YAMLEqual(`
elements:
  - name: g
    type: graph
    edges:
      - {from: a.*, to: b.*, arrow: end}
      - {type: line, from: b.*, to: a.*, stroke: red}
    groups:
      - {members: [a, b], caption: P}
    nodes:
      - {name: a, type: box, text: a}
      - {name: b, type: circle}
      - repeat: {var: i, count: 2}
        elements:
          - {type: box, text: "n${i}"}
    edgeLength: 80
`))
	})

	It("reads lists of elements given as blocks", func() {
		Expect(translate(`tree [
  "r" children [
    "a" children [ "a1"; "a2" ]
    "b"
  ] fill: gold
]
line from (0,0) to (100,0) lanes [ stroke: red; stroke: blue ]
`)).To(YAMLEqual(`
elements:
  - type: tree
    elements:
      - text: r
        children:
          - {text: a, children: [{text: a1}, {text: a2}]}
          - {text: b}
        fill: gold
  - {type: line, from: (0;0), to: (100;0), lanes: [{stroke: red}, {stroke: blue}]}
`))
	})

	It("reports declarations in lists of elements", func() {
		Expect(picError("tree [ \"r\" children [ let x = 1 ] ]")).To(ContainSubstring("let is not possible in a list of elements"))
		Expect(picError("tree [ \"r\" children [ style s: box ] ]")).To(ContainSubstring("styles cannot be declared in a list of elements"))
	})
})
