package expr

// Values relative to the base of the place they are used.

import (
	"fmt"
	"strconv"
	"strings"
)

// Relative is a value that depends on the base of the place it is used:
// an expression combining a ratio with a length or an angle beyond
// scaling (2cm + 30%, min(2cm, 30%)). It is kept as expression of
// literals and evaluated where it is used (Resolve).
type Relative struct{ n node }

// String returns the expression.
func (r Relative) String() string { return source(r.n, 0) }

// Constant evaluates an expression of literals (as given for a field: 2cm
// + 30%) without variables.
func Constant(src string) (Value, error) {
	return NewEnv(nil).Eval(src)
}

// Resolve evaluates a value at the place it is used with the base (the
// value for 100%, a number, length or angle): a ratio becomes a value of
// the kind of the base, a relative value is evaluated with the base. The
// result must be a plain number (in the unit of the base) or of the kind
// of the base. It returns the number, length in px or angle in degrees.
func Resolve(v Value, base Quantity) (float64, error) {
	if r, ok := v.(Relative); ok {
		var err error
		v, err = r.n.eval(&ctx{env: NewEnv(nil), base: &base})
		if err != nil {
			return 0, err
		}
	}
	n, err := numOf(v)
	if err != nil {
		return 0, fmt.Errorf("%s expected, found %s", base.Kind.article(), TypeName(v))
	}
	switch {
	case n.k == KindNumber || n.k == base.Kind:
		return n.v, nil
	case n.k == KindRatio:
		return n.v * base.V, nil
	}
	return 0, fmt.Errorf("%s is not allowed here (%s expected)", n.k.article(), base.Kind.article())
}

// KindOf returns the kind of a numeric value (a relative value: the kind
// of the result for the base kind).
func KindOf(v Value, base Kind) (Kind, error) {
	if _, ok := v.(Relative); ok {
		probe := Quantity{Kind: base, V: 100, Unit: map[Kind]string{KindLength: "px", KindAngle: "deg"}[base]}
		if _, err := Resolve(v, probe); err != nil {
			return 0, err
		}
		return base, nil
	}
	n, err := numOf(v)
	return n.k, err
}

var errRelative = fmt.Errorf("a value relative to the base cannot be used here")

// needsBase is returned by the combination of a ratio with a length or an
// angle without a base: the operation is kept as relative value.
type needsBase struct{}

func (needsBase) Error() string { return "the base is needed" }

// relative returns the relative value of a node for values of which one
// depends on the base.
func relative(mk func(lits []node) node, vals ...Value) Relative {
	var lits []node
	for _, v := range vals {
		lits = append(lits, lit(v))
	}
	return Relative{mk(lits)}
}

// probes are the bases a value depending on the base is checked with: a
// length, an angle and a number.
var probes = []Quantity{Px(100), Degrees(360), {Kind: KindNumber, V: 1}}

// checked returns a value depending on the base if it can be evaluated for
// a base of some kind, else the error: operands of kinds that do not fit
// for any base ((2cm + 10%) * 2cm) are reported where the value is formed,
// not only where it is used.
func checked(v Value) (Value, error) {
	r, ok := v.(Relative)
	if !ok {
		return v, nil
	}
	var first error
	for _, b := range probes {
		_, err := r.n.eval(&ctx{env: NewEnv(nil), base: &b})
		if err == nil {
			return v, nil
		}
		// prefer the error of the operation to that of the probe base
		if first == nil || strings.Contains(first.Error(), "a ratio of") {
			first = err
		}
	}
	return nil, first
}

func lit(v Value) node {
	if r, ok := v.(Relative); ok {
		return r.n
	}
	if l, ok := v.([]Value); ok {
		var elems []node
		for _, e := range l {
			elems = append(elems, lit(e))
		}
		return list{elems}
	}
	return literal{v}
}

func hasRelative(vals ...Value) bool {
	for _, v := range vals {
		switch v := v.(type) {
		case Relative:
			return true
		case []Value:
			if hasRelative(v...) {
				return true
			}
		}
	}
	return false
}

var precedence = map[string]int{"||": 1, "&&": 2, "==": 3, "!=": 3, "<": 3, "<=": 3, ">": 3, ">=": 3, "+": 4, "-": 4, "*": 5, "/": 5}

// source returns the expression of a node of literals; prec is the
// precedence of the enclosing operator.
func source(n node, prec int) string {
	paren := func(s string, p int) string {
		if p <= prec {
			return "(" + s + ")"
		}
		return s
	}
	switch n := n.(type) {
	case literal:
		return valueSource(n.v)
	case unary:
		return n.op + source(n.x, 6)
	case binary:
		p := precedence[n.op]
		return paren(source(n.l, p-1)+" "+n.op+" "+source(n.r, p), p)
	case cond:
		s := source(n.c, 0) + " ? " + source(n.t, 0) + " : " + source(n.f, 0)
		if prec > 0 {
			return "(" + s + ")"
		}
		return s
	case call:
		var args []string
		for _, a := range n.args {
			args = append(args, source(a, 0))
		}
		return n.name + "(" + strings.Join(args, ", ") + ")"
	case list:
		var elems []string
		for _, e := range n.elems {
			elems = append(elems, source(e, 0))
		}
		return "[" + strings.Join(elems, ", ") + "]"
	case dimension:
		return "(" + source(n.x, 0) + ", " + source(n.y, 0) + ")"
	}
	return fmt.Sprintf("%v", n)
}

func valueSource(v Value) string {
	switch v := v.(type) {
	case float64:
		if v < 0 {
			return "(" + FormatNumber(v) + ")"
		}
		return FormatNumber(v)
	case Quantity:
		if v.V < 0 {
			return "(" + v.String() + ")"
		}
		return v.String()
	case string:
		return strconv.Quote(v)
	case bool:
		return strconv.FormatBool(v)
	case nil:
		return "null"
	case Color:
		return strconv.Quote(v.String())
	case Dim:
		return "(" + valueSource(v.X) + ", " + valueSource(v.Y) + ")"
	case Relative:
		return "(" + v.String() + ")"
	case []Value:
		var elems []string
		for _, e := range v {
			elems = append(elems, valueSource(e))
		}
		return "[" + strings.Join(elems, ", ") + "]"
	}
	s, _ := String(v)
	return strconv.Quote(s)
}
