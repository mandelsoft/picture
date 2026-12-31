package composer

import (
	"strings"

	"go.yaml.in/yaml/v3"
)

// Element is implemented by all element types (the method is internal, the
// set of element types is fixed).
type Element interface {
	base() *node
}

// node holds the fields of an element.
type node struct {
	fields fields
	params fields
	name   string
	// content of groups, align elements and styles with elements
	content *Container
	// rows of tables
	rows *Rows
	// elements are written also if empty (groups, align)
	withElements bool
	// contentKey is the key of the content (default elements)
	contentKey string
	// extra are further element lists (the edges of graphs)
	extra []extraContent
}

// extraContent is a further element list of a node.
type extraContent struct {
	key string
	c   *Container
}

func newNode(typ, name string) *node {
	n := &node{name: name}
	if name != "" {
		n.fields.set(FieldName, name)
	}
	if typ != "" {
		n.fields.set(FieldType, typ)
	}
	return n
}

func (n *node) yaml() (*yaml.Node, error) {
	m := mapping()
	m.Style = yaml.FlowStyle
	if err := addFields(m, n.fields); err != nil {
		return nil, err
	}
	if len(n.params) > 0 {
		if err := add(m, "params", n.params); err != nil {
			return nil, err
		}
	}
	if n.content != nil && (n.withElements || len(n.content.items) > 0) {
		m.Style = 0
		elems, err := n.content.node(false)
		if err != nil {
			return nil, err
		}
		ck := n.contentKey
		if ck == "" {
			ck = "elements"
		}
		m.Content = append(m.Content, key(ck), elems)
	}
	for _, x := range n.extra {
		if len(x.c.items) == 0 {
			continue
		}
		m.Style = 0
		elems, err := x.c.node(false)
		if err != nil {
			return nil, err
		}
		m.Content = append(m.Content, key(x.key), elems)
	}
	if n.rows != nil {
		m.Style = 0
		rows, err := n.rows.node()
		if err != nil {
			return nil, err
		}
		m.Content = append(m.Content, key("rows"), rows)
	}
	return m, nil
}

////////////////////////////////////////////////////////////////////////////////
// common fields

// common are the fields of all elements. T is the element type returned by
// the setters, so that they can be chained.
type common[T any] struct {
	n    *node
	self T
}

func (c common[T]) base() *node { return c.n }

func (c common[T]) set(k string, v any) T {
	c.n.fields.set(k, v)
	return c.self
}

// Set sets any field of the element (the fields of YAML elements). The
// value is a string, a number, a bool, an Expr, a Point, a structured
// value (Stroke, Fill, ...), an element, nil, or a slice or map of those.
func (c common[T]) Set(key string, v any) T { return c.set(key, v) }

// Name returns the name of the element.
func (c common[T]) Name() string { return c.n.name }

// Anchor returns the point of an anchor of the element (e.g. "ne", "c",
// "centroid", "@30"); without anchor the reference point of the element.
// The element must have a name.
func (c common[T]) Anchor(anchor ...string) Point {
	if len(anchor) == 0 || anchor[0] == "" {
		return Ref(c.n.name)
	}
	return Ref(c.n.name, strings.TrimPrefix(anchor[0], "."))
}

// Clip returns the clip mode point of the element (name.*) for lines.
func (c common[T]) Clip() Point { return Ref(c.n.name).Clip() }

// At sets the position: the anchor of the element (see With) is put onto
// the point.
func (c common[T]) At(p Point) T { return c.set(FieldAt, p) }

// With sets the anchor of the element put onto the point given by At
// (default: the centroid).
func (c common[T]) With(anchor any) T {
	if s, ok := anchor.(string); ok {
		anchor = strings.TrimPrefix(s, ".")
	}
	return c.set(FieldAnchor, anchor)
}

// Rotate sets the rotation in degrees (counterclockwise).
func (c common[T]) Rotate(deg any) T { return c.set(FieldRotate, deg) }

// Scale sets the scale factor.
func (c common[T]) Scale(f any) T { return c.set(FieldScale, f) }

