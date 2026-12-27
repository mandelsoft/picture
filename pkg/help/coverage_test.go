package help_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/help"
	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("help coverage", func() {
	It("has a term with an anchor for every element type", func() {
		x := help.Get()
		var missing []string
		for _, t := range spec.ElementTypes {
			ok := false
			for _, term := range x.Terms[t] {
				if term.Anchor != "" {
					ok = true
				}
			}
			if !ok {
				missing = append(missing, t)
			}
		}
		Expect(missing).To(BeEmpty())
	})

	It("describes the fields of the element types", func() {
		x := help.Get()
		var missing []string
		for _, f := range []string{"children", "edges", "nodes", "groups", "lanes", "points", "route", "labels", "upright"} {
			if len(x.Fields[f]) == 0 || len(x.Terms[f]) == 0 {
				missing = append(missing, f)
			}
		}
		Expect(missing).To(BeEmpty())
	})
})
