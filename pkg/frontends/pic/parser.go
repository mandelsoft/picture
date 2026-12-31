package pic

import (
	"reflect"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/spec"
)

// fieldNames returns the YAML field names of a struct type.
func fieldNames(v any, skip ...string) map[string]bool {
	res := map[string]bool{}
	t := reflect.TypeOf(v)
	for i := 0; i < t.NumField(); i++ {
		tag := strings.Split(t.Field(i).Tag.Get("yaml"), ",")[0]
		if tag != "" && tag != "-" {
			res[tag] = true
		}
	}
	for _, s := range skip {
		delete(res, s)
	}
	return res
}

var (
	// elementKeys are the attributes of elements.
	elementKeys = func() map[string]bool {
		m := fieldNames(spec.Element{}, "name", "type", "elements", "rows")
		for _, k := range []string{"if", "use", "vars", "functions", "with"} {
			m[k] = true
		}
		return m
	}()
	// documentKeys are the settings of the document.
	documentKeys = fieldNames(spec.Document{}, "elements", "components")
	// componentKeys are the settings of a component body.
	componentKeys = map[string]bool{"outline": true, "anchorsOf": true, "private": true, "anchor": true, "ends": true, "flow": true, "gap": true, "anchors": true, "restyle": true, "description": true, "styles": true, "types": true}
	// listKeys are attributes taking a list: given as comma separated values.
	listKeys = map[string]bool{"via": true, "around": true}
	arrows   = map[string]string{"->": "end", "<-": "start", "<->": "both"}

	sizeExp   = regexp.MustCompile(`^(-?[0-9.]+|\$\{[^}]*\})x(-?[0-9.]+|\$\{[^}]*\})$`)
	numberExp = regexp.MustCompile(`^[-+]?([0-9]+\.?[0-9]*|\.[0-9]+)([eE][-+]?[0-9]+)?$`)
	intExp    = regexp.MustCompile(`^[-+]?[0-9]+$`)
)

type context int

const (
	ctxDocument context = iota
	ctxComponent
	ctxGroup
	ctxRepeat
	// ctxGraph is the block of a graph: its nodes, edges [...], groups [...]
	ctxGraph
	// ctxList is the block of a list of elements (key [ statements ])
	ctxList
	// ctxScope is the block of a scope (scope name [ statements ]): like
	// the document, with components
	ctxScope
)

// body collects the content of a document, component, group or repeat.
type body struct {
	settings   []*yaml.Node // key, value, ...
	vars       *yaml.Node
	functions  *yaml.Node
	styles     *yaml.Node
	types      *yaml.Node
	components *yaml.Node
	elements   *yaml.Node
}

func (b *body) add(field **yaml.Node, k, v *yaml.Node) {
	if *field == nil {
		*field = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: k.Line, Column: k.Column}
	}
	(*field).Content = append((*field).Content, k, v)
}

// mapping returns the content as mapping (fields of the document, a
// component or a group).
func (b *body) mapping(m *yaml.Node) *yaml.Node {
	m.Content = append(m.Content, b.settings...)
	for _, f := range []struct {
		key string
		n   *yaml.Node
	}{{"vars", b.vars}, {"functions", b.functions}, {"styles", b.styles}, {"types", b.types}, {"components", b.components}, {"elements", b.elements}} {
		if f.n != nil {
			m.Content = append(m.Content, scalar(f.key, f.n.Line, f.n.Column), f.n)
		}
	}
	return m
}

type parser struct {
	*lexer
	// toks are the tokens read so far (on demand: an expression read by the
	// expression parser replaces the tokens after it, see resync)
	toks []token
	i    int
	// all are the tokens of the whole source for the prescans of
	// declarations
	all    []token
	lexErr error
	// params of the components (attributes of their instances)
	params map[string]map[string]bool
	// ptypes are the types of the parameters
	ptypes map[string]map[string]string
	// scope are the declared names
	scope *names
}

// ToYAML translates a description into its YAML representation (the
// mapping of the document).
func ToYAML(src []byte) (*yaml.Node, error) {
	p, err := newParser(string(src))
	if err != nil {
		return nil, err
	}
	p.params, p.ptypes = map[string]map[string]bool{}, map[string]map[string]string{}
	p.prescanComponents()
	b, err := p.statements(ctxDocument, "")
	if p.lexErr != nil {
		return nil, p.lexErr
	}
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tEOF {
		return nil, p.unexpected(p.peek())
	}
	return b.mapping(&yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: 1, Column: 1}), nil
}

// newParser returns a parser for a source: the tokens are read on demand,
// the tokens of the whole source are read for the prescans (and to report
// the errors of the lexer first).
func newParser(src string) (*parser, error) {
	all, err := newLexer(src).tokens()
	if err != nil {
		return nil, err
	}
	return &parser{lexer: newLexer(src), all: all}, nil
}

