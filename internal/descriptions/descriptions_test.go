package descriptions_test

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/internal/descriptions"
	"github.com/mandelsoft/picture/pkg/frontends/pic"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"

	// the Go programs of the descriptions
	_ "github.com/mandelsoft/picture/examples"
	_ "github.com/mandelsoft/picture/examples/elements"
	_ "github.com/mandelsoft/picture/examples/lib"
	_ "github.com/mandelsoft/picture/logo"
)

// root is the module root: the directories are relative to it.
const root = "../.."

// dirs are the directories with descriptions.
var dirs = []string{"examples", "examples/elements", "logo"}

func TestSuite(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Descriptions Suite")
}

var _ = Describe("descriptions", func() {
	for _, dir := range dirs {
		Context(dir, func() {
			Check(dir)
		})
	}
})

// Check defines the specs for the descriptions of a directory: for every
// YAML description (file.yaml with file.svg) its Go program and the
// conversions between the formats must render the SVG file; for every
// description in the PIC like format (file.pic) its conversion to YAML and
// back.
func Check(dir string) {
	files := Must(filepath.Glob(filepath.Join(root, dir, "*.yaml")))
	It("has descriptions", func() {
		Expect(files).NotTo(BeEmpty())
	})
	for _, f := range files {
		file := path.Join(dir, filepath.Base(f))
		base := strings.TrimSuffix(f, ".yaml")
		opts := renderer.Options{BaseDir: filepath.Dir(f)}
		expected := func() string { return string(Must(os.ReadFile(base + ".svg"))) }

		Context(file, func() {
			It("is rendered by its Go program "+descriptions.FuncName(file), func() {
				compose, ok := descriptions.Lookup(file)
				Expect(ok).To(BeTrue(), "no Go program registered: run go generate (hack/yaml2go)")
				Expect(string(Must(compose().Render(opts)))).To(Equal(expected()))
			})

			It("is rendered after the conversion to PIC", func() {
				src := Must(pic.FromYAMLText(Must(os.ReadFile(f))))
				Expect(string(render(src, opts))).To(Equal(expected()), string(src))
			})

			It("is rendered after the conversion of its Go program to PIC", func() {
				compose, ok := descriptions.Lookup(file)
				Expect(ok).To(BeTrue())
				src := Must(compose().PIC())
				Expect(string(render(src, opts))).To(Equal(expected()), string(src))
			})
		})
	}

	pics := Must(filepath.Glob(filepath.Join(root, dir, "*.pic")))
	for _, f := range pics {
		file := path.Join(dir, filepath.Base(f))
		opts := renderer.Options{BaseDir: filepath.Dir(f)}
		It(file+" is rendered after the conversion to YAML and back to PIC", func() {
			expected := Must(os.ReadFile(strings.TrimSuffix(f, ".pic") + ".svg"))
			n := Must(pic.ToYAML(Must(os.ReadFile(f))))
			src := Must(pic.FromYAML(n))
			Expect(string(render(src, opts))).To(Equal(string(expected)), string(src))
		})
	}
}

func render(src []byte, opts renderer.Options) []byte {
	doc, err := pic.Parse(src)
	if err != nil {
		spec.SetFile(err, "converted.pic")
	}
	ExpectWithOffset(1, err).To(Succeed(), string(src))
	return MustWithOffset(1, R(renderer.Render(doc, opts)))
}
