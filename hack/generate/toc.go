package main

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"
)

const (
	tocStart = "<!-- toc -->"
	tocEnd   = "<!-- /toc -->"
)

var heading = regexp.MustCompile(`^(#{2,4})\s+(.*?)\s*#*\s*$`)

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
	for _, line := range strings.Split(src, "\n") {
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
		indent := strings.Repeat("  ", len(m[1])-2)
		fmt.Fprintf(&b, "%s- [%s](#%s)\n", indent, strings.ReplaceAll(title, "`", ""), id)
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
