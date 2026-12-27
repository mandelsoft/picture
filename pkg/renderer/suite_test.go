package renderer

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/internal/urlload"
	"github.com/mandelsoft/picture/pkg/spec"
)

func TestSuite(t *testing.T) {
	// images given by URLs (library flags) without network
	spec.URLLoader = urlload.Placeholder
	RegisterFailHandler(Fail)
	RunSpecs(t, "Picture Suite")
}
