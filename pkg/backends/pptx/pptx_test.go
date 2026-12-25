package pptx

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/mandelsoft/picture/internal/ooxml"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/backends"
	"github.com/mandelsoft/picture/pkg/frontends/pic"
)

const (
	titleShape = `<p:sp><p:nvSpPr><p:cNvPr id="2" name="Title 1"/><p:cNvSpPr/><p:nvPr><p:ph type="title"/></p:nvPr></p:nvSpPr>` +
		`<p:spPr><a:xfrm><a:off x="838200" y="365125"/><a:ext cx="10515600" cy="1325563"/></a:xfrm></p:spPr>` +
		`<p:txBody><a:bodyPr/><a:p><a:r><a:t>Overview</a:t></a:r></a:p></p:txBody></p:sp>`
	otherShape = `<p:sp><p:nvSpPr><p:cNvPr id="3" name="Content 2"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr>` +
		`<p:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="10" cy="10"/></a:xfrm></p:spPr>` +
		`<p:txBody><a:bodyPr/><a:p><a:r><a:t>old content</a:t></a:r></a:p></p:txBody></p:sp>`
)

var testPicture = picture{svg: []byte("<svg/>"), png: []byte("png"), width: 200, height: 100, descr: "a & b"}

func part(p *ooxml.Package, name string) string {
	return string(MustWithOffset(1, R(p.Get(name))))
}

var _ = Describe("PowerPoint backend", func() {
	It("creates a presentation with the picture", func() {
		p := Must(ooxml.Open(newPresentation(ooxml.DefaultWidth, ooxml.DefaultHeight, "")))
		Expect(replaceSlide(p, 1, false, testPicture)).To(Succeed())
		p = Must(ooxml.Open(Must(p.Bytes())))

		slide := part(p, "ppt/slides/slide1.xml")
		Expect(slide).To(ContainSubstring(`<p:pic>`))
		Expect(slide).To(ContainSubstring(`descr="a &amp; b"`))
		Expect(slide).To(ContainSubstring(`<asvg:svgBlip`))
		// fitted into the slide (with margin), centered, aspect ratio kept
		area := ooxml.Rect{margin, margin, ooxml.DefaultWidth - 2*margin, ooxml.DefaultHeight - 2*margin}
		r := fit(area, testPicture.width, testPicture.height)
		Expect(r.W).To(BeNumerically("~", 2*r.H, 2))
		Expect(r.X - area.X).To(BeNumerically("~", area.X+area.W-r.X-r.W, 1))
		Expect(r.W).To(Equal(area.W)) // 2:1 is wider than the slide

		Expect(part(p, "ppt/media/picture1.svg")).To(Equal("<svg/>"))
		Expect(part(p, "ppt/media/picture1.png")).To(Equal("png"))
		types := part(p, "[Content_Types].xml")
		Expect(types).To(ContainSubstring(`Extension="svg"`))
		Expect(types).To(ContainSubstring(`Extension="png"`))
		rels := part(p, "ppt/slides/_rels/slide1.xml.rels")
		Expect(rels).To(ContainSubstring(`Target="../media/picture1.svg"`))
		Expect(rels).To(ContainSubstring(`Target="../slideLayouts/slideLayout1.xml"`))
	})

	Context("replacing a slide", func() {
		var p *ooxml.Package
		BeforeEach(func() {
			p = Must(ooxml.Open(newPresentation(ooxml.DefaultWidth, ooxml.DefaultHeight, titleShape, titleShape+otherShape, otherShape)))
		})

		It("keeps the title", func() {
			Expect(replaceSlide(p, 2, true, testPicture)).To(Succeed())
			slide := part(p, "ppt/slides/slide2.xml")
			Expect(slide).To(ContainSubstring("Overview"))
			Expect(slide).NotTo(ContainSubstring("old content"))
			Expect(slide).To(ContainSubstring(`<p:cNvPr id="3" name="picture"`))
			// the picture below the title
			_, _, children := Must3(ooxml.ShapeTree([]byte(slide)))
			r, ok := ooxml.Xfrm([]byte(slide[children[len(children)-1].Start:children[len(children)-1].End]))
			Expect(ok).To(BeTrue())
			Expect(r.Y).To(BeNumerically(">=", 365125+1325563+margin))
			// other slides unchanged
			Expect(part(p, "ppt/slides/slide1.xml")).To(ContainSubstring("Overview"))
			Expect(part(p, "ppt/slides/slide3.xml")).To(ContainSubstring("old content"))
		})

		It("replaces the whole slide", func() {
			Expect(replaceSlide(p, 2, false, testPicture)).To(Succeed())
			slide := part(p, "ppt/slides/slide2.xml")
			Expect(slide).NotTo(ContainSubstring("Overview"))
			Expect(slide).NotTo(ContainSubstring("old content"))
			Expect(slide).To(ContainSubstring(`<p:pic>`))
		})

		It("uses new media names for further pictures", func() {
			Expect(replaceSlide(p, 1, false, testPicture)).To(Succeed())
			Expect(replaceSlide(p, 3, false, testPicture)).To(Succeed())
			Expect(p.Has("ppt/media/picture2.svg")).To(BeTrue())
			Expect(part(p, "ppt/slides/_rels/slide3.xml.rels")).To(ContainSubstring("picture2.svg"))
		})

		It("rejects unknown slides", func() {
			Expect(replaceSlide(p, 4, false, testPicture)).To(MatchError("slide 4 not found (the presentation has 3 slides)"))
		})
	})

	Context("settings", func() {
		var template string
		BeforeEach(func() {
			template = filepath.Join(GinkgoT().TempDir(), "deck.pptx")
			Expect(os.WriteFile(template, newPresentation(ooxml.DefaultWidth, ooxml.DefaultHeight, titleShape, otherShape), 0o644)).To(Succeed())
		})

		DescribeTable("are checked",
			func(settings map[string]string, msg string) {
				Expect(backends.CheckSettings(Backend, settings)).To(MatchError(ContainSubstring(msg)))
			},
			Entry("unknown options", map[string]string{"nope": "1"}, `backend pptx has no option "nope"`),
			Entry("slide numbers", map[string]string{OptSlide: "0"}, `option slide: slide number expected`),
			Entry("missing files", map[string]string{OptTemplate: "missing.pptx", OptSlide: "1"}, `option template:`),
			Entry("missing slides", map[string]string{OptTemplate: "pptx_test.go"}, `the slide to replace is missing`),
			Entry("missing presentations", map[string]string{OptSlide: "1"}, `the presentation is missing`),
			Entry("titles without presentation", map[string]string{OptKeepTitle: "true"}, `only for a slide of a presentation`),
			Entry("flags", map[string]string{OptKeepTitle: "x"}, `option keeptitle:`),
		)

		It("render into a slide of a presentation", func() {
			doc := Must(pic.Parse([]byte(`rect "A" 40x20`)))
			data := Must(Backend.Render(doc, backends.Options{Settings: Settings(template, 1, true)}))
			p := Must(ooxml.Open(data))
			slide := part(p, "ppt/slides/slide1.xml")
			Expect(slide).To(ContainSubstring("Overview"))
			Expect(strings.Count(slide, "<p:pic>")).To(Equal(1))
			Expect(part(p, "ppt/media/picture1.svg")).To(ContainSubstring("<svg"))
		})
	})
})

