package composer

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/spec"
)

////////////////////////////////////////////////////////////////////////////////
// expressions

// Expr is an expression of the expression language (see the section
// Expressions of the main README). It is built with Num, Str, Pct, Var,
// Call, List or Eval and combined with its operator methods. As field value
// a constant is the plain value, any other expression the template ${...}.
// Expressions of point functions (X, Y, Dist, ...) can only be used in
// points (XY, Polar).
type Expr struct {
	n any
}

type (
	numNode  float64
	pctNode  float64
	strNode  string
	boolNode bool
	nameNode string
	rawNode  string // validated source
	callNode struct {
		fn    string
		args  []any // Expr or Point
		point bool  // function of point expressions
	}
	binNode struct {
		op   string
		l, r Expr
	}
	unNode struct {
		op string
		x  Expr
	}
	fieldNode struct {
		x Expr
		f string
	}
	indexNode struct{ x, i Expr }
	listNode  []Expr
)

// Num returns a number.
func Num(f float64) Expr { return Expr{numNode(f)} }

// Pct returns a percentage (Pct(20) is 20%, the number 0.2).
func Pct(p float64) Expr { return Expr{pctNode(p)} }

// Str returns a string.
func Str(s string) Expr { return Expr{strNode(s)} }

// Bool returns a boolean value.
func Bool(b bool) Expr { return Expr{boolNode(b)} }

// Var returns a name: a variable, a parameter, a color or a name like
// true, pi, none.
func Var(name string) Expr { return Expr{nameNode(name)} }

// Call calls a function (a built-in or a function of the description).
// The arguments are expressions or Go values (numbers, strings, bools).
func Call(fn string, args ...any) Expr {
	return Expr{callNode{fn: fn, args: exprArgs(args)}}
}

// List returns a list.
func List(items ...any) Expr {
	l := make(listNode, len(items))
	for i, x := range items {
		l[i] = E(x)
	}
	return Expr{l}
}

// Eval turns a source text into an expression (without ${...}). The
// syntax is checked.
func Eval(src string) (Expr, error) {
	if err := expr.Check(src); err != nil {
		return Expr{}, err
	}
	return Expr{rawNode(strings.TrimSpace(src))}, nil
}

// MustEval is Eval, it panics on errors.
func MustEval(src string) Expr {
	e, err := Eval(src)
	if err != nil {
		panic(err)
	}
	return e
}

// E converts a Go value (number, string, bool, Expr) into an expression.
func E(v any) Expr {
	switch v := v.(type) {
	case Expr:
		return v
	case string:
		return Str(v)
	case bool:
		return Bool(v)
	case float64:
		return Num(v)
	case float32:
		return Num(float64(v))
	case int:
		return Num(float64(v))
	case int64:
		return Num(float64(v))
	}
	panic(fmt.Sprintf("compose: no expression: %T", v))
}

func exprArgs(args []any) []any {
	res := make([]any, len(args))
	for i, a := range args {
		if p, ok := a.(Point); ok {
			res[i] = p
		} else {
			res[i] = E(a)
		}
	}
	return res
}

func (e Expr) bin(op string, r any) Expr { return Expr{binNode{op, e, E(r)}} }

// Add is e + r (numbers, lengths, angles, lists).
func (e Expr) Add(r any) Expr { return e.bin("+", r) }

// Sub is e - r.
func (e Expr) Sub(r any) Expr { return e.bin("-", r) }

// Mul is e * r.
func (e Expr) Mul(r any) Expr { return e.bin("*", r) }

// Div is e / r.
func (e Expr) Div(r any) Expr { return e.bin("/", r) }

// Eq is e == r.
func (e Expr) Eq(r any) Expr { return e.bin("==", r) }

// Ne is e != r.
func (e Expr) Ne(r any) Expr { return e.bin("!=", r) }

// Lt is e < r.
func (e Expr) Lt(r any) Expr { return e.bin("<", r) }

// Le is e <= r.
func (e Expr) Le(r any) Expr { return e.bin("<=", r) }

// Gt is e > r.
func (e Expr) Gt(r any) Expr { return e.bin(">", r) }

// Ge is e >= r.
func (e Expr) Ge(r any) Expr { return e.bin(">=", r) }

