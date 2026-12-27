package spec

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ParsePoint", func() {
	DescribeTable("parses point expressions",
		func(src string, terms []Term) {
			p := Must(ParsePoint(src))
			Expect(p.Terms).To(Equal(terms))
		},
		Entry(nil, "10;20", []Term{{Sign: 1, Kind: TermVec, X: 10, Y: 20}}),
		Entry(nil, "-10;-20", []Term{{Sign: 1, Kind: TermVec, X: -10, Y: -20}}),
		Entry(nil, "(1.5;2)", []Term{{Sign: 1, Kind: TermVec, X: 1.5, Y: 2}}),
		Entry(nil, "a", []Term{{Sign: 1, Kind: TermRef, Ref: "a"}}),
		Entry(nil, "a.NE", []Term{{Sign: 1, Kind: TermRef, Ref: "a", Path: []string{"NE"}}}),
		Entry(nil, "a.@-30", []Term{{Sign: 1, Kind: TermRef, Ref: "a", Anchor: "@-30"}}),
		Entry(nil, "a.*", []Term{{Sign: 1, Kind: TermRef, Ref: "a", Anchor: "*"}}),
		Entry(nil, "a.e + (20;0) - 5@90", []Term{
			{Sign: 1, Kind: TermRef, Ref: "a", Path: []string{"e"}},
			{Sign: 1, Kind: TermVec, X: 20},
			{Sign: -1, Kind: TermPolar, Length: 5, Angle: 90},
		}),
		Entry(nil, "a.s - 10;5", []Term{
			{Sign: 1, Kind: TermRef, Ref: "a", Path: []string{"s"}},
			{Sign: -1, Kind: TermVec, X: 10, Y: 5},
		}),
		Entry(nil, "box_1.v2+b.c", []Term{
			{Sign: 1, Kind: TermRef, Ref: "box_1", Path: []string{"v2"}},
			{Sign: 1, Kind: TermRef, Ref: "b", Path: []string{"c"}},
		}),
	)

	DescribeTable("reports errors",
		func(src string) {
			ExpectError(ParsePoint(src)).To(HaveOccurred())
		},
		Entry(nil, ""),
		Entry(nil, "10"),
		Entry(nil, "a."),
		Entry(nil, "a b"),
		Entry(nil, "(1,2"),
		Entry(nil, "(1,2)"),
		Entry(nil, "(1 2)"),
		Entry(nil, "10,20"),
		Entry(nil, "a + "),
		Entry(nil, "a.@x"),
	)
})

var _ = Describe("Parse", func() {
	It("parses shorthands and merges styles", func() {
		doc := Must(Parse([]byte(`
styles:
  base:
    stroke: {width: 3}
    fill: {gradient: [red, "blue 80%"]}
elements:
  - style: base
    stroke: "dashed red"
    fill: none
    shadow: true
    corners: 5
    arrow: both
    text: hello
`)))
		e, _ := Must2(doc.Expand(doc.Elements[0], nil))

		Expect(e.Stroke.Color).To(Equal("red"))
		Expect(e.Stroke.Dash.Name).To(Equal("dashed"))
		Expect(*e.Stroke.Width).To(Equal(Absolute(3)))
		Expect(e.Fill.None).To(HaveValue(BeTrue()))

		// a paint replaces the paint of the style
		Expect(e.Fill.Gradient).To(BeNil())
		g := doc.Styles["base"].Fill.Gradient
		Expect(g.Stops).To(HaveLen(2))
		Expect(g.Stops[1].Color).To(Equal("blue"))
		Expect(g.Stops[1].Offset).To(HaveValue(Equal(0.8)))

		Expect(e.Shadow.IsEnabled()).To(BeTrue())
		Expect(e.Corners).To(HaveLen(1))
		Expect(e.Corners[0].Size.Before.Value).To(Equal(5.0))
		Expect(e.Corners[0].Size.After.Value).To(Equal(5.0))
		Expect(e.Arrow.Start.Type).To(Equal("arrow"))
		Expect(e.Arrow.End.Type).To(Equal("arrow"))
		Expect(e.Text.Value).To(Equal("hello"))

		// the style must not be modified by merging
		Expect(doc.Styles["base"].Stroke.Color).To(BeEmpty())
	})

	DescribeTable("rejects unknown fields",
		func(src string) {
			ExpectError(Parse([]byte(src))).To(HaveOccurred())
		},
		Entry(nil, "elements: [{typo: 1}]"),
		Entry(nil, "elements: [{stroke: {colour: red}}]"),
		Entry(nil, "elements: [{fill: {gradient: {stop: []}}}]"),
	)

	It("detects style cycles", func() {
		doc := Must(Parse([]byte(`
styles:
  a: {style: b}
  b: {style: a}
elements:
  - style: a
`)))
		ExpectError(doc.Expand(doc.Elements[0], nil)).To(MatchError(ContainSubstring("cycle")))
	})
})

var _ = Describe("vector separator", func() {
	DescribeTable("hints at ';'",
		func(src string) {
			ExpectError(ParsePoint(src)).To(MatchError(ContainSubstring("separated by ';'")))
		},
		Entry(nil, "(1,2)"),
		Entry(nil, "(1 2)"),
		Entry(nil, "10,20"),
		Entry(nil, "a.e + (x(b.c) y(b.c))"),
	)
})

var _ = Describe("paint merging", func() {
	It("replaces a gradient by a color and keeps other fields", func() {
		doc := Must(Parse([]byte(`
styles:
  base:
    stroke: {width: 3, color: blue}
    fill: {gradient: [red, blue], opacity: 0.5}
elements:
  - {style: base, fill: black, stroke: {gradient: [red, green]}}
`)))
		e, _ := Must2(doc.Expand(doc.Elements[0], nil))
		Expect(e.Fill.Color).To(Equal("black"))
		Expect(e.Fill.Gradient).To(BeNil())
		Expect(e.Fill.Opacity).To(HaveValue(Equal(0.5)))
		Expect(e.Stroke.Color).To(BeEmpty())
		Expect(e.Stroke.Gradient).NotTo(BeNil())
		Expect(*e.Stroke.Width).To(Equal(Absolute(3)))
	})
})
