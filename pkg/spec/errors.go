package spec

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Pos is a position in the YAML source.
type Pos struct {
	Line, Column int
}

// PosOf returns the position of a node.
func PosOf(n *yaml.Node) Pos {
	if n == nil {
		return Pos{}
	}
	return Pos{Line: n.Line, Column: n.Column}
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

// Frame is an entry of the context of an error, like a call stack entry:
// a repeat iteration, a component instance or an element whose placement
// needed the failing element.
type Frame struct {
	Text string
	Pos  Pos
}

// Error is an error with position and context. The frames are ordered
// from the inner to the outer context.
type Error struct {
	Pos    Pos
	Msg    string
	Frames []Frame
	// Outer is the static nesting of the element the error occurred in
	// (groups, component instances), printed after the frames.
	Outer []Frame
	// File is used to format positions; it is set by the caller knowing the
	// file name.
	File     string
	cause    error
	outerSet bool
}

// SetOuter sets the static nesting once; it reports whether it was set.
func (e *Error) SetOuter(frames []Frame) bool {
	if e.outerSet {
		return false
	}
	e.outerSet = true
	e.Outer = frames
	return true
}

// HasOuter reports whether the static nesting is set.
func (e *Error) HasOuter() bool { return e.outerSet }

func (e *Error) Error() string {
	var b strings.Builder
	if p := e.Pos.Format(e.File); p != "" {
		b.WriteString(p)
		b.WriteString(": ")
	}
	b.WriteString(e.Msg)
	for _, f := range append(append([]Frame(nil), e.Frames...), e.Outer...) {
		b.WriteString("\n    ")
		b.WriteString(f.Text)
		if p := f.Pos.Format(e.File); p != "" {
			b.WriteString(" (")
			b.WriteString(p)
			b.WriteString(")")
		}
	}
	return b.String()
}

func (e *Error) Unwrap() error { return e.cause }

// Errorf creates an error at a position.
func Errorf(pos Pos, format string, args ...any) *Error {
	err := fmt.Errorf(format, args...)
	return &Error{Pos: pos, Msg: err.Error(), cause: errors.Unwrap(err)}
}

// AsError returns err as *Error, positioned at pos if it has no position
// yet. Errors with position keep it.
func AsError(err error, pos Pos) *Error {
	if err == nil {
		return nil
	}
	var e *Error
	if errors.As(err, &e) {
		if !e.Pos.IsValid() {
			e.Pos = pos
		}
		return e
	}
	return &Error{Pos: pos, Msg: err.Error(), cause: err}
}

// WithFrame adds an outer context entry to an error.
func WithFrame(err error, text string, pos Pos) error {
	if err == nil {
		return nil
	}
	e := AsError(err, Pos{})
	if n := len(e.Frames); n > 0 && e.Frames[n-1].Text == text && e.Frames[n-1].Pos == pos {
		return e
	}
	e.Frames = append(e.Frames, Frame{Text: text, Pos: pos})
	return e
}

// SetFile sets the file name used for the positions of an error.
func SetFile(err error, file string) {
	var e *Error
	if errors.As(err, &e) {
		e.File = file
	}
}

// Origin is the source of an element: its position, the positions of its
// fields and the repeat iterations that generated it (inner first).
type Origin struct {
	Pos     Pos
	Fields  map[string]Pos
	Repeats []Frame
	// Node is the specification of the element (after template processing).
	Node *yaml.Node
}

// FieldPos returns the position of a field (or of the element).
func (o *Origin) FieldPos(field string) Pos {
	if o == nil {
		return Pos{}
	}
	if p, ok := o.Fields[field]; ok {
		return p
	}
	return o.Pos
}

// repeatMarker marks repeat context lines in the foot comment of
// processed nodes (comments are not used after processing).
const repeatMarker = "\x00repeat "

func markRepeat(n *yaml.Node, text string, pos Pos) {
	line := fmt.Sprintf("%s%d:%d %s", repeatMarker, pos.Line, pos.Column, text)
	if n.FootComment != "" && !strings.HasPrefix(n.FootComment, repeatMarker) {
		n.FootComment = ""
	}
	if n.FootComment == "" {
		n.FootComment = line
	} else {
		n.FootComment += "\n" + line
	}
}

func repeatsOf(n *yaml.Node) []Frame {
	var res []Frame
	for _, l := range strings.Split(n.FootComment, "\n") {
		if !strings.HasPrefix(l, repeatMarker) {
			continue
		}
		var p Pos
		rest := strings.TrimPrefix(l, repeatMarker)
		sp := strings.IndexByte(rest, ' ')
		if sp < 0 {
			continue
		}
		fmt.Sscanf(rest[:sp], "%d:%d", &p.Line, &p.Column)
		res = append(res, Frame{Text: rest[sp+1:], Pos: p})
	}
	return res
}

// annotate sets the origins of decoded elements from their nodes,
// recursively for nested elements.
func annotate(seq *yaml.Node, elems []*Element) {
	if seq == nil || seq.Kind != yaml.SequenceNode || len(seq.Content) != len(elems) {
		return
	}
	for i, n := range seq.Content {
		e := elems[i]
		if e == nil || n.Kind != yaml.MappingNode {
			continue
		}
		o := &Origin{Pos: PosOf(n), Fields: map[string]Pos{}, Repeats: repeatsOf(n), Node: n}
		for j := 0; j+1 < len(n.Content); j += 2 {
			o.Fields[n.Content[j].Value] = PosOf(n.Content[j+1])
		}
		e.Origin = o
		annotate(mapGet(n, "elements"), e.Elements)
		if rows := mapGet(n, "rows"); rows != nil && rows.Kind == yaml.SequenceNode && len(rows.Content) == len(e.Rows) {
			for k, r := range rows.Content {
				annotate(r, e.Rows[k])
			}
		}
	}
}

var yamlLine = regexp.MustCompile(`^yaml: line (\d+): (.*)$`)

// yamlError turns a syntax error of the YAML parser into a positioned
// error.
func yamlError(err error) error {
	if m := yamlLine.FindStringSubmatch(err.Error()); m != nil {
		line, _ := strconv.Atoi(m[1])
		// these messages of the parser use 0-based context lines
		if strings.HasPrefix(m[2], "did not find expected") || strings.HasPrefix(m[2], "found a tab character") {
			line++
		}
		return &Error{Pos: Pos{Line: line}, Msg: "yaml: " + m[2], cause: err}
	}
	return err
}
