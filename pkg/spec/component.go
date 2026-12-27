package spec

import (
	"fmt"
	"sort"
	"strings"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/expr"
	"go.yaml.in/yaml/v3"
)

// Component is a parameterized graphic. Instances are created by elements
// using the component name as type. Inside the component, ${expr}
// evaluates expressions on the parameters, the variables and functions of
// the component and of the document.
type Component struct {
	Description string
	Params      map[string]*Param
	// Pos is the position of the component in the source.
	Pos Pos
	// Source is the included description defining the component (the
	// entry of include), "" for components of the document: Pos is a
	// position in it.
	Source string
	// order of the parameters
	names []string
	body  *yaml.Node
}

// Param is a parameter of a component.
type Param struct {
	Name string
	// Type is the parameter type, see ParamTypes.
	Type string
	// Default is the default value, nil for required parameters.
	Default     *yaml.Node
	Description string
}

// ParamTypes are the possible parameter types.
var ParamTypes = []string{"any", "number", "length", "int", "string", "bool", "color", "point", "list", "element", "elements", "elementref", "elementrefs", "style"}

func isParamType(t string) bool {
	for _, p := range ParamTypes {
		if p == t {
			return true
		}
	}
	return false
}

// ComponentBody is the content of a component after parameter substitution.
type ComponentBody struct {
	// Flow is the direction used to place the elements of the component
	// without an explicit position (right, left, up, down); default right.
	Flow string `yaml:"flow" values:"right,left,up,down"`
	// Gap is the distance between elements placed by flow.
	Gap *Length `yaml:"gap"`
	// Anchors are additional named anchors of instances, given as
	// points relative to the component's elements.
	Anchors map[string]*Point `yaml:"anchors"`
	// Elements are the elements of the component, drawn for each instance.
	Elements []*Element `yaml:"elements"`
	// Outline is the element whose outline is the outline of the instances
	// (for clip mode and the compass anchors), default: the bounding box.
	Outline string `yaml:"outline"`
	// Styles are named styles for the elements of the component. They
	// hide styles of the same name of the document.
	Styles map[string]*Element `yaml:"styles"`
	// Types are named element types for the elements of the component.
	// They hide types of the same name of the document.
	Types map[string]*Element `yaml:"types"`
	// Restyle changes the look of styles and types for the elements of the
	// component, like restyle of elements.
	Restyle map[string]*Element `yaml:"restyle"`
	// Exports are named values of the instances (numbers or lists of
	// numbers), evaluated with the parameters: name.export in point
	// expressions, exports(e) in expressions of components.
	Exports map[string]yaml.Node `yaml:"exports"`
	// Refs are the references to elements of the drawing given for element
	// parameters by name (alias -> element path).
	Refs map[string]string `yaml:"-"`
}

// parseParam parses a parameter declaration: a default value or a typed
// declaration {type: .., default: .., description: ..}.
func parseParam(name string, v *yaml.Node) (*Param, error) {
	p := &Param{Name: name, Type: "any", Default: v}
	if v.Kind == yaml.ScalarNode && v.ShortTag() == "!!null" {
		p.Default = nil // required
		return p, nil
	}
	t := mapGet(v, "type")
	if t == nil || t.Kind != yaml.ScalarNode || !isParamType(t.Value) {
		return p, nil
	}
	for i := 0; i+1 < len(v.Content); i += 2 {
		switch v.Content[i].Value {
		case "type", "default", "description":
		default:
			// a default value like an element specification with type
			return p, nil
		}
	}
	p.Type = t.Value
	p.Default = mapGet(v, "default")
	if d := mapGet(v, "description"); d != nil {
		p.Description = d.Value
	}
	if p.Default != nil && p.Default.Kind == yaml.ScalarNode && p.Default.ShortTag() == "!!null" {
		p.Default = nil
	}
	return p, nil
}

