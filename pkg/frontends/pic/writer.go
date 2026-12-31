package pic

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/spec"
)

// FromYAML translates the YAML representation of a description (the
// mapping of the document, or a document node) into the PIC like format.
//
// Every value is written in its most readable form that is translated back
// into the same YAML value: plain (expressions without ${...} where
// possible, vectors with a comma), otherwise quoted or as YAML flow
// collection. Descriptions that cannot be expressed in the format (for
// example element lists given by an expression) are reported as errors.
func FromYAML(n *yaml.Node) ([]byte, error) {
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		n = n.Content[0]
	}
	n = resolve(n)
	if n.Kind != yaml.MappingNode {
		return nil, errorf(n, "the description must be a mapping")
	}
	w := &writer{p: &parser{lexer: newLexer(""), params: map[string]map[string]bool{}, ptypes: map[string]map[string]string{}},
		headers: map[string]string{}}
	if comps := mapValue(n, "components"); comps != nil {
		if err := w.componentHeaders(resolve(comps)); err != nil {
			return nil, err
		}
	}
	if err := w.body(n, ctxDocument, ""); err != nil {
		return nil, err
	}
	return []byte(strings.TrimLeft(w.b.String(), "\n")), nil
}

// FromYAMLText translates a YAML description text into the PIC like format.
func FromYAMLText(src []byte) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 {
		return nil, nil
	}
	return FromYAML(&doc)
}

type writer struct {
	b      strings.Builder
	indent int
	// p holds the scopes and the parameters of the components; values are
	// checked by parsing them back with parsers sharing them.
	p *parser
	// headers are the component headers: component name(params)
	headers map[string]string
}

func errorf(n *yaml.Node, format string, args ...any) error {
	return spec.Errorf(spec.Pos{Line: n.Line, Column: n.Column}, format, args...)
}