// fill reads the tokens up to index i (the last token is the end).
func (p *parser) fill(i int) {
	for len(p.toks) <= i && (len(p.toks) == 0 || p.toks[len(p.toks)-1].kind != tEOF) {
		t, err := p.lexer.next()
		if err != nil {
			if p.lexErr == nil {
				p.lexErr = err
			}
			t = token{kind: tEOF, start: len(p.Src), end: len(p.Src)}
		}
		p.toks = append(p.toks, t)
	}
}

// resync continues reading at an offset (after a part read by another
// parser): the tokens read ahead are dropped.
func (p *parser) resync(off int) {
	p.toks = p.toks[:p.i]
	p.Off = off
}

// allIndex returns the index of the current token in all.
func (p *parser) allIndex() int {
	start := p.peek().start
	return sort.Search(len(p.all), func(i int) bool { return p.all[i].start >= start })
}

func (p *parser) peek() token {
	p.fill(p.i)
	return p.toks[p.i]
}
func (p *parser) peekAt(k int) token {
	p.fill(p.i + k)
	if p.i+k < len(p.toks) {
		return p.toks[p.i+k]
	}
	return p.toks[len(p.toks)-1]
}
func (p *parser) advance() token {
	t := p.peek()
	if t.kind != tEOF {
		p.i++
	}
	return t
}

func (p *parser) is(t token, punct string) bool { return t.kind == tPunct && t.text == punct }

func (p *parser) expect(punct string) (token, error) {
	t := p.advance()
	if !p.is(t, punct) {
		return t, p.errorf(t.start, "%q expected, found %s", punct, t)
	}
	return t, nil
}

func (p *parser) unexpected(t token) error {
	return p.errorf(t.start, "unexpected %s", t)
}

// node creates a node located at a token.
func (p *parser) node(kind yaml.Kind, tag, value string, at token) *yaml.Node {
	pos := p.position(at.start)
	return &yaml.Node{Kind: kind, Tag: tag, Value: value, Line: pos.Line, Column: pos.Column}
}

func scalar(value string, line, col int) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value, Line: line, Column: col}
}

func (p *parser) key(name string, at token) *yaml.Node {
	return p.node(yaml.ScalarNode, "!!str", name, at)
}

// plain returns a scalar for unquoted text: numbers, booleans and null
// get their YAML types.
func (p *parser) plain(text string, at token) *yaml.Node {
	tag := "!!str"
	switch {
	case intExp.MatchString(text):
		tag = "!!int"
	case numberExp.MatchString(text):
		tag = "!!float"
	case text == "true" || text == "false":
		tag = "!!bool"
	case text == "~" || text == "null":
		tag = "!!null"
	}
	return p.node(yaml.ScalarNode, tag, text, at)
}

// endOfStatement reports whether a token ends a statement.
func (p *parser) endOfStatement(t token, closer string) bool {
	return t.kind == tEOF || t.kind == tNL || p.is(t, ";") || (closer != "" && p.is(t, closer))
}

// statements parses statements up to the closer (or the end of input).
func (p *parser) statements(ctx context, closer string) (*body, error) {
	p.push(p.prescan(closer)...)
	defer p.pop()
	b := &body{}
	for {
		t := p.peek()
		switch {
		case t.kind == tNL || p.is(t, ";"):
			p.advance()
			continue
		case t.kind == tEOF || (closer != "" && p.is(t, closer)):
			return b, nil
		}
		if err := p.statement(ctx, closer, b); err != nil {
			return nil, err
		}
		if t := p.peek(); !p.endOfStatement(t, closer) {
			return nil, p.unexpected(t)
		}
	}
}

