package pic

import (
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/expr"
)

// Expressions without ${...}: values referring to declared names (the
// variables of let, the functions of func, the parameters of components
// and the variables of repetitions) are expressions. They are translated
// to the ${...} templates of the YAML format.

// mode is the way a value is checked for expressions.
type mode int

const (
	// modeNone: values are kept (names of styles, anchors, types).
	modeNone mode = iota
	// modeValue: a value that is a valid expression becomes one template,
	// otherwise the names are replaced (inserted into the text).
	modeValue
	// modePoint: point expressions, the names are replaced.
	modePoint
)

var (
	// pointKeys are the attributes with point expressions (anchors: the
	// values of its mapping).
	pointKeys = map[string]bool{"at": true, "from": true, "to": true, "via": true, "around": true, "anchors": true}
	// literalKeys are the attributes whose values are names.
	literalKeys = map[string]bool{"style": true, "anchor": true, "hotspot": true, "type": true, "name": true, "styleScope": true, "flow": true, "compass": true, "cellAnchor": true}

	simpleExp = regexp.MustCompile(`^[-+]?[A-Za-z0-9_.#%]+$`)
)

// modeOf returns the mode of the value of a key, inherited is the mode of
// the enclosing value.
func modeOf(key string, inherited mode) mode {
	switch {
	case pointKeys[key]:
		return modePoint
	case literalKeys[key]:
		return modeNone
	case inherited == modePoint:
		return modePoint
	}
	return modeValue
}

// names is a scope of declared names.
type names struct {
	parent *names
	set    map[string]bool
}

func (p *parser) push(list ...string) {
	s := &names{parent: p.scope, set: map[string]bool{}}
	for _, n := range list {
		s.set[n] = true
	}
	p.scope = s
}

func (p *parser) pop() { p.scope = p.scope.parent }

func (p *parser) declared(name string) bool {
	for s := p.scope; s != nil; s = s.parent {
		if s.set[name] {
			return true
		}
	}
	return false
}

// prescan returns the variables and functions declared by the statements
// of a block up to the closer, so that they can be used before their
// declaration.
func (p *parser) prescan(closer string) []string {
	var res []string
	depth := 0
	start := true
	for i := p.i; i < len(p.toks); i++ {
		t := p.toks[i]
		if t.kind == tEOF {
			break
		}
		if t.kind == tPunct {
			switch t.text {
			case "(", "[", "{":
				depth++
			case ")", "]", "}":
				if depth == 0 {
					return res
				}
				depth--
			}
		}
		if depth == 0 && closer != "" && p.is(t, closer) {
			break
		}
		if depth == 0 && start && t.kind == tWord && (t.text == "let" || t.text == "func") && i+1 < len(p.toks) && p.toks[i+1].kind == tWord {
			res = append(res, p.toks[i+1].text)
		}
		start = depth == 0 && (t.kind == tNL || p.is(t, ";"))
	}
	return res
}

// exprText translates the expressions of a value. Every value is an
// expression: values that are valid expressions are evaluated (also
// without declared names: 2 * 3, lighten(gold, 20%)), except simple
// literals, which are their own value (gold, 12, 50%, round). Values that
// are no expression (stroke shorthands like 1 dashed gray) or contain
// unknown names (sans-serif) are texts: the declared names are inserted.
// In point expressions (an expression language of its own), the declared
// names are inserted.
func (p *parser) exprText(s string, m mode) string {
	if m == modeNone || strings.Contains(s, "${") && !p.hasNames(s) {
		return s
	}
	if m == modeValue && !simpleExp.MatchString(s) && expr.Check(s) == nil && p.allKnown(s) {
		return "${" + s + "}"
	}
	return p.wrapNames(s)
}

// allKnown reports whether all names of an expression are known: declared
// names, built-in functions, colors and constants.
func (p *parser) allKnown(s string) bool {
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '"' || c == '\'':
			i = skipQuoted(s, i)
		case c == '$' && i+1 < len(s) && s[i+1] == '{':
			i = skipTemplate(s, i)
		case isNameStart(c) && (i == 0 || s[i-1] != '.' && !isNameChar(s[i-1])):
			j := i
			for j < len(s) && isNameChar(s[j]) {
				j++
			}
			if !p.known(s[i:j]) {
				return false
			}
			// fields of declared names
			for j < len(s) && s[j] == '.' {
				for j++; j < len(s) && isNameChar(s[j]); j++ {
				}
			}
			i = j
		default:
			i++
		}
	}
	return true
}

func (p *parser) known(name string) bool {
	switch {
	case p.declared(name), builtinNames[name], color.IsNamed(name):
		return true
	}
	switch name {
	case "true", "false", "null", "pi", "none", "transparent":
		return true
	}
	return false
}

var builtinNames = func() map[string]bool {
	m := map[string]bool{}
	for _, n := range expr.Builtins() {
		m[n] = true
	}
	return m
}()

// exprNode translates the expressions of the plain scalars of a node.
func (p *parser) exprNode(n *yaml.Node, m mode) {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.Style == 0 && n.Tag == "!!str" {
			n.Value = p.exprText(n.Value, m)
		}
	case yaml.SequenceNode:
		for _, c := range n.Content {
			p.exprNode(c, m)
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			p.exprNode(n.Content[i+1], modeOf(n.Content[i].Value, m))
		}
	}
}

