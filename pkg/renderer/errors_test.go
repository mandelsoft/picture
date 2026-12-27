package renderer

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const errCard = `components:
  card:
    params: {title: {type: string}}
    elements:
      - {name: head, type: box, text: "${title}"}
      - name: body
        elements:
`

var _ = Describe("Error messages", func() {
	DescribeTable("report the position and the context",
		func(src, want string) {
			err := renderError(src)
			Expect(strings.TrimPrefix(err.Error(), "Error: ")).To(Equal(want))
		},
		Entry("nested component", errCard+`          - {name: x, type: box, at: head.sx}
elements:
  - name: g
    elements:
      - {name: c1, type: card, params: {title: A}}
`, `line 8:38: element "g.c1.body.x": at: element "g.c1.head": unknown anchor "sx"
    in group "g.c1.body" (line 6:9)
    in component "card" (line 2:3)
    instantiated by element "g.c1" (line 12:9)
    in group "g" (line 10:5)`),
		Entry("template in component", errCard+`          - {name: x, type: box, width: "${title * 2}"}
elements:
  - {name: c1, type: card, params: {title: A}}
`, `line 8:41: width: "${title * 2}": *: the text "A" is no number (val(t) reads a text as value)
    in component "card" (line 2:3)
    instantiated by element "c1" (line 10:5)`),
		Entry("parameter", errCard+`          - {type: box}
elements:
  - repeat: 2
    elements:
      - {name: "c${i}", type: card, params: {title: [1]}}
`, `line 12:53: element "c0": component "card": parameter title: text expected
    in repeat i=0 (line 10:5)`),
		Entry("unknown field", `elements:
  - {name: a, type: box, txt: x}
`, `line 2:26: unknown field "txt" in element (did you mean "text"?)`),
		Entry("render error in repeat", `elements:
  - repeat: {var: c, values: [red, nocolor]}
    elements:
      - {name: "b_${c}", type: box, fill: "${c}"}
`, `line 4:43: element "b_nocolor": fill: unknown color "nocolor"
    in repeat c="nocolor" (line 2:5)`),
		Entry("dependency chain", `elements:
  - {name: a, type: box}
  - repeat: {var: i, from: 1, to: 2}
    elements:
      - {name: "d${i}", type: box, at: "c.e + (${i * 10};0)"}
  - {name: f, type: box}
  - {name: c, type: circle, at: "a.e + polar(width(x), 0)"}
`, `line 7:33: element "c": at: unknown element "x"
    needed by element "d1" for at (line 5:40)
    in repeat i=1 (line 3:5)`),
		Entry("flow", `elements:
  - {name: a, type: box, at: b.e}
  - {name: f, type: box}
  - {name: b, type: box, at: zz.w}
`, `line 4:30: element "b": at: unknown element "zz"
    needed by element "a" for at (line 2:30)`),
		Entry("cycle", `elements:
  - {name: a, type: box, at: b.e}
  - {name: b, type: box, at: a.e}
`, `line 2:30: element "a": cyclic position dependency
    needed by element "b" for at (line 3:30)
    needed by element "a" for at (line 2:30)`),
		Entry("syntax", "elements:\n  - {name: a\n  - b\n", `line 2: yaml: did not find expected ',' or '}'`),
	)

	DescribeTable("reject components named like built-in types",
		func(name string) {
			err := renderError("components:\n  " + name + ":\n    elements: [{type: circle}]\nelements: [{type: " + name + "}]\n")
			Expect(err).To(MatchError(And(ContainSubstring("line 2:3"), ContainSubstring("built-in element type"))))
		},
		Entry(nil, "star"),
		Entry(nil, "Box"),
	)

	DescribeTable("name the field path of invalid values",
		func(src, want string) {
			Expect(renderError(src)).To(MatchError(ContainSubstring(want)))
		},
		Entry(nil, "elements:\n  - {type: box, layer: back}\n", `line 2:24: layer: invalid value "back" (a number expected)`),
		Entry(nil, "elements:\n  - {type: box, size: abc}\n", `line 2:23: size: invalid length "abc"`),
		Entry(nil, "elements:\n  - {type: box, stroke: {width: x}}\n", `line 2:33: stroke: width: invalid length "x"`),
		Entry(nil, "elements:\n  - {type: box, shadow: maybe}\n", `shadow: invalid value "maybe" (true or false expected)`),
		Entry(nil, "elements:\n  - {type: box, rotate: [1]}\n", `line 2:25: rotate: an angle (a number of degrees`),
		Entry(nil, "elements:\n  - {type: box, gap: [1, a]}\n", `line 2:26: gap: invalid length "a"`),
		Entry(nil, "elements:\n  - {type: box, text: {border: {width: z}}}\n", `text: border: width: invalid length "z"`),
	)
})
