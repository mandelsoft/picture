package expr

import (
	"math"

	"go.yaml.in/yaml/v3"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("quantities", func() {
	show := func(src string) string {
		v, err := Constant(src)
		Expect(err).NotTo(HaveOccurred(), src)
		s, err := String(v)
		Expect(err).NotTo(HaveOccurred())
		return s
	}
	fails := func(src string) string {
		_, err := Constant(src)
		Expect(err).To(HaveOccurred(), src)
		return err.Error()
	}

	DescribeTable("computes typed values",
		func(src, exp string) { Expect(show(src)).To(Equal(exp)) },
		Entry(nil, "30% + 5%", "35%"),
		Entry(nil, "5 * 10%", "50%"),
		Entry(nil, "10% * 5", "50%"),
		Entry(nil, "2cm * 10%", "0.2cm"),
		Entry(nil, "10% * 90deg", "9deg"),
		Entry(nil, "10 * 110%", "1100%"),
		Entry(nil, "30% * 200%", "60%"),
		Entry(nil, "10% / 4", "2.5%"),
		Entry(nil, "30% > 0", "true"),
		Entry(nil, "30% + 0", "30%"),
		Entry(nil, "30% * 50%", "15%"),
		Entry(nil, "30% * 2", "60%"),
		Entry(nil, "30% / 50%", "60%"),
		Entry(nil, "2cm * 2", "4cm"),
		Entry(nil, "2cm + 1cm", "3cm"),
		Entry(nil, "1in + 4 == 100px", "true"),
		Entry(nil, "50% * 2cm", "1cm"),
		Entry(nil, "2cm / 50%", "4cm"),
		Entry(nil, "2cm / 1cm", "2"),
		Entry(nil, "-2cm", "-2cm"),
		Entry(nil, "90deg + 10", "100deg"),
		Entry(nil, "90° * 2", "180°"),
		Entry(nil, "0.5turn", "0.5turn"),
		Entry(nil, "1turn / 90deg", "4"),
		Entry(nil, "floor(2.5cm)", "2cm"),
		Entry(nil, "max(1cm, 20)", "1cm"),
		Entry(nil, "min(1cm, 1in)", "1cm"),
		Entry(nil, "atan2(1cm, 1cm)", "45deg"),
		Entry(nil, "2cm > 1cm", "true"),
		Entry(nil, "30% < 50", "30% < 50"),
		Entry(nil, "2cm == 2cm", "true"),
		Entry(nil, "2cm == 2deg", "false"),
		Entry(nil, "str(2cm + 30%)", "2cm + 30%"),
		Entry(nil, "val('2cm') + 1cm", "3cm"),
		Entry(nil, "'w: ' + str(2cm)", "w: 2cm"),
		Entry(nil, "'w' + '-' + str(1)", "w-1"),
		// depends on the base: kept as expression
		Entry(nil, "2cm + 30%", "2cm + 30%"),
		Entry(nil, "(2cm + 30%) * 2", "(2cm + 30%) * 2"),
		Entry(nil, "min(2cm, 30%)", "min(2cm, 30%)"),
		Entry(nil, "2cm > 30% ? 1cm : 2cm", "2cm > 30% ? 1cm : 2cm"),
		Entry(nil, "10 - (30% - 2mm)", "10 - (30% - 2mm)"),
		Entry(nil, "30% + 5", "30% + 5"),
		Entry(nil, "max(10, 10%)", "max(10, 10%)"),
		Entry(nil, "(10% + 2cm) * 2", "(10% + 2cm) * 2"),
		// a factor of ratios and numbers is closed with the base 1
		Entry(nil, "2cm * (10% + 1)", "2.2cm"),
		Entry(nil, "(1 + 10%) * 1cm", "1.1cm"),
		Entry(nil, "1cm / (1 + 25%)", "0.8cm"),
		Entry(nil, "(1 + 10%) * 5", "(1 + 10%) * 5"),
		Entry(nil, "(2cm, 1cm) * (1 + 10%, 2)", "(2.2cm, 2cm)"),
		Entry(nil, "(1 + 10%) * (2cm, 1cm)", "(2.2cm, 1.1cm)"),
		Entry(nil, "(10%, 20%) * 2", "(20%, 40%)"),
		// a relative value with unit closes a factor of ratios and numbers
		Entry(nil, "(2cm + 10%) * (1 + 10%)", "(2cm + 10%) * 1.1"),
		Entry(nil, "(1 + 10%) * (2cm + 10%)", "1.1 * (2cm + 10%)"),
		Entry(nil, "(2cm + 10%) / (1 + 10%)", "(2cm + 10%) / 1.1"),
		// scaled by a number it stays relative
		Entry(nil, "(1 + 10%) / 1.1", "(1 + 10%) / 1.1"),
	)

	DescribeTable("rejects invalid combinations",
		func(src, msg string) { Expect(fails(src)).To(ContainSubstring(msg)) },
		Entry(nil, "2cm * 2cm", "a length cannot be multiplied by a length"),
		Entry(nil, "2cm * 3deg", "a length cannot be multiplied by an angle"),
		Entry(nil, "2cm + 3deg", "a length and an angle cannot be added"),
		Entry(nil, "2 / 1cm", "a number cannot be divided by a length"),
		Entry(nil, "sqrt(2cm)", "a number expected, found a length"),
		Entry(nil, "sin(2cm)", "an angle expected, found a length"),
		Entry(nil, "2cm < 3deg", "cannot be compared"),
		Entry(nil, "2xy", "unknown unit \"xy\""),
		Entry(nil, "upper(2cm + 30%)", "relative to the base"),
		Entry(nil, "(2cm + 10%) * 2cm", "a length cannot be multiplied by a length"),
		Entry(nil, "2cm * (1cm + 10%)", "a length cannot be multiplied by a length"),
		Entry(nil, "(90deg + 10%) * 1deg", "an angle cannot be multiplied by an angle"),
		Entry(nil, "(2cm + 10%) + 3deg", "a length and an angle cannot be added"),
		Entry(nil, "min(2cm + 10%, 3deg)", "cannot be compared"),
		Entry(nil, "10% / 2cm", "a ratio cannot be divided by a length"),
		Entry(nil, "(1 + 10%) / 2cm", "a number cannot be divided by a length"),
		Entry(nil, "'2cm' + 1cm", "+: a text and a length cannot be added"),
		Entry(nil, "'w: ' + 1", "+: a text and a number cannot be added"),
	)

	It("resolves values with the base", func() {
		length := Px(200)
		r := func(src string, base Quantity) float64 {
			v, err := Constant(src)
			Expect(err).NotTo(HaveOccurred())
			f, err := Resolve(v, base)
			Expect(err).NotTo(HaveOccurred(), src)
			return f
		}
		Expect(r("30%", length)).To(BeNumerically("~", 60, 1e-9))
		Expect(r("10", length)).To(BeNumerically("~", 10, 1e-9))
		Expect(r("1in", length)).To(BeNumerically("~", 96, 1e-9))
		Expect(r("1in + 10%", length)).To(BeNumerically("~", 116, 1e-9))
		Expect(r("10 + 10%", length)).To(BeNumerically("~", 30, 1e-9))
		Expect(r("max(10, 10%)", length)).To(BeNumerically("~", 20, 1e-9))
		Expect(r("(10% + 2cm) * 2", length)).To(BeNumerically("~", 40+4*96/2.54, 1e-9))
		Expect(r("50% + 0.1", Quantity{V: 1})).To(BeNumerically("~", 0.6, 1e-9))
		Expect(r("(1 + 10%) * 5", Quantity{V: 1})).To(BeNumerically("~", 5.5, 1e-9))
		Expect(r("(1 + 10%) * 5", length)).To(BeNumerically("~", 105, 1e-9))
		Expect(r("10 * 110%", Quantity{V: 1})).To(BeNumerically("~", 11, 1e-9))
		Expect(r("2cm / (2cm + 10%)", length)).To(BeNumerically("~", (2*96/2.54)/(2*96/2.54+20), 1e-9))
		Expect(r("2 * (1 + 10%)", length)).To(BeNumerically("~", 42, 1e-9))
		Expect(r("min(1in, 30%)", length)).To(BeNumerically("~", 60, 1e-9))
		Expect(r("1in > 30% ? 1 : 2", length)).To(BeNumerically("~", 1, 1e-9))
		Expect(r("25%", Degrees(360))).To(BeNumerically("~", 90, 1e-9))
		Expect(r("0.5rad", Degrees(360))).To(BeNumerically("~", 90/math.Pi, 1e-9))
		Expect(r("30%", Quantity{V: 1})).To(BeNumerically("~", 0.3, 1e-9))

		v, _ := Constant("2cm")
		_, err := Resolve(v, Degrees(360))
		Expect(err).To(MatchError("a length is not allowed here (an angle expected)"))
		v, _ = Constant("min(2cm, 30%)")
		_, err = Resolve(v, Degrees(360))
		Expect(err).To(MatchError(ContainSubstring("a ratio of an angle cannot be combined with a length")))
		Expect(KindOf(v, KindLength)).To(Equal(KindLength))
	})

	It("keeps typed values of parameters", func() {
		env := NewEnv(nil)
		gap, _ := LiteralValue("30%")
		env.Set("gap", gap)
		v, err := env.Eval("gap * 2")
		Expect(err).NotTo(HaveOccurred())
		Expect(v).To(Equal(Ratio(0.6)))
		v, err = env.Eval("gap * 200%")
		Expect(err).NotTo(HaveOccurred())
		Expect(v).To(BeEquivalentTo(Ratio(0.6)))
		v, _ = Constant("50% + 0.1")
		Expect(Number(v)).To(BeNumerically("~", 0.6, 1e-9))
		Expect(ToNode(Quantity{KindLength, 2 * 96 / 2.54, "cm"}).Value).To(Equal("2cm"))
	})

	It("reads literals at places without type", func() {
		var n yaml.Node
		Expect(yaml.Unmarshal([]byte(`[5mm, "5mm", 2cm + 30%, abc, red, 2 - 1]`), &n)).To(Succeed())
		l := FromNode(n.Content[0]).([]Value)
		mm5 := Quantity{KindLength, 5 * 96 / 25.4, "mm"}
		Expect(l[0]).To(Equal(mm5))
		Expect(l[1]).To(Equal(mm5))
		Expect(String(l[2])).To(Equal("2cm + 30%"))
		Expect(l[3:]).To(Equal([]Value{"abc", "red", 1.0}))

		// a text value stays a text when passed on
		t := ToNode("5mm")
		Expect(FromNode(t)).To(Equal("5mm"))
		Expect(FromNode(ToNode("abc"))).To(Equal("abc"))
		Expect(FromNode(ToNode(mm5))).To(Equal(mm5))

		env := NewEnv(nil)
		env.Set("w", "5mm")
		Expect(env.Eval("w * 2")).Error().To(MatchError(ContainSubstring("the text \"5mm\" is no number")))
		Expect(env.Eval("val(w) * 2")).To(Equal(Quantity{KindLength, 10 * 96 / 25.4, "mm"}))
		Expect(env.Eval("w == 5mm")).To(BeFalse())
		Expect(env.Eval("w + \"!\"")).To(Equal("5mm!"))
		env.Set("r", "2cm + 30%")
		Expect(String(Must(env.Eval("val(r) * 2")))).To(Equal("(2cm + 30%) * 2"))
		v := Must(env.Eval("val(r) * 2"))
		Expect(Resolve(v, Px(100))).To(BeNumerically("~", 2*(2*96/2.54+30), 1e-9))
	})
})
