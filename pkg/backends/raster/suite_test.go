package raster_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRaster(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "raster backend")
}