func resolve(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

func (w *writer) line(s string) {
	if s == "" {
		w.b.WriteString("\n")
		return
	}
	for _, l := range wrap(strings.Repeat("  ", w.indent), s, maxLine, "    ") {
		w.b.WriteString(l + "\n")
	}
}

// comments writes the lines of a YAML comment.
func (w *writer) comments(c string) {
	if c == "" {
		return
	}
	for _, l := range strings.Split(c, "\n") {
		w.line(strings.TrimSpace(l))
	}
}

// lineComment returns a trailing comment.
func lineComment(c string) string {
	c = strings.TrimSpace(c)
	if c == "" {
		return ""
	}
	if !strings.HasPrefix(c, "# ") {
		c = "# " + strings.TrimLeft(c, "#")
	}
	return "  " + c
}

// capture returns the text written by f (at indentation 0).
func (w *writer) capture(f func() error) (string, error) {
	return w.captureAt(0, f)
}

// captureAt returns the text written by f at an indentation.
func (w *writer) captureAt(indent int, f func() error) (string, error) {
	b, old := w.b, w.indent
	w.b, w.indent = strings.Builder{}, indent
	err := f()
	s := w.b.String()
	w.b, w.indent = b, old
	return strings.TrimRight(s, "\n"), err
}

// raw writes lines written before (by captureAt).
func (w *writer) raw(s string) {
	if s != "" {
		w.b.WriteString(s + "\n")
	}
}

// listBlock returns the statements of a list of elements (key [ ... ]) at
// an indentation, ok is false if the list cannot be written as statements.
func (w *writer) listBlock(v *yaml.Node, indent int) (string, bool) {
	if v == nil || v.Kind != yaml.SequenceNode || len(v.Content) == 0 {
		return "", false
	}
	for _, e := range v.Content {
		if resolve(e).Kind != yaml.MappingNode {
			return "", false
		}
	}
	s, err := w.captureAt(indent, func() error { return w.elements(v, ctxList, "]") })
	return s, err == nil
}

////////////////////////////////////////////////////////////////////////////////
// bodies

var bodyKeys = map[string]bool{"vars": true, "functions": true, "styles": true, "types": true, "components": true, "elements": true}

// body writes the statements of the document, a component, a group or an
// align element.
func (w *writer) body(m *yaml.Node, ctx context, closer string) error {
	w.p.push(declaredNames(m)...)
	defer w.p.pop()
	settings := map[context]map[string]bool{ctxDocument: documentKeys, ctxComponent: componentKeys}[ctx]
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], resolve(m.Content[i+1])
		if bodyKeys[k.Value] || k.Value == "params" && ctx == ctxComponent {
			continue
		}
		if !settings[k.Value] || spec.IsElementType(k.Value) {
			return errorf(k, "unknown field %q", k.Value)
		}
		w.comments(k.HeadComment)
		st := map[context]reflect.Type{ctxDocument: documentType, ctxComponent: componentType}[ctx]
		if isTrue(v) && isFlag(st, k.Value) {
			w.line(k.Value + lineComment(k.LineComment))
			continue
		}
		f := fieldOf(st, k.Value)
		t, err := w.valueText(v, k.Value, f, false, func(sp *parser) (*yaml.Node, error) {
			return sp.fieldValue(f, func(t token) bool { return sp.endOfStatement(t, closer) })
		})
		if err != nil {
			return err
		}
		w.line(k.Value + ": " + t + lineComment(k.LineComment))
	}
	for _, key := range []string{"vars", "functions", "styles", "types", "components", "elements"} {
		k, v := mapEntry(m, key)
		if k == nil {
			continue
		}
		if v.Kind != yaml.MappingNode && key != "elements" || v.Kind != yaml.SequenceNode && key == "elements" {
			return errorf(v, "%s: unexpected value", key)
		}
		if ctx == ctxDocument && w.b.Len() > 0 {
			w.line("")
		}
		w.comments(k.HeadComment)
		var err error
		switch key {
		case "vars":
			err = w.vars(v, closer)
		case "functions":
			err = w.functions(v, closer)
		case "styles":
			err = w.styles(v, ctx, closer, "style")
		case "types":
			err = w.styles(v, ctx, closer, "type")
		case "components":
			if ctx != ctxDocument && ctx != ctxScope && ctx != ctxComponent {
				return errorf(k, "components can only be declared in the document, in scopes and in components")
			}
			if ctx == ctxScope || ctx == ctxComponent {
				if err = w.componentHeaders(v); err != nil {
					return err
				}
			}
			err = w.components(v)
		case "elements":
			err = w.elements(v, ctx, closer)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// declaredNames returns the variables and functions of a mapping.
func declaredNames(m *yaml.Node) []string {
	var res []string
	if v := resolve(mapValue(m, "vars")); v != nil && v.Kind == yaml.MappingNode {
		for i := 0; i < len(v.Content); i += 2 {
			res = append(res, v.Content[i].Value)
		}
	}
	if v := resolve(mapValue(m, "functions")); v != nil && v.Kind == yaml.MappingNode {
		for i := 0; i < len(v.Content); i += 2 {
			if m := signatureExp.FindStringSubmatch(v.Content[i].Value); m != nil {
				res = append(res, m[1])
			}
		}
	}
	return res
}

var (
	signatureExp = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s*\(.*\)\s*$`)
	identExp     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

func (w *writer) vars(m *yaml.Node, closer string) error {
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], resolve(m.Content[i+1])
		if !identExp.MatchString(k.Value) {
			return errorf(k, "invalid variable name %q", k.Value)
		}
		t, err := w.valueText(v, k.Value, field{}, false, func(sp *parser) (*yaml.Node, error) { return sp.settingValue(closer) })
		if err != nil {
			return err
		}
		w.comments(k.HeadComment)
		w.line("let " + k.Value + " = " + t + lineComment(k.LineComment))
	}
	return nil
}

func (w *writer) functions(m *yaml.Node, closer string) error {
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], resolve(m.Content[i+1])
		if !signatureExp.MatchString(k.Value) {
			return errorf(k, "invalid function signature %q", k.Value)
		}
		if v.Kind != yaml.ScalarNode {
			return errorf(v, "function %s: expression expected", k.Value)
		}
		want := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v.Value}
		t := strings.TrimSpace(v.Value)
		if !w.check(t, want, func(sp *parser) (*yaml.Node, error) { return sp.rawValue(closer) }) {
			return errorf(v, "function %s cannot be expressed in the PIC format", k.Value)
		}
		w.comments(k.HeadComment)
		w.line("func " + k.Value + " = " + t + lineComment(k.LineComment))
	}
	return nil
}

// styles writes the styles (kw style) or the types (kw type).
func (w *writer) styles(m *yaml.Node, ctx context, closer, kw string) error {
	if ctx != ctxDocument && ctx != ctxComponent && ctx != ctxGroup && ctx != ctxGraph && ctx != ctxScope {
		return errorf(m, "%ss cannot be defined here", kw)
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], resolve(m.Content[i+1])
		w.comments(k.HeadComment)
		if err := w.element(v, ctx, closer, kw+" "+w.nameText(k.Value)+": ", false); err != nil {
			return err
		}
	}
	return nil
}

////////////////////////////////////////////////////////////////////////////////
// components

// componentHeaders determines the headers of the components and registers
// their parameters (as the parser does for the written text).
func (w *writer) componentHeaders(m *yaml.Node) error {
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, c := m.Content[i], resolve(m.Content[i+1])
		if !identExp.MatchString(k.Value) {
			return errorf(k, "invalid component name %q", k.Value)
		}
		header := "component " + k.Value
		var names []string
		if params := resolve(mapValue(c, "params")); params != nil {
			if params.Kind != yaml.MappingNode {
				return errorf(params, "params: mapping expected")
			}
			var list []string
			for j := 0; j+1 < len(params.Content); j += 2 {
				pn, pv := params.Content[j], resolve(params.Content[j+1])
				if !identExp.MatchString(pn.Value) {
					return errorf(pn, "invalid parameter name %q", pn.Value)
				}
				names = append(names, pn.Value)
				t, err := w.param(pn.Value, pv)
				if err != nil {
					return err
				}
				list = append(list, t)
			}
			header += "(" + strings.Join(list, ", ") + ")"
		}
		sp, ok := w.sub(header)
		if !ok {
			return errorf(k, "component %s: the parameters cannot be expressed in the PIC format", k.Value)
		}
		sp.params, sp.ptypes = map[string]map[string]bool{}, map[string]map[string]string{}
		sp.prescanComponents()
		ps, ts := sp.params[k.Value], sp.ptypes[k.Value]
		if len(ps) != len(names) {
			return errorf(k, "component %s: the parameters cannot be expressed in the PIC format", k.Value)
		}
		for _, n := range names {
			if !ps[n] {
				return errorf(k, "component %s: the parameters cannot be expressed in the PIC format", k.Value)
			}
		}
		w.p.params[k.Value], w.p.ptypes[k.Value] = ps, ts
		w.headers[k.Value] = header
	}
	return nil
}

// param returns a parameter declaration: name [: type] [= default].
func (w *writer) param(name string, v *yaml.Node) (string, error) {
	if v.Kind == yaml.ScalarNode && v.ShortTag() == "!!null" {
		return name, nil
	}
	if v.Kind == yaml.MappingNode {
		typ := resolve(mapValue(v, "type"))
		other := false
		for i := 0; i < len(v.Content); i += 2 {
			if k := v.Content[i].Value; k != "type" && k != "default" {
				other = true
			}
		}
		if !other && typ != nil && typ.Kind == yaml.ScalarNode && identExp.MatchString(typ.Value) {
			def := resolve(mapValue(v, "default"))
			if def == nil {
				return name + ": " + typ.Value, nil
			}
			t, err := w.defaultText(def, typ.Value)
			if err != nil {
				return "", err
			}
			return name + ": " + typ.Value + " = " + t, nil
		}
	}
	t, err := w.defaultText(v, "")
	if err != nil {
		return "", err
	}
	return name + " = " + t, nil
}

func (w *writer) defaultText(v *yaml.Node, typ string) (string, error) {
	f := paramField(typ)
	t, err := w.valueText(v, "default", f, false, func(sp *parser) (*yaml.Node, error) { return sp.paramDefault(typ) })
	if err == nil && strings.Contains(t, "\n") {
		return "", errorf(v, "parameter default %q cannot be expressed in the PIC format", t)
	}
	return t, err
}

func (w *writer) components(m *yaml.Node) error {
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, c := m.Content[i], resolve(m.Content[i+1])
		if c.Kind != yaml.MappingNode {
			return errorf(c, "component %s: mapping expected", k.Value)
		}
		if i > 0 {
			w.line("")
		}
		w.comments(k.HeadComment)
		w.line(w.headers[k.Value] + " {")
		var names []string
		if params := resolve(mapValue(c, "params")); params != nil {
			for j := 0; j < len(params.Content); j += 2 {
				names = append(names, params.Content[j].Value)
			}
		}
		w.p.push(names...)
		w.indent++
		err := w.body(c, ctxComponent, "}")
		w.indent--
		w.p.pop()
		if err != nil {
			return err
		}
		w.line("}")
	}
	return nil
}

////////////////////////////////////////////////////////////////////////////////
// elements

var keywords = map[string]bool{"let": true, "func": true, "style": true, "component": true, "repeat": true}

func (w *writer) elements(seq *yaml.Node, ctx context, closer string) error {
	for _, e := range seq.Content {
		if err := w.element(resolve(e), ctx, closer, "", false); err != nil {
			return err
		}
	}
	return nil
}

type attr struct {
	key  string // the first word
	text string
}

// element writes an element statement. prefix is "style name: " for
// styles.
// word returns the first word of an attribute.
func (a attr) word() string {
	return strings.TrimSuffix(strings.Fields(a.text)[0], ":")
}

func (w *writer) element(e *yaml.Node, ctx context, closer, prefix string, cell bool) error {
	if e.Kind == yaml.ScalarNode {
		return errorf(e, "elements given by an expression (%s) cannot be expressed in the PIC format", e.Value)
	}
	if e.Kind != yaml.MappingNode {
		return errorf(e, "element expected")
	}
	if prefix == "" && mapValue(e, "repeat") != nil {
		return w.repeat(e, "", closer)
	}
	if prefix == "" && (mapValue(e, "then") != nil || mapValue(e, "else") != nil) {
		return w.cond(e)
	}
	w.comments(e.HeadComment)
	typ := scalarText(mapValue(e, "type"))
	done := map[string]bool{}
	head := prefix
	if n := resolve(mapValue(e, "name")); n != nil && prefix == "" && n.Kind == yaml.ScalarNode {
		head += w.nameText(n.Value) + ": "
		done["name"] = true
	}
	named := done["name"] || prefix != ""

	// kind
	var block func() error
	elems, rows := mapValue(e, "elements"), mapValue(e, "rows")
	blockFields := func() {
		for _, k := range []string{"type", "elements", "vars", "functions", "styles", "types"} {
			done[k] = true
		}
	}
	switch {
	case rows != nil && elems == nil && (typ == "" || typ == "table"):
		head += "table ["
		done["type"], done["rows"] = true, true
		block = func() error { return w.rows(resolve(rows), "]") }
	case typ == "graph" && elems == nil && rows == nil && w.graphBlock(e):
		// the nodes as statements, edges [...] and groups [...] in the block
		head += typ + " ["
		blockFields()
		done["nodes"] = true
		lists := map[string]string{}
		for _, k := range []string{"edges", "groups"} {
			if s, ok := w.listBlock(resolve(mapValue(e, k)), w.indent+2); ok {
				lists[k] = s
				done[k] = true
			}
		}
		block = func() error {
			m := groupBody(e)
			if n := mapValue(e, "nodes"); n != nil {
				m.Content = append(m.Content, scalar("elements", n.Line, n.Column), n)
			}
			if err := w.body(m, ctxGraph, "]"); err != nil {
				return err
			}
			for _, k := range []string{"edges", "groups"} {
				if s, ok := lists[k]; ok {
					w.line(k + " [")
					w.raw(s)
					w.line("]")
				}
			}
			return nil
		}
	case elems != nil && rows == nil && (typ == "align" || typ == "tree" || typ == "graph"):
		head += typ + " ["
		blockFields()
		block = func() error { return w.body(groupBody(e), ctxGroup, "]") }
	case elems != nil && rows == nil && (typ == "union" || typ == "cut" || typ == "intersection"):
		head += typ + " ["
		blockFields()
		block = func() error { return w.body(groupBody(e), ctxGroup, "]") }
	case elems != nil && rows == nil && typ == "scope":
		head += "scope ["
		blockFields()
		done["components"] = true
		block = func() error {
			m := groupBody(e)
			if k, c := mapEntry(e, "components"); k != nil {
				m.Content = append(m.Content, k, c)
			}
			return w.body(m, ctxScope, "]")
		}
	case elems != nil && rows == nil && (typ == "" || typ == "group"):
		if typ == "group" && strings.HasPrefix(prefix, "type ") {
			// a type of a group must name its base type
			head += "group "
		}
		head += "["
		blockFields()
		block = func() error { return w.body(groupBody(e), ctxGroup, "]") }
	case elems != nil || rows != nil:
		return errorf(e, "elements of type %q cannot be expressed in the PIC format", typ)
	case typ != "":
		if !wordSafe(typ) || arrows[typ] != "" || !(spec.IsElementType(typ) || typ == "scope" || w.p.params[typ] != nil || !elementKeys[typ]) {
			return errorf(e, "type %q cannot be expressed in the PIC format", typ)
		}
		head += typ + " "
		done["type"] = true
	}

	// texts and size following the type
	var pos []string
	if t := resolve(mapValue(e, "text")); t != nil && t.Kind == yaml.ScalarNode && t.ShortTag() == "!!str" && !isTemplate(t.Value) {
		pos = append(pos, quote(t.Value))
		done["text"] = true
	}
	// a size as first word of an element without type would be its type
	if s := resolve(mapValue(e, "size")); s != nil && (typ != "" || block != nil || done["text"]) {
		if word := sizeWord(s); word != "" {
			pos = append(pos, word)
			done["size"] = true
		}
	}

	// attributes
	params := w.p.params[typ]
	var attrs []attr
	// lists of elements as blocks: key [ statements ]
	type list struct{ key, text string }
	var lists []list
	for i := 0; i+1 < len(e.Content); i += 2 {
		k, v := e.Content[i].Value, resolve(e.Content[i+1])
		if done[k] || !listFields[k] || params[k] || k == "elements" {
			continue
		}
		if s, ok := w.listBlock(v, w.indent+1); ok {
			lists = append(lists, list{k, s})
			done[k] = true
		}
	}
	for i := 0; i+1 < len(e.Content); i += 2 {
		k, v := e.Content[i].Value, resolve(e.Content[i+1])
		if done[k] {
			continue
		}
		switch k {
		case "anchor":
			if v.Kind == yaml.ScalarNode && v.ShortTag() == "!!str" && wordSafe(v.Value) && !strings.HasPrefix(v.Value, ".") {
				attrs = append(attrs, attr{"with", "with " + v.Value})
				continue
			}
		case "scope":
			if v.Kind == yaml.ScalarNode && wordSafe(v.Value) {
				// first: an expression of a parameter before it would take it
				attrs = append([]attr{{"scope", "as scope " + v.Value}}, attrs...)
				continue
			}
		case "arrow":
			if a := arrowWord(v); a != "" {
				attrs = append(attrs, attr{a, a})
				continue
			}
		case "params":
			if list, ok := w.params(v, params, closer); ok {
				attrs = append(attrs, list...)
				continue
			}
		}
		if !elementKeys[k] {
			return errorf(e.Content[i], "unknown field %q", k)
		}
		if params[k] {
			return errorf(e.Content[i], "field %q has the name of a parameter of component %q: it cannot be expressed in the PIC format", k, typ)
		}
		a, err := w.attribute(typ, k, v, closer)
		if err != nil {
			return err
		}
		attrs = append(attrs, a)
	}

	// the first word of an element without type must not be read as type,
	// statement keyword or setting
	if typ == "" && block == nil && len(pos) == 0 {
		settings := map[context]map[string]bool{ctxDocument: documentKeys, ctxComponent: componentKeys}[ctx]
		first := -1
		for i, a := range attrs {
			// a keyed attribute (text: ...) is never read as type
			if word := a.word(); (spec.IsElementType(word) || w.p.params[word] != nil) && !strings.HasPrefix(a.text, word+":") {
				continue
			}
			if !named && (settings[a.key] || keywords[a.key] && a.key != "style") {
				continue
			}
			first = i
			break
		}
		switch {
		case len(attrs) == 0 && cell:
			return errorf(e, "empty table cells are written as ~")
		case len(attrs) == 0 && len(lists) > 0 && !cell:
			// key [ ... ] as first word is a list block
			first = -2
		case len(attrs) == 0:
			return errorf(e, "elements without fields cannot be expressed in the PIC format")
		case first < 0:
			return errorf(e, "element cannot be expressed in the PIC format (its first field %q would be read as type, keyword or setting)", attrs[0].key)
		}
		if first >= 0 {
			attrs = append(append([]attr{attrs[first]}, attrs[:first]...), attrs[first+1:]...)
		}
	}
	if cell && typ == "" && block == nil && len(attrs) == 0 && len(pos) == 1 && done["text"] {
		return errorf(e, "a table cell with only a text is a text element: the element cannot be expressed in the PIC format")
	}

	var tail []string
	tail = append(tail, pos...)
	for _, a := range attrs {
		tail = append(tail, a.text)
	}
	rest := strings.Join(tail, " ")
	if block == nil && len(lists) == 0 {
		w.line(strings.TrimRight(head+rest, " ") + lineComment(e.LineComment))
		return nil
	}
	open := head + rest
	if block != nil {
		w.line(head)
		w.indent++
		err := block()
		w.indent--
		if err != nil {
			return err
		}
		open = "] " + rest
	}
	for _, l := range lists {
		w.line(strings.TrimRight(open, " ") + " " + l.key + " [")
		w.raw(l.text)
		open = "]"
	}
	w.line(strings.TrimRight(open, " ") + lineComment(e.LineComment))
	return nil
}

// graphBlock reports whether the nodes of a graph are written as the
// statements of its block: all nodes are mappings.
func (w *writer) graphBlock(e *yaml.Node) bool {
	n := resolve(mapValue(e, "nodes"))
	if n == nil || n.Kind != yaml.SequenceNode {
		return false
	}
	for _, c := range n.Content {
		if resolve(c).Kind != yaml.MappingNode {
			return false
		}
	}
	return true
}

// groupBody returns the fields of a group written as statements.
func groupBody(e *yaml.Node) *yaml.Node {
	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for i := 0; i+1 < len(e.Content); i += 2 {
		switch e.Content[i].Value {
		case "vars", "functions", "styles", "types", "elements":
			m.Content = append(m.Content, e.Content[i], e.Content[i+1])
		}
	}
	return m
}

// params returns the parameters of an instance as attributes, if all of
// them are parameters of the component.
func (w *writer) params(v *yaml.Node, params map[string]bool, closer string) ([]attr, bool) {
	if v.Kind != yaml.MappingNode || params == nil {
		return nil, false
	}
	var res []attr
	for i := 0; i+1 < len(v.Content); i += 2 {
		k, pv := v.Content[i].Value, resolve(v.Content[i+1])
		if !params[k] {
			return nil, false
		}
		f := field{}
		for typ, ps := range w.p.params {
			if ps[k] && sameSet(ps, params) {
				f = paramField(w.p.ptypes[typ][k])
			}
		}
		if isTrue(pv) {
			res = append(res, attr{k, k})
			continue
		}
		parse := func(sp *parser) (*yaml.Node, error) {
			return sp.fieldValue(f, sp.attrStop(closer, params))
		}
		t, err := w.valueText(pv, k, f, false, parse)
		if err != nil {
			return nil, false
		}
		res = append(res, attr{k, k + ": " + t})
	}
	return res, true
}

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func arrowWord(v *yaml.Node) string {
	if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!str" {
		return ""
	}
	for w, a := range arrows {
		if a == v.Value {
			return w
		}
	}
	return ""
}

// sizeWord returns the size as one word (100x50), or "".
func sizeWord(s *yaml.Node) string {
	if s.Kind != yaml.SequenceNode || len(s.Content) != 2 {
		return ""
	}
	a, b := resolve(s.Content[0]), resolve(s.Content[1])
	if a.Kind != yaml.ScalarNode || b.Kind != yaml.ScalarNode {
		return ""
	}
	word := a.Value + "x" + b.Value
	m := sizeExp.FindStringSubmatch(word)
	if m == nil || m[1] != a.Value || !wordSafe(word) || strings.Contains(word, "${") {
		// with expressions: size: (a, b)
		return ""
	}
	p := &parser{lexer: newLexer("")}
	if p.plain(a.Value, token{}).Tag != a.ShortTag() || p.plain(b.Value, token{}).Tag != b.ShortTag() {
		return ""
	}
	return word
}

////////////////////////////////////////////////////////////////////////////////
// repetitions and tables

func (w *writer) repeat(e *yaml.Node, kind, closer string) error {
	for i := 0; i < len(e.Content); i += 2 {
		switch e.Content[i].Value {
		case "repeat", "if", "elements":
		case "vars", "functions":
			if kind != "" {
				return errorf(e.Content[i], "%s of repetitions of table rows or cells cannot be expressed in the PIC format", e.Content[i].Value)
			}
		case "rows":
			if kind != "rows" {
				return errorf(e.Content[i], "unexpected field rows")
			}
		default:
			return errorf(e.Content[i], "unknown field %q of a repetition", e.Content[i].Value)
		}
	}
	w.comments(e.HeadComment)
	s := resolve(mapValue(e, "repeat"))
	head := []string{"repeat"}
	var vars []string
	specText := func(v *yaml.Node) (string, error) {
		return w.valueText(resolve(v), "repeat", field{}, false, func(sp *parser) (*yaml.Node, error) { return sp.specValue() })
	}
	var parts []string
	add := func(word string, v *yaml.Node) error {
		t, err := specText(v)
		if err != nil {
			return err
		}
		if word == "count" && numberExp.MatchString(t) {
			parts = append(parts, t)
		} else {
			parts = append(parts, word, t)
		}
		return nil
	}
	switch s.Kind {
	case yaml.ScalarNode:
		key := "in"
		if s.ShortTag() == "!!int" {
			key = "count"
		}
		if err := add(key, s); err != nil {
			return err
		}
	case yaml.MappingNode:
		v, idx := scalarText(mapValue(s, "var")), scalarText(mapValue(s, "index"))
		if idx != "" && v == "" {
			v = "i"
		}
		for _, n := range []string{v, idx} {
			if n != "" && (!identExp.MatchString(n) || specWords[n]) {
				return errorf(s, "invalid variable name %q", n)
			}
		}
		switch {
		case idx != "":
			head = append(head, v+", "+idx)
			vars = append(vars, v, idx)
		case v != "":
			head = append(head, v)
			vars = append(vars, v)
		}
		for i := 0; i < len(s.Content); i += 2 {
			k := s.Content[i].Value
			switch k {
			case "var", "index":
			case "count", "from", "to", "step":
				if err := add(k, s.Content[i+1]); err != nil {
					return err
				}
			case "values":
				if err := add("in", s.Content[i+1]); err != nil {
					return err
				}
			default:
				return errorf(s.Content[i], "unknown field %q of a repetition", k)
			}
		}
	default:
		return errorf(s, "repeat: unexpected value")
	}
	if c := mapValue(e, "if"); c != nil {
		t, err := specText(c)
		if err != nil {
			return err
		}
		parts = append(parts, "if", t)
	}
	w.line(strings.Join(append(head, parts...), " ") + " {" + lineComment(e.LineComment))
	w.p.push(vars...)
	defer w.p.pop()
	w.indent++
	var err error
	switch kind {
	case "":
		body := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		for i := 0; i+1 < len(e.Content); i += 2 {
			switch e.Content[i].Value {
			case "vars", "functions", "elements":
				body.Content = append(body.Content, e.Content[i], e.Content[i+1])
			}
		}
		err = w.body(body, ctxRepeat, "}")
	case "rows":
		err = w.rows(resolve(mapValue(e, "rows")), "}")
	case "cells":
		err = w.cells(resolve(mapValue(e, "elements")), "}")
	}
	w.indent--
	if err != nil {
		return err
	}
	w.line("}")
	return nil
}

// cond writes a conditional element: if cond { ... } else { ... }; its
// variables and functions are written into the first block.
func (w *writer) cond(e *yaml.Node) error {
	for i := 0; i < len(e.Content); i += 2 {
		switch e.Content[i].Value {
		case "if", "then", "else", "vars", "functions":
		default:
			return errorf(e.Content[i], "unknown field %q of a conditional element", e.Content[i].Value)
		}
	}
	w.comments(e.HeadComment)
	c, err := w.valueText(resolve(mapValue(e, "if")), "if", field{}, false, func(sp *parser) (*yaml.Node, error) { return sp.specValue() })
	if err != nil {
		return err
	}
	w.line("if " + c + " {" + lineComment(e.LineComment))
	scope := true // the variables and functions: into the first block
	for _, k := range []string{"then", "else"} {
		br := resolve(mapValue(e, k))
		if k == "else" {
			if br == nil {
				break
			}
			w.line("} else {")
		}
		body := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		if scope && (br != nil || k == "else") {
			for _, f := range []string{"vars", "functions"} {
				if v := mapValue(e, f); v != nil {
					body.Content = append(body.Content, scalar(f, 0, 0), v)
				}
			}
			scope = false
		}
		if br != nil {
			if br.Kind == yaml.MappingNode {
				br = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: []*yaml.Node{br}}
			}
			body.Content = append(body.Content, scalar("elements", 0, 0), br)
		}
		w.indent++
		err := w.body(body, ctxRepeat, "}")
		w.indent--
		if err != nil {
			return err
		}
	}
	w.line("}")
	return nil
}

// rows writes the rows of a table.
func (w *writer) rows(seq *yaml.Node, closer string) error {
	if seq == nil || seq.Kind != yaml.SequenceNode {
		return errorf(seq, "rows: sequence expected")
	}
	for _, r := range seq.Content {
		r = resolve(r)
		switch {
		case r.Kind == yaml.SequenceNode:
			text, err := w.capture(func() error { return w.cells(r, "]") })
			if err != nil {
				return err
			}
			if !strings.Contains(text, "\n") && !strings.Contains(text, "#") {
				w.line("[" + strings.ReplaceAll(text, "\n", "; ") + "]")
				continue
			}
			w.line("[")
			w.indent++
			err = w.cells(r, "]")
			w.indent--
			if err != nil {
				return err
			}
			w.line("]")
		case r.Kind == yaml.MappingNode && mapValue(r, "repeat") != nil:
			if err := w.repeat(r, "rows", closer); err != nil {
				return err
			}
		default:
			return errorf(r, "table row expected")
		}
	}
	return nil
}

// cells writes the cells of a table row, separated by ";" on one line if
// possible.
func (w *writer) cells(seq *yaml.Node, closer string) error {
	if seq == nil || seq.Kind != yaml.SequenceNode {
		return errorf(seq, "cells: sequence expected")
	}
	var texts []string
	multi := false
	for _, c := range seq.Content {
		c = resolve(c)
		var t string
		var err error
		switch {
		case c.Kind == yaml.ScalarNode && c.ShortTag() == "!!null":
			t = "~"
		case c.Kind == yaml.ScalarNode && c.ShortTag() == "!!str":
			t = quote(c.Value)
		case c.Kind == yaml.MappingNode && mapValue(c, "repeat") != nil:
			t, err = w.capture(func() error { return w.repeat(c, "cells", closer) })
			multi = true
		default:
			t, err = w.capture(func() error { return w.element(c, ctxGroup, closer, "", true) })
		}
		if err != nil {
			return err
		}
		if strings.Contains(t, "\n") || strings.Contains(t, "#") {
			multi = true
		}
		texts = append(texts, t)
	}
	if !multi {
		w.line(strings.Join(texts, "; "))
		return nil
	}
	for _, t := range texts {
		for _, l := range strings.Split(t, "\n") {
			w.line(l)
		}
	}
	return nil
}

////////////////////////////////////////////////////////////////////////////////
// values

// attribute returns an attribute of an element: a flag, a word implying
// its field, a part of a sentence (word value) or key: value.
func (w *writer) attribute(typ, k string, v *yaml.Node, closer string) (attr, error) {
	parse := func(keyed bool) func(sp *parser) (*yaml.Node, error) {
		return func(sp *parser) (*yaml.Node, error) {
			n, _, err := sp.attribute(typ, k, keyed, closer)
			if n == nil && err == nil {
				err = errorf(v, "unknown attribute")
			}
			return n, err
		}
	}
	f := elementField(k)
	switch {
	case isTrue(v) && isFlag(elementType, k):
		return attr{k, k}, nil
	case v.Kind == yaml.ScalarNode && v.ShortTag() == "!!str" && implied[v.Value] == k:
		return attr{k, v.Value}, nil
	case sentence[k]:
		if t, err := w.valueText(v, k, f, listKeys[k], parse(false)); err == nil {
			return attr{k, k + " " + t}, nil
		}
	}
	t, err := w.valueText(v, k, f, listKeys[k], parse(true))
	if err != nil {
		return attr{}, err
	}
	return attr{k, k + ": " + t}, nil
}

func isTrue(v *yaml.Node) bool {
	return v.Kind == yaml.ScalarNode && v.ShortTag() == "!!bool" && v.Value == "true"
}

func isTemplate(s string) bool {
	_, ok := wholeTemplate(s)
	return ok
}

// nameText returns a name: a word or a quoted string.
func (w *writer) nameText(name string) string {
	if wordSafe(name) && !elementKeys[name] && !documentKeys[name] && !componentKeys[name] {
		return name
	}
	return quote(name)
}

// valueText returns the most readable text of a value that is parsed back
// into the same YAML value by parse.
func (w *writer) valueText(v *yaml.Node, key string, f field, list bool, parse func(*parser) (*yaml.Node, error)) (string, error) {
	// a length or angle given as text is an expression of the field
	var alt *yaml.Node
	if t := base(f.t); (t == lengthType || t == angleType) && v.Kind == yaml.ScalarNode && v.ShortTag() == "!!str" &&
		!isTemplate(v.Value) && !strings.HasPrefix(v.Value, "\\") {
		alt = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "${" + v.Value + "}"}
	}
	// points: the templates of declared names and of expressions of them
	// are not needed
	if f.point() || list {
		if t, ok := w.pointText(v); ok && w.checkWith(t, v, parse, pointEqual) {
			return t, nil
		}
	}
	for _, c := range w.candidates(v, f, list) {
		if w.check(c, v, parse) || alt != nil && w.check(c, alt, parse) {
			return c, nil
		}
	}
	return "", errorf(v, "value of %q cannot be expressed in the PIC format", key)
}

// pointText returns a point (or a list of points) with the templates
// removed that the parser inserts again: declared names (and their
// fields), and expressions of declared names that are a whole component
// of a vector or the whole point.
func (w *writer) pointText(v *yaml.Node) (string, bool) {
	switch v.Kind {
	case yaml.ScalarNode:
		if v.ShortTag() != "!!str" || !strings.Contains(v.Value, "${") || strings.HasPrefix(v.Value, "\\") {
			return "", false
		}
		t, ok := w.untemplatePoint(v.Value)
		return unvectors(t), ok
	case yaml.SequenceNode:
		var parts []string
		changed := false
		for _, c := range v.Content {
			c = resolve(c)
			if c.Kind != yaml.ScalarNode || c.ShortTag() != "!!str" {
				return "", false
			}
			t, ok := w.untemplatePoint(c.Value)
			changed = changed || ok
			parts = append(parts, unvectors(t))
		}
		return strings.Join(parts, ", "), changed
	}
	return "", false
}

// untemplatePoint removes the templates of a point that are inserted
// again by the parser (see pointText).
func (w *writer) untemplatePoint(s string) (string, bool) {
	var b strings.Builder
	changed := false
	for i := 0; i < len(s); {
		if !strings.HasPrefix(s[i:], "${") {
			b.WriteByte(s[i])
			i++
			continue
		}
		end := skipTemplate(s, i)
		e := s[i+2 : end-1]
		var prev, next byte
		if i > 0 {
			prev = s[i-1]
		}
		if end < len(s) {
			next = s[end]
		}
		// an angle anchor (a.@${x}) or a percentage (${x}%) keeps the template
		separated := !isNameChar(prev) && !strings.ContainsRune(".}$@", rune(prev)) && !isNameChar(next) && !strings.ContainsRune(".$%", rune(next))
		component := strings.ContainsRune("(;", rune(prev)) && strings.ContainsRune(";)", rune(next)) || i == 0 && end == len(s)
		if separated && w.declaredOnly(e) && (pathExp.MatchString(e) || component) {
			b.WriteString(e)
			changed = true
		} else {
			b.WriteString(s[i:end])
		}
		i = end
	}
	return b.String(), changed
}

var (
	pathExp     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*$`)
	pointExpExp = regexp.MustCompile(`^[A-Za-z0-9_ .+\-*/()]*$`)
	nameExp     = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
)

// declaredOnly reports whether an expression is arithmetic of declared
// names (with fields) and numbers, without function calls.
func (w *writer) declaredOnly(e string) bool {
	if !pointExpExp.MatchString(e) {
		return false
	}
	for _, m := range nameExp.FindAllStringIndex(e, -1) {
		if m[0] > 0 && (e[m[0]-1] == '.' || e[m[0]-1] >= '0' && e[m[0]-1] <= '9') {
			// a field or a unit
			continue
		}
		rest := strings.TrimLeft(e[m[1]:], " ")
		if !w.p.declared(e[m[0]:m[1]]) || strings.HasPrefix(rest, "(") {
			return false
		}
	}
	return true
}

// pointEqual compares points: the templates do not matter (the parser
// inserts the declared names only).
func pointEqual(a, b *yaml.Node) bool {
	a, b = resolve(a), resolve(b)
	if a == nil || b == nil || a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case yaml.ScalarNode:
		return a.ShortTag() == b.ShortTag() && untemplate(a.Value) == untemplate(b.Value)
	case yaml.SequenceNode:
		if len(a.Content) != len(b.Content) {
			return false
		}
		for i := range a.Content {
			if !pointEqual(a.Content[i], b.Content[i]) {
				return false
			}
		}
		return true
	}
	return false
}

