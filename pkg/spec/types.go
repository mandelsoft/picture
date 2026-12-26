// Package spec describes the YAML picture description format.
package spec

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/expr"
	"go.yaml.in/yaml/v3"
)

// Document is a complete picture description.
type Document struct {
	// Width and Height fix the canvas size. If omitted, the canvas is
	// computed from the bounding box of all elements plus Margin.
	Width  *float64 `yaml:"width"`
	Height *float64 `yaml:"height"`
	Margin *float64 `yaml:"margin"`
	// Background is a color for the whole canvas.
	Background string `yaml:"background"`
	// Flow is the direction used to place elements without an explicit
	// position (right, left, up, down); default right.
	Flow string `yaml:"flow"`
	// Gap is the distance between elements placed by flow.
	Gap *float64 `yaml:"gap"`

	// Defaults apply to all shapes and lines (text elements only take
	// the text settings).
	Defaults *Element `yaml:"defaults"`
	// Styles are named sets of element settings. A style named like an
	// element type is applied to all elements of this type.
	Styles map[string]*Element `yaml:"styles"`
	// Fonts maps font family names to font files.
	Fonts map[string]*FontSpec `yaml:"fonts"`
	// SystemFonts enables the lookup of fonts in the font directories
	// of the operating system.
	SystemFonts *bool `yaml:"systemFonts"`
	// FontDirs are additional directories searched for fonts.
	FontDirs []string `yaml:"fontDirs"`
	// FontCheck embeds a script into the SVG that reports texts whose
	// rendered size differs from the computed size.
	FontCheck bool `yaml:"fontCheck"`

	// Include are descriptions whose definitions (variables, functions,
	// styles, components and fonts) are used by this description: names of
	// the library or files relative to the description. They are resolved
	// when parsing.
	Include StringList `yaml:"include"`

	// Components are parameterized graphics usable as element types.
	Components map[string]*Component `yaml:"components"`
	// StyleScope is the default style scope of components: static
	// (default) or dynamic.
	StyleScope string `yaml:"styleScope"`

	// env holds the variables and functions of the document.
	env *expr.Env
	// Elements are the elements of the drawing.
	Elements []*Element `yaml:"elements"`
}

