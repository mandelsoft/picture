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
	// List are the points of a list of points (from and to of branched
	// lines), Terms is empty then.
	List []*Point
	// Relative is set for points relative to the previous point of a line
	// (a leading +: via: [+40@0], to: +(30;0)): Terms is the offset.
	Relative bool
}

// Points returns the points of a point: the points of a list, else the
// point itself.
func (p *Point) Points() []*Point {
	if p == nil {
		return nil
	}
	if len(p.List) > 0 {
		return p.List
	}
	return []*Point{p}
}

// isVector reports whether a sequence is a vector [x, y]: two numbers (or
// expressions of numbers, not point expressions with names).
func isVector(n *yaml.Node) bool {
	if len(n.Content) != 2 {
		return false
	}
	for _, e := range n.Content {
		if e.Kind != yaml.ScalarNode {
			return false
		}
		if _, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(e.Value), "%"), 64); err != nil {
			// a length with unit: 2cm
			if q, ok := expr.ParseQuantity(e.Value); !ok || q.Kind != expr.KindLength {
				return false
			}
		}
	}
	return true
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
// or a mapping {x: .., y: ..}. Other sequences are lists of points (List,
// for from and to of branched lines): [a.s, b.s], [[0, 0], [10, 20]].
func (p *Point) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.SequenceNode && !isVector(n) {
		*p = Point{}
		var src []string
		for _, e := range n.Content {
			q := &Point{}
			if err := q.UnmarshalYAML(e); err != nil {
				return err
			}
			if q.Outer == 0 {
				q.Outer = outerLevel(n)
			}
			if len(q.List) > 0 {
				return Errorf(PosOf(e), "a list of points cannot contain lists")
			}
			p.List = append(p.List, q)
			src = append(src, q.Src)
		}
		if len(p.List) == 0 {
			return Errorf(PosOf(n), "an empty list of points")
		}
		p.Src = "[" + strings.Join(src, ", ") + "]"
		p.Outer = outerLevel(n)
		return nil
	}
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
	src := s
	rel := false
	if t := strings.TrimLeft(s, " \t"); strings.HasPrefix(t, "+") && len(strings.TrimSpace(t[1:])) > 0 {
		// relative to the previous point of a line
		rel = true
		s = t[1:]
	}
	p := &parser{s: s}
	terms, err := p.expr()
	if err != nil {
		return nil, fmt.Errorf("invalid point %q: %w", src, err)
	}
	return &Point{Src: src, Terms: terms, Relative: rel}, nil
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

// unit reads the unit of a number of a kind (length or angle) and returns
// the value in px or degrees: 2cm, 45deg, 0.5rad.
func (p *parser) unit(v float64, kind expr.Kind) (float64, error) {
	start := p.pos
	u := ""
	if strings.HasPrefix(p.s[p.pos:], "°") {
		u = "°"
		p.pos += len(u)
	} else {
		for p.pos < len(p.s) && (p.s[p.pos] >= 'a' && p.s[p.pos] <= 'z') {
			p.pos++
		}
		u = p.s[start:p.pos]
	}
	if u == "" {
		return v, nil
	}
	q, err := expr.In(v, u)
	if err != nil {
		return 0, fmt.Errorf("unknown unit %q at position %d", u, start+1)
	}
	if q.Kind != kind {
		return 0, fmt.Errorf("%s expected at position %d, found %s", article(kind), start+1, q)
	}
	return q.V, nil
}

// length reads a number with an optional length unit (px).
func (p *parser) length(signed bool) (float64, error) {
	v, err := p.number(signed)
	if err != nil {
		return 0, err
	}
	return p.unit(v, expr.KindLength)
}

// angle reads a number with an optional angle unit (degrees).
func (p *parser) angle(signed bool) (float64, error) {
	v, err := p.number(signed)
	if err != nil {
		return 0, err
	}
	return p.unit(v, expr.KindAngle)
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
		if p.pos < len(p.s) && p.s[p.pos] != '%' {
			// a length: 2cm
			if v, err = p.unit(v, expr.KindLength); err != nil {
				return nil, false, err
			}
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
				y, err := p.length(true)
				if err != nil {
					return nil, false, err
				}
				return &PExpr{Op: "term", Term: &Term{Sign: 1, Kind: TermVec, X: v, Y: y}}, true, nil
			case '@':
				p.pos++
				a, err := p.angle(true)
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

// qident parses a name qualified by scopes (outer:inner:name).
func (p *parser) qident() string {
	id := p.ident()
	for id != "" && p.pos+1 < len(p.s) && p.s[p.pos] == ':' && isIdentStart(p.s[p.pos+1]) {
		p.pos++
		id += ":" + p.ident()
	}
	return id
}

func (p *parser) ref() (Term, error) {
	t := Term{Sign: 1, Kind: TermRef, Ref: p.qident()}
	for p.pos < len(p.s) && p.s[p.pos] == '.' {
		if t.Anchor != "" {
			return Term{}, fmt.Errorf("anchor %s must be the last component (position %d)", t.Anchor, p.pos+1)
		}
		p.pos++
		switch c := p.peek(); {
		case c == '@':
			p.pos++
			a, err := p.angle(true)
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
			id := p.qident()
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
var pointFields = map[string]bool{"at": true, "from": true, "to": true, "via": true, "around": true, "junction": true}

// MarkOuter returns a copy of an element specification given as parameter
// value whose points (at, from, to, via, around, junction) are evaluated one
// component instance further outside: at the call site (also junction and
// the points of lists of from and to).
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
		if v.Kind == yaml.SequenceNode && (k == "via" || k == "around" || ((k == "from" || k == "to") && !isVector(v))) {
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