// Upright keeps the orientation of the element relative to the canvas.
func (c common[T]) Upright(v ...any) T { return c.set(FieldUpright, flag(v)) }

// Compass sets the orientation of the compass anchors: rotated or fixed.
func (c common[T]) Compass(mode any) T { return c.set(FieldCompass, mode) }

// Style sets the style (or several styles) of the element.
func (c common[T]) Style(names ...string) T {
	if len(names) == 1 {
		return c.set(FieldStyle, names[0])
	}
	return c.set(FieldStyle, names)
}

// Opacity sets the opacity (0..1).
func (c common[T]) Opacity(o any) T { return c.set(FieldOpacity, o) }

// Blur draws the element blurred: the radius of the blur.
func (c common[T]) Blur(v any) T { return c.set(FieldBlur, v) }

// Magnify makes a shape a lens showing the picture below it enlarged: a
// factor (Percent(250), 2.5) or the settings (map with factor, distortion
// and source).
func (c common[T]) Magnify(v any) T { return c.set(FieldMagnify, v) }

// Crop cuts the drawing of the element: a distance or a CropSpec.
func (c common[T]) Crop(v any) T { return c.set(FieldCrop, v) }

// Fade fades the element: opacities or a FadeSpec.
func (c common[T]) Fade(v ...any) T {
	if len(v) == 1 {
		return c.set(FieldFade, v[0])
	}
	return c.set(FieldFade, v)
}

// Project projects the element onto a sphere, cylinder or cone: a shape
// name or a ProjectSpec.
func (c common[T]) Project(v any) T { return c.set(FieldProject, v) }

// Warp lays the element over a path (a WarpSpec).
func (c common[T]) Warp(v any) T { return c.set(FieldWarp, v) }

// Pull pulls anchors of the element (PullSpecs).
func (c common[T]) Pull(v ...any) T { return c.set(FieldPull, v) }

// Skew skews the element by two angles.
func (c common[T]) Skew(x, y any) T { return c.set(FieldSkew, []any{x, y}) }

// Flip mirrors the element at an axis through its center: "horizontal",
// "vertical", "diagonal", "antidiagonal" or the angle of the axis.
func (c common[T]) Flip(axis any) T { return c.set(FieldFlip, axis) }

// OmitFlip lists the gradients not mirrored with Flip: fill, stroke, text,
// fade and blur.
func (c common[T]) OmitFlip(paints ...string) T {
	if len(paints) == 1 {
		return c.set(FieldOmitFlip, paints[0])
	}
	return c.set(FieldOmitFlip, paints)
}

// Sector restricts the element to a sector (a SectorSpec).
func (c common[T]) Sector(v any) T { return c.set(FieldSector, v) }

// WarpTexts sets how texts are deformed: chars, outline or keep.
func (c common[T]) WarpTexts(v any) T { return c.set(FieldWarpTexts, v) }

// Text sets the text: a string, an Expr or a TextSpec.
func (c common[T]) Text(v any) T { return c.set(FieldText, v) }

// Caption sets the caption: a string, an Expr or a TextSpec.
func (c common[T]) Caption(v any) T { return c.set(FieldCaption, v) }

// Labels sets further texts (strings, Exprs or TextSpecs).
func (c common[T]) Labels(v ...any) T { return c.set(FieldLabels, v) }

// If sets the condition of the element.
func (c common[T]) If(cond Expr) T { return c.set(FieldIf, cond) }

// Var defines a local variable of the element (and its content).
func (c common[T]) Var(name string, v any) T {
	vars, _ := c.n.fields.get(FieldVars).(fields)
	vars.set(name, v)
	return c.set(FieldVars, vars)
}

// Func defines a local function of the element (and its content).
func (c common[T]) Func(name string, params []string, body Expr) T {
	funcs, _ := c.n.fields.get(FieldFunctions).(fields)
	funcs.set(signature(name, params), body.src())
	return c.set(FieldFunctions, funcs)
}

// Layer sets the drawing layer (a number) or a Layer specification.
func (c common[T]) Layer(v any) T { return c.set(FieldLayer, v) }

