package expr

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Env is a scope of variables and functions. Lookups continue in the
// parent scope.
type Env struct {
	parent *Env
	vars   map[string]Value
	funcs  map[string]*Func
	// natives are functions provided by the application
	natives map[string]Native
}

// NewEnv creates a scope nested in parent (which may be nil).
func NewEnv(parent *Env) *Env {
	return &Env{parent: parent, vars: map[string]Value{}, funcs: map[string]*Func{}}
}

// Set defines a variable in this scope.
func (e *Env) Set(name string, v Value) { e.vars[name] = v }

// Lookup finds a variable.
func (e *Env) Lookup(name string) (Value, bool) {
	for s := e; s != nil; s = s.parent {
		if v, ok := s.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}

// Native is a function provided by the application (for example the
// renderer) with its number of arguments.
type Native struct {
	Args int
	Fn   func(args []Value) (Value, error)
}

// DefineNative defines a function provided by the application in this
// scope. User defined functions with the same name take precedence.
func (e *Env) DefineNative(name string, args int, fn func(args []Value) (Value, error)) {
	if e.natives == nil {
		e.natives = map[string]Native{}
	}
	e.natives[name] = Native{Args: args, Fn: fn}
}

func (e *Env) lookupNative(name string) (Native, bool) {
	for s := e; s != nil; s = s.parent {
		if f, ok := s.natives[name]; ok {
			return f, true
		}
	}
	return Native{}, false
}

func (e *Env) lookupFunc(name string) *Func {
	for s := e; s != nil; s = s.parent {
		if f, ok := s.funcs[name]; ok {
			return f
		}
	}
	return nil
}

// Func is a user defined function.
type Func struct {
	Name   string
	Params []string
	Src    string
	body   node
	env    *Env
}

var declExp = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s*\(\s*([^)]*)\)\s*$`)
var identExp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// DefineFunc defines a function given by a declaration like "area(w, h)"
// and an expression as body. The body may use the parameters and all
// variables and functions visible in this scope (also recursively).
func (e *Env) DefineFunc(decl, body string) error {
	m := declExp.FindStringSubmatch(decl)
	if m == nil {
		return fmt.Errorf("invalid function declaration %q (use name(param, ...))", decl)
	}
	f := &Func{Name: m[1], Src: body, env: e}
	if _, ok := builtins[f.Name]; ok {
		return fmt.Errorf("function %s: the name of a built-in function cannot be used", f.Name)
	}
	if strings.TrimSpace(m[2]) != "" {
		seen := map[string]bool{}
		for _, p := range strings.Split(m[2], ",") {
			p = strings.TrimSpace(p)
			if !identExp.MatchString(p) {
				return fmt.Errorf("function %s: invalid parameter name %q", f.Name, p)
			}
			if seen[p] {
				return fmt.Errorf("function %s: duplicate parameter %q", f.Name, p)
			}
			seen[p] = true
			f.Params = append(f.Params, p)
		}
	}
	n, err := parse(body)
	if err != nil {
		return fmt.Errorf("function %s: %w", f.Name, err)
	}
	f.body = n
	e.funcs[f.Name] = f
	return nil
}

// Check checks the syntax of an expression without evaluating it.
func Check(src string) error {
	_, err := parse(src)
	return err
}

// Eval evaluates an expression.
func (e *Env) Eval(src string) (Value, error) {
	n, err := parse(src)
	if err != nil {
		return nil, err
	}
	return n.eval(&ctx{env: e})
}

const maxDepth = 200

type ctx struct {
	env   *Env
	depth int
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
	switch u.op {
	case "!":
		b, err := Bool(v)
		if err != nil {
			return nil, err
		}
		return !b, nil
	case "-":
		f, err := Number(v)
		if err != nil {
			return nil, err
		}
		return -f, nil
	}
	return Number(v)
}

type binary struct {
	op   string
	l, r node
}

func (b binary) eval(c *ctx) (Value, error) {
	l, err := b.l.eval(c)
	if err != nil {
		return nil, err
	}
	switch b.op {
	case "&&", "||":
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
		return Bool(r)
	}
	r, err := b.r.eval(c)
	if err != nil {
		return nil, err
	}
	switch b.op {
	case "+":
		_, ls := l.(string)
		_, rs := r.(string)
		if ls || rs {
			a, err := String(l)
			if err != nil {
				return nil, err
			}
			z, err := String(r)
			if err != nil {
				return nil, err
			}
			return a + z, nil
		}
		ll, lok := l.([]Value)
		rl, rok := r.([]Value)
		if lok && rok {
			return append(append([]Value{}, ll...), rl...), nil
		}
	case "==", "!=":
		eq, err := equal(l, r)
		if err != nil {
			return nil, err
		}
		return eq == (b.op == "=="), nil
	case "<", "<=", ">", ">=":
		var cmp int
		ls, lok := l.(string)
		rs, rok := r.(string)
		if lok && rok {
			cmp = strings.Compare(ls, rs)
		} else {
			a, err := Number(l)
			if err != nil {
				return nil, err
			}
			z, err := Number(r)
			if err != nil {
				return nil, err
			}
			switch {
			case a < z:
				cmp = -1
			case a > z:
				cmp = 1
			}
		}
		switch b.op {
		case "<":
			return cmp < 0, nil
		case "<=":
			return cmp <= 0, nil
		case ">":
			return cmp > 0, nil
		}
		return cmp >= 0, nil
	}
	a, err := Number(l)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", b.op, err)
	}
	z, err := Number(r)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", b.op, err)
	}
	switch b.op {
	case "+":
		return a + z, nil
	case "-":
		return a - z, nil
	case "*":
		return a * z, nil
	case "/":
		if z == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		return a / z, nil
	}
	return nil, fmt.Errorf("unknown operator %s", b.op)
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
		v, err := f.body.eval(&ctx{env: env, depth: c.depth + 1})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n.name, err)
		}
		return v, nil
	}
	if f, ok := c.env.lookupNative(n.name); ok {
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
	v, err := b.fn(args)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", n.name, err)
	}
	return v, nil
}

////////////////////////////////////////////////////////////////////////////////
// parser

type parser struct {
	s   string
	pos int
}

func parse(s string) (node, error) {
	p := &parser{s: s}
	n, err := p.expr()
	if err != nil {
		return nil, fmt.Errorf("expression %q: %w", s, err)
	}
	if p.skip(); p.pos < len(p.s) {
		return nil, fmt.Errorf("expression %q: unexpected %q at position %d", s, p.s[p.pos], p.pos+1)
	}
	return n, nil
}

func (p *parser) skip() {
	for p.pos < len(p.s) && strings.ContainsRune(" \t\n\r", rune(p.s[p.pos])) {
		p.pos++
	}
}

// accept consumes one of the given operators.
func (p *parser) accept(ops ...string) string {
	p.skip()
	for _, o := range ops {
		if strings.HasPrefix(p.s[p.pos:], o) {
			// do not take the prefix of a longer operator
			if (o == "<" || o == ">" || o == "!" || o == "=") && strings.HasPrefix(p.s[p.pos+1:], "=") {
				continue
			}
			p.pos += len(o)
			return o
		}
	}
	return ""
}

func (p *parser) errorf(format string, args ...any) error {
	return fmt.Errorf(format+" at position %d", append(args, p.pos+1)...)
}

func (p *parser) expr() (node, error) {
	c, err := p.or()
	if err != nil {
		return nil, err
	}
	if p.accept("?") == "" {
		return c, nil
	}
	t, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.accept(":") == "" {
		return nil, p.errorf("':' expected")
	}
	f, err := p.expr()
	if err != nil {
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
		op := p.accept(ops...)
		if op == "" {
			return l, nil
		}
		r, err := next()
		if err != nil {
			return nil, err
		}
		l = binary{op, l, r}
	}
}

func (p *parser) or() (node, error)  { return p.binaryLevel(p.and, "||") }
func (p *parser) and() (node, error) { return p.binaryLevel(p.cmp, "&&") }
func (p *parser) cmp() (node, error) {
	return p.binaryLevel(p.add, "==", "!=", "<=", ">=", "<", ">")
}
func (p *parser) add() (node, error) { return p.binaryLevel(p.mul, "+", "-") }
func (p *parser) mul() (node, error) { return p.binaryLevel(p.unary, "*", "/") }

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
		switch p.accept("[", ".") {
		case "[":
			i, err := p.expr()
			if err != nil {
				return nil, err
			}
			if p.accept("]") == "" {
				return nil, p.errorf("']' expected")
			}
			n = index{n, i}
		case ".":
			p.skip()
			name := p.ident()
			if name == "" {
				return nil, p.errorf("field name expected")
			}
			n = field{n, name}
		default:
			return n, nil
		}
	}
}

func isIdentStart(c byte) bool { return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isDigit(c byte) bool      { return c >= '0' && c <= '9' }

func (p *parser) ident() string {
	start := p.pos
	if p.pos < len(p.s) && isIdentStart(p.s[p.pos]) {
		p.pos++
		for p.pos < len(p.s) && (isIdentStart(p.s[p.pos]) || isDigit(p.s[p.pos])) {
			p.pos++
		}
	}
	return p.s[start:p.pos]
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
	if p.pos >= len(p.s) {
		return nil, p.errorf("unexpected end")
	}
	c := p.s[p.pos]
	switch {
	case c == '(':
		p.pos++
		n, err := p.expr()
		if err != nil {
			return nil, err
		}
		if p.accept(")") == "" {
			return nil, p.errorf("')' expected")
		}
		return n, nil
	case c == '[':
		p.pos++
		elems, err := p.args("]")
		if err != nil {
			return nil, err
		}
		return list{elems}, nil
	case c == '"' || c == '\'':
		return p.str(c)
	case isDigit(c) || c == '.':
		start := p.pos
		for p.pos < len(p.s) && (isDigit(p.s[p.pos]) || p.s[p.pos] == '.') {
			p.pos++
		}
		if p.pos < len(p.s) && (p.s[p.pos] == 'e' || p.s[p.pos] == 'E') {
			q := p.pos + 1
			if q < len(p.s) && (p.s[q] == '+' || p.s[q] == '-') {
				q++
			}
			if q < len(p.s) && isDigit(p.s[q]) {
				p.pos = q
				for p.pos < len(p.s) && isDigit(p.s[p.pos]) {
					p.pos++
				}
			}
		}
		f, err := strconv.ParseFloat(p.s[start:p.pos], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q", p.s[start:p.pos])
		}
		if p.pos < len(p.s) && p.s[p.pos] == '%' {
			p.pos++
			f /= 100
		}
		return literal{f}, nil
	case isIdentStart(c):
		name := p.ident()
		if p.pos < len(p.s) && p.s[p.pos] == '(' {
			p.pos++
			args, err := p.args(")")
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
	p.pos++
	var b strings.Builder
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		switch {
		case c == q:
			p.pos++
			return literal{b.String()}, nil
		case c == '\\' && p.pos+1 < len(p.s):
			p.pos++
			switch e := p.s[p.pos]; e {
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
		p.pos++
	}
	return nil, p.errorf("unterminated string")
}