// Element describes a shape, a line, a text or a point.
type Element struct {
	Name  string    `yaml:"name"`
	Type  string    `yaml:"type"`
	Style StyleRefs `yaml:"style"`

	// geometry
	Width      *float64 `yaml:"width"`
	Height     *float64 `yaml:"height"`
	Size       *Size    `yaml:"size"`
	Radius     *float64 `yaml:"radius"`
	Sides      *int     `yaml:"sides"`
	StartAngle *float64 `yaml:"startAngle"`
	Inner      *float64 `yaml:"inner"`
	Apex       *float64 `yaml:"apex"`
	Points     []Vec2   `yaml:"points"`
	// Smooth draws the outline of a polygonal shape (polygon, star,
	// triangle, ...) as closed spline through its vertices.
	Smooth *bool `yaml:"smooth"`
	// Sector cuts the shape to the sector between two angles seen from its
	// center (pie slices of circles and ellipses, or of any other shape).
	Sector *Sector `yaml:"sector"`
	// OpenEdges are the edges of a polygonal shape without stroke (the fill is
	// kept): compass directions (the edges facing them) or edge numbers
	// (edge i from vertex i to vertex i+1).
	OpenEdges StringList `yaml:"openEdges"`
	// Path is the outline of a path element: SVG like path data (M, L, H, V,
	// C, S, Q, T, A and Z, upper case absolute, lower case relative) in user
	// coordinates (y up), centered like the points of a polygon.
	// A list of segments is possible, too: each a string ("L 10 20") or a list
	// ([L, 10, 20]).
	Path PathData `yaml:"path"`
	// Src is the image of an image element: a file (relative to the working
	// directory) or a data URI. Without size it has its natural size (one
	// unit per pixel), with width or height only it keeps the aspect ratio.
	Src string `yaml:"src"`
	// Fit is the placement of an image in its box: contain (default, keep
	// the aspect ratio), cover (keep the aspect ratio, clipped) or fill
	// (stretched).
	Fit string `yaml:"fit"`

	// placement
	At     *Point   `yaml:"at"`
	Anchor string   `yaml:"anchor"`
	Rotate *float64 `yaml:"rotate"`
	// Upright keeps the orientation of the element relative to the canvas:
	// rotations of enclosing groups and instances only move its position.
	Upright *bool `yaml:"upright"`
	// Resizable selects whether the element is scaled with enclosing groups
	// and instances. Not resizable elements keep their size relative to the
	// canvas, scalings only move their position (default: false for text
	// elements, true for others).
	Resizable *bool `yaml:"resizable"`
	// ScaleTexts makes the text elements of a group or component instance
	// resizable (default for texts without resizable: false).
	ScaleTexts *bool `yaml:"scaleTexts"`
	// Compass selects the orientation of the compass anchors (n, ne, …,
	// also @angle) of a rotated element: rotated (default, they rotate with
	// the element) or fixed (directions of the enclosing coordinate system).
	Compass string `yaml:"compass"`
	// Scale scales shapes and instances of components (including strokes).
	Scale *float64 `yaml:"scale"`

	// Params are the parameters for an instance of a component.
	Params map[string]yaml.Node `yaml:"params"`

	// Elements are the elements of a group (type group).
	Elements []*Element `yaml:"elements"`
	// Children are the child nodes of a node of a tree (type tree): elements,
	// again with children.
	Children []*Element `yaml:"children"`
	// Edges are, for trees, the line specification (type, style, stroke,
	// arrow, route, ...) of the edges from a node to its children (a
	// mapping), for graphs the list of their edges (lines between nodes).
	Edges *Edges `yaml:"edges"`
	// Nodes are the nodes of a graph.
	Nodes []*Element `yaml:"nodes"`
	// EdgeDefaults are the defaults of the edges of a graph.
	EdgeDefaults *Element `yaml:"edgeDefaults"`
	// Bend is the position of the cross bar of a manhattan route over two
	// corners (z and u forms): the length of its first segment, a number or
	// a percentage of the distance of the ends in the direction of the
	// first segment (default 50%).
	Bend string `yaml:"bend"`
	// Loop is the loop of a line from an element to itself (from: a.*, to:
	// a.*): its position at the element (a compass direction, default n)
	// and its radius.
	Loop *Loop `yaml:"loop"`
	// MinLength is the minimal length of an edge of a graph: the distance of
	// the outlines of the nodes it connects.
	MinLength *float64 `yaml:"minLength"`
	// Block draws a line as a block arrow of this width: a filled outline
	// around the line with wide heads (the arrow heads: size is the length,
	// width the width; notch notches a line end, none ends it flat).
	Block *float64 `yaml:"block"`
	// Lanes are the lanes of a line: lines (stroke, arrow, style, ...)
	// drawn in parallel to the line, listed from its left to its right (in
	// the direction of the line; for a line to the east from top to bottom).
	// The ends of each lane are clipped at the outlines separately.
	Lanes []*Element `yaml:"lanes"`
	// LaneGap is the distance of lanes (default 6), at a lane the distance
	// to the previous lane.
	LaneGap *float64 `yaml:"laneGap"`
	// Reverse reverses the direction of a lane.
	Reverse *bool `yaml:"reverse"`
	// Members are the members of a group of a graph: names of nodes and
	// groups.
	Members []string `yaml:"members"`
	// EdgeLength is the ideal length of the edges of a graph (type graph).
	EdgeLength *float64 `yaml:"edgeLength"`
	// Avoid are elements (outside of a graph) whose areas the free nodes of
	// a graph do not overlap.
	Avoid []*Point `yaml:"avoid"`
	// Groups are groups of nodes of a graph, laid out close together: frame
	// elements whose around lists the members (drawn behind the nodes).
	Groups []*Element `yaml:"groups"`
	// GroupEdges is the mode of edges between nodes of different groups of a
	// graph: direct (default) or split (an edge to the frame of the group and
	// edges from there to the nodes).
	GroupEdges string `yaml:"groupEdges"`
	// GroupLayout is the layout of the groups of a graph: joint (default, all
	// nodes are laid out together) or nested (the groups are laid out
	// recursively as nodes of the enclosing groups).
	GroupLayout string `yaml:"groupLayout"`
	// Collapsed closes groups of a graph (on a graph: true for all groups or
	// the list of the names of the closed groups; on a group: true). A
	// closed group is shown as a node instead of its members.
	Collapsed *Collapse `yaml:"collapsed"`
	// GroupDefaults are the defaults of the groups of a graph (like a style).
	GroupDefaults *Element `yaml:"groupDefaults"`
	// GroupLinks are the settings of the parts of split edges between the
	// frames of groups (groupEdges: split), for example a double line.
	GroupLinks *Element `yaml:"groupLinks"`
	// LinkCounts annotates the shared parts of split edges with the number
	// of the edges they connect, for each direction at its start.
	LinkCounts *bool `yaml:"linkCounts"`
	// Anchors are additional named anchors of a group, given as points
	// relative to its elements.
	Anchors map[string]*Point `yaml:"anchors"`
	// Flow is the flow direction of the elements of a group.
	Flow string `yaml:"flow"`
	// FlowGap is the distance between the elements of a group placed by
	// flow (default: the gap of the enclosing context).
	FlowGap *float64 `yaml:"flowGap"`
	// Rows are the cells of a table (nil for empty cells).
	Rows [][]*Element `yaml:"rows"`
	// Cell is the size of the cells of align and table: pack (default),
	// max, min, avg or a function on the list of the sizes.
	Cell *Cell `yaml:"cell"`
	// CellAnchor is the default anchor of the elements of a table: their
	// position in the cell (default c).
	CellAnchor string `yaml:"cellAnchor"`

	// appearance
	Corners Corners  `yaml:"corners"`
	Stroke  *Stroke  `yaml:"stroke"`
	Fill    *Fill    `yaml:"fill"`
	Shadow  *Shadow  `yaml:"shadow"`
	Opacity *float64 `yaml:"opacity"`
	Text    *Text    `yaml:"text"`
	// Caption is a text outside of the element, by default below its
	// bounding box.
	Caption *Text `yaml:"caption"`
	// Labels are further texts placed like text (for lines e.g. at start
	// and end).
	Labels []*Text `yaml:"labels"`

	// Styles are named styles for this element and its nested elements
	// (groups, component instances). They hide styles of the same name of
	// enclosing scopes.
	Styles map[string]*Element `yaml:"styles"`

	// Origin is the source of the element (set by the parser).
	Origin *Origin `yaml:"-"`

	// lines
	From  *Point   `yaml:"from"`
	To    *Point   `yaml:"to"`
	Via   []*Point `yaml:"via"`
	Arrow *Arrows  `yaml:"arrow"`
	// Route is the routing of a line through its points: straight (default),
	// manhattan (horizontal and vertical segments, leaving and entering
	// elements in the direction of their anchors) or curved (a smooth curve,
	// also in the direction of the anchors).
	Route string `yaml:"route"`
	// Closed closes a line: the line chain (or the curve) returns to its
	// start and can be filled.
	Closed *bool `yaml:"closed"`

	// Around makes the element enclose the given elements or points
	// (with distance Gap): position and size (or scale) are computed.
	Around []*Point `yaml:"around"`
	// Gap is the distance for around, and the distance of the elements of
	// align and table.
	Gap *Gap `yaml:"gap"`
	// MinSize, MinWidth and MinHeight are the minimal outer size of an
	// element placed by around (MinWidth and MinHeight override MinSize).
	MinSize   *Size    `yaml:"minSize"`
	MinWidth  *float64 `yaml:"minWidth"`
	MinHeight *float64 `yaml:"minHeight"`

	// drawing order
	Layer *Layer `yaml:"layer"`
	Above string `yaml:"above"`
	Below string `yaml:"below"`
	// Group is open or closed: the elements of an open component instance
	// are ordered together with the elements around it.
	Group string `yaml:"group"`
}

