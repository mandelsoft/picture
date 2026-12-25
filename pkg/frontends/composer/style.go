package composer

import "fmt"

// StyleDef is a named style: a *Style or a *TypedStyle. Styles are added to
// the document, a component or an element (a group, an align element, a
// table, an instance) with AddStyles; the styles of an element are used by
// the element and its content (see Style scopes in the main README).
type StyleDef interface {
	// Name returns the name of the style.
	Name() string
	styleSpec() Element
}

var (
	_ StyleDef = (*Style)(nil)
	_ StyleDef = (*TypedStyle[*Rect])(nil)
)

////////////////////////////////////////////////////////////////////////////////

// Style is a named style. Its fields are set with the setters of all
// element types (like Generic); Style(names...) sets the styles it is
// based on. Elements using the style are created with In, Element and
// Create, styles based on it with Sub.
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

// Element returns a new element using the style, as *Generic without type
// (the type is given by the style when the description is processed), so
// the setters of all types are available. Create returns an element of the
// Go type of the type of the style. It is added to a container with Append.
func (s *Style) Element(name ...string) *Generic { return NewElement(name...).Style(s.name) }

// In adds an element using the style to a container (the document, a
// group, a table row, ...).
func (s *Style) In(c Elements, name ...string) *Generic {
	e := s.Element(name...)
	c.elements().Append(e)
	return e
}

// Create returns a new element using the style, of the Go type of the
// type of the style (registry ElementTypes): a *TextBox for a style with
// Type("text"), a *Generic for styles without (registered) type.
func (s *Style) Create(name ...string) Element {
	typ, _ := s.n.fields.get(FieldType).(string)
	t, ok := ElementTypes.Get(typ)
	if !ok {
		return s.Element(name...)
	}
	e := t.New(name...)
	e.base().fields.set(FieldStyle, s.name)
	return e
}

// NewStyled returns a new element using a style, of the Go type of the type
// of the style in the registry ElementTypes (*TextBox for a style with
// Type("text")); a *Generic for styles without registered type. An element
// using a style known only by name (for example a style of a component) is
// created with NewElement().Style(name).
func NewStyled(s *Style, name ...string) Element { return s.Create(name...) }

////////////////////////////////////////////////////////////////////////////////

// Styleable are the element types usable for typed styles.
type Styleable[T any] interface {
	Element
	Style(names ...string) T
}

// TypedStyle is a named style for an element type: its fields are set on
// Spec with the setters of the type, and the elements using it have the
// type T.
type TypedStyle[T Styleable[T]] struct {
	name string
	spec T
	ctor func(name ...string) T
}

// NewStyleOf returns a new style for the elements of the Go type T, to be
// added with AddStyles. The element type is the default type of T in the
// registry ElementTypes (rect for *Rect), or given by typ (box). It panics
// if no such type is registered (a programming error).
func NewStyleOf[T Styleable[T]](name string, typ ...string) *TypedStyle[T] {
	ctor, err := Constructor[T](optName(typ))
	if err != nil {
		panic(fmt.Errorf("compose: style %q: %w", name, err))
	}
	return &TypedStyle[T]{name: name, spec: ctor(), ctor: ctor}
}

// StyleOf defines a named style of the document for the elements of the Go
// type T (see NewStyleOf):
//
//	label := StyleOf[*TextBox](d, "label")
//	label.Spec().With("w").Text(Text(nil).Bold())
//	label.In(row).Text("shape")
func StyleOf[T Styleable[T]](d *Document, name string, typ ...string) *TypedStyle[T] {
	s := NewStyleOf[T](name, typ...)
	d.AddStyles(s)
	return s
}

// Name returns the name of the style.
func (s *TypedStyle[T]) Name() string { return s.name }

func (s *TypedStyle[T]) styleSpec() Element { return s.spec }

// Spec returns the specification of the style, to set its fields.
func (s *TypedStyle[T]) Spec() T { return s.spec }

// Sub returns a new style of the same type based on this one, to be added
// with AddStyles.
func (s *TypedStyle[T]) Sub(name string) *TypedStyle[T] {
	return &TypedStyle[T]{name: name, spec: s.ctor().Style(s.name), ctor: s.ctor}
}

// Element returns a new element of the type of the style, using the
// style. It is added to a container with Append.
func (s *TypedStyle[T]) Element(name ...string) T { return s.ctor(name...).Style(s.name) }

// In adds an element of the type of the style, using the style, to a
// container.
func (s *TypedStyle[T]) In(c Elements, name ...string) T {
	e := s.Element(name...)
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

// Elements is implemented by all containers of elements: Document,
// Group, Align, Component, Row and the containers of repetitions.
type Elements interface {
	elements() *Container
}

func (c *Container) elements() *Container { return c }