func (p *parser) statement(ctx context, closer string, b *body) error {
	t := p.peek()
	// settings: key: value, flags
	settings := map[context]map[string]bool{ctxDocument: documentKeys, ctxComponent: componentKeys}[ctx]
	if t.kind == tWord && settings[t.text] && !spec.IsElementType(t.text) {
		st := map[context]reflect.Type{ctxDocument: documentType, ctxComponent: componentType}[ctx]
		switch next := p.peekAt(1); {
		case p.is(next, ":"):
			p.advance()
			p.advance()
			v, err := p.fieldValue(fieldOf(st, t.text), func(t token) bool { return p.endOfStatement(t, closer) })
			if err != nil {
				return err
			}
			b.settings = append(b.settings, p.key(t.text, t), v)
			return nil
		case p.endOfStatement(next, closer) && isFlag(st, t.text):
			p.advance()
			b.settings = append(b.settings, p.key(t.text, t), p.node(yaml.ScalarNode, "!!bool", "true", t))
			return nil
		}
	}
	// the edges and groups of a graph: edges [ statements ]
	if ctx == ctxGraph && t.kind == tWord && (t.text == "edges" || t.text == "groups") && p.is(p.peekAt(1), "[") {
		p.advance()
		v, err := p.listBlock()
		if err != nil {
			return err
		}
		b.settings = append(b.settings, p.key(t.text, t), v)
		return nil
	}
	if ctx == ctxList && t.kind == tWord {
		switch t.text {
		case "let", "func", "component":
			return p.errorf(t.start, "%s is not possible in a list of elements", t.text)
		case "style", "type":
			if n := p.peekAt(1); (n.kind == tWord || n.kind == tString) && p.is(p.peekAt(2), ":") {
				return p.errorf(t.start, "%ss cannot be declared in a list of elements", t.text)
			}
		}
	}
	// named element (a word that is an attribute starts an element without
	// type: fill: gold)
	if (t.kind == tWord && !elementKeys[t.text] || t.kind == tString) && p.is(p.peekAt(1), ":") {
		p.advance()
		p.advance()
		e, err := p.element(closer, &t)
		if err != nil {
			return err
		}
		p.addElement(b, e)
		return nil
	}
	if t.kind == tWord {
		switch t.text {
		case "let":
			return p.let(closer, b)
		case "func":
			return p.function(closer, b)
		case "style":
			// style name: element (otherwise style is an attribute of an element)
			if n := p.peekAt(1); (ctx == ctxDocument || ctx == ctxComponent || ctx == ctxGroup || ctx == ctxGraph || ctx == ctxScope) &&
				(n.kind == tWord || n.kind == tString) && p.is(p.peekAt(2), ":") {
				return p.style(closer, b, &b.styles)
			}
		case "type":
			// type name: element (otherwise type is an attribute of an element)
			if n := p.peekAt(1); (ctx == ctxDocument || ctx == ctxComponent || ctx == ctxGroup || ctx == ctxGraph || ctx == ctxScope) &&
				(n.kind == tWord || n.kind == tString) && p.is(p.peekAt(2), ":") {
				return p.style(closer, b, &b.types)
			}
		case "component":
			if ctx != ctxDocument && ctx != ctxScope && ctx != ctxComponent {
				return p.errorf(t.start, "components can only be declared at the top level, in scopes and in components")
			}
			return p.component(b)
		case "repeat":
			e, err := p.repeat("")
			if err != nil {
				return err
			}
			p.addElement(b, e)
			return nil
		case "if":
			e, err := p.cond()
			if err != nil {
				return err
			}
			p.addElement(b, e)
			return nil
		}
	}
	e, err := p.element(closer, nil)
	if err != nil {
		return err
	}
	p.addElement(b, e)
	return nil
}

func (p *parser) addElement(b *body, e *yaml.Node) {
	if b.elements == nil {
		b.elements = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Line: e.Line, Column: e.Column}
	}
	b.elements.Content = append(b.elements.Content, e)
}