// And is e && r.
func (e Expr) And(r any) Expr { return e.bin("&&", r) }

// Or is e || r.
func (e Expr) Or(r any) Expr { return e.bin("||", r) }

// Neg is -e.
func (e Expr) Neg() Expr { return Expr{unNode{"-", e}} }

// Not is !e.
func (e Expr) Not() Expr { return Expr{unNode{"!", e}} }

// Field is e.name (fields of colors and maps).
func (e Expr) Field(name string) Expr { return Expr{fieldNode{e, name}} }

// Index is e[i].
func (e Expr) Index(i any) Expr { return Expr{indexNode{e, E(i)}} }

// String returns the source of the expression.
func (e Expr) String() string { return e.src() }

var precedence = map[string]int{"||": 1, "&&": 2, "==": 3, "!=": 3, "<": 3, "<=": 3, ">": 3, ">=": 3, "+": 4, "-": 4, "*": 5, "/": 5}

func (e Expr) prec() int {
	switch n := e.n.(type) {
	case binNode:
		return precedence[n.op]
	case unNode:
		return 6
	case rawNode:
		return 0
	case numNode, pctNode:
		if n, ok := e.n.(numNode); ok && n < 0 {
			return 6
		}
	}
	return 7
}

// isPoint reports whether the expression uses point functions.
func (e Expr) isPoint() bool {
	switch n := e.n.(type) {
	case callNode:
		if n.point {
			return true
		}
		for _, a := range n.args {
			if x, ok := a.(Expr); ok && x.isPoint() {
				return true
			}
		}
	case binNode:
		return n.l.isPoint() || n.r.isPoint()
	case unNode:
		return n.x.isPoint()
	case fieldNode:
		return n.x.isPoint()
	case indexNode:
		return n.x.isPoint() || n.i.isPoint()
	case listNode:
		for _, x := range n {
			if x.isPoint() {
				return true
			}
		}
	}
	return false
}

// operand renders an operand of an operator with precedence p.
func operand(x Expr, p int, right bool, render func(Expr) string) string {
	s := render(x)
	if xp := x.prec(); xp < p || right && xp == p {
		return "(" + s + ")"
	}
	return s
}

// src renders the expression in the syntax of the expression language.
func (e Expr) src() string {
	switch n := e.n.(type) {
	case nil:
		return "null"
	case numNode:
		return num(float64(n))
	case pctNode:
		return num(float64(n)) + "%"
	case strNode:
		return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(string(n)) + "'"
	case boolNode:
		return strconv.FormatBool(bool(n))
	case nameNode:
		return string(n)
	case rawNode:
		return string(n)
	case callNode:
		var args []string
		for _, a := range n.args {
			if p, ok := a.(Point); ok {
				args = append(args, p.String())
			} else {
				args = append(args, a.(Expr).src())
			}
		}
		return n.fn + "(" + strings.Join(args, ", ") + ")"
	case binNode:
		p := precedence[n.op]
		return operand(n.l, p, false, Expr.src) + " " + n.op + " " + operand(n.r, p, true, Expr.src)
	case unNode:
		return n.op + operand(n.x, 6, false, Expr.src)
	case fieldNode:
		return operand(n.x, 7, false, Expr.src) + "." + n.f
	case indexNode:
		return operand(n.x, 7, false, Expr.src) + "[" + n.i.src() + "]"
	case listNode:
		var items []string
		for _, x := range n {
			items = append(items, x.src())
		}
		return "[" + strings.Join(items, ", ") + "]"
	}
	return ""
}

// inPoint renders the expression as part of a point expression: point
// functions directly, constants as numbers, anything else as ${...}.
func (e Expr) inPoint() string {
	if !e.isPoint() {
		switch n := e.n.(type) {
		case numNode:
			return num(float64(n))
		case pctNode:
			return num(float64(n)) + "%"
		}
		return "${" + e.src() + "}"
	}
	switch n := e.n.(type) {
	case callNode:
		var args []string
		for _, a := range n.args {
			if p, ok := a.(Point); ok {
				args = append(args, p.String())
			} else {
				args = append(args, a.(Expr).inPoint())
			}
		}
		return n.fn + "(" + strings.Join(args, ", ") + ")"
	case binNode:
		p := precedence[n.op]
		return operand(n.l, p, false, Expr.inPoint) + " " + n.op + " " + operand(n.r, p, true, Expr.inPoint)
	case unNode:
		return n.op + operand(n.x, 6, false, Expr.inPoint)
	}
	return "${" + e.src() + "}"
}