func (w *writer) candidates(v *yaml.Node, f field, list bool) []string {
	switch v.Kind {
	case yaml.ScalarNode:
		return scalarCandidates(v, f)
	case yaml.SequenceNode, yaml.MappingNode:
		var res []string
		if f.pair() && v.Kind == yaml.SequenceNode && len(v.Content) == 2 {
			// a dimension: (a, b)
			a, b := scalarCandidates(resolve(v.Content[0]), field{}), scalarCandidates(resolve(v.Content[1]), field{})
			if len(a) > 0 && len(b) > 0 && resolve(v.Content[0]).Kind == yaml.ScalarNode && resolve(v.Content[1]).Kind == yaml.ScalarNode {
				res = append(res, "("+a[0]+", "+b[0]+")")
			}
		}
		if list && v.Kind == yaml.SequenceNode {
			var parts []string
			for _, c := range v.Content {
				c = resolve(c)
				if c.Kind != yaml.ScalarNode {
					parts = nil
					break
				}
				parts = append(parts, unvectors(c.Value))
			}
			if len(parts) == len(v.Content) {
				res = append(res, strings.Join(parts, ", "))
			}
		}
		return append(res, w.flow(v, f, false), w.flow(v, f, true))
	}
	return nil
}

// scalarCandidates are the texts of a scalar: the expression of a
// template, a literal, a point, a quoted string.
func scalarCandidates(v *yaml.Node, f field) []string {
	s := v.Value
	if t := base(f.t); (t == lengthType || t == angleType) && v.ShortTag() == "!!str" && !isTemplate(s) && !strings.HasPrefix(s, "\\") {
		return []string{s, quote(s)}
	}
	if v.ShortTag() == "!!null" {
		return []string{"null"}
	}
	if v.ShortTag() == "!!str" && strings.HasPrefix(s, "\\") {
		// a text marked as text: a quoted string
		return []string{quote(s)}
	}
	var res []string
	if e, ok := wholeTemplate(s); ok {
		res = append(res, e, unvectors(e))
	}
	if f.point() || len(f.values) > 0 || v.ShortTag() != "!!str" {
		res = append(res, unvectors(s), s)
	} else if _, ok := expr.LiteralValue(s); ok || strings.TrimSpace(s) == s && s != "" && wordSafe(s) {
		res = append(res, s)
	}
	if v.ShortTag() == "!!str" {
		res = append(res, quote(s))
	}
	return res
}

