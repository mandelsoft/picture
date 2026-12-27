package spec

import (
	"fmt"
	"reflect"
	"strings"
)

// Merge copies all non-zero fields of src into dst. Nested structures
// referenced by pointers are merged recursively. dst never shares
// structures with src, so src is never modified by later merges.
func Merge[T any](dst, src *T) {
	if src == nil {
		return
	}
	mergeValue(reflect.ValueOf(dst).Elem(), reflect.ValueOf(src).Elem())
}

var (
	lengthType = reflect.TypeOf(Length{})
	angleType  = reflect.TypeOf(Angle{})
	textType   = reflect.TypeOf(Text{})
	strokeType = reflect.TypeOf(Stroke{})
)

func mergeValue(d, s reflect.Value) {
	for i := 0; i < s.NumField(); i++ {
		sf := s.Field(i)
		if sf.IsZero() {
			continue
		}
		df := d.Field(i)
		if (s.Type() == textType && s.Type().Field(i).Name == "Size" || s.Type() == strokeType && s.Type().Field(i).Name == "Width") && !df.IsNil() {
			// a relative font size and stroke width refer to the inherited one
			if l := sf.Interface().(*Length); l.Relative {
				base := *df.Interface().(*Length)
				switch {
				case !base.Relative:
					base = Absolute(l.Apply(base.Value))
				case base.x == nil && l.x == nil:
					base.Value *= l.Value
				default:
					base = *l
				}
				df.Set(reflect.ValueOf(&base))
				continue
			}
		}
		// lengths are values: a given length replaces the earlier one (also 0)
		if sf.Kind() == reflect.Pointer && sf.Elem().Kind() == reflect.Struct && sf.Elem().Type() != lengthType && sf.Elem().Type() != angleType {
			if df.IsNil() {
				df.Set(reflect.New(sf.Elem().Type()))
			}
			if p, ok := df.Interface().(painter); ok {
				p.replacePaint(sf.Interface().(painter))
			}
			mergeValue(df.Elem(), sf.Elem())
			continue
		}
		df.Set(sf)
	}
}

// painter is implemented by fills and strokes: a paint (color, pattern,
// bitmap or gradient) given by a later style replaces the earlier one
// instead of being merged with it.
type painter interface {
	replacePaint(src painter)
}

func (f *Fill) replacePaint(src painter) {
	if s := src.(*Fill); s.Color != "" || s.Pattern != "" || s.Bitmap != nil || s.Gradient != nil || s.None != nil {
		f.Color, f.Pattern, f.Bitmap, f.Gradient, f.None = "", "", nil, nil, nil
	}
}

func (st *Stroke) replacePaint(src painter) {
	if s := src.(*Stroke); s.Color != "" || s.Pattern != "" || s.Bitmap != nil || s.Gradient != nil {
		st.Color, st.Pattern, st.Bitmap, st.Gradient = "", "", nil, nil
	}
}

// IsTextType reports whether the type name denotes a text element.
func IsTextType(t string) bool {
	return strings.EqualFold(t, "text")
}

// Styles is a scope of named styles. Styles are searched from the inner
// scope (a group, a component or an instance) to the outer ones (the
// document).
type Styles struct {
	parent *Styles
	styles map[string]*Element
}

// RootStyles returns the style scope of the document.
func (d *Document) RootStyles() *Styles {
	return &Styles{styles: d.Styles}
}

// With returns a nested scope with the given styles (or s itself if there
// are none).
func (s *Styles) With(styles map[string]*Element) *Styles {
	if len(styles) == 0 {
		return s
	}
	return &Styles{parent: s, styles: styles}
}

// find searches a style from this scope outwards. A style named like the
// style skip (the style referring to it) is searched further outside, so a
// style can extend a style of the same name of an enclosing scope.
func (s *Styles) find(name string, skip *Element) (*Element, *Styles) {
	for sc := s; sc != nil; sc = sc.parent {
		if st, ok := sc.styles[name]; ok && st != nil && st != skip {
			return st, sc
		}
	}
	return nil, nil
}

