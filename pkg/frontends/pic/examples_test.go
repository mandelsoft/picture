package pic_test

import (
	yamlfe "github.com/mandelsoft/picture/pkg/frontends/yaml"
	"os"
	"path/filepath"
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/frontends/pic"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

// The examples written in the PIC like format (examples/**/*.pic) must
// render the same SVG as the YAML description with the same name (for the
// examples written by hand in examples/pic: in examples).
var _ = Describe("examples", func() {
	var files []string
	for _, p := range []string{"../../../examples/*.pic", "../../../examples/*/*.pic"} {
		m, _ := filepath.Glob(p)
		files = append(files, m...)
	}

	It("has examples", func() {
		Expect(files).NotTo(BeEmpty())
	})

	for _, f := range files {
		yml := strings.TrimSuffix(f, pic.Extension) + ".yaml"
		if filepath.Base(filepath.Dir(f)) == "pic" {
			yml = filepath.Join(filepath.Dir(filepath.Dir(f)), filepath.Base(yml))
		}
		if _, err := os.Stat(yml); err != nil {
			continue
		}
		It("renders "+strings.TrimPrefix(filepath.ToSlash(f), "../../../")+" like its YAML version", func() {
			opts := renderer.Options{BaseDir: filepath.Dir(f)}
			src := Must(os.ReadFile(f))
			doc, err := pic.Parse(src)
			if err != nil {
				spec.SetFile(err, f)
			}
			Expect(err).NotTo(HaveOccurred())
			svg := Must(renderer.Render(doc, opts))

			ysrc := Must(os.ReadFile(yml))
			ysvg := Must(yamlfe.Render(ysrc, opts))
			Expect(string(svg)).To(Equal(string(ysvg)))
		})
	}
})
