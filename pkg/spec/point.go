package spec

import (
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/expr"
)

// TermKind is the kind of a term in a point expression.
type TermKind int

const (
	// TermVec is an absolute vector (x;y).
	TermVec TermKind = iota
	// TermPolar is a vector given by length and angle (len@angle).
	TermPolar
	// TermRef is an anchor of another element (name.anchor).
	TermRef
	// TermExpr is a computed vector (products, functions, vectors of
	// expressions), see PExpr.
	TermExpr
)

// Term is a summand of a point expression.
type Term struct {
	Sign   float64
	Kind   TermKind
	X, Y   float64
	Length float64
	Angle  float64
	// Ref is the referenced element.
	Ref string
	// Path are the further name components: names of nested elements of
	// component instances, optionally followed by an anchor name.
	Path []string
	// Anchor is an anchor given by special syntax: @angle, * or n%.
	Anchor string
	// Expr is the expression of a TermExpr.
	Expr *PExpr
}

// IsClipAnchor reports whether an anchor denotes clip mode.
func IsClipAnchor(a string) bool {
	return a == "*" || strings.EqualFold(a, "clip")
}

// MayClip reports whether the term might reference an element in clip mode
// (name.* or name.clip): the point is the intersection of the element's
// border with the line towards the neighbour point.
func (t Term) MayClip() bool {
	return t.Kind == TermRef && (t.Anchor == "*" || (len(t.Path) > 0 && IsClipAnchor(t.Path[len(t.Path)-1])))
}

// Point is a point expression, for example
//
//	100,50              absolute coordinates
//	a                   center of element a
//	a.ne                compass anchor of element a
//	a.@30               border point of a in direction 30°
//	a.v2                second vertex of a
//	l.30%               point at 30% of the length of line l
//	a.*                 a in clip mode (line end points only)
//	s.box.ne            anchor of element box of the component instance s
//	a.e + (20,0)        anchor plus offset
//	a.s - 10@90         anchor minus polar vector (length 10, angle 90°)
type Point struct {
	Src   string
	Terms []Term
	// Outer is the number of component instances the point is evaluated
	// outside of: points of element specifications given as parameter
	// values are evaluated at the call site (see MarkOuter).
	Outer int
}

// NewPoint returns an absolute point.
func NewPoint(x, y float64) *Point {
	return &Point{
		Src:   fmt.Sprintf("%g,%g", x, y),
		Terms: []Term{{Sign: 1, Kind: TermVec, X: x, Y: y}},
	}
}

func (p *Point) String() string { return p.Src }

// UnmarshalYAML accepts an expression string, a sequence [x, y]
// or a mapping {x: .., y: ..}.
func (p *Point) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		q, err := ParsePoint(n.Value)
		if err != nil {
			return Errorf(PosOf(n), "%w", err)
		}
		*p = *q
	default:
		var v Vec2
		if err := v.UnmarshalYAML(n); err != nil {
			return err
		}
		*p = *NewPoint(v.X, v.Y)
	}
	p.Outer = outerLevel(n)
	return nil
}

// ParsePoint parses a point expression.
func ParsePoint(s string) (*Point, error) {
	p := &parser{s: s}
	terms, err := p.expr()
	if err != nil {
		return nil, fmt.Errorf("invalid point %q: %w", s, err)
	}
	return &Point{Src: s, Terms: terms}, nil
}

type parser struct {
	s   string
	pos int
}

func (p *parser) peek() byte {
	for p.pos < len(p.s) && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t') {
		p.pos++
	}
	if p.pos >= len(p.s) {
		return 0
	}
	return p.s[p.pos]
}

