package spec

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/lib"
)

// LibraryEnv is the environment variable with the library directories or
// URLs (searched first): the library is not built in.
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

// URLLoader loads included descriptions given by URLs (http, https and
// URLs relative to the URL of the including description). It is set by the
// command line tool (HTTP) and by the browser version (the descriptions
// loaded by JavaScript); without, URLs cannot be included.
var URLLoader func(url string) ([]byte, error)

// LibraryDirs are further library directories, searched after those of
// PICTURE_LIB (the generators and tests of the repository use its
// directory lib).
var LibraryDirs []string

// LibraryURL is the URL of a library (a copy of the directory lib of the
// repository), searched last (the browser version: lib/ relative to the
// page). An entry name is loaded from name/name.yaml, a further description
// entry/part from entry/part.yaml (by URLLoader).
var LibraryURL string

// libraryLocations returns the library directories and URLs in the order
// they are searched: PICTURE_LIB, LibraryDirs, LibraryURL.
func libraryLocations() []string {
	var res []string
	for _, d := range filepath.SplitList(os.Getenv(LibraryEnv)) {
		if d != "" {
			res = append(res, d)
		}
	}
	res = append(res, LibraryDirs...)
	if LibraryURL != "" {
		res = append(res, LibraryURL)
	}
	return res
}

// IsURL reports whether an include or a directory is a URL.
func IsURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "file" && strings.HasPrefix(s, "file://"))
}

// loadURL loads an included description given by a URL, or relative to the
// URL base.
func loadURL(ref, base string) (*yaml.Node, string, error) {
	u, err := url.Parse(ref)
	if err != nil {
		return nil, "", err
	}
	if base != "" {
		b, err := url.Parse(base)
		if err != nil {
			return nil, "", err
		}
		if !strings.HasSuffix(b.Path, "/") {
			b.Path += "/"
		}
		u = b.ResolveReference(u)
	}
	if URLLoader == nil {
		return nil, "", fmt.Errorf("descriptions given by URLs cannot be included (no loader)")
	}
	data, err := URLLoader(u.String())
	if err != nil {
		return nil, "", err
	}
	n, err := includeNode(u.Path, data)
	dir := *u
	dir.Path = path.Dir(u.Path) + "/"
	return n, dir.String(), err
}

