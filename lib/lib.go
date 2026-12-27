// Package lib is the library of picture descriptions: one directory per
// entry (a component or a set of related definitions) with the description
// <name>/<name>.yaml and its documentation <name>/README.md; further
// descriptions of an entry are <name>/<part>.yaml (flags/icons). It is not
// embedded into the programs: descriptions include its entries by name
// (include: [cloud]) from the directories or URLs of PICTURE_LIB (a copy of
// this directory, or https://mandelsoft.github.io/picture/lib/), the
// browser version from lib/ relative to the page (see spec.LibraryURL).
// The package offers the lookup of entries in library directories, where
// an entry is <name>.<ext> or <name>/<name>.<ext>.
package lib

import (
	"errors"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// Find returns the path of the entry name in a library directory: the
// first existing file <name><ext> or <name>/<name><ext> for the given
// extensions.
func Find(fsys fs.FS, name string, exts ...string) (string, bool) {
	for _, ext := range exts {
		for _, p := range []string{name + ext, path.Join(name, name+ext)} {
			if _, err := fs.Stat(fsys, p); err == nil {
				return p, true
			} else if !errors.Is(err, fs.ErrNotExist) {
				return p, true // reported when it is read
			}
		}
	}
	return "", false
}

// Names returns the names of the entries of a library directory with one
// of the given extensions (sorted).
func Names(fsys fs.FS, exts ...string) []string {
	entries, _ := fs.ReadDir(fsys, ".")
	var res []string
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() {
			if _, ok := Find(fsys, n, exts...); ok && !strings.HasPrefix(n, ".") {
				res = append(res, n)
			}
			continue
		}
		for _, ext := range exts {
			if strings.HasSuffix(n, ext) {
				res = append(res, strings.TrimSuffix(n, ext))
				break
			}
		}
	}
	sort.Strings(res)
	return res
}
