package spec

import (
	"fmt"
	"strings"

	"github.com/mandelsoft/picture/pkg/expr"
	"go.yaml.in/yaml/v3"
)

// Template processing of the YAML tree before it is decoded:
//
//   - ${expr} in scalars is evaluated (a scalar consisting of one
//     expression gets the value with its type, also structures)
//   - vars and functions (document, components, elements, repeat) define
//     variables and functions for the enclosing mapping
//   - in element lists: repeat entries are expanded, elements with a false
//     if are removed, use merges an element specification, and
//     expressions resulting in lists of elements are spliced in.

func errorf(n *yaml.Node, format string, args ...any) error {
	return Errorf(PosOf(n), format, args...)
}

func mapGet(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// defineScope processes the vars and functions entries of a mapping in env
// and returns the mapping without these entries.
func defineScope(n *yaml.Node, env *expr.Env) (*yaml.Node, error) {
	if f := mapGet(n, "functions"); f != nil {
		if f.Kind != yaml.MappingNode {
			return nil, errorf(f, "functions must be a mapping: name(params): expression")
		}
		for i := 0; i+1 < len(f.Content); i += 2 {
			k, v := f.Content[i], f.Content[i+1]
			if v.Kind != yaml.ScalarNode {
				return nil, errorf(v, "function %s: expression expected", k.Value)
			}
			body := strings.TrimSpace(v.Value)
			if strings.HasPrefix(body, "${") && strings.HasSuffix(body, "}") {
				body = body[2 : len(body)-1]
			}
			if err := env.DefineFunc(k.Value, body); err != nil {
				return nil, errorf(k, "%s", err)
			}
		}
	}
	if vs := mapGet(n, "vars"); vs != nil {
		if vs.Kind != yaml.MappingNode {
			return nil, errorf(vs, "vars must be a mapping")
		}
		for i := 0; i+1 < len(vs.Content); i += 2 {
			k, v := vs.Content[i], vs.Content[i+1]
			if !isName(k.Value) {
				return nil, errorf(k, "invalid variable name %q", k.Value)
			}
			r, err := process(v, env)
			if err != nil {
				return nil, err
			}
			env.Set(k.Value, expr.FromNode(r))
		}
	}
	return without(n, "vars", "functions"), nil
}

func isName(s string) bool {
	if s == "" || !(s[0] == '_' || (s[0] >= 'a' && s[0] <= 'z') || (s[0] >= 'A' && s[0] <= 'Z')) {
		return false
	}
	for _, c := range s {
		if !(c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

func without(n *yaml.Node, keys ...string) *yaml.Node {
	c := *n
	c.Content = nil
	for i := 0; i+1 < len(n.Content); i += 2 {
		skip := false
		for _, k := range keys {
			if n.Content[i].Value == k {
				skip = true
			}
		}
		if !skip {
			c.Content = append(c.Content, n.Content[i], n.Content[i+1])
		}
	}
	return &c
}

// process evaluates the expressions in a node. Mappings with an elements
// entry get element list processing for it.
func process(n *yaml.Node, env *expr.Env) (*yaml.Node, error) {
	return processIn(n, env, "", false)
}

// pointKeys are the keys of point expressions (of elements, crops, the
// magnifier, pulls and the anchors of components), pointParents the keys
// of mappings whose keys of the same name are no points.
var (
	pointKeys    = map[string]bool{"at": true, "avoid": true, "from": true, "to": true, "via": true, "junction": true, "around": true, "source": true}
	pointParents = map[string]bool{"repeat": false, "sector": false, "loop": false}
)

// isPointKey reports whether the value of a key of a mapping (given by its
// own key) is a point expression.
func isPointKey(parent, key string) bool {
	if _, no := pointParents[parent]; no {
		return false
	}
	return pointKeys[key] || key == "points" && parent == "crop" || parent == "anchors"
}

// processIn processes a node with the key it is the value of; point marks
// point expressions: their templates are part of the syntax (expandPoint).
func processIn(n *yaml.Node, env *expr.Env, key string, point bool) (*yaml.Node, error) {
	switch n.Kind {
	case yaml.ScalarNode:
		if !hasExpressions(n.Value) {
			return n, nil
		}
		ex := expand
		if point {
			ex = expandPoint
		}
		v, err := ex(env, n.Value)
		if err != nil {
			return nil, errorf(n, "%q: %s", n.Value, err)
		}
		if s, ok := v.(string); ok && !isWhole(n.Value) {
			// interpolated text: the type is determined by the YAML rules
			c := *n
			c.Value, c.Tag, c.Style = s, "", 0
			if c.Value == "" || strings.ContainsAny(s, ":#{}[],&*!|>'\"%@`\n") || strings.TrimSpace(s) != s {
				c.Tag = "!!str"
			}
			return &c, nil
		}
		r := expr.ToNode(v)
		r.Line, r.Column = n.Line, n.Column
		if r.Kind == yaml.ScalarNode && (r.Tag == "!!int" || r.Tag == "!!float" || r.Tag == "!!bool") {
			// the value of an expression keeps its type: no text
			r.Style |= yaml.TaggedStyle
		}
		return r, nil
	case yaml.MappingNode:
		c := *n
		c.Content = nil
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			var r *yaml.Node
			var err error
			if k.Value == "elements" && v.Kind == yaml.SequenceNode || elementLists[k.Value] && allMappings(v) {
				// lists of elements: with repetitions, conditions and use
				r, err = processElements(v, env)
			} else if k.Value == "rows" && v.Kind == yaml.SequenceNode {
				r, err = processRows(v, env)
			} else {
				r, err = processIn(v, env, k.Value, isPointKey(key, k.Value))
			}
			if err != nil {
				if k.Value != "elements" {
					e := AsError(err, PosOf(v))
					e.Msg = k.Value + ": " + e.Msg
					return nil, e
				}
				return nil, err
			}
			c.Content = append(c.Content, k, r)
		}
		return &c, nil
	case yaml.SequenceNode:
		c := *n
		c.Content = nil
		for _, e := range n.Content {
			r, err := processIn(e, env, key, point)
			if err != nil {
				return nil, err
			}
			c.Content = append(c.Content, r)
		}
		return &c, nil
	case yaml.DocumentNode:
		c := *n
		c.Content = nil
		for _, e := range n.Content {
			r, err := process(e, env)
			if err != nil {
				return nil, err
			}
			c.Content = append(c.Content, r)
		}
		return &c, nil
	case yaml.AliasNode:
		return process(n.Alias, env)
	}
	return n, nil
}

func isWhole(s string) bool {
	t := strings.TrimSpace(s)
	return strings.HasPrefix(t, "${") && wholeExpr(t)
}

// wholeExpr reports whether t is exactly one ${...} expression.
func wholeExpr(t string) bool {
	depth := 0
	var quote byte
	for i := 2; i < len(t); i++ {
		c := t[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '{':
			depth++
		case c == '}':
			if depth == 0 {
				return i == len(t)-1
			}
			depth--
		}
	}
	return false
}

// elementLists are the other fields of elements taking a list of
// elements (processed like elements, if all entries are mappings).
var elementLists = map[string]bool{"nodes": true, "edges": true, "groups": true, "children": true, "lanes": true}

// allMappings reports whether a node is a list of mappings.
func allMappings(n *yaml.Node) bool {
	if n.Kind != yaml.SequenceNode {
		return false
	}
	for _, e := range n.Content {
		if e.Kind != yaml.MappingNode {
			return false
		}
	}
	return true
}

// processElements processes an element list.
func processElements(n *yaml.Node, env *expr.Env) (*yaml.Node, error) {
	c := *n
	c.Content = nil
	for _, e := range n.Content {
		r, err := processElement(e, env)
		if err != nil {
			return nil, err
		}
		c.Content = append(c.Content, r...)
	}
	return &c, nil
}

func processElement(e *yaml.Node, env *expr.Env) ([]*yaml.Node, error) {
	switch e.Kind {
	case yaml.ScalarNode:
		r, err := process(e, env)
		if err != nil {
			return nil, err
		}
		switch r.Kind {
		case yaml.MappingNode:
			return []*yaml.Node{r}, nil
		case yaml.SequenceNode:
			for _, x := range r.Content {
				if x.Kind != yaml.MappingNode {
					return nil, errorf(e, "element specification expected in list %s", e.Value)
				}
			}
			return r.Content, nil
		case yaml.ScalarNode:
			if r.ShortTag() == "!!null" {
				return nil, nil
			}
		}
		return nil, errorf(e, "element specification expected, found %q", r.Value)
	case yaml.MappingNode:
		if mapGet(e, "repeat") != nil {
			return processRepeat(e, env)
		}
		if mapGet(e, "then") != nil || mapGet(e, "else") != nil {
			return processCond(e, env)
		}
		local := expr.NewEnv(env)
		m, err := defineScope(e, local)
		if err != nil {
			return nil, err
		}
		if c := mapGet(m, "if"); c != nil {
			ok, err := condition(c, local)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, nil
			}
			m = without(m, "if")
		}
		var base *yaml.Node
		if u := mapGet(m, "use"); u != nil {
			b, err := process(u, local)
			if err != nil {
				return nil, err
			}
			if b.Kind != yaml.MappingNode {
				if b.Kind == yaml.ScalarNode {
					return nil, errorf(u, "use: element specification expected, found %q (an element parameter given by name refers to an element of the drawing, use it in points)", b.Value)
				}
				return nil, errorf(u, "use: element specification expected")
			}
			base = b
			m = without(m, "use")
		}
		r, err := process(m, local)
		if err != nil {
			return nil, err
		}
		if base != nil {
			r = merge(base, r)
		}
		return []*yaml.Node{r}, nil
	}
	return []*yaml.Node{e}, nil
}

// merge returns a copy of base with the entries of over added or replaced.
func merge(base, over *yaml.Node) *yaml.Node {
	r := expr.CopyNode(base)
	r.Line, r.Column = over.Line, over.Column
	for i := 0; i+1 < len(over.Content); i += 2 {
		k, v := over.Content[i], over.Content[i+1]
		found := false
		for j := 0; j+1 < len(r.Content); j += 2 {
			if r.Content[j].Value == k.Value {
				r.Content[j+1] = v
				found = true
			}
		}
		if !found {
			r.Content = append(r.Content, k, v)
		}
	}
	return r
}

// processCond processes a conditional element: the elements of then if
// the condition is true, else those of else. Both open a scope (vars,
// functions); the elements become part of the enclosing list.
func processCond(e *yaml.Node, env *expr.Env) ([]*yaml.Node, error) {
	for i := 0; i+1 < len(e.Content); i += 2 {
		switch k := e.Content[i]; k.Value {
		case "if", "then", "else", "vars", "functions":
		default:
			return nil, errorf(k, "unknown field %q in a conditional element (use if, then, else, vars and functions)", k.Value)
		}
	}
	c := mapGet(e, "if")
	if c == nil {
		return nil, errorf(e, "then and else require if")
	}
	local := expr.NewEnv(env)
	if _, err := defineScope(e, local); err != nil {
		return nil, err
	}
	ok, err := condition(c, local)
	if err != nil {
		return nil, err
	}
	branch := mapGet(e, "else")
	if ok {
		branch = mapGet(e, "then")
	}
	switch {
	case branch == nil:
		return nil, nil
	case branch.Kind == yaml.MappingNode:
		// a single element
		branch = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Line: branch.Line, Column: branch.Column, Content: []*yaml.Node{branch}}
	case branch.Kind != yaml.SequenceNode:
		return nil, errorf(branch, "then and else: a list of elements or an element expected")
	}
	r, err := processElements(branch, local)
	if err != nil {
		return nil, err
	}
	return r.Content, nil
}

func condition(c *yaml.Node, env *expr.Env) (bool, error) {
	r, err := process(c, env)
	if err != nil {
		return false, err
	}
	b, err := expr.Bool(expr.FromNode(r))
	if err != nil {
		return false, errorf(c, "if: %s", err)
	}
	return b, nil
}

// Repeat is the specification of a repeat entry.
type Repeat struct {
	Var    string     `yaml:"var"`
	Index  string     `yaml:"index"`
	Count  *float64   `yaml:"count"`
	From   *float64   `yaml:"from"`
	To     *float64   `yaml:"to"`
	Step   *float64   `yaml:"step"`
	Values *yaml.Node `yaml:"-"`
}

func processRepeat(e *yaml.Node, env *expr.Env) ([]*yaml.Node, error) {
	return processRepeatBody(e, env, "elements", processElements)
}

// processRows processes the rows of a table: lists of cells or
// repetitions with rows.
func processRows(n *yaml.Node, env *expr.Env) (*yaml.Node, error) {
	c := *n
	c.Content = nil
	for _, r := range n.Content {
		switch {
		case r.Kind == yaml.SequenceNode:
			row, err := processCells(r, env)
			if err != nil {
				return nil, err
			}
			c.Content = append(c.Content, row)
		case r.Kind == yaml.MappingNode && mapGet(r, "repeat") != nil:
			rows, err := processRepeatBody(r, env, "rows", processRows)
			if err != nil {
				return nil, err
			}
			c.Content = append(c.Content, rows...)
		default:
			return nil, errorf(r, "rows: row (list of cells) or repeat with rows expected")
		}
	}
	return &c, nil
}

// processCells processes the cells of a table row: elements, texts
// (text elements) and ~ (empty cells).
func processCells(n *yaml.Node, env *expr.Env) (*yaml.Node, error) {
	c := *n
	c.Content = nil
	for _, e := range n.Content {
		switch {
		case e.Kind == yaml.ScalarNode:
			r, err := process(e, env)
			if err != nil {
				return nil, err
			}
			switch {
			case r.Kind == yaml.ScalarNode && r.ShortTag() == "!!null":
				c.Content = append(c.Content, r)
			case r.Kind == yaml.ScalarNode:
				c.Content = append(c.Content, textCell(r))
			case r.Kind == yaml.MappingNode:
				c.Content = append(c.Content, r)
			case r.Kind == yaml.SequenceNode:
				c.Content = append(c.Content, r.Content...)
			}
		case e.Kind == yaml.MappingNode && mapGet(e, "repeat") != nil:
			cells, err := processRepeatBody(e, env, "elements", processCells)
			if err != nil {
				return nil, err
			}
			c.Content = append(c.Content, cells...)
		default:
			r, err := processElement(e, env)
			if err != nil {
				return nil, err
			}
			if len(r) == 0 {
				// excluded by its condition: an empty cell
				r = []*yaml.Node{{Kind: yaml.ScalarNode, Tag: "!!null", Value: "~", Line: e.Line, Column: e.Column}}
			}
			c.Content = append(c.Content, r...)
		}
	}
	return &c, nil
}

// textCell returns the text element of a text given as table cell.
func textCell(s *yaml.Node) *yaml.Node {
	str := *s
	str.Tag = "!!str"
	return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: s.Line, Column: s.Column, Content: []*yaml.Node{
		{Kind: yaml.ScalarNode, Tag: "!!str", Value: "type", Line: s.Line, Column: s.Column},
		{Kind: yaml.ScalarNode, Tag: "!!str", Value: "text", Line: s.Line, Column: s.Column},
		{Kind: yaml.ScalarNode, Tag: "!!str", Value: "text", Line: s.Line, Column: s.Column},
		&str,
	}}
}

