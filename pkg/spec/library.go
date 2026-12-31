package spec

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/lib"
)

// LibraryEnv is the environment variable with the search roots of the own
// libraries (directories or URLs): libraries with names like shapes or
// team/shapes. Names starting with std/ (std/cloud) are reserved for the
// standard library of the project, given by StandardLibraryEnv,
// LibraryDirs and LibraryURL.
const LibraryEnv = "PICTURE_LIB"

// StandardLibraryEnv is the environment variable with the locations of the
// standard library (directories or URLs: a copy of the directory lib of
// picture, which holds std/<name>, or
// https://mandelsoft.github.io/picture/lib/), searched before LibraryDirs
// and LibraryURL.
const StandardLibraryEnv = "PICTURE_STDLIB"

// StandardLibraryURL is the URL of the standard library of the project.
const StandardLibraryURL = "https://mandelsoft.github.io/picture/lib/"

// LibraryFile is the name of the description of a library in its
// directory (piclib.yaml, piclib.pic or piclib.json), LibraryIndex the
// name of the index of its versions (piclib.versions.yaml: version ->
// file, relative to the directory).
const (
	LibraryFile  = "piclib"
	LibraryIndex = "piclib.versions.yaml"
)

// IncludeConverter translates a description of another format than YAML
// into its YAML representation (set by package frontends): name is the file
// name (giving the format by its extension). Without, only YAML
// descriptions can be included.
var IncludeConverter func(name string, data []byte) (*yaml.Node, error)

// IncludeExtensions are the further file extensions of descriptions (set
// by package frontends: .pic).
var IncludeExtensions func() []string

func init() { IncludeLoader = LoadInclude }

// URLLoader loads included descriptions given by URLs (http, https and
// URLs relative to the URL of the including description). It is set by the
// command line tool (HTTP) and by the browser version (the descriptions
// loaded by JavaScript); without, URLs cannot be included.
var URLLoader func(url string) ([]byte, error)

// LibraryDirs are further locations of the standard library, searched
// after those of PICTURE_STDLIB (the generators and tests of the
// repository use its directory lib).
var LibraryDirs []string

// LibraryURL is the URL of the standard library, searched last (the
// browser version: lib/ relative to the page, the command line tool:
// StandardLibraryURL).
var LibraryURL string

// Loaded is an included description loaded by an IncludeLoader.
type Loaded struct {
	// Node is the YAML representation (the mapping of the document).
	Node *yaml.Node
	// Dir is the directory (or URL) of the description, used for its own
	// includes and images.
	Dir string
	// Location is the file or URL of the description.
	Location string
	// Name is the name of the library: the searched one, else the declared
	// one (name), else the base name of the file.
	Name string
	// Version is the version of the library ("" without).
	Version string
	// Root is the search root the library is found in, also used for its
	// own includes of libraries (beside it).
	Root string
}

// libraryLocations returns the search roots of the own libraries
// (PICTURE_LIB).
func libraryLocations() []string {
	var res []string
	for _, d := range filepath.SplitList(os.Getenv(LibraryEnv)) {
		if d != "" {
			res = append(res, d)
		}
	}
	return res
}

// standardLocations returns the locations of the standard library in the
// order they are searched: PICTURE_STDLIB, LibraryDirs, LibraryURL.
func standardLocations() []string {
	var res []string
	for _, d := range filepath.SplitList(os.Getenv(StandardLibraryEnv)) {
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

// StandardPrefix is the first element of the names of the libraries of
// the standard library (std/cloud, also deeper: std/shapes/arrow).
const StandardPrefix = "std"

// IsStandardName reports whether a library name is one of the standard
// library (std/cloud).
func IsStandardName(name string) bool {
	return name == StandardPrefix || strings.HasPrefix(name, StandardPrefix+"/")
}

// rootsFor returns the search roots of a library name: the standard
// library for names starting with std/, else PICTURE_LIB, at last root
// (the root of the including library; for std/ only a root of the standard
// library given by its path, not a root of own libraries).
func rootsFor(name, root string) []string {
	if IsStandardName(name) {
		roots := standardLocations()
		if root != "" && !slices.Contains(roots, root) && !slices.Contains(libraryLocations(), root) {
			roots = append(roots, root)
		}
		return roots
	}
	roots := libraryLocations()
	if root != "" && !slices.Contains(roots, root) {
		roots = append(roots, root)
	}
	return roots
}

// IsURL reports whether an include or a directory is a URL.
func IsURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "file" && strings.HasPrefix(s, "file://"))
}

