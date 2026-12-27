package expr

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("dimensions", func() {
	var env *Env

	BeforeEach(func() {
		env = NewEnv(nil)
		env.Set("w", Px(40))
		env.Set("h", 30.0)
	})

	DescribeTable("evaluates dimensions",
		func(src, want string) {
			v, err := env.Eval(src)
			Expect(err).NotTo(HaveOccurred())
			Expect(TypeName(v)).To(Equal("dimension"))
			Expect(String(v)).To(Equal(want))
		},
		Entry(nil, "100x50", "(100, 50)"),
		Entry(nil, "5cmx5cm", "(5cm, 5cm)"),
		Entry(nil, "5cm x 2in", "(5cm, 2in)"),
		Entry(nil, "2pxx3", "(2px, 3)"),
		Entry(nil, "10x-5", "(10, -5)"),
		Entry(nil, "w x h", "(40px, 30)"),
		Entry(nil, "(w + 10, h * 2)", "(50px, 60)"),
		Entry(nil, "100x50 * 2", "(200, 100)"),
		Entry(nil, "2 * 3x4", "(6, 8)"),
		Entry(nil, "100x50 * 50%", "(50, 25)"),
		Entry(nil, "(10cm, 50) * (2, 10%)", "(20cm, 5)"),
		Entry(nil, "100x50 + 10x10", "(110, 60)"),
		Entry(nil, "-(10, 20)", "(-10, -20)"),
		Entry(nil, "(10%, 20%)", "(10%, 20%)"),
		Entry(nil, "(20%, 100mm)", "(20%, 100mm)"),
		Entry(nil, "(2cm + 10%, 5)", "(2cm + 10%, 5)"),
		Entry(nil, "(10%, 20%) * 2", "(20%, 40%)"),
		Entry(nil, "2 * (10%, 20%)", "(20%, 40%)"),
		Entry(nil, "50% * 100x50", "(50, 25)"),
		Entry(nil, "(2cm + 10%, 5) * 2", "((2cm + 10%) * 2, 10)"),
		Entry(nil, "100x50 / 2", "(50, 25)"),
	)

	It("divides dimensions into factors", func() {
		Expect(env.Eval("(2cm, 10) / (1cm, 5)")).To(Equal(Dim{2.0, 2.0}))
	})

	It("compares dimensions", func() {
		Expect(env.Eval("100x50 == (100, 50)")).To(BeTrue())
		Expect(env.Eval("100x50 != 50x100")).To(BeTrue())
	})

	DescribeTable("reports errors",
		func(src, msg string) {
			_, err := env.Eval(src)
			Expect(err).To(MatchError(ContainSubstring(msg)))
		},
		Entry(nil, "100x50 + 5", "a dimension and a number cannot be added"),
		Entry(nil, "(1cm, 2cm) * (1cm, 1)", "a length cannot be multiplied by a length"),
		Entry(nil, "(10deg, 5)", "width of a dimension: a length expected, found an angle"),
		Entry(nil, "5inch", "unknown unit \"inch\""),
		Entry(nil, "100x50 < 10x10", "dimensions cannot be compared"),
	)
})
