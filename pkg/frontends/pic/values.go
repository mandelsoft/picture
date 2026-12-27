package pic

import (
	"errors"
	"reflect"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/scan"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Values of attributes, settings and declarations are expressions
// (key: expr): an expression is translated into a ${...} template of the
// YAML format, a literal (12, 5mm, 50%, gold) is kept. Quoted strings are
// texts. The fields with a fixed set of values take their values also as
// words (flow: down), points are given in the point syntax (a.e + (10, 0)).
// Flow collections ({key: value, flag}, [value, ...]) have the values of
// the fields of their type.

var (
	elementType   = reflect.TypeOf(spec.Element{})
	documentType  = reflect.TypeOf(spec.Document{})
	componentType = reflect.TypeOf(spec.ComponentBody{})
	pointType     = reflect.TypeOf(spec.Point{})
	lengthType    = reflect.TypeOf(spec.Length{})
	angleType     = reflect.TypeOf(spec.Angle{})

	// implied are the values implying a field of an element: they are
	// given without key (box down is flow down).
	implied = impliedFields(elementType)

	// listFields are the fields of elements taking a list of elements
	// (nodes, edges, groups, children, lanes, ...): given as a block
	// key [ statements ].
	listFields = elementLists(elementType)
)

// elementLists returns the fields of a struct type taking a list of
// elements.
func elementLists(t reflect.Type) map[string]bool {
	res := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		name := strings.Split(sf.Tag.Get("yaml"), ",")[0]
		if name == "" || name == "-" {
			continue
		}
		if ft := base(sf.Type); ft.Kind() == reflect.Slice && base(ft.Elem()) == elementType {
			res[name] = true
		}
	}
	return res
}

// impliedFields returns the values implying a field of a struct type (not
// the flags of the type).
func impliedFields(t reflect.Type) map[string]string {
	res := spec.ImpliedFields(t)
	for v := range res {
		if isFlag(t, v) {
			delete(res, v)
		}
	}
	return res
}

// isFlag reports whether a key is a flag of a struct type.
func isFlag(t reflect.Type, key string) bool { return spec.IsFlag(t, key) }

// base returns a type without pointers.
func base(t reflect.Type) reflect.Type {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == edgesType {
		// the edges of a graph: a list of lines, or one line for all edges
		return elementsType
	}
	return t
}

var (
	edgesType    = reflect.TypeOf(spec.Edges{})
	elementsType = reflect.TypeOf([]*spec.Element{})
)

// field describes the value expected for a key.
type field struct {
	t      reflect.Type // the declared type, nil if unknown
	values []string     // the fixed set of values
}

// fieldOf returns the field of a key of a struct type.
func fieldOf(t reflect.Type, key string) field {
	f := field{t: spec.FieldType(t, key), values: spec.FieldValues(t, key)}
	if base(t) == elementType && key == "type" {
		// the element types are words of the type
		f.values = spec.ElementTypes
	}
	return f
}

func (f field) point() bool { return base(f.t) == pointType }

func (f field) isValue(s string) bool {
	for _, v := range f.values {
		if v == s {
			return true
		}
	}
	return false
}

// member returns the field of the values of a flow collection of the type
// of f: the fields of a struct, the elements of maps and lists.
func (f field) member(key string) field {
	t := base(f.t)
	switch {
	case t == nil:
		return field{}
	case key == "" && t.Kind() == reflect.Slice:
		return field{t: t.Elem()}
	case key != "" && t.Kind() == reflect.Map:
		return field{t: t.Elem()}
	case key != "":
		if st := f.structType(); st != nil {
			return fieldOf(st, key)
		}
	}
	return field{}
}

// structType returns the struct type of a mapping given for the field: a
// struct, or the element of a list (a mapping is a list of one element).
func (f field) structType() reflect.Type {
	t := base(f.t)
	if t != nil && t.Kind() == reflect.Slice {
		t = base(t.Elem())
	}
	if t != nil && t.Kind() == reflect.Struct {
		return t
	}
	return nil
}