// descriptionExtensions are the extensions of descriptions (files, not
// libraries): .yaml, .yml, .json and those of the other formats (.pic).
func descriptionExtensions() []string {
	exts := []string{".yaml", ".yml", ".json"}
	if IncludeExtensions != nil {
		exts = append(exts, IncludeExtensions()...)
	}
	return exts
}

// libraryExtensions are the extensions of the library file, in the order
// they are tried.
func libraryExtensions() []string {
	exts := []string{".yaml"}
	if IncludeExtensions != nil {
		exts = append(exts, IncludeExtensions()...)
	}
	return append(exts, ".json")
}

// isDescriptionFile reports whether a reference names a file by its
// extension.
func isDescriptionFile(ref string) bool {
	return slices.Contains(descriptionExtensions(), strings.ToLower(path.Ext(ref)))
}

var namePart = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

// IsLibraryName reports whether ref is the name of a library searched in
// the search roots: names separated by / (team/shapes), without
// extension.
func IsLibraryName(ref string) bool {
	if ref == "" || isDescriptionFile(ref) {
		return false
	}
	for _, p := range strings.Split(ref, "/") {
		if !namePart.MatchString(p) {
			return false
		}
	}
	return true
}

// isRelative reports whether ref is relative to the including description
// (./x, ../x).
func isRelative(ref string) bool {
	return ref == "." || ref == ".." || strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "../")
}

// isAbsolute reports whether ref is an absolute file (/x, C:/x, always
// with /).
func isAbsolute(ref string) bool {
	return strings.HasPrefix(ref, "/") || len(ref) > 2 && ref[1] == ':' && (ref[2] == '/' || ref[2] == '\\') || filepath.IsAbs(ref)
}

// joinLocation returns rel relative to the directory or URL base ("": the
// working directory).
func joinLocation(base, rel string) string {
	if IsURL(base) {
		b, err := url.Parse(base)
		if err != nil {
			return base + rel
		}
		if !strings.HasSuffix(b.Path, "/") {
			b.Path += "/"
		}
		r, err := url.Parse(rel)
		if err != nil {
			return base + rel
		}
		return b.ResolveReference(r).String()
	}
	if IsURL(rel) || isAbsolute(rel) || base == "" {
		return filepath.FromSlash(rel)
	}
	return filepath.Join(base, filepath.FromSlash(rel))
}

// ErrNotFound is the error of a location without the file: URLLoader
// returns it (wrapped) for a URL that does not exist (HTTP 404), so that
// the next possible file is tried (the index of a library, then its
// description).
var ErrNotFound = errors.New("not found")

// errNotFound is the error of a location without the file.
var errNotFound = ErrNotFound

// readLocation reads a file or URL.
func readLocation(loc string) ([]byte, error) {
	if IsURL(loc) {
		if URLLoader == nil {
			return nil, fmt.Errorf("descriptions given by URLs cannot be included (no loader)")
		}
		data, err := URLLoader(loc)
		if errors.Is(err, os.ErrNotExist) {
			return nil, errNotFound
		}
		return data, err
	}
	data, err := os.ReadFile(loc)
	if errors.Is(err, os.ErrNotExist) {
		return nil, errNotFound
	}
	if err == nil {
		if st, e := os.Stat(loc); e == nil && st.IsDir() {
			return nil, errNotFound
		}
	}
	return data, err
}

// dirOfLocation returns the directory (or URL with /) of a file or URL.
func dirOfLocation(loc string) string {
	if IsURL(loc) {
		u, err := url.Parse(loc)
		if err != nil {
			return loc
		}
		u.Path = path.Dir(u.Path) + "/"
		return u.String()
	}
	return filepath.Dir(loc)
}

// candidate is a version of a library.
type candidate struct {
	location string          // the file (or URL)
	version  *semver.Version // nil: without version
	raw      string          // the version as written
	root     string          // the search root
	node     *yaml.Node      // the description, if already read
}