// element parses an element: [type] ["text"...] [WxH] {key value}, or a
// group [ statements ] {key value}.
func (p *parser) element(closer string, name *token) (*yaml.Node, error) {
	start := p.peek()
	m := p.node(yaml.MappingNode, "!!map", "", start)
	if name != nil {
		m.Line, m.Column = p.position(name.start).Line, p.position(name.start).Column
		m.Content = append(m.Content, p.key("name", *name), p.node(yaml.ScalarNode, "!!str", name.text, *name))
	}
	typ := ""
	switch t := p.peek(); {
	case p.is(t, "["):
		p.advance()
		b, err := p.statements(ctxGroup, "]")
		if err != nil {
			return nil, err
		}
		if _, err := p.expect("]"); err != nil {
			return nil, err
		}
		if b.elements == nil {
			b.elements = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		}
		b.mapping(m)
	case t.kind == tWord && arrows[t.text] == "" && !p.is(p.peekAt(1), ":") &&
		(spec.IsElementType(t.text) || t.text == "scope" || p.params[t.text] != nil || !elementKeys[t.text] && implied[t.text] == ""):
		p.advance()
		typ = t.text
		m.Content = append(m.Content, p.key("type", t), p.node(yaml.ScalarNode, "!!str", t.text, t))
	}
	if t := p.peek(); (typ == "scope" || typ == "group" || typ == "union" || typ == "cut" || typ == "intersection") && p.is(t, "[") {
		p.advance()
		ctx := ctxGroup
		if typ == "scope" {
			ctx = ctxScope
		}
		b, err := p.statements(ctx, "]")
		if err != nil {
			return nil, err
		}
		if _, err := p.expect("]"); err != nil {
			return nil, err
		}
		if b.elements == nil {
			b.elements = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		}
		b.mapping(m)
	}
	if t := p.peek(); (typ == "align" || typ == "table" || typ == "tree" || typ == "graph") && p.is(t, "[") {
		if err := p.arranged(typ, m); err != nil {
			return nil, err
		}
	}
	if err := p.positional(m); err != nil {
		return nil, err
	}
	var params *yaml.Node
	for {
		t := p.peek()
		if p.endOfStatement(t, closer) {
			break
		}
		if t.kind != tWord {
			return nil, p.unexpected(t)
		}
		p.advance()
		if a := arrows[t.text]; a != "" {
			m.Content = append(m.Content, p.key("arrow", t), p.node(yaml.ScalarNode, "!!str", a, t))
			continue
		}
		key := t.text
		if key == "as" && p.peek().kind == tWord && p.peek().text == "scope" {
			// as scope s: the definitions of the component as scope
			p.advance()
			a := p.advance()
			if a.kind != tWord {
				return nil, p.errorf(a.start, "scope name expected after as scope, found %s", a)
			}
			m.Content = append(m.Content, p.key("scope", t), p.node(yaml.ScalarNode, "!!str", a.text, a))
			continue
		}
		if key == "with" {
			a := p.advance()
			if a.kind != tWord {
				return nil, p.errorf(a.start, "anchor expected after with, found %s", a)
			}
			m.Content = append(m.Content, p.key("anchor", t), p.node(yaml.ScalarNode, "!!str", strings.TrimPrefix(a.text, "."), a))
			continue
		}
		if listFields[key] && p.is(p.peek(), "[") && !p.params[typ][key] {
			v, err := p.listBlock()
			if err != nil {
				return nil, err
			}
			m.Content = append(m.Content, p.key(key, t), v)
			continue
		}
		keyed := p.is(p.peek(), ":")
		if keyed {
			p.advance()
		}
		v, param, err := p.attribute(typ, key, keyed, closer)
		if err != nil {
			return nil, err
		}
		if v == nil {
			if typ != "" && p.params[typ] != nil {
				return nil, p.errorf(t.start, "unknown attribute %q (no element field and no parameter of component %q)", key, typ)
			}
			return nil, p.errorf(t.start, "unknown attribute %q", key)
		}
		switch {
		case param:
			if params == nil {
				params = p.node(yaml.MappingNode, "!!map", "", t)
				m.Content = append(m.Content, p.key("params", t), params)
			}
			params.Content = append(params.Content, p.key(key, t), v)
		case !keyed && implied[key] != "" && !sentence[key] && !isFlag(elementType, key):
			m.Content = append(m.Content, p.key(implied[key], t), v)
		case key == "text" && mergeText(m, v):
		default:
			m.Content = append(m.Content, p.key(key, t), v)
		}
	}
	return m, nil
}

// sentence are the attributes that are parts of a sentence: the word and
// a value (names of styles and elements, points, a condition).
var sentence = map[string]bool{"style": true, "above": true, "below": true, "use": true, "at": true, "from": true, "to": true,
	"via": true, "around": true, "if": true}

// attribute parses the value of an attribute of an element of a type
// after its word (and the colon, if keyed). Parameters of components take
// precedence over element fields. The value is nil for unknown attributes.
func (p *parser) attribute(typ, key string, keyed bool, closer string) (*yaml.Node, bool, error) {
	params := p.params[typ]
	stop := p.attrStop(closer, params)
	at := p.peek()
	switch {
	case params[key]:
		if !keyed {
			// a flag
			return p.node(yaml.ScalarNode, "!!bool", "true", at), true, nil
		}
		v, err := p.fieldValue(paramField(p.ptypes[typ][key]), stop)
		return v, true, err
	case keyed && elementKeys[key]:
		v, err := p.fieldValue(elementField(key), stop)
		return v, false, err
	case keyed:
		return nil, false, nil
	case key == "if":
		v, err := p.expression(stop, 0)
		return v, false, err
	case sentence[key]:
		v, err := p.sentenceValue(key, stop)
		return v, false, err
	case isFlag(elementType, key):
		return p.node(yaml.ScalarNode, "!!bool", "true", at), false, nil
	case implied[key] != "":
		return p.node(yaml.ScalarNode, "!!str", key, at), false, nil
	}
	return nil, false, nil
}

// attrStop returns the stop of attribute values: the end of the statement
// and the words starting an attribute.
func (p *parser) attrStop(closer string, params map[string]bool) func(token) bool {
	return func(t token) bool {
		if p.endOfStatement(t, closer) {
			return true
		}
		if t.kind != tWord {
			return false
		}
		w := t.text
		return arrows[w] != "" || w == "with" || w == "as" || sentence[w] || params[w] || isFlag(elementType, w) || implied[w] != "" ||
			elementKeys[w] && p.colonAfter(t) || listFields[w] && p.bracketAfter(t)
	}
}

