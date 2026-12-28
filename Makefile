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

.PHONY: all build test vet generate check web web-test serve edit goland clean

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
	$(GO) test -count=1 -run TestExamplesInDocs ./hack/generate

web:
	$(GO) run ./hack/web

# serve the web pages at http://localhost:8080/ (the library is loaded by URL)
serve: web
	$(GO) run ./hack/serve

# edit a local description file in the browser: make edit FILE=diagram.yaml
# (saves into the file, opens the other files of its directory)
edit: web
	$(GO) run ./hack/serve -edit $(FILE)

# the GoLand plugin (ide/goland/build/distributions), see ide/goland/README.md;
# Gradle needs a JDK 17 or later: by default the runtime of the GoLand given
# by localPlatform in ide/goland/gradle.properties, else JAVA_HOME, or
# make goland JDK=<dir>
GOLAND_HOME ?= $(shell sed -n s/^localPlatform=//p ide/goland/gradle.properties)
JDK ?= $(shell test -x "$(GOLAND_HOME)/jbr/bin/java" -o -x "$(GOLAND_HOME)/jbr/bin/java.exe" && echo "$(GOLAND_HOME)/jbr")
goland: web
	cd ide/goland && $(if $(JDK),JAVA_HOME="$(JDK)" )./gradlew buildPlugin

web-test: web
	node web/test/render.test.js

clean:
	rm -rf bin gen
