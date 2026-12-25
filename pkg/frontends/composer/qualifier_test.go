package composer_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"

	. "github.com/mandelsoft/picture/pkg/frontends/composer"
)

var _ = Describe("package qualifiers", func() {
	It("maps import paths to unique prefixes", func() {
		d := New()
		Expect(d.IncludePackage("example.com/a/shapes", "shapes")).To(Equal("shapes"))
		Expect(d.IncludePackage("example.com/b/shapes", "shapes")).To(Equal("shapes2"))
		Expect(d.IncludePackage("example.com/a/shapes", "more")).To(Equal("shapes"))
		Expect(d.IncludePackage("example.com/a/shapes", "shapes")).To(Equal("shapes"))
		Expect(d.PackageQualifier("example.com/x/my-lib")).To(Equal("my_lib"))
		n, err := d.Node()
		Expect(err).NotTo(HaveOccurred())
		out, err := yaml.Marshal(n)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(out)).To(ContainSubstring("include: [{name: shapes, ref: shapes}, {name: shapes2, ref: shapes}, {name: shapes, ref: more}]"))
	})
	It("takes given prefixes", func() {
		d := New().Qualifier("example.com/b/shapes", "bs")
		Expect(d.IncludePackage("example.com/b/shapes", "shapes")).To(Equal("bs"))
		Expect(d.IncludePackage("example.com/a/shapes", "shapes")).To(Equal("shapes"))
	})
	It("reports conflicting prefixes", func() {
		d := New()
		d.IncludePackage("example.com/a/shapes", "shapes")
		d.Qualifier("example.com/b/shapes", "shapes")
		_, err := d.Node()
		Expect(err).To(MatchError(ContainSubstring(`prefix "shapes" is used for package example.com/a/shapes`)))
		d = New().Qualifier("example.com/a/shapes", "a b")
		_, err = d.Node()
		Expect(err).To(MatchError(ContainSubstring("invalid prefix")))
	})
})
