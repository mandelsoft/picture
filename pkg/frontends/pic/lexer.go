package pic

import (
	"fmt"
	"strings"

	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/scan"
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

// picPunct is the punctuation of the format.
var picPunct = scan.NewTokens(":", ";", ",", "=", "(", ")", "[", "]", "{", "}")

// picTokens is the token table of the scanner: the tokens of the
// expressions, extended by the punctuation and the arrows of the format, so
// that an expression ends at them (b -> is b and the arrow).
var picTokens = scan.NewTokens(picPunct, "->", "<-", "<->", expr.Tokens)

// picSpace is the white space of the format: spaces and tabs, a backslash
// at the end of a line (the line is continued) and comments; line breaks
// only in brackets (in an expression).
func picSpace(s *scan.Scanner) int {
	src, i := s.Src, s.Off
	switch c := src[i]; {
	case c == ' ' || c == '\t' || c == '\r':
		return 1
	case c == '\\' && restOfLineBlank(src, i+1):
		// line continuation
		return skipLine(src, i+1) - i
	case c == '#' && commentStart(src, i):
		return skipToEOL(src, i) - i
	case c == '\n' && s.Depth > 0:
		return 1
	}
	return 0
}

// lexer splits a description into tokens on a scanner with the white space
// and the token table of the format. Words are runs of characters that are
// no white space, punctuation or quotes; ${...} templates are part of
// words. # starts a comment at the beginning of a line or after white
// space if it is followed by white space (#ff0000 is a color). A backslash
// at the end of a line continues the line.
type lexer struct {
	*scan.Scanner
	src string
}

func newLexer(src string) *lexer {
	s := scan.New(src, picSpace)
	s.Tokens = picTokens
	return &lexer{Scanner: s, src: src}
}

// position returns the position (1-based line and column in runes) of a
// byte offset.
func (l *lexer) position(off int) spec.Pos { return l.Position(off) }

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
	l.Skip()
	if l.EOF() {
		return token{kind: tEOF, start: l.Off, end: l.Off}, nil
	}
	return l.token()
}

func (l *lexer) token() (token, error) {
	start := l.Off
	c := l.Src[l.Off]
	switch {
	case c == '\n':
		l.Off++
		return token{kind: tNL, text: "\n", start: start, end: l.Off}, nil
	case strings.IndexByte(punct, c) >= 0:
		// the punctuation of the format (== is two =, the token table of the
		// scanner is for the expressions)
		l.Off++
		return token{kind: tPunct, text: string(c), start: start, end: l.Off}, nil
	case c == '"' || c == '\'':
		s, err := l.str(c)
		if err != nil {
			return token{}, err
		}
		return token{kind: tString, text: s, start: start, end: l.Off}, nil
	}
	for l.Off < len(l.Src) {
		c := l.Src[l.Off]
		if c == '$' && l.Off+1 < len(l.Src) && l.Src[l.Off+1] == '{' {
			if err := l.template(); err != nil {
				return token{}, err
			}
			continue
		}
		if c == ':' && qualifiedColon(l.Src, start, l.Off) {
			// a qualified name (outer:inner:name) is one word
			l.Off++
			continue
		}
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '"' || c == '\'' || strings.IndexByte(punct, c) >= 0 {
			break
		}
		l.Off++
	}
	return token{kind: tWord, text: l.Src[start:l.Off], start: start, end: l.Off}, nil
}

// template skips a ${...} template (nested braces and quoted strings).
func (l *lexer) template() error {
	start := l.Off
	depth := 0
	for l.Off < len(l.Src) {
		switch c := l.Src[l.Off]; c {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				l.Off++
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
		l.Off++
	}
	return l.errorf(start, "unterminated ${...}")
}

// str reads a quoted string: "..." with the escapes \n, \t, \", \\ and
// '...' without escapes.
func (l *lexer) str(q byte) (string, error) {
	start := l.Off
	l.Off++
	var b strings.Builder
	for l.Off < len(l.Src) {
		c := l.Src[l.Off]
		switch {
		case c == q:
			l.Off++
			return b.String(), nil
		case c == '\n':
			return "", l.errorf(start, "unterminated string")
		case c == '\\' && q == '"' && restOfLineBlank(l.Src, l.Off+1):
			// the string is continued on the next line (without the line
			// break and the indentation)
			l.Off = skipLine(l.Src, l.Off+1)
			for l.Off < len(l.Src) && (l.Src[l.Off] == ' ' || l.Src[l.Off] == '\t') {
				l.Off++
			}
			continue
		case c == '\\' && q == '"' && l.Off+1 < len(l.Src):
			l.Off++
			switch e := l.Src[l.Off]; e {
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
		l.Off++
	}
	return "", l.errorf(start, "unterminated string")
}

func commentStart(src string, i int) bool {
	if i > 0 && src[i-1] != ' ' && src[i-1] != '\t' && src[i-1] != '\n' {
		return false
	}
	if i+1 >= len(src) {
		return true
	}
	switch src[i+1] {
	case ' ', '\t', '\r', '\n', '#', '!':
		return true
	}
	// a comment at the beginning of a line
	j := i - 1
	for j >= 0 && (src[j] == ' ' || src[j] == '\t') {
		j--
	}
	return j < 0 || src[j] == '\n'
}

func restOfLineBlank(src string, i int) bool {
	for ; i < len(src) && src[i] != '\n'; i++ {
		if src[i] != ' ' && src[i] != '\t' && src[i] != '\r' {
			return false
		}
	}
	return true
}

func skipToEOL(src string, i int) int {
	for i < len(src) && src[i] != '\n' {
		i++
	}
	return i
}

func skipLine(src string, i int) int {
	i = skipToEOL(src, i)
	if i < len(src) {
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