func (d *Component) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return Errorf(PosOf(n), "component must be a mapping")
	}
	d.Pos = PosOf(n)
	d.body = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: n.Line, Column: n.Column}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		switch k.Value {
		case "params":
			if v.Kind != yaml.MappingNode {
				return Errorf(PosOf(v), "params must be a mapping")
			}
			d.Params = map[string]*Param{}
			for j := 0; j+1 < len(v.Content); j += 2 {
				name := v.Content[j].Value
				if !isName(name) {
					return Errorf(PosOf(v.Content[j]), "invalid parameter name %q", name)
				}
				p, err := parseParam(name, v.Content[j+1])
				if err != nil {
					return err
				}
				d.Params[name] = p
				d.names = append(d.names, name)
			}
		case "description":
			d.Description = v.Value
		case "flow", "gap", "anchors", "outline", "elements", "vars", "functions", "styles", "types", "restyle", "exports":
			d.body.Content = append(d.body.Content, k, v)
		default:
			return Errorf(PosOf(k), "unknown field %q in component", k.Value)
		}
	}
	return nil
}

// Instantiate evaluates the component for the given parameter values in
// the scope env (the document) and decodes the component body.
func (d *Component) Instantiate(params map[string]yaml.Node, env *expr.Env, resolve ElementResolver) (*ComponentBody, error) {
	var unknown []string
	for k := range params {
		if _, ok := d.Params[k]; !ok {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, fmt.Errorf("unknown parameter(s) %s", strings.Join(unknown, ", "))
	}
	if env == nil {
		env = expr.NewEnv(nil)
	}
	local := expr.NewEnv(env)
	refs := map[string]string{}
	for _, name := range d.names {
		p := d.Params[name]
		var v *yaml.Node
		a, given := params[name]
		if given {
			v = &a
		} else if p.Default != nil {
			// defaults are evaluated in the scope of the component
			r, err := process(p.Default, local)
			if err != nil {
				return nil, fmt.Errorf("parameter %s: %w", name, err)
			}
			v = r
		} else {
			return nil, fmt.Errorf("parameter %s (%s) is required", name, p.Type)
		}
		val, err := p.check(v, name, given, resolve, refs)
		if err != nil {
			e := AsError(err, PosOf(v))
			e.Msg = "parameter " + name + ": " + e.Msg
			return nil, e
		}
		local.Set(name, val)
	}
	body, err := defineScope(d.body, local)
	if err != nil {
		return nil, err
	}
	n, err := process(body, local)
	if err != nil {
		return nil, err
	}
	var res ComponentBody
	if err := decodeNode(n, &res); err != nil {
		return nil, err
	}
	annotate(mapGet(n, "elements"), res.Elements)
	annotateDefs(mapGet(n, "styles"), res.Styles)
	annotateDefs(mapGet(n, "types"), res.Types)
	annotateDefs(mapGet(n, "restyle"), res.Restyle)
	res.Refs = refs
	return &res, nil
}

// check validates a parameter value and converts it to an expression value.
func (p *Param) check(n *yaml.Node, name string, given bool, resolve ElementResolver, refs map[string]string) (expr.Value, error) {
	if strings.HasPrefix(p.Type, "element") {
		r, err := resolveNames(n, name, p.Type, resolve, refs)
		if err != nil {
			return nil, err
		}
		n = r
	}
	v := expr.FromNode(n)
	switch p.Type {
	case "number":
		return expr.Number(v)
	case "length":
		// a number (px) or an absolute length, as number in px
		switch q := v.(type) {
		case float64:
			return q, nil
		case expr.Quantity:
			if q.Kind == expr.KindLength {
				return q.V, nil
			}
		}
		return nil, fmt.Errorf("length expected (a number or a length like 2cm), found %s", expr.TypeName(v))
	case "int":
		f, err := expr.Number(v)
		if err == nil && f != float64(int64(f)) {
			err = fmt.Errorf("integer expected, found %s", expr.FormatNumber(f))
		}
		return f, err
	case "string":
		if n.Kind != yaml.ScalarNode {
			return nil, fmt.Errorf("text expected")
		}
		return n.Value, nil
	case "bool":
		return expr.Bool(v)
	case "color":
		s, err := expr.String(v)
		if err != nil {
			return nil, err
		}
		if _, err := color.Parse(s); err != nil {
			return nil, err
		}
		return s, nil
	case "point":
		var pt Point
		if err := pt.UnmarshalYAML(n); err != nil {
			return nil, err
		}
		return v, nil
	case "list":
		return expr.List(v)
	case "element":
		if n.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("element specification expected")
		}
		if err := checkKnown(n, typeOfElement); err != nil {
			return nil, err
		}
		if given {
			n = MarkOuter(n)
		}
		return n, nil
	case "elements":
		n = asList(n)
		if n.Kind != yaml.SequenceNode {
			return nil, fmt.Errorf("list of element specifications expected")
		}
		c := *n
		c.Content = nil
		for _, e := range n.Content {
			if e.Kind != yaml.MappingNode {
				return nil, Errorf(PosOf(e), "element specification expected")
			}
			if err := checkKnown(e, typeOfElement); err != nil {
				return nil, err
			}
			if given {
				e = MarkOuter(e)
			}
			c.Content = append(c.Content, e)
		}
		return &c, nil
	case "style":
		if err := checkStyleValue(n); err != nil {
			return nil, err
		}
		return n, nil
	case "elementref":
		if n.Tag != refTag {
			return nil, fmt.Errorf("element name expected")
		}
		return n.Value, nil
	case "elementrefs":
		n = asList(n)
		if n.Kind != yaml.SequenceNode {
			return nil, fmt.Errorf("list of element names expected")
		}
		var res []expr.Value
		for _, e := range n.Content {
			if e.Tag != refTag {
				return nil, Errorf(PosOf(e), "element name expected")
			}
			res = append(res, e.Value)
		}
		return res, nil
	}
	return v, nil
}

