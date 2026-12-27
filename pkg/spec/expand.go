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
