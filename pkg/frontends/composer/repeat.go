package composer

import (
	"go.yaml.in/yaml/v3"
)

// Spec specifies a repetition. Create it with Times, Range or Each.
type Spec struct {
	fields fields
	cond   *Expr
	vars   fields
	funcs  fields
}

// Times repeats n times (variable i: 0..n-1); n is a number or an Expr.
func Times(n any) Spec {
	var s Spec
	s.fields.set(FieldCount, n)
	return s
}

// Range repeats from..to (variable i), optionally with a step (default 1).
// The values are numbers or Exprs.
func Range(from, to any, step ...any) Spec {
	var s Spec
	s.fields.set(FieldFrom, from)
	s.fields.set(FieldTo, to)
	if len(step) > 0 {
		s.fields.set(FieldStep, step[0])
	}
	return s
}

// Each repeats for every value: a Go slice or an Expr (e.g. Var("items")).
func Each(values any) Spec {
	var s Spec
	s.fields.set(FieldValues, values)
	return s
}

// As names the variable and optionally the index variable.
func (s Spec) As(v string, index ...string) Spec {
	f := append(fields{{"var", v}}, s.fields...)
	if len(index) > 0 {
		f = append(f, field{"index", index[0]})
	}
	s.fields = f
	return s
}

// If adds a condition for the iterations.
func (s Spec) If(cond Expr) Spec {
	s.cond = &cond
	return s
}

// Var defines a variable of the iterations.
func (s Spec) Var(name string, v any) Spec {
	s.vars = append(append(fields{}, s.vars...), field{name, v})
	return s
}

// Func defines a function of the iterations.
func (s Spec) Func(name string, params []string, body Expr) Spec {
	s.funcs = append(append(fields{}, s.funcs...), field{signature(name, params), body.src()})
	return s
}

type repeat struct {
	spec Spec
	body *Container // elements or cells
	rows *Rows      // rows
}

func (r *repeat) node(cells bool) (*yaml.Node, error) {
	m := mapping()
	if err := add(m, "repeat", r.spec.fields); err != nil {
		return nil, err
	}
	if r.spec.cond != nil {
		if err := add(m, "if", *r.spec.cond); err != nil {
			return nil, err
		}
	}
	if len(r.spec.vars) > 0 {
		if err := add(m, "vars", r.spec.vars); err != nil {
			return nil, err
		}
	}
	if len(r.spec.funcs) > 0 {
		if err := add(m, "functions", r.spec.funcs); err != nil {
			return nil, err
		}
	}
	var body *yaml.Node
	var err error
	k := "elements"
	if r.rows != nil {
		k = "rows"
		body, err = r.rows.node()
	} else {
		body, err = r.body.node(cells)
	}
	if err != nil {
		return nil, err
	}
	m.Content = append(m.Content, key(k), body)
	return m, nil
}

// Cond is a conditional element: the elements of Then if the condition is
// true, else those of Else. Both open a scope for its variables and
// functions; the elements become part of the enclosing list.
type Cond struct {
	cond  Expr
	then  *Container
	els   *Container
	vars  fields
	funcs fields
}

// Then returns the elements added if the condition is true.
func (c *Cond) Then() *Container {
	if c.then == nil {
		c.then = &Container{}
	}
	return c.then
}

// Else returns the elements added if the condition is false.
func (c *Cond) Else() *Container {
	if c.els == nil {
		c.els = &Container{}
	}
	return c.els
}

// Var defines a variable of the conditional element (also for the
// condition).
func (c *Cond) Var(name string, v any) *Cond {
	c.vars = append(c.vars, field{name, v})
	return c
}

// Func defines a function of the conditional element.
func (c *Cond) Func(name string, params []string, body Expr) *Cond {
	c.funcs = append(c.funcs, field{signature(name, params), body.src()})
	return c
}

func (c *Cond) node(cells bool) (*yaml.Node, error) {
	m := mapping()
	if err := add(m, "if", c.cond); err != nil {
		return nil, err
	}
	if len(c.vars) > 0 {
		if err := add(m, "vars", c.vars); err != nil {
			return nil, err
		}
	}
	if len(c.funcs) > 0 {
		if err := add(m, "functions", c.funcs); err != nil {
			return nil, err
		}
	}
	for _, b := range []struct {
		k string
		c *Container
	}{{"then", c.then}, {"else", c.els}} {
		if b.c == nil {
			continue
		}
		n, err := b.c.node(cells)
		if err != nil {
			return nil, err
		}
		m.Content = append(m.Content, key(b.k), n)
	}
	return m, nil
}