// processRepeatBody processes a repetition. The body (elements or rows)
// is processed by the given function for every iteration.
func processRepeatBody(e *yaml.Node, env *expr.Env, bodyKey string, body func(*yaml.Node, *expr.Env) (*yaml.Node, error)) ([]*yaml.Node, error) {
	for i := 0; i+1 < len(e.Content); i += 2 {
		switch k := e.Content[i]; k.Value {
		case "repeat", bodyKey, "vars", "functions", "if":
		default:
			return nil, errorf(k, "unknown field %q in repeat (use repeat, vars, functions, if and %s)", k.Value, bodyKey)
		}
	}
	spec, err := process(mapGet(e, "repeat"), env)
	if err != nil {
		return nil, err
	}
	var rep Repeat
	if spec.Kind == yaml.ScalarNode {
		// shorthand: number of iterations or a list
		rep.Values = spec
	} else {
		rep.Values = mapGet(spec, "values")
		type plain struct {
			Var    string   `yaml:"var"`
			Index  string   `yaml:"index"`
			Count  *float64 `yaml:"count"`
			From   *float64 `yaml:"from"`
			To     *float64 `yaml:"to"`
			Step   *float64 `yaml:"step"`
			Values any      `yaml:"values"`
		}
		var p plain
		if err := decodeStrict(spec, &p); err != nil {
			return nil, err
		}
		rep.Var, rep.Index, rep.Count, rep.From, rep.To, rep.Step = p.Var, p.Index, p.Count, p.From, p.To, p.Step
	}
	if rep.Var == "" {
		rep.Var = "i"
	}
	if !isName(rep.Var) || (rep.Index != "" && !isName(rep.Index)) {
		return nil, errorf(spec, "repeat: invalid variable name")
	}
	var values []expr.Value
	switch {
	case rep.Values != nil:
		v := expr.FromNode(rep.Values)
		if f, ok := v.(float64); ok {
			rep.Count = &f
			break
		}
		if values, err = expr.List(v); err != nil {
			return nil, errorf(spec, "repeat: values: %s", err)
		}
	}
	switch {
	case rep.Count != nil:
		for i := 0; i < int(*rep.Count); i++ {
			values = append(values, float64(i))
		}
	case rep.From != nil || rep.To != nil:
		if rep.From == nil || rep.To == nil {
			return nil, errorf(spec, "repeat: from and to required")
		}
		step := 1.0
		if rep.Step != nil {
			step = *rep.Step
		}
		if step == 0 || (*rep.To-*rep.From)/step > 10000 {
			return nil, errorf(spec, "repeat: invalid step")
		}
		for x := *rep.From; (step > 0 && x <= *rep.To+1e-9) || (step < 0 && x >= *rep.To-1e-9); x += step {
			values = append(values, x)
		}
	case rep.Values == nil:
		return nil, errorf(spec, "repeat: count, from/to or values required")
	}
	elems := mapGet(e, bodyKey)
	if elems == nil || elems.Kind != yaml.SequenceNode {
		return nil, errorf(e, "repeat: %s required", bodyKey)
	}
	var res []*yaml.Node
	for i, v := range values {
		local := expr.NewEnv(env)
		local.Set(rep.Var, v)
		if rep.Index != "" {
			local.Set(rep.Index, float64(i))
		}
		m, err := defineScope(e, local)
		if err != nil {
			return nil, err
		}
		if c := mapGet(m, "if"); c != nil {
			ok, err := condition(c, local)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
		}
		ctx := "in repeat " + iteration(rep.Var, v, rep.Index, i)
		r, err := body(elems, local)
		if err != nil {
			return nil, WithFrame(err, ctx, PosOf(e))
		}
		for _, n := range r.Content {
			if n.Kind == yaml.SequenceNode {
				// a row: its cells
				for _, c := range n.Content {
					if c.Kind == yaml.MappingNode {
						markRepeat(c, ctx, PosOf(e))
					}
				}
			} else if n.Kind == yaml.MappingNode {
				markRepeat(n, ctx, PosOf(e))
			}
		}
		res = append(res, r.Content...)
	}
	return res, nil
}

// iteration describes a repeat iteration for error messages.
func iteration(name string, v expr.Value, index string, i int) string {
	var val string
	switch x := v.(type) {
	case float64, bool:
		val, _ = expr.String(x)
	case expr.Color:
		val = x.String()
	case string:
		val = fmt.Sprintf("%q", x)
	default:
		val = fmt.Sprintf("#%d", i+1)
		if n, ok := x.(*yaml.Node); ok {
			if name := mapGet(n, "name"); name != nil && name.Kind == yaml.ScalarNode {
				val += fmt.Sprintf(" (%s)", name.Value)
			}
		}
	}
	s := name + "=" + val
	if index != "" {
		s += fmt.Sprintf(", %s=%d", index, i)
	}
	return s
}

// ElementResolver resolves a name given for an element parameter: for
// references (types elementref and elementrefs) a path of element names of
// the drawing (the result is nil), otherwise an element type or component
// (the result is its element specification).
type ElementResolver func(name string, ref bool) (*yaml.Node, error)

// refTag marks the alias of a referenced element in parameter values.
const refTag = "!ref"