// Expand returns the effective element after applying defaults and styles:
// defaults, the style named like the element type, the styles listed by the
// element (in order) and finally the element's own settings. Styles are
// searched in the styles of the element itself and then in the scope s.
// It returns the style scope of the element.
func (d *Document) Expand(e *Element, s *Styles) (*Element, *Styles, error) {
	if s == nil {
		s = d.RootStyles()
	}
	s = s.With(e.Styles)
	typ, err := elementType(e, s)
	if err != nil {
		return nil, nil, err
	}
	res := &Element{}
	if d.Defaults != nil {
		if IsTextType(typ) {
			Merge(res, &Element{Text: d.Defaults.Text, Caption: d.Defaults.Caption})
		} else {
			Merge(res, d.Defaults)
		}
	}
	// types defined by styles: a style setting another type, used as type
	chain, base, err := styleTypes(typ, s)
	if err != nil {
		return nil, nil, err
	}
	for _, t := range append([]string{base}, chain...) {
		if name, st, sc := s.findType(t); st != nil {
			if err := applyStyle(res, name, st, sc, nil); err != nil {
				return nil, nil, err
			}
		}
	}
	if err := applyRefs(res, e.Style, s); err != nil {
		return nil, nil, err
	}
	Merge(res, e)
	if len(chain) > 0 && strings.EqualFold(res.Type, typ) {
		res.Type = base
	}
	res.Style = nil
	res.Styles = nil
	if res.Text, err = textStyle(res.Text, s, "text", nil); err != nil {
		return nil, nil, err
	}
	if res.Caption, err = textStyle(res.Caption, s, "caption", nil); err != nil {
		return nil, nil, err
	}
	if len(res.Labels) > 0 {
		labels := make([]*Text, len(res.Labels))
		for i, lb := range res.Labels {
			if lb == nil {
				return nil, nil, fmt.Errorf("labels: entry %d is empty", i+1)
			}
			// the font settings of the defaults, not their placement
			base := &Text{}
			if d.Defaults != nil && d.Defaults.Text != nil {
				Merge(base, d.Defaults.Text)
				base.Value, base.Position, base.Anchor, base.Side, base.Style = "", "", "", "", ""
				base.Offset, base.Rotate, base.Along = nil, nil, nil
			}
			Merge(base, lb)
			if labels[i], err = textStyle(base, s, fmt.Sprintf("labels[%d]", i+1), nil); err != nil {
				return nil, nil, err
			}
		}
		res.Labels = labels
	}
	return res, s, nil
}

// textStyle applies the named style of text settings: the text settings of
// the style are the base, the given settings override them.
func textStyle(t *Text, s *Styles, what string, stack []string) (*Text, error) {
	if t == nil || t.Style == "" {
		return t, nil
	}
	name := t.Style
	for _, n := range stack {
		if n == name {
			return nil, fmt.Errorf("%s: style cycle: %s", what, strings.Join(append(stack, name), " -> "))
		}
	}
	st, sc := s.find(name, nil)
	if st == nil {
		return nil, fmt.Errorf("%s: unknown style %q", what, name)
	}
	tmp := &Element{}
	if err := applyStyle(tmp, name, st, sc, nil); err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	base, err := textStyle(tmp.Text, sc, what, append(stack, name))
	if err != nil {
		return nil, err
	}
	res := &Text{}
	if base != nil {
		Merge(res, base)
	}
	Merge(res, t)
	res.Style = ""
	return res, nil
}

