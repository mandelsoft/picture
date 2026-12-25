// Package svg is the SVG backend: it renders descriptions with package
// renderer. It registers itself as backend svg.
package svg

import (
	"github.com/mandelsoft/picture/pkg/backends"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Name is the name of the backend.
const Name = "svg"

// Backend is the SVG backend.
var Backend backends.Backend = backend{}

func init() { backends.Register(Backend) }

type backend struct{}

func (backend) Name() string         { return Name }
func (backend) Extensions() []string { return []string{".svg"} }

func (b backend) Render(doc *spec.Document, opts backends.Options) ([]byte, error) {
	if err := backends.CheckSettings(b, opts.Settings); err != nil {
		return nil, err
	}
	return Render(doc, opts)
}

// Render renders a description to SVG, for other backends building on the
// SVG (their settings are not checked).
func Render(doc *spec.Document, opts backends.Options) ([]byte, error) {
	return renderer.Render(doc, opts.Options)
}
