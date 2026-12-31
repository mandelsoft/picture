package renderer

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/internal/urlload"
	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("Images given by URLs", func() {
	var loaded []string
	BeforeEach(func() {
		loaded = nil
		spec.URLLoader = func(u string) ([]byte, error) {
			loaded = append(loaded, u)
			return urlload.Placeholder(u)
		}
		DeferCleanup(func() { spec.URLLoader = urlload.Placeholder })
	})

	It("are loaded when rendered, not by the definitions of components", func() {
		Must(renderYAML([]byte("include: [{name: flags, ref: std/flags}]\nelements: [{type: flags:germany}]\n"), Options{}))
		Expect(loaded).To(BeEmpty())
		svg := Must(renderYAML([]byte("elements: [{type: image, src: 'https://example.org/a.svg'}, {type: image, src: 'https://example.org/b.svg'}]\n"), Options{}))
		Expect(loaded).To(ConsistOf("https://example.org/a.svg", "https://example.org/b.svg"))
		Expect(strings.Count(string(svg), "data:image/svg+xml;base64,")).To(Equal(2))
	})

	It("are relative to the description naming them (also a library entry)", func() {
		// the library directory: lib/std/flags/svg/<iso>.svg
		svg := Must(renderYAML([]byte("include: [{name: flags, ref: std/flags}]\nelements: [{type: flags:icon, params: {code: FR, vector: false}}, {type: flags:icon, params: {code: germany, square: true, vector: false}}]\n"), Options{}))
		Expect(loaded).To(BeEmpty())
		Expect(strings.Count(string(svg), "data:image/svg+xml;base64,")).To(Equal(2))
		// as paths (default)
		svg = Must(renderYAML([]byte("include: [{name: flags, ref: std/flags}]\nelements: [{type: flags:icon, params: {code: FR}}]\n"), Options{}))
		Expect(string(svg)).NotTo(ContainSubstring("<image"))
		Expect(strings.Count(string(svg), "<path")).To(BeNumerically(">=", 3))
		// a library given by URL: the images are loaded relative to it
		oldDirs, oldURL := spec.LibraryDirs, spec.LibraryURL
		DeferCleanup(func() { spec.LibraryDirs, spec.LibraryURL = oldDirs, oldURL })
		spec.LibraryDirs, spec.LibraryURL = nil, "https://example.org/lib/"
		spec.URLLoader = func(u string) ([]byte, error) {
			loaded = append(loaded, u)
			if p, ok := strings.CutPrefix(u, "https://example.org/lib/"); ok && strings.HasSuffix(p, ".yaml") {
				return os.ReadFile(filepath.Join("../../lib", p))
			}
			return urlload.Placeholder(u)
		}
		Must(renderYAML([]byte("include: [{name: flags, ref: std/flags}]\nelements: [{type: flags:icon, params: {code: FR}}]\n"), Options{}))
		// the index of a library first (not there), then its description
		Expect(loaded).To(ConsistOf("https://example.org/lib/std/flags/piclib.versions.yaml", "https://example.org/lib/std/flags/piclib.yaml",
			"https://example.org/lib/std/flag/piclib.versions.yaml", "https://example.org/lib/std/flag/piclib.yaml", "https://example.org/lib/std/flags/svg/fr.svg"))
	})

	It("report errors of the loader", func() {
		_, err := renderYAML([]byte("elements: [{type: image, src: 'https://example.org/x.png'}]\n"), Options{})
		Expect(err).To(MatchError(ContainSubstring("no network in tests")))
	})
})

var _ = Describe("Paths of several parts", func() {
	It("are filled by a rule", func() {
		svg := string(Must(renderYAML([]byte("elements: [{type: path, path: 'M 0 0 L 40 0 L 40 40 L 0 40 Z M 10 10 L 30 10 L 30 30 L 10 30 Z', fill: {color: red, rule: evenodd}}]\n"), Options{})))
		Expect(svg).To(ContainSubstring(`fill-rule="evenodd"`))
		_, err := renderYAML([]byte("elements: [{type: box, fill: {color: red, rule: odd}}]\n"), Options{})
		Expect(err).To(MatchError(ContainSubstring("invalid rule")))
	})

	It("keep their parts when warped", func() {
		svg := string(Must(renderYAML([]byte(`elements:
  - type: path
    path: 'M 0 0 L 40 0 L 40 40 L 0 40 Z M 60 0 L 100 0 L 100 40 L 60 40 Z'
    fill: red
    warp: {points: [[0, 0], [50, 10], [100, 0]], route: curved}
`), Options{})))
		i := strings.Index(svg, `fill="#ff0000"`)
		Expect(i).To(BeNumerically(">", 0))
		d := svg[strings.LastIndex(svg[:i], `d="`):i]
		Expect(strings.Count(d, "M ")).To(Equal(2))
		Expect(strings.Count(d, "Z")).To(Equal(2))
	})
})
