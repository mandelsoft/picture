package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	examplesStart = "<!-- examples -->"
	examplesEnd   = "<!-- /examples -->"
)

// examplesTable replaces the text between the examples markers of a
// markdown file in dir by a table of all examples with a PIC version:
// written by hand or generated. It reports whether the file was changed.
func examplesTable(file string) (bool, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return false, err
	}
	src := string(data)
	start := strings.Index(src, examplesStart)
	end := strings.Index(src, examplesEnd)
	if start < 0 || end < start {
		return false, fmt.Errorf("%s: no %s ... %s markers", file, examplesStart, examplesEnd)
	}
	var pics []string
	for _, p := range []string{"examples/*.pic", "examples/*/*.pic"} {
		m, err := filepath.Glob(p)
		if err != nil {
			return false, err
		}
		pics = append(pics, m...)
	}
	sort.Strings(pics)
	rel, err := filepath.Rel(filepath.Dir(file), ".")
	if err != nil {
		return false, err
	}
	link := func(p string) string { return filepath.ToSlash(filepath.Join(rel, p)) }
	var b bytes.Buffer
	b.WriteString(examplesStart + "\n")
	b.WriteString("| example | PIC like | YAML | picture |\n|---|---|---|---|\n")
	for _, p := range pics {
		base := strings.TrimSuffix(p, ".pic")
		name := strings.TrimPrefix(filepath.ToSlash(base), "examples/")
		kind := ""
		if d, err := os.ReadFile(p); err == nil && !bytes.HasPrefix(d, []byte(picMarker)) {
			kind = " (by hand)"
		}
		img := base + ".png"
		if _, err := os.Stat(img); err != nil {
			img = base + ".svg"
		}
		fmt.Fprintf(&b, "| %s%s | [%s](%s) | [%s](%s) | [%s](%s) |\n", name, kind,
			filepath.Base(p), link(p), filepath.Base(base)+".yaml", link(base+".yaml"), filepath.Base(img), link(img))
	}
	res := src[:start] + b.String() + src[end:]
	if res == src {
		return false, nil
	}
	return true, os.WriteFile(file, []byte(res), 0o644)
}