// Layer is the drawing layer of an element in its ordering context
// (default 0, higher layers are drawn later, i.e. on top). Parent sets
// the layer in the context enclosing the component instance.
type Layer struct {
	Value  *float64 `yaml:"value"`
	Parent *float64 `yaml:"parent"`
}

func (l *Layer) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		var f float64
		if err := decodeScalar(n, &f); err != nil {
			return err
		}
		l.Value = &f
		return nil
	}
	type plain Layer
	return decodeStrict(n, (*plain)(l))
}

// Parse parses a YAML picture description. Before decoding, the
// variables and functions are defined and the expressions are evaluated,
// except for the components, which are processed for every instance.
func Parse(data []byte) (*Document, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, yamlError(err)
	}
	if root.Kind == 0 || len(root.Content) == 0 {
		return &Document{env: expr.NewEnv(nil)}, nil
	}
	return ParseNode(root.Content[0])
}

// ParseNode reads a picture description given as YAML node (the mapping of
// the document), for example produced by another input format.
func ParseNode(m *yaml.Node) (*Document, error) {
	return ParseNodeIn(m, "")
}

// ParseNodeIn reads a picture description given as YAML node, resolving
// included files relative to dir ("" for the working directory).
func ParseNodeIn(m *yaml.Node, dir string) (*Document, error) {
	doc := &Document{env: expr.NewEnv(nil)}
	if m == nil || (m.Kind == yaml.ScalarNode && m.ShortTag() == "!!null") {
		return doc, nil
	}
	if m.Kind != yaml.MappingNode {
		return nil, errorf(m, "the picture description must be a mapping")
	}
	m, sources, err := resolveIncludes(m, dir, nil)
	if err != nil {
		return nil, err
	}
	doc.Include = nil
	m, err = defineScope(m, doc.env)
	if err != nil {
		return nil, err
	}
	c := *m
	c.Content = nil
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		if k.Value != "components" {
			if k.Value == "elements" && v.Kind == yaml.SequenceNode {
				v, err = processElements(v, doc.env)
			} else {
				v, err = process(v, doc.env)
			}
			if err != nil {
				return nil, err
			}
		}
		c.Content = append(c.Content, k, v)
	}
	if err := decodeNode(&c, doc); err != nil {
		return nil, err
	}
	annotate(mapGet(&c, "elements"), doc.Elements)
	if defs := mapGet(&c, "components"); defs != nil && defs.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(defs.Content); i += 2 {
			if name := defs.Content[i].Value; IsElementType(name) {
				return nil, Errorf(PosOf(defs.Content[i]), "component %q: the name is a built-in element type, use another name", name)
			}
			if d := doc.Components[defs.Content[i].Value]; d != nil {
				d.Pos = PosOf(defs.Content[i])
				d.Source = sources[defs.Content[i].Value]
			}
		}
	}
	return doc, nil
}

////////////////////////////////////////////////////////////////////////////////

// StringList is a single string or a list of strings.
type StringList []string

func (l *StringList) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		*l = StringList{n.Value}
		return nil
	}
	var v []string
	if err := n.Decode(&v); err != nil {
		return err
	}
	*l = v
	return nil
}

// Vec2 is a pair of numbers given as [x, y] or {x: .., y: ..}.
type Vec2 struct {
	X float64 `yaml:"x"`
	Y float64 `yaml:"y"`
}

func (v *Vec2) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.SequenceNode:
		var l []float64
		for _, e := range n.Content {
			if err := scalarError(e, reflect.TypeOf(0.0), ""); err != nil {
				return err
			}
		}
		if err := n.Decode(&l); err != nil {
			return err
		}
		if len(l) != 2 {
			return Errorf(PosOf(n), "exactly two values required")
		}
		v.X, v.Y = l[0], l[1]
		return nil
	case yaml.MappingNode:
		type plain Vec2
		return decodeStrict(n, (*plain)(v))
	default:
		return Errorf(PosOf(n), "pair [x, y] expected")
	}
}

// Size is a width/height pair; a single number sets both.
type Size struct {
	W, H float64
}

func (s *Size) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		var f float64
		if err := decodeScalar(n, &f); err != nil {
			return err
		}
		s.W, s.H = f, f
		return nil
	}
	var v Vec2
	if err := v.UnmarshalYAML(n); err != nil {
		return err
	}
	s.W, s.H = v.X, v.Y
	return nil
}

// CornerSpec selects vertices and how they are modified.
type CornerSpec struct {
	// Which lists the affected vertices: all, vertex numbers (1, 2, ..
	// or v1, v2, ..) or compass names (ne, sw, n, ...) selecting the
	// vertex closest to this direction. Default: all.
	Which StringList `yaml:"which"`
	// Size is the distance from the vertex along the edges.
	Size CornerSize `yaml:"size"`
	// Style is cut (default) or round.
	Style string `yaml:"style"`
}

