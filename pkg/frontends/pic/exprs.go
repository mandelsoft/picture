package pic

import "strings"

// The declared names (the variables of let, the functions of func, the
// parameters of components and the variables of repetitions) are known to
// the parser: in points they are inserted as ${...} templates.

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
	toks := p.all
	for i := p.allIndex(); i < len(toks); i++ {
		t := toks[i]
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
		if depth == 0 && start && t.kind == tWord && (t.text == "let" || t.text == "func") && i+1 < len(toks) && toks[i+1].kind == tWord {
			res = append(res, toks[i+1].text)
		}
		start = depth == 0 && (t.kind == tNL || p.is(t, ";"))
	}
	return res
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
