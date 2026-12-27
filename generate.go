// Package picture is the root of the picture module: the command line tool
// is in cmd/picture, the renderer in pkg/renderer, the frontends in
// pkg/frontends, the backends in pkg/backends.
//
// go generate renders the examples and the logo (SVG and PNG, see
// hack/generate), translates them into Go programs using package composer
// (next to the descriptions, see hack/yaml2go; the test of
// internal/descriptions checks that they and the conversions between the
// formats render the same SVG files) and generates README.md from
// docsrc/README.md.
package picture

//go:generate go run ./hack/generate
//go:generate go run ./hack/lib2go
//go:generate go run ./hack/yaml2go
//go:generate go tool mdref --keep-anchors --skip-source docsrc .
