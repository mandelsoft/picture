package composer_test

import (
	yamlfe "github.com/mandelsoft/picture/pkg/frontends/yaml"
	"os"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/mandelsoft/picture/pkg/frontends/composer"
)

var _ = Describe("compose", func() {
	Context("expressions", func() {
		It("renders operators with precedence", func() {
			i := Var("i")
			Expect(i.Add(1).Mul(2).String()).To(Equal("(i + 1) * 2"))
			Expect(i.Sub(Var("j").Sub(1)).String()).To(Equal("i - (j - 1)"))
			Expect(i.Mul(2).Add(1).String()).To(Equal("i * 2 + 1"))
			Expect(i.Lt(3).And(Var("show")).String()).To(Equal("i < 3 && show"))
			Expect(Call("lighten", Var("main"), Pct(20)).String()).To(Equal("lighten(main, 20%)"))
			Expect(Var("items").Index(i).Field("name").String()).To(Equal("items[i].name"))
			Expect(Str("it's").Add(i).String()).To(Equal(`'it\'s' + i`))
			Expect(MustEval("a + b").Mul(2).String()).To(Equal("(a + b) * 2"))
			Expect(i.Neg().Not().String()).To(Equal("!-i"))
		})

		It("checks evaluated sources", func() {
			ExpectError(Eval("1 +")).To(HaveOccurred())
			ExpectError(EvalPoint("a.e +")).To(HaveOccurred())
		})
	})

	Context("points", func() {
		It("renders points", func() {
			Expect(XY(1, -2).String()).To(Equal("(1;-2)"))
			Expect(Ref("a", "e").Offset(60, 0).String()).To(Equal("a.e + (60;0)"))
			Expect(Ref("b", "s").Sub(XY(0, 10).Add(Polar(5, 90))).String()).To(Equal("b.s - (0;10) - 5@90"))
			Expect(XY(Var("k").Mul(50), 0).String()).To(Equal("(${k * 50};0)"))
			Expect(XY(X(Ref("ui", "c")), Y(Ref("db", "s")).Sub(30)).String()).To(Equal("(x(ui.c);y(db.s) - 30)"))
			Expect(Mid(Ref("a"), Ref("b")).Add(Polar(Var("r"), 45)).String()).To(Equal("mid(a, b) + polar(${r}, 45)"))
			Expect(Ref("a").Clip().String()).To(Equal("a.*"))
			Expect(Origin.Sub(MustPoint("a.c + (1;2)")).String()).To(Equal("(0;0) - (a.c + (1;2))"))
		})

		It("rejects point functions in values", func() {
			d := New()
			d.Circle().Radius(Dist(Ref("a"), Ref("b")))
			ExpectError(d.YAML()).To(MatchError(ContainSubstring("only possible in points")))
		})
	})

	It("composes elements, points and lines", func() {
		d := New().Background("white").Margin(20)
		a := d.Box("a").Size(100, 50).Text("Start").Fill("gold").Shadow()
		b := d.Diamond("b").With("w").At(a.Anchor("e").Offset(60, 0)).Text("Check?")
		d.Connect(a.Clip(), b.Clip()).Text("go")
		d.Circle().Radius(3).At(b.Anchor("s").Sub(XY(0, 10).Add(Polar(5, 90))))

		Expect(d.YAML()).To(YAMLEqual(`
background: white
margin: 20
elements:
  - {name: a, type: box, size: [100, 50], text: Start, fill: gold, shadow: true}
  - {name: b, type: diamond, anchor: w, at: a.e + (60;0), text: "Check?"}
  - {type: arrow, from: a.*, to: b.*, text: go}
  - {type: circle, radius: 3, at: b.s - (0;10) - 5@90}
`))
		Expect(Must(d.Render())).To(ContainSubstring("<svg"))
	})

	It("writes lengths", func() {
		d := New()
		d.Box("a").Text(Text("x").Gap(Percent(50))).Set("pull", []any{map[string]any{"at": "ne", "by": []any{1, 1}, "radius": Absolute(20)}})
		Expect(d.YAML()).To(YAMLEqual(`
elements:
  - {name: a, type: box, text: {value: x, gap: 50%}, pull: [{at: ne, by: [1, 1], radius: 20}]}
`))
		Expect(Must(d.Render())).To(ContainSubstring("<svg"))
	})

	It("composes groups, styles, variables and repetitions", func() {
		d := New().Var("n", 3).Func("w", []string{"i"}, Num(20).Add(Var("i").Mul(10)))
		d.Style("node").Fill("lightsteelblue").Stroke("1 steelblue")
		g := d.Group("g")
		g.Flow("down").FlowGap(5)
		g.Repeat(Times(3).As("k")).Box("b${k}").Style("node").Size(Call("w", Var("k")), 20)
		d.Repeat(Each([]string{"red", "blue"}).As("c", "i").If(Var("i").Lt(Var("n")))).
			Circle("").Radius(5).Fill(Var("c"))

		Expect(d.YAML()).To(YAMLEqual(`
vars: {n: 3}
functions: {"w(i)": "20 + i * 10"}
styles:
  node: {fill: lightsteelblue, stroke: 1 steelblue}
elements:
  - name: g
    type: group
    flow: down
    flowGap: 5
    elements:
      - repeat: {var: k, count: 3}
        elements:
          - {name: "b${k}", type: box, style: node, size: ["${w(k)}", 20]}
  - repeat: {var: c, values: [red, blue], index: i}
    if: ${i < n}
    elements:
      - {type: circle, radius: 5, fill: "${c}"}
`))
		l := Must(d.Render())
		Expect(l).To(ContainSubstring(`fill="#ff0000"`))
		Expect(l).To(ContainSubstring(`fill="#0000ff"`))
	})

	It("composes components and instances", func() {
		d := New()
		c := d.Component("card").Param("title", "string", nil).Param("color", "color", "steelblue")
		color := Var("color")
		c.Rect("frame").Size(120, 40).Fill(Call("lighten", color, Pct(80))).Stroke(color)
		c.TextBox().Text(Var("title")).At(Ref("frame"))
		d.Instance("card", "c1").Param("title", "One")
		d.Instance("card", "c2").Param("title", "Two").Param("color", "tomato").
			With("w").At(Ref("c1", "e").Offset(20, 0))

		Expect(d.YAML()).To(YAMLEqual(`
components:
  card:
    params:
      title: {type: string}
      color: {type: color, default: steelblue}
    elements:
      - {name: frame, type: rect, size: [120, 40], fill: "${lighten(color, 80%)}", stroke: "${color}"}
      - {type: text, text: "${title}", at: frame}
elements:
  - {name: c1, type: card, params: {title: One}}
  - {name: c2, type: card, anchor: w, at: c1.e + (20;0), params: {title: Two, color: tomato}}
`))
		svg := string(Must(d.Render()))
		Expect(svg).To(ContainSubstring(">One<"))
		Expect(svg).To(ContainSubstring(">Two<"))
	})

	It("composes align and table", func() {
		d := New()
		a := d.Align("a").Gap(Gap().X(10)).Cell("pack").CellAnchor("s")
		a.Square().Side(20)
		a.Circle().Radius(15)
		t := d.Table("t").Gap(5).With("n").At(a.Anchor("s").Offset(0, -20))
		r := t.Row()
		r.Square().Side(10)
		r.Cell("text").Empty()
		r.Repeat(Times(2)).Circle().Radius(Var("i").Add(2))
		t.Repeat(Each([]int{1, 2}).As("k")).Row().Cell("row ${k}")

		Expect(d.YAML()).To(YAMLEqual(`
elements:
  - name: a
    type: align
    gap: {x: 10}
    cell: pack
    cellAnchor: s
    elements:
      - {type: square, size: 20}
      - {type: circle, radius: 15}
  - name: t
    type: table
    gap: 5
    anchor: n
    at: a.s + (0;-20)
    rows:
      - - {type: square, size: 10}
        - text
        - ~
        - repeat: {count: 2}
          elements:
            - {type: circle, radius: "${i + 2}"}
      - repeat: {var: k, values: [1, 2]}
        rows:
          - ["row ${k}"]
`))
		svg := string(Must(d.Render()))
		Expect(svg).To(ContainSubstring(">row 2<"))
	})

	It("renders like the YAML description", func() {
		// examples/table.yaml
		d := New().Background("white").
			Var("shapes", []string{"square", "circle", "triangle", "hexagon", "star"}).
			Var("sizes", []int{30, 60, 45, 70, 40}).
			Defaults(map[string]any{"fill": "lightsteelblue", "stroke": "1 steelblue"})
		label := TypeOf[*TextBox](d, "label")
		label.Spec().With("w").Text(Text(nil).Bold())
		t := d.Table().Gap(Gap().X(20).Y(10))
		r := t.Row().Empty()
		r.Repeat(Each(Var("shapes")).As("s", "k")).
			Typed("${s}").Set("size", Var("sizes").Index(Var("k")))
		r = t.Row()
		label.In(r).Text("shape")
		r.Repeat(Each(Var("shapes")).As("s")).Cell("${s}")
		r = t.Repeat(Each([]int{1, 2}).As("f")).Row()
		label.In(r).Text("radius × ${f}")
		r.Repeat(Each(Var("sizes")).As("v")).Circle().
			Radius(Var("v").Div(10).Mul(Var("f"))).Fill("gold").Stroke("1 darkgoldenrod")

		exp := Must(yamlfe.Render(Must(os.ReadFile("../../../examples/table.yaml"))))
		Expect(string(Must(d.Render()))).To(Equal(string(exp)))
	})

	It("adds elements created separately", func() {
		d := New()
		a := NewBox("a").Size(40, 20)
		marker := NewCircle().Radius(2).Fill("crimson")
		g := NewGroup("g")
		g.Append(NewPoint("p").At(XY(0, 0)))
		d.Append(a, g)
		d.Line().From(a.Anchor("e")).To(XY(100, 0)).
			Arrow(Arrows().End(ElementHead(marker))).
			Stroke(Stroke().Width(2).Dash("dashed")).
			Text(Text("x").Bold().Gap(4))

		Expect(d.YAML()).To(YAMLEqual(`
elements:
  - {name: a, type: box, size: [40, 20]}
  - name: g
    type: group
    elements:
      - {name: p, type: point, at: (0;0)}
  - type: line
    from: a.e
    to: (100;0)
    arrow: {end: {element: {type: circle, radius: 2, fill: crimson}}}
    stroke: {width: 2, dash: dashed}
    text: {value: x, bold: true, gap: 4}
`))
		Expect(Must(d.Render())).To(ContainSubstring("<svg"))
	})

	It("reports errors of the description", func() {
		d := New()
		d.Box("a")
		d.Box("b").At(Ref("a", "nope"))
		ExpectError(d.Render()).To(MatchError(ContainSubstring(`unknown anchor "nope"`)))
	})
})

