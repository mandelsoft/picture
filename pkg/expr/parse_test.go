package expr

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/scan"
)

// lineSpace is white space like in PIC: line breaks only in brackets.
func lineSpace(s *scan.Scanner) int {
	switch s.Peek() {
	case ' ', '\t':
		return 1
	case '\n':
		if s.Depth > 0 {
			return 1
		}
	}
	return 0
}

var _ = Describe("parsing", func() {
	DescribeTable("parses the longest expression at the offset",
		func(src, want, rest string) {
			s := scan.New(src, lineSpace)
			s.Tokens = scan.NewTokens(Tokens, "->", ";", "{", "}")
			e, err := ParseAt(s)
			Expect(err).NotTo(HaveOccurred())
			Expect(e.String()).To(Equal(want))
			Expect(s.Rest()).To(Equal(rest))
		},
		Entry(nil, "2 * 30 height 6mm", "2 * 30", " height 6mm"),
		Entry(nil, "  width + 1", "width + 1", ""),
		Entry(nil, "b ->", "b", " ->"),
		Entry(nil, "a.e+(60, 0) fill", "a.e+(60, 0)", " fill"),
		Entry(nil, "100x50 height", "100x50", " height"),
		Entry(nil, "w x h ->", "w x h", " ->"),
		Entry(nil, "w xlabel", "w", " xlabel"),
		Entry(nil, "lighten(c,\n  20%) fill", "lighten(c,\n  20%)", " fill"),
		Entry(nil, "1 +\n2", "1", " +\n2"),
		Entry(nil, "x > 2 ? 1 : ", "x > 2", " ? 1 : "),
		Entry(nil, "2cm + 10%}", "2cm + 10%", "}"),
		Entry(nil, "f(a), b", "f(a)", ", b"),
		Entry(nil, "d.", "d", "."),
	)

	It("reports errors in brackets with the offset", func() {
		s := scan.New("box width min(1,\n  2 +) height", lineSpace)
		s.Tokens = Tokens
		s.Off = len("box width")
		_, err := ParseAt(s)
		var se *scan.Error
		Expect(errors.As(err, &se)).To(BeTrue())
		Expect(s.Position(se.Off)).To(Equal(scan.Pos{Line: 2, Column: 6}))
	})

	It("requires the tokens of the expressions", func() {
		_, err := ParseAt(scan.New("1", nil))
		Expect(err).To(MatchError(ContainSubstring("token table")))
	})

	It("parses and evaluates whole expressions", func() {
		e, err := Parse("2 * x")
		Expect(err).NotTo(HaveOccurred())
		env := NewEnv(nil)
		env.Set("x", 3.0)
		Expect(e.Eval(env)).To(Equal(6.0))
		_, err = Parse("2 *")
		Expect(err).To(MatchError(ContainSubstring("at position")))
	})
})
