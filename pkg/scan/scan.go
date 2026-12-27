// Package scan provides the scanner context shared by the parsers of the
// description formats and of the expressions: the source, the offset, line
// and column positions and the white space, which is given by the embedding
// (an expression in a YAML text, in the PIC format or in Go).
package scan

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// Pos is a position in a source: 1-based line and column (in runes).
type Pos struct {
	Line, Column int
}

// IsValid reports whether the position is known.
func (p Pos) IsValid() bool { return p.Line > 0 }

// Format returns the position, prefixed by the file name if given.
func (p Pos) Format(file string) string {
	switch {
	case !p.IsValid():
		return ""
	case p.Column == 0 && file != "":
		return fmt.Sprintf("%s:%d", file, p.Line)
	case p.Column == 0:
		return fmt.Sprintf("line %d", p.Line)
	case file != "":
		return fmt.Sprintf("%s:%d:%d", file, p.Line, p.Column)
	default:
		return fmt.Sprintf("line %d:%d", p.Line, p.Column)
	}
}

// SpaceFunc returns the length of the white space at the offset of a
// scanner, 0 if there is none: the white space ends there.
type SpaceFunc func(s *Scanner) int

// Space is the white space of texts: spaces, tabs and line breaks.
func Space(s *Scanner) int {
	if s.Off < len(s.Src) {
		switch s.Src[s.Off] {
		case ' ', '\t', '\n', '\r':
			return 1
		}
	}
	return 0
}

// Scanner is the context of a parser: the source and the offset. Depth is
// the nesting depth of the brackets maintained by the parser, a SpaceFunc
// may depend on it (line breaks are white space only in brackets). Tokens
// is the token table of the source: the tokens of all languages in it (the
// format and the expressions), so that the tokens have the same bounds for
// every parser; a parser takes only its own tokens and ends at the others.
type Scanner struct {
	Src    string
	Off    int
	Depth  int
	Tokens Tokens
	space  SpaceFunc
	lines  []int // byte offsets of the line starts
}

// New returns a scanner for a source with its white space (nil: Space).
func New(src string, space SpaceFunc) *Scanner {
	if space == nil {
		space = Space
	}
	s := &Scanner{Src: src, space: space, lines: []int{0}}
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			s.lines = append(s.lines, i+1)
		}
	}
	return s
}

// WithSpace returns the scanner with another white space (for a part with
// other rules) and the previous one.
func (s *Scanner) WithSpace(space SpaceFunc) SpaceFunc {
	old := s.space
	if space == nil {
		space = Space
	}
	s.space = space
	return old
}

// Skip skips white space.
func (s *Scanner) Skip() {
	for s.Off < len(s.Src) {
		n := s.space(s)
		if n <= 0 {
			return
		}
		s.Off += n
	}
}

// EOF reports whether the source is consumed.
func (s *Scanner) EOF() bool { return s.Off >= len(s.Src) }

// Peek returns the byte at the offset, 0 at the end.
func (s *Scanner) Peek() byte {
	if s.Off < len(s.Src) {
		return s.Src[s.Off]
	}
	return 0
}

// Rest returns the source from the offset.
func (s *Scanner) Rest() string { return s.Src[s.Off:] }

// Position returns the position of a byte offset.
func (s *Scanner) Position(off int) Pos {
	lo, hi := 0, len(s.lines)-1
	for lo < hi {
		m := (lo + hi + 1) / 2
		if s.lines[m] <= off {
			lo = m
		} else {
			hi = m - 1
		}
	}
	if off > len(s.Src) {
		off = len(s.Src)
	}
	return Pos{Line: lo + 1, Column: utf8.RuneCountInString(s.Src[s.lines[lo]:off]) + 1}
}

// Error is an error at an offset of a source.
type Error struct {
	Off int
	Msg string
}

func (e *Error) Error() string { return fmt.Sprintf("%s at position %d", e.Msg, e.Off+1) }

// Errorf returns an error at an offset.
func (s *Scanner) Errorf(off int, format string, args ...any) error {
	return &Error{Off: off, Msg: fmt.Sprintf(format, args...)}
}

// Tokens is a token table: the operators and punctuation of languages.
// The longest token at an offset is taken (<= before <).
type Tokens []string

// NewTokens returns a token table of tokens and tables (without
// duplicates).
func NewTokens(tokens ...any) Tokens {
	var t Tokens
	seen := map[string]bool{}
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			t = append(t, s)
		}
	}
	for _, e := range tokens {
		switch e := e.(type) {
		case string:
			add(e)
		case Tokens:
			for _, s := range e {
				add(s)
			}
		default:
			panic(fmt.Sprintf("token or token table expected, found %T", e))
		}
	}
	sort.SliceStable(t, func(i, j int) bool { return len(t[i]) > len(t[j]) })
	return t
}

// Contains reports whether the table contains all tokens of another.
func (t Tokens) Contains(o Tokens) bool {
	set := map[string]bool{}
	for _, s := range t {
		set[s] = true
	}
	for _, s := range o {
		if !set[s] {
			return false
		}
	}
	return true
}

// Token returns the longest token of the token table at the offset, "" if
// there is none. It does not consume it.
func (s *Scanner) Token() string {
	for _, t := range s.Tokens {
		if strings.HasPrefix(s.Src[s.Off:], t) {
			return t
		}
	}
	return ""
}