var _ = Describe("README examples", func() {
	It("composes the structured values", func() {
		d := New()
		d.Rect().
			Fill(Fill().Gradient(Gradient("lightsteelblue", "white").Angle(90))).
			Stroke(Stroke().Width(2).Dash("dashed").Color("steelblue")).
			Corners(Corners(6).Round()).
			Shadow(Shadow().Offset(3, 3).Blur(2)).
			Text(Text("Title").Bold().Size(14))
		d.Line().From(XY(0, 0)).To(XY(100, 0)).
			Arrow(Arrows().Start(Head("circle").Fill("none")).End("stealth"))
		d.Align().Gap(Gap().X(10)).Cell(Cell().X("pack")).Circle().Radius(5)
		r := d.Repeat(Each([]string{"red", "green", "blue"}).As("c", "i"))
		r.Circle().Radius(10).Fill(Var("c")).At(XY(Var("i").Mul(30), 0))
		d.Func("shade", []string{"i"}, Call("mix", Var("main"), Str("white"), Var("i").Mul(Pct(20))))
		d.Var("main", "steelblue")
		label := TypeOf[*TextBox](d, "label")
		label.Spec().With("w").Text(Text(nil).Bold())
		label.In(d, "l").Text("a label").At(d.Pt("(0;${2 * 10})"))
		d.Append(label.Element().Text("another"))
		Expect(label.Name()).To(Equal("label"))
		c := d.Component("node")
		c.Param("label", "string", nil).Param("color", "color", "gold")
		c.Rect("box").Size(80, 30).Fill(Var("color")).Text(Var("label"))
		d.Instance("node", "n1").Param("label", "first")
		t := d.Table().Gap(Gap().X(20).Y(10))
		d.Var("shapes", []string{"square", "circle"})
		row := t.Row()
		row.Empty()
		row.Repeat(Each(Var("shapes")).As("s")).Typed("${s}").Set("size", 30)
		row = t.Row().Cell("shape")
		row.Repeat(Each(Var("shapes")).As("s")).Cell("${s}")
		Expect(Must(d.Render())).To(ContainSubstring("<svg"))
	})
})

