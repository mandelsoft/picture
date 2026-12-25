package spec_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("named includes", func() {
	var saved func(ref, dir string) (*yaml.Node, string, error)
	BeforeEach(func() {
		saved = spec.IncludeLoader
		files := map[string]string{
			"inner": `
styles:
  wire: {type: arrow, stroke: "2 red"}
  thick: {style: wire, stroke: "4 red"}
  line: {stroke: blue}
fonts:
  mono: {regular: mono.ttf}
`,
			"outer": `
include: [{name: in, ref: inner}]
vars: {w: 3}
styles:
  wire: {type: in:wire}
components:
  pair:
    params: {look: {type: style, default: wire}}
    styles: {own: {fill: red}}
    elements:
      - {type: wire, style: [own, wire], text: {text: x, font: in:mono}}
`,
		}
		spec.IncludeLoader = func(ref, dir string) (*yaml.Node, string, error) {
			var n yaml.Node
			if err := yaml.Unmarshal([]byte(files[ref]), &n); err != nil {
				return nil, "", err
			}
			return n.Content[0], dir, nil
		}
	})
	AfterEach(func() { spec.IncludeLoader = saved })

	It("qualifies the definitions and their references", func() {
		d, err := spec.Parse([]byte(`
include: [{name: o, ref: outer}, {name: p, ref: inner}]
elements: []
`))
		Expect(err).NotTo(HaveOccurred())
		Expect(d.Styles).To(HaveKey("o:wire"))
		Expect(d.Styles).To(HaveKey("o:in:wire"))
		Expect(d.Styles).To(HaveKey("o:in:thick"))
		Expect(d.Styles).To(HaveKey("p:wire"))
		Expect(d.Styles).NotTo(HaveKey("wire"))
		// styles named like built-in types stay type defaults
		Expect(d.Styles).To(HaveKey("line"))
		Expect(d.Styles["o:wire"].Type).To(Equal("o:in:wire"))
		Expect(d.Styles["o:in:thick"].Style[0].Name).To(Equal("o:in:wire"))
		Expect(d.Fonts).To(HaveKey("o:in:mono"))
		Expect(d.Components).To(HaveKey("o:pair"))
		Expect(d.Components["o:pair"].Params["look"].Default.Value).To(Equal("o:wire"))
	})
	It("reports invalid named includes", func() {
		_, err := spec.Parse([]byte(`include: [{name: "a b", ref: inner}]`))
		Expect(err).To(MatchError(ContainSubstring("invalid name")))
		_, err = spec.Parse([]byte(`include: [{name: a}]`))
		Expect(err).To(MatchError(ContainSubstring("ref (the description) expected")))
	})
})
