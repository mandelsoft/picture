// Package registry provides registries of named entries, filled typically
// in init functions so that they can be extended by other packages: the
// element types of package composer, the frontends and the backends.
package registry

import (
	"sync"
)

// Registry is a registry of named entries, safe for concurrent use. The
// entries are typically registered in init functions, so the registry can
// be extended by other packages.
type Registry[K comparable, V any] struct {
	lock    sync.RWMutex
	entries map[K]V
	order   []K
}

// Register registers an entry, replacing an entry with the same key.
func (r *Registry[K, V]) Register(key K, v V) {
	r.lock.Lock()
	defer r.lock.Unlock()
	if r.entries == nil {
		r.entries = map[K]V{}
	}
	if _, ok := r.entries[key]; !ok {
		r.order = append(r.order, key)
	}
	r.entries[key] = v
}

// Get returns the entry for a key.
func (r *Registry[K, V]) Get(key K) (V, bool) {
	r.lock.RLock()
	defer r.lock.RUnlock()
	v, ok := r.entries[key]
	return v, ok
}

// Keys returns the keys in the order of their registration.
func (r *Registry[K, V]) Keys() []K {
	r.lock.RLock()
	defer r.lock.RUnlock()
	return append([]K(nil), r.order...)
}

// Find returns the first entry (in the order of registration) matching a
// condition.
func (r *Registry[K, V]) Find(match func(K, V) bool) (K, V, bool) {
	r.lock.RLock()
	defer r.lock.RUnlock()
	for _, k := range r.order {
		if v := r.entries[k]; match(k, v) {
			return k, v, true
		}
	}
	var k K
	var v V
	return k, v, false
}