// libraryVersions returns the versions of the library in the directory (or
// URL) dir: those of the index piclib.versions.yaml, else the one of the
// library file piclib.*. Without both it returns errNotFound.
func libraryVersions(dir, root string) ([]candidate, error) {
	if data, err := readLocation(joinLocation(dir, LibraryIndex)); err == nil {
		var index yaml.Node
		if err := yaml.Unmarshal(data, &index); err != nil {
			return nil, fmt.Errorf("%s: %w", joinLocation(dir, LibraryIndex), yamlError(err))
		}
		m := &index
		if m.Kind == yaml.DocumentNode && len(m.Content) > 0 {
			m = m.Content[0]
		}
		if m.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("%s: a mapping of versions to files expected", joinLocation(dir, LibraryIndex))
		}
		var res []candidate
		for i := 0; i+1 < len(m.Content); i += 2 {
			raw, file := m.Content[i].Value, m.Content[i+1].Value
			v, err := parseLibraryVersion(raw)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", joinLocation(dir, LibraryIndex), err)
			}
			res = append(res, candidate{location: joinLocation(dir, file), version: v, raw: raw, root: root})
		}
		return res, nil
	} else if !errors.Is(err, errNotFound) {
		return nil, err // by URL: not loaded yet (the browser), or not reachable
	}
	for _, ext := range libraryExtensions() {
		loc := joinLocation(dir, LibraryFile+ext)
		data, err := readLocation(loc)
		if errors.Is(err, errNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		n, err := includeNode(loc, data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", loc, err)
		}
		c := candidate{location: loc, root: root, node: n}
		if v := mapGet(n, "version"); v != nil {
			c.raw = v.Value
			if c.version, err = parseLibraryVersion(v.Value); err != nil {
				return nil, errorf(v, "%s: %s", loc, err)
			}
		}
		return []candidate{c}, nil
	}
	return nil, errNotFound
}

var libraryVersionExp = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

// parseLibraryVersion parses the version of a library: vMAJOR.MINOR.PATCH.
func parseLibraryVersion(s string) (*semver.Version, error) {
	if !libraryVersionExp.MatchString(s) {
		return nil, fmt.Errorf("version: %q is no version of a library (vMAJOR.MINOR.PATCH like v1.2.0)", s)
	}
	return semver.NewVersion(s)
}

// parseRange parses an accepted range of versions ("": all).
func parseRange(rng string) (*semver.Constraints, error) {
	if rng == "" {
		return nil, nil
	}
	c, err := semver.NewConstraint(rng)
	if err != nil {
		return nil, fmt.Errorf("invalid range of versions %q: %s", rng, err)
	}
	return c, nil
}

// choose returns the newest of the candidates matching the range (the
// first one of equal versions: the first search root wins). Candidates
// without version only match without range, below all versions.
func choose(cands []candidate, rng *semver.Constraints) (candidate, bool) {
	best, found := candidate{}, false
	for _, c := range cands {
		if rng != nil && (c.version == nil || !rng.Check(c.version)) {
			continue
		}
		if !found || c.version != nil && (best.version == nil || c.version.GreaterThan(best.version)) {
			best, found = c, true
		}
	}
	return best, found
}

