package renderer

import (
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
		Must(renderYAML([]byte("include: [{name: flags, ref: flags}]\nelements: [{type: flags:germany}]\n"), Options{}))
		Expect(loaded).To(BeEmpty())
		svg := Must(renderYAML([]byte("include: [{name: flags, ref: flags}]\nelements: [{type: flags:icon, params: {code: FR}}, {type: flags:icon, params: {code: germany, square: true}}]\n"), Options{}))
		Expect(loaded).To(ConsistOf(
			"https://cdn.jsdelivr.net/npm/flag-icons@7.10.0/flags/4x3/fr.svg",
			"https://cdn.jsdelivr.net/npm/flag-icons@7.10.0/flags/1x1/de.svg"))
		Expect(strings.Count(string(svg), "data:image/svg+xml;base64,")).To(Equal(2))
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
