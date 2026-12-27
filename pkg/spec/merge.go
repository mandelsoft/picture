package spec

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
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
	if s := src.(*Fill); s.Color != "" || s.Pattern != "" || s.Bitmap != nil || s.Gradient != nil || s.None != nil || s.Tile != nil {
		f.Color, f.Pattern, f.Bitmap, f.Gradient, f.None, f.Tile = "", "", nil, nil, nil, nil
	}
}

func (st *Stroke) replacePaint(src painter) {
	if s := src.(*Stroke); s.Color != "" || s.Pattern != "" || s.Bitmap != nil || s.Gradient != nil || s.Tile != nil {
		st.Color, st.Pattern, st.Bitmap, st.Gradient, st.Tile = "", "", nil, nil, nil
	}
}

// IsTextType reports whether the type name denotes a text element.
func IsTextType(t string) bool {
	return strings.EqualFold(t, "text")
}

// Styles is a scope of named styles and types. Names are searched along
// the static chain: from the place an element is written (the element,
// the enclosing groups, the component) to the document. A scope also
// holds the restyles in effect for the elements expanded in it (the
// dynamic chain: the restyles of the enclosing elements, also outside of
// instances).
type Styles struct {
	parent *Styles
	styles map[string]*Element
	types  map[string]*Element
	// components are the components of the document: types are not
	// looked up for them
	components map[string]*Component
	// mods are the restyles in effect
	mods *Restyles
	// paths collects the restyles of element paths, to report those not
	// used
	paths *[]*restyle
	// pending are the restyles given for an instance by a path, resolved
	// in the scope of the component (see Pending)
	pending []map[string]*Element
}

// RootStyles returns the style scope of the document, without its
// restyles (see Scope).
func (d *Document) RootStyles() *Styles {
	return &Styles{styles: d.Styles, types: d.Types, components: d.Components, paths: &[]*restyle{}}
}

// Scope returns the style scope of the elements of the document: the
// styles and types of the document and its restyles.
func (d *Document) Scope() (*Styles, error) {
	return d.RootStyles().Restyled(d.Restyle)
}

// With returns a nested scope with the given styles and types (or s itself
// if there are none). They hide the styles and types of the same names of
// the enclosing scopes, which are still used outside; restyle changes the
// look of styles and types.
func (s *Styles) With(styles, types map[string]*Element) (*Styles, error) {
	if len(styles) == 0 && len(types) == 0 {
		return s, nil
	}
	return &Styles{parent: s, styles: styles, types: types, components: s.root().components, mods: s.mods, paths: s.paths}, nil
}

// WithRestylesOf returns the scope s with the restyles of the scope o (for
// the elements of a component: the static chain of the component, the
// restyles of the instance).
func (s *Styles) WithRestylesOf(o *Styles) *Styles {
	c := *s
	c.mods, c.paths = o.mods, o.paths
	return &c
}