// LoadInclude loads the included description ref with a version in the
// range rng ("" for any version), the including description given by dir
// (its directory or URL, "" for the working directory) and root (the search
// root of the including library, "" for none):
//
//   - a file (a reference with the extension of a description, like
//     ./parts/b.yaml) is loaded relative to dir with ./ or ../, without
//     it is a helper file of a library in the roots of the library
//     (cloud/extra.yaml, team/shapes/more.yaml), an absolute one (/x, C:/x)
//     or a URL as it is,
//   - a directory given relative to dir (./x, ../x), absolute or by URL is
//     a library: its index piclib.versions.yaml or its file piclib.*,
//   - a name is a library: one starting with std/ (std/cloud) of the
//     standard library (PICTURE_STDLIB, LibraryDirs, LibraryURL), others
//     (shapes, team/shapes) of the search roots of PICTURE_LIB (at last root); the
//     newest version in the range over all roots is taken, of equal
//     versions the one of the first root.
func LoadInclude(ref, rng, dir, root string) (*Loaded, error) {
	constraint, err := parseRange(rng)
	if err != nil {
		return nil, err
	}
	switch {
	case isDescriptionFile(ref):
		if rng != "" {
			return nil, fmt.Errorf("a range of versions is only possible for libraries (not for the file %s)", ref)
		}
		// relative to the including description only with ./ or ../; a file
		// given by a name is a helper file of a library in the search roots
		// of its library (cloud/extra.yaml, team/shapes/more.yaml)
		bases := []string{""}
		switch {
		case isRelative(ref):
			bases = []string{dir}
		case !IsURL(ref) && !isAbsolute(ref):
			libname := path.Dir(ref)
			if libname == "." || !IsLibraryName(libname) {
				return nil, fmt.Errorf("invalid include %q: a file relative to the including description is written ./%s, a file of a library library/file", ref, ref)
			}
			bases = rootsFor(libname, root)
			if len(bases) == 0 {
				return nil, fmt.Errorf("no description %s: %s", ref, noRoots(libname))
			}
		}
		var loc string
		var data []byte
		for _, b := range bases {
			loc = joinLocation(b, ref)
			if data, err = readLocation(loc); err == nil || !errors.Is(err, errNotFound) && !IsURL(loc) {
				break
			}
		}
		if errors.Is(err, errNotFound) || err != nil && IsURL(loc) && len(bases) > 1 {
			return nil, fmt.Errorf("no description %s (searched in %s)", ref, strings.Join(searched(bases), ", "))
		}
		if err != nil {
			return nil, err
		}
		n, err := includeNode(loc, data)
		if err != nil {
			return nil, err
		}
		name := ""
		if v := mapGet(n, "name"); v != nil {
			name = v.Value
		}
		if name == "" {
			name = strings.TrimSuffix(path.Base(filepath.ToSlash(loc)), path.Ext(loc))
		}
		return &Loaded{Node: n, Dir: dirOfLocation(loc), Location: loc, Name: name, Version: versionOf(n), Root: root}, nil
	case IsURL(ref) || isAbsolute(ref) || isRelative(ref):
		ldir := joinLocation(dir, ref)
		cands, err := libraryVersions(ldir, root)
		if errors.Is(err, errNotFound) {
			return nil, fmt.Errorf("no library in %s (no %s or %s.*)", ldir, LibraryIndex, LibraryFile)
		}
		if err != nil {
			return nil, err
		}
		c, ok := choose(cands, constraint)
		if !ok {
			return nil, fmt.Errorf("no version of the library in %s in the range %s (versions: %s)", ldir, rng, versionList(cands))
		}
		l, err := loadCandidate(c, "")
		if err != nil {
			return nil, err
		}
		// the root of a library given by its directory: for its includes of
		// libraries beside it
		if l.Name != "" && IsLibraryName(l.Name) {
			r := ldir
			for range strings.Split(l.Name, "/") {
				r = dirOfLocation(strings.TrimSuffix(r, "/"))
			}
			l.Root = r
		}
		return l, nil
	case IsLibraryName(ref):
		roots := rootsFor(ref, root)
		if len(roots) == 0 {
			return nil, fmt.Errorf("no library %q: %s", ref, noRoots(ref))
		}
		var all []candidate
		for _, r := range roots {
			cands, err := libraryVersions(joinLocation(r, ref), r)
			if errors.Is(err, errNotFound) {
				continue
			}
			if err != nil {
				if IsURL(r) {
					continue // not in this root
				}
				return nil, err
			}
			all = append(all, cands...)
		}
		if len(all) == 0 {
			if IsStandardName(ref) {
				return nil, fmt.Errorf("no library %q in the standard library (searched in %s; libraries: %s)", ref, strings.Join(searched(roots), ", "), strings.Join(standardNames(), ", "))
			}
			if slices.Contains(standardNames(), StandardPrefix+"/"+ref) {
				return nil, fmt.Errorf("no library %q (searched in %s; the library of the standard library is %s/%s)", ref, strings.Join(searched(roots), ", "), StandardPrefix, ref)
			}
			return nil, fmt.Errorf("no library %q (searched in %s)", ref, strings.Join(searched(roots), ", "))
		}
		c, ok := choose(all, constraint)
		if !ok {
			return nil, fmt.Errorf("no version of the library %q in the range %s (versions: %s)", ref, rng, versionList(all))
		}
		return loadCandidate(c, ref)
	}
	return nil, fmt.Errorf("invalid include %q: a library name (cloud, team/shapes), a file (./shapes.yaml), a directory (./lib/x), an absolute path or a URL expected", ref)
}

