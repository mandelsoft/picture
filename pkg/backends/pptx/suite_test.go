package pptx

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPPTX(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "pptx backend")
}
