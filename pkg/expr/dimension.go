package expr

import (
	"fmt"
)

// Dim is a dimension: a pair of lengths (a size or an offset). The
// components are numbers (px), lengths, ratios (relative to the component
// of the base dimension) or values relative to the base (2cm + 10%).
//
// Operators: + and - componentwise for dimensions, * and / with a number or
// a ratio (scaling) or componentwise with a dimension of factors (the right
// operand: (a, b) * (2, 10%)), - negates. 100x50 and (a, b) are
// dimensions.
type Dim struct {
	X, Y Value
}

func (d Dim) String() string {
	return "(" + componentSource(d.X) + ", " + componentSource(d.Y) + ")"
}

func componentSource(v Value) string {
	if r, ok := v.(Relative); ok {
		return r.String()
	}
	s, _ := String(v)
	return s
}

// component checks a value as component of a dimension.
func component(v Value, which string) (Value, error) {
	switch v := v.(type) {
	case float64, Relative:
		return v, nil
	case Quantity:
		if v.Kind == KindLength || v.Kind == KindRatio {
			return v, nil
		}
	}
	return nil, fmt.Errorf("%s of a dimension: a length expected, found %s", which, articleOf(v))
}

// NewDim returns a dimension of two components.
func NewDim(x, y Value) (Dim, error) {
	x, err := component(x, "width")
	if err != nil {
		return Dim{}, err
	}
	y, err = component(y, "height")
	if err != nil {
		return Dim{}, err
	}
	return Dim{x, y}, nil
}

// dimension is the node of a dimension: a x b or (a, b).
type dimension struct{ x, y node }

func (d dimension) eval(c *ctx) (Value, error) {
	x, err := d.x.eval(c)
	if err != nil {
		return nil, err
	}
	y, err := d.y.eval(c)
	if err != nil {
		return nil, err
	}
	return NewDim(x, y)
}

// componentOp applies an operator to components: a component depending on
// the base stays an expression.
func (c *ctx) componentOp(op string, a, b Value) (Value, error) {
	v, err := c.binaryOp(op, a, b)
	if _, ok := err.(needsBase); ok {
		return checked(relative(func(l []node) node { return binary{op, l[0], l[1]} }, a, b))
	}
	return v, err
}

// scale applies a factor (* or /) to a component: a number component is a
// length in px (50 * 10% is 5), a ratio component scaled by a number stays
// a ratio, a factor of ratios and numbers is closed with the base 1.
func (c *ctx) scale(op string, comp, fac Value) (Value, error) {
	if closed(comp) {
		// (2cm, 1cm) * (1 + 10%, 2)
		fac = c.closeFactor(fac)
	}
	if q, ok := comp.(Quantity); ok && q.Kind == KindRatio {
		// a ratio component scaled stays a ratio: (10%, 20%) * 2 is
		// (20%, 40%)
		if f, ok := fac.(float64); ok {
			if op == "/" {
				if f == 0 {
					return nil, fmt.Errorf("division by zero")
				}
				return Ratio(q.V / f), nil
			}
			return Ratio(q.V * f), nil
		}
	}
	if cf, ok := comp.(float64); ok {
		if q, ok := fac.(Quantity); ok && q.Kind == KindRatio {
			if op == "/" {
				if q.V == 0 {
					return nil, fmt.Errorf("division by zero")
				}
				return cf / q.V, nil
			}
			return cf * q.V, nil
		}
	}
	return c.componentOp(op, comp, fac)
}

// dimOp applies an operator with a dimension operand.
func (c *ctx) dimOp(op string, l, r Value) (Value, error) {
	ld, lok := l.(Dim)
	rd, rok := r.(Dim)
	// pair applies the operator to the components, b gives the factors of
	// * and /
	pair := func(op string, a, b Dim) (Value, error) {
		f := c.componentOp
		if op == "*" || op == "/" {
			f = func(op string, x, y Value) (Value, error) { return c.scale(op, x, y) }
		}
		x, err := f(op, a.X, b.X)
		if err != nil {
			return nil, err
		}
		y, err := f(op, a.Y, b.Y)
		if err != nil {
			return nil, err
		}
		if op == "/" {
			// L/L is a number: a dimension of factors
			return Dim{x, y}, nil
		}
		return NewDim(x, y)
	}
	scalar := func(v Value) bool {
		switch v := v.(type) {
		case float64:
			return true
		case Quantity:
			return v.Kind == KindRatio
		}
		return false
	}
	switch op {
	case "+", "-":
		if lok && rok {
			return pair(op, ld, rd)
		}
		what := map[string]string{"+": "added", "-": "subtracted"}[op]
		return nil, fmt.Errorf("a dimension and %s cannot be %s", articleOf(other(lok, l, r)), what)
	case "*":
		switch {
		case lok && rok:
			return pair(op, ld, rd)
		case lok && scalar(r):
			return pair(op, ld, Dim{r, r})
		case rok && scalar(l):
			return pair(op, rd, Dim{l, l})
		}
		return nil, fmt.Errorf("a dimension can be multiplied by a number, a ratio or a dimension, not by %s", articleOf(other(lok, l, r)))
	case "/":
		switch {
		case lok && rok:
			return pair(op, ld, rd)
		case lok && scalar(r):
			return pair(op, ld, Dim{r, r})
		}
		return nil, fmt.Errorf("a dimension can be divided by a number, a ratio or a dimension")
	case "==", "!=":
		eq := lok && rok
		if eq {
			for _, p := range [][2]Value{{ld.X, rd.X}, {ld.Y, rd.Y}} {
				e, err := c.equal(p[0], p[1])
				if err != nil {
					return nil, err
				}
				eq = eq && e
			}
		}
		return eq == (op == "=="), nil
	}
	return nil, fmt.Errorf("dimensions cannot be compared by %s", op)
}

func other(lok bool, l, r Value) Value {
	if lok {
		return r
	}
	return l
}

// negDim negates a dimension.
func (c *ctx) negDim(d Dim) (Value, error) {
	return c.dimOp("*", d, -1.0)
}
