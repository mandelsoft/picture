package spec

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
)

var _ = Describe("parallel lines and collapsed groups", func() {
	It("parses the lines of strokes", func() {
		var s Stroke
		Expect(yaml.Unmarshal([]byte(`"1 thickthin red"`), &s)).To(Succeed())
		Expect(s.Lines.Widths).To(Equal([]float64{3, 1}))
		Expect(s.Color).To(Equal("red"))
		s = Stroke{}
		Expect(yaml.Unmarshal([]byte(`{lines: 2, spacing: 3}`), &s)).To(Succeed())
		Expect(s.Lines.Widths).To(Equal([]float64{1, 1}))
		Expect(*s.Spacing).To(Equal(Absolute(3)))
		s = Stroke{}
		Expect(yaml.Unmarshal([]byte(`{lines: [1, 2, 1]}`), &s)).To(Succeed())
		Expect(s.Lines.Widths).To(Equal([]float64{1, 2, 1}))
		Expect(yaml.Unmarshal([]byte(`{lines: [1, -2]}`), &s)).To(MatchError(ContainSubstring("positive")))
		Expect(yaml.Unmarshal([]byte(`{lines: x}`), &s)).To(HaveOccurred())
	})
	It("parses collapsed", func() {
		var c struct {
			C *Collapse `yaml:"c"`
		}
		Expect(yaml.Unmarshal([]byte(`c: [a, b]`), &c)).To(Succeed())
		Expect(c.C.Names).To(Equal([]string{"a", "b"}))
		Expect(yaml.Unmarshal([]byte(`c: true`), &c)).To(Succeed())
		Expect(*c.C.All).To(BeTrue())
		Expect(yaml.Unmarshal([]byte(`c: {x: 1}`), &c)).To(HaveOccurred())
	})
})