var _ = Describe("PowerPoint shapes", func() {
	It("draws the picture with shapes", func() {
		doc := Must(pic.Parse([]byte(`
background white
a: box "Start" 100x50 fill {gradient: {angle: 90, stops: [white, lightsteelblue]}} shadow
b: ellipse "Done" with w at a.e + (60, 0) fill tomato stroke 2 darkred
t: triangle at b.e + (60, 0) fill {pattern: ltHorz, color: navy}
arrow from a.* to b.* caption go
line from b.* to t.* via (x(b.c), -60) stroke {dash: [4, 2]}
`)))
		data := Must(Backend.Render(doc, backends.Options{Settings: map[string]string{OptShapes: "true"}}))
		p := Must(ooxml.Open(data))
		slide := part(p, "ppt/slides/slide1.xml")
		Expect(p.Has("ppt/media/picture1.svg")).To(BeFalse())
		Expect(slide).To(ContainSubstring(`<p:grpSp><p:nvGrpSpPr><p:cNvPr id="2" name="picture"/>`))
		// shapes with their texts
		Expect(slide).To(MatchRegexp(`name="a"/>.*?<a:prstGeom prst="rect">.*?<a:gradFill.*?<a:outerShdw.*?<a:t>Start</a:t>`))
		Expect(slide).To(MatchRegexp(`name="b"/>.*?<a:prstGeom prst="ellipse">.*?<a:srgbClr val="FF6347">.*?<a:ln w="\d+"`))
		Expect(slide).To(MatchRegexp(`name="t"/>.*?<a:custGeom>.*?<a:pattFill prst="ltHorz">`))
		// a connector with a native line end, its caption as text box
		Expect(slide).To(MatchRegexp(`<p:cxnSp>.*?<a:tailEnd type="triangle"`))
		Expect(slide).To(MatchRegexp(`txBox="1"/>.*?<a:t>go</a:t>`))
		// a free form line, dashed
		Expect(slide).To(MatchRegexp(`name="line"/>.*?<a:path [^>]*fill="none".*?<a:custDash>`))
		// unique ids
		ids := map[string]bool{}
		for _, m := range ooxml.CNvPrExp.FindAllStringSubmatch(slide, -1) {
			Expect(ids[m[1]]).To(BeFalse(), "id "+m[1])
			ids[m[1]] = true
		}
	})
})
