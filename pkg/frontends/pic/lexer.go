package pic

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/mandelsoft/picture/pkg/spec"
)

type kind int

const (
	tEOF    kind = iota
	tNL          // end of line
	tWord        // word: names, numbers, points, ${...} templates
	tString      // quoted string
	tPunct       // : ; , = ( ) [ ] { }
)

type token struct {
	kind  kind
	text  string // source text (strings: unescaped value)
	start int    // byte offsets in the source
	end   int
}

const punct = ":;,=()[]{}"

// lexer splits a description into tokens. Words are runs of characters
// that are no white space, punctuation or quotes; ${...} templates are
// part of words. # starts a comment at the beginning of a line or after
// white space if it is followed by white space (#ff0000 is a color). A
// backslash at the end of a line continues the line.
type lexer struct {
	src   string
	pos   int
	lines []int // byte offsets of the line starts
}

func newLexer(src string) *lexer {
	l := &lexer{src: src, lines: []int{0}}
	for i, c := range src {
		if c == '\n' {
			l.lines = append(l.lines, i+1)
		}
	}
	return l
}

// position returns the position (1-based line and column in runes) of a
// byte offset.
func (l *lexer) position(off int) spec.Pos {
	lo, hi := 0, len(l.lines)-1
	for lo < hi {
		m := (lo + hi + 1) / 2
		if l.lines[m] <= off {
			lo = m
		} else {
			hi = m - 1
		}
	}
	return spec.Pos{Line: lo + 1, Column: utf8.RuneCountInString(l.src[l.lines[lo]:off]) + 1}
}

func (l *lexer) errorf(off int, format string, args ...any) error {
	return spec.Errorf(l.position(off), format, args...)
}

func (l *lexer) tokens() ([]token, error) {
	var res []token
	for {
		t, err := l.next()
		if err != nil {
			return nil, err
		}
		res = append(res, t)
		if t.kind == tEOF {
			return res, nil
		}
	}
}

func (l *lexer) next() (token, error) {
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		switch {
		case c == ' ' || c == '\t' || c == '\r':
			l.pos++
		case c == '\\' && l.restOfLineBlank(l.pos+1):
			// line continuation
			l.pos = l.skipLine(l.pos + 1)
		case c == '#' && l.commentStart(l.pos):
			l.pos = l.skipToEOL(l.pos)
		default:
			return l.token()
		}
	}
	return token{kind: tEOF, start: l.pos, end: l.pos}, nil
}

func (l *lexer) token() (token, error) {
	start := l.pos
	c := l.src[l.pos]
	switch {
	case c == '\n':
		l.pos++
		return token{kind: tNL, text: "\n", start: start, end: l.pos}, nil
	case strings.IndexByte(punct, c) >= 0:
		l.pos++
		return token{kind: tPunct, text: string(c), start: start, end: l.pos}, nil
	case c == '"' || c == '\'':
		s, err := l.str(c)
		if err != nil {
			return token{}, err
		}
		return token{kind: tString, text: s, start: start, end: l.pos}, nil
	}
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		if c == '$' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '{' {
			if err := l.template(); err != nil {
				return token{}, err
			}
			continue
		}
		if c == ':' && qualifiedColon(l.src, start, l.pos) {
			// a qualified name (outer:inner:name) is one word
			l.pos++
			continue
		}
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '"' || c == '\'' || strings.IndexByte(punct, c) >= 0 {
			break
		}
		l.pos++
	}
	return token{kind: tWord, text: l.src[start:l.pos], start: start, end: l.pos}, nil
}

// template skips a ${...} template (nested braces and quoted strings).
func (l *lexer) template() error {
	start := l.pos
	depth := 0
	for l.pos < len(l.src) {
		switch c := l.src[l.pos]; c {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				l.pos++
				return nil
			}
		case '"', '\'':
			if _, err := l.str(c); err != nil {
				return err
			}
			continue
		case '\n':
			return l.errorf(start, "unterminated ${...}")
		}
		l.pos++
	}
	return l.errorf(start, "unterminated ${...}")
}

// str reads a quoted string: "..." with the escapes \n, \t, \", \\ and
// '...' without escapes.
func (l *lexer) str(q byte) (string, error) {
	start := l.pos
	l.pos++
	var b strings.Builder
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		switch {
		case c == q:
			l.pos++
			return b.String(), nil
		case c == '\n':
			return "", l.errorf(start, "unterminated string")
		case c == '\\' && q == '"' && l.pos+1 < len(l.src):
			l.pos++
			switch e := l.src[l.pos]; e {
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
		l.pos++
	}
	return "", l.errorf(start, "unterminated string")
}

func (l *lexer) commentStart(i int) bool {
	if i > 0 && l.src[i-1] != ' ' && l.src[i-1] != '\t' && l.src[i-1] != '\n' {
		return false
	}
	if i+1 >= len(l.src) {
		return true
	}
	switch l.src[i+1] {
	case ' ', '\t', '\r', '\n', '#', '!':
		return true
	}
	// a comment at the beginning of a line
	j := i - 1
	for j >= 0 && (l.src[j] == ' ' || l.src[j] == '\t') {
		j--
	}
	return j < 0 || l.src[j] == '\n'
}

func (l *lexer) restOfLineBlank(i int) bool {
	for ; i < len(l.src) && l.src[i] != '\n'; i++ {
		if l.src[i] != ' ' && l.src[i] != '\t' && l.src[i] != '\r' {
			return false
		}
	}
	return true
}

func (l *lexer) skipToEOL(i int) int {
	for i < len(l.src) && l.src[i] != '\n' {
		i++
	}
	return i
}

func (l *lexer) skipLine(i int) int {
	i = l.skipToEOL(i)
	if i < len(l.src) {
		i++
	}
	return i
}

func (t token) String() string {
	switch t.kind {
	case tEOF:
		return "end of input"
	case tNL:
		return "end of line"
	case tString:
		return fmt.Sprintf("%q", t.text)
	}
	return fmt.Sprintf("%q", t.text)
}

// qualifiedColon reports whether the colon at pos joins the name parts of
// a qualified name (outer:inner:name): it directly follows the name parts
// of the word starting at start and directly precedes a name.
func qualifiedColon(src string, start, pos int) bool {
	if pos == start || pos+1 >= len(src) {
		return false
	}
	isStart := func(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
	isPart := func(c byte) bool { return isStart(c) || c >= '0' && c <= '9' }
	if !isStart(src[pos+1]) || !isPart(src[pos-1]) || !isStart(src[start]) {
		return false
	}
	for i := start; i < pos; i++ {
		if !isPart(src[i]) && src[i] != ':' {
			return false
		}
	}
	return true
}
