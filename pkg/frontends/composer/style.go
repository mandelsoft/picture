package composer

import "fmt"

// StyleDef is a named style (a *Style): the look of elements, no type.
// Styles are added to the document, a component or an element (a group, an
// align element, a table, an instance) with AddStyles; the styles of an
// element are used by the element and its content (see Style scopes in the
// main README).
type StyleDef interface {
	// Name returns the name of the style.
	Name() string
	styleSpec() Element
}

// TypeSpec is a named element type (a *TypeDef): an existing type with
// settings. Types are added like styles with AddTypes.
type TypeSpec interface {
	// Name returns the name of the type.
	Name() string
	typeSpec() Element
}

var (
	_ StyleDef = (*Style)(nil)
	_ TypeSpec = (*TypeDef[*Rect])(nil)
)

////////////////////////////////////////////////////////////////////////////////

// Style is a named style. Its fields are set with the setters of all
// element types (like Generic, but a style sets no type: types are defined
// with TypeOf); Style(names...) sets the styles it is based on. Elements
// using the style are created with In and Element, styles based on it with
// Sub.
type Style struct {
	generic[*Style]
	name string
}

// NewStyle returns a new style, to be added to the document, a component
// or an element with AddStyles (Document.Style creates and adds a style).
func NewStyle(name string) *Style {
	s := &Style{name: name}
	s.n, s.self = newNode("", ""), s
	return s
}

// Name returns the name of the style.
func (s *Style) Name() string { return s.name }

func (s *Style) styleSpec() Element { return s }

// Sub returns a new style based on this one (style: <name of s>), to be
// added with AddStyles. A sub style with the same name, added to an inner
// scope, extends the outer style there.
func (s *Style) Sub(name string) *Style { return NewStyle(name).Style(s.name) }

// Element returns a new element using the style, as *Generic without type,
// so the setters of all types are available. It is added to a container
// with Append.
func (s *Style) Element(name ...string) *Generic { return NewElement(name...).Style(s.name) }

// In adds an element using the style to a container (the document, a
// group, a table row, ...).
func (s *Style) In(c Elements, name ...string) *Generic {
	e := s.Element(name...)
	c.elements().Append(e)
	return e
}

////////////////////////////////////////////////////////////////////////////////

// Styleable are the element types usable for types.
type Styleable[T any] interface {
	Element
	Style(names ...string) T
}

// TypeDef is a named element type (types): an element type with settings,
// set on Spec with the setters of the Go type T; the elements of the type
// have the Go type T.
type TypeDef[T Styleable[T]] struct {
	name string
	spec T
	ctor func(name ...string) T
}

// NewTypeOf returns a new type for the elements of the Go type T, to be
// added with AddTypes. It is based on the default type of T in the registry
// ElementTypes (rect for *Rect), or on typ (box, a component or another
// type). It panics if T is not registered (a programming error).
func NewTypeOf[T Styleable[T]](name string, typ ...string) *TypeDef[T] {
	ctor, err := Constructor[T]("")
	if g, ok := any(NewElement).(func(name ...string) T); ok && err != nil {
		// *Generic: a type based on a component or a type given by name
		ctor, err = g, nil
	}
	if err != nil {
		panic(fmt.Errorf("compose: type %q: %w", name, err))
	}
	spec := ctor()
	if t := optName(typ); t != "" {
		spec.base().fields.set(FieldType, t)
	}
	return &TypeDef[T]{name: name, spec: spec, ctor: ctor}
}

// TypeOf defines a named type of the document for the elements of the Go
// type T (see NewTypeOf):
//
//	label := TypeOf[*TextBox](d, "label")
//	label.Spec().With("w").Text(Text(nil).Bold())
//	label.In(row).Text("shape")
func TypeOf[T Styleable[T]](d *Document, name string, typ ...string) *TypeDef[T] {
	t := NewTypeOf[T](name, typ...)
	d.AddTypes(t)
	return t
}

// Name returns the name of the type.
func (t *TypeDef[T]) Name() string { return t.name }

func (t *TypeDef[T]) typeSpec() Element { return t.spec }

// Spec returns the specification of the type, to set its fields.
func (t *TypeDef[T]) Spec() T { return t.spec }

// Sub returns a new type based on this one (type: <name of t>), to be
// added with AddTypes.
func (t *TypeDef[T]) Sub(name string) *TypeDef[T] {
	spec := t.ctor()
	spec.base().fields.set(FieldType, t.name)
	return &TypeDef[T]{name: name, spec: spec, ctor: t.ctor}
}

// Element returns a new element of the type. It is added to a container
// with Append.
func (t *TypeDef[T]) Element(name ...string) T {
	e := t.ctor(name...)
	e.base().fields.set(FieldType, t.name)
	return e
}

// In adds an element of the type to a container.
func (t *TypeDef[T]) In(c Elements, name ...string) T {
	e := t.Element(name...)
	c.elements().Append(e)
	return e
}

////////////////////////////////////////////////////////////////////////////////

// addStyles adds styles to a set of styles.
func addStyles(f *fields, styles []StyleDef) {
	for _, s := range styles {
		f.set(s.Name(), s.styleSpec())
	}
}

// addTypes adds types to a set of types.
func addTypes(f *fields, types []TypeSpec) {
	for _, t := range types {
		f.set(t.Name(), t.typeSpec())
	}
}

// Elements is implemented by all containers of elements: Document,
// Group, Align, Component, Row and the containers of repetitions.
type Elements interface {
	elements() *Container
}

func (c *Container) elements() *Container { return c }
