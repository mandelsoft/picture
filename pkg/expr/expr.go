package expr

import (
	"fmt"
	"math"
	"strings"

	"go.yaml.in/yaml/v3"
)

const maxDepth = 200

type ctx struct {
	env   *Env
	depth int
	// app is the scope the evaluation started in: its functions provided
	// by the application (natives) are also visible in the user defined
	// functions called (defined in outer scopes)
	app *Env
	// base is the base of the place the value is used (nil: unknown, values
	// depending on it are kept as Relative)
	base *Quantity
	// factor: the value is a factor of a product, the base is 1 (a ratio
	// with a length or an angle keeps depending on the base of the place)
	factor bool
}

////////////////////////////////////////////////////////////////////////////////
// syntax tree

type node interface {
	eval(c *ctx) (Value, error)
}

type literal struct{ v Value }

func (l literal) eval(*ctx) (Value, error) { return l.v, nil }

type ident struct{ name string }

func (i ident) eval(c *ctx) (Value, error) {
	if v, ok := c.env.Lookup(i.name); ok {
		return v, nil
	}
	switch i.name {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null":
		return nil, nil
	case "pi":
		return math.Pi, nil
	}
	if c, ok := namedColor(i.name); ok {
		return c, nil
	}
	return nil, fmt.Errorf("unknown variable %q", i.name)
}

type unary struct {
	op string
	x  node
}

func (u unary) eval(c *ctx) (Value, error) {
	v, err := u.x.eval(c)
	if err != nil {
		return nil, err
	}
	if r, ok := v.(Relative); ok {
		return Relative{unary{u.op, r.n}}, nil
	}
	if u.op == "!" {
		b, err := Bool(v)
		if err != nil {
			return nil, err
		}
		return !b, nil
	}
	if d, ok := v.(Dim); ok {
		if u.op == "-" {
			return c.negDim(d)
		}
		return d, nil
	}
	n, err := numOf(v)
	if err != nil {
		return nil, err
	}
	if u.op == "-" {
		n.v = -n.v
	}
	return n.value(), nil
}

type binary struct {
	op   string
	l, r node
}

func (b binary) eval(c *ctx) (Value, error) {
	if b.op == "*" || b.op == "/" {
		return b.product(c)
	}
	l, err := b.l.eval(c)
	if err != nil {
		return nil, err
	}
	keep := func(l, r Value) Value {
		return relative(func(n []node) node { return binary{b.op, n[0], n[1]} }, l, r)
	}
	switch b.op {
	case "&&", "||":
		if _, ok := l.(Relative); ok {
			r, err := b.r.eval(c)
			if err != nil {
				return nil, err
			}
			return keep(l, r), nil
		}
		lb, err := Bool(l)
		if err != nil {
			return nil, err
		}
		if lb == (b.op == "||") {
			return lb, nil
		}
		r, err := b.r.eval(c)
		if err != nil {
			return nil, err
		}
		if _, ok := r.(Relative); ok {
			return r, nil
		}
		return Bool(r)
	}
	r, err := b.r.eval(c)
	if err != nil {
		return nil, err
	}
	l, r = operands(b.op, l, r)
	v, err := c.binaryOp(b.op, l, r)
	if _, ok := err.(needsBase); ok {
		return checked(keep(l, r))
	}
	return v, err
}

// product evaluates * and /. A factor depending on the base only by ratios
// and numbers (10% + 1) is closed with the base 1 if the other operand has
// a unit (a length or an angle, also one depending on the base): 2cm * (10%
// + 1) is 2.2cm, (2cm + 10%) * (1 + 10%) is (2cm + 10%) * 1.1; the same
// for / (2cm / (1 + 25%) is 1.6cm, (1 + 10%) / 2cm is 1.1 / 2cm: an error).
// For that the operands are evaluated without the base, operands still
// depending on it are then evaluated with the base (if known).
func (b binary) product(c *ctx) (Value, error) {
	oc := *c
	oc.base, oc.factor = nil, false
	l, err := b.l.eval(&oc)
	if err != nil {
		return nil, err
	}
	r, err := b.r.eval(&oc)
	if err != nil {
		return nil, err
	}
	if hasUnit(r) {
		l = c.closeFactor(l)
	}
	if hasUnit(l) {
		r = c.closeFactor(r)
	}
	if c.base != nil {
		if l, err = c.withBase(l); err != nil {
			return nil, err
		}
		if r, err = c.withBase(r); err != nil {
			return nil, err
		}
	}
	v, err := c.binaryOp(b.op, l, r)
	if _, ok := err.(needsBase); ok {
		return checked(relative(func(n []node) node { return binary{b.op, n[0], n[1]} }, l, r))
	}
	return v, err
}