// Above draws the element directly above the element given by name (path).
func (c common[T]) Above(ref string) T { return c.set(FieldAbove, ref) }

// Below draws the element directly below the element given by name (path).
func (c common[T]) Below(ref string) T { return c.set(FieldBelow, ref) }

// Use sets the element used by an element of type element (an expression
// referring to a parameter of type element).
func (c common[T]) Use(v any) T { return c.set(FieldUse, v) }

// Closed makes the element (a group or an instance) a closed ordering
// context.
func (c common[T]) Closed() T { return c.set(FieldGroup, "closed") }

// Open makes the element (a group or an instance) an open ordering context.
func (c common[T]) Open() T { return c.set(FieldGroup, "open") }

// AddStyles adds local styles to the element (typically a group or an
// instance): they are used by the element and its content.
func (c common[T]) AddStyles(styles ...StyleDef) T {
	f, _ := c.n.fields.get(FieldStyles).(fields)
	addStyles(&f, styles)
	return c.set(FieldStyles, f)
}

// Class sets the classes of the element: their styles (classes) apply,
// restyle ~class changes them.
func (c common[T]) Class(names ...string) T {
	if len(names) == 1 {
		return c.set(FieldClass, names[0])
	}
	return c.set(FieldClass, names)
}

// AddClasses adds local styles of classes to the element: they are used
// by the element and its content.
func (c common[T]) AddClasses(styles ...StyleDef) T {
	f, _ := c.n.fields.get(FieldClasses).(fields)
	addStyles(&f, styles)
	return c.set(FieldClasses, f)
}

// AddTypes adds local types to the element (typically a group or an
// instance): they are used by the element and its content.
func (c common[T]) AddTypes(types ...TypeSpec) T {
	f, _ := c.n.fields.get(FieldTypes).(fields)
	addTypes(&f, types)
	return c.set(FieldTypes, f)
}

// Restyle changes the look of a style or a type (key: its name) or of a
// nested element given by its path (key: .name.name...) for the nested
// elements of the element, also inside of instances. The settings are
// those of a style (NewStyle), without type.
func (c common[T]) Restyle(key string, settings *Style) T {
	f, _ := c.n.fields.get(FieldRestyle).(fields)
	f.set(key, settings)
	return c.set(FieldRestyle, f)
}

////////////////////////////////////////////////////////////////////////////////
// shapes

// shape are the fields of shapes: closed outlines with fill and stroke.
type shape[T any] struct {
	common[T]
}

// Size sets width and height (numbers or expressions), or with one value
// both.
func (s shape[T]) Size(v ...any) T {
	if len(v) == 1 {
		return s.set(FieldSize, v[0])
	}
	return s.set(FieldSize, v)
}

// Width sets the width.
func (s shape[T]) Width(w any) T { return s.set(FieldWidth, w) }

// Height sets the height.
func (s shape[T]) Height(h any) T { return s.set(FieldHeight, h) }

// Fill sets the fill: a color (string or Expr), "none" or a FillSpec.
func (s shape[T]) Fill(v any) T { return s.set(FieldFill, v) }

// Stroke sets the stroke: a shorthand like "2 dashed red", an Expr or a
// StrokeSpec.
func (s shape[T]) Stroke(v any) T { return s.set(FieldStroke, v) }

// Corners sets the corners: a size or CornerSpecs.
func (s shape[T]) Corners(v ...any) T {
	if len(v) == 1 {
		return s.set(FieldCorners, v[0])
	}
	return s.set(FieldCorners, v)
}

// Shadow enables the default shadow, or sets a ShadowSpec.
func (s shape[T]) Shadow(v ...any) T {
	if len(v) == 0 {
		return s.set(FieldShadow, true)
	}
	return s.set(FieldShadow, v[0])
}

// Glow enables the default glow, or sets a color or a GlowSpec.
func (s shape[T]) Glow(v ...any) T {
	if len(v) == 0 {
		return s.set(FieldGlow, true)
	}
	return s.set(FieldGlow, v[0])
}

