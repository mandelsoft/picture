package composer

import "github.com/mandelsoft/picture/pkg/registry"

// Registry is a registry of named entries (see package registry).
type Registry[K comparable, V any] = registry.Registry[K, V]