// hasUnit reports whether a value is a length or an angle (or a
// dimension), also one depending on the base (2cm + 10%): a ratio as its
// factor is a fraction. A number is a scale, it keeps a ratio (2 * (1 +
// 10%) depends on the base).
func hasUnit(v Value) bool {
	switch v := v.(type) {
	case Quantity:
		return v.Kind == KindLength || v.Kind == KindAngle
	case Dim:
		return closed(v.X) && closed(v.Y)
	case Relative:
		// the kind: evaluated with a number as base, a ratio is a number
		k, err := v.n.eval(&ctx{env: NewEnv(nil), base: &Quantity{Kind: KindNumber, V: 1}})
		if q, ok := k.(Quantity); ok && err == nil {
			return q.Kind == KindLength || q.Kind == KindAngle
		}
	}
	return false
}

// closed reports whether a value is a number, length or angle (or a
// dimension of them): it does not depend on the base.
func closed(v Value) bool {
	switch v := v.(type) {
	case float64:
		return true
	case Quantity:
		return v.Kind != KindRatio
	case Dim:
		return closed(v.X) && closed(v.Y)
	}
	return false
}

// closeFactor returns a value depending on the base only by ratios (10% +
// 1) as factor: evaluated with the base 1. Other values are returned
// unchanged.
func (c *ctx) closeFactor(v Value) Value {
	r, ok := v.(Relative)
	if !ok {
		return v
	}
	f, err := r.n.eval(&ctx{env: NewEnv(nil), depth: c.depth + 1, base: &Quantity{Kind: KindNumber, V: 1}, factor: true})
	if n, ok := f.(float64); ok && err == nil {
		return n
	}
	return v
}

// withBase evaluates a value depending on the base with the base.
func (c *ctx) withBase(v Value) (Value, error) {
	if r, ok := v.(Relative); ok {
		return r.n.eval(c)
	}
	return v, nil
}