// isLibraryName reports whether an include refers to the library: a name
// without directory and extension, or a further description of an entry
// (entry/name like flags/icons: the file name.yaml in the directory of
// the entry).
func isLibraryName(ref string) bool {
	if strings.Contains(ref, `\`) || filepath.Ext(ref) != "" {
		return false
	}
	parts := strings.Split(ref, "/")
	return len(parts) <= 2 && !slices.Contains(parts, "") && !slices.Contains(parts, ".") && !slices.Contains(parts, "..")
}

// LoadInclude loads an included description ref, the including one given
// by dir (its directory or URL, "" for the working directory):
//
//   - a URL is loaded (see URLLoader),
//   - an absolute file is loaded,
//   - a relative one is searched relative to dir, then in the directories
//     and URLs of the search path (PICTURE_LIB, LibraryDirs, LibraryURL);
//     an entry of the library (a name without directory and extension, or
//     entry/part like flags/icons) in the search path first, then
//     relative to dir, at last beside the including description in a
//     library (lib/flags/flags.yaml includes flag:
//     lib/flag/flag.yaml). Nothing can be tried by URL: the first URL is
//     taken; a description loaded by URL includes files relative to it and
//     library entries from the search path.
//
// Without extension the extensions .yaml, .yml and those of the other
// formats (.pic) are tried, as ref<ext> and ref/<last element of
// ref><ext> (cloud: cloud.yaml or cloud/cloud.yaml). By URL nothing is
// tried: there ref.yaml is loaded, for a name without directory
// name/name.yaml.
func LoadInclude(ref, dir string) (*yaml.Node, string, error) {
	if IsURL(ref) {
		return loadURL(urlPath(ref), "")
	}
	if filepath.IsAbs(ref) {
		if p, ok := findFile("", ref); ok {
			return loadFile(p)
		}
		return loadFile(ref)
	}
	name := isLibraryName(ref)
	// a library entry (without extension) in the search path first, a file
	// relative to the including description first; by URL the including one
	// is only used for files (nothing can be tried there)
	locs := libraryLocations()
	var bases []string
	switch {
	case !name:
		bases = append([]string{dir}, locs...)
	case IsURL(dir):
		bases = locs
	default:
		bases = append(slices.Clone(locs), dir)
	}
	for _, b := range bases {
		if IsURL(b) {
			// nothing can be tried by URL: the first one is taken
			return loadURL(urlPath(ref), b)
		}
		if p, ok := findFile(b, ref); ok {
			return loadFile(p)
		}
	}
	if name && dir != "" {
		// beside the including description in a library
		if IsURL(dir) {
			return loadURL("../"+urlPath(ref), dir)
		}
		if p, ok := findFile(filepath.Join(dir, ".."), ref); ok {
			return loadFile(p)
		}
	}
	if name && len(libraryLocations()) == 0 {
		return nil, "", fmt.Errorf("no description %q: no library (set %s to a copy of the directory lib of picture or to https://mandelsoft.github.io/picture/lib/)", ref, LibraryEnv)
	}
	if name && !strings.Contains(ref, "/") {
		return nil, "", fmt.Errorf("no description %q in the library (%s)", ref, strings.Join(LibraryNames(), ", "))
	}
	return nil, "", fmt.Errorf("no description %q (searched in %s)", ref, strings.Join(searched(bases), ", "))
}

func searched(bases []string) []string {
	res := make([]string, len(bases))
	for i, b := range bases {
		if b == "" {
			b = "."
		}
		res[i] = b
	}
	return res
}

// includeExtensions are the extensions tried for includes without one.
func includeExtensions() []string {
	exts := []string{".yaml", ".yml"}
	if IncludeExtensions != nil {
		exts = append(exts, IncludeExtensions()...)
	}
	return exts
}

// findFile returns the file of ref in the directory base (the working
// directory for ""): ref itself, or without extension ref<ext> or
// ref/<last element><ext>.
func findFile(base, ref string) (string, bool) {
	cands := []string{ref}
	if filepath.Ext(ref) == "" {
		cands = nil
		last := filepath.Base(ref)
		for _, e := range includeExtensions() {
			cands = append(cands, ref+e, filepath.Join(ref, last+e))
		}
	}
	for _, c := range cands {
		p := c
		if base != "" {
			p = filepath.Join(base, c)
		}
		if fileExists(p) {
			return p, true
		}
	}
	return "", false
}

// urlPath returns the path of ref by URL: with extension, else ref.yaml,
// for a name without directory name/name.yaml.
func urlPath(ref string) string {
	if path.Ext(ref) != "" {
		return ref
	}
	if !strings.Contains(ref, "/") {
		return ref + "/" + ref + ".yaml"
	}
	return ref + ".yaml"
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// loadFile loads an included description from a file.
func loadFile(path string) (*yaml.Node, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	n, err := includeNode(path, data)
	return n, filepath.Dir(path), err
}

// includeNode returns the YAML representation of an included description.
func includeNode(name string, data []byte) (*yaml.Node, error) {
	if e := strings.ToLower(filepath.Ext(name)); e != ".yaml" && e != ".yml" {
		if IncludeConverter == nil {
			return nil, fmt.Errorf("unknown format of %s", name)
		}
		n, err := IncludeConverter(name, data)
		if err == nil {
			markTexts(n)
		}
		return n, err
	}
	var n yaml.Node
	if err := yaml.Unmarshal(data, &n); err != nil {
		return nil, yamlError(err)
	}
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		markTexts(n.Content[0])
		return n.Content[0], nil
	}
	markTexts(&n)
	return &n, nil
}

// LibraryNames returns the names of the entries of the library
// directories (PICTURE_LIB, LibraryDirs; not of a library by URL).
func LibraryNames() []string {
	var res []string
	for _, d := range libraryLocations() {
		if !IsURL(d) {
			for _, n := range lib.Names(os.DirFS(d), ".yaml") {
				if !slices.Contains(res, n) {
					res = append(res, n)
				}
			}
		}
	}
	slices.Sort(res)
	return res
}
