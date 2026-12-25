package expr

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Eval", func() {
	var env *Env

	BeforeEach(func() {
		env = NewEnv(nil)
		env.Set("w", 80.0)
		env.Set("name", "srv")
		env.Set("items", []Value{"a", "b", "c"})
		Expect(env.DefineFunc("area(a, b)", "a * b")).To(Succeed())
		Expect(env.DefineFunc("fact(n)", "n <= 1 ? 1 : n * fact(n - 1)")).To(Succeed())
	})

	DescribeTable("evaluates expressions",
		func(src string, exp Value) {
			Expect(env.Eval(src)).To(Equal(exp))
		},
		Entry(nil, "1 + 2 * 3", 7.0),
		Entry(nil, "(1 + 2) * 3", 9.0),
		Entry(nil, "-w / 4", -20.0),
		Entry(nil, "30%", 0.3),
		Entry(nil, "w > 50 && !(w > 100)", true),
		Entry(nil, "w == 80 ? 'big' : 'small'", "big"),
		Entry(nil, "name + '-' + 1", "srv-1"),
		Entry(nil, "area(w, 2)", 160.0),
		Entry(nil, "fact(5)", 120.0),
		Entry(nil, "len(items)", 3.0),
		Entry(nil, "items[1]", "b"),
		Entry(nil, "items[-1]", "c"),
		Entry(nil, "[1, 2] + [3]", []Value{1.0, 2.0, 3.0}),
		Entry(nil, "range(3)", []Value{0.0, 1.0, 2.0}),
		Entry(nil, "range(2, 8, 3)", []Value{2.0, 5.0}),
		Entry(nil, "max(1, [5, 3], 2)", 5.0),
		Entry(nil, "round(2.345, 2)", 2.35),
		Entry(nil, "mod(-1, 3)", 2.0),
		Entry(nil, "format('%d disks, %.1f', 2.0, 1.25)", "2 disks, 1.2"),
		Entry(nil, "upper(substr(name, 1))", "RV"),
		Entry(nil, "join(split('a-b', '-'), '+')", "a+b"),
		Entry(nil, "round(sin(30), 6)", 0.5),
		Entry(nil, "round(atan2(1, 1))", 45.0),
		Entry(nil, "\"a\\\"b\"", "a\"b"),
	)

	DescribeTable("reports errors",
		func(src string) {
			env.DefineFunc("loop(n)", "loop(n)")
			ExpectError(env.Eval(src)).To(HaveOccurred())
		},
		Entry(nil, "1 +"),
		Entry(nil, "unknown"),
		Entry(nil, "nofunc(1)"),
		Entry(nil, "1 / 0"),
		Entry(nil, "'a' * 2"),
		Entry(nil, "loop(1)"),
		Entry(nil, "sqrt()"),
		Entry(nil, "[1][3]"),
		Entry(nil, "(1"),
	)

	DescribeTable("rejects invalid function definitions",
		func(d string) {
			Expect(env.DefineFunc(d, "1")).NotTo(Succeed())
		},
		Entry(nil, "x"),
		Entry(nil, "sin(a)"),
		Entry(nil, "f(a, a)"),
		Entry(nil, "f(1)"),
	)
})

var _ = Describe("Expand", func() {
	var env *Env

	BeforeEach(func() {
		env = NewEnv(nil)
		env.Set("n", 2.0)
	})

	DescribeTable("expands expressions in strings",
		func(src string, exp Value) {
			Expect(env.Expand(src)).To(Equal(exp))
		},
		Entry(nil, "${n * 2}", 4.0),
		Entry(nil, " ${n} ", 2.0),
		Entry(nil, "${n} disks", "2 disks"),
		Entry(nil, "b${n + 1}.e", "b3.e"),
		Entry(nil, "$${n}", "${n}"),
		Entry(nil, "${format('{%d}', n)}", "{2}"),
		Entry(nil, "(${n * 10} ${-n * 5})", "(20 -10)"),
	)

	It("detects unterminated expressions", func() {
		ExpectError(env.Expand("${n")).To(MatchError(ContainSubstring("unterminated")))
	})
})

