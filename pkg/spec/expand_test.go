package spec

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/expr"
)

var _ = Describe("Expand", func() {
	var env *expr.Env

	BeforeEach(func() {
		env = expr.NewEnv(nil)
		env.Set("n", 2.0)
	})

	DescribeTable("expands expressions in strings",
		func(src string, exp expr.Value) {
			Expect(expand(env, src)).To(Equal(exp))
		},
		Entry(nil, "${n * 2}", 4.0),
		Entry(nil, " ${n} ", 2.0),
		Entry(nil, "${n} disks", "2 disks"),
		Entry(nil, "b${n + 1}.e", "b3.e"),
		Entry(nil, "$${n}", "${n}"),
		Entry(nil, "${format('{%d}', n)}", "{2}"),
		Entry(nil, "(${n * 10} ${-n * 5})", "(20 -10)"),
		Entry(nil, "${'a}' + \"}\"}!", "a}}!"),
		Entry(nil, "${max(n,\n  3)}", 3.0),
	)

	It("detects unterminated expressions", func() {
		Expect(expand(env, "${n")).Error().To(MatchError(ContainSubstring("unterminated")))
		Expect(expand(env, "${n + 1")).Error().To(MatchError(ContainSubstring("unterminated")))
	})

	It("reports text after the expression of a template", func() {
		Expect(expand(env, "${n m}")).Error().To(MatchError(ContainSubstring("'}' expected after the expression n")))
	})

	It("marks texts given with a backslash", func() {
		var n yaml.Node
		Expect(yaml.Unmarshal([]byte(`[\5mm, '\\x', 5mm, abc]`), &n)).To(Succeed())
		markTexts(n.Content[0])
		l := expr.FromNode(n.Content[0]).([]expr.Value)
		Expect(l[0]).To(Equal("5mm"))
		Expect(l[1]).To(Equal(`\x`))
		Expect(expr.TypeName(l[2])).To(Equal("length"))
		Expect(l[3]).To(Equal("abc"))
		Expect(NeedsEscape("5mm")).To(BeTrue())
		Expect(NeedsEscape(`\x`)).To(BeTrue())
		Expect(NeedsEscape("abc")).To(BeFalse())
		Expect(NeedsEscape("${w}")).To(BeFalse())
		Expect(Unescape(`\5mm`)).To(Equal("5mm"))
	})
})

var _ = Describe("templates of point expressions", func() {
	env := func() *expr.Env {
		e := expr.NewEnv(nil)
		e.Set("p", "1 + 1")
		e.Set("k", "N")
		e.Set("i", 2.0)
		e.Set("a", "rot.n")
		e.Set("bad", "a.e + (0")
		return e
	}
	It("inserts an operand as a whole", func() {
		Expect(expandPoint(env(), "(2 * ${p}; 0)")).To(Equal("(2 * (1 + 1); 0)"))
		Expect(expandPoint(env(), "(${i} * 50; 0)")).To(Equal("(2 * 50; 0)"))
	})
	It("inserts parts of names", func() {
		Expect(expandPoint(env(), "x.joint${k}")).To(Equal("x.jointN"))
		Expect(expandPoint(env(), "b${i}.e")).To(Equal("b2.e"))
		Expect(expandPoint(env(), "x.${a}")).To(Equal("x.rot.n"))
	})
	It("rejects values that are no part of a name", func() {
		_, err := expandPoint(env(), "x.${p}")
		Expect(err).To(MatchError(ContainSubstring("is part of a name")))
	})
	It("keeps the type of a whole template", func() {
		Expect(expandPoint(env(), "${i}")).To(Equal(2.0))
	})
})
