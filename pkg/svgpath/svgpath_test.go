package svgpath_test

import (
	"os"
	"path/filepath"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/svgpath"
)

var _ = Describe("svgpath", func() {
	It("converts shapes, transforms, uses and clip paths", func() {
		img := Must(svgpath.Parse([]byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 100 50">
  <defs><clipPath id="c"><rect width="50" height="50"/></clipPath><path id="p" d="M0 0h10v10z"/></defs>
  <rect width="100" height="50" fill="#fc0"/>
  <g transform="translate(10 10)" style="fill:red"><circle r="5" cx="5" cy="5"/><use xlink:href="#p" x="20"/></g>
  <rect width="100" height="10" y="40" fill="blue" clip-path="url(#c)"/>
  <path d="M0 25 L100 25" stroke="green" stroke-width="2" fill="none"/>
  <text>omitted</text>
</svg>`)))
		Expect(img.ViewBox.Max.X).To(Equal(100.0))
		parts := img.Paths(img.ViewBox)
		Expect(parts).To(HaveLen(5))
		Expect(parts[0].Fill.Color).To(Equal("#ffcc00"))
		Expect(parts[1].Fill.Color).To(Equal("#ff0000"))
		// use: translated by the group and x
		Expect(parts[2].Subs[0].Start.X).To(Equal(30.0))
		// clipped to the half
		for _, p := range svgpath.Flatten(parts[3].Subs[0]) {
			Expect(p.X).To(BeNumerically("<=", 50.01))
		}
		Expect(parts[4].Stroke.Color).To(Equal("#008000"))
		Expect(parts[4].Width).To(Equal(2.0))
		// cropped to a window
		for _, p := range svgpath.Flatten(img.Paths(svgpath.Rect(25, 0, 75, 50))[0].Subs[0]) {
			Expect(p.X).To(BeNumerically(">=", 24.99))
		}
	})

	It("converts the flags of flag-icons", func() {
		files := Must(filepath.Glob("../../lib/std/flags/svg/*.svg"))
		Expect(files).To(HaveLen(197))
		total := 0
		for _, f := range files {
			img := Must(svgpath.Parse(Must(os.ReadFile(f))))
			parts := img.Paths(img.ViewBox)
			Expect(parts).NotTo(BeEmpty(), f)
			total += len(parts)
		}
		// the paths of the former converter (lib/std/flags/svg2pic.js)
		Expect(total).To(Equal(9042))
	})
})