var _ = Describe("types", func() {
	It("creates elements of a defined type", func() {
		d := New()
		label := TypeOf[*TextBox](d, "label")
		label.Spec().With("w").Text(Text(nil).Bold())
		var t *TextBox = label.In(d, "l").Text("a").Fill("gold")
		Expect(t.Name()).To(Equal("l"))
		d.Append(label.Element().Text("b"))
		warn := label.Sub("warn")
		warn.Spec().Fill("tomato")
		d.AddTypes(warn)
		warn.In(d).Text("c")
		Expect(d.YAML()).To(YAMLEqual(`
types:
  label: {type: text, anchor: w, text: {bold: true}}
  warn: {type: label, fill: tomato}
elements:
  - {name: l, type: label, text: a, fill: gold}
  - {type: label, text: b}
  - {type: warn, text: c}
`))
		Expect(Must(d.Render())).To(ContainSubstring("<svg"))
	})

	It("bases types on components", func() {
		d := New()
		c := d.Component("card")
		c.Rect().Size(20, 10)
		big := TypeOf[*Generic](d, "big", "card")
		big.Spec().Set("scale", 2)
		big.In(d)
		Expect(d.YAML()).To(YAMLEqual(`
components:
  card: {elements: [{type: rect, size: [20, 10]}]}
types:
  big: {type: card, scale: 2}
elements:
  - {type: big}
`))
		Expect(Must(d.Render())).To(ContainSubstring("<svg"))
	})
})

