# Standard actions of picture; they call go:
#
#   make            build, test and generate
#   make build      build the command line tool into bin/
#   make test       run the tests (Ginkgo/Gomega suites)
#   make vet        run go vet
#   make generate   render the examples and the logo (SVG, PNG) and generate README.md (go generate)
#   make check      check the references in docsrc and that the examples in the
#                   PIC like format (examples/**/*.pic) render like their YAML version
#   make clean      remove the generated binaries
#
# PNG_SCALE sets the device scale factor of the PNGs (default 1).
# CHROME sets the browser used for the PNG conversion.

GO  ?= go
EXE := $(shell $(GO) env GOEXE)

.PHONY: all build test vet generate check clean

all: build test generate

build:
	$(GO) build -o bin/picture$(EXE) ./cmd/picture

test:
	$(GO) test ./...

vet:
	$(GO) vet -composites=false ./...

generate:
	$(GO) generate ./...

check:
	$(GO) tool mdref --headings docsrc
	$(GO) test -count=1 ./pkg/frontends/pic -args -ginkgo.focus=examples

clean:
	rm -rf bin