// Around makes the element enclose the given elements or points.
func (s shape[T]) Around(p ...Point) T { return s.set(FieldAround, p) }

// Gap sets the distance for Around: a number or a GapSpec.
func (s shape[T]) Gap(v any) T { return s.set(FieldGap, v) }

// MinSize sets the minimal size for Around.
func (s shape[T]) MinSize(w, h any) T { return s.set(FieldMinSize, []any{w, h}) }

// Resizable sets whether the element is scaled with its context.
func (s shape[T]) Resizable(v ...any) T { return s.set(FieldResizable, flag(v)) }

// Warpable sets whether the element is warped and distorted with its
// context (warp, skew, pull).
func (s shape[T]) Warpable(v ...any) T { return s.set(FieldWarpable, flag(v)) }

////////////////////////////////////////////////////////////////////////////////
// generic element

var _ Element = (*Generic)(nil)

// Generic is an element of any type (a component, a type given by an
// expression, a style): it offers the setters of all element types.
type Generic struct {
	generic[*Generic]
}

// generic are the setters of Generic and Style: the setters of all element
// types.
type generic[T any] struct {
	shape[T]
}

func newGeneric(typ, name string) *Generic {
	e := &Generic{}
	e.n, e.self = newNode(typ, name), e
	return e
}

// Type sets the type.
func (e generic[T]) Type(typ string) T { return e.set(FieldType, typ) }

// Radius sets the radius.
func (e generic[T]) Radius(r any) T { return e.set(FieldRadius, r) }

// Sides sets the number of sides (polygons, stars).
func (e generic[T]) Sides(n any) T { return e.set(FieldSides, n) }

// From sets the start of a line, several starts for a branched line.
func (e generic[T]) From(p ...Point) T { return e.set(FieldFrom, points(p)) }

// To sets the end of a line, several ends for a branched line.
func (e generic[T]) To(p ...Point) T { return e.set(FieldTo, points(p)) }

// Junction sets the point where a branched line branches.
func (e generic[T]) Junction(p Point) T { return e.set(FieldJunction, p) }

// Via sets the via points of a line.
func (e generic[T]) Via(p ...Point) T { return e.set(FieldVia, p) }

// Arrow sets the line end symbols: "end", "start", "both", "none", a
// shorthand like "hollow diamond" or an ArrowSpec.
func (e generic[T]) Arrow(v any) T { return e.set(FieldArrow, v) }

// Param sets a parameter of a component instance.
func (e generic[T]) Param(name string, v any) T {
	e.n.params.set(name, v)
	return e.self
}

// Flow sets the flow direction of nested elements.
func (e generic[T]) Flow(dir any) T { return e.set(FieldFlow, dir) }

// FlowGap sets the distance of nested elements placed by flow.
func (e generic[T]) FlowGap(g any) T { return e.set(FieldFlowGap, g) }

// Cell sets the cell size of align and table.
func (e generic[T]) Cell(v any) T { return e.set(FieldCell, v) }

// CellAnchor sets the default anchor of the elements of align and table.
func (e generic[T]) CellAnchor(a any) T { return e.set(FieldCellAnchor, a) }

// Content returns the nested elements (for groups and styles of groups).
func (e generic[T]) Content() *Container {
	if e.n.content == nil {
		e.n.content = &Container{}
	}
	return e.n.content
}

// flag returns the value of a flag: true without argument.
func flag(v []any) any {
	if len(v) == 0 {
		return true
	}
	return v[0]
}

// optName returns the optional name of an element.
func optName(name []string) string {
	if len(name) == 0 {
		return ""
	}
	return name[0]
}

// NewElement returns an element without type: the type is given by its
// style, or inferred from its fields (line for from/to, table for rows,
// group for elements, else rect).
func NewElement(name ...string) *Generic { return newGeneric("", optName(name)) }

// NewTyped returns an element of the given type: an element type, a
// component, or a type given by an expression ("${shape}").
func NewTyped(typ string, name ...string) *Generic { return newGeneric(typ, optName(name)) }