// applyStyle applies a style including the styles it is based on, which
// are searched from the scope of the style outwards.
func applyStyle(res *Element, name string, s *Element, sc *Styles, stack []string) error {
	for _, st := range stack {
		if st == name {
			return fmt.Errorf("style cycle: %s", strings.Join(append(stack, name), " -> "))
		}
	}
	stack = append(stack, name)
	for _, ref := range s.Style {
		if ref.Spec != nil {
			if err := applySpec(res, ref.Spec, sc, stack); err != nil {
				return fmt.Errorf("style %q: %w", name, err)
			}
			continue
		}
		base := ref.Name
		b, bs := sc.find(base, s)
		if b == nil {
			return fmt.Errorf("style %q: unknown style %q", name, base)
		}
		// a style of the same name in an outer scope is another style
		next := stack
		if base == name {
			next = nil
		}
		if err := applyStyle(res, base, b, bs, next); err != nil {
			return err
		}
	}
	Merge(res, s)
	return nil
}

// elementType determines the type of an element for the lookup of its type
// style: the element's type, the type set by its styles or the type
// inferred from its fields.
func elementType(e *Element, s *Styles) (string, error) {
	if e.Type != "" || len(e.Style) == 0 {
		return InferType(e), nil
	}
	tmp := &Element{}
	if err := applyRefs(tmp, e.Style, s); err != nil {
		return "", err
	}
	Merge(tmp, e)
	return InferType(tmp), nil
}

// findType searches the style of an element type: in each scope from the
// inside out, a style with the name of the type is preferred to styles
// named like aliases of the type.
func (s *Styles) findType(typ string) (string, *Element, *Styles) {
	names := TypeNames(typ)
	if typ != strings.ToLower(typ) {
		// components: also the name as written
		names = append([]string{typ}, names...)
	}
	for sc := s; sc != nil; sc = sc.parent {
		for _, name := range names {
			if st, ok := sc.styles[name]; ok && st != nil {
				return name, st, sc
			}
		}
	}
	return "", nil, nil
}

// TextStyle applies the named style of text settings (field style) in the
// style scope s: the text settings of the style are the base, the given
// settings override them.
func (s *Styles) TextStyle(t *Text, what string) (*Text, error) {
	return textStyle(t, s, what, nil)
}

// applyRefs applies the styles of an element: named styles found in the
// scope s and style specifications.
func applyRefs(res *Element, refs StyleRefs, s *Styles) error {
	for _, ref := range refs {
		if ref.Spec != nil {
			if err := applySpec(res, ref.Spec, s, nil); err != nil {
				return err
			}
			continue
		}
		st, sc := s.find(ref.Name, nil)
		if st == nil {
			return fmt.Errorf("unknown style %q", ref.Name)
		}
		if err := applyStyle(res, ref.Name, st, sc, nil); err != nil {
			return err
		}
	}
	return nil
}

// applySpec applies a style specification: the styles it uses, then its
// settings.
func applySpec(res *Element, spec *Element, s *Styles, stack []string) error {
	for _, ref := range spec.Style {
		if ref.Spec != nil {
			if err := applySpec(res, ref.Spec, s, stack); err != nil {
				return err
			}
			continue
		}
		st, sc := s.find(ref.Name, nil)
		if st == nil {
			return fmt.Errorf("unknown style %q", ref.Name)
		}
		if err := applyStyle(res, ref.Name, st, sc, stack); err != nil {
			return err
		}
	}
	c := *spec
	c.Style = nil
	Merge(res, &c)
	return nil
}

// styleTypes resolves types defined by styles: a type that is no built-in
// type, but the name of a style setting another type. It returns the chain
// of these types (the outermost last) and the type they are based on (the
// type itself for other types).
func styleTypes(typ string, s *Styles) ([]string, string, error) {
	var chain []string
	for !IsElementType(typ) {
		name, st, sc := s.findType(typ)
		if st == nil {
			break
		}
		tmp := &Element{}
		if err := applyStyle(tmp, name, st, sc, nil); err != nil {
			return nil, "", err
		}
		if tmp.Type == "" || strings.EqualFold(tmp.Type, typ) {
			break
		}
		for _, c := range chain {
			if strings.EqualFold(c, tmp.Type) {
				return nil, "", fmt.Errorf("type %q: the styles of the types refer to each other", typ)
			}
		}
		chain = append([]string{typ}, chain...)
		typ = tmp.Type
	}
	return chain, typ, nil
}
