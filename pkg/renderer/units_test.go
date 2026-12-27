package renderer

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("typed values", func() {
	It("takes units and expressions of lengths and angles", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [1in, 2cm + 10], stroke: none, at: 0;0}
  - {name: b, type: box, size: [100, 50], rotate: 0.25turn, at: 300;0}
  - {name: c, type: box, size: [100, 50], rotate: 25%, at: 500;0}
  - {name: d, type: box, size: [100, 50], rotate: "pi/2 * 1rad", at: 700;0}
  - {name: e, type: group, size: [200, 100], at: 0;300, elements: [{name: x, type: box, width: "min(30%, 1in)", height: "max(30%, 1in)"}]}
`)
		a := l.root.byName["a"]
		Expect(a.w).To(BeNumerically("~", 96, 1e-9))
		Expect(a.h).To(BeNumerically("~", 2*96/2.54+10, 1e-9))
		Expect(l.root.byName["b"].rot).To(BeNumerically("~", 90, 1e-9))
		Expect(l.root.byName["c"].rot).To(BeNumerically("~", 90, 1e-9))
		Expect(l.root.byName["d"].rot).To(BeNumerically("~", 90, 1e-9))
		x := l.root.byName["e"].inner.byName["x"]
		Expect(x.w).To(BeNumerically("~", 60, 1e-9))
		Expect(x.h).To(BeNumerically("~", 96, 1e-9))
	})

	It("keeps the kinds of parameters to the place of use", func() {
		l := layoutOf(`
components:
  c:
    params: {gap: 10, w: 1cm}
    elements:
      - {name: r, type: box, size: ["${w * 2}", 20]}
      - {name: s, type: box, size: [20, 20], stroke: {width: "${val(w) + val(gap)}"}, at: 100;0}
elements:
  - {name: k, type: c, params: {gap: "50%", w: "1in"}}
`)
		k := l.root.byName["k"]
		Expect(k.inner.byName["r"].w).To(BeNumerically("~", 192, 1e-9))
		// 1in + 50% of the inherited stroke width 1
		st := Must(strokeOf(k.inner.byName["s"].el.Stroke, true))
		Expect(st.width).To(BeNumerically("~", 96.5, 1e-9))
	})

	It("writes the values back", func() {
		d := Must(spec.Parse([]byte("elements:\n  - {type: box, width: 2cm + 10%, rotate: 0.5rad, text: {value: x, gap: 2mm}}\n")))
		e := d.Elements[0]
		Expect(e.Width.String()).To(Equal("2cm + 10%"))
		Expect(e.Rotate.String()).To(Equal("0.5rad"))
		Expect(e.Text.Gap.String()).To(Equal("2mm"))
		Expect(e.Text.Gap.Apply(0)).To(BeNumerically("~", 2*96/25.4, 1e-9))
	})

	DescribeTable("rejects values of the wrong kind",
		func(src, msg string) {
			_, err := spec.Parse([]byte(src))
			Expect(err).To(MatchError(ContainSubstring(msg)))
		},
		Entry(nil, "elements:\n  - {type: box, rotate: 2cm}\n", `rotate: invalid angle "2cm": a length is not allowed here (an angle expected)`),
		Entry(nil, "elements:\n  - {type: box, width: 30deg}\n", `width: invalid length "30deg": an angle is not allowed here (a length expected)`),
		Entry(nil, "elements:\n  - {type: box, width: 2cm * 3cm}\n", `a length cannot be multiplied by a length`),
		Entry(nil, "elements:\n  - {type: box, width: \"min(2deg, 30%)\"}\n", `a ratio of a length cannot be combined with an angle`),
		Entry(nil, "elements:\n  - {type: box, opacity: 2cm}\n", `opacity: invalid value "2cm" (a number expected)`),
	)

	It("takes units in coordinates and skews", func() {
		l := layoutOf(`
elements:
  - {name: a, type: box, size: [20, 20], at: 1in;2cm}
  - {name: b, type: box, size: [20, 20], at: [1in, 1cm]}
  - {name: c, type: box, size: [20, 20], at: "1in@0.25turn"}
  - {name: d, type: box, size: [20, 20], at: "a.e + (1cm; 0)"}
  - {name: e, type: point, at: a.@90deg}
  - {name: p, type: polygon, points: [[0, 0], [1in, 0], [0, 1in]], at: 0;-300}
  - {name: s, type: box, size: [100, 50], skew: [0.1turn, 0], at: 300;-300}
`)
		cm := 96 / 2.54
		Expect(l.root.byName["a"].center.X).To(BeNumerically("~", 96, 1e-6))
		Expect(l.root.byName["a"].center.Y).To(BeNumerically("~", -2*cm, 1e-6))
		Expect(l.root.byName["b"].center.Y).To(BeNumerically("~", -cm, 1e-6))
		Expect(l.root.byName["c"].center.X).To(BeNumerically("~", 0, 1e-6))
		Expect(l.root.byName["c"].center.Y).To(BeNumerically("~", -96, 1e-6))
		Expect(l.root.byName["d"].center.X).To(BeNumerically("~", 96+10+cm, 1e-6))
		Expect(l.root.byName["e"].center.Y).To(BeNumerically("~", -2*cm-10, 1e-6))
		Expect(l.root.byName["p"].w).To(BeNumerically("~", 96, 1e-6))
		Expect(l.root.byName["s"].el.Skew.X).To(BeNumerically("~", 36, 1e-9))
	})

	DescribeTable("rejects units of the wrong kind in coordinates",
		func(src, msg string) {
			_, err := spec.Parse([]byte(src))
			Expect(err).To(MatchError(ContainSubstring(msg)))
		},
		Entry(nil, "elements:\n  - {type: box, at: 1deg;0}\n", "a length expected at position 2, found 1deg"),
		Entry(nil, "elements:\n  - {type: box, at: \"10@2cm\"}\n", "an angle expected at position 5, found 2cm"),
		Entry(nil, "elements:\n  - {type: polygon, points: [[0, 0], [1cm, 2deg], [0, 1]]}\n", "invalid coordinate \"2deg\": an angle is not allowed here"),
		Entry(nil, "elements:\n  - {type: box, skew: [2cm, 0]}\n", "invalid angle \"2cm\""),
	)

	It("reads literals of parameters and keeps text values", func() {
		l := layoutOf(`
components:
  c:
    params: {v: 1}
    elements:
      - {name: t, type: text, text: "${v}: ${type(v)}"}
elements:
  - {name: a, type: c, params: {v: 5mm}}
  - {name: b, type: c, params: {v: "${5mm * 2}"}, at: 0;-50}
  - {name: d, type: c, params: {v: \5mm}, at: 0;-100}
  - {name: e, type: c, params: {v: "${'5mm'}"}, at: 0;-150}
  - {name: f, type: text, text: \5mm, at: 0;-200}
`)
		text := func(n string) string { return l.root.byName[n].inner.byName["t"].el.Text.Value }
		Expect(text("a")).To(Equal("5mm: length"))
		Expect(text("b")).To(Equal("10mm: length"))
		Expect(text("d")).To(Equal("5mm: string"))
		Expect(text("e")).To(Equal("5mm: string"))
		Expect(l.root.byName["f"].el.Text.Value).To(Equal("5mm"))
	})

	It("expects texts where texts are expected", func() {
		ok := func(src string) {
			_, err := spec.Parse([]byte(src))
			Expect(err).NotTo(HaveOccurred(), src)
		}
		ok(`vars: {n: 3}
elements:
  - {type: text, text: "${str(n)}"}
`)
		ok(`vars: {n: 3}
elements:
  - {type: text, text: "n: ${n}"}
`)
		ok(`elements:
  - {type: text, text: 3}
`)
		ok(`vars: {p: 0.3}
elements:
  - {type: line, from: 0;0, to: 100;0, text: {value: x, position: "${p}"}}
`)
		_, err := spec.Parse([]byte(`vars: {n: 3}
elements:
  - {type: text, text: "${n}"}
`))
		Expect(err).To(MatchError(ContainSubstring("text: a text expected, found the number 3 (str(...) converts it)")))
		_, err = spec.Parse([]byte(`vars: {n: 3}
elements:
  - {type: box, text: {value: "${n > 2}"}}
`))
		Expect(err).To(MatchError(ContainSubstring("value: a text expected, found true")))
	})

	It("never reads text values as values", func() {
		for _, src := range []string{
			"elements:\n  - {type: box, width: \\5mm}\n",
			"elements:\n  - {type: box, width: \"${'5mm'}\"}\n",
			"components:\n  c:\n    params: {w: 1}\n    elements:\n      - {type: box, width: \"${w}\"}\nelements:\n  - {type: c, params: {w: \\5mm}}\n",
		} {
			err := renderError(src)
			Expect(err).To(MatchError(ContainSubstring(`a length expected, found the text "5mm"`)), src)
		}
		_, err := spec.Parse([]byte("elements:\n  - {type: box, rotate: \\5}\n"))
		Expect(err).To(MatchError(ContainSubstring(`an angle expected, found the text "5"`)))
		l := layoutOf("components:\n  c:\n    params: {w: 1}\n    elements:\n      - {name: b, type: box, width: \"${val(w) * 2}\"}\nelements:\n  - {name: k, type: c, params: {w: \\5mm}}\n")
		Expect(l.root.byName["k"].inner.byName["b"].el.Width.Value).To(BeNumerically("~", 10*96/25.4, 1e-9))
	})
})
