package pptx_test

import (
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/internal/ooxml"
	"github.com/mandelsoft/picture/pkg/backends"
	pptxbe "github.com/mandelsoft/picture/pkg/backends/pptx"
	"github.com/mandelsoft/picture/pkg/backends/svg"
	"github.com/mandelsoft/picture/pkg/frontends"
	"github.com/mandelsoft/picture/pkg/frontends/pic"
	"github.com/mandelsoft/picture/pkg/frontends/pptx"
	_ "github.com/mandelsoft/picture/pkg/frontends/yaml"
	"github.com/mandelsoft/picture/pkg/spec"
)

// elements returns the elements of a translated slide by name.
func elements(n *yaml.Node) map[string]map[string]any {
	var doc struct {
		Elements []map[string]any `yaml:"elements"`
	}
	ExpectWithOffset(1, n.Decode(&doc)).To(Succeed())
	res := map[string]map[string]any{}
	for _, e := range doc.Elements {
		res[e["name"].(string)] = e
	}
	return res
}

func text(n *yaml.Node) string {
	data, err := yaml.Marshal(n)
	ExpectWithOffset(1, err).To(Succeed())
	return string(data)
}

var _ = Describe("pptx frontend", func() {
	var src []byte

	BeforeEach(func() {
		var err error
		src, err = os.ReadFile("testdata/shapes.pptx")
		Expect(err).To(Succeed())
	})

	It("is registered", func() {
		f, ok := frontends.Lookup("pptx")
		Expect(ok).To(BeTrue())
		Expect(frontends.OptionsOf(f)).To(HaveLen(3))
		f, ok = frontends.ForFile("a/b.pptx")
		Expect(ok).To(BeTrue())
		Expect(f.Name()).To(Equal(pptx.Name))
	})

	It("checks the options", func() {
		Expect(frontends.CheckSettings(pptx.Frontend, map[string]string{"slide": "2", "titles": "true"})).To(Succeed())
		Expect(frontends.CheckSettings(pptx.Frontend, map[string]string{"slide": "0"})).To(MatchError(ContainSubstring("option slide")))
		Expect(frontends.CheckSettings(pptx.Frontend, map[string]string{"foo": "1"})).To(MatchError(`frontend pptx has no option "foo"`))
	})

	It("translates the shapes of a PowerPoint slide", func() {
		n, err := pptx.Frontend.ToYAML(src)
		Expect(err).To(Succeed())
		els := elements(n)
		Expect(els).NotTo(HaveKey("Titel_1"))

		r := els["Rechteck_3"]
		Expect(r["type"]).To(Equal("rect"))
		Expect(r["at"]).To(Equal("(186.67;466.67)"))
		Expect(r["fill"]).To(Equal("#156082"))
		Expect(r["text"]).To(HaveKeyWithValue("color", "#ffffff")) // fontRef of the style
		Expect(r["text"]).To(HaveKeyWithValue("value", "Rechteck"))

		Expect(els["Rechteck_abgerundete_Ecken_4"]["corners"]).To(HaveKeyWithValue("style", "round"))
		Expect(els["Ellipse_5"]["fill"]).To(HaveKey("gradient"))
		Expect(els["Raute_9"]["type"]).To(Equal("diamond"))

		star := els["Stern_5_Zacken_7"]
		Expect(star["type"]).To(Equal("polygon"))
		Expect(star["anchor"]).To(Equal("c"))
		Expect(star["points"]).To(HaveLen(10))
		Expect(star["stroke"]).To(HaveKey("dash"))

		tri := els["Gleichschenkliges_Dreieck_6"]
		Expect(tri["rotate"]).To(Equal(-20))
		Expect(els["Pfeil_nach_rechts_8"]["shadow"]).To(HaveKey("blur"))

		tb := els["Textfeld_10"]
		Expect(tb["type"]).To(Equal("text"))
		Expect(tb["anchor"]).To(Equal("nw"))
		Expect(tb["text"]).To(HaveKeyWithValue("bold", true))
		Expect(tb["text"]).To(HaveKeyWithValue("color", "#c00000"))

		// connectors attached to shapes refer to their anchors
		c := els["Gerade_Verbindung_mit_Pfeil_11"]
		Expect(c["from"]).To(Equal("Rechteck_3.e"))
		Expect(c["to"]).To(Equal("Rechteck_abgerundete_Ecken_4.w"))
		Expect(c["arrow"]).To(HaveKey("end"))
		b := els["Verbinder_gewinkelt_12"]
		Expect(b["from"]).To(Equal("Rechteck_abgerundete_Ecken_4.s"))
		Expect(b["via"]).To(HaveLen(2))
		Expect(b["to"]).To(Equal("Raute_9.n"))

		Expect(text(n)).To(HavePrefix("width: 1280\nheight: 720\n"))
	})

	It("keeps titles and crops on request", func() {
		n, err := frontends.ToYAML(pptx.Frontend, src, map[string]string{"titles": "true", "crop": "true"})
		Expect(err).To(Succeed())
		t := elements(n)["Titel_1"]
		Expect(t).NotTo(BeNil())
		Expect(t["text"]).To(HaveKeyWithValue("value", "Titel der Folie"))
		Expect(t["text"]).To(HaveKeyWithValue("font", "Aptos Display"))
		Expect(text(n)).NotTo(ContainSubstring("width: 1280"))
	})

	It("reports unknown slides", func() {
		_, err := frontends.ToYAML(pptx.Frontend, src, map[string]string{"slide": "2"})
		Expect(err).To(MatchError(ContainSubstring("slide 2 not found")))
	})

	It("produces a valid description", func() {
		doc, err := frontends.Parse(pptx.Frontend, src, nil)
		Expect(err).To(Succeed())
		out, err := svg.Backend.Render(doc, backends.Options{})
		Expect(err).To(Succeed())
		Expect(string(out)).To(ContainSubstring("Rechteck"))
		src, err := frontends.ConvertWith(src, pptx.Frontend, map[string]string{"titles": "true"}, pic.Frontend)
		Expect(err).To(Succeed())
		Expect(string(src)).To(ContainSubstring("Rechteck_3: rect"))
		Expect(string(src)).To(ContainSubstring("Titel_1: text"))
	})

	It("reads the native shapes of the pptx backend", func() {
		d, err := spec.Parse([]byte(`
elements:
  - {name: a, type: rect, size: [80, 40], fill: lightblue, text: A}
  - {name: b, type: ellipse, at: a.e + (100;0), fill: gold}
  - {name: c, type: polygon, points: [[0, 0], [40, 0], [20, 30]], at: b.e + (80;0), fill: plum}
  - {type: arrow, from: a.e, to: b.w}
`))
		Expect(err).To(Succeed())
		data, err := pptxbe.Backend.Render(d, backends.Options{Settings: map[string]string{pptxbe.OptShapes: "true"}})
		Expect(err).To(Succeed())
		n, err := pptx.ReadSlide(data, 1, false, true)
		Expect(err).To(Succeed())
		els := elements(n)
		Expect(els["a"]["type"]).To(Equal("rect"))
		Expect(els["a"]["text"]).To(HaveKeyWithValue("value", "A"))
		Expect(els["b"]["type"]).To(Equal("ellipse"))
		Expect(els["c"]["type"]).To(Equal("path"))
		Expect(strings.Count(text(n), "type: line")).To(Equal(1))
	})

	It("writes presentations", func() {
		n, err := pptx.Frontend.ToYAML(src)
		Expect(err).To(Succeed())
		data, err := pptx.Frontend.FromYAML(n)
		Expect(err).To(Succeed())
		p, err := ooxml.Open(data)
		Expect(err).To(Succeed())
		slides, _, err := p.Slides()
		Expect(err).To(Succeed())
		Expect(slides).To(HaveLen(1))
	})
})