// bracketAfter reports whether a [ follows a token.
func (p *parser) bracketAfter(t token) bool {
	s := strings.TrimLeft(p.src[t.end:], " \t")
	return strings.HasPrefix(s, "[")
}

// listBlock parses a block of a list of elements: [ statements ], each
// statement is an entry of the list.
func (p *parser) listBlock() (*yaml.Node, error) {
	open := p.advance()
	b, err := p.statements(ctxList, "]")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("]"); err != nil {
		return nil, err
	}
	if b.vars != nil || b.functions != nil || b.styles != nil || len(b.settings) > 0 {
		return nil, p.errorf(open.start, "a list of elements contains only elements")
	}
	if b.elements == nil {
		return p.node(yaml.SequenceNode, "!!seq", "", open), nil
	}
	return b.elements, nil
}

// colonAfter reports whether a colon follows a token.
func (p *parser) colonAfter(t token) bool {
	s := strings.TrimLeft(p.src[t.end:], " \t")
	return strings.HasPrefix(s, ":")
}

// positional parses the texts and the size following the type.
func (p *parser) positional(m *yaml.Node) error {
	var texts []string
	var first token
	for {
		t := p.peek()
		switch {
		case t.kind == tString:
			if len(texts) == 0 {
				first = t
			}
			texts = append(texts, t.text)
			p.advance()
			continue
		case t.kind == tWord && sizeExp.MatchString(t.text):
			s := sizeExp.FindStringSubmatch(t.text)
			seq := p.node(yaml.SequenceNode, "!!seq", "", t)
			seq.Style = yaml.FlowStyle
			seq.Content = []*yaml.Node{p.plain(s[1], t), p.plain(s[2], t)}
			m.Content = append(m.Content, p.key("size", t), seq)
			p.advance()
			continue
		}
		break
	}
	if len(texts) > 0 {
		m.Content = append(m.Content, p.key("text", first), p.text(strings.Join(texts, "\n"), first))
	}
	return nil
}

// sentenceValue parses the value of an attribute given as part of a
// sentence: names (of styles and elements) or points (lists separated by
// commas), up to the next attribute.
func (p *parser) sentenceValue(key string, stop func(token) bool) (*yaml.Node, error) {
	f := elementField(key)
	t := p.peek()
	switch {
	case stop(t) && t.kind != tWord && t.kind != tString:
		return nil, p.errorf(t.start, "value of %s expected, found %s", key, t)
	case p.is(t, "{") || p.is(t, "["):
		return p.fieldValue(f, stop)
	case t.kind == tString && stop(p.peekAt(1)):
		p.advance()
		return p.text(t.text, t), nil
	}
	start, end, err := p.raw(stop)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(joinLines(p.src[start.start:end]))
	point := listKeys[key] || base(f.t) == pointType
	if point {
		text = vectors(text)
	}
	if listKeys[key] {
		seq := p.node(yaml.SequenceNode, "!!seq", "", start)
		for _, part := range splitTop(text) {
			seq.Content = append(seq.Content, p.node(yaml.ScalarNode, "!!str", p.wrapNames(strings.TrimSpace(part)), start))
		}
		return seq, nil
	}
	if point {
		return p.node(yaml.ScalarNode, "!!str", p.wrapNames(text), start), nil
	}
	if w := p.wrapNames(text); w != text {
		// a declared name gives the name (of a style or an element)
		return p.node(yaml.ScalarNode, "!!str", w, start), nil
	}
	return p.plain(text, start), nil
}

// raw consumes tokens up to a terminating token outside of brackets and
// returns the first token and the end offset.
func (p *parser) raw(stop func(token) bool) (token, int, error) {
	start := p.peek()
	end := start.start
	depth := 0
	for {
		t := p.peek()
		if t.kind == tEOF {
			if depth > 0 {
				return start, 0, p.errorf(start.start, "unbalanced brackets")
			}
			break
		}
		if depth == 0 && stop(t) && !(t.start == start.start && t.kind == tWord) {
			break
		}
		if t.kind == tPunct {
			switch t.text {
			case "(", "[", "{":
				depth++
			case ")", "]", "}":
				depth--
				if depth < 0 {
					return start, 0, p.unexpected(t)
				}
			}
		}
		p.advance()
		end = t.end
	}
	if end == start.start {
		return start, 0, p.errorf(start.start, "value expected, found %s", start)
	}
	return start, end, nil
}