// Pending resolves the restyles given for an instance by a path (o: the
// scope of the content of the instance) in the scope of the component s.
func (s *Styles) Pending(o *Styles) (*Styles, error) {
	var err error
	for _, m := range o.pending {
		if s, err = s.Restyled(m); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Restyled returns the scope with further restyles, their names resolved
// in s.
func (s *Styles) Restyled(mods map[string]*Element) (*Styles, error) {
	if len(mods) == 0 {
		return s, nil
	}
	r, err := s.mods.with(mods, s)
	if err != nil {
		return nil, err
	}
	c := *s
	c.mods = r
	return &c, nil
}

// UnusedRestyles returns the paths of restyles not matching an element.
func (s *Styles) UnusedRestyles() []string {
	var res []string
	if s.paths == nil {
		return nil
	}
	for _, p := range *s.paths {
		if !p.used {
			res = append(res, p.key)
		}
	}
	return res
}

func (s *Styles) root() *Styles {
	for s.parent != nil {
		s = s.parent
	}
	return s
}

// findDef searches the definition of a type (types) from this scope
// outwards.
func (s *Styles) findDef(name string) (*Element, *Styles) {
	for sc := s; sc != nil; sc = sc.parent {
		if t, ok := sc.types[name]; ok && t != nil {
			return t, sc
		}
	}
	return nil, nil
}

// find searches a style from this scope outwards. A style named like the
// style skip (the style referring to it) is searched further outside, so a
// style can be based on a style of the same name of an enclosing scope.
func (s *Styles) find(name string, skip *Element) (*Element, *Styles) {
	for sc := s; sc != nil; sc = sc.parent {
		if st, ok := sc.styles[name]; ok && st != nil && st != skip {
			return st, sc
		}
	}
	return nil, nil
}

////////////////////////////////////////////////////////////////////////////////
// restyles

// restyle kinds
const (
	modStyle   = iota // a named style
	modDef            // a type defined in types
	modBuiltin        // a built-in type (all its aliases)
	modComp           // a component
	modPath           // an element given by its path
)

// restyle is an entry of restyle: what it changes and the settings.
type restyle struct {
	key  string
	kind int
	// ident is the definition of a style or a type
	ident *Element
	// typ is the canonical name of a built-in type or the name of a
	// component
	typ string
	// path is the remaining path of an element
	path []string
	set  *Element
	// sc is the scope the restyle is written in (for the styles of set)
	sc *Styles
	// orig is the restyle as written (for paths: the used flag)
	orig *restyle
	used bool
}

// Restyles is the dynamic chain of restyles: the restyles of an element and
// those of the enclosing elements (parent).
type Restyles struct {
	parent *Restyles
	mods   []*restyle
	// paths are the restyles of element paths relative to the elements
	// of this level (not inherited)
	paths []*restyle
}

// with returns a nested level with the restyles mods, their names
// resolved in s.
func (r *Restyles) with(mods map[string]*Element, s *Styles) (*Restyles, error) {
	if len(mods) == 0 {
		return r, nil
	}
	res := &Restyles{parent: r}
	if r != nil {
		res.paths = append(res.paths, r.paths...)
	}
	for _, key := range sortedKeys(mods) {
		set := mods[key]
		if set == nil {
			set = &Element{}
		}
		if set.Type != "" {
			return nil, fmt.Errorf("restyle %q: the settings set the type %q: types cannot be changed, restyle only changes the look", key, set.Type)
		}
		m := &restyle{key: key, set: set, sc: s}
		m.orig = m
		switch {
		case strings.HasPrefix(key, "."):
			m.kind = modPath
			m.path = strings.Split(key[1:], ".")
			for _, c := range m.path {
				if c == "" || strings.ContainsAny(c, "+-*@(),% ") {
					return nil, fmt.Errorf("restyle %q: invalid path of an element (.name.name...)", key)
				}
			}
			if s.paths != nil {
				*s.paths = append(*s.paths, m)
			}
			res.paths = append(res.paths, m)
			continue
		case !IsElementType(key) && s.root().components[key] == nil:
			if def, _ := s.findDef(key); def != nil {
				m.kind, m.ident = modDef, def
			} else if st, _ := s.find(key, nil); st != nil {
				m.kind, m.ident = modStyle, st
			} else {
				return nil, fmt.Errorf("restyle %q: unknown style or type (a style, a type or a path .name of an element expected)", key)
			}
		case IsElementType(key):
			m.kind, m.typ = modBuiltin, canonicalType(key)
		default:
			m.kind, m.typ = modComp, key
		}
		res.mods = append(res.mods, m)
	}
	return res, nil
}

// child returns the level for the elements of the element name: the
// restyles of the paths starting with the name, without it.
func (r *Restyles) child(name string) *Restyles {
	if r == nil || len(r.paths) == 0 {
		return r
	}
	res := &Restyles{parent: r.parent, mods: r.mods}
	for _, p := range r.paths {
		if name != "" && len(p.path) > 1 && p.path[0] == name {
			c := *p
			c.path = p.path[1:]
			res.paths = append(res.paths, &c)
		}
	}
	return res
}

// levels returns the levels of the chain from the outermost one inwards.
func (r *Restyles) levels() []*Restyles {
	var res []*Restyles
	for l := r; l != nil; l = l.parent {
		res = append([]*Restyles{l}, res...)
	}
	return res
}

// apply applies the restyles matching m, from the outer ones inwards.
func (r *Restyles) apply(res *Element, m func(*restyle) bool) error {
	for _, l := range r.levels() {
		for _, mod := range l.mods {
			if m(mod) {
				if err := mod.apply(res); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// forPath returns the restyles of the element name.
func (r *Restyles) forPath(name string) []*restyle {
	if r == nil || name == "" {
		return nil
	}
	var res []*restyle
	for _, p := range r.paths {
		if len(p.path) == 1 && p.path[0] == name {
			p.orig.used = true
			res = append(res, p)
		}
	}
	return res
}

// apply applies the settings of a restyle: the styles it uses (searched
// in the scope of the restyle), then the settings.
func (m *restyle) apply(res *Element) error {
	c := *m.set
	refs := c.Style
	c.Style, c.Restyle, c.Name = nil, nil, ""
	if err := applyRefs(res, refs, m.sc, nil); err != nil {
		return fmt.Errorf("restyle %q: %w", m.key, err)
	}
	Merge(res, &c)
	return nil
}

// canonicalType returns the first name of the aliases of a built-in type.
func canonicalType(t string) string {
	return TypeNames(t)[0]
}

////////////////////////////////////////////////////////////////////////////////

// Expand returns the effective element after applying defaults, types and
// styles: defaults, the type style of the built-in type, the definitions of
// the types (each with its type style), the styles listed by the element
// (in order) and finally the element's own settings; after each of them
// the restyles changing it, and at last the restyles of the element given
// by its path. Styles are searched in the styles of the element itself and
// then in the scope s. It returns the style scope of the content of the
// element (with its restyles).
func (d *Document) Expand(e *Element, s *Styles) (*Element, *Styles, error) {
	if s == nil {
		var err error
		if s, err = d.Scope(); err != nil {
			return nil, nil, err
		}
	}
	mods := s.mods
	s, err := s.With(e.Styles, e.Types)
	if err != nil {
		return nil, nil, err
	}
	typ, err := elementType(e, s)
	if err != nil {
		return nil, nil, err
	}
	// types: the definitions from the base type outwards, each followed
	// by the style named like the type
	chain, base, err := s.definedTypes(typ)
	if err != nil {
		return nil, nil, err
	}
	res := &Element{}
	if d.Defaults != nil {
		if IsTextType(base) {
			Merge(res, &Element{Text: d.Defaults.Text, Caption: d.Defaults.Caption})
		} else {
			Merge(res, d.Defaults)
		}
	}
	if name, st, sc := s.findType(base); st != nil {
		if err := applyStyle(res, name, st, sc, nil, mods); err != nil {
			return nil, nil, err
		}
	}
	builtin := IsElementType(base)
	if err := mods.apply(res, func(m *restyle) bool {
		return builtin && m.kind == modBuiltin && m.typ == canonicalType(base) || !builtin && m.kind == modComp && m.typ == base
	}); err != nil {
		return nil, nil, err
	}
	for _, t := range chain {
		if err := t.apply(res, mods); err != nil {
			return nil, nil, err
		}
		if name, st, sc := s.findType(t.name); st != nil {
			if err := applyStyle(res, name, st, sc, nil, mods); err != nil {
				return nil, nil, err
			}
		}
		if err := mods.apply(res, func(m *restyle) bool { return m.kind == modDef && m.ident == t.def }); err != nil {
			return nil, nil, err
		}
	}
	if err := applyRefs(res, e.Style, s, mods); err != nil {
		return nil, nil, err
	}
	Merge(res, e)
	// restyles of the element given by its path
	paths := mods.forPath(e.Name)
	for _, p := range paths {
		if err := p.apply(res); err != nil {
			return nil, nil, err
		}
	}
	if len(chain) > 0 && strings.EqualFold(res.Type, typ) {
		res.Type = base
	}
	res.Style = nil
	res.Styles = nil
	res.Types = nil
	// the scope of the content: the restyles of the element and those
	// given for it by a path; the names of the latter are those of the
	// content (for instances: of the component)
	content := *s
	content.pending = nil
	content.mods = mods.child(e.Name)
	if content.mods, err = content.mods.with(e.Restyle, s); err != nil {
		return nil, nil, err
	}
	instance := !IsElementType(base) && s.root().components[base] != nil
	for _, p := range paths {
		switch {
		case len(p.set.Restyle) == 0:
		case instance:
			content.pending = append(content.pending, p.set.Restyle)
		default:
			if content.mods, err = content.mods.with(p.set.Restyle, s); err != nil {
				return nil, nil, err
			}
		}
	}
	res.Restyle = nil
	if res.Text, err = textStyle(res.Text, &content, "text", nil); err != nil {
		return nil, nil, err
	}
	if res.Caption, err = textStyle(res.Caption, &content, "caption", nil); err != nil {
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
			if labels[i], err = textStyle(base, &content, fmt.Sprintf("labels[%d]", i+1), nil); err != nil {
				return nil, nil, err
			}
		}
		res.Labels = labels
	}
	return res, &content, nil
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
	if err := applyStyle(tmp, name, st, sc, nil, s.mods); err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	base, err := textStyle(tmp.Text, sc.WithRestylesOf(s), what, append(stack, name))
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
// are searched from the scope of the style outwards, each followed by the
// restyles changing it.
func applyStyle(res *Element, name string, s *Element, sc *Styles, stack []string, mods *Restyles) error {
	for _, st := range stack {
		if st == name {
			return fmt.Errorf("style cycle: %s", strings.Join(append(stack, name), " -> "))
		}
	}
	stack = append(stack, name)
	if s.Type != "" {
		return fmt.Errorf("style %q sets the type %q: a style only sets the look, types are defined in types (%s: {type: %s, ...}, used as type: %s)", name, s.Type, name, s.Type, name)
	}
	for _, ref := range s.Style {
		if ref.Spec != nil {
			if err := applySpec(res, ref.Spec, sc, stack, mods); err != nil {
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
		if err := applyStyle(res, base, b, bs, next, mods); err != nil {
			return err
		}
	}
	Merge(res, s)
	return mods.apply(res, func(m *restyle) bool { return m.kind == modStyle && m.ident == s })
}

// elementType determines the type of an element for the lookup of its type
// style: the element's type or the type inferred from its fields (also
// those of its styles).
func elementType(e *Element, s *Styles) (string, error) {
	if e.Type != "" || len(e.Style) == 0 {
		return InferType(e), nil
	}
	tmp := &Element{}
	if err := applyRefs(tmp, e.Style, s, nil); err != nil {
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
func applyRefs(res *Element, refs StyleRefs, s *Styles, mods *Restyles) error {
	for _, ref := range refs {
		if ref.Spec != nil {
			if err := applySpec(res, ref.Spec, s, nil, mods); err != nil {
				return err
			}
			continue
		}
		st, sc := s.find(ref.Name, nil)
		if st == nil {
			return fmt.Errorf("unknown style %q", ref.Name)
		}
		if err := applyStyle(res, ref.Name, st, sc, nil, mods); err != nil {
			return err
		}
	}
	return nil
}

// applySpec applies a style specification: the styles it uses, then its
// settings.
func applySpec(res *Element, spec *Element, s *Styles, stack []string, mods *Restyles) error {
	for _, ref := range spec.Style {
		if ref.Spec != nil {
			if err := applySpec(res, ref.Spec, s, stack, mods); err != nil {
				return err
			}
			continue
		}
		st, sc := s.find(ref.Name, nil)
		if st == nil {
			return fmt.Errorf("unknown style %q", ref.Name)
		}
		if err := applyStyle(res, ref.Name, st, sc, stack, mods); err != nil {
			return err
		}
	}
	if spec.Type != "" {
		return fmt.Errorf("a style specification sets the type %q: a style only sets the look, types are defined in types", spec.Type)
	}
	c := *spec
	c.Style = nil
	Merge(res, &c)
	return nil
}

// typeDef is the definition of a type (types) and its scope.
type typeDef struct {
	name string
	def  *Element
	sc   *Styles
}

// apply applies the definition of a type: the styles it uses (searched in
// its scope), then its settings.
func (t typeDef) apply(res *Element, mods *Restyles) error {
	c := *t.def
	refs := c.Style
	c.Style, c.Types, c.Restyle = nil, nil, nil
	if err := applyRefs(res, refs, t.sc, mods); err != nil {
		return fmt.Errorf("type %q: %w", t.name, err)
	}
	Merge(res, &c)
	return nil
}

// definedTypes resolves a type defined in types: it returns the chain of
// the definitions (from the type the others are based on outwards) and
// the type they are based on (a built-in type or a component; the type
// itself for other types). The base of a definition is searched from the
// scope of the definition outwards; a definition based on a type of its
// own name is based on the type of an enclosing scope.
func (s *Styles) definedTypes(typ string) ([]typeDef, string, error) {
	var chain []typeDef
	seen := map[*Element]bool{}
	from := s
	for !IsElementType(typ) && from != nil && s.root().components[typ] == nil {
		def, sc := from.findDef(typ)
		if def == nil {
			break
		}
		if seen[def] {
			return nil, "", fmt.Errorf("type %q: the types refer to each other", typ)
		}
		seen[def] = true
		if def.Type == "" {
			return nil, "", fmt.Errorf("type %q: the type it is based on is missing (type: box, a component or another type)", typ)
		}
		chain = append([]typeDef{{typ, def, sc}}, chain...)
		from = sc
		if strings.EqualFold(def.Type, typ) {
			from = sc.parent
			if d, _ := from.findDef(typ); d == nil && !IsElementType(typ) && sc.root().components[typ] == nil {
				return nil, "", fmt.Errorf("type %q is based on a type of its own name, but no enclosing scope defines %q", typ, typ)
			}
		}
		typ = def.Type
	}
	return chain, typ, nil
}

// sortedKeys returns the keys of a map in sorted order.
func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}
