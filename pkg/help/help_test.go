package help_test

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/help"
	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("help", func() {
	It("knows all element types", func() {
		h := help.Get()
		for _, t := range spec.ElementTypes {
			Expect(h.Terms).To(HaveKey(t), t)
		}
		Expect(h.Examples).To(HaveKey("rect"))
	})

	It("describes element types with example", func() {
		t := Must(help.Text("rect"))
		Expect(t).To(ContainSubstring("rect: element type"))
		Expect(t).To(ContainSubstring("README.md#rectangle"))
		Expect(t).To(ContainSubstring("Example (examples/elements/rect.yaml)"))
	})

	It("lists the element types, the functions and the fields of a type", func() {
		Expect(Must(help.Text("elements"))).To(ContainSubstring("  rect "))
		Expect(Must(help.Text("functions"))).To(ContainSubstring("between"))
		Expect(Must(help.Text("stroke"))).To(ContainSubstring("dash"))
	})

	It("describes fields of a type", func() {
		Expect(Must(help.Text("element/type"))).To(ContainSubstring("element type"))
		Expect(Must(help.Text("stroke/bitmap"))).To(ContainSubstring("paint the stroke like a fill"))
		ExpectError(help.Text("stroke/nothing")).To(MatchError(ContainSubstring(`no field "nothing" of type "stroke"`)))
	})

	It("describes values", func() {
		Expect(Must(help.Text("manhattan"))).To(ContainSubstring("route:"))
		ExpectError(help.Text("xyzzy")).To(MatchError(ContainSubstring(`no help for "xyzzy"`)))
	})
})
