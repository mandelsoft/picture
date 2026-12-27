package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	examplesStart = "<!-- examples -->"
	examplesEnd   = "<!-- /examples -->"
)

// examplesTable replaces the text between the examples markers of a
// markdown source file of docsrc by a table of all examples with a version
// in the format given by ext (.pic or .go): written by hand or generated.
// Its links are relative to the generated file (the source path without
// docsrc), the sections of the main README describing the examples are
// referenced by their anchors. It reports whether the file was changed.
func examplesTable(file, ext string) (bool, error) {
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
	sections, err := exampleSections("docsrc/README.md")
	if err != nil {
		return false, err
	}
	var files []string
	for _, p := range []string{"examples/*" + ext, "examples/*/*" + ext} {
		m, err := filepath.Glob(p)
		if err != nil {
			return false, err
		}
		files = append(files, m...)
	}
	sort.Strings(files)
	target, err := filepath.Rel("docsrc", file)
	if err != nil {
		return false, err
	}
	rel, err := filepath.Rel(filepath.Dir(target), ".")
	if err != nil {
		return false, err
	}
	link := func(p string) string { return filepath.ToSlash(filepath.Join(rel, p)) }
	format := map[string]string{".pic": "PIC like", ".go": "Go"}[ext]
	var b bytes.Buffer
	b.WriteString(examplesStart + "\n")
	fmt.Fprintf(&b, "| example | %s | YAML | picture | described in |\n|---|---|---|---|---|\n", format)
	for _, p := range files {
		base := strings.TrimSuffix(p, ext)
		if _, err := os.Stat(base + ".yaml"); err != nil {
			continue
		}
		name := strings.TrimPrefix(filepath.ToSlash(base), "examples/")
		kind := ""
		if ext == ".pic" {
			if d, err := os.ReadFile(p); err == nil && !bytes.HasPrefix(d, []byte(picMarker)) {
				kind = " (by hand)"
			}
		}
		img := base + ".png"
		if _, err := os.Stat(img); err != nil {
			img = base + ".svg"
		}
		var refs []string
		for _, sec := range sections[filepath.ToSlash(base+".yaml")] {
			refs = append(refs, fmt.Sprintf("[%s]({{%s}})", sec.title, sec.anchor))
		}
		fmt.Fprintf(&b, "| %s%s | [%s](%s) | [%s](%s) | [%s](%s) | %s |\n", name, kind,
			filepath.Base(p), link(p), filepath.Base(base)+".yaml", link(base+".yaml"), filepath.Base(img), link(img), strings.Join(refs, ", "))
	}
	res := src[:start] + b.String() + src[end:]
	if res == src {
		return false, nil
	}
	return true, os.WriteFile(file, []byte(res), 0o644)
}

// section is a section of the main README.
type section struct {
	anchor, title string
}

var includeExample = regexp.MustCompile(`{{include}{../(examples/[^}]+.yaml)}}`)

// exampleSections returns the sections of a docsrc markdown file per
// included example (the explicit anchor of the last heading before the
// include).
func exampleSections(file string) (map[string][]section, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	res := map[string][]section{}
	lines := strings.Split(string(data), "\n")
	var cur section
	fence := false
	for i, l := range lines {
		if strings.HasPrefix(l, "```") {
			fence = !fence
		}
		if !fence && strings.HasPrefix(l, "#") {
			if a := explicitAnchor(lines, i); a != "" {
				cur = section{a, strings.TrimSpace(strings.TrimLeft(l, "#"))}
			}
		}
		if m := includeExample.FindStringSubmatch(l); m != nil && cur.anchor != "" {
			found := false
			for _, s := range res[m[1]] {
				found = found || s == cur
			}
			if !found {
				res[m[1]] = append(res[m[1]], cur)
			}
		}
	}
	return res, nil
}
