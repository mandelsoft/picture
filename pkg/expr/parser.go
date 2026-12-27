package expr

// The parser of expressions on a scanner.

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/scan"
)

// Check checks the syntax of an expression without evaluating it.
func Check(src string) error {
	_, err := parse(src)
	return err
}

// parser parses an expression on a scanner. In prefix mode it parses the
// longest expression at the offset: an operator is taken only if a valid
// operand follows (outside brackets), the expression ends where the source
// cannot continue it.
type parser struct {
	*scan.Scanner
	prefix bool
	// base is the bracket depth of the scanner at the start (the brackets of
	// the embedding)
	base int
}

// Tokens are the operators and punctuation of the expressions: the token
// table of a scanner for expressions must contain them.
var Tokens = scan.NewTokens("||", "&&", "==", "!=", "<=", ">=", "<", ">", "+", "-", "*", "/", "!", "?", ":", "(", ")", "[", "]", ",", ".")

func parse(s string) (node, error) {
	sc := scan.New(s, nil)
	sc.Tokens = Tokens
	p := &parser{Scanner: sc}
	n, err := p.expr()
	if err != nil {
		return nil, fmt.Errorf("expression %q: %w", s, err)
	}
	if p.skip(); p.Off < len(p.Src) {
		return nil, fmt.Errorf("expression %q: %w", s, p.Errorf(p.Off, "unexpected %q", p.Src[p.Off]))
	}
	return n, nil
}

// Expr is a parsed expression.
type Expr struct {
	n   node
	src string
}

// Parse parses an expression.
func Parse(src string) (*Expr, error) {
	n, err := parse(src)
	if err != nil {
		return nil, err
	}
	return &Expr{n, src}, nil
}

// ParseAt parses the longest expression at the offset of a scanner (after
// white space) and leaves the scanner after it. The expression ends where
// the source cannot continue it: a name after an operand, an operator
// without operand, an unmatched closing bracket or the end of the white
// space of the scanner (a line break outside brackets in PIC). Errors are
// *scan.Error with the offset in the source.
func ParseAt(s *scan.Scanner) (*Expr, error) {
	if !s.Tokens.Contains(Tokens) {
		return nil, fmt.Errorf("the token table of the scanner does not contain the tokens of the expressions")
	}
	p := &parser{Scanner: s, prefix: true, base: s.Depth}
	p.skip()
	start := p.Off
	n, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &Expr{n, s.Src[start:p.Off]}, nil
}

// Eval evaluates the expression.
func (e *Expr) Eval(env *Env) (Value, error) { return e.n.eval(&ctx{env: env}) }

// String returns the source of the expression.
func (e *Expr) String() string { return e.src }

func (p *parser) skip() { p.Skip() }

// back reports whether a failed continuation ends the expression (prefix
// mode outside brackets): the offset is reset.
func (p *parser) back(off int) bool {
	if p.prefix && p.Depth == p.base {
		p.Off = off
		return true
	}
	return false
}

// accept consumes one of the given operators.
func (p *parser) accept(ops ...string) string {
	off := p.Off
	p.skip()
	// the longest token of the source (<= is no <, -> of PIC is no -)
	t := p.Token()
	for _, o := range ops {
		if t == o {
			p.Off += len(o)
			return o
		}
	}
	// no operator: the white space stays (the end of a prefix)
	p.Off = off
	return ""
}

func (p *parser) errorf(format string, args ...any) error {
	return p.Errorf(p.Off, format, args...)
}

func (p *parser) expr() (node, error) {
	c, err := p.or()
	if err != nil {
		return nil, err
	}
	off := p.Off
	if p.accept("?") == "" {
		return c, nil
	}
	t, err := p.expr()
	if err == nil && p.accept(":") == "" {
		err = p.errorf("':' expected")
	}
	var f node
	if err == nil {
		f, err = p.expr()
	}
	if err != nil {
		if p.back(off) {
			return c, nil
		}
		return nil, err
	}
	return cond{c, t, f}, nil
}

