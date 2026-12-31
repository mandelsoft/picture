// Package composer offers a Go API to compose a picture description. The
// composed description is translated into the YAML representation of a
// description, so it offers the same features (elements, components,
// styles, expressions, repetitions, align and table) and is rendered with
// the standard functions. See README.md.
package composer

import (
	"bytes"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/frontends/pic"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Document is a picture description. Its elements are added with the
// methods of Container.
type Document struct {
	*Container
	settings   fields
	vars       fields
	funcs      fields
	styles     fields
	types      fields
	classes    fields
	restyle    fields
	components fields
	// qualifiers maps Go package paths to the prefixes of their
	// includes (IncludePackage), prefixes the package paths
	qualifiers map[string]string
	prefixes   map[string]string
	err        error
}

// New returns an empty description.
func New() *Document {
	return &Document{Container: &Container{}}
}

// Set sets a field of the document (background, margin, gap, flow,
// defaults, fonts, ...).
func (d *Document) Set(key string, v any) *Document {
	d.settings.set(key, v)
	return d
}

// Background sets the background color.
func (d *Document) Background(c any) *Document { return d.Set(FieldBackground, c) }

// FormatVersion sets the format version the description is written for
// (vMAJOR.MINOR, see spec.FormatVersion).
func (d *Document) FormatVersion(v string) *Document { return d.Set(FieldFormatVersion, v) }

// Library declares the description as the version of a library: its name
// (like cloud or team/shapes) and version (vMAJOR.MINOR.PATCH).
func (d *Document) Library(name, version string) *Document {
	return d.Set(FieldName, name).Set(FieldVersion, version)
}

// Margin sets the margin.
func (d *Document) Margin(m any) *Document { return d.Set(FieldMargin, m) }

// Gap sets the distance of elements placed by flow.
func (d *Document) Gap(g any) *Document { return d.Set(FieldGap, g) }

// Flow sets the flow direction.
func (d *Document) Flow(dir any) *Document { return d.Set(FieldFlow, dir) }

// Defaults sets the defaults of all elements: an element without type
// (NewElement()) or a map of element fields.
func (d *Document) Defaults(v any) *Document { return d.Set(FieldDefaults, v) }

// Var defines a variable: a Go value or an Expr.
func (d *Document) Var(name string, v any) *Document {
	d.vars.set(name, v)
	return d
}

// Func defines a function with parameters and the expression of its value:
// Func("shade", []string{"i"}, Call("mix", Var("main"), Var("white"), Var("i").Mul(Pct(20)))).
func (d *Document) Func(name string, params []string, body Expr) *Document {
	d.funcs.set(signature(name, params), body.src())
	return d
}

// Style defines a named style (the look, no type: types are defined with
// TypeOf). Its fields are set on the returned style; the elements of a
// style for groups are added to its Content. Elements using the style are
// created with its methods In and Element.
func (d *Document) Style(name string) *Style {
	s := NewStyle(name)
	d.AddStyles(s)
	return s
}

// AddStyles adds styles (created with NewStyle or Sub) to the document.
func (d *Document) AddStyles(styles ...StyleDef) *Document {
	addStyles(&d.styles, styles)
	return d
}

// Class defines the style of a class: the settings of the elements of the
// class (Class of elements). Its fields are set on the returned style.
func (d *Document) Class(name string) *Style {
	s := NewStyle(name)
	addStyles(&d.classes, []StyleDef{s})
	return s
}

// AddClasses adds styles of classes (created with NewStyle) to the
// document.
func (d *Document) AddClasses(styles ...StyleDef) *Document {
	addStyles(&d.classes, styles)
	return d
}

// AddTypes adds types (created with NewTypeOf or Sub) to the document.
func (d *Document) AddTypes(types ...TypeSpec) *Document {
	addTypes(&d.types, types)
	return d
}

// Restyle changes the look of a style or a type (key: its name, also of
// included descriptions) or of an element given by its path (key:
// .name.name...) for all elements, also inside of instances.
func (d *Document) Restyle(key string, settings *Style) *Document {
	d.restyle.set(key, settings)
	return d
}

// Component defines a component. Its elements are added to the returned
// component.
func (d *Document) Component(name string) *Component {
	c := &Component{Container: &Container{}}
	d.components.set(name, c)
	return c
}

// HasComponent reports whether the component name is defined in the
// description (by Component).
func (d *Document) HasComponent(name string) bool { return d.components.get(name) != nil }

// Node returns the YAML representation of the description.
func (d *Document) Node() (*yaml.Node, error) {
	if d.err != nil {
		return nil, d.err
	}
	m := mapping()
	if err := addFields(m, d.settings); err != nil {
		return nil, err
	}
	for _, s := range []struct {
		key string
		f   fields
	}{{"vars", d.vars}, {"functions", d.funcs}, {"styles", d.styles}, {"types", d.types}, {"classes", d.classes}, {"restyle", d.restyle}} {
		if len(s.f) > 0 {
			if err := add(m, s.key, s.f); err != nil {
				return nil, err
			}
		}
	}
	if len(d.components) > 0 {
		comps := mapping()
		for _, f := range d.components {
			n, err := f.value.(*Component).node()
			if err != nil {
				return nil, fmt.Errorf("component %q: %w", f.key, err)
			}
			comps.Content = append(comps.Content, key(f.key), n)
		}
		m.Content = append(m.Content, key("components"), comps)
	}
	elems, err := d.Container.node(false)
	if err != nil {
		return nil, err
	}
	m.Content = append(m.Content, key("elements"), elems)
	return m, nil
}

// Document returns the parsed description, to be rendered with the
// functions of package picture.
func (d *Document) Document() (*spec.Document, error) {
	n, err := d.Node()
	if err != nil {
		return nil, err
	}
	return spec.ParseNode(n)
}

// YAML returns the YAML text of the description.
func (d *Document) YAML() ([]byte, error) {
	n, err := d.Node()
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	return b.Bytes(), enc.Close()
}

// Render renders the description to SVG.
func (d *Document) Render(opts ...renderer.Options) ([]byte, error) {
	doc, err := d.Document()
	if err != nil {
		return nil, err
	}
	return renderer.Render(doc, opts...)
}

// Fonts defines fonts: font names mapped to font files or specifications.
func (d *Document) Fonts(fonts any) *Document { return d.Set(FieldFonts, fonts) }

// SystemFonts enables or disables the lookup of system fonts.
func (d *Document) SystemFonts(b any) *Document { return d.Set(FieldSystemFonts, b) }

// FontCheck sets the check of the fonts used by texts.
func (d *Document) FontCheck(mode any) *Document { return d.Set(FieldFontCheck, mode) }

// PIC returns the description in the PIC like format.
func (d *Document) PIC() ([]byte, error) {
	n, err := d.Node()
	if err != nil {
		return nil, err
	}
	return pic.FromYAML(n)
}

// Include adds descriptions whose definitions (components, styles,
// variables, functions and fonts) are used: library names (like std/cloud,
// with its default label: cloud:cloud) or files. A description already included is not added again.
func (d *Document) Include(refs ...string) *Document {
	var list []any
	if v, ok := d.settings.get(FieldInclude).([]any); ok {
		list = v
	}
next:
	for _, r := range refs {
		for _, e := range list {
			if e == r {
				continue next
			}
		}
		list = append(list, r)
	}
	return d.Set(FieldInclude, list)
}

// IncludeAs adds a named include: the names of the styles, components and
// fonts of the description get the prefix name: (like name:wire), also
// for the descriptions it includes with names (outer:inner:wire).
func (d *Document) IncludeAs(name, ref string) *Document {
	var list []any
	if v, ok := d.settings.get(FieldInclude).([]any); ok {
		list = v
	}
	return d.Set(FieldInclude, append(list, map[string]any{"name": name, "ref": ref}))
}

// Qualifier sets the prefix of the includes of the Go package with the
// import path pkg (see IncludePackage), before its first use. The prefix
// must be a name not used for another package.
func (d *Document) Qualifier(pkg, prefix string) *Document {
	if d.err != nil {
		return d
	}
	if !isQualifier(prefix) {
		d.err = fmt.Errorf("qualifier of package %s: invalid prefix %q", pkg, prefix)
		return d
	}
	if p, ok := d.prefixes[prefix]; ok && p != pkg {
		d.err = fmt.Errorf("qualifier of package %s: prefix %q is used for package %s", pkg, prefix, p)
		return d
	}
	if q, ok := d.qualifiers[pkg]; ok && q != prefix {
		d.err = fmt.Errorf("qualifier of package %s: the package already uses the prefix %q", pkg, q)
		return d
	}
	d.setQualifier(pkg, prefix)
	return d
}

func (d *Document) setQualifier(pkg, prefix string) {
	if d.qualifiers == nil {
		d.qualifiers, d.prefixes = map[string]string{}, map[string]string{}
	}
	d.qualifiers[pkg], d.prefixes[prefix] = prefix, pkg
}

// PackageQualifier returns the prefix of the includes of the Go package
// with the import path pkg: the one set with Qualifier, else the last
// element of the path (as a name), numbered if this prefix is already used
// by another package (library, library2, ...).
func (d *Document) PackageQualifier(pkg string) string {
	if q, ok := d.qualifiers[pkg]; ok {
		return q
	}
	base := pkg
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}
	base = strings.Map(func(r rune) rune {
		if r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, base)
	if base == "" || base[0] >= '0' && base[0] <= '9' {
		base = "p" + base
	}
	q := base
	for i := 2; ; i++ {
		if _, used := d.prefixes[q]; !used {
			break
		}
		q = fmt.Sprintf("%s%d", base, i)
	}
	d.setQualifier(pkg, q)
	return q
}

// IncludePackage includes the description ref for the Go package with the
// import path pkg, qualified with the prefix of the package (see
// PackageQualifier), and returns the prefix: the components of ref are
// used as prefix:name. Go wrappers of descriptions (like package library)
// use it, so that the packages are distinguished by their import paths and
// the written description names the prefixes.
func (d *Document) IncludePackage(pkg, ref string) string {
	q := d.PackageQualifier(pkg)
	if v, ok := d.settings.get(FieldInclude).([]any); ok {
		for _, e := range v {
			if m, ok := e.(map[string]any); ok && m["name"] == q && m["ref"] == ref {
				return q
			}
		}
	}
	d.IncludeAs(q, ref)
	return q
}

func isQualifier(s string) bool {
	if s == "" || !(s[0] == '_' || s[0] >= 'a' && s[0] <= 'z' || s[0] >= 'A' && s[0] <= 'Z') {
		return false
	}
	for _, r := range s {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
