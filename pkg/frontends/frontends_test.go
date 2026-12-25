package frontends_test

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/frontends"
	"github.com/mandelsoft/picture/pkg/frontends/pic"
	"github.com/mandelsoft/picture/pkg/frontends/yaml"
)

var _ = Describe("frontends", func() {
	It("are registered", func() {
		Expect(frontends.Names()).To(ConsistOf("yaml", "pic"))
		Expect(Must(frontends.Frontends.Check("yml"))).To(Equal(yaml.Frontend))
		ExpectError(frontends.Frontends.Check("txt")).To(MatchError(`unknown input format "txt" (pic, yaml)`))
	})

	DescribeTable("are taken from file names",
		func(name string, f frontends.Frontend) {
			got, ok := frontends.ForFile(name)
			Expect(ok).To(Equal(f != nil))
			if f != nil {
				Expect(got).To(Equal(f))
			}
		},
		Entry(nil, "a.yaml", yaml.Frontend),
		Entry(nil, "a.yml", yaml.Frontend),
		Entry(nil, "a.pic", pic.Frontend),
		Entry(nil, "a.svg", nil),
	)

	It("convert between the formats", func() {
		src := Must(frontends.Convert([]byte("elements:\n  - {name: a, type: box, text: A}\n"), yaml.Frontend, pic.Frontend))
		Expect(string(src)).To(Equal("a: box \"A\"\n"))
		Expect(string(Must(frontends.Convert(src, pic.Frontend, yaml.Frontend)))).To(Equal("elements:\n  - name: a\n    type: box\n    text: A\n"))
		Expect(Must(pic.Frontend.Parse(src)).Elements).To(HaveLen(1))
	})
})
