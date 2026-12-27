package expr

// Literals: texts that are expressions of literals with a numeric value.

import (
	"strconv"
	"strings"
)

// numericLiteral returns the value of a text that is an expression of
// literals with a numeric value (12, 2cm, 30% * 2, 2cm + 30%).
func numericLiteral(s string) (Value, bool) {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil, false
	}
	if f, err := strconv.ParseFloat(t, 64); err == nil {
		return f, true
	}
	n, err := parse(t)
	if err != nil {
		return nil, false
	}
	c, err := n.eval(&ctx{env: NewEnv(nil)})
	if err != nil || !isNumeric(c) {
		return nil, false
	}
	return c, true
}

// LiteralValue returns the value of a text that is an expression of
// literals with a numeric value (12, 2cm, 2cm + 30%).
func LiteralValue(s string) (Value, bool) { return numericLiteral(s) }