// Length is an absolute length or a fraction of a reference length.
type Length struct {
	Value    float64
	Relative bool
}

// Abs returns the absolute length for the given reference length.
func (l Length) Abs(ref float64) float64 {
	if l.Relative {
		return l.Value * ref
	}
	return l.Value
}

// ParseLength parses an absolute (10) or relative (25%) length.
func ParseLength(s string) (Length, error) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "%") {
		v, err := strconv.ParseFloat(strings.TrimSpace(s[:len(s)-1]), 64)
		if err != nil {
			return Length{}, fmt.Errorf("invalid length %q", s)
		}
		return Length{Value: v / 100, Relative: true}, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return Length{}, fmt.Errorf("invalid length %q", s)
	}
	return Length{Value: v}, nil
}

func (l *Length) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.ScalarNode {
		return Errorf(PosOf(n), "length expected")
	}
	v, err := ParseLength(n.Value)
	if err != nil {
		return Errorf(PosOf(n), "%w", err)
	}
	*l = v
	return nil
}

// CornerSize gives the distances from a vertex along the edge before and
// after the vertex (in vertex order). A single value applies to both edges,
// two values are given as [before, after] or {before: .., after: ..}.
// Relative values (25%) refer to the length of the respective edge.
type CornerSize struct {
	Before Length `yaml:"before"`
	After  Length `yaml:"after"`
}

func (c *CornerSize) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		var l Length
		if err := l.UnmarshalYAML(n); err != nil {
			return err
		}
		c.Before, c.After = l, l
		return nil
	case yaml.SequenceNode:
		if len(n.Content) != 2 {
			return Errorf(PosOf(n), "corner size: two values [before, after] expected")
		}
		if err := c.Before.UnmarshalYAML(n.Content[0]); err != nil {
			return err
		}
		return c.After.UnmarshalYAML(n.Content[1])
	default:
		type plain CornerSize
		return decodeStrict(n, (*plain)(c))
	}
}

// Corners is a list of corner specifications. A single size cuts all
// corners, a single mapping is one specification.
type Corners []CornerSpec

func (c *Corners) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		var s CornerSize
		if err := s.UnmarshalYAML(n); err != nil {
			return err
		}
		*c = Corners{{Size: s}}
	case yaml.MappingNode:
		var s CornerSpec
		if err := decodeStrict(n, &s); err != nil {
			return err
		}
		*c = Corners{s}
	case yaml.SequenceNode:
		var l Corners
		for _, e := range n.Content {
			var s CornerSpec
			if err := decodeStrict(e, &s); err != nil {
				return err
			}
			l = append(l, s)
		}
		*c = l
	default:
		return Errorf(PosOf(n), "invalid corner specification")
	}
	return nil
}

// Dash is a named dash style or an explicit dash array.
type Dash struct {
	Name    string
	Pattern []float64
}

func (d *Dash) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		d.Name = n.Value
		return nil
	}
	return n.Decode(&d.Pattern)
}

// Stroke describes outlines and lines. The shorthand string form
// lists a width, a dash style and a color in any order: "2 dashed red".
type Stroke struct {
	Color   string   `yaml:"color"`
	Width   *float64 `yaml:"width"`
	Opacity *float64 `yaml:"opacity"`
	Dash    *Dash    `yaml:"dash"`
	Cap     string   `yaml:"cap"`
	Join    string   `yaml:"join"`
	// Align places the stroke of closed shapes: center (default, centered on
	// the outline), inner (inside of the outline, the outer size of the
	// shape is not changed) or outer (around the outline).
	Align string `yaml:"align"`
	// Pattern, Bitmap, Background, Scale and Gradient paint the stroke like a
	// fill (see Fill), Color is the foreground of patterns.
	Pattern    string    `yaml:"pattern"`
	Bitmap     []string  `yaml:"bitmap"`
	Background string    `yaml:"background"`
	Scale      *float64  `yaml:"scale"`
	Gradient   *Gradient `yaml:"gradient"`
	// Lines draws the stroke as parallel lines: a number of lines of the
	// stroke width (2: double, 3: triple) or the list of their widths as
	// factors of the stroke width (for example [3, 1]: a thick and a thin
	// line). Spacing is the distance of the edges of adjacent lines
	// (default 2 times the width).
	Lines   *Lines   `yaml:"lines"`
	Spacing *float64 `yaml:"spacing"`
}

// multiLines are the names of multiple lines in stroke shorthands.
var multiLines = map[string][]float64{"single": {1}, "double": {1, 1}, "triple": {1, 1, 1},
	"thickthin": {3, 1}, "thinthick": {1, 3}, "thinthickthin": {1, 3, 1}}

func (s *Stroke) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		for _, tok := range splitTokens(n.Value) {
			if f, err := strconv.ParseFloat(tok, 64); err == nil {
				s.Width = &f
			} else if IsStrokeAlign(tok) {
				s.Align = strings.ToLower(tok)
			} else if k, ok := multiLines[strings.ToLower(tok)]; ok {
				s.Lines = &Lines{Widths: k}
			} else if IsDashName(tok) {
				s.Dash = &Dash{Name: tok}
			} else {
				s.Color = tok
			}
		}
		return nil
	}
	type plain Stroke
	return decodeStrict(n, (*plain)(s))
}

// Fill describes the interior of a shape: a color, a pattern or a gradient.
// The shorthand string form is just a color (or none).
type Fill struct {
	None    *bool    `yaml:"none"`
	Color   string   `yaml:"color"`
	Opacity *float64 `yaml:"opacity"`
	// Pattern is a named pattern (see the pattern list); Color is its
	// foreground and Background its background color.
	Pattern    string    `yaml:"pattern"`
	Bitmap     []string  `yaml:"bitmap"`
	Background string    `yaml:"background"`
	Scale      *float64  `yaml:"scale"`
	Gradient   *Gradient `yaml:"gradient"`
}

