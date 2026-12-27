package spec_test

import (
	"os"
	"path/filepath"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mandelsoft/picture/pkg/spec"
)

var _ = Describe("library", func() {
	It("lists the entries of the library (one directory each)", func() {
		Expect(spec.LibraryNames()).To(ContainElements("cloud", "flags", "heart"))
		n, _, err := spec.LoadInclude("flags", "")
		Expect(err).NotTo(HaveOccurred())
		Expect(n).NotTo(BeNil())
	})

	It("finds entries of PICTURE_LIB as files and in directories", func() {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "flat.yaml"), []byte("components: {a: {elements: [{type: box}]}}\n"), 0o644)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(dir, "nested"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "nested", "nested.yaml"), []byte("components: {b: {elements: [{type: box}]}}\n"), 0o644)).To(Succeed())
		GinkgoT().Setenv(spec.LibraryEnv, dir)
		for name, d := range map[string]string{"flat": dir, "nested": filepath.Join(dir, "nested")} {
			_, got, err := spec.LoadInclude(name, "")
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(d))
		}
		Expect(Must(spec.Parse([]byte("include: [nested]\nelements: [{type: b}]\n")))).NotTo(BeNil())
	})

	It("finds further descriptions of entries, else files", func() {
		lib := GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(lib, "shapes"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(lib, "shapes", "more.yaml"), []byte("components: {m: {elements: [{type: box}]}}\n"), 0o644)).To(Succeed())
		GinkgoT().Setenv(spec.LibraryEnv, lib)
		n, d, err := spec.LoadInclude("shapes/more", "")
		Expect(err).NotTo(HaveOccurred())
		Expect(n).NotTo(BeNil())
		Expect(d).To(Equal(filepath.Join(lib, "shapes")))
		dir := GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(dir, "sub"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "sub", "file.yaml"), []byte("components: {c: {elements: [{type: box}]}}\n"), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "sub", "other"), []byte("components: {c: {elements: [{type: box}]}}\n"), 0o644)).To(Succeed())
		// a file relative to the including description, the extensions tried
		_, d, err = spec.LoadInclude("sub/file", dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(d).To(Equal(filepath.Join(dir, "sub")))
		// with extension only that one
		_, _, err = spec.LoadInclude("sub/file.pic", dir)
		Expect(err).To(MatchError(ContainSubstring("no description")))
		// a file without extension is not taken
		_, _, err = spec.LoadInclude("sub/other", dir)
		Expect(err).To(MatchError(ContainSubstring("no description")))
		_, _, err = spec.LoadInclude("flags/nothing", dir)
		Expect(err).To(HaveOccurred())
	})

	It("loads entries from a library given by URL", func() {
		var loaded []string
		old := spec.URLLoader
		DeferCleanup(func() { spec.URLLoader = old })
		spec.URLLoader = func(u string) ([]byte, error) {
			loaded = append(loaded, u)
			return []byte("components: {d: {elements: [{type: box}]}}\n"), nil
		}
		GinkgoT().Setenv(spec.LibraryEnv, "https://example.org/pics/lib/")
		_, d, err := spec.LoadInclude("cloud", "")
		Expect(err).NotTo(HaveOccurred())
		Expect(d).To(Equal("https://example.org/pics/lib/cloud/"))
		_, _, err = spec.LoadInclude("flags/more", "")
		Expect(err).NotTo(HaveOccurred())
		Expect(loaded).To(Equal([]string{"https://example.org/pics/lib/cloud/cloud.yaml", "https://example.org/pics/lib/flags/more.yaml"}))
	})

	It("finds entries beside the including description of a library", func() {
		old := spec.LibraryDirs
		DeferCleanup(func() { spec.LibraryDirs = old })
		spec.LibraryDirs = nil
		_, _, err := spec.LoadInclude("flag", "")
		Expect(err).To(MatchError(ContainSubstring("no library")))
		lib := Must(filepath.Abs("../../lib"))
		// flags/flags.yaml includes flag: lib/flag/flag.yaml
		_, d, err := spec.LoadInclude("flag", filepath.Join(lib, "flags"))
		Expect(err).NotTo(HaveOccurred())
		Expect(d).To(Equal(filepath.Join(lib, "flag")))
		Expect(Must(spec.Parse([]byte("include: [{name: flags, ref: " + filepath.ToSlash(filepath.Join(lib, "flags", "flags.yaml")) + "}]\nelements: [{type: flags:flag}]\n")))).NotTo(BeNil())
	})

	It("searches relative files in the search path", func() {
		dir := GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(dir, "shapes"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "shapes", "box.yaml"), []byte("components: {e: {elements: [{type: box}]}}"), 0o644)).To(Succeed())
		GinkgoT().Setenv(spec.LibraryEnv, dir)
		_, d, err := spec.LoadInclude("shapes/box.yaml", GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		Expect(d).To(Equal(filepath.Join(dir, "shapes")))
		_, _, err = spec.LoadInclude("cloud/cloud.yaml", "")
		Expect(err).NotTo(HaveOccurred())
		_, _, err = spec.LoadInclude("shapes/none.yaml", "")
		Expect(err).To(HaveOccurred())
	})
})
