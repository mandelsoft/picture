package composer

import (
	"go.yaml.in/yaml/v3"
)

// Component is a component: a container with parameters and settings. Its
// elements are added with the methods of Container.
type Component struct {
	*Container
	params   fields
	settings fields
	vars     fields
	funcs    fields
}

// Param declares a parameter with a type (e.g. string, number, color,
// point, element, elementref, elements; empty for any) and a default
// (nil: required, unless the type is empty).
func (c *Component) Param(name, typ string, def any) *Component {
	switch {
	case typ == "":
		c.params.set(name, def)
	case def == nil:
		c.params.set(name, fields{{"type", typ}})
	default:
		c.params.set(name, fields{{"type", typ}, {"default", def}})
	}
	return c
}

// ParamSpec declares a parameter with a complete specification (a map
// with type, default, description, ...).
func (c *Component) ParamSpec(name string, spec any) *Component {
	c.params.set(name, spec)
	return c
}

// Set sets a setting of the component: gap, flow, anchors, description,
// styles.
func (c *Component) Set(key string, v any) *Component {
	c.settings.set(key, v)
	return c
}

// Var defines a variable of the component.
func (c *Component) Var(name string, v any) *Component {
	c.vars.set(name, v)
	return c
}

// Func defines a function of the component.
func (c *Component) Func(name string, params []string, body Expr) *Component {
	c.funcs.set(signature(name, params), body.src())
	return c
}

func (c *Component) node() (*yaml.Node, error) {
	m := mapping()
	if len(c.params) > 0 {
		if err := add(m, "params", c.params); err != nil {
			return nil, err
		}
	}
	if err := addFields(m, c.settings); err != nil {
		return nil, err
	}
	if len(c.vars) > 0 {
		if err := add(m, "vars", c.vars); err != nil {
			return nil, err
		}
	}
	if len(c.funcs) > 0 {
		if err := add(m, "functions", c.funcs); err != nil {
			return nil, err
		}
	}
	elems, err := c.Container.node(false)
	if err != nil {
		return nil, err
	}
	m.Content = append(m.Content, key("elements"), elems)
	return m, nil
}

// Description sets the description of the component.
func (c *Component) Description(s string) *Component { return c.Set(FieldDescription, s) }

// Gap sets the distance of the elements placed by flow.
func (c *Component) Gap(g any) *Component { return c.Set(FieldGap, g) }

// Flow sets the flow direction of the elements without position.
func (c *Component) Flow(dir any) *Component { return c.Set(FieldFlow, dir) }

// Anchors defines named anchors of the instances.
func (c *Component) Anchors(anchors map[string]Point) *Component { return c.Set(FieldAnchors, anchors) }

// AddStyles adds styles of the component.
func (c *Component) AddStyles(styles ...StyleDef) *Component {
	f, _ := c.settings.get(FieldStyles).(fields)
	addStyles(&f, styles)
	return c.Set(FieldStyles, f)
}

// AddClasses adds styles of classes of the component.
func (c *Component) AddClasses(styles ...StyleDef) *Component {
	f, _ := c.settings.get(FieldClasses).(fields)
	addStyles(&f, styles)
	return c.Set(FieldClasses, f)
}

// AddTypes adds types of the component.
func (c *Component) AddTypes(types ...TypeSpec) *Component {
	f, _ := c.settings.get(FieldTypes).(fields)
	addTypes(&f, types)
	return c.Set(FieldTypes, f)
}

// Restyle changes the look of a style or a type (key: its name) or of an
// element given by its path (key: .name.name...) for the elements of the
// component, see Restyle of elements.
func (c *Component) Restyle(key string, settings *Style) *Component {
	f, _ := c.settings.get(FieldRestyle).(fields)
	f.set(key, settings)
	return c.Set(FieldRestyle, f)
}