func (f *Fill) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		none := strings.EqualFold(strings.TrimSpace(n.Value), "none")
		f.None = &none
		if !none {
			f.Color = n.Value
		}
		return nil
	}
	type plain Fill
	return decodeStrict(n, (*plain)(f))
}

// Gradient is a linear or radial color gradient. A plain list is
// a list of stops for a linear gradient.
// Gradient is a color gradient: linear (default), radial or conic.
type Gradient struct {
	// Type is linear, radial or conic (a circular gradient around the center,
	// starting in direction angle, counterclockwise).
	Type  string  `yaml:"type"`
	Angle float64 `yaml:"angle"`
	Stops []Stop  `yaml:"stops"`
	// Steps divides the gradient into bands of plain colors: a number (at
	// least 2) or true for one band per stop.
	Steps *Steps `yaml:"steps"`
	// Blend is the fraction of each step used for a smooth transition into
	// the next one (0: plain bands, default; 1: no plain parts).
	Blend *float64 `yaml:"blend"`
	// Cyclic returns to the first color at the end of the gradient.
	Cyclic *bool    `yaml:"cyclic"`
	Center *Vec2    `yaml:"center"`
	Radius *float64 `yaml:"radius"`
	Focus  *Vec2    `yaml:"focus"`
}

func (g *Gradient) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.SequenceNode {
		return n.Decode(&g.Stops)
	}
	type plain Gradient
	return decodeStrict(n, (*plain)(g))
}

// Stop is a gradient stop. The shorthand string form is "color [offset]",
// for example "red 30%".
type Stop struct {
	Offset *float64 `yaml:"offset"`
	// Angle is the position of a stop of a conic gradient in degrees
	// (relative to the start angle), instead of offset.
	Angle   *float64 `yaml:"angle"`
	Color   string   `yaml:"color"`
	Opacity *float64 `yaml:"opacity"`
}

func (s *Stop) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		v := strings.TrimSpace(n.Value)
		s.Color = v
		if i := strings.LastIndex(v, " "); i > 0 {
			if o, err := ParseOffset(v[i+1:]); err == nil {
				s.Color = strings.TrimSpace(v[:i])
				s.Offset = &o
			}
		}
		return nil
	}
	type plain Stop
	return decodeStrict(n, (*plain)(s))
}

// ParseOffset parses a fraction given as number (0.3) or percentage (30%).
func ParseOffset(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "%") {
		v, err := strconv.ParseFloat(s[:len(s)-1], 64)
		return v / 100, err
	}
	return strconv.ParseFloat(s, 64)
}

// Shadow is a drop shadow; true enables the default shadow.
type Shadow struct {
	Enabled *bool    `yaml:"enabled"`
	DX      *float64 `yaml:"dx"`
	DY      *float64 `yaml:"dy"`
	Blur    *float64 `yaml:"blur"`
	Color   string   `yaml:"color"`
	Opacity *float64 `yaml:"opacity"`
}

func (s *Shadow) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		var b bool
		if err := decodeScalar(n, &b); err != nil {
			return err
		}
		s.Enabled = &b
		return nil
	}
	type plain Shadow
	return decodeStrict(n, (*plain)(s))
}

// IsEnabled reports whether a shadow should be drawn.
func (s *Shadow) IsEnabled() bool {
	return s != nil && (s.Enabled == nil || *s.Enabled)
}

// Text is a label or the content of a text element. The shorthand string
// form is the text itself.
type Text struct {
	Value string `yaml:"value"`
	// Style is a named style whose text settings are used as base of these
	// settings (for captions and texts of elements).
	Style     string   `yaml:"style"`
	Font      string   `yaml:"font"`
	Size      *float64 `yaml:"size"`
	Color     string   `yaml:"color"`
	Bold      *bool    `yaml:"bold"`
	Italic    *bool    `yaml:"italic"`
	Underline *bool    `yaml:"underline"`
	// LineHeight is the line distance as factor of the font size (default 1.2).
	LineHeight *float64 `yaml:"lineHeight"`
	// Scale stretches the text: a single factor or [sx, sy].
	Scale *Size `yaml:"scale"`
	// Align aligns the lines of the text block: left, center or right.
	Align string `yaml:"align"`
	// Markup enables the inline formatting of the value: **bold**, *italic*,
	// __underline__, ^{superscript}, _{subscript} and [text]{settings} with
	// text settings or a named style; a backslash escapes the next character.
	Markup *bool `yaml:"markup"`
	// Script makes a part of a text given as list a superscript (super) or
	// subscript (sub).
	Script string `yaml:"script"`
	// Element is an element used as label instead of a text: it is placed
	// like a text box of its size (position, anchor, offset, rotate,
	// upright; at lines side, along and gap).
	Element *Element `yaml:"element"`
	// VAlign aligns the parts of a line with markup vertically: baseline
	// (default), top, middle or bottom of the line.
	VAlign string `yaml:"valign"`

	// Position is the anchor of the element the text is attached to
	// (shapes: center, n, ne, @30, ...; lines: start, mid, end, 30%).
	Position string `yaml:"position"`
	// Anchor is the point of the text box put onto the position
	// (center, n, ne, ...).
	Anchor string `yaml:"anchor"`
	// Inside places a caption inside the bounding box of its element at
	// its position (elements with around make room for it).
	Inside *bool `yaml:"inside"`
	// Orient is the orientation of a caption: horizontal (default), side
	// (turned by 90 degrees at the left and right side) or tangent (along
	// the tangent of the outline at its position).
	Orient string `yaml:"orient"`
	Offset *Vec2  `yaml:"offset"`
	// Rotate rotates the text relative to the element.
	Rotate *float64 `yaml:"rotate"`
	// Upright keeps the text horizontal for rotated elements.
	Upright *bool `yaml:"upright"`
	// Gap is the distance of a caption from the element's bounding box
	// (default 4) or of a line text from the line (default 2).
	Gap *float64 `yaml:"gap"`
	// Side places a text of a line above (default), below or centered on
	// the line.
	Side string `yaml:"side"`
	// Along rotates a text of a line in the direction of the line (turned
	// to stay readable).
	Along *bool `yaml:"along"`
	// Fit forces the rendered text lines to the computed width, even if
	// the viewer uses another font (glyphs are stretched or compressed).
	Fit *bool `yaml:"fit"`
	// Wrap wraps the lines of the text at spaces: a number is the maximal
	// width of the lines, true the width of the element (inside its
	// padding).
	Wrap *Wrap `yaml:"wrap"`

	// Background fills the text box.
	Background string `yaml:"background"`
	// Border draws a frame around the text box.
	Border *Stroke `yaml:"border"`
	// Padding is the distance between text and box border.
	Padding *float64 `yaml:"padding"`
	// Radius rounds the corners of the text box.
	Radius  *float64 `yaml:"radius"`
	Opacity *float64 `yaml:"opacity"`
}