var _ = Describe("element type registry", func() {
	It("creates elements of the Go type of the element type", func() {
		Expect(Create("text", "t")).To(BeAssignableToTypeOf(&TextBox{}))
		Expect(Create("rhombus")).To(BeAssignableToTypeOf(&Diamond{}))
		Expect(Create("card")).To(BeAssignableToTypeOf(&Generic{}))
		Expect(ElementTypes.Keys()).To(ContainElements("rect", "box", "text", "table"))

		d := New()
		d.Create("oval", "o").(*Ellipse).Size(20, 10)
		Expect(d.YAML()).To(YAMLEqual(`elements: [{name: o, type: oval, size: [20, 10]}]`))
	})

	It("finds constructors by Go type and name", func() {
		Expect(Must(Constructor[*Rect]("box"))().Name()).To(Equal(""))
		ExpectError(Constructor[*Rect]("text")).To(MatchError(ContainSubstring("not *composer.Rect")))
		ExpectError(Constructor[*Rect]("nope")).To(MatchError(ContainSubstring(`unknown element type "nope"`)))

		d := New()
		node := TypeOf[*Rect](d, "node", "box")
		node.Spec().Fill("gold")
		node.In(d, "a").Size(10, 10)
		g := d.Group("g")
		node.In(g, "m").Text("m")
		Expect(d.YAML()).To(YAMLEqual(`
types:
  node: {type: box, fill: gold}
elements:
  - {name: a, type: node, size: [10, 10]}
  - name: g
    type: group
    elements:
      - {name: m, type: node, text: m}
`))
	})

	It("can be extended", func() {
		RegisterElementType("pill", func(name ...string) *Rect {
			return NewRect(name...).Corners(Corners("50%").Round())
		})
		e := Create("pill", "p").(*Rect)
		Expect(e.Name()).To(Equal("p"))
	})
})

var _ = Describe("sub styles and types", func() {
	It("adds styles and types based on others to elements and components", func() {
		d := New()
		look := d.Style("look").Fill("lightsteelblue")
		d.AddStyles(look.Sub("important").Stroke("2 red"))
		node := TypeOf[*Rect](d, "node", "box")
		node.Spec().Style("look")
		node.In(d).Text("outer")
		inner := node.Sub("inner")
		inner.Spec().Fill("palegreen")
		g := d.Group("g").AddTypes(inner).AddStyles(NewStyle("box").Corners(5)).
			Restyle("node", NewStyle("").Stroke("2 blue"))
		node.In(g).Text("inner")
		inner.In(g)
		label := NewTypeOf[*TextBox]("label", "text")
		label.Spec().Text(Text(nil).Bold())
		c := d.Component("card").AddTypes(label, label.Sub("small")).
			Restyle("label", NewStyle("").Fill("gold"))
		label.In(c, "t").Text("title")
		d.Instance("card").Restyle(".t", NewStyle("").Style("important"))
		d.Restyle("look", NewStyle("").Corners(3))

		Expect(d.YAML()).To(YAMLEqual(`
styles:
  look: {fill: lightsteelblue}
  important: {style: look, stroke: 2 red}
types:
  node: {type: box, style: look}
restyle:
  look: {corners: 3}
components:
  card:
    types:
      label: {type: text, text: {bold: true}}
      small: {type: label}
    restyle:
      label: {fill: gold}
    elements:
      - {name: t, type: label, text: title}
elements:
  - {type: node, text: outer}
  - name: g
    type: group
    types:
      inner: {type: node, fill: palegreen}
    styles:
      box: {corners: 5}
    restyle:
      node: {stroke: 2 blue}
    elements:
      - {type: node, text: inner}
      - {type: inner}
  - {type: card, restyle: {.t: {style: important}}}
`))
		Expect(Must(d.Render())).To(ContainSubstring("<svg"))
	})
})
