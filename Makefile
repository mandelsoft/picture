# Standard actions of picture; they call go:
#
#   make            build, test and generate
#   make build      build the command line tool into bin/
#   make test       run the tests (Ginkgo/Gomega suites)
#   make vet        run go vet
#   make generate   render the examples and the logo (SVG, PNG) and generate README.md (go generate)
#   make check      check the references in docsrc and that the examples in the
#                   PIC like format (examples/**/*.pic) render like their YAML version
#   make web        build the browser version into gen/web (WebAssembly, pages,
#                   library; open gen/web/index.html or gen/web/editor.html)
#   make web-test   check the browser version with Node (after make web)
#   make clean      remove the generated binaries and gen
#
# PNG_SCALE sets the device scale factor of the PNGs (default 1).
# CHROME sets the browser used for the PNG conversion.

GO  ?= go
EXE := $(shell $(GO) env GOEXE)

.PHONY: all build test vet generate check web web-test serve clean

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
	$(GO) tool mdref --keep-anchors docsrc
	$(GO) test -count=1 ./pkg/frontends/pic -args -ginkgo.focus=examples

web:
	$(GO) run ./hack/web

# serve the web pages at http://localhost:8080/ (the library is loaded by URL)
serve: web
	$(GO) run ./hack/serve

web-test: web
	node web/test/render.test.js

clean:
	rm -rf bin gen
