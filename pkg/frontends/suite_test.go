package frontends_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestFrontends(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "frontends")
}