// check reports whether a text is parsed back into the value.
func (w *writer) check(text string, want *yaml.Node, parse func(*parser) (*yaml.Node, error)) bool {
	return w.checkWith(text, want, parse, equal)
}

// checkWith reports whether a text is parsed back into the value with an
// equality of the values.
func (w *writer) checkWith(text string, want *yaml.Node, parse func(*parser) (*yaml.Node, error), eq func(a, b *yaml.Node) bool) bool {
	sp, ok := w.sub(text)
	if !ok {
		return false
	}
	n, err := parse(sp)
	return err == nil && sp.peek().kind == tEOF && eq(n, want)
}

// sub returns a parser for a text, sharing the scope and the components.
func (w *writer) sub(text string) (*parser, bool) {
	p, err := newParser(text)
	if err != nil {
		return nil, false
	}
	p.params, p.ptypes, p.scope = w.p.params, w.p.ptypes, w.p.scope
	return p, true
}

var flowKeyExp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// flow returns a value as flow collection: scalars as their first
// candidate read back as the value (strings quoted with quoteAll).
func (w *writer) flow(n *yaml.Node, f field, quoteAll bool) string {
	n = resolve(n)
	switch n.Kind {
	case yaml.MappingNode:
		st := f.structType()
		isStruct := st != nil
		var parts []string
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i].Value
			kt := k
			if !flowKeyExp.MatchString(k) {
				kt = strconv.Quote(k)
			}
			v := resolve(n.Content[i+1])
			if kt == k && isTrue(v) && (!isStruct || isFlag(st, k)) && !(isStruct && impliedFields(st)[k] != "") {
				// a flag: true without value
				parts = append(parts, k)
				continue
			}
			if isStruct && v.Kind == yaml.ScalarNode && v.ShortTag() == "!!str" && impliedFields(st)[v.Value] == k && !quoteAll {
				parts = append(parts, v.Value)
				continue
			}
			parts = append(parts, kt+": "+w.flow(v, f.member(k), quoteAll))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case yaml.SequenceNode:
		var parts []string
		for _, c := range n.Content {
			parts = append(parts, w.flow(c, f.member(""), quoteAll))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	if quoteAll && n.ShortTag() == "!!str" && !isTemplate(n.Value) {
		return quote(n.Value)
	}
	cs := scalarCandidates(n, f)
	for _, c := range cs {
		if w.flowScalar(c, n, f) {
			return c
		}
	}
	return cs[len(cs)-1]
}

// flowScalar reports whether a scalar in a flow collection is read back as
// the value.
func (w *writer) flowScalar(text string, want *yaml.Node, f field) bool {
	if text == "" || strings.Contains(text, "\n") {
		return false
	}
	sp, ok := w.sub(text)
	if !ok {
		return false
	}
	n, err := sp.valueIn(f, sp.flowStop, 1)
	return err == nil && sp.peek().kind == tEOF && equal(n, want)
}

// plainTag returns the tag of a plain YAML scalar.
func plainTag(s string) string {
	var n yaml.Node
	if yaml.Unmarshal([]byte(s), &n) != nil || len(n.Content) == 0 {
		return ""
	}
	return n.Content[0].ShortTag()
}

// meaning returns the meaning of a scalar: quotes do not matter, a text
// that is an expression of literals is a value, a leading backslash marks a
// text (\5mm).
func meaning(n *yaml.Node) string {
	switch t := n.ShortTag(); t {
	case "!!null":
		return t
	case "!!int", "!!float":
		return literalMeaning(n.Value)
	case "!!str":
		if strings.HasPrefix(n.Value, "\\") {
			return "text " + n.Value[1:]
		}
		if e, ok := wholeTemplate(n.Value); ok {
			if _, ok := expr.LiteralValue(e); ok {
				return literalMeaning(e)
			}
		}
		if _, ok := expr.LiteralValue(n.Value); ok {
			return literalMeaning(n.Value)
		}
		return "text " + n.Value
	default:
		return t + " " + n.Value
	}
}

// literalMeaning returns the meaning of an expression of literals.
func literalMeaning(s string) string {
	v, _ := expr.LiteralValue(s)
	t, _ := expr.String(v)
	return "value " + expr.TypeName(v) + " " + t
}

func equal(a, b *yaml.Node) bool {
	a, b = resolve(a), resolve(b)
	if a == nil || b == nil || a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case yaml.ScalarNode:
		return meaning(a) == meaning(b)
	case yaml.MappingNode, yaml.SequenceNode:
		if len(a.Content) != len(b.Content) {
			return false
		}
		for i := range a.Content {
			if a.Kind == yaml.MappingNode && i%2 == 0 {
				if a.Content[i].Value != b.Content[i].Value {
					return false
				}
				continue
			}
			if !equal(a.Content[i], b.Content[i]) {
				return false
			}
		}
		return true
	}
	return false
}