func isDigit(c byte) bool      { return c >= '0' && c <= '9' }
func isIdentStart(c byte) bool { return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isIdent(c byte) bool      { return isIdentStart(c) || isDigit(c) }

func (p *parser) number(signed bool) (float64, error) {
	p.peek()
	start := p.pos
	if signed && p.pos < len(p.s) && (p.s[p.pos] == '-' || p.s[p.pos] == '+') {
		p.pos++
	}
	digits := 0
	for p.pos < len(p.s) && (isDigit(p.s[p.pos]) || p.s[p.pos] == '.') {
		p.pos++
		digits++
	}
	if digits == 0 {
		return 0, fmt.Errorf("number expected at position %d", start+1)
	}
	v, err := strconv.ParseFloat(p.s[start:p.pos], 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", p.s[start:p.pos])
	}
	return v, nil
}

func (p *parser) expect(c byte) error {
	if p.peek() != c {
		return fmt.Errorf("%q expected at position %d", c, p.pos+1)
	}
	p.pos++
	return nil
}

func (p *parser) ident() string {
	p.peek()
	start := p.pos
	if p.pos < len(p.s) && isIdentStart(p.s[p.pos]) {
		p.pos++
		for p.pos < len(p.s) && isIdent(p.s[p.pos]) {
			p.pos++
		}
	}
	return p.s[start:p.pos]
}

func (p *parser) expr() ([]Term, error) {
	var terms []Term
	for first := true; ; first = false {
		c := p.peek()
		if c == 0 {
			if first {
				return nil, fmt.Errorf("empty expression")
			}
			return terms, nil
		}
		sign := 1.0
		if c == '+' || c == '-' {
			if c == '-' {
				sign = -1
			}
			p.pos++
		} else if !first {
			return nil, fmt.Errorf("unexpected %q at position %d", c, p.pos+1)
		}
		t, err := p.term(sign, first)
		if err != nil {
			return nil, err
		}
		terms = append(terms, t)
	}
}

// term parses a summand of the top level sum: a product of factors.
// Simple factors (vectors, polar vectors and references) keep their own
// term kinds, everything else becomes an expression term.
func (p *parser) term(sign float64, first bool) (Term, error) {
	e, bare, err := p.product(false)
	if err != nil {
		return Term{}, err
	}
	if e.Op == "num" {
		return Term{}, fmt.Errorf("a number is no point (use (x;y), x;y or length@angle)")
	}
	if e.Op == "term" {
		t := *e.Term
		if bare && first && t.Kind == TermVec {
			// a leading sign belongs to the x coordinate: -5,3
			t.X *= sign
			return t, nil
		}
		t.Sign = sign
		return t, nil
	}
	return Term{Sign: sign, Kind: TermExpr, Expr: e}, nil
}

// sum parses a sum inside parentheses or function arguments.
func (p *parser) sum() (*PExpr, error) {
	l, _, err := p.product(true)
	if err != nil {
		return nil, err
	}
	for {
		c := p.peek()
		if c != '+' && c != '-' {
			return l, nil
		}
		p.pos++
		r, _, err := p.product(true)
		if err != nil {
			return nil, err
		}
		l = &PExpr{Op: string(c), Args: []*PExpr{l, r}}
	}
}

// product parses factors combined by * and /. bare reports a single bare
// vector x;y.
func (p *parser) product(nested bool) (*PExpr, bool, error) {
	l, bare, err := p.unary(nested)
	if err != nil {
		return nil, false, err
	}
	for {
		c := p.peek()
		if c != '*' && c != '/' {
			return l, bare, nil
		}
		p.pos++
		r, _, err := p.unary(nested)
		if err != nil {
			return nil, false, err
		}
		l, bare = &PExpr{Op: string(c), Args: []*PExpr{l, r}}, false
	}
}

func (p *parser) unary(nested bool) (*PExpr, bool, error) {
	if nested {
		switch p.peek() {
		case '-':
			p.pos++
			x, _, err := p.unary(nested)
			if err != nil {
				return nil, false, err
			}
			if x.Op == "num" {
				return &PExpr{Op: "num", Num: -x.Num}, false, nil
			}
			return &PExpr{Op: "neg", Args: []*PExpr{x}}, false, nil
		case '+':
			p.pos++
			return p.unary(nested)
		}
	}
	return p.primary(nested)
}

func (p *parser) primary(nested bool) (*PExpr, bool, error) {
	c := p.peek()
	switch {
	case c == '(':
		p.pos++
		x, err := p.sum()
		if err != nil {
			return nil, false, err
		}
		if p.peek() == ')' {
			p.pos++
			return x, false, nil
		}
		// (x;y): ';' has no meaning in YAML flow collections, so no quoting is needed
		if err := p.separator(); err != nil {
			return nil, false, err
		}
		y, err := p.sum()
		if err != nil {
			return nil, false, err
		}
		if err := p.expect(')'); err != nil {
			return nil, false, err
		}
		if x.Op == "num" && y.Op == "num" {
			return &PExpr{Op: "term", Term: &Term{Sign: 1, Kind: TermVec, X: x.Num, Y: y.Num}}, false, nil
		}
		return &PExpr{Op: "vec", Args: []*PExpr{x, y}}, false, nil
	case isDigit(c) || c == '.':
		v, err := p.number(false)
		if err != nil {
			return nil, false, err
		}
		if p.pos < len(p.s) {
			switch p.s[p.pos] {
			case ',':
				if !nested {
					return nil, false, fmt.Errorf("vector components are separated by ';', not ',' (position %d)", p.pos+1)
				}
			case ';':
				if nested {
					// separator of a vector in parentheses
					break
				}
				p.pos++
				y, err := p.number(true)
				if err != nil {
					return nil, false, err
				}
				return &PExpr{Op: "term", Term: &Term{Sign: 1, Kind: TermVec, X: v, Y: y}}, true, nil
			case '@':
				p.pos++
				a, err := p.number(true)
				if err != nil {
					return nil, false, err
				}
				return &PExpr{Op: "term", Term: &Term{Sign: 1, Kind: TermPolar, Length: v, Angle: a}}, false, nil
			case '%':
				p.pos++
				v /= 100
			}
		}
		return &PExpr{Op: "num", Num: v}, false, nil
	case isIdentStart(c):
		start := p.pos
		name := p.ident()
		if p.pos < len(p.s) && p.s[p.pos] == '(' {
			p.pos++
			call := &PExpr{Op: "call", Name: name}
			if p.peek() == ')' {
				p.pos++
				return call, false, nil
			}
			for {
				a, err := p.sum()
				if err != nil {
					return nil, false, err
				}
				call.Args = append(call.Args, a)
				if p.peek() == ')' {
					p.pos++
					return call, false, nil
				}
				if err := p.expect(','); err != nil {
					return nil, false, err
				}
			}
		}
		p.pos = start
		t, err := p.ref()
		if err != nil {
			return nil, false, err
		}
		return &PExpr{Op: "term", Term: &t}, false, nil
	case c == 0:
		return nil, false, fmt.Errorf("unexpected end of expression")
	default:
		return nil, false, fmt.Errorf("unexpected %q at position %d", c, p.pos+1)
	}
}

func (p *parser) ref() (Term, error) {
	t := Term{Sign: 1, Kind: TermRef, Ref: p.ident()}
	for p.pos < len(p.s) && p.s[p.pos] == '.' {
		if t.Anchor != "" {
			return Term{}, fmt.Errorf("anchor %s must be the last component (position %d)", t.Anchor, p.pos+1)
		}
		p.pos++
		switch c := p.peek(); {
		case c == '@':
			p.pos++
			a, err := p.number(true)
			if err != nil {
				return Term{}, err
			}
			t.Anchor = "@" + strconv.FormatFloat(a, 'g', -1, 64)
		case c == '*':
			p.pos++
			t.Anchor = "*"
		case isDigit(c):
			v, err := p.number(false)
			if err != nil {
				return Term{}, err
			}
			// position along a line: percentage (30%) or fraction (0.3)
			if p.pos < len(p.s) && p.s[p.pos] == '%' {
				p.pos++
				t.Anchor = strconv.FormatFloat(v, 'g', -1, 64) + "%"
			} else {
				t.Anchor = strconv.FormatFloat(v, 'g', -1, 64)
			}
		default:
			id := p.ident()
			if id == "" {
				return Term{}, fmt.Errorf("name or anchor expected at position %d", p.pos+1)
			}
			t.Path = append(t.Path, id)
		}
	}
	return t, nil
}

// PExpr is a node of a point expression. It computes a number or a vector.
//
//	num     number Num
//	term    vector, polar vector or reference Term
//	vec     vector with computed components Args[0], Args[1]
//	+ - * / binary operations on Args
//	neg     negation of Args[0]
//	call    function Name with Args
type PExpr struct {
	Op   string
	Num  float64
	Term *Term
	Name string
	Args []*PExpr
}

// outerTag marks points of element specifications given as parameter
// values: !outer<n> for n component instances outside.
const outerTag = "!outer"

func outerLevel(n *yaml.Node) int {
	if !strings.HasPrefix(n.Tag, outerTag) {
		return 0
	}
	l, err := strconv.Atoi(strings.TrimPrefix(n.Tag, outerTag))
	if err != nil {
		return 0
	}
	return l
}

// pointFields are the fields of element specifications holding points.
var pointFields = map[string]bool{"at": true, "from": true, "to": true, "via": true, "around": true}

// MarkOuter returns a copy of an element specification given as parameter
// value whose points (at, from, to, via, around) are evaluated one
// component instance further outside: at the call site.
func MarkOuter(n *yaml.Node) *yaml.Node {
	c := expr.CopyNode(n)
	if c.Kind != yaml.MappingNode {
		return c
	}
	mark := func(v *yaml.Node) {
		v.Tag = fmt.Sprintf("%s%d", outerTag, outerLevel(v)+1)
	}
	for i := 0; i+1 < len(c.Content); i += 2 {
		k, v := c.Content[i].Value, c.Content[i+1]
		if !pointFields[k] {
			continue
		}
		if (k == "via" || k == "around") && v.Kind == yaml.SequenceNode {
			for _, e := range v.Content {
				mark(e)
			}
			continue
		}
		mark(v)
	}
	return c
}

// separator expects the separator of vector components: ';'. Commas and
// spaces are reported with a hint.
func (p *parser) separator() error {
	switch c := p.peek(); c {
	case ';':
		p.pos++
		return nil
	case ',':
		return fmt.Errorf("vector components are separated by ';', not ',' (position %d)", p.pos+1)
	case 0:
		return fmt.Errorf("')' expected at end of expression")
	default:
		return fmt.Errorf("vector components are separated by ';' (position %d: %q)", p.pos+1, string(c))
	}
}