// loadCandidate loads a version of a library; name is the searched name
// ("" for a library given by its directory): the declared name must be
// the same.
func loadCandidate(c candidate, name string) (*Loaded, error) {
	n := c.node
	if n == nil {
		data, err := readLocation(c.location)
		if errors.Is(err, errNotFound) {
			return nil, fmt.Errorf("no description %s (in the index of the library)", c.location)
		}
		if err != nil {
			return nil, err
		}
		if n, err = includeNode(c.location, data); err != nil {
			return nil, fmt.Errorf("%s: %w", c.location, err)
		}
		if v := versionOf(n); v != c.raw {
			return nil, fmt.Errorf("%s: the description has the version %q, the index of the library %q", c.location, v, c.raw)
		}
	}
	declared := ""
	if v := mapGet(n, "name"); v != nil {
		declared = v.Value
	}
	if name != "" && declared != "" && declared != name {
		return nil, fmt.Errorf("%s: the library declares the name %q, it is included as %q", c.location, declared, name)
	}
	if name == "" {
		name = declared
	}
	if name == "" {
		name = path.Base(filepath.ToSlash(dirOfLocation(c.location)))
	}
	return &Loaded{Node: n, Dir: dirOfLocation(c.location), Location: c.location, Name: name, Version: c.raw, Root: c.root}, nil
}

// versionOf returns the version of a description ("" without).
func versionOf(n *yaml.Node) string {
	if v := mapGet(n, "version"); v != nil {
		return v.Value
	}
	return ""
}

func versionList(cands []candidate) string {
	var res []string
	for _, c := range cands {
		if c.raw == "" {
			res = append(res, "without version")
		} else {
			res = append(res, c.raw)
		}
	}
	return strings.Join(res, ", ")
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

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// includeNode returns the YAML representation of an included description.
func includeNode(name string, data []byte) (*yaml.Node, error) {
	if e := strings.ToLower(path.Ext(filepath.ToSlash(name))); e != ".yaml" && e != ".yml" && e != ".json" {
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

// noRoots is the reason of a library not found without search roots.
func noRoots(name string) string {
	if IsStandardName(name) {
		return fmt.Sprintf("no standard library (set %s to a copy of the directory lib of picture or to %s)", StandardLibraryEnv, StandardLibraryURL)
	}
	if slices.Contains(standardNames(), StandardPrefix+"/"+name) {
		return fmt.Sprintf("no search roots of own libraries (set %s; the library of the standard library is %s/%s)", LibraryEnv, StandardPrefix, name)
	}
	return fmt.Sprintf("no search roots of own libraries (set %s)", LibraryEnv)
}

// LibraryNames returns the names of the libraries of the standard library
// (std/...) and of the search roots of own libraries, given by directories
// (not by URLs). Libraries named std/... in the roots of own libraries are
// not used.
func LibraryNames() []string {
	res := names(standardLocations(), true)
	for _, n := range names(libraryLocations(), false) {
		if !slices.Contains(res, n) {
			res = append(res, n)
		}
	}
	slices.Sort(res)
	return res
}

// standardNames returns the names of the libraries of the standard library
// given by directories.
func standardNames() []string { return names(standardLocations(), true) }

// names returns the names of the libraries in the locations given by
// directories: those of the standard library (std/...) or the others.
func names(locs []string, std bool) []string {
	var res []string
	for _, d := range locs {
		if IsURL(d) {
			continue
		}
		for _, n := range lib.Names(os.DirFS(d)) {
			if IsStandardName(n) == std && !slices.Contains(res, n) {
				res = append(res, n)
			}
		}
	}
	slices.Sort(res)
	return res
}
