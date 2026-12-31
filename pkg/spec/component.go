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
	// Ends makes the instances placeable with from and to (see Ends).
	Ends *Ends
	// Fit makes the instances grow with their label (see Fit), nil: by the
	// parameters w, h and label if the component has them.
	Fit *Fit
	// order of the parameters
	names []string
	body  *yaml.Node
	// outer is the scope of the parameters of the enclosing component for
	// a local component (components of a component), nil for those of
	// the document
	outer *expr.Env
	// scopeOf marks the component holding the definitions of a scope
	// with from (see ScopeComponent)
	scopeOf bool
}

// Outer returns the scope of a local component: the parameters of the
// instance of the enclosing component (nil for components of the
// document).
func (d *Component) Outer() *expr.Env { return d.outer }

// Fit describes how the instances of a component grow with their label
// (autosize): the parameters for the width and the height (or one for both,
// Size) are set so that the label (the text of the parameter Label) with a
// margin fits into the part Area of them, unless they are given by the
// instance. fit: false switches it off.
type Fit struct {
	Disabled bool
	Width    string
	Height   string
	Size     string
	Label    string
	// Area is the part of the width and the height available for the
	// label (default 1).
	Area [2]float64
	// LabelOutline is the name of an element of the component (a box,
	// an ellipse, a circle or a diamond, usually not drawn) giving the room
	// of the label: the parameters are set so that the label fits into it.
	LabelOutline string
}

func (f *Fit) decode(v *yaml.Node) error {
	if v.Kind == yaml.ScalarNode {
		switch v.Value {
		case "false":
			f.Disabled = true
			return nil
		case "true":
			*f = Fit{Width: "w", Height: "h", Label: "label", Area: [2]float64{1, 1}}
			return nil
		}
		return fmt.Errorf("false, true or a mapping expected")
	}
	var raw struct {
		Width  string    `yaml:"width"`
		Height string    `yaml:"height"`
		Size   string    `yaml:"size"`
		Label  string    `yaml:"label"`
		Area   yaml.Node `yaml:"area"`
		Room   string    `yaml:"labelOutline"`
	}
	if err := decodeStrict(v, &raw); err != nil {
		return err
	}
	f.Width, f.Height, f.Size, f.Label, f.LabelOutline = raw.Width, raw.Height, raw.Size, raw.Label, raw.Room
	if f.LabelOutline != "" && raw.Area.Kind != 0 {
		return fmt.Errorf("area or labelOutline expected, not both")
	}
	if f.Label == "" {
		f.Label = "label"
	}
	f.Area = [2]float64{1, 1}
	if raw.Area.Kind != 0 {
		var vals []yaml.Node
		if raw.Area.Kind == yaml.SequenceNode {
			for _, c := range raw.Area.Content {
				vals = append(vals, *c)
			}
		} else {
			vals = []yaml.Node{raw.Area, raw.Area}
		}
		if len(vals) != 2 {
			return fmt.Errorf("area: a percentage or two (width, height) expected")
		}
		for i, c := range vals {
			var r Length
			if err := c.Decode(&r); err != nil || !r.Relative || r.Value <= 0 || r.Value > 1 {
				return fmt.Errorf("area: a percentage up to 100%% expected")
			}
			f.Area[i] = r.Value
		}
	}
	if f.Size == "" && f.Width == "" && f.Height == "" {
		return fmt.Errorf("the parameters width and height (or size) expected")
	}
	return nil
}

// FitOf returns the fit of the component: the declared one, else by the
// parameters w, h and label (nil without them).
func (d *Component) FitOf() *Fit {
	if d.Fit != nil {
		if d.Fit.Disabled {
			return nil
		}
		return d.Fit
	}
	for _, p := range []string{"w", "h", "label"} {
		if d.Params[p] == nil {
			return nil
		}
	}
	return &Fit{Width: "w", Height: "h", Label: "label", Area: [2]float64{1, 1}}
}

// Ends are the anchors of the instances of a component placed with from
// and to: the instance is built with the distance and the direction of
// the points (the variables lineLength and lineAngle, lineSet is true)
// and placed so that its anchor From lies on from; with Orient (default)
// it is turned so that the direction from From to To is that of the
// points, else the component itself points its anchor To at to.
type Ends struct {
	From   string `yaml:"from"`
	To     string `yaml:"to"`
	Orient *bool  `yaml:"orient"`
}

