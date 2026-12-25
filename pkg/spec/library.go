package spec

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/lib"
)

// LibraryEnv is the environment variable with further library
// directories (searched before the built-in library).
const LibraryEnv = "PICTURE_LIB"

// IncludeConverter translates a description of another format than YAML
// into its YAML representation (set by package frontends): name is the file
// name (giving the format by its extension). Without, only YAML
// descriptions can be included.
var IncludeConverter func(name string, data []byte) (*yaml.Node, error)

// IncludeExtensions are the further file extensions of library entries
// (set by package frontends).
var IncludeExtensions func() []string

func init() { IncludeLoader = LoadInclude }

// isLibraryName reports whether an include refers to the library: a name
// without directory and extension.
func isLibraryName(ref string) bool {
	return !strings.ContainsAny(ref, `/\`) && filepath.Ext(ref) == ""
}

// LoadInclude loads an included description: a library entry (a name
// without directory and extension, searched in the directories of
// PICTURE_LIB and the built-in library) or a file relative to dir.
func LoadInclude(ref, dir string) (*yaml.Node, string, error) {
	if isLibraryName(ref) {
		for _, d := range filepath.SplitList(os.Getenv(LibraryEnv)) {
			if d == "" {
				continue
			}
			if n, ok, err := loadEntry(os.DirFS(d), ref); ok || err != nil {
				return n, d, err
			}
		}
		if n, ok, err := loadEntry(lib.FS, ref); ok || err != nil {
			return n, "", err
		}
		return nil, "", fmt.Errorf("no description %q in the library (%s)", ref, strings.Join(LibraryNames(), ", "))
	}
	path := ref
	if !filepath.IsAbs(path) && dir != "" {
		path = filepath.Join(dir, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	n, err := includeNode(path, data)
	return n, filepath.Dir(path), err
}

// loadEntry loads a library entry from a directory.
func loadEntry(fsys fs.FS, name string) (*yaml.Node, bool, error) {
	exts := []string{".yaml", ".yml"}
	if IncludeExtensions != nil {
		exts = append(exts, IncludeExtensions()...)
	}
	for _, ext := range exts {
		data, err := fs.ReadFile(fsys, name+ext)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, true, err
		}
		n, err := includeNode(name+ext, data)
		return n, true, err
	}
	return nil, false, nil
}

// includeNode returns the YAML representation of an included description.
func includeNode(name string, data []byte) (*yaml.Node, error) {
	if e := strings.ToLower(filepath.Ext(name)); e != ".yaml" && e != ".yml" {
		if IncludeConverter == nil {
			return nil, fmt.Errorf("unknown format of %s", name)
		}
		return IncludeConverter(name, data)
	}
	var n yaml.Node
	if err := yaml.Unmarshal(data, &n); err != nil {
		return nil, yamlError(err)
	}
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		return n.Content[0], nil
	}
	return &n, nil
}

// LibraryNames returns the names of the descriptions of the built-in
// library.
func LibraryNames() []string {
	var res []string
	entries, _ := fs.ReadDir(lib.FS, ".")
	for _, e := range entries {
		n := e.Name()
		res = append(res, strings.TrimSuffix(n, filepath.Ext(n)))
	}
	return res
}