// value returns the field value of the expression: constants as plain
// values, other expressions as template ${...}.
func (e Expr) value() (any, error) {
	if e.isPoint() {
		return nil, fmt.Errorf("%s uses point functions: only possible in points", e.src())
	}
	switch n := e.n.(type) {
	case numNode:
		return float64(n), nil
	case pctNode:
		return num(float64(n)) + "%", nil
	case strNode:
		return string(n), nil
	case boolNode:
		return bool(n), nil
	case nil:
		return nil, nil
	}
	return "${" + e.src() + "}", nil
}

////////////////////////////////////////////////////////////////////////////////
// points

// Point is a point expression (see the section Points of the main README):
// a sum of vectors (XY, Polar), anchors of elements (Ref, Element.Anchor)
// and point functions (Mid, Between, Rotate). Combine points with Add, Sub
// and Offset.
type Point struct {
	terms []pterm
}

type pterm struct {
	neg bool
	t   any // xyTerm, polarTerm, refTerm, callNode, rawTerm, Point (group)
}

type (
	xyTerm    struct{ x, y Expr }
	polarTerm struct{ l, a Expr }
	refTerm   string
	rawTerm   string
)

func single(t any) Point { return Point{terms: []pterm{{t: t}}} }

// XY returns the vector (x;y). The coordinates are numbers or expressions.
func XY(x, y any) Point { return single(xyTerm{E(x), E(y)}) }

// Polar returns the vector with length and direction (degrees).
func Polar(length, angle any) Point { return single(polarTerm{E(length), E(angle)}) }

// Ref returns the point of an element given by a path of element names and
// an optional anchor as last element: Ref("s", "box", "ne") is s.box.ne.
// Without anchor it is the reference point of the element (its centroid).
func Ref(path ...string) Point { return single(refTerm(strings.Join(path, "."))) }

// Origin is the origin of the coordinate system.
var Origin = XY(0, 0)

// EvalPoint turns a source text into a point. The syntax is checked. The
// text may contain templates ${...} (for example b${i}.n + (0;${d})),
// which are evaluated when the description is processed.
func EvalPoint(src string) (Point, error) {
	if err := checkPoint(src); err != nil {
		return Point{}, err
	}
	return single(rawTerm(strings.TrimSpace(src))), nil
}

// MustPoint is EvalPoint, it panics on errors.
func MustPoint(src string) Point {
	p, err := EvalPoint(src)
	if err != nil {
		panic(err)
	}
	return p
}

// Mid returns the middle between two points.
func Mid(p, q Point) Point { return single(callNode{fn: "mid", args: []any{p, q}, point: true}) }

// Between returns the point at fraction t (number, Pct or expression) from p to q.
func Between(p, q Point, t any) Point {
	return single(callNode{fn: "between", args: []any{p, q, E(t)}, point: true})
}

// Rotate returns the vector v rotated counterclockwise.
func Rotate(v Point, angle any) Point {
	return single(callNode{fn: "rotate", args: []any{v, E(angle)}, point: true})
}

func pointFunc(fn string, args ...any) Expr {
	return Expr{callNode{fn: fn, args: args, point: true}}
}

// X returns the x coordinate of a point (only for points).
func X(p Point) Expr { return pointFunc("x", p) }

// Y returns the y coordinate of a point (only for points).
func Y(p Point) Expr { return pointFunc("y", p) }

// Dist returns the distance of two points (only for points).
func Dist(p, q Point) Expr { return pointFunc("dist", p, q) }

// Angle returns the direction from p to q in degrees (only for points).
func Angle(p, q Point) Expr { return pointFunc("angle", p, q) }

// Length returns the length of a vector (only for points).
func Length(v Point) Expr { return pointFunc("length", v) }

// Width returns the width of an element (only for points).
func Width(path ...string) Expr { return pointFunc("width", Ref(path...)) }