// asList returns a single value as list.
func asList(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.SequenceNode {
		return n
	}
	return &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: []*yaml.Node{n}, Line: n.Line, Column: n.Column}
}

// resolveNames replaces names in the value of an element parameter (also
// in a list): for element and elements the names of element types (or
// components) by an element specification, for elementref and
// elementrefs the names of elements of the drawing by an alias: the
// parameter name, for list entries the parameter name and the index
// (items_0). The aliases are collected in refs (alias -> name).
func resolveNames(n *yaml.Node, param, typ string, resolve ElementResolver, refs map[string]string) (*yaml.Node, error) {
	if resolve == nil {
		return n, nil
	}
	ref := strings.HasPrefix(typ, "elementref")
	list := strings.HasSuffix(typ, "s")
	name := func(n *yaml.Node) bool {
		return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str"
	}
	one := func(n *yaml.Node, alias string) (*yaml.Node, error) {
		spec, err := resolve(n.Value, ref)
		if err != nil {
			return nil, err
		}
		if !ref {
			return spec, nil
		}
		refs[alias] = n.Value
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: refTag, Value: alias, Line: n.Line, Column: n.Column}, nil
	}
	if name(n) {
		return one(n, param)
	}
	if !list || n.Kind != yaml.SequenceNode {
		return n, nil
	}
	c := *n
	c.Content = make([]*yaml.Node, len(n.Content))
	for i, e := range n.Content {
		c.Content[i] = e
		if name(e) {
			r, err := one(e, fmt.Sprintf("%s_%d", param, i))
			if err != nil {
				return nil, Errorf(PosOf(e), "%s", err)
			}
			c.Content[i] = r
		}
	}
	return &c, nil
}

// checkStyleValue checks the value of a style parameter: the name of a
// style, a style specification (element settings) or a list of both.
func checkStyleValue(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.ShortTag() == "!!null" {
			return nil
		}
		if n.ShortTag() != "!!str" {
			return fmt.Errorf("style name or specification expected")
		}
		return nil
	case yaml.MappingNode:
		return checkKnown(n, typeOfElement)
	case yaml.SequenceNode:
		for _, e := range n.Content {
			if err := checkStyleValue(e); err != nil {
				return Errorf(PosOf(e), "%s", err)
			}
		}
		return nil
	}
	return fmt.Errorf("style name or specification expected")
}

// StyleSpecs returns the styles and types defined by the component
// (without parameter substitution), for measuring element specifications
// before the instantiation.
func (d *Component) StyleSpecs() (styles, types map[string]*Element) {
	if s := mapGet(d.body, "styles"); s != nil {
		_ = s.Decode(&styles)
	}
	if t := mapGet(d.body, "types"); t != nil {
		_ = t.Decode(&types)
	}
	return styles, types
}
