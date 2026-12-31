// Package lib holds the standard library of picture descriptions in std:
// one directory per library (a component or a set of related definitions)
// with the description std/<name>/piclib.yaml (with its name std/<name>
// and its version) and its documentation std/<name>/README.md; further
// files of a library are helper files of it. It is not embedded into the
// programs: descriptions include its libraries by name (include:
// [std/cloud], used as cloud:cloud) from PICTURE_STDLIB (a copy of this
// directory, default https://mandelsoft.github.io/picture/lib/), the
// browser version from lib/ relative to the page (see spec.LibraryURL).
// The package offers the lookup of libraries in a search root.
package lib

import (
	"errors"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// File is the base name of the description of a library, Index the name
// of the index of its versions.
const (
	File  = "piclib"
	Index = "piclib.versions.yaml"
)

// Extensions are the extensions of the description of a library, in the
// order they are tried.
var Extensions = []string{".yaml", ".pic", ".json"}

// Find returns the path of the description of the library name (like
// cloud or team/shapes) in a search root: the first existing file
// <name>/piclib<ext>.
func Find(fsys fs.FS, name string) (string, bool) {
	for _, ext := range Extensions {
		p := path.Join(name, File+ext)
		if _, err := fs.Stat(fsys, p); err == nil {
			return p, true
		} else if !errors.Is(err, fs.ErrNotExist) {
			return p, true // reported when it is read
		}
	}
	return "", false
}

// isLibrary reports whether the directory dir is a library: with an index
// or a description piclib.*.
func isLibrary(fsys fs.FS, dir string) bool {
	if _, err := fs.Stat(fsys, path.Join(dir, Index)); err == nil {
		return true
	}
	_, ok := Find(fsys, dir)
	return ok
}

// Names returns the names of the libraries of a search root (sorted),
// those in subdirectories with / (team/shapes).
func Names(fsys fs.FS) []string {
	var res []string
	var walk func(dir string)
	walk = func(dir string) {
		entries, _ := fs.ReadDir(fsys, dir)
		for _, e := range entries {
			n := e.Name()
			if !e.IsDir() || strings.HasPrefix(n, ".") {
				continue
			}
			p := n
			if dir != "." {
				p = path.Join(dir, n)
			}
			if isLibrary(fsys, p) {
				res = append(res, p)
			}
			walk(p)
		}
	}
	walk(".")
	sort.Strings(res)
	return res
}
