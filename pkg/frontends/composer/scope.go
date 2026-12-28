package composer

import (
	"fmt"

	"go.yaml.in/yaml/v3"
)

var _ Element = (*Scope)(nil)

// Scope is a scope: a namespace written like a document. Its styles,
// types, classes and components have the qualified names name:def outside
// of it (nested scopes outer:inner:def), inside their local names; its
// elements (added with the methods of Container) are drawn like a group.
type Scope struct {
	common[*Scope]
	*Container
	components *componentSet
}

// componentSet are the components of a scope.
type componentSet struct{ f fields }

func (c *componentSet) node() (*yaml.Node, error) {
	m := mapping()
	for _, f := range c.f {
		n, err := f.value.(*Component).node()
		if err != nil {
			return nil, fmt.Errorf("component %q: %w", f.key, err)
		}
		m.Content = append(m.Content, key(f.key), n)
	}
	return m, nil
}

// NewScope returns a scope with the given name (the qualifier of its
// definitions).
func NewScope(name string) *Scope {
	s := &Scope{Container: &Container{}}
	s.n, s.self = newNode("scope", name), s
	s.n.content, s.n.withElements = s.Container, true
	return s
}

// Scope adds a scope.
func (c *Container) Scope(name string) *Scope { return addElem(c, NewScope(name)) }

// Gap sets the distance of the elements placed by flow (like the gap of
// the document).
func (s *Scope) Gap(v any) *Scope { return s.set(FieldGap, v) }

// Flow sets the flow direction of the elements without position.
func (s *Scope) Flow(dir any) *Scope { return s.set(FieldFlow, dir) }

// Component defines a component of the scope (outside: name:component).
func (s *Scope) Component(name string) *Component {
	c := &Component{Container: &Container{}}
	if s.components == nil {
		s.components = &componentSet{}
		s.set(FieldComponents, s.components)
	}
	s.components.f.set(name, c)
	return c
}

func init() {
	RegisterElementType("scope", func(name ...string) *Scope { return NewScope(optName(name)) })
}
