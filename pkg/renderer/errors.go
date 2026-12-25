package renderer

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/mandelsoft/picture/pkg/spec"
)

// origin returns the source of the element.
func (n *node) origin() *spec.Origin {
	if n == nil || n.el == nil {
		return nil
	}
	return n.el.Origin
}

// pos returns the source position of a field of the element (or of the
// element itself).
func (n *node) pos(field string) spec.Pos {
	return n.origin().FieldPos(field)
}

func (n *node) repeats() []spec.Frame {
	if o := n.origin(); o != nil {
		return o.Repeats
	}
	return nil
}

var fieldPrefix = regexp.MustCompile(`^(?:element [^:]*: )?(?:line end )?([a-zA-Z]+):`)

// errField guesses the field an error message refers to.
func (n *node) errField(msg string) string {
	if m := fieldPrefix.FindStringSubmatch(msg); m != nil {
		if o := n.origin(); o != nil {
			if _, ok := o.Fields[m[1]]; ok {
				return m[1]
			}
		}
	}
	return n.field
}

// fail turns an error of the element into a positioned error with the
// context of the element: the repeat iterations that generated it and the
// static nesting (groups and component instances). Errors coming from
// other elements keep their position and context.
func (n *node) fail(err error) error {
	if err == nil {
		return nil
	}
	e := spec.AsError(err, spec.Pos{})
	if !e.Pos.IsValid() {
		e.Pos = n.pos(n.errField(e.Msg))
	}
	if !e.HasOuter() {
		e.Frames = append(e.Frames, n.repeats()...)
		e.SetOuter(n.scope.nesting())
	}
	return e
}

// nesting returns the static context of the elements of a scope, from the
// inside out.
func (s *scope) nesting() []spec.Frame {
	var res []spec.Frame
	for o := s.owner; o != nil; o = o.scope.owner {
		res = append(res, o.contentFrames()...)
		res = append(res, o.repeats()...)
	}
	return res
}

// contentFrames describes a node with nested elements as context.
func (n *node) contentFrames() []spec.Frame {
	if n.def != "" {
		return []spec.Frame{
			{Text: fmt.Sprintf("in component %q", n.def), Pos: n.defPos},
			{Text: "instantiated by " + n.String(), Pos: n.pos("")},
		}
	}
	return []spec.Frame{{Text: fmt.Sprintf("in group %q", n.qualified()), Pos: n.pos("")}}
}

// neededBy adds the element whose placement needed a failing element to
// the context of the error.
func (n *node) neededBy(err error, what string) error {
	if n == nil {
		return err
	}
	if what == "" {
		what = n.field
	}
	text := "needed by " + n.String()
	if what != "" {
		text += " for " + what
	}
	e := spec.AsError(err, spec.Pos{})
	e.Frames = append(e.Frames, spec.Frame{Text: text, Pos: n.pos(what)})
	e.Frames = append(e.Frames, n.repeats()...)
	return e
}

// withField sets the field evaluated during f.
func (n *node) withField(field string, f func() error) error {
	if n == nil {
		return f()
	}
	old := n.field
	n.field = field
	defer func() { n.field = old }()
	if err := f(); err != nil {
		// errors of this element are located at the field
		e := spec.AsError(err, spec.Pos{})
		if !e.Pos.IsValid() {
			e.Pos = n.pos(field)
			p := n.String() + ": "
			msg := e.Msg
			for strings.HasPrefix(msg, p) {
				msg = msg[len(p):]
			}
			if !strings.HasPrefix(msg, field+": ") {
				msg = field + ": " + msg
			}
			e.Msg = p + msg
		}
		return e
	}
	return nil
}

// ensureBuilt builds the node if this has not been done yet.
func (n *node) ensureBuilt() error {
	switch {
	case n.built:
		return nil
	case n.building:
		return n.fail(fmt.Errorf("%s: cyclic dependency: the element is needed to lay out its own content", n))
	}
	n.building = true
	err := n.build()
	n.building = false
	if err != nil {
		return n.fail(err)
	}
	n.built = true
	return nil
}