// text returns the node of a quoted string: a string is always a text,
// in YAML it is marked by a backslash if it would be read as value (5mm).
func (p *parser) text(s string, t token) *yaml.Node {
	return p.node(yaml.ScalarNode, "!!str", escapeText(s), t)
}

// escapeText marks a text by a leading backslash if it would be read as
// value in YAML (5mm) or starts with a backslash.
func escapeText(s string) string {
	if spec.NeedsEscape(s) {
		return "\\" + s
	}
	return s
}

// escapeTexts marks the quoted texts of flow syntax (values, not keys).
func escapeTexts(n *yaml.Node) {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0 && n.ShortTag() == "!!str" {
			n.Value = escapeText(n.Value)
		}
	case yaml.MappingNode:
		for i := 1; i < len(n.Content); i += 2 {
			escapeTexts(n.Content[i])
		}
	default:
		for _, c := range n.Content {
			escapeTexts(c)
		}
	}
}

// splitTop splits a text at commas outside of brackets and templates.
func splitTop(s string) []string {
	var res []string
	depth, last := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				res = append(res, s[last:i])
				last = i + 1
			}
		}
	}
	return append(res, s[last:])
}

// let parses a variable: let name = value.
func (p *parser) let(closer string, b *body) error {
	p.advance()
	n := p.advance()
	if n.kind != tWord {
		return p.errorf(n.start, "variable name expected, found %s", n)
	}
	if _, err := p.expect("="); err != nil {
		return err
	}
	v, err := p.settingValue(closer)
	if err != nil {
		return err
	}
	b.add(&b.vars, p.key(n.text, n), v)
	return nil
}

// settingValue parses a value of a declaration up to the end of the
// statement.
func (p *parser) settingValue(closer string) (*yaml.Node, error) {
	return p.fieldValue(field{}, func(t token) bool { return p.endOfStatement(t, closer) })
}

// rawValue returns the text up to the end of the statement (the
// expression of a function).
func (p *parser) rawValue(closer string) (*yaml.Node, error) {
	start, end, err := p.raw(func(t token) bool { return p.endOfStatement(t, closer) })
	if err != nil {
		return nil, err
	}
	return p.node(yaml.ScalarNode, "!!str", strings.TrimSpace(joinLines(p.src[start.start:end])), start), nil
}

// function parses a function: func name(args) = expression.
func (p *parser) function(closer string, b *body) error {
	p.advance()
	n := p.peek()
	start, end, err := p.raw(func(t token) bool { return p.is(t, "=") || p.endOfStatement(t, closer) })
	if err != nil {
		return err
	}
	head := strings.Join(strings.Fields(joinLines(p.src[start.start:end])), "")
	if _, err := p.expect("="); err != nil {
		return err
	}
	v, err := p.rawValue(closer)
	if err != nil {
		return err
	}
	b.add(&b.functions, p.key(head, n), v)
	return nil
}

// style parses a named style (style name: element) or a type (type name:
// element) into the definitions field.
func (p *parser) style(closer string, b *body, field **yaml.Node) error {
	kw := p.advance()
	n := p.advance()
	if n.kind != tWord && n.kind != tString {
		return p.errorf(n.start, "%s name expected, found %s", kw.text, n)
	}
	if _, err := p.expect(":"); err != nil {
		return err
	}
	e, err := p.element(closer, nil)
	if err != nil {
		return err
	}
	b.add(field, p.key(n.text, n), e)
	return nil
}

