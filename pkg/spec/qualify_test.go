package spec_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("named includes", func() {
	var saved func(ref, rng, dir, root string) (*spec.Loaded, error)
	BeforeEach(func() {
		saved = spec.IncludeLoader
		files := map[string]string{
			"inner": `
styles:
  red: {stroke: "2 red"}
  line: {stroke: blue}
types:
  wire: {type: arrow, style: red}
  thick: {type: wire, stroke: "4 red"}
fonts:
  mono: {regular: mono.ttf}
`,
			"outer": `
include: [{name: in, ref: inner}]
vars: {w: 3}
styles:
  look: {style: in:red}
types:
  wire: {type: in:wire}
components:
  pair:
    params: {look: {type: style, default: look}}
    styles: {own: {fill: red}}
    types: {local: {type: wire}}
    elements:
      - {type: wire, style: [own, look], text: {text: x, font: in:mono}}
      - {type: local}
`,
		}
		spec.IncludeLoader = func(ref, rng, dir, root string) (*spec.Loaded, error) {
			var n yaml.Node
			if err := yaml.Unmarshal([]byte(files[ref]), &n); err != nil {
				return nil, err
			}
			return &spec.Loaded{Node: n.Content[0], Dir: dir, Name: ref}, nil
		}
	})
	AfterEach(func() { spec.IncludeLoader = saved })

	It("qualifies the definitions and their references", func() {
		d, err := spec.Parse([]byte(`
include: [{name: o, ref: outer}, {name: p, ref: inner}]
elements: []
`))
		Expect(err).NotTo(HaveOccurred())
		Expect(d.Types).To(HaveKey("o:wire"))
		Expect(d.Types).To(HaveKey("o:in:wire"))
		Expect(d.Types).To(HaveKey("o:in:thick"))
		Expect(d.Types).To(HaveKey("p:wire"))
		Expect(d.Types).NotTo(HaveKey("wire"))
		Expect(d.Styles).To(HaveKey("o:in:red"))
		Expect(d.Styles).To(HaveKey("o:look"))
		// styles named like built-in types stay type defaults
		Expect(d.Styles).To(HaveKey("line"))
		Expect(d.Types["o:wire"].Type).To(Equal("o:in:wire"))
		Expect(d.Types["o:in:thick"].Type).To(Equal("o:in:wire"))
		Expect(d.Types["o:in:wire"].Style[0].Name).To(Equal("o:in:red"))
		Expect(d.Styles["o:look"].Style[0].Name).To(Equal("o:in:red"))
		Expect(d.Fonts).To(HaveKey("o:in:mono"))
		Expect(d.Components).To(HaveKey("o:pair"))
		pair := d.Components["o:pair"]
		Expect(pair.Params["look"].Default.Value).To(Equal("o:look"))
		// local types stay unqualified, their bases are qualified
		_, types, _ := pair.StyleSpecs()
		Expect(types).To(HaveKey("local"))
		Expect(types["local"].Type).To(Equal("o:wire"))
	})
	It("reports invalid named includes", func() {
		_, err := spec.Parse([]byte(`include: [{name: "a b", ref: inner}]`))
		Expect(err).To(MatchError(ContainSubstring("invalid label")))
		_, err = spec.Parse([]byte(`include: [{name: a}]`))
		Expect(err).To(MatchError(ContainSubstring("ref (the description) expected")))
	})
})

var _ = Describe("format version", func() {
	It("accepts the current version and rejects newer major versions", func() {
		for _, v := range []string{"v1", "v1.0", "v1.7", "1"} {
			Expect(spec.Parse([]byte("formatVersion: "+v+"\nelements: [{type: box}]\n"))).NotTo(BeNil(), v)
		}
		_, err := spec.Parse([]byte("formatVersion: v2.0\nelements: [{type: box}]\n"))
		Expect(err).To(MatchError(ContainSubstring("written for format version v2.0")))
		_, err = spec.Parse([]byte("formatVersion: v0.3\n"))
		Expect(err).To(MatchError(ContainSubstring("vMAJOR.MINOR expected")))
		_, err = spec.Parse([]byte("formatVersion: x\n"))
		Expect(err).To(MatchError(ContainSubstring("vMAJOR.MINOR expected")))
	})
})
