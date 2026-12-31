package font

import (
	"os"
	"path/filepath"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var fontDir = filepath.Join(os.Getenv("WINDIR"), "Fonts")

func requireFile(path string) {
	if _, err := os.Stat(path); err != nil {
		Skip(path + " not available")
	}
}

var _ = Describe("Built-in metrics", func() {
	It("resolves font families", func() {
		r := NewRegistry()
		res := Must(r.Resolve("Unknown, Arial", Regular))
		Expect(res.Face.Width("Hello")).To(BeNumerically("~", 2.278, 1e-9))

		res, _ = r.Resolve("Consolas", Bold)
		Expect(res.Face.Width("abc")).To(BeNumerically("~", 1.8, 1e-9))

		res, _ = r.Resolve("nothing", Regular)
		Expect(res.Face).To(BeIdenticalTo(builtinHelvetica[Regular]))
	})

	// the built-in metrics are compared with metric compatible font files,
	// if available
	DescribeTable("match metric compatible font files",
		func(file string, builtin func() *Builtin) {
			path := filepath.Join(fontDir, file)
			requireFile(path)
			f := &File{Path: path}
			Expect(f.Load()).To(Succeed())
			b := builtin()
			for r := rune(32); r <= 126; r++ {
				Expect(f.Width(string(r))*1000).To(BeNumerically("~", float64(b.rune(r)), 2), "%s: %q", file, r)
			}
		},
		Entry(nil, "arial.ttf", func() *Builtin { return builtinHelvetica[Regular] }),
		Entry(nil, "arialbd.ttf", func() *Builtin { return builtinHelvetica[Bold] }),
		Entry(nil, "ariali.ttf", func() *Builtin { return builtinHelvetica[Italic] }),
		Entry(nil, "times.ttf", func() *Builtin { return builtinTimes[Regular] }),
		Entry(nil, "timesbd.ttf", func() *Builtin { return builtinTimes[Bold] }),
		Entry(nil, "timesi.ttf", func() *Builtin { return builtinTimes[Italic] }),
		Entry(nil, "timesbi.ttf", func() *Builtin { return builtinTimes[BoldItalic] }),
		Entry(nil, "cour.ttf", func() *Builtin { return builtinCourier[Regular] }),
	)
})

var _ = Describe("Font files", func() {
	It("uses a file face with synthetic bold", func() {
		path := filepath.Join(fontDir, "georgia.ttf")
		requireFile(path)
		r := NewRegistry()
		Expect(r.Add("Georgia", Regular, path)).To(Succeed())
		res := Must(r.Resolve("'Georgia', serif", Bold))
		Expect(res.File).NotTo(BeNil())
		Expect(res.SyntheticBold).To(BeTrue())
		Expect(res.Face.Width("Hello")).To(BeNumerically(">", 2))
		Expect(res.Face.Width("Hello")).To(BeNumerically("<", 3))

		d := Must(res.File.Outline("Hi", 10, 0, 0))
		Expect(len(d)).To(BeNumerically(">=", 20))
		Expect(d).To(HavePrefix("M"))
	})

	It("scans system font directories", func() {
		requireFile(filepath.Join(fontDir, "georgia.ttf"))
		r := NewRegistry()
		r.AddDirs(fontDir)
		res := Must(r.Resolve("Georgia", BoldItalic))
		Expect(res.File).NotTo(BeNil())
		Expect(res.File.Style).To(Equal(BoldItalic))
	})
})

var _ = Describe("widths of the built-in fonts beyond ASCII", func() {
	It("takes them from the metric compatible fonts", func() {
		h := builtinHelvetica[Regular]
		Expect(h.Width("→")).To(BeNumerically("~", 1.0, 1e-9))
		Expect(h.Width("α")).To(BeNumerically("~", 0.578, 0.01))
		Expect(h.Width("é")).To(BeNumerically("~", 0.556, 1e-9))
		Expect(builtinCourier[Bold].Width("→")).To(BeNumerically("~", 0.6, 1e-9))
	})
})
