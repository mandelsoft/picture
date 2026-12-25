package pic

import "strings"

// vectors rewrites the vectors of point expressions from the PIC notation
// (x, y) to the notation of the YAML format (x;y): commas on the top level
// of parentheses that do not follow a name (function calls) are replaced
// by ';'. Quoted strings and ${...} templates are kept.
func vectors(s string) string {
	if !strings.Contains(s, "(") {
		return s
	}
	b := []byte(s)
	var stack []bool // per open parenthesis: is a vector (no function call)
	for i := 0; i < len(b); i++ {
		switch c := b[i]; {
		case c == '"' || c == '\'':
			for i++; i < len(b) && b[i] != c; i++ {
				if c == '"' && b[i] == '\\' {
					i++
				}
			}
		case c == '$' && i+1 < len(b) && b[i+1] == '{':
			depth := 0
			for ; i < len(b); i++ {
				if b[i] == '{' {
					depth++
				} else if b[i] == '}' {
					if depth--; depth == 0 {
						break
					}
				}
			}
		case c == '(':
			stack = append(stack, i == 0 || !isNameChar(b[i-1]))
		case c == '[' || c == '{':
			stack = append(stack, false)
		case c == ')' || c == ']' || c == '}':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case c == ',':
			if len(stack) > 0 && stack[len(stack)-1] {
				b[i] = ';'
			}
		}
	}
	return string(b)
}

func isNameChar(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}