func (p *parser) binaryLevel(next func() (node, error), ops ...string) (node, error) {
	l, err := next()
	if err != nil {
		return nil, err
	}
	for {
		off := p.Off
		op := p.accept(ops...)
		if op == "" {
			return l, nil
		}
		r, err := next()
		if err != nil {
			if p.back(off) {
				return l, nil
			}
			return nil, err
		}
		l = binary{op, l, r}
	}
}

func (p *parser) or() (node, error) { return p.binaryLevel(p.and, "||") }

func (p *parser) and() (node, error) { return p.binaryLevel(p.cmp, "&&") }

func (p *parser) cmp() (node, error) {
	return p.binaryLevel(p.add, "==", "!=", "<=", ">=", "<", ">")
}

func (p *parser) add() (node, error) { return p.binaryLevel(p.mul, "+", "-") }

func (p *parser) mul() (node, error) { return p.binaryLevel(p.dim, "*", "/") }

// dim parses a dimension a x b: x binds stronger than the other operators
// (100x50 * 2 is (200, 100)), its operands are unary expressions (10x-5).
func (p *parser) dim() (node, error) {
	l, err := p.unary()
	if err != nil {
		return nil, err
	}
	off := p.Off
	p.skip()
	if !p.dimX(p.Off) {
		p.Off = off
		return l, nil
	}
	p.Off++
	r, err := p.unary()
	if err != nil {
		if p.back(off) {
			return l, nil
		}
		return nil, err
	}
	return dimension{l, r}, nil
}

// dimX reports whether the operator x of dimensions is at an offset: an x
// not followed by a letter (5cmx5cm, 100x50, w x h).
func (p *parser) dimX(i int) bool {
	return i < len(p.Src) && p.Src[i] == 'x' && (i+1 >= len(p.Src) || !isIdentStart(p.Src[i+1]))
}

// unitNames are the units of lengths and angles, longest first.
var unitTokens = func() scan.Tokens {
	var names []any
	for u := range units {
		names = append(names, u)
	}
	return scan.NewTokens(names...)
}()

// unit reads the unit directly following a number: the longest unit (5cmx5cm
// is 5cm x 5cm, 5inch is no unit).
func (p *parser) unit() (string, error) {
	for _, u := range unitTokens {
		if !strings.HasPrefix(p.Src[p.Off:], u) {
			continue
		}
		if e := p.Off + len(u); e < len(p.Src) && (isIdentStart(p.Src[e]) || isDigit(p.Src[e])) && !p.dimX(e) {
			continue
		}
		p.Off += len(u)
		return u, nil
	}
	if p.Off < len(p.Src) && isIdentStart(p.Src[p.Off]) && !p.dimX(p.Off) {
		start := p.Off
		u := p.ident()
		p.Off = start
		return "", p.errorf("unknown unit %q (%s)", u, unitNames())
	}
	return "", nil
}

func (p *parser) unary() (node, error) {
	if op := p.accept("-", "+", "!"); op != "" {
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		return unary{op, x}, nil
	}
	return p.postfix()
}

func (p *parser) postfix() (node, error) {
	n, err := p.primary()
	if err != nil {
		return nil, err
	}
	for {
		off := p.Off
		switch p.accept("[", ".") {
		case "[":
			p.Depth++
			i, err := p.expr()
			if err == nil && p.accept("]") == "" {
				err = p.errorf("']' expected")
			}
			p.Depth--
			if err != nil {
				return nil, err
			}
			n = index{n, i}
		case ".":
			p.skip()
			name := p.ident()
			if name == "" {
				if p.back(off) {
					return n, nil
				}
				return nil, p.errorf("field name expected")
			}
			n = field{n, name}
		default:
			return n, nil
		}
	}
}

