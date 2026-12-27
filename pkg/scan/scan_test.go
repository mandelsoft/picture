package scan_test

import (
	"testing"

	"github.com/mandelsoft/picture/pkg/scan"
)

func TestTokens(t *testing.T) {
	s := scan.New("<= <- ; x", nil)
	ops := scan.NewTokens("<", "<=")
	s.Tokens = scan.NewTokens(ops, "<-", ";", "<")
	if tok := s.Token(); tok != "<=" {
		t.Errorf("longest token: got %q", tok)
	}
	s.Off = 3
	if tok := s.Token(); tok != "<-" {
		t.Errorf("longest token of all languages: got %q", tok)
	}
	s.Off = 8
	if tok := s.Token(); tok != "" {
		t.Errorf("no token: got %q", tok)
	}
	if !s.Tokens.Contains(ops) || ops.Contains(s.Tokens) {
		t.Errorf("contains")
	}
	if len(s.Tokens) != 4 {
		t.Errorf("duplicates: %v", s.Tokens)
	}
}

func TestSpaceAndPositions(t *testing.T) {
	line := func(s *scan.Scanner) int {
		switch s.Peek() {
		case ' ':
			return 1
		case '\n':
			if s.Depth > 0 {
				return 1
			}
		}
		return 0
	}
	s := scan.New("a \n b", line)
	s.Off = 1
	s.Skip()
	if s.Off != 2 {
		t.Errorf("line break ends the white space: offset %d", s.Off)
	}
	s.Depth = 1
	s.Skip()
	if s.Off != 4 {
		t.Errorf("line break in brackets is white space: offset %d", s.Off)
	}
	if p := s.Position(s.Off); p != (scan.Pos{Line: 2, Column: 2}) {
		t.Errorf("position: %v", p)
	}
	s.WithSpace(nil)
	s.Off = 1
	s.Depth = 0
	s.Skip()
	if s.Off != 4 {
		t.Errorf("default white space: offset %d", s.Off)
	}
}