// component parses a component: component name(params) { statements }.
// A parameter is name [: type] [= default].
func (p *parser) component(b *body) error {
	p.advance()
	n := p.advance()
	if n.kind != tWord {
		return p.errorf(n.start, "component name expected, found %s", n)
	}
	m := p.node(yaml.MappingNode, "!!map", "", n)
	if p.is(p.peek(), "(") {
		open := p.advance()
		params := p.node(yaml.MappingNode, "!!map", "", open)
		for !p.is(p.peek(), ")") {
			pn := p.advance()
			if pn.kind != tWord {
				return p.errorf(pn.start, "parameter name expected, found %s", pn)
			}
			var typ, def *yaml.Node
			if p.is(p.peek(), ":") {
				p.advance()
				t := p.advance()
				if t.kind != tWord {
					return p.errorf(t.start, "parameter type expected, found %s", t)
				}
				typ = p.node(yaml.ScalarNode, "!!str", t.text, t)
			}
			if p.is(p.peek(), "=") {
				p.advance()
				var err error
				if def, err = p.paramDefault(scalarText(typ)); err != nil {
					return err
				}
			}
			var v *yaml.Node
			switch {
			case typ != nil:
				v = p.node(yaml.MappingNode, "!!map", "", pn)
				v.Content = append(v.Content, p.key("type", pn), typ)
				if def != nil {
					v.Content = append(v.Content, p.key("default", pn), def)
				}
			case def != nil:
				v = def
			default:
				v = p.node(yaml.ScalarNode, "!!null", "~", pn)
			}
			params.Content = append(params.Content, p.key(pn.text, pn), v)
			if p.is(p.peek(), ",") {
				p.advance()
				for p.peek().kind == tNL {
					p.advance()
				}
				continue
			}
			for p.peek().kind == tNL {
				p.advance()
			}
			if !p.is(p.peek(), ")") {
				return p.errorf(p.peek().start, "\",\" or \")\" expected, found %s", p.peek())
			}
		}
		p.advance()
		m.Content = append(m.Content, p.key("params", open), params)
	}
	if _, err := p.expect("{"); err != nil {
		return err
	}
	var pnames []string
	if params := mapValue(m, "params"); params != nil {
		for i := 0; i < len(params.Content); i += 2 {
			pnames = append(pnames, params.Content[i].Value)
		}
	}
	p.push(pnames...)
	cb, err := p.statements(ctxComponent, "}")
	p.pop()
	if err != nil {
		return err
	}
	if _, err := p.expect("}"); err != nil {
		return err
	}
	if cb.elements == nil {
		cb.elements = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	}
	cb.mapping(m)
	b.add(&b.components, p.key(n.text, n), m)
	return nil
}

// paramDefault parses the default value of a parameter of a type.
func (p *parser) paramDefault(typ string) (*yaml.Node, error) {
	return p.fieldValue(paramField(typ), func(t token) bool { return p.is(t, ",") || p.is(t, ")") || t.kind == tNL || t.kind == tEOF })
}

// repeat parses a repetition:
//
//	repeat [var [, index]] (N | count N | from A to B [step S] | in values) [if cond] { statements }
func (p *parser) repeat(kind string) (*yaml.Node, error) {
	kw := p.advance()
	e := p.node(yaml.MappingNode, "!!map", "", kw)
	r := p.node(yaml.MappingNode, "!!map", "", kw)
	e.Content = append(e.Content, p.key("repeat", kw), r)
	// variable and index (a declared name directly followed by { is the count)
	var vars []string
	if t := p.peek(); t.kind == tWord && !specWords[t.text] && !numberExp.MatchString(t.text) && !strings.HasPrefix(t.text, "${") &&
		!(p.declared(t.text) && p.is(p.peekAt(1), "{")) {
		p.advance()
		vars = append(vars, t.text)
		r.Content = append(r.Content, p.key("var", t), p.node(yaml.ScalarNode, "!!str", t.text, t))
		if p.is(p.peek(), ",") {
			p.advance()
			i := p.advance()
			if i.kind != tWord {
				return nil, p.errorf(i.start, "index variable expected, found %s", i)
			}
			r.Content = append(r.Content, p.key("index", i), p.node(yaml.ScalarNode, "!!str", i.text, i))
			vars = append(vars, i.text)
		}
	}
	specified := false
	for {
		t := p.peek()
		if p.is(t, "{") {
			if !specified && len(vars) > 0 {
				return nil, p.errorf(kw.start, "repeat %s: count, from/to or in expected (%s is no declared variable, so it is the name of the loop variable)", vars[0], vars[0])
			}
			if !specified {
				return nil, p.errorf(kw.start, "repeat: count, from/to or in expected")
			}
			break
		}
		key := ""
		switch {
		case t.kind == tWord && specWords[t.text]:
			p.advance()
			key = t.text
		case t.kind == tWord || t.kind == tString:
			key = "count"
		default:
			return nil, p.errorf(t.start, "repeat: \"{\" expected, found %s", t)
		}
		v, err := p.specValue()
		if err != nil {
			return nil, err
		}
		if key != "if" {
			specified = true
		}
		switch key {
		case "in":
			r.Content = append(r.Content, p.key("values", t), v)
		case "if":
			e.Content = append(e.Content, p.key("if", t), v)
		default:
			r.Content = append(r.Content, p.key(key, t), v)
		}
	}
	p.advance()
	p.push(vars...)
	if kind != "" {
		// rows or cells of a table
		parse, key := p.tableRows, "rows"
		if kind == "cells" {
			parse, key = p.cells, "elements"
		}
		seq, err := parse("}")
		p.pop()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect("}"); err != nil {
			return nil, err
		}
		e.Content = append(e.Content, scalar(key, e.Line, e.Column), seq)
		return e, nil
	}
	b, err := p.statements(ctxRepeat, "}")
	p.pop()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("}"); err != nil {
		return nil, err
	}
	if b.vars != nil {
		e.Content = append(e.Content, scalar("vars", b.vars.Line, b.vars.Column), b.vars)
	}
	if b.functions != nil {
		e.Content = append(e.Content, scalar("functions", b.functions.Line, b.functions.Column), b.functions)
	}
	elems := b.elements
	if elems == nil {
		elems = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	}
	e.Content = append(e.Content, scalar("elements", e.Line, e.Column), elems)
	return e, nil
}

