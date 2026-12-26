package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

const (
	tocStart = "<!-- toc -->"
	tocEnd   = "<!-- /toc -->"
)

var heading = regexp.MustCompile(`^(#{2,4})\s+(.*?)\s*#*\s*$`)

// anchorLine is an anchor of mdref ({{name}}): in the line before a heading
// it is the explicit anchor of the heading, stable against changes of the
// heading (mdref writes it as <a id="name"></a>).
var anchorLine = regexp.MustCompile(`^\{\{([a-z][a-z0-9.-]*)\}\}$`)

// explicitAnchor returns the explicit anchor of the heading in line i of
// lines, "" if it has none.
func explicitAnchor(lines []string, i int) string {
	if i > 0 {
		if m := anchorLine.FindStringSubmatch(strings.TrimSpace(lines[i-1])); m != nil {
			return m[1]
		}
	}
	return ""
}

// anchorOf returns the anchor of a link destination of the same document:
// #name or {{name}} (mdref), else "".
func anchorOf(dest string) string {
	if a, ok := strings.CutPrefix(dest, "#"); ok {
		return a
	}
	if strings.HasPrefix(dest, "{{") && strings.HasSuffix(dest, "}}") && !strings.Contains(dest, "}{") {
		return dest[2 : len(dest)-2]
	}
	return ""
}

// toc replaces the text between the toc markers of a markdown file by a
// table of contents of its headings (levels 2 to 4). It reports whether the
// file was changed.
func toc(file string) (bool, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return false, err
	}
	src := string(data)
	start := strings.Index(src, tocStart)
	end := strings.Index(src, tocEnd)
	if start < 0 || end < start {
		return false, fmt.Errorf("%s: no %s ... %s markers", file, tocStart, tocEnd)
	}

	var b bytes.Buffer
	b.WriteString(tocStart + "\n")
	seen := map[string]int{}
	fence := false
	lines := strings.Split(src, "\n")
	mdrefSource := strings.HasPrefix(filepath.ToSlash(file), "docsrc/")
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fence = !fence
			continue
		}
		m := heading.FindStringSubmatch(line)
		if fence || m == nil {
			continue
		}
		title := m[2]
		id := slug(title)
		if n := seen[id]; n > 0 {
			seen[id]++
			id = fmt.Sprintf("%s-%d", id, n)
		} else {
			seen[id] = 1
		}
		ref := "#" + id
		// explicit anchors in the sources of mdref (docsrc)
		if a := explicitAnchor(lines, i); a != "" && mdrefSource {
			ref = "{{" + a + "}}" // resolved by mdref
		} else if mdrefSource {
			fmt.Fprintf(os.Stderr, "warning: %s: heading %q without explicit anchor ({{name}} in the line before)\n", file, title)
		}
		indent := strings.Repeat("  ", len(m[1])-2)
		fmt.Fprintf(&b, "%s- [%s](%s)\n", indent, strings.ReplaceAll(title, "`", ""), ref)
	}
	out := src[:start] + b.String() + src[end:]
	if out == src {
		return false, nil
	}
	return true, os.WriteFile(file, []byte(out), 0o644)
}

// slug computes the GitHub anchor of a heading.
func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	return b.String()
}
