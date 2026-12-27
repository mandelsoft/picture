package expr

// Helpers of the numeric functions.

import "fmt"

// apply applies f to the value in its unit (2 for 2cm) and keeps the kind.
func (n num) apply(f func(float64) float64) Value {
	if n.k == KindNumber {
		return f(n.v)
	}
	return n.q().with(f(n.q().in())).value()
}

func unitOf(n []num) string {
	for _, e := range n {
		if e.unit != "" {
			return e.unit
		}
	}
	return ""
}

// flat returns the numeric values of arguments (lists are expanded).
func flat(args []Value) ([]num, error) {
	var res []num
	for _, a := range args {
		if l, ok := a.([]Value); ok {
			sub, err := flat(l)
			if err != nil {
				return nil, err
			}
			res = append(res, sub...)
			continue
		}
		n, err := numOf(a)
		if err != nil {
			return nil, err
		}
		res = append(res, n)
	}
	return res, nil
}

// unified returns the arguments as values of the same kind.
func (c *ctx) unified(args []Value, what string) ([]num, error) {
	n, err := flat(args)
	if err != nil {
		return nil, err
	}
	if len(n) == 0 {
		return nil, fmt.Errorf("numbers expected")
	}
	// the kind: of the first value that is no number (a length or angle
	// before a ratio)
	ref := n[0]
	for _, e := range n {
		if e.k == KindLength || e.k == KindAngle || ref.k == KindNumber {
			ref = e
			if e.k == KindLength || e.k == KindAngle {
				break
			}
		}
	}
	if ref.k == KindRatio {
		// a ratio with numbers: of the base (max(10, 10%))
		for _, e := range n {
			if e.k == KindNumber && e.v != 0 {
				if ref, err = c.ofBase(ref, KindNumber); err != nil {
					return nil, err
				}
				break
			}
		}
	}
	for i := range n {
		if n[i], _, err = c.unify(n[i], ref, what); err != nil {
			return nil, err
		}
	}
	return n, nil
}

// extreme returns the minimum (sign -1) or maximum (1) of the arguments.
func (c *ctx) extreme(args []Value, sign float64) (Value, error) {
	n, err := c.unified(args, "compared")
	if err != nil {
		return nil, err
	}
	m := n[0]
	for _, e := range n[1:] {
		if (e.v-m.v)*sign > 0 {
			m = e
		}
	}
	return m.value(), nil
}

func trig(f func(float64) float64) func(*ctx, []Value) (Value, error) {
	return func(c *ctx, a []Value) (Value, error) {
		n, err := numOf(a[0])
		if err != nil {
			return nil, err
		}
		if n.k != KindNumber && n.k != KindAngle {
			return nil, fmt.Errorf("an angle expected, found %s", n.k.article())
		}
		return f(n.v * deg), nil
	}
}

func arc(f func(float64) float64) func(*ctx, []Value) (Value, error) {
	return func(c *ctx, a []Value) (Value, error) {
		x, err := plain(a[0])
		if err != nil {
			return nil, err
		}
		return Degrees(f(x) / deg), nil
	}
}

// plain returns a number or the fraction of a ratio.
func plain(v Value) (float64, error) {
	n, err := numOf(v)
	if err != nil {
		return 0, err
	}
	if n.k != KindNumber && n.k != KindRatio {
		return 0, fmt.Errorf("a number expected, found %s", n.k.article())
	}
	return n.v, nil
}

func plains(args []Value) ([]float64, error) {
	var res []float64
	for _, a := range args {
		f, err := plain(a)
		if err != nil {
			return nil, err
		}
		res = append(res, f)
	}
	return res, nil
}

func plain1(f func(float64) float64) func(*ctx, []Value) (Value, error) {
	return func(c *ctx, a []Value) (Value, error) {
		x, err := plain(a[0])
		if err != nil {
			return nil, err
		}
		return f(x), nil
	}
}

func same1(f func(float64) float64) func(*ctx, []Value) (Value, error) {
	return func(c *ctx, a []Value) (Value, error) {
		n, err := numOf(a[0])
		if err != nil {
			return nil, err
		}
		return n.apply(f), nil
	}
}