// Sector is a sector of a shape: the angles (degrees, counterclockwise, 0
// is east) seen from the center, an anchor of the shape (default: the
// center of its box). Inner cuts out the inner part (a ring segment):
// the fraction of the distance from the center to the outline.
type Sector struct {
	From   float64  `yaml:"from"`
	To     float64  `yaml:"to"`
	Center string   `yaml:"center"`
	Inner  *float64 `yaml:"inner"`
}

// Wrap is the wrapping of a text: a width, or Auto for the width of the
// element.
type Wrap struct {
	Width float64
	Auto  bool
}

func (w *Wrap) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		var b bool
		if err := n.Decode(&b); err == nil {
			w.Auto = b
			return nil
		}
		var f float64
		if err := n.Decode(&f); err == nil && f > 0 {
			w.Width = f
			return nil
		}
	}
	return Errorf(PosOf(n), "wrap: a positive width or a boolean expected")
}

// MarshalYAML writes the width or the flag.
func (w Wrap) MarshalYAML() (any, error) {
	if w.Width > 0 {
		return w.Width, nil
	}
	return w.Auto, nil
}

func (t *Text) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		t.Value = n.Value
		return nil
	case yaml.SequenceNode:
		// a list of parts
		s, err := partsMarkup(n)
		if err != nil {
			return err
		}
		t.Value, t.Markup = s, ptrTo(true)
		return nil
	}
	type plain Text
	if v := mapValue(n, "value"); v != nil && v.Kind == yaml.SequenceNode {
		s, err := partsMarkup(v)
		if err != nil {
			return err
		}
		c := *n
		c.Content = append([]*yaml.Node(nil), n.Content...)
		for i := 0; i+1 < len(c.Content); i += 2 {
			if c.Content[i].Value == "value" {
				c.Content[i+1] = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s, Line: v.Line, Column: v.Column}
			}
		}
		if err := decodeStrict(&c, (*plain)(t)); err != nil {
			return err
		}
		if t.Markup == nil {
			t.Markup = ptrTo(true)
		}
		return nil
	}
	return decodeStrict(n, (*plain)(t))
}

// HeadTypes are the built-in line end symbols.
var HeadTypes = []string{
	"arrow", "triangle", "stealth", "vee", "open", "half", "half-left", "half-right", "diamond", "circle",
	"square", "dot", "bar", "tee", "cross", "crow", "fork", "notch", "none",
}

// IsHeadType reports whether s is a built-in line end symbol.
func IsHeadType(s string) bool {
	s = strings.ToLower(s)
	for _, t := range HeadTypes {
		if t == s {
			return true
		}
	}
	return false
}

// Head is the symbol at the start or end of a line: a built-in type or any
// element (including instances of components). The shorthand string form
// is "[fill] type", for example "circle", "hollow diamond", "white square".
type Head struct {
	Type string `yaml:"type"`
	// Fill is empty (filled with the line color), none/hollow or a color.
	Fill string `yaml:"fill"`
	// Color replaces the line color for the symbol.
	Color string   `yaml:"color"`
	Size  *float64 `yaml:"size"`
	Width *float64 `yaml:"width"`

	// Hotspot is the point of the symbol put onto the line end: an anchor
	// of the symbol, optionally with vectors added, given for a horizontal
	// line ending on the right (n: the symbol is below the line). Default:
	// the tip of arrow heads, the center of other symbols.
	Hotspot string `yaml:"hotspot"`
	// Clip ends the line at the border of the symbol instead of the
	// hotspot (default: true for closed symbols and elements).
	Clip *bool `yaml:"clip"`
	// Upright keeps the orientation of the symbol on the canvas: it is not
	// rotated in line direction, but drawn as for a horizontal line ending
	// on the right. The hotspot is given for this orientation.
	Upright *bool `yaml:"upright"`

	// Element is a custom symbol. It is rotated in line direction.
	Element *Element `yaml:"element"`
	// Anchor is the former name of Hotspot.
	Anchor string   `yaml:"anchor"`
	Rotate *float64 `yaml:"rotate"`
}

