package spec

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
)

func textOf(src string) (*Text, error) {
	var t Text
	err := yaml.Unmarshal([]byte(src), &t)
	return &t, err
}

var _ = Describe("texts given as parts", func() {
	It("translate lists into markup", func() {
		t, err := textOf(`["a ", {text: b, bold: true}, " ", {text: "2", script: super}, {text: c, style: em}]`)
		Expect(err).NotTo(HaveOccurred())
		Expect(t.Value).To(Equal("a [b]{bold: true} ^{2}[c]{style: em}"))
		Expect(*t.Markup).To(BeTrue())
	})

	It("accept the list as value of a text with settings", func() {
		t, err := textOf(`{value: [x, {text: i, script: sub}], size: 14, align: left}`)
		Expect(err).NotTo(HaveOccurred())
		Expect(t.Value).To(Equal("x_{i}"))
		Expect(*t.Size).To(Equal(Absolute(14)))
		Expect(t.Align).To(Equal("left"))
		Expect(*t.Markup).To(BeTrue())
	})

	It("escape the characters of the markup and nest parts", func() {
		t, err := textOf(`["*[x]*", {text: [a, {text: b, color: red}], italic: true}]`)
		Expect(err).NotTo(HaveOccurred())
		Expect(t.Value).To(Equal(`\*\[x\]\*[a[b]{color: red}]{italic: true}`))
	})

	It("keep the markup of parts with markup", func() {
		t, err := textOf(`[{value: "**b**", markup: true, color: red}]`)
		Expect(err).NotTo(HaveOccurred())
		Expect(t.Value).To(Equal("[**b**]{color: red}"))
	})

	It("report errors", func() {
		_, err := textOf(`[{text: a, script: high}]`)
		Expect(err).To(MatchError(ContainSubstring(`script: invalid value "high"`)))
		_, err = textOf(`[{text: a, colour: red}]`)
		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("text parts", func() {
	It("nest parts given by text", func() {
		t, err := textOf(`[{text: ["in ", {text: bold, bold: true}, " italic"], italic: true}]`)
		Expect(err).NotTo(HaveOccurred())
		Expect(t.Value).To(Equal("[in [bold]{bold: true} italic]{italic: true}"))
	})
	It("reject text and value together", func() {
		_, err := textOf(`[{text: a, value: b}]`)
		Expect(err).To(MatchError(ContainSubstring("text and value")))
	})
})
