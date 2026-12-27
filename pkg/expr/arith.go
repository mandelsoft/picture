package expr

// Arithmetic and comparison of numeric values: numbers and quantities
// with the rules of their kinds.

import (
	"fmt"
	"strings"
)

// num is a numeric value: a number (k KindNumber) or a quantity.
type num struct {
	k    Kind
	v    float64
	unit string
}

func numOf(v Value) (num, error) {
	switch v := v.(type) {
	case float64:
		return num{v: v}, nil
	case bool:
		if v {
			return num{v: 1}, nil
		}
		return num{}, nil
	case Quantity:
		return num{v.Kind, v.V, v.Unit}, nil
	case string:
		return num{}, fmt.Errorf("the text %q is no number (val(t) reads a text as value)", v)
	case Relative:
		return num{}, errRelative
	}
	return num{}, fmt.Errorf("number expected, found %s", TypeName(v))
}

func (n num) value() Value {
	if n.k == KindNumber {
		return n.v
	}
	return Quantity{n.k, n.v, n.unit}
}

func (n num) q() Quantity { return Quantity{n.k, n.v, n.unit} }

// unify makes a and b the same kind for addition, comparison, min and
// max: a ratio with another kind becomes a value of the base (2cm + 10%,
// 10 + 10%: the value depends on the base), a number takes the unit of its
// partner (px for a length, degrees for an angle).
func (c *ctx) unify(a, b num, what string) (num, num, error) {
	switch {
	case a.k == b.k:
		return a, b, nil
	case a.k == KindNumber && a.v == 0:
		// 0 is 0 of every kind (p > 0 for a ratio p)
		return num{b.k, 0, b.unit}, b, nil
	case b.k == KindNumber && b.v == 0:
		return a, num{a.k, 0, a.unit}, nil
	case a.k == KindRatio || b.k == KindRatio:
		var err error
		if a.k == KindRatio {
			a, err = c.ofBase(a, b.k)
		} else {
			b, err = c.ofBase(b, a.k)
		}
		if err != nil {
			return a, b, err
		}
		return c.unify(a, b, what)
	case a.k == KindNumber:
		return a.as(b), b, nil
	case b.k == KindNumber:
		return a, b.as(a), nil
	}
	return a, b, fmt.Errorf("%s and %s cannot be %s", a.k.article(), b.k.article(), what)
}

// as returns the number n as value of the kind of p: px for a length,
// degrees for an angle.
func (n num) as(p num) num {
	return num{p.k, n.v, p.unit}
}

// ofBase returns the ratio r as value of the base for a combination with a
// value of kind k (a number is a value in the unit of the base). In a
// factor (c.factor, the base is 1) a ratio with a length or an angle keeps
// depending on the base.
func (c *ctx) ofBase(r num, k Kind) (num, error) {
	if c.base == nil || c.factor && k != KindNumber {
		return r, needsBase{}
	}
	if k == KindNumber {
		return num{c.base.Kind, r.v * c.base.V, c.base.Unit}, nil
	}
	if c.base.Kind != k && c.base.Kind != KindNumber {
		return r, fmt.Errorf("a ratio of %s cannot be combined with %s", c.base.Kind.article(), k.article())
	}
	return num{k, r.v * c.base.V, c.base.Unit}, nil
}

// arith applies an arithmetic operator to numeric values.
func (c *ctx) arith(op string, l, r Value) (Value, error) {
	a, err := numOf(l)
	if err != nil {
		return nil, err
	}
	b, err := numOf(r)
	if err != nil {
		return nil, err
	}
	switch op {
	case "+", "-":
		a, b, err := c.unify(a, b, "added")
		if err != nil {
			return nil, err
		}
		unit := a.unit
		if unit == "" {
			unit = b.unit
		}
		if op == "-" {
			return num{a.k, a.v - b.v, unit}.value(), nil
		}
		return num{a.k, a.v + b.v, unit}.value(), nil
	case "*":
		// a number scales (2 * 30% is 60%: a ratio stays a ratio), a ratio
		// with a length or an angle is a factor (2cm * 10% is 0.2cm)
		switch {
		case a.k == KindNumber, a.k == KindRatio && b.k != KindNumber:
			return num{b.k, a.v * b.v, b.unit}.value(), nil
		case b.k == KindNumber, b.k == KindRatio:
			return num{a.k, a.v * b.v, a.unit}.value(), nil
		}
		return nil, fmt.Errorf("%s cannot be multiplied by %s", a.k.article(), b.k.article())
	case "/":
		if b.v == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		switch {
		case b.k == KindNumber, b.k == KindRatio:
			return num{a.k, a.v / b.v, a.unit}.value(), nil
		case a.k == b.k:
			return a.v / b.v, nil
		}
		return nil, fmt.Errorf("%s cannot be divided by %s", a.k.article(), b.k.article())
	}
	return nil, fmt.Errorf("unknown operator %s", op)
}

// compare compares numeric values: -1, 0 or 1.
func (c *ctx) compare(l, r Value) (int, error) {
	a, err := numOf(l)
	if err != nil {
		return 0, err
	}
	b, err := numOf(r)
	if err != nil {
		return 0, err
	}
	a, b, err = c.unify(a, b, "compared")
	if err != nil {
		return 0, err
	}
	switch {
	case a.v < b.v:
		return -1, nil
	case a.v > b.v:
		return 1, nil
	}
	return 0, nil
}

func isNumeric(v Value) bool {
	switch v.(type) {
	case float64, Quantity, Relative:
		return true
	}
	return false
}

// articleOf returns the type of a value with article for messages.
func articleOf(v Value) string {
	if q, ok := v.(Quantity); ok {
		return q.Kind.article()
	}
	t := TypeName(v)
	if strings.ContainsAny(t[:1], "aeiou") {
		return "an " + t
	}
	return "a " + t
}