func isIdentStart(c byte) bool { return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func (p *parser) ident() string {
	start := p.Off
	if p.Off < len(p.Src) && isIdentStart(p.Src[p.Off]) {
		p.Off++
		for p.Off < len(p.Src) && (isIdentStart(p.Src[p.Off]) || isDigit(p.Src[p.Off])) {
			p.Off++
		}
	}
	return p.Src[start:p.Off]
}

func (p *parser) args(end string) ([]node, error) {
	var args []node
	if p.accept(end) != "" {
		return args, nil
	}
	for {
		a, err := p.expr()
		if err != nil {
			return nil, err
		}
		args = append(args, a)
		if p.accept(end) != "" {
			return args, nil
		}
		if p.accept(",") == "" {
			return nil, p.errorf("',' or '%s' expected", end)
		}
	}
}

func (p *parser) primary() (node, error) {
	p.skip()
	if p.Off >= len(p.Src) {
		return nil, p.errorf("unexpected end")
	}
	c := p.Src[p.Off]
	switch {
	case c == '(':
		p.Off++
		p.Depth++
		n, err := p.expr()
		if err == nil && p.accept(",") != "" {
			// a dimension (a, b)
			var y node
			if y, err = p.expr(); err == nil {
				n = dimension{n, y}
			}
		}
		if err == nil && p.accept(")") == "" {
			err = p.errorf("')' expected")
		}
		p.Depth--
		if err != nil {
			return nil, err
		}
		return n, nil
	case c == '[':
		p.Off++
		p.Depth++
		elems, err := p.args("]")
		p.Depth--
		if err != nil {
			return nil, err
		}
		return list{elems}, nil
	case c == '"' || c == '\'':
		return p.str(c)
	case isDigit(c) || c == '.':
		start := p.Off
		for p.Off < len(p.Src) && (isDigit(p.Src[p.Off]) || p.Src[p.Off] == '.') {
			p.Off++
		}
		if p.Off < len(p.Src) && (p.Src[p.Off] == 'e' || p.Src[p.Off] == 'E') {
			q := p.Off + 1
			if q < len(p.Src) && (p.Src[q] == '+' || p.Src[q] == '-') {
				q++
			}
			if q < len(p.Src) && isDigit(p.Src[q]) {
				p.Off = q
				for p.Off < len(p.Src) && isDigit(p.Src[p.Off]) {
					p.Off++
				}
			}
		}
		f, err := strconv.ParseFloat(p.Src[start:p.Off], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q", p.Src[start:p.Off])
		}
		if p.Off < len(p.Src) && p.Src[p.Off] == '%' {
			p.Off++
			return literal{Ratio(f / 100)}, nil
		}
		if strings.HasPrefix(p.Src[p.Off:], "°") {
			p.Off += len("°")
			return literal{Quantity{KindAngle, f, "°"}}, nil
		}
		u, err := p.unit()
		if err != nil {
			return nil, err
		}
		if u != "" {
			q, err := In(f, u)
			if err != nil {
				return nil, p.errorf("%s", err)
			}
			return literal{q}, nil
		}
		return literal{f}, nil
	case isIdentStart(c):
		name := p.ident()
		if p.Off < len(p.Src) && p.Src[p.Off] == '(' {
			p.Off++
			p.Depth++
			args, err := p.args(")")
			p.Depth--
			if err != nil {
				return nil, err
			}
			return call{name, args}, nil
		}
		return ident{name}, nil
	}
	return nil, p.errorf("unexpected %q", c)
}

func (p *parser) str(q byte) (node, error) {
	p.Off++
	var b strings.Builder
	for p.Off < len(p.Src) {
		c := p.Src[p.Off]
		switch {
		case c == q:
			p.Off++
			return literal{b.String()}, nil
		case c == '\\' && p.Off+1 < len(p.Src):
			p.Off++
			switch e := p.Src[p.Off]; e {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(e)
			}
		default:
			b.WriteByte(c)
		}
		p.Off++
	}
	return nil, p.errorf("unterminated string")
}