func (h *Head) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		for _, tok := range splitTokens(n.Value) {
			switch l := strings.ToLower(tok); {
			case IsHeadType(l):
				h.Type = l
			case l == "upright":
				t := true
				h.Upright = &t
			case l == "hollow" || l == "empty" || l == "transparent":
				h.Fill = "none"
			case l == "filled" || l == "solid":
			default:
				h.Fill = tok
			}
		}
		if h.Type == "" {
			return Errorf(PosOf(n), "unknown line end %q (use %s)", n.Value, strings.Join(HeadTypes, ", "))
		}
		return nil
	}
	type plain Head
	return decodeStrict(n, (*plain)(h))
}

// Arrows describes the symbols at both ends of a line. The shorthand
// string form is one of end, start, both, none (or ->, <-, <->) or the
// shorthand of a head used for the end.
type Arrows struct {
	Start *Head `yaml:"start"`
	End   *Head `yaml:"end"`
	// Size and Width are defaults for both heads.
	Size  *float64 `yaml:"size"`
	Width *float64 `yaml:"width"`
}

func (a *Arrows) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		switch v := strings.ToLower(strings.TrimSpace(n.Value)); v {
		case "end", "->":
			a.End = &Head{Type: "arrow"}
		case "start", "<-":
			a.Start = &Head{Type: "arrow"}
		case "both", "<->":
			a.Start, a.End = &Head{Type: "arrow"}, &Head{Type: "arrow"}
		case "none", "-":
			a.Start, a.End = &Head{Type: "none"}, &Head{Type: "none"}
		default:
			var h Head
			if err := h.UnmarshalYAML(n); err != nil {
				return err
			}
			a.End = &h
		}
		return nil
	}
	type plain Arrows
	return decodeStrict(n, (*plain)(a))
}

////////////////////////////////////////////////////////////////////////////////

// IsDashName reports whether s is a known dash style name.
func IsDashName(s string) bool {
	_, ok := Dashes[NormalizeName(s)]
	return ok
}

// Dashes are the named dash styles in units of the stroke width.
var Dashes = map[string][]float64{
	"solid":          nil,
	"dot":            {1, 2},
	"dotted":         {1, 2},
	"rounddot":       {0, 2},
	"dash":           {4, 3},
	"dashed":         {4, 3},
	"dashdot":        {4, 3, 1, 3},
	"longdash":       {8, 3},
	"longdashdot":    {8, 3, 1, 3},
	"longdashdotdot": {8, 3, 1, 3, 1, 3},
	"sysdash":        {3, 1},
	"sysdot":         {1, 1},
	"sysdashdot":     {3, 1, 1, 1},
	"sysdashdotdot":  {3, 1, 1, 1, 1, 1},
}

// NormalizeName lowercases a name and removes separators.
func NormalizeName(s string) string {
	return strings.NewReplacer("-", "", "_", "", " ", "").Replace(strings.ToLower(strings.TrimSpace(s)))
}

// splitTokens splits at spaces outside of parentheses.
func splitTokens(s string) []string {
	var res []string
	depth := 0
	start := -1
	for i, c := range s {
		switch {
		case c == '(':
			depth++
		case c == ')':
			depth--
		case (c == ' ' || c == '\t') && depth == 0:
			if start >= 0 {
				res = append(res, s[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		res = append(res, s[start:])
	}
	return res
}

// decodeStrict decodes a mapping node and rejects unknown keys.
func decodeStrict(n *yaml.Node, out any) error {
	if n.Kind != yaml.MappingNode {
		return Errorf(PosOf(n), "mapping expected")
	}
	t := reflect.TypeOf(out).Elem()
	fields := map[string]reflect.Type{}
	for i := 0; i < t.NumField(); i++ {
		tag := strings.Split(t.Field(i).Tag.Get("yaml"), ",")[0]
		if tag != "" && tag != "-" {
			fields[tag] = t.Field(i).Type
		}
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k := n.Content[i]
		ft, ok := fields[k.Value]
		if !ok {
			return Errorf(PosOf(k), "unknown field %q", k.Value)
		}
		if err := scalarError(n.Content[i+1], ft, k.Value+": "); err != nil {
			return err
		}
		if err := checkDecoder(k.Value, n.Content[i+1], ft); err != nil {
			return err
		}
		if err := checkKnown(n.Content[i+1], ft); err != nil {
			return err
		}
	}
	return typeError(n.Decode(out))
}

// FontSpec gives the font files of a font family. The shorthand string
// form is the file of the regular style.
type FontSpec struct {
	Regular    string `yaml:"regular"`
	Bold       string `yaml:"bold"`
	Italic     string `yaml:"italic"`
	BoldItalic string `yaml:"boldItalic"`
	// Embed embeds the font files into the SVG (@font-face).
	Embed bool `yaml:"embed"`
	// Outline renders texts as paths (independent of installed fonts).
	Outline bool `yaml:"outline"`
}

func (f *FontSpec) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		f.Regular = n.Value
		return nil
	}
	type plain FontSpec
	return decodeStrict(n, (*plain)(f))
}

// Env returns the scope with the variables and functions of the document.
func (d *Document) Env() *expr.Env {
	if d.env == nil {
		d.env = expr.NewEnv(nil)
	}
	return d.env
}

// ElementTypes are the built-in element types (including aliases). They
// cannot be used as names of components.
var ElementTypes = []string{
	"line", "arrow", "connector", "point", "coordinate",
	"rect", "rectangle", "box", "square", "text", "circle", "ellipse", "oval",
	"triangle", "diamond", "rhombus", "polygon", "ngon", "pentagon", "hexagon",
	"octagon", "star", "path", "image", "picture", "group", "align", "table", "tree", "graph",
}

// IsElementType reports whether name is a built-in element type.
func IsElementType(name string) bool {
	for _, t := range ElementTypes {
		if strings.EqualFold(t, name) {
			return true
		}
	}
	return false
}

// IsStrokeAlign reports whether name is a stroke alignment.
func IsStrokeAlign(name string) bool {
	switch strings.ToLower(name) {
	case "center", "middle", "inner", "outer":
		return true
	}
	return false
}

// Paint returns the fill-like paint of a stroke (a pattern or a gradient),
// or nil for a plain color.
func (s *Stroke) Paint() *Fill {
	if s == nil || (s.Pattern == "" && len(s.Bitmap) == 0 && s.Gradient == nil) {
		return nil
	}
	return &Fill{Color: s.Color, Pattern: s.Pattern, Bitmap: s.Bitmap, Background: s.Background, Scale: s.Scale, Gradient: s.Gradient}
}

// typeAliases are groups of names of the same built-in element type.
var typeAliases = [][]string{
	{"line", "arrow", "connector"},
	{"point", "coordinate"},
	{"rect", "rectangle", "box"},
	{"ellipse", "oval"},
	{"diamond", "rhombus"},
	{"polygon", "ngon"},
}

// TypeNames returns the name of an element type followed by its aliases.
func TypeNames(t string) []string {
	t = strings.ToLower(t)
	res := []string{t}
	for _, g := range typeAliases {
		for _, a := range g {
			if a == t {
				for _, o := range g {
					if o != t {
						res = append(res, o)
					}
				}
				return res
			}
		}
	}
	return res
}

// InferType returns the type of an element without explicit type, like it
// is built: a line for elements with from or to, a group for elements with
// nested elements, otherwise a rect.
func InferType(e *Element) string {
	switch {
	case e.Type != "":
		return e.Type
	case e.From != nil || e.To != nil:
		return "line"
	case e.Rows != nil:
		return "table"
	case e.Elements != nil:
		return "group"
	}
	return "rect"
}

// Gap is a distance per axis: one number for both axes, [x, y] or
// {x: .., y: ..}, where an axis may be omitted.
type Gap struct {
	X, Y *float64
}

func (g *Gap) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		var f float64
		if err := decodeScalar(n, &f); err != nil {
			return err
		}
		g.X, g.Y = &f, &f
		return nil
	case yaml.SequenceNode:
		var v Vec2
		if err := v.UnmarshalYAML(n); err != nil {
			return err
		}
		g.X, g.Y = &v.X, &v.Y
		return nil
	case yaml.MappingNode:
		var p struct {
			X *float64 `yaml:"x"`
			Y *float64 `yaml:"y"`
		}
		if err := decodeStrict(n, &p); err != nil {
			return err
		}
		g.X, g.Y = p.X, p.Y
		return nil
	}
	return Errorf(PosOf(n), "gap: number, [x, y] or {x: .., y: ..} expected")
}

