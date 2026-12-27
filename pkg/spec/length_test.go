package spec

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
)

var _ = Describe("lengths", func() {
	It("parses absolute and relative lengths", func() {
		var l Length
		Expect(yaml.Unmarshal([]byte(`5`), &l)).To(Succeed())
		Expect(l).To(Equal(Absolute(5)))
		Expect(yaml.Unmarshal([]byte(`"30%"`), &l)).To(Succeed())
		Expect(l).To(Equal(Percent(30)))
		Expect(l.Apply(20)).To(BeNumerically("~", 6, 1e-9))
		Expect(LengthOf(nil, 4, 20)).To(Equal(4.0))
		Expect(yaml.Unmarshal([]byte(`x`), &l)).To(MatchError(ContainSubstring("percentage like 30%")))
	})

	It("writes the number or the percentage", func() {
		b, err := yaml.Marshal(map[string]Length{"a": Absolute(2.5), "b": Percent(30)})
		Expect(err).To(Succeed())
		Expect(string(b)).To(Equal("a: 2.5\nb: 30%\n"))
		j, err := json.Marshal([]Length{Absolute(2), Percent(50)})
		Expect(err).To(Succeed())
		Expect(string(j)).To(Equal(`[2,"50%"]`))
		var r []Length
		Expect(json.Unmarshal(j, &r)).To(Succeed())
		Expect(r).To(Equal([]Length{Absolute(2), Percent(50)}))
	})
})