// cond parses a conditional element:
//
//	if cond { statements } [else { statements }]
//
// The variables and functions of both blocks are those of the conditional
// element.
func (p *parser) cond() (*yaml.Node, error) {
	kw := p.advance()
	e := p.node(yaml.MappingNode, "!!map", "", kw)
	c, err := p.specValue()
	if err != nil {
		return nil, err
	}
	e.Content = append(e.Content, p.key("if", kw), c)
	var vars, funcs *yaml.Node
	merge := func(dst **yaml.Node, src *yaml.Node) {
		if src == nil {
			return
		}
		if *dst == nil {
			*dst = src
			return
		}
		(*dst).Content = append((*dst).Content, src.Content...)
	}
	var branches []*yaml.Node
	for i, k := range []string{"then", "else"} {
		if i == 1 {
			t := p.peek()
			if !(t.kind == tWord && t.text == "else") {
				break
			}
			p.advance()
		}
		open, err := p.expect("{")
		if err != nil {
			return nil, err
		}
		b, err := p.statements(ctxRepeat, "}")
		if err != nil {
			return nil, err
		}
		if _, err := p.expect("}"); err != nil {
			return nil, err
		}
		merge(&vars, b.vars)
		merge(&funcs, b.functions)
		elems := b.elements
		if elems == nil {
			elems = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		}
		branches = append(branches, p.key(k, open), elems)
	}
	if vars != nil {
		e.Content = append(e.Content, scalar("vars", vars.Line, vars.Column), vars)
	}
	if funcs != nil {
		e.Content = append(e.Content, scalar("functions", funcs.Line, funcs.Column), funcs)
	}
	e.Content = append(e.Content, branches...)
	return e, nil
}

var specWords = map[string]bool{"count": true, "from": true, "to": true, "step": true, "in": true, "if": true}

// specValue parses a value of the specification of a repetition up to a
// keyword of the specification or {.
func (p *parser) specValue() (*yaml.Node, error) {
	return p.fieldValue(field{}, func(t token) bool {
		return p.is(t, "{") || t.kind == tNL || t.kind == tEOF || (t.kind == tWord && specWords[t.text])
	})
}

// prescanComponents registers the parameters (and their types) of the
// components declared in the description, so that the attributes of
// instances are known also before the declaration of their component.
func (p *parser) prescanComponents() {
	toks := p.all
	for i := 0; i+1 < len(toks); i++ {
		t := toks[i]
		if t.kind != tWord || t.text != "component" || toks[i+1].kind != tWord ||
			i > 0 && toks[i-1].kind != tNL && !p.is(toks[i-1], ";") {
			continue
		}
		name := toks[i+1].text
		ps, ts := map[string]bool{}, map[string]string{}
		if j := i + 2; j < len(toks) && p.is(toks[j], "(") {
			depth, expectName := 0, true
			for j++; j < len(toks) && toks[j].kind != tEOF; j++ {
				t := toks[j]
				if depth == 0 && p.is(t, ")") {
					break
				}
				switch {
				case p.is(t, "(") || p.is(t, "[") || p.is(t, "{"):
					depth++
				case p.is(t, ")") || p.is(t, "]") || p.is(t, "}"):
					depth--
				case depth == 0 && p.is(t, ","):
					expectName = true
					continue
				case t.kind == tNL:
					continue
				}
				if depth == 0 && expectName && t.kind == tWord {
					ps[t.text] = true
					if j+2 < len(toks) && p.is(toks[j+1], ":") && toks[j+2].kind == tWord {
						ts[t.text] = toks[j+2].text
					}
				}
				expectName = false
			}
		}
		p.params[name], p.ptypes[name] = ps, ts
	}
}

// mergeText merges a text mapping given with the text attribute into a
// text given as quoted string after the type (its value).
func mergeText(m, v *yaml.Node) bool {
	if v.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value != "text" || m.Content[i+1].Kind != yaml.ScalarNode {
			continue
		}
		for j := 0; j+1 < len(v.Content); j += 2 {
			if v.Content[j].Value == "value" {
				return false
			}
		}
		s := m.Content[i+1]
		v.Content = append([]*yaml.Node{scalar("value", s.Line, s.Column), s}, v.Content...)
		m.Content[i+1] = v
		return true
	}
	return false
}

// mapValue returns the value of a key of a mapping.
func mapValue(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}
