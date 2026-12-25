package color

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Parse", func() {
	DescribeTable("valid colors",
		func(s string, exp Color) {
			Expect(Parse(s)).To(Equal(exp))
		},
		Entry(nil, "red", Color{R: 255, A: 1}),
		Entry(nil, "CornflowerBlue", Color{R: 0x64, G: 0x95, B: 0xed, A: 1}),
		Entry(nil, "light-gray", Color{R: 0xd3, G: 0xd3, B: 0xd3, A: 1}),
		Entry(nil, "#abc", Color{R: 0xaa, G: 0xbb, B: 0xcc, A: 1}),
		Entry(nil, "#11223380", Color{R: 0x11, G: 0x22, B: 0x33, A: 128.0 / 255}),
		Entry(nil, "rgb(1, 2, 3)", Color{R: 1, G: 2, B: 3, A: 1}),
		Entry(nil, "rgba(255,0,0,0.25)", Color{R: 255, A: 0.25}),
		Entry(nil, "rgb(100%, 0%, 50%)", Color{R: 255, B: 128, A: 1}),
		Entry(nil, "none", Color{None: true}),
	)

	DescribeTable("invalid colors",
		func(s string) {
			ExpectError(Parse(s)).To(HaveOccurred())
		},
		Entry(nil, ""),
		Entry(nil, "nocolor"),
		Entry(nil, "#12"),
		Entry(nil, "rgb(1,2)"),
		Entry(nil, "rgba(1,2,3,2)"),
	)
})