// scanNames calls f for the declared names outside of quoted strings and
// ${...} templates (start and end offsets of the name and its accessors:
// calls, indices and fields). It returns false if f returns false.
func (p *parser) scanNames(s string, f func(start, end int) bool) {
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '"' || c == '\'':
			i = skipQuoted(s, i)
		case c == '$' && i+1 < len(s) && s[i+1] == '{':
			i = skipTemplate(s, i)
		case isNameStart(c) && (i == 0 || !strings.ContainsRune("_.@#$", rune(s[i-1])) && !isNameChar(s[i-1])):
			j := i
			for j < len(s) && isNameChar(s[j]) {
				j++
			}
			if !p.declared(s[i:j]) {
				i = j
				continue
			}
			// accessors: (args), [index], .field
			for j < len(s) {
				if s[j] == '(' || s[j] == '[' {
					j = skipBalanced(s, j)
				} else if s[j] == '.' && j+1 < len(s) && isNameStart(s[j+1]) {
					for j++; j < len(s) && isNameChar(s[j]); j++ {
					}
				} else {
					break
				}
			}
			if !f(i, j) {
				return
			}
			i = j
		default:
			i++
		}
	}
}

func (p *parser) hasNames(s string) bool {
	found := false
	p.scanNames(s, func(int, int) bool { found = true; return false })
	return found
}

// wrapNames puts the declared names (with their accessors) into ${...}.
func (p *parser) wrapNames(s string) string {
	var b strings.Builder
	last := 0
	p.scanNames(s, func(start, end int) bool {
		b.WriteString(s[last:start])
		b.WriteString("${" + s[start:end] + "}")
		last = end
		return true
	})
	b.WriteString(s[last:])
	return b.String()
}

func isNameStart(c byte) bool { return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// skipQuoted returns the offset after the quoted string starting at s[i].
func skipQuoted(s string, i int) int {
	q := s[i]
	for i++; i < len(s) && s[i] != q; i++ {
		if q == '"' && s[i] == '\\' {
			i++
		}
	}
	return i + 1
}

// skipTemplate returns the offset after the ${...} template at s[i].
func skipTemplate(s string, i int) int {
	depth := 0
	for ; i < len(s); i++ {
		switch s[i] {
		case '"', '\'':
			i = skipQuoted(s, i) - 1
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return i
}

// skipBalanced returns the offset after the bracket starting at s[i].
func skipBalanced(s string, i int) int {
	depth := 0
	for ; i < len(s); i++ {
		switch s[i] {
		case '"', '\'':
			i = skipQuoted(s, i) - 1
		case '$':
			if i+1 < len(s) && s[i+1] == '{' {
				i = skipTemplate(s, i) - 1
			}
		case '(', '[':
			depth++
		case ')', ']':
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return i
}

// quoteFlow quotes the plain scalars of YAML flow syntax that contain
// parentheses or ${...} templates: commas of function calls and the braces
// of templates would be read as flow syntax. They are tagged with !pic and
// become plain scalars again after parsing (see plainFlow).
func quoteFlow(s string) string {
	var b strings.Builder
	start := true // at the start of a scalar
	for i := 0; i < len(s); {
		c := s[i]
		switch c {
		case ' ', '\t', '\r', '\n':
			b.WriteByte(c)
			i++
			continue
		case '{', '[', ',', ':':
			b.WriteByte(c)
			i++
			start = true
			continue
		case '}', ']':
			b.WriteByte(c)
			i++
			start = false
			continue
		case '"', '\'':
			j := skipQuoted(s, i)
			if j > len(s) {
				j = len(s)
			}
			b.WriteString(s[i:j])
			i = j
			start = false
			continue
		}
		if !start {
			b.WriteByte(c)
			i++
			continue
		}
		// plain scalar: up to , ] } or ": " outside of parentheses and templates
		j, depth := i, 0
	scan:
		for j < len(s) {
			switch d := s[j]; {
			case d == '$' && j+1 < len(s) && s[j+1] == '{':
				j = skipTemplate(s, j)
				continue
			case d == '(':
				depth++
			case d == ')':
				depth--
			case depth <= 0 && (d == ',' || d == ']' || d == '}'):
				break scan
			case depth <= 0 && d == ':' && (j+1 == len(s) || strings.ContainsRune(" \t\r\n,]}", rune(s[j+1]))):
				break scan
			}
			j++
		}
		v := strings.TrimRight(s[i:j], " \t\r\n")
		if strings.Contains(v, "(") || strings.Contains(v, "${") {
			b.WriteString(`!pic "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(v) + `"`)
			b.WriteString(s[i+len(v) : j])
		} else {
			b.WriteString(s[i:j])
		}
		i = j
		start = false
	}
	return b.String()
}

// plainFlow turns the scalars quoted by quoteFlow into plain scalars.
func plainFlow(n *yaml.Node) {
	if n.Tag == "!pic" {
		n.Tag = "!!str"
		n.Style = 0
	}
	for _, c := range n.Content {
		plainFlow(c)
	}
}