// fieldValue parses the value of a field: a flow collection, a quoted
// string (a text), a word of the set of values, a point or an expression up
// to a token stopping it.
func (p *parser) fieldValue(f field, stop func(token) bool) (*yaml.Node, error) {
	return p.valueIn(f, stop, 0)
}

func (p *parser) valueIn(f field, stop func(token) bool, depth int) (*yaml.Node, error) {
	t := p.peek()
	switch {
	case stop(t) && t.kind != tWord && t.kind != tString:
		// (words stopping a value start an attribute after a value, not before)
		return nil, p.errorf(t.start, "value expected, found %s", t)
	case p.is(t, "{"):
		return p.mapping(f, depth+1)
	case p.is(t, "["):
		return p.sequence(f, depth+1)
	case f.point():
		return p.pointValue(stop)
	case t.kind == tString && stop(p.peekAt(1)):
		p.advance()
		return p.text(t.text, t), nil
	case t.kind == tWord && f.isValue(t.text) && stop(p.peekAt(1)):
		p.advance()
		return p.node(yaml.ScalarNode, "!!str", t.text, t), nil
	}
	return p.expressionOf(f, stop, depth)
}

// expression parses an expression with the expression parser on the
// scanner of the lexer, depth is the depth of the enclosing brackets.
func (p *parser) expression(stop func(token) bool, depth int) (*yaml.Node, error) {
	return p.expressionOf(field{}, stop, depth)
}

// expressionOf parses an expression for a field: a dimension (a, b) for a
// pair (size, scale, offset, ...) is the pair [a, b] of the YAML format.
func (p *parser) expressionOf(f field, stop func(token) bool, depth int) (*yaml.Node, error) {
	at := p.peek()
	p.resync(at.start)
	p.Depth = depth
	e, err := expr.ParseAt(p.Scanner)
	p.Depth = 0
	if err != nil {
		var se *scan.Error
		if errors.As(err, &se) {
			return nil, p.errorf(se.Off, "%s", se.Msg)
		}
		return nil, p.errorf(at.start, "%s", err)
	}
	p.resync(p.Off)
	if t := p.peek(); !stop(t) {
		return nil, p.errorf(t.start, "unexpected %s after the expression %s (texts are quoted: \"...\")", t, e)
	}
	src := joinLines(e.String())
	if f.pair() {
		if parts := tuple(src); parts != nil {
			seq := p.node(yaml.SequenceNode, "!!seq", "", at)
			seq.Style = yaml.FlowStyle
			for _, c := range parts {
				seq.Content = append(seq.Content, p.exprScalar(c, at))
			}
			return seq, nil
		}
	}
	return p.exprScalar(src, at), nil
}

// pairTypes are the types of pairs: given as [a, b] in YAML.
var pairTypes = map[reflect.Type]bool{
	reflect.TypeOf(spec.Extent{}): true, reflect.TypeOf(spec.Size{}): true,
	reflect.TypeOf(spec.Vec2{}): true, reflect.TypeOf(spec.Skew{}): true,
}

func (f field) pair() bool { return pairTypes[base(f.t)] }

// tuple returns the components of an expression (a, b), nil for other
// expressions.
func tuple(src string) []string {
	if !strings.HasPrefix(src, "(") || !strings.HasSuffix(src, ")") || skipBalanced(src, 0) != len(src) {
		return nil
	}
	parts := splitTop(src[1 : len(src)-1])
	if len(parts) != 2 {
		return nil
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
		if parts[i] == "" {
			return nil
		}
	}
	return parts
}

// exprScalar returns the scalar of an expression: a literal is kept, other
// expressions are templates.
func (p *parser) exprScalar(src string, at token) *yaml.Node {
	if p.literal(src) {
		return p.plain(src, at)
	}
	return p.node(yaml.ScalarNode, "!!str", "${"+src+"}", at)
}

// literal reports whether an expression is a literal of the YAML format:
// a number, a quantity, a color or a constant (no declared name).
func (p *parser) literal(s string) bool {
	switch {
	case numberExp.MatchString(s):
		return true
	case p.declared(s):
		return false
	case color.IsNamed(s):
		return true
	}
	switch s {
	case "true", "false", "none", "transparent":
		return true
	}
	if _, ok := expr.ParseQuantity(s); ok {
		return true
	}
	return false
}

