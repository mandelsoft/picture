package composer

import (
	"fmt"
	"reflect"
)

// ElementType is a registered element type: the name of the type in the
// description, the Go type of its elements and their constructor.
type ElementType struct {
	// Name is the name of the type in the description (rect, text, ...).
	Name string
	// GoType is the Go type of the elements (*Rect, *TextBox, ...).
	GoType reflect.Type
	// New creates an element of the type.
	New func(name ...string) Element

	ctor any // func(name ...string) T
}

// ElementTypes is the registry of the element types: the element files of
// this package register their types in their init functions; other
// packages can register further types (for example for components with a
// Go type of their own).
var ElementTypes Registry[string, *ElementType]

// RegisterElementType registers an element type with the constructor of
// its elements. Several names may use the same Go type (rect, box); the
// first registered one is the default type of the Go type (see StyleOf).
func RegisterElementType[T Element](name string, ctor func(name ...string) T) {
	ElementTypes.Register(name, &ElementType{
		Name:   name,
		GoType: reflect.TypeFor[T](),
		New:    func(n ...string) Element { return ctor(n...) },
		ctor:   ctor,
	})
}

// LookupElementType returns the registered element type with the given
// name.
func LookupElementType(name string) (*ElementType, bool) {
	return ElementTypes.Get(name)
}

// Constructor returns the constructor of the element type with the given
// name for the Go type T, or with an empty name the constructor of the
// default type of T.
func Constructor[T Element](name string) (func(name ...string) T, error) {
	var t *ElementType
	var ok bool
	if name == "" {
		_, t, ok = ElementTypes.Find(func(_ string, t *ElementType) bool { return t.GoType == reflect.TypeFor[T]() })
		if !ok {
			return nil, fmt.Errorf("no element type registered for %s", reflect.TypeFor[T]())
		}
	} else if t, ok = ElementTypes.Get(name); !ok {
		return nil, fmt.Errorf("unknown element type %q", name)
	}
	ctor, ok := t.ctor.(func(name ...string) T)
	if !ok {
		return nil, fmt.Errorf("element type %q has Go type %s, not %s", t.Name, t.GoType, reflect.TypeFor[T]())
	}
	return ctor, nil
}

// Create returns an element of a type given by name: for registered types
// an element of their Go type (*TextBox for text), otherwise (components,
// types given by expressions) a *Generic.
func Create(typ string, name ...string) Element {
	if t, ok := ElementTypes.Get(typ); ok {
		return t.New(name...)
	}
	return NewTyped(typ, name...)
}

// Create adds an element of a type given by name (see the function
// Create).
func (c *Container) Create(typ string, name ...string) Element {
	e := Create(typ, name...)
	c.items = append(c.items, e)
	return e
}
