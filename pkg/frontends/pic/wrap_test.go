package pic_test

import (
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/frontends/pic"
)

var _ = Describe("long lines", func() {
	It("continues long statements on the next lines", func() {
		out := toPIC(`
elements:
  - {name: a, type: box, text: "a long text that is not broken", size: [100, 50], fill: {gradient: {angle: 45, stops: [gold, white]}}, stroke: {width: 2, color: darkgoldenrod, dash: dashed}, shadow: true, at: b.e + (60;0) * 2}
  - {name: b, type: box, text: "${format('%s and %s and %s and %s and %s', 'one', 'two', 'three', 'four', 'five')}", fill: gold}
`)
		lines := strings.Split(strings.TrimSpace(out), "\n")
		Expect(len(lines)).To(BeNumerically(">", 2), out)
		for _, l := range lines {
			if !strings.Contains(l, "${") {
				Expect(len(l)).To(BeNumerically("<=", 100), l)
			}
		}
		Expect(out).To(ContainSubstring(`"a long text that is not broken"`))
		Expect(out).To(ContainSubstring(" \\\n    "))
	})

	It("continues strings on the next lines", func() {
		Expect(translate("a: box \"a long \\\n    text\" text: {font: \"in a \\\n  flow\"}\n")).To(YAMLEqual(`
elements:
  - {name: a, type: box, text: {value: a long text, font: in a flow}}
`))
		long := strings.Repeat("word ", 30) + "end"
		out := toPIC("elements:\n  - {type: text, text: {markup: true, value: \"[" + long + "]{bold: true}\"}}\n  - {type: text, text: \"" + long + "\"}\n")
		for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
			Expect(len(l)).To(BeNumerically("<=", 100), l)
		}
	})

	It("does not break after colons if possible", func() {
		out := toPIC("elements:\n  - {type: text, text: {markup: true, value: \"" + strings.Repeat("[w]{size: 9} ", 12) + "\"}}\n")
		Expect(out).To(ContainSubstring(" \\\n"))
		Expect(out).NotTo(ContainSubstring(": \\\n"))
	})

	It("removes continuations from values taken from the source", func() {
		Expect(translate("a: box fill: {gradient: {angle: 45, \\\n    stops: [gold, white]}} at (10, \\\n  20) + \\\n (5,5)\n")).To(YAMLEqual(`
elements:
  - {name: a, type: box, fill: {gradient: {angle: 45, stops: [gold, white]}}, at: (10; 20) + (5;5)}
`))
	})
})

var _ = Describe("flags in flow mappings", func() {
	It("reads keys of boolean fields without value as true", func() {
		doc, err := pic.Parse([]byte("line from (0,0) to (99,0) text: {value: \"x\", follow, bold: false}\n"))
		Expect(err).NotTo(HaveOccurred())
		t := doc.Elements[0].Text
		Expect(*t.Follow).To(BeTrue())
		Expect(*t.Bold).To(BeFalse())
	})
})
