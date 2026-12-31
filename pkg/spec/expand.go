package spec

import (
	"fmt"
	"strings"

	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/scan"
)

// The composition of texts by ${...} templates is part of the YAML (and
// JSON) embedding of the expressions: the expression of a template is
// read by the expression parser on a scanner of the text, it ends at the
// closing brace.

// templateTokens is the token table of the scanner of templates: the
// tokens of the expressions and the braces of the template.
var templateTokens = scan.NewTokens(expr.Tokens, "{", "}")

// hasExpressions reports whether s contains ${...} (or the escape $${).
func hasExpressions(s string) bool {
	return strings.Contains(s, "${")
}

// template parses the expression of a template starting at s[start]
// (after "${") and returns it with the offset after the closing brace.
func template(s string, start int) (*expr.Expr, int, error) {
	sc := scan.New(s, scan.Space)
	sc.Tokens = templateTokens
	sc.Off = start
	// inside the braces of the template
	sc.Depth = 1
	e, err := expr.ParseAt(sc)
	if err != nil {
		return nil, 0, fmt.Errorf("%q: %w", s, err)
	}
	sc.Skip()
	if sc.EOF() || sc.Src[sc.Off] != '}' {
		if sc.EOF() {
			return nil, 0, fmt.Errorf("unterminated expression in %q", s)
		}
		return nil, 0, fmt.Errorf("%q: '}' expected after the expression %s at position %d", s, e, sc.Off+1)
	}
	return e, sc.Off + 1, nil
}

// expandPoint evaluates the ${...} expressions of a point expression: a
// template is part of its syntax. Adjacent to a name (a name character, a
// dot, @, a colon or a percent sign) it is a part of the name (b${i}.e,
// x.joint${k}, a.@${x}): its value must be a name, a number or a path of
// them. Otherwise it is an operand: its value is inserted as a whole, like
// in parentheses (2 * ${p} with p = "1 + 1" is 4). A point that is one
// template gets the value with its type.
func expandPoint(env *expr.Env, s string) (expr.Value, error) {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "${") {
		if e, end, err := template(t, 2); err == nil && end == len(t) {
			return e.Eval(env)
		}
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		switch {
		case strings.HasPrefix(s[i:], "$${"):
			b.WriteString("${")
			i += 3
		case strings.HasPrefix(s[i:], "${"):
			e, end, err := template(s, i+2)
			if err != nil {
				return nil, err
			}
			v, err := e.Eval(env)
			if err != nil {
				return nil, err
			}
			str, err := expr.String(v)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", s[i:end], err)
			}
			var prev, next byte
			if i > 0 {
				prev = s[i-1]
			}
			if end < len(s) {
				next = s[end]
			}
			switch {
			case templateInName(prev, true) || templateInName(next, false):
				if !nameValue(str) {
					return nil, fmt.Errorf("%s is part of a name: its value %q must be a name, a number or a path of them", s[i:end], str)
				}
				b.WriteString(str)
			case atomic(str):
				b.WriteString(str)
			default:
				// an operand: a whole
				b.WriteString("(" + str + ")")
			}
			i = end
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String(), nil
}

// templateInName reports whether a character next to a template makes it a
// part of a name (prev: the character before it).
func templateInName(c byte, prev bool) bool {
	switch {
	case c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9':
		return true
	case c == '.' || c == '@' || c == ':':
		return true
	case c == '}':
		// an adjacent template of a name
		return prev
	case c == '%' || c == '$':
		return !prev
	}
	return false
}

// nameValue reports whether a value can be part of a name: names,
// numbers, paths of them and anchors (rot.n, @-30, 40%).
func nameValue(s string) bool {
	for _, c := range s {
		if !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune(".@:-%*", c)) {
			return false
		}
	}
	return true
}

// atomic reports whether an operand needs no parentheses: a name, a path,
// a positive number, a length or a term in parentheses.
func atomic(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '(' && strings.HasSuffix(s, ")") {
		depth := 0
		for i, c := range s {
			switch c {
			case '(':
				depth++
			case ')':
				if depth--; depth == 0 && i != len(s)-1 {
					return false
				}
			}
		}
		return true
	}
	for _, c := range s {
		if !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune(".:@%*", c)) {
			return false
		}
	}
	return true
}

// expand evaluates the ${...} expressions in s. If s consists of exactly
// one expression, its value is returned with its type. Otherwise the
// values are inserted as text. $${ yields a literal ${.
func expand(env *expr.Env, s string) (expr.Value, error) {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "${") {
		if e, end, err := template(t, 2); err == nil && end == len(t) {
			return e.Eval(env)
		}
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		switch {
		case strings.HasPrefix(s[i:], "$${"):
			b.WriteString("${")
			i += 3
		case strings.HasPrefix(s[i:], "${"):
			e, end, err := template(s, i+2)
			if err != nil {
				return nil, err
			}
			v, err := e.Eval(env)
			if err != nil {
				return nil, err
			}
			str, err := expr.String(v)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", s[i:end], err)
			}
			b.WriteString(str)
			i = end
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String(), nil
}
