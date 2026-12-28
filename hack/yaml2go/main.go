// Command yaml2go translates the examples (examples/*.yaml,
// examples/*/*.yaml) and the logo (logo/*.yaml) into Go programs using
// package composer. The programs are put next to the descriptions (every
// directory is a Go package); each one registers itself in package
// internal/descriptions under the name of its function, derived from the
// file name (table.yaml: Table). The test of internal/descriptions checks
// them and the conversions between the formats.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mandelsoft/picture/internal/descriptions"
	"github.com/mandelsoft/picture/internal/gogen"
	"github.com/mandelsoft/picture/pkg/spec"
)

var patterns = []string{"examples/*.yaml", "examples/*/*.yaml", "logo/*.yaml"}

func main() {
	// the library of the repository (run in its root)
	spec.LibraryDirs = append(spec.LibraryDirs, "lib")
	var files []string
	for _, p := range patterns {
		m, err := filepath.Glob(p)
		if err != nil {
			fail(err)
		}
		files = append(files, m...)
	}
	sort.Strings(files)
	written := 0
	for _, f := range files {
		f = filepath.ToSlash(f)
		dir, base := path.Split(f)
		dir = strings.TrimSuffix(dir, "/")
		base = strings.TrimSuffix(base, ".yaml")
		fn := descriptions.FuncName(base)
		src, err := os.ReadFile(f)
		if err != nil {
			fail(err)
		}
		code, err := gogen.Translate(f, path.Base(dir), fn, src)
		if err != nil {
			fail(fmt.Errorf("%s: %w", f, err))
		}
		if write(path.Join(dir, base+".go"), code) {
			written++
		}
	}
	fmt.Printf("%d descriptions: %d Go files written\n", len(files), written)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func write(file string, data []byte) bool {
	if old, err := os.ReadFile(file); err == nil && bytes.Equal(old, data) {
		return false
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		fail(err)
	}
	return true
}