// quote returns a quoted string of the format.
func quote(s string) string {
	s = spec.Unescape(s)
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`).Replace(s) + `"`
}

// wordSafe reports whether a text is read as one word.
func wordSafe(s string) bool {
	l := newLexer(s)
	toks, err := l.tokens()
	return err == nil && len(toks) == 2 && toks[0].kind == tWord && toks[0].text == s
}

// wholeTemplate returns the expression of a text that is one template.
func wholeTemplate(s string) (string, bool) {
	if !strings.HasPrefix(s, "${") || skipTemplate(s, 0) != len(s) {
		return "", false
	}
	return s[2 : len(s)-1], true
}

// unvectors rewrites the vectors (x;y) of the YAML format to the PIC
// notation (x, y): the reverse of vectors.
func unvectors(s string) string {
	if !strings.Contains(s, ";") {
		return s
	}
	b := []byte(s)
	var out []byte
	var stack []bool
	for i := 0; i < len(b); i++ {
		start := i
		switch c := b[i]; {
		case c == '"' || c == '\'':
			for i++; i < len(b) && b[i] != c; i++ {
				if c == '"' && b[i] == '\\' {
					i++
				}
			}
		case c == '$' && i+1 < len(b) && b[i+1] == '{':
			i = skipTemplate(s, i) - 1
		case c == '(':
			stack = append(stack, i == 0 || !isNameChar(b[i-1]))
		case c == '[' || c == '{':
			stack = append(stack, false)
		case c == ')' || c == ']' || c == '}':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case c == ';':
			if len(stack) > 0 && stack[len(stack)-1] {
				out = append(out, ',')
				continue
			}
		}
		out = append(out, b[start:i+1]...)
	}
	return string(out)
}

// untemplate replaces the templates ${e} embedded in a text by their
// expressions e (the result is checked to be read back into the value).
func untemplate(s string) string {
	if !strings.Contains(s, "${") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], "${") {
			if end := skipTemplate(s, i); end > i+2 && end <= len(s) {
				b.WriteString(s[i+2 : end-1])
				i = end
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func scalarText(n *yaml.Node) string {
	n = resolve(n)
	if n == nil || n.Kind != yaml.ScalarNode {
		return ""
	}
	return n.Value
}

func mapEntry(m *yaml.Node, key string) (*yaml.Node, *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i], resolve(m.Content[i+1])
		}
	}
	return nil, nil
}
