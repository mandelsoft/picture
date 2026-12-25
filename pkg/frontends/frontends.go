// Package frontends is the registry of the frontends: the text formats of
// descriptions. A frontend translates a description into its YAML
// representation (the model of package spec) and writes a description
// given by its YAML representation in its format, so descriptions can be
// converted between all registered formats. The frontends register
// themselves in their init functions: a program selects the available
// frontends by importing them (pkg/frontends/yaml, pkg/frontends/pic).
//
// Package composer (pkg/frontends/composer) is the Go frontend: it composes
// descriptions in Go and is not registered.
package frontends

import (
	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/registry"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Frontend is a text format of descriptions.
type Frontend interface {
	// Name is the name of the format (yaml, pic).
	Name() string
	// Extensions are the file extensions of the format (with dot, the
	// first one is the default).
	Extensions() []string
	// Parse parses a description into the model.
	Parse(src []byte) (*spec.Document, error)
	// ToYAML translates a description into its YAML representation (the
	// mapping of the document).
	ToYAML(src []byte) (*yaml.Node, error)
	// FromYAML writes a description given by its YAML representation in
	// the format.
	FromYAML(n *yaml.Node) ([]byte, error)
}

// Frontends are the registered frontends.
var Frontends = registry.Formats[Frontend]{Kind: "input format"}

// Register registers a frontend.
func Register(f Frontend) { Frontends.Add(f) }

// Lookup returns a frontend by name or extension (without dot).
func Lookup(name string) (Frontend, bool) { return Frontends.Lookup(name) }

// ForFile returns the frontend of a file by its extension.
func ForFile(name string) (Frontend, bool) { return Frontends.ForFile(name) }

// Names returns the names of the registered frontends.
func Names() []string { return Frontends.Keys() }

// Convert converts a description from one format into another.
func Convert(src []byte, from, to Frontend) ([]byte, error) {
	n, err := from.ToYAML(src)
	if err != nil {
		return nil, err
	}
	return to.FromYAML(n)
}

// Option is an option specific to a frontend.
type Option = registry.Option

// Configurable is implemented by frontends with specific options.
type Configurable interface {
	Frontend
	Options() []Option
	// CheckSettings checks the combination of the option values.
	CheckSettings(settings map[string]string) error
	// ToYAMLWith translates a description with option values.
	ToYAMLWith(src []byte, settings map[string]string) (*yaml.Node, error)
}

// OptionsOf returns the specific options of a frontend.
func OptionsOf(f Frontend) []Option { return registry.OptionsOf(f) }

// CheckSettings checks the option values of a frontend: the names, the
// values and their combination.
func CheckSettings(f Frontend, settings map[string]string) error {
	return registry.CheckSettings("frontend", f, settings)
}

// ToYAML translates a description with the option values of the frontend
// into its YAML representation.
func ToYAML(f Frontend, src []byte, settings map[string]string) (*yaml.Node, error) {
	if err := CheckSettings(f, settings); err != nil {
		return nil, err
	}
	if c, ok := f.(Configurable); ok {
		return c.ToYAMLWith(src, settings)
	}
	return f.ToYAML(src)
}

// Parse parses a description with the option values of the frontend.
func Parse(f Frontend, src []byte, settings map[string]string) (*spec.Document, error) {
	if len(settings) == 0 {
		if _, ok := f.(Configurable); !ok {
			return f.Parse(src)
		}
	}
	n, err := ToYAML(f, src, settings)
	if err != nil {
		return nil, err
	}
	return spec.ParseNode(n)
}

// ConvertWith converts a description with the option values of the
// source frontend.
func ConvertWith(src []byte, from Frontend, settings map[string]string, to Frontend) ([]byte, error) {
	n, err := ToYAML(from, src, settings)
	if err != nil {
		return nil, err
	}
	return to.FromYAML(n)
}
