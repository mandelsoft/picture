package expr

// Environments: the scopes of variables and functions.

import (
	"fmt"
	"regexp"
	"strings"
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

// Eval evaluates an expression.
func (e *Env) Eval(src string) (Value, error) {
	n, err := parse(src)
	if err != nil {
		return nil, err
	}
	return n.eval(&ctx{env: e})
}
