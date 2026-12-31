package spec_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/spec"
)

// writeFiles writes files (path -> content) into a new directory.
func writeFiles(files map[string]string) string {
	dir := GinkgoT().TempDir()
	for p, c := range files {
		f := filepath.Join(dir, filepath.FromSlash(p))
		Expect(os.MkdirAll(filepath.Dir(f), 0o755)).To(Succeed())
		Expect(os.WriteFile(f, []byte(c), 0o644)).To(Succeed())
	}
	return dir
}

const boxComp = "components: {%s: {elements: [{type: box}]}}\n"

func lib(name, version, comp string) string {
	s := "name: " + name + "\n"
	if version != "" {
		s += "version: " + version + "\n"
	}
	return s + strings.Replace(boxComp, "%s", comp, 1)
}

var _ = Describe("library", func() {
	It("lists the libraries of the standard library (one directory each)", func() {
		Expect(spec.LibraryNames()).To(ContainElements("std/cloud", "std/flags", "std/heart"))
		l, err := spec.LoadInclude("std/flags", "", "", "")
		Expect(err).NotTo(HaveOccurred())
		Expect(l.Node).NotTo(BeNil())
		Expect(l.Name).To(Equal("std/flags"))
		// the default label is the last element: flags:flag
		Expect(Must(spec.Parse([]byte("include: [std/flags]\nelements: [{type: flags:flag}]\n")))).NotTo(BeNil())
		// without std/ it is an own library
		_, err = spec.LoadInclude("cloud", "", "", "")
		Expect(err).To(MatchError(ContainSubstring("the library of the standard library is std/cloud")))
		_, err = spec.LoadInclude("std/nothing", "", "", "")
		Expect(err).To(MatchError(ContainSubstring(`no library "std/nothing" in the standard library`)))
		Expect(l.Version).To(Equal("v1.0.0"))
	})

	It("finds libraries by hierarchical names in the search roots", func() {
		dir := writeFiles(map[string]string{
			"team/shapes/piclib.yaml": lib("team/shapes", "v1.2.0", "b"),
			"team/shapes/extra.yaml":  "components: {x: {elements: [{type: box}]}}\n",
			"team/plain/piclib.json":  `{"name": "team/plain", "components": {"p": {"elements": [{"type": "box"}]}}}`,
			"flat/piclib.yaml":        lib("flat", "", "f"),
			"std/fake/piclib.yaml":    lib("std/fake", "", "f"),
		})
		GinkgoT().Setenv(spec.LibraryEnv, dir)
		l, err := spec.LoadInclude("team/shapes", "", "", "")
		Expect(err).NotTo(HaveOccurred())
		Expect(l.Dir).To(Equal(filepath.Join(dir, "team", "shapes")))
		Expect(l.Root).To(Equal(dir))
		Expect(spec.LibraryNames()).To(ContainElements("team/shapes", "team/plain", "flat", "std/cloud"))
		Expect(spec.LibraryNames()).NotTo(ContainElements("team", "std/fake"))
		// own libraries can have flat names, std/ is reserved for the standard library
		Expect(Must(spec.Parse([]byte("include: [flat]\nelements: [{type: flat:f}]\n")))).NotTo(BeNil())
		_, err = spec.LoadInclude("std/fake", "", "", "")
		Expect(err).To(MatchError(ContainSubstring(`no library "std/fake" in the standard library`)))
		// the default label is the last element of the name
		Expect(Must(spec.Parse([]byte("include: [team/shapes, team/plain]\nelements: []\n"))).Components).To(HaveKey("plain:p"))
		d := Must(spec.Parse([]byte("include: [team/shapes]\nelements: []\n")))
		Expect(d.Components).To(HaveKey("shapes:b"))
		Expect(d.Components).NotTo(HaveKey("b"))
		// a helper file of a library
		Expect(Must(spec.Parse([]byte("include: [team/shapes/extra.yaml]\nelements: []\n"))).Components).To(HaveKey("extra:x"))
		_, err = spec.LoadInclude("plain", "", "", "")
		Expect(err).To(MatchError(ContainSubstring("no library \"plain\" (searched in")))
		_, err = spec.LoadInclude("team/nothing", "", "", "")
		Expect(err).To(MatchError(ContainSubstring(`no library "team/nothing"`)))
	})

	It("takes labels: short form, long form and the own namespace", func() {
		dir := writeFiles(map[string]string{"shapes/piclib.yaml": lib("shapes", "", "b")})
		GinkgoT().Setenv(spec.LibraryEnv, dir)
		for _, inc := range []string{"[s: shapes]", "[{name: s, ref: shapes}]", "{s: shapes}"} {
			Expect(Must(spec.Parse([]byte("include: "+inc+"\nelements: [{type: s:b}]\n")))).NotTo(BeNil(), inc)
		}
		Expect(Must(spec.Parse([]byte("include: [.: shapes]\nelements: [{type: b}]\n")))).NotTo(BeNil())
		_, err := spec.Parse([]byte("include: [shapes, shapes]\nelements: []\n"))
		Expect(err).To(MatchError(ContainSubstring(`the label "shapes" is already used`)))
		_, err = spec.Parse([]byte("include: [{a:b: shapes}]\nelements: []\n"))
		Expect(err).To(MatchError(ContainSubstring(`invalid label`)))
		// two versions side by side with different labels
		Expect(Must(spec.Parse([]byte("include: [a: shapes, b: shapes]\nelements: [{type: a:b}, {type: b:b}]\n")))).NotTo(BeNil())
	})

	It("chooses the newest version in the range over all search roots", func() {
		r1 := writeFiles(map[string]string{
			"shapes/piclib.versions.yaml": "v1.0.0: v1.0.0.yaml\nv1.2.0: v1.2.0.yaml\nv2.0.0: v2.yaml\n",
			"shapes/v1.0.0.yaml":          lib("shapes", "v1.0.0", "one"),
			"shapes/v1.2.0.yaml":          lib("shapes", "v1.2.0", "onetwo"),
			"shapes/v2.yaml":              lib("shapes", "v2.0.0", "two"),
		})
		r2 := writeFiles(map[string]string{"shapes/piclib.yaml": lib("shapes", "v1.3.0", "onethree")})
		r3 := writeFiles(map[string]string{"shapes/piclib.yaml": lib("shapes", "v1.3.0", "other")})
		GinkgoT().Setenv(spec.LibraryEnv, strings.Join([]string{r1, r2, r3}, string(os.PathListSeparator)))
		for rng, comp := range map[string]string{"": "two", "^v1.0": "onethree", "~v1.2.0": "onetwo", "<v1.1": "one", "v1.3.0": "onethree"} {
			l, err := spec.LoadInclude("shapes", rng, "", "")
			Expect(err).NotTo(HaveOccurred(), rng)
			Expect(spec.MapKeys(l.Node, "components")).To(Equal([]string{comp}), rng)
		}
		// the range in the include: path@range and version
		Expect(Must(spec.Parse([]byte("include: [shapes@^v1.0]\nelements: [{type: shapes:onethree}]\n")))).NotTo(BeNil())
		Expect(Must(spec.Parse([]byte("include: [{name: s, ref: shapes, version: \"~v1.2\"}]\nelements: [{type: s:onetwo}]\n")))).NotTo(BeNil())
		_, err := spec.LoadInclude("shapes", "^v3", "", "")
		Expect(err).To(MatchError(ContainSubstring("no version of the library \"shapes\" in the range ^v3 (versions: v1.0.0, v1.2.0, v2.0.0, v1.3.0, v1.3.0)")))
		_, err = spec.LoadInclude("shapes", "^^", "", "")
		Expect(err).To(MatchError(ContainSubstring("invalid range")))
	})

	It("checks the names and versions of libraries", func() {
		dir := writeFiles(map[string]string{
			"wrong/piclib.yaml":             lib("other", "", "b"),
			"badver/piclib.yaml":            lib("badver", "1.2", "b"),
			"noname/piclib.yaml":            "version: v1.0.0\n" + strings.Replace(boxComp, "%s", "b", 1),
			"badindex/piclib.versions.yaml": "v1.0.0: missing.yaml\n",
		})
		GinkgoT().Setenv(spec.LibraryEnv, dir)
		_, err := spec.LoadInclude("wrong", "", "", "")
		Expect(err).To(MatchError(ContainSubstring(`declares the name "other", it is included as "wrong"`)))
		_, err = spec.LoadInclude("badver", "", "", "")
		Expect(err).To(MatchError(ContainSubstring(`"1.2" is no version of a library`)))
		_, err = spec.Parse([]byte("include: [noname]\nelements: []\n"))
		Expect(err).To(MatchError(ContainSubstring("a version needs the name of the library")))
		_, err = spec.LoadInclude("badindex", "", "", "")
		Expect(err).To(MatchError(ContainSubstring("in the index of the library")))
		_, err = spec.Parse([]byte("version: 1\nelements: []\n"))
		Expect(err).To(MatchError(ContainSubstring("the format version is formatVersion")))
		_, err = spec.Parse([]byte("formatVersion: v2.0\nelements: []\n"))
		Expect(err).To(MatchError(ContainSubstring("written for format version v2.0, this program reads up to version v1.0")))
		Expect(Must(spec.Parse([]byte("formatVersion: v1.0\nname: mine\nversion: v0.1.0\nelements: []\n")))).NotTo(BeNil())
	})

	It("finds files and libraries relative to the including description", func() {
		dir := writeFiles(map[string]string{
			"doc/parts/b.yaml":    "components: {c: {elements: [{type: box}]}}\n",
			"doc/own/piclib.yaml": lib("own", "v1.0.0", "o"),
			"common/piclib.yaml":  lib("common", "", "k"),
			"doc/parts/other":     "components: {c: {elements: [{type: box}]}}\n",
		})
		d := filepath.Join(dir, "doc")
		for _, ref := range []string{"./parts/b.yaml", "./own", "../common"} {
			_, err := spec.LoadInclude(ref, "", d, "")
			Expect(err).NotTo(HaveOccurred(), ref)
		}
		l := Must(spec.LoadInclude("./own", "", d, ""))
		Expect(l.Root).To(Equal(d)) // the root of the library own (for libraries beside it)
		_, err := spec.LoadInclude("./parts/other", "", d, "")
		Expect(err).To(MatchError(ContainSubstring("no library in")))
		_, err = spec.LoadInclude("./parts/none.yaml", "", d, "")
		Expect(err).To(MatchError(ContainSubstring("no description ./parts/none.yaml")))
		// without ./ a file is a file of a library, never relative
		_, err = spec.LoadInclude("parts/b.yaml", "", d, "")
		Expect(err).To(MatchError(ContainSubstring("no description parts/b.yaml: no search roots of own libraries")))
		_, err = spec.LoadInclude("b.yaml", "", filepath.Join(d, "parts"), "")
		Expect(err).To(MatchError(ContainSubstring("is written ./b.yaml")))
		_, err = spec.LoadInclude("./parts/b.yaml", "^v1", d, "")
		Expect(err).To(MatchError(ContainSubstring("only possible for libraries")))
	})

	It("loads libraries from a search root given by URL", func() {
		var loaded []string
		old := spec.URLLoader
		DeferCleanup(func() { spec.URLLoader = old })
		spec.URLLoader = func(u string) ([]byte, error) {
			loaded = append(loaded, u)
			if strings.HasSuffix(u, "/piclib.yaml") {
				return []byte(lib("std/cloud", "v1.0.0", "d")), nil
			}
			return nil, fmt.Errorf("%s: 404: %w", u, spec.ErrNotFound)
		}
		GinkgoT().Setenv(spec.StandardLibraryEnv, "https://example.org/pics/lib/")
		l, err := spec.LoadInclude("std/cloud", "", "", "")
		Expect(err).NotTo(HaveOccurred())
		Expect(l.Dir).To(Equal("https://example.org/pics/lib/std/cloud/"))
		Expect(loaded).To(Equal([]string{"https://example.org/pics/lib/std/cloud/piclib.versions.yaml", "https://example.org/pics/lib/std/cloud/piclib.yaml"}))
	})

	It("finds libraries beside the including library", func() {
		old := spec.LibraryDirs
		DeferCleanup(func() { spec.LibraryDirs = old })
		spec.LibraryDirs = nil
		_, err := spec.LoadInclude("std/flag", "", "", "")
		Expect(err).To(MatchError(ContainSubstring("no standard library")))
		root := Must(filepath.Abs("../../lib"))
		// flags includes std/flag, found in the root of std/flags (lib)
		Expect(Must(spec.Parse([]byte("include: [flags: " + filepath.ToSlash(filepath.Join(root, "std", "flags")) + "]\nelements: [{type: flags:flag}]\n")))).NotTo(BeNil())
	})
})