// DefinesType tells whether the component defines the type name in its
// types (true if the names of its types are computed).
func (c *Component) DefinesType(name string) bool {
	if c.body == nil || c.body.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(c.body.Content); i += 2 {
		if c.body.Content[i].Value != "types" {
			continue
		}
		t := c.body.Content[i+1]
		if t.Kind != yaml.MappingNode {
			return true
		}
		for j := 0; j+1 < len(t.Content); j += 2 {
			k := t.Content[j].Value
			if k == name || strings.Contains(k, "${") {
				return true
			}
		}
	}
	return false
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
	// AnchorsOf is the path of an inner element (like shape.bubble) whose
	// named anchors the instances also offer.
	AnchorsOf string `yaml:"anchorsOf"`
	// Private are the names of elements of the component that are not
	// visible outside: references to them (x.name) and restyles by their
	// path (.name) are not possible from outside the instances.
	Private StringList `yaml:"private"`
	// Anchor is the default anchor of the instances: the anchor put onto
	// the point given by at when the instance gives no anchor.
	Anchor string `yaml:"anchor"`
	// Styles are named styles for the elements of the component. They
	// hide styles of the same name of the document.
	Styles map[string]*Element `yaml:"styles"`
	// Types are named element types for the elements of the component.
	// They hide types of the same name of the document.
	Types map[string]*Element `yaml:"types"`
	// Classes are styles of classes for the elements of the component.
	Classes map[string]*Element `yaml:"classes"`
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
	// Components are the local components: usable as types by the
	// elements of the component, they see its parameters.
	Components map[string]*Component `yaml:"-"`
}

// withoutKey returns a copy of a mapping without key and the value of key.
func withoutKey(m *yaml.Node, key string) (*yaml.Node, *yaml.Node) {
	v := mapGet(m, key)
	if v == nil {
		return m, nil
	}
	res := *m
	res.Content = nil
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value != key {
			res.Content = append(res.Content, m.Content[i], m.Content[i+1])
		}
	}
	return &res, v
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
		case "scopeOf":
			d.scopeOf = v.Value == "true"
		case "fit":
			var f Fit
			if err := f.decode(v); err != nil {
				return Errorf(PosOf(v), "fit: %s", err)
			}
			d.Fit = &f
		case "ends":
			var e Ends
			if err := decodeStrict(v, &e); err != nil {
				return Errorf(PosOf(v), "ends: %s", err)
			}
			if e.From == "" || e.To == "" {
				return Errorf(PosOf(v), "ends: the anchors from and to expected")
			}
			d.Ends = &e
		case "flow", "gap", "anchors", "anchorsOf", "private", "anchor", "outline", "elements", "vars", "functions", "styles", "types", "classes", "restyle", "exports", "components":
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
	// the local components are evaluated with their instances (in the
	// scope of these parameters)
	body, comps := withoutKey(d.body, "components")
	body, err := defineScope(body, local)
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
	if comps != nil {
		if comps.Kind != yaml.MappingNode {
			return nil, errorf(comps, "components must be a mapping")
		}
		res.Components = map[string]*Component{}
		for i := 0; i+1 < len(comps.Content); i += 2 {
			k := comps.Content[i]
			if !isQualifiedName(k.Value) {
				return nil, errorf(k, "invalid component name %q", k.Value)
			}
			if IsElementType(k.Value) {
				return nil, errorf(k, "component %q: the name of an element type", k.Value)
			}
			var c Component
			if err := comps.Content[i+1].Decode(&c); err != nil {
				return nil, AsError(err, PosOf(comps.Content[i+1]))
			}
			c.Source, c.outer = d.Source, local
			res.Components[k.Value] = &c
		}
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
			n = withName(MarkOuter(n), name)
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
	if p.Type == "any" && given && n.Kind == yaml.MappingNode && (mapGet(n, "type") != nil || mapGet(n, "elements") != nil) {
		// an element: reachable by the name of the parameter
		v = expr.FromNode(withName(n, name))
	}
	return v, nil
}

// withName gives an element specification given as parameter value without
// a name the name of the parameter: x.label is the element given for the
// parameter label of the instance x.
func withName(n *yaml.Node, name string) *yaml.Node {
	if n.Kind != yaml.MappingNode || mapGet(n, "name") != nil {
		return n
	}
	c := *n
	c.Content = append([]*yaml.Node{{Kind: yaml.ScalarNode, Tag: "!!str", Value: "name"}, {Kind: yaml.ScalarNode, Tag: "!!str", Value: name}}, n.Content...)
	return &c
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
func (d *Component) StyleSpecs() (styles, types, classes map[string]*Element) {
	if s := mapGet(d.body, "styles"); s != nil {
		_ = s.Decode(&styles)
	}
	if t := mapGet(d.body, "types"); t != nil {
		_ = t.Decode(&types)
	}
	if c := mapGet(d.body, "classes"); c != nil {
		_ = c.Decode(&classes)
	}
	return styles, types, classes
}
