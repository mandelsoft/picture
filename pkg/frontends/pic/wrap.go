package pic

import (
	"regexp"
	"strings"
)

// maxLine is the length of the lines written by FromYAML: longer
// statements are continued on the next lines (a backslash at the end of
// the line).
const maxLine = 100

// continuation is a line continuation in a source text: a backslash at
// the end of a line and the indentation of the next line.
var continuation = regexp.MustCompile(`\\[ \t\r]*\n[ \t]*`)

// joinLines removes the line continuations from a part of the source (the
// lexer skips them between tokens, the text of values is taken from the
// source).
func joinLines(s string) string {
	if !strings.Contains(s, "\\") {
		return s
	}
	return continuation.ReplaceAllString(s, "")
}

// wrap splits a line of a statement longer than max at blanks outside of
// strings, templates and comments into lines continued by a backslash: the
// continuation lines are indented by cont more than the first line.
func wrap(indent, s string, max int, cont string) []string {
	// a comment line is not continued: the next line would be a statement
	if len(indent)+len(s) <= max || strings.Contains(s, "\n") || strings.HasPrefix(s, "#") {
		return []string{indent + s}
	}
	// the possible breaks: blanks between tokens and in "..." strings (the
	// string is continued by the backslash, the blank stays in the string).
	// Their priority: 2 after commas and between the attributes of the
	// statement (outside of brackets), 0 after a colon (between a key and
	// its value), else 1.
	type brk struct {
		pos, prio int
	}
	prio := func(i int, top bool) int {
		switch {
		case s[i-1] == ':':
			return 0
		case top || s[i-1] == ',':
			return 2
		}
		return 1
	}
	var breaks []brk
	depth := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']' || c == '}':
			depth--
		case c == '"' || c == '\'':
			// skip the string
			for i++; i < len(s) && s[i] != c; i++ {
				switch {
				case c == '"' && s[i] == '\\':
					i++
				case c == '"' && s[i] == ' ' && i+1 < len(s) && s[i+1] != ' ' && s[i+1] != '\t' && s[i+1] != '"':
					breaks = append(breaks, brk{i, prio(i, false)})
				}
			}
		case c == '$' && i+1 < len(s) && s[i+1] == '{':
			// skip the template
			d := 0
			for ; i < len(s); i++ {
				if s[i] == '{' {
					d++
				} else if s[i] == '}' {
					d--
					if d == 0 {
						break
					}
				}
			}
		case c == '#' && i > 0 && s[i-1] == ' ' && i+1 < len(s) && s[i+1] == ' ':
			// a comment: no breaks in it
			i = len(s)
		case c == ' ' && i > 0 && s[i-1] != ' ' && i+1 < len(s) && s[i+1] != ' ':
			breaks = append(breaks, brk{i, prio(i, depth <= 0)})
		}
	}
	var res []string
	start, prefix := 0, indent
	for {
		limit := max - len(prefix) - 2 + start // room for " \"
		if len(s)-start <= max-len(prefix) {
			break
		}
		// the last break of the highest priority in the second half of the
		// limit, else the last break in the limit, else the first one
		cut, best, bp := -1, -1, -1
		for _, b := range breaks {
			if b.pos <= start {
				continue
			}
			if b.pos > limit {
				if cut < 0 {
					cut = b.pos
				}
				break
			}
			cut = b.pos
			if b.pos-start > (limit-start)/2 && b.prio >= bp {
				best, bp = b.pos, b.prio
			}
		}
		if best >= 0 {
			cut = best
		}
		if cut < 0 {
			break
		}
		res = append(res, prefix+s[start:cut]+" \\")
		start, prefix = cut+1, indent+cont
	}
	return append(res, prefix+s[start:])
}
