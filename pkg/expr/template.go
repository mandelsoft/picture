package expr

import (
	"fmt"
	"strings"
)

// HasExpressions reports whether s contains ${...} (or the escape $${).
func HasExpressions(s string) bool {
	return strings.Contains(s, "${")
}

// exprEnd returns the index of the closing brace of an expression starting
// at s[start] (after "${"), respecting quoted strings and nested braces.
func exprEnd(s string, start int) int {
	depth := 0
	var quote byte
	for i := start; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '{':
			depth++
		case c == '}':
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

// Expand evaluates the ${...} expressions in s. If s consists of exactly
// one expression, its value is returned with its type. Otherwise the
// values are inserted as text. $${ yields a literal ${.
func (e *Env) Expand(s string) (Value, error) {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "${") {
		if end := exprEnd(t, 2); end == len(t)-1 {
			v, err := e.Eval(t[2:end])
			if err != nil {
				return nil, err
			}
			return v, nil
		}
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		switch {
		case strings.HasPrefix(s[i:], "$${"):
			b.WriteString("${")
			i += 3
		case strings.HasPrefix(s[i:], "${"):
			end := exprEnd(s, i+2)
			if end < 0 {
				return nil, fmt.Errorf("unterminated expression in %q", s)
			}
			v, err := e.Eval(s[i+2 : end])
			if err != nil {
				return nil, err
			}
			str, err := String(v)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", s[i:end+1], err)
			}
			b.WriteString(str)
			i = end + 1
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String(), nil
}
