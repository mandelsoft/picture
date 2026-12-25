package registry

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Format is an entry of a registry of formats: it has a name and the file
// extensions of the format (with dot, the first one is the default).
type Format interface {
	Name() string
	Extensions() []string
}

// Formats is a registry of formats, looked up by name, by extension or by
// file name.
type Formats[T Format] struct {
	Registry[string, T]
	// Kind is the kind of the formats for error messages (frontend,
	// backend).
	Kind string
}

// Add registers a format under its name.
func (r *Formats[T]) Add(f T) {
	r.Register(strings.ToLower(f.Name()), f)
}

// Lookup returns a format by its name or one of its extensions (without
// dot, jpg for jpeg), case ignored.
func (r *Formats[T]) Lookup(name string) (T, bool) {
	name = strings.ToLower(name)
	if f, ok := r.Get(name); ok {
		return f, true
	}
	_, f, ok := r.Find(func(_ string, f T) bool {
		for _, e := range f.Extensions() {
			if strings.TrimPrefix(strings.ToLower(e), ".") == name {
				return true
			}
		}
		return false
	})
	return f, ok
}

// Check returns a format by name, or an error naming the valid names.
func (r *Formats[T]) Check(name string) (T, error) {
	f, ok := r.Lookup(name)
	if !ok {
		return f, fmt.Errorf("unknown %s %q (%s)", r.Kind, name, strings.Join(r.Keys(), ", "))
	}
	return f, nil
}

// ForFile returns the format of a file by its extension.
func (r *Formats[T]) ForFile(name string) (T, bool) {
	ext := filepath.Ext(name)
	if ext == "" {
		var f T
		return f, false
	}
	return r.Lookup(ext[1:])
}

// Ext returns the default extension of a format.
func Ext(f Format) string {
	if e := f.Extensions(); len(e) > 0 {
		return e[0]
	}
	return "." + f.Name()
}
