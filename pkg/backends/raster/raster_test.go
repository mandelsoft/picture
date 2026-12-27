package raster_test

import (
	"bytes"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/backends"
	"github.com/mandelsoft/picture/pkg/backends/raster"
	_ "github.com/mandelsoft/picture/pkg/backends/svg"
	"github.com/mandelsoft/picture/pkg/frontends/pic"
)

const doc = `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20"><rect x="0" y="0" width="20" height="20" fill="#ff0000"/></svg>`

var _ = Describe("backends", func() {
	DescribeTable("are taken from file names",
		func(name, format string) {
			b, ok := backends.ForFile(name)
			if format == "" {
				Expect(ok).To(BeFalse())
				return
			}
			Expect(ok).To(BeTrue())
			Expect(b.Name()).To(Equal(format))
		},
		Entry(nil, "a.svg", "svg"),
		Entry(nil, "a.PNG", "png"),
		Entry(nil, "a.jpg", "jpeg"),
		Entry(nil, "a.jpeg", "jpeg"),
		Entry(nil, "a.gif", ""),
		Entry(nil, "a", ""),
	)

	It("are registered", func() {
		Expect(backends.Names()).To(ConsistOf("svg", "png", "jpeg"))
		Expect(Must(backends.Backends.Check("jpg")).Name()).To(Equal("jpeg"))
	})

	It("reject unknown names", func() {
		ExpectError(backends.Backends.Check("gif")).To(MatchError(ContainSubstring(`unknown output format "gif" (svg, png, jpeg)`)))
	})
})

var _ = Describe("Rasterize", func() {
	BeforeEach(func() {
		if _, err := raster.Browser(); err != nil {
			Skip(err.Error())
		}
	})

	DescribeTable("renders the SVG",
		func(format, kind string, scale float64) {
			data := Must(raster.Rasterize([]byte(doc), format, scale, 90))
			img, k := Must2(image.Decode(bytes.NewReader(data)))
			Expect(k).To(Equal(kind))
			Expect(img.Bounds().Dx()).To(Equal(int(40 * scale)))
			Expect(img.Bounds().Dy()).To(Equal(int(20 * scale)))
			// red left half, white background on the right
			r, g, b, _ := color.RGBAModel.Convert(img.At(int(5*scale), int(10*scale))).RGBA()
			Expect([]uint32{r >> 8, g >> 8, b >> 8}).To(HaveExactElements(BeNumerically(">", 240), BeNumerically("<", 15), BeNumerically("<", 15)))
			r, g, b, _ = color.RGBAModel.Convert(img.At(int(35*scale), int(10*scale))).RGBA()
			Expect([]uint32{r >> 8, g >> 8, b >> 8}).To(HaveEach(BeNumerically(">", 240)))
		},
		Entry(nil, "png", "png", 1.0),
		Entry(nil, "png", "png", 2.0),
		Entry(nil, "jpeg", "jpeg", 1.0),
	)

	It("rejects invalid arguments", func() {
		ExpectError(raster.Rasterize([]byte(doc), "svg", 1, 90)).To(HaveOccurred())
		ExpectError(raster.Rasterize([]byte(doc), "jpeg", 1, 0)).To(HaveOccurred())
	})
})

var _ = Describe("Backend", func() {
	BeforeEach(func() {
		if _, err := raster.Browser(); err != nil {
			Skip(err.Error())
		}
	})

	It("renders a description via SVG", func() {
		doc := Must(pic.Parse([]byte("rect 40x20 at (20, 10) fill: red")))
		data := Must(raster.PNGBackend.Render(doc, backends.Options{Scale: 2}))
		img, k := Must2(image.Decode(bytes.NewReader(data)))
		Expect(k).To(Equal("png"))
		Expect(img.Bounds().Dx()).To(BeNumerically(">=", 80))
	})
})