// Height returns the height of an element (only for points).
func Height(path ...string) Expr { return pointFunc("height", Ref(path...)) }

// Add returns p + q.
func (p Point) Add(q Point) Point {
	return Point{terms: append(append([]pterm{}, p.terms...), q.terms...)}
}

// Sub returns p - q.
func (p Point) Sub(q Point) Point {
	res := append([]pterm{}, p.terms...)
	for _, t := range q.terms {
		if r, ok := t.t.(rawTerm); ok && len(q.terms) == 1 && strings.ContainsAny(string(r), "+-") {
			res = append(res, pterm{neg: !t.neg, t: q})
			continue
		}
		res = append(res, pterm{neg: !t.neg, t: t.t})
	}
	return Point{terms: res}
}

// Offset returns p + (dx;dy).
func (p Point) Offset(dx, dy any) Point { return p.Add(XY(dx, dy)) }

// Clip returns the clip mode point (name.*) of a point given by Ref, for
// the start and end of lines.
func (p Point) Clip() Point {
	if len(p.terms) == 1 {
		if r, ok := p.terms[0].t.(refTerm); ok {
			return single(refTerm(string(r) + ".*"))
		}
	}
	panic("compose: Clip is only possible for element references")
}

// IsZero reports whether the point is empty.
func (p Point) IsZero() bool { return len(p.terms) == 0 }

// String returns the source of the point expression.
func (p Point) String() string {
	var b strings.Builder
	for i, t := range p.terms {
		switch {
		case i == 0 && t.neg:
			b.WriteString("-")
		case i > 0 && t.neg:
			b.WriteString(" - ")
		case i > 0:
			b.WriteString(" + ")
		}
		switch x := t.t.(type) {
		case xyTerm:
			b.WriteString("(" + x.x.inPoint() + ";" + x.y.inPoint() + ")")
		case polarTerm:
			if l, ok := x.l.n.(numNode); ok {
				if a, ok := x.a.n.(numNode); ok && l >= 0 {
					b.WriteString(num(float64(l)) + "@" + num(float64(a)))
					continue
				}
			}
			b.WriteString("polar(" + x.l.inPoint() + ", " + x.a.inPoint() + ")")
		case refTerm:
			b.WriteString(string(x))
		case rawTerm:
			b.WriteString(string(x))
		case callNode:
			b.WriteString(Expr{x}.inPoint())
		case Point:
			b.WriteString("(" + x.String() + ")")
		}
	}
	return b.String()
}

// checkPoint checks the syntax of a point: the expressions of its
// templates, and the point with the templates replaced by placeholders.
func checkPoint(src string) error {
	var err error
	for _, placeholder := range []string{"0", "x"} {
		var s string
		s, err = replaceTemplates(src, placeholder)
		if err != nil {
			return err
		}
		if _, err = spec.ParsePoint(s); err == nil {
			return nil
		}
	}
	return err
}

// replaceTemplates replaces the templates ${...} of a text, after checking
// their expressions.
func replaceTemplates(src, placeholder string) (string, error) {
	var b strings.Builder
	for {
		i := strings.Index(src, "${")
		if i < 0 {
			b.WriteString(src)
			return b.String(), nil
		}
		b.WriteString(src[:i])
		depth, quote, end := 0, byte(0), -1
		for j := i + 1; j < len(src) && end < 0; j++ {
			c := src[j]
			switch {
			case quote != 0:
				if c == '\\' {
					j++
				} else if c == quote {
					quote = 0
				}
			case c == '\'' || c == '"':
				quote = c
			case c == '{':
				depth++
			case c == '}':
				if depth--; depth == 0 {
					end = j
				}
			}
		}
		if end < 0 {
			return "", fmt.Errorf("unterminated template in %q", src)
		}
		if err := expr.Check(src[i+2 : end]); err != nil {
			return "", err
		}
		b.WriteString(placeholder)
		src = src[end+1:]
	}
}

// Pt is MustPoint: d.Pt("a.e + (10;0)").
func (d *Document) Pt(src string) Point { return MustPoint(src) }

// Ex is MustEval: d.Ex("w / 2 + 1").
func (d *Document) Ex(src string) Expr { return MustEval(src) }
