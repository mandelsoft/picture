package pptx

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mandelsoft/picture/internal/ooxml"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/backends"
	"github.com/mandelsoft/picture/pkg/frontends/pic"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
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
	It("attaches connectors to the connection sites of the shapes", func() {
		doc := Must(spec.Parse([]byte(`
elements:
  - {name: a, type: box}
  - {name: b, type: ellipse, at: a.c + (160;0)}
  - {name: d, type: diamond, at: a.c + (80;-110)}
  - {name: f, type: box, at: a.c + (0;150)}
  - {type: arrow, from: a.e, to: b.w}
  - {type: arrow, from: b.*, to: d.*}
  - {type: arrow, from: f.e, to: b.n, route: manhattan}
  - {type: arrow, from: d.e, to: b.e, route: manhattan}
  - {type: line, from: (300;0), to: a.ne}
`)))
		slide := part(Must(ooxml.Open(Must(Backend.Render(doc, backends.Options{Settings: map[string]string{OptShapes: "true"}})))), "ppt/slides/slide1.xml")
		ids := map[string]string{}
		for _, m := range regexp.MustCompile(`<p:cNvPr id="(\d+)" name="([abdf])"/>`).FindAllStringSubmatch(slide, -1) {
			ids[m[2]] = m[1]
		}
		Expect(ids).To(HaveLen(4))
		// preset sites: the right side of a, the left one of b
		Expect(slide).To(ContainSubstring(`<a:stCxn id="` + ids["a"] + `" idx="3"/><a:endCxn id="` + ids["b"] + `" idx="2"/>`))
		// the clipped end at the ellipse is no site, the one at the diamond a site of its own
		Expect(slide).To(MatchRegexp(`<p:cNvCxnSpPr><a:endCxn id="` + ids["d"] + `" idx="0"/></p:cNvCxnSpPr>`))
		Expect(slide).To(MatchRegexp(`name="d"/>.*?<a:cxnLst><a:cxn ang="\d+"><a:pos`))
		// manhattan lines: bent connectors
		Expect(slide).To(ContainSubstring(`prst="bentConnector2"`))
		Expect(slide).To(ContainSubstring(`<a:endCxn id="` + ids["b"] + `" idx="0"/>`))
		Expect(slide).To(MatchRegexp(`prst="bentConnector3"><a:avLst><a:gd name="adj1" fmla="val 1\d{5}"/>`))
		// the corner of a rectangle is no site
		Expect(strings.Count(slide, "<a:stCxn") + strings.Count(slide, "<a:endCxn")).To(Equal(7))
	})

	It("maps manhattan routes onto bent connectors", func() {
		v := func(x, y float64) geom.Vec { return geom.Vec{X: x, Y: y} }
		bc, ok := bentConnector([]geom.Vec{v(0, 0), v(100, 0), v(100, 50)})
		Expect(ok).To(BeTrue())
		Expect(bc).To(Equal(bent{prst: "bentConnector2", w: 100, h: 50}))
		// vertical first: rotated
		bc, ok = bentConnector([]geom.Vec{v(0, 0), v(0, 50), v(100, 50)})
		Expect(ok).To(BeTrue())
		Expect(bc.rot % 180).To(Equal(90))
		// u form: the bend outside of the box
		bc, ok = bentConnector([]geom.Vec{v(0, 0), v(150, 0), v(150, 80), v(100, 80)})
		Expect(ok).To(BeTrue())
		Expect(bc.av).To(Equal(`<a:gd name="adj1" fmla="val 150000"/>`))
		_, ok = bentConnector([]geom.Vec{v(0, 0), v(50, 50), v(100, 50)})
		Expect(ok).To(BeFalse())
	})

	It("writes formulas as outlines or as PowerPoint formulas", func() {
		doc := Must(spec.Parse([]byte("elements:\n  - {name: f, type: text, text: {markup: true, value: 'area $A = pi r^2$ and $sqrt{x}$'}}\n")))
		slide := part(Must(ooxml.Open(Must(Backend.Render(doc, backends.Options{Settings: map[string]string{OptShapes: "true"}})))), "ppt/slides/slide1.xml")
		// outlines: the text as filled shape
		Expect(slide).To(ContainSubstring(`name="f text"`))
		Expect(slide).NotTo(ContainSubstring("a14:m"))
		slide = part(Must(ooxml.Open(Must(Backend.Render(doc, backends.Options{Settings: map[string]string{OptShapes: "true", OptMath: "omml"}})))), "ppt/slides/slide1.xml")
		Expect(slide).To(MatchRegexp(`<mc:AlternateContent [^>]*><mc:Choice [^>]*Requires="a14">.*<a14:m><m:oMath [^>]*>.*<m:sSup><m:e>.*>r</m:t>.*<m:rad>.*</mc:Choice><mc:Fallback>.*>A = pi r\^2</a:t>.*</mc:Fallback></mc:AlternateContent>`))
		Expect(slide).To(ContainSubstring(`<a:t>area </a:t>`))
		Expect(Backend.Render(doc, backends.Options{Settings: map[string]string{OptMath: "omml"}})).Error().To(MatchError(ContainSubstring("only for shapes")))
		Expect(Backend.Render(doc, backends.Options{Settings: map[string]string{OptShapes: "true", OptMath: "tex"}})).Error().To(MatchError(ContainSubstring("outline or omml expected")))
	})

	It("writes glows as effects", func() {
		doc := Must(pic.Parse([]byte(`
a: box "glowing" glow: {color: red, radius: 6} shadow
g: [ circle; box ] glow at a.e + (80, 0)
`)))
		slide := part(Must(ooxml.Open(Must(Backend.Render(doc, backends.Options{Settings: map[string]string{OptShapes: "true"}})))), "ppt/slides/slide1.xml")
		Expect(slide).To(MatchRegexp(`name="a"/>.*?<a:effectLst><a:glow rad="\d+"><a:srgbClr val="FF0000"><a:alpha val="80000"/></a:srgbClr></a:glow><a:outerShdw `))
		// the parts of a group with a glow
		Expect(strings.Count(slide, "<a:glow ")).To(BeNumerically(">=", 3))
	})

	It("groups the shapes of an element", func() {
		doc := Must(pic.Parse([]byte(`
c: circle "hub" labels: [{value: "around", follow}]
box at c.e + (60, 0)
`)))
		slide := part(Must(ooxml.Open(Must(Backend.Render(doc, backends.Options{Settings: map[string]string{OptShapes: "true"}})))), "ppt/slides/slide1.xml")
		Expect(slide).To(MatchRegexp(`<p:grpSp><p:nvGrpSpPr><p:cNvPr id="\d+" name="c"/>.*?name="c text".*?</p:grpSp>`))
		Expect(strings.Count(slide, "<p:grpSp>")).To(Equal(2))
	})

	It("draws the picture with shapes", func() {
		doc := Must(pic.Parse([]byte(`
background: white
a: box "Start" 100x50 fill: {gradient: {angle: 90, stops: [white, lightsteelblue]}} shadow
b: ellipse "Done" with w at a.e + (60, 0) fill: tomato stroke: "2 darkred"
t: triangle at b.e + (60, 0) fill: {pattern: "ltHorz", color: navy}
arrow from a.* to b.* caption: "go"
line from b.* to t.* via (x(b.c), -60) stroke: {dash: [4, 2]}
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