// binaryOp applies an operator; needsBase: the result depends on the base.
func (c *ctx) binaryOp(op string, l, r Value) (Value, error) {
	_, ls := l.(string)
	_, rs := r.(string)
	if op == "+" && (ls || rs) {
		// texts are joined, a text and another value cannot be added
		if !(ls && rs) {
			other := l
			if ls {
				other = r
			}
			return nil, fmt.Errorf("+: a text and %s cannot be added (str(x) converts a value into a text, val(t) a text into a value)", articleOf(other))
		}
		return l.(string) + r.(string), nil
	}
	_, ld := l.(Dim)
	_, rd := r.(Dim)
	if ld || rd {
		return c.dimOp(op, l, r)
	}
	if hasRelative(l, r) {
		return nil, needsBase{}
	}
	switch op {
	case "+":
		ll, lok := l.([]Value)
		rl, rok := r.([]Value)
		if lok && rok {
			return append(append([]Value{}, ll...), rl...), nil
		}
	case "==", "!=":
		eq, err := c.equal(l, r)
		if err != nil {
			return nil, err
		}
		return eq == (op == "=="), nil
	case "<", "<=", ">", ">=":
		var cmp int
		ls, lok := l.(string)
		rs, rok := r.(string)
		if lok && rok {
			cmp = strings.Compare(ls, rs)
		} else {
			var err error
			cmp, err = c.compare(l, r)
			if err != nil {
				if _, ok := err.(needsBase); ok {
					return nil, err
				}
				return nil, fmt.Errorf("%s: %w", op, err)
			}
		}
		switch op {
		case "<":
			return cmp < 0, nil
		case "<=":
			return cmp <= 0, nil
		case ">":
			return cmp > 0, nil
		}
		return cmp >= 0, nil
	}
	v, err := c.arith(op, l, r)
	if err != nil {
		if _, ok := err.(needsBase); ok {
			return nil, err
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return v, nil
}

// operands returns the operands of a binary operator: a text value is a
// text, it is never read as value (val(t) does).
func operands(op string, l, r Value) (Value, Value) {
	return l, r
}

func (c *ctx) equal(l, r Value) (bool, error) {
	if isNumeric(l) && isNumeric(r) {
		cmp, err := c.compare(l, r)
		if err != nil {
			if _, ok := err.(needsBase); ok {
				return false, err
			}
			// values of different kinds are different
			return false, nil
		}
		return cmp == 0, nil
	}
	return equal(l, r)
}

func equal(l, r Value) (bool, error) {
	switch a := l.(type) {
	case float64:
		z, ok := r.(float64)
		return ok && a == z, nil
	case string:
		if z, ok := r.(Color); ok {
			return equal(z, a)
		}
		z, ok := r.(string)
		return ok && a == z, nil
	case bool:
		z, ok := r.(bool)
		return ok && a == z, nil
	case nil:
		return r == nil, nil
	case Color:
		z, err := ColorOf(r)
		return err == nil && a.Equal(z), nil
	case []Value:
		z, ok := r.([]Value)
		if !ok || len(a) != len(z) {
			return false, nil
		}
		for i := range a {
			if eq, err := equal(a[i], z[i]); err != nil || !eq {
				return false, err
			}
		}
		return true, nil
	}
	return false, fmt.Errorf("a %s cannot be compared", TypeName(l))
}

type cond struct{ c, t, f node }

func (n cond) eval(c *ctx) (Value, error) {
	v, err := n.c.eval(c)
	if err != nil {
		return nil, err
	}
	if _, ok := v.(Relative); ok {
		// decided with the base: both branches are kept
		t, err := n.t.eval(c)
		if err != nil {
			return nil, err
		}
		f, err := n.f.eval(c)
		if err != nil {
			return nil, err
		}
		return relative(func(n []node) node { return cond{n[0], n[1], n[2]} }, v, t, f), nil
	}
	b, err := Bool(v)
	if err != nil {
		return nil, err
	}
	if b {
		return n.t.eval(c)
	}
	return n.f.eval(c)
}

type list struct{ elems []node }

func (l list) eval(c *ctx) (Value, error) {
	res := []Value{}
	for _, e := range l.elems {
		v, err := e.eval(c)
		if err != nil {
			return nil, err
		}
		res = append(res, v)
	}
	return res, nil
}

type index struct{ x, i node }

func (n index) eval(c *ctx) (Value, error) {
	v, err := n.x.eval(c)
	if err != nil {
		return nil, err
	}
	i, err := n.i.eval(c)
	if err != nil {
		return nil, err
	}
	return lookupIndex(v, i)
}

func lookupIndex(v, i Value) (Value, error) {
	if m, ok := v.(*yaml.Node); ok && m.Kind == yaml.MappingNode {
		k, err := String(i)
		if err != nil {
			return nil, err
		}
		for j := 0; j+1 < len(m.Content); j += 2 {
			if m.Content[j].Value == k {
				return FromNode(m.Content[j+1]), nil
			}
		}
		return nil, fmt.Errorf("no field %q", k)
	}
	l, err := List(v)
	if err != nil {
		return nil, err
	}
	f, err := Number(i)
	if err != nil {
		return nil, err
	}
	k := int(f)
	if k < 0 {
		k += len(l)
	}
	if float64(int(f)) != f || k < 0 || k >= len(l) {
		return nil, fmt.Errorf("index %s out of range (length %d)", FormatNumber(f), len(l))
	}
	return l[k], nil
}

type field struct {
	x    node
	name string
}

func (n field) eval(c *ctx) (Value, error) {
	v, err := n.x.eval(c)
	if err != nil {
		return nil, err
	}
	if m, ok := v.(*yaml.Node); ok && m.Kind == yaml.MappingNode {
		return lookupIndex(m, n.name)
	}
	if col, ok := v.(Color); ok {
		return col.field(n.name)
	}
	if s, ok := v.(string); ok {
		// the text of a color (a variable given in YAML)
		if col, err := ColorOf(s); err == nil {
			return col.field(n.name)
		}
	}
	return nil, fmt.Errorf("field %s: mapping expected, found %s", n.name, TypeName(v))
}

type call struct {
	name string
	args []node
}

func (n call) eval(c *ctx) (Value, error) {
	var args []Value
	for _, a := range n.args {
		v, err := a.eval(c)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
	}
	if f := c.env.lookupFunc(n.name); f != nil {
		if len(args) != len(f.Params) {
			return nil, fmt.Errorf("%s: %d argument(s) expected, found %d", n.name, len(f.Params), len(args))
		}
		if c.depth >= maxDepth {
			return nil, fmt.Errorf("%s: maximum call depth exceeded (endless recursion?)", n.name)
		}
		env := NewEnv(f.env)
		for i, p := range f.Params {
			env.Set(p, args[i])
		}
		app := c.app
		if app == nil {
			app = c.env
		}
		v, err := f.body.eval(&ctx{env: env, depth: c.depth + 1, base: c.base, app: app})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n.name, err)
		}
		return v, nil
	}
	f, ok := c.env.lookupNative(n.name)
	if !ok && c.app != nil {
		f, ok = c.app.lookupNative(n.name)
	}
	if ok {
		if hasRelative(args...) {
			return nil, fmt.Errorf("%s: %w", n.name, errRelative)
		}
		if len(args) != f.Args {
			return nil, fmt.Errorf("%s: %d argument(s) expected, found %d", n.name, f.Args, len(args))
		}
		v, err := f.Fn(args)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n.name, err)
		}
		return v, nil
	}
	b, ok := builtins[n.name]
	if !ok {
		return nil, fmt.Errorf("unknown function %q", n.name)
	}
	if len(args) < b.min || (b.max >= 0 && len(args) > b.max) {
		return nil, fmt.Errorf("%s: invalid number of arguments (%d)", n.name, len(args))
	}
	cfn := typedFns[n.name]
	if hasRelative(args...) && cfn == nil && !acceptsRelative[n.name] {
		return nil, fmt.Errorf("%s: %w", n.name, errRelative)
	}
	var v Value
	var err error
	if cfn != nil {
		if hasRelative(args...) {
			err = needsBase{}
		} else {
			v, err = cfn(c, args)
		}
		if _, ok := err.(needsBase); ok {
			return checked(relative(func(a []node) node { return call{n.name, a} }, args...))
		}
	} else {
		v, err = b.fn(args)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", n.name, err)
	}
	return v, nil
}