// Cell is the cell size function per axis: one name for both axes or
// {x: .., y: ..}.
type Cell struct {
	X, Y string
}

func (c *Cell) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		c.X, c.Y = n.Value, n.Value
		return nil
	case yaml.MappingNode:
		var p struct {
			X string `yaml:"x"`
			Y string `yaml:"y"`
		}
		if err := decodeStrict(n, &p); err != nil {
			return err
		}
		c.X, c.Y = p.X, p.Y
		return nil
	}
	return Errorf(PosOf(n), "cell: function name or {x: .., y: ..} expected")
}

// Steps is the number of bands of a stepped gradient: a number or true
// (Auto: one band per stop).
type Steps struct {
	N    int
	Auto bool
}

// UnmarshalYAML reads a number or a boolean.
func (s *Steps) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		var b bool
		if err := n.Decode(&b); err == nil {
			s.Auto = b
			return nil
		}
		var i int
		if err := n.Decode(&i); err == nil {
			s.N = i
			return nil
		}
	}
	return Errorf(PosOf(n), "steps: a number or a boolean expected")
}

// MarshalYAML writes the number or the flag.
func (s Steps) MarshalYAML() (any, error) {
	if s.N > 0 {
		return s.N, nil
	}
	return s.Auto, nil
}

// StyleRef is a style used by an element or a style: the name of a style
// or a style specification (Spec, element settings like the definition of
// a style).
type StyleRef struct {
	Name string
	Spec *Element
}

// StyleRefs are the styles of an element: a name, a style specification
// (mapping) or a list of both. Later styles override earlier ones.
type StyleRefs []StyleRef

// UnmarshalYAML reads names, specifications or lists of both.
func (l *StyleRefs) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.ShortTag() == "!!null" || n.Value == "" {
			return nil
		}
		*l = append(*l, StyleRef{Name: n.Value})
		return nil
	case yaml.MappingNode:
		if len(n.Content) == 0 {
			return nil
		}
		var e Element
		if err := n.Decode(&e); err != nil {
			return err
		}
		*l = append(*l, StyleRef{Spec: &e})
		return nil
	case yaml.SequenceNode:
		for _, c := range n.Content {
			if err := l.UnmarshalYAML(c); err != nil {
				return err
			}
		}
		return nil
	}
	return Errorf(PosOf(n), "style: name, style specification or list expected")
}

// MarshalYAML writes a single name as string, else a list.
func (l StyleRefs) MarshalYAML() (any, error) {
	if len(l) == 1 && l[0].Spec == nil {
		return l[0].Name, nil
	}
	var res []any
	for _, r := range l {
		if r.Spec != nil {
			res = append(res, r.Spec)
		} else {
			res = append(res, r.Name)
		}
	}
	return res, nil
}

// Names returns the names of the referenced styles.
func (l StyleRefs) Names() []string {
	var res []string
	for _, r := range l {
		if r.Spec == nil {
			res = append(res, r.Name)
		}
	}
	return res
}