// pointValue parses a point (or a list of points): the text up to a
// stopping token, the declared names are inserted as templates.
func (p *parser) pointValue(stop func(token) bool) (*yaml.Node, error) {
	t := p.peek()
	if t.kind == tString && stop(p.peekAt(1)) {
		p.advance()
		return p.text(t.text, t), nil
	}
	start, end, err := p.raw(stop)
	if err != nil {
		return nil, err
	}
	text := vectors(strings.TrimSpace(joinLines(p.src[start.start:end])))
	return p.node(yaml.ScalarNode, "!!str", p.wrapNames(text), start), nil
}

// flowStop stops a value in a flow collection.
func (p *parser) flowStop(t token) bool {
	return t.kind == tEOF || p.is(t, ",") || p.is(t, "}") || p.is(t, "]")
}

func (p *parser) skipNL() {
	for p.peek().kind == tNL {
		p.advance()
	}
}

// mapping parses a flow mapping: {key: value, flag, ...}.
func (p *parser) mapping(f field, depth int) (*yaml.Node, error) {
	open := p.advance()
	m := p.node(yaml.MappingNode, "!!map", "", open)
	m.Style = yaml.FlowStyle
	for {
		p.skipNL()
		t := p.peek()
		if p.is(t, "}") {
			p.advance()
			return m, nil
		}
		if t.kind != tWord && t.kind != tString {
			return nil, p.errorf(t.start, "key expected, found %s", t)
		}
		p.advance()
		key := p.key(t.text, t)
		if p.is(p.peek(), ":") {
			p.advance()
			p.skipNL()
			v, err := p.valueIn(f.member(t.text), p.flowStop, depth)
			if err != nil {
				return nil, err
			}
			m.Content = append(m.Content, key, v)
		} else {
			st := f.structType()
			switch {
			case t.kind == tWord && st != nil && impliedFields(st)[t.text] != "":
				m.Content = append(m.Content, p.key(impliedFields(st)[t.text], t), p.node(yaml.ScalarNode, "!!str", t.text, t))
			case t.kind == tWord && (st == nil || isFlag(st, t.text)):
				// a flag
				m.Content = append(m.Content, key, p.node(yaml.ScalarNode, "!!bool", "true", t))
			default:
				return nil, p.errorf(t.start, "%q: \":\" and value expected", t.text)
			}
		}
		p.skipNL()
		if t := p.peek(); p.is(t, ",") {
			p.advance()
		} else if !p.is(t, "}") {
			return nil, p.errorf(t.start, "\",\" or \"}\" expected, found %s", t)
		}
	}
}

// sequence parses a flow sequence: [value, ...].
func (p *parser) sequence(f field, depth int) (*yaml.Node, error) {
	open := p.advance()
	seq := p.node(yaml.SequenceNode, "!!seq", "", open)
	seq.Style = yaml.FlowStyle
	elem := f.member("")
	for {
		p.skipNL()
		if t := p.peek(); p.is(t, "]") {
			p.advance()
			return seq, nil
		}
		v, err := p.valueIn(elem, p.flowStop, depth)
		if err != nil {
			return nil, err
		}
		seq.Content = append(seq.Content, v)
		p.skipNL()
		if t := p.peek(); p.is(t, ",") {
			p.advance()
		} else if !p.is(t, "]") {
			return nil, p.errorf(t.start, "\",\" or \"]\" expected, found %s", t)
		}
	}
}

// elementField returns the field of an attribute of elements (use: an
// element).
func elementField(key string) field {
	if key == "use" {
		return field{t: elementType}
	}
	return fieldOf(elementType, key)
}

// paramField returns the field of a parameter of a type: points and
// elements are read as such.
func paramField(typ string) field {
	switch typ {
	case "point":
		return field{t: pointType}
	case "element":
		return field{t: elementType}
	case "elements":
		return field{t: reflect.TypeOf([]*spec.Element{})}
	}
	return field{}
}
