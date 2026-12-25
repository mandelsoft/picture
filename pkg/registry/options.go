package registry

import "fmt"

// Option is an option specific to a frontend or backend, given as setting
// (name and value, for example on the command line).
type Option struct {
	// Name is the name of the option, the key of its value in the settings.
	Name string
	// Usage describes the option.
	Usage string
	// Bool marks a flag without value (true if given).
	Bool bool
	// Check checks a value, nil accepts every value.
	Check func(value string) error
}

// Configurable is a frontend or backend with specific options.
type Configurable interface {
	Name() string
	// Options returns the options.
	Options() []Option
	// CheckSettings checks the combination of the option values.
	CheckSettings(settings map[string]string) error
}

// OptionsOf returns the specific options of a frontend or backend.
func OptionsOf(f any) []Option {
	if c, ok := f.(Configurable); ok {
		return c.Options()
	}
	return nil
}

// CheckSettings checks the option values of a frontend or backend (kind):
// the names, the values and their combination.
func CheckSettings(kind string, f Format, settings map[string]string) error {
	opts := map[string]Option{}
	for _, o := range OptionsOf(f) {
		opts[o.Name] = o
	}
	for n, v := range settings {
		o, ok := opts[n]
		if !ok {
			return fmt.Errorf("%s %s has no option %q", kind, f.Name(), n)
		}
		if o.Check != nil {
			if err := o.Check(v); err != nil {
				return fmt.Errorf("%s %s: option %s: %w", kind, f.Name(), n, err)
			}
		}
	}
	if c, ok := f.(Configurable); ok {
		return c.CheckSettings(settings)
	}
	return nil
}
