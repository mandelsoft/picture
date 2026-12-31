package web_test

import (
	"errors"
	"os"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/internal/web"
)

const body = "elements:\n  - {type: cloud:cloud, params: {label: URL}}\n"

var _ = Describe("render", func() {
	It("reports included descriptions given by URLs to be loaded", func() {
		_, err := web.Render([]byte("include: [cloud: ./lib/cloud.yaml]\n"+body), web.Options{Input: "yaml", Base: "https://example.org/pics/page.html"})
		var missing *web.MissingError
		Expect(errors.As(err, &missing)).To(BeTrue())
		Expect(missing.URLs).To(ConsistOf("https://example.org/pics/lib/cloud.yaml"))
		// a library by URL: its index first, if it does not exist (404) its description
		_, err = web.Render([]byte("include: [std/cloud]\n"+body), web.Options{Input: "yaml", Library: "https://example.org/lib/"})
		Expect(errors.As(err, &missing)).To(BeTrue())
		Expect(missing.URLs).To(ConsistOf("https://example.org/lib/std/cloud/piclib.versions.yaml"))
		_, err = web.Render([]byte("include: [std/cloud]\n"+body), web.Options{Input: "yaml", Library: "https://example.org/lib/", Absent: []string{"https://example.org/lib/std/cloud/piclib.versions.yaml"}})
		Expect(errors.As(err, &missing)).To(BeTrue())
		Expect(missing.URLs).To(ConsistOf("https://example.org/lib/std/cloud/piclib.yaml"))
	})

	It("renders included descriptions given by URLs like library includes", func() {
		lib := Must(os.ReadFile("../../lib/std/cloud/piclib.yaml"))
		svg := Must(web.Render([]byte("include: [cloud: ./lib/cloud.yaml]\n"+body), web.Options{Input: "yaml",
			Base:     "https://example.org/pics/page.html",
			Includes: map[string]string{"https://example.org/pics/lib/cloud.yaml": string(lib)},
		}))
		Expect(string(svg)).To(Equal(string(Must(web.Render([]byte("include: [std/cloud]\n"+body), web.Options{Input: "yaml"})))))
	})

	It("converts descriptions", func() {
		Expect(string(Must(web.Convert([]byte(body), "yaml", "json")))).To(ContainSubstring(`"type": "cloud:cloud"`))
	})
})