var _ = Describe("colors", func() {
	var env *Env

	BeforeEach(func() {
		env = NewEnv(nil)
		env.Set("primary", "steelblue")
	})

	DescribeTable("evaluates colors",
		func(src string, exp string) {
			v := Must(env.Eval(src))
			Expect(TypeName(v)).To(Equal("color"))
			Expect(String(v)).To(Equal(exp))
		},
		Entry(nil, "steelblue", "steelblue"),
		Entry(nil, "mix(red, blue)", "#800080"),
		Entry(nil, "lighten(black, 50%)", "#808080"),
		Entry(nil, "alpha(red, 0.5)", "#ff000080"),
		Entry(nil, "hsl(120, 100%, 50%)", "#00ff00"),
		Entry(nil, "rgb(255, 0, 0)", "#ff0000"),
		Entry(nil, "lighten(primary, 50%)", "#a3c1da"),
		Entry(nil, "rgb(255 - red.r, 255 - red.g, 255 - red.b)", "#00ffff"),
		Entry(nil, "none", "none"),
		Entry(nil, "lighten('#00f', 0)", "#0000ff"),
	)

	DescribeTable("evaluates fields and comparisons",
		func(src string, exp Value) {
			Expect(env.Eval(src)).To(Equal(exp))
		},
		Entry(nil, "gold.r", 255.0),
		Entry(nil, "gold.g", 215.0),
		Entry(nil, "alpha(gold, 40%).alpha", 0.4),
		Entry(nil, "gold.hex", "#ffd700"),
		Entry(nil, "primary.b", 180.0),
		Entry(nil, "red == rgb(255, 0, 0)", true),
		Entry(nil, "'#f00' == red", true),
		Entry(nil, "red == blue", false),
		Entry(nil, "'x' + red", "xred"),
		Entry(nil, "'c: ' + lighten(red, 50%)", "c: #ff8080"),
	)

	It("reports invalid colors and fields", func() {
		ExpectError(env.Eval("red.x")).To(MatchError(ContainSubstring("no field x")))
		ExpectError(env.Eval("lighten(3, 10%)")).To(MatchError(ContainSubstring("color expected")))
	})
})

var _ = Describe("mappings and natives", func() {
	It("tests and sets fields", func() {
		env := NewEnv(nil)
		Expect(env.DefineFunc("m()", "with(with(null, 'a', 1), 'b', [2])")).To(Succeed())
		Expect(env.Eval("has(m(), 'a') && !has(m(), 'c') && !has(3, 'a')")).To(Equal(true))
		Expect(env.Eval("with(m(), 'a', 5).a + m().a")).To(Equal(6.0))
		Expect(env.Eval("len(with(m(), 'c', 3).b)")).To(Equal(1.0))
		_, err := env.Eval("with(3, 'a', 1)")
		Expect(err).To(MatchError(ContainSubstring("mapping expected")))
	})
	It("calls native functions of the application", func() {
		parent := NewEnv(nil)
		parent.DefineNative("twice", 1, func(a []Value) (Value, error) { return a[0].(float64) * 2, nil })
		env := NewEnv(parent)
		Expect(env.Eval("twice(4)")).To(Equal(8.0))
		_, err := env.Eval("twice(1, 2)")
		Expect(err).To(MatchError(ContainSubstring("1 argument(s) expected")))
		Expect(env.DefineFunc("twice(x)", "x * 3")).To(Succeed())
		Expect(env.Eval("twice(4)")).To(Equal(12.0))
	})
	It("reports errors by the function error", func() {
		_, err := NewEnv(nil).Eval("error('bad value')")
		Expect(err).To(MatchError(ContainSubstring("bad value")))
	})
})
