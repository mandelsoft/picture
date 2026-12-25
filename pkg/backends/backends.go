// Package backends is the registry of the backends: the output formats a
// description is rendered to. The backends register themselves in their
// init functions: a program selects the available backends by importing
// them (pkg/backends/svg, pkg/backends/raster for PNG and JPEG). Backends
// may build on other backends: the raster backends render the SVG first.
package backends

import (
	"github.com/mandelsoft/picture/pkg/registry"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Options are the options of rendering.
type Options struct {
	// Options are the options of the layout and the SVG.
	renderer.Options
	// Scale is the number of pixels per unit of raster images (default 1).
	Scale float64
	// Quality is the quality of lossy raster images (1-100, default 90).
	Quality int
	// Settings are the values of the options of the backend by option name
	// (for example given on the command line): the backend checks them
	// (see CheckSettings) and fails for unknown options and invalid values.
	Settings map[string]string
}

// Backend renders descriptions in an output format.
type Backend interface {
	// Name is the name of the format (svg, png, jpeg).
	Name() string
	// Extensions are the file extensions of the format (with dot, the
	// first one is the default).
	Extensions() []string
	// Render renders a description.
	Render(doc *spec.Document, opts Options) ([]byte, error)
}

// Backends are the registered backends.
var Backends = registry.Formats[Backend]{Kind: "output format"}

// Register registers a backend.
func Register(b Backend) { Backends.Add(b) }

// Lookup returns a backend by name or extension (without dot: jpg).
func Lookup(name string) (Backend, bool) { return Backends.Lookup(name) }

// ForFile returns the backend of a file by its extension.
func ForFile(name string) (Backend, bool) { return Backends.ForFile(name) }

// Names returns the names of the registered backends.
func Names() []string { return Backends.Keys() }

// Option is an option specific to a backend.
type Option = registry.Option

// Configurable is implemented by backends with specific options.
type Configurable interface {
	Backend
	// Options returns the options of the backend.
	Options() []Option
	// CheckSettings checks the combination of the option values.
	CheckSettings(settings map[string]string) error
}

// OptionsOf returns the specific options of a backend.
func OptionsOf(b Backend) []Option { return registry.OptionsOf(b) }

// CheckSettings checks the option values of a backend: the names, the
// values and their combination.
func CheckSettings(b Backend, settings map[string]string) error {
	return registry.CheckSettings("backend", b, settings)
}
