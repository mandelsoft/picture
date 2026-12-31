// Package spec describes the YAML picture description format.
package spec

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/expr"
	"go.yaml.in/yaml/v3"
)

// Document is a complete picture description.
type Document struct {
	// FormatVersion is the format version the description is written for
	// (vMAJOR.MINOR, see FormatVersion), default the current one.
	FormatVersion string `yaml:"formatVersion"`
	// Name is the name of a library (like cloud or team/shapes), Version its
	// version (vMAJOR.MINOR.PATCH): the description is a version of a
	// library. Both are optional, a version needs the name.
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	// Width and Height fix the canvas size. If omitted, the canvas is
	// computed from the bounding box of all elements plus Margin.
	Width  *float64 `yaml:"width"`
	Height *float64 `yaml:"height"`
	// Margin is a length: a relative margin refers to the larger side of
	// the bounding box of all elements.
	Margin *Length `yaml:"margin"`
	// Background is a color for the whole canvas.
	Background string `yaml:"background"`
	// Flow is the direction used to place elements without an explicit
	// position (right, left, up, down); default right.
	Flow string `yaml:"flow" values:"right,left,up,down"`
	// Gap is the distance between elements placed by flow.
	Gap *Length `yaml:"gap"`

	// Defaults apply to all shapes and lines (text elements only take
	// the text settings).
	Defaults *Element `yaml:"defaults"`
	// Styles are named sets of element settings (no type, see Types). A
	// style named like an element type is applied to all elements of this
	// type.
	Styles map[string]*Element `yaml:"styles"`
	// Types are named element types: an existing type (a built-in type, a
	// component or another type, field type) with settings and styles,
	// used as type of elements (type: name).
	Types map[string]*Element `yaml:"types"`
	// Classes are the styles of classes: the settings of the elements of a
	// class (field class).
	Classes map[string]*Element `yaml:"classes"`
	// Restyle changes the look of styles and types for all elements of the
	// document, also inside of instances: keys are names of styles or
	// types (also of included descriptions), or paths of elements (.a.b),
	// values are element settings without type.
	Restyle map[string]*Element `yaml:"restyle"`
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
	// styles, types, classes, components and fonts) are used by this
	// description, each in a namespace (label: path, default the last
	// element of the name): libraries (std/cloud of the standard library,
	// team/shapes of the search roots PICTURE_LIB, with a range of versions
	// std/cloud@^v1.2), files relative to the description (./shapes.yaml),
	// absolute files or URLs. They are resolved when parsing.
	Include StringList `yaml:"include"`

	// Components are parameterized graphics usable as element types.
	Components map[string]*Component `yaml:"components"`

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
	// Width, Height, Size and Radius are lengths: relative ones refer to
	// the size of the enclosing element (top level: the canvas), the
	// radius to half of its smaller side.
	Width      *Length  `yaml:"width"`
	Height     *Length  `yaml:"height"`
	Size       *Extent  `yaml:"size"`
	Radius     *Length  `yaml:"radius"`
	Sides      *int     `yaml:"sides"`
	StartAngle *Angle   `yaml:"startAngle"`
	Inner      *float64 `yaml:"inner"`
	Apex       *float64 `yaml:"apex"`
	// TopWidth and BottomWidth are the edges of a trapezoid (lengths, % of
	// the width).
	TopWidth    *Length `yaml:"topWidth"`
	BottomWidth *Length `yaml:"bottomWidth"`
	Points      []Vec2  `yaml:"points"`
	// Warp lays the shape over a path: its width along the path, its
	// height across it.
	Warp *Warp `yaml:"warp"`
	// Pull pulls points of the shape (anchors) in a direction, the
	// surrounding outline follows smoothly.
	Pull []*Pull `yaml:"pull"`
	// Skew shears the shape: the angles in degrees by which the vertical
	// edges lean to the right (x) and the horizontal edges rise to the
	// right (y).
	Skew *Skew `yaml:"skew"`
	// Flip mirrors the element at an axis through its center: horizontal
	// (left and right swapped), vertical (top and bottom swapped),
	// diagonal (at the rising diagonal), antidiagonal (at the falling
	// diagonal) or the angle of the axis.
	Flip *Flip `yaml:"flip"`
	// OmitFlip lists the paints that are not mirrored with the element
	// (also in its parts): fill, stroke, text, fade and blur (their
	// gradients), default: all are mirrored.
	OmitFlip StringList `yaml:"omitFlip"`
	// Project wraps the element around a sphere, a cylinder or a cone
	// seen from the front.
	Project *Project `yaml:"project"`
	// AnchorBase selects the geometry the anchors (compass, angle and
	// vertex anchors) of a warped or distorted element refer to: result
	// (default, the warped outline) or original (the anchors of the
	// original, moved with it).
	AnchorBase string `yaml:"anchorBase" values:"result,original"`
	// WarpTexts selects how the texts of a warped or distorted element are
	// mapped: chars (default, true: character by character along the
	// mapped center line, their positions and directions mapped, their
	// form kept), outline (the outlines of the characters mapped point by
	// point like the outline: bent and stretched with it) or keep (false:
	// the text keeps its form, only the point it is placed at is mapped).
	// The parts of groups and component instances inherit it.
	WarpTexts *WarpTexts `yaml:"warpTexts" values:"chars,outline,keep"`
	// Smooth draws the outline of a polygonal shape (polygon, star,
	// triangle, ...) as closed spline through its vertices.
	Smooth *bool `yaml:"smooth"`
	// Sector cuts the shape to the sector between two angles seen from its
	// center (pie slices of circles and ellipses, or of any other shape);
	// groups and instances are clipped to the sector of their box.
	Sector *Sector `yaml:"sector"`
	// Crop clips the drawing of an element (not its labels): to its box
	// reduced by insets, to the circle or ellipse in it, or to a polyline
	// or curve through points.
	Crop *Crop `yaml:"crop"`
	// Fade is an opacity gradient of the element.
	Fade *Fade `yaml:"fade"`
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
	// Src is the image of an image element: a file or URL (relative to the
	// description naming it, see ParseNodeIn), a URL or a data URI. Without
	// size it has its natural size (one unit per pixel), with width or height
	// only it keeps the aspect ratio.
	Src string `yaml:"src"`
	// Fit is the placement of an image in its box: contain (default, keep
	// the aspect ratio), cover (keep the aspect ratio, clipped) or fill
	// (stretched). For shapes and instances of components who adapts when
	// the label does not fit: the shape (shape, the default, also true), the
	// label (label: scaled) or nothing (none, also false), or per side
	// ({width: label, height: shape, shape: grow, label: shrink, min: 6}).
	Fit *Fitting `yaml:"fit" values:"contain,cover,fill"`
	// Vector draws an SVG image as paths instead of an image: they can be
	// warped, pulled and skewed like shapes (a flag of flag-icons as cloth of
	// a waving flag). Texts, embedded images, masks, patterns and filters of
	// the SVG are omitted, gradients get their average color.
	Vector *bool `yaml:"vector"`

	// placement
	At     *Point `yaml:"at"`
	Anchor string `yaml:"anchor" values:"c,center,n,ne,e,se,s,sw,w,nw"`
	Rotate *Angle `yaml:"rotate"`
	// Upright keeps the orientation of the element relative to the canvas:
	// rotations of enclosing groups and instances only move its position.
	Upright *bool `yaml:"upright"`
	// Resizable selects whether the element is scaled with enclosing groups
	// and instances. Not resizable elements keep their size relative to the
	// canvas, scalings only move their position (default: false for text
	// elements, true for others).
	Resizable *bool `yaml:"resizable"`
	// Warpable selects whether the element is warped and distorted (warp,
	// skew, pull) with enclosing groups and instances. A not warpable element
	// keeps its form, it is only moved with its center (default true).
	Warpable *bool `yaml:"warpable"`
	// ScaleTexts makes the text elements of a group or component instance
	// resizable (default for texts without resizable: false).
	ScaleTexts *bool `yaml:"scaleTexts"`
	// Compass selects the orientation of the compass anchors (n, ne, …,
	// also @angle) of a rotated element: rotated (default, they rotate with
	// the element) or fixed (directions of the enclosing coordinate system).
	Compass string `yaml:"compass" values:"rotated,fixed"`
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
	// corners (z and u forms): the length of its first segment, a length (a
	// number or a percentage of the distance of the ends in the direction of the
	// first segment, default 50%); for flash routes the amplitude of the
	// zigzag (a number or a percentage of the length of a segment, default
	// 15%); for straight lines the height of a bow: the distance of its
	// belly from the line between the ends (a number or a percentage of the
	// distance of the ends, positive to the left of the direction of the
	// line, negative to the right).
	Bend *Length `yaml:"bend"`
	// BendAt is the position of the belly of a bowed straight line (bend)
	// along the line, a percentage of the distance of the ends or a number
	// from the start (default 50%).
	BendAt *Length `yaml:"bendAt"`
	// BendForm is the form of a bowed straight line: soft (a round curve
	// through the belly: a circular arc with the belly in the middle, else
	// an elliptic arc, default) or corner (two straight segments with a
	// corner at the belly).
	BendForm string `yaml:"bendForm" values:"soft,corner"`
	// Flash draws the routed line (also an arc or a curve) as a lightning
	// bolt: one zigzag with two corners along the whole line; true: the
	// default amplitude 15% of the length, else the amplitude (a length,
	// relative: of the length of the line, negative: mirrored).
	Flash *Flash `yaml:"flash"`
	// Loop is the loop of a line from an element to itself (from: a.*, to:
	// a.*): its position at the element (a compass direction, default n)
	// and its radius.
	Loop *Loop `yaml:"loop"`
	// MinLength is the minimal length of an edge of a graph: the distance of
	// the outlines of the nodes it connects, a length (relative: of the edge
	// length of the graph).
	MinLength *Length `yaml:"minLength"`
	// Block draws a line as a block arrow of this width: a filled outline
	// around the line with wide heads (the arrow heads: size is the length,
	// width the width; notch notches a line end, none ends it flat), a length
	// (relative: of the distance of the ends, for branched lines of the
	// longest arm).
	Block *Length `yaml:"block"`
	// FitEnds fits the ends of a block arrow at elements in clip mode to their
	// outlines: flat ends follow the outline, heads only touch it (default
	// true); false ends them straight at the clip points.
	FitEnds *bool `yaml:"fitEnds"`
	// Taper draws a line with a block width as a shape thin at its ends and
	// as wide as block in the middle (with route flash a lightning bolt),
	// with the usual line ends.
	Taper *bool `yaml:"taper"`
	// Lanes are the lanes of a line: lines (stroke, arrow, style, ...)
	// drawn in parallel to the line, listed from its left to its right (in
	// the direction of the line; for a line to the east from top to bottom).
	// The ends of each lane are clipped at the outlines separately.
	Lanes []*Element `yaml:"lanes"`
	// LaneGap is the distance of lanes (default 6), at a lane the distance
	// to the previous lane.
	LaneGap *Length `yaml:"laneGap"`
	// Reverse reverses the direction of a lane.
	Reverse *bool `yaml:"reverse"`
	// Members are the members of a group of a graph: names of nodes and
	// groups.
	Members []string `yaml:"members"`
	// EdgeLength is the ideal length of the edges of a graph (type graph), a
	// length (relative: of the largest node).
	EdgeLength *Length `yaml:"edgeLength"`
	// Avoid are elements (outside of a graph) whose areas the free nodes of
	// a graph do not overlap.
	Avoid []*Point `yaml:"avoid"`
	// Groups are groups of nodes of a graph, laid out close together: frame
	// elements whose around lists the members (drawn behind the nodes).
	Groups []*Element `yaml:"groups"`
	// GroupEdges is the mode of edges between nodes of different groups of a
	// graph: direct (default) or split (an edge to the frame of the group and
	// edges from there to the nodes).
	GroupEdges string `yaml:"groupEdges" values:"direct,split"`
	// GroupLayout is the layout of the groups of a graph: joint (default, all
	// nodes are laid out together) or nested (the groups are laid out
	// recursively as nodes of the enclosing groups).
	GroupLayout string `yaml:"groupLayout" values:"joint,nested"`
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
	Flow string `yaml:"flow" values:"right,left,up,down"`
	// FlowGap is the distance between the elements of a group placed by
	// flow (default: the gap of the enclosing context).
	FlowGap *Length `yaml:"flowGap"`
	// Rows are the cells of a table (nil for empty cells).
	Rows [][]*Element `yaml:"rows"`
	// Cell is the size of the cells of align and table: pack (default),
	// max, min, avg or a function on the list of the sizes.
	Cell *Cell `yaml:"cell" values:"pack,max,min,avg"`
	// CellAnchor is the default anchor of the elements of a table: their
	// position in the cell (default c).
	CellAnchor string `yaml:"cellAnchor" values:"c,center,n,ne,e,se,s,sw,w,nw"`

	// appearance
	Corners Corners `yaml:"corners"`
	// Padding is the distance of the frame of a group (with fill
	// or stroke) from its elements, per axis (default 10).
	Padding *Gap    `yaml:"padding"`
	Stroke  *Stroke `yaml:"stroke"`
	Fill    *Fill   `yaml:"fill"`
	Shadow  *Shadow `yaml:"shadow" flag:"true"`
	// Glow is a soft colored light around the element.
	Glow *Glow `yaml:"glow" flag:"true"`
	// Blur draws the element blurred: the radius of the blur (a length,
	// relative: of the smaller side of the element), or a blur gradient.
	Blur *Blur `yaml:"blur"`
	// Magnify makes a shape a lens: inside its outline it shows the
	// picture below it enlarged.
	Magnify *Magnify `yaml:"magnify"`
	Opacity *float64 `yaml:"opacity"`
	Text    *Text    `yaml:"text"`
	// Caption is a text outside of the element, by default below its
	// bounding box.
	Caption *Text `yaml:"caption"`
	// Labels are further texts placed like text (for lines e.g. at start
	// and end).
	Labels []*Text `yaml:"labels"`

	// Styles are named styles for this element and the elements written
	// in it (groups). They hide styles of the same name of enclosing
	// scopes; a style named like a type gives the defaults of the type.
	Styles map[string]*Element `yaml:"styles"`
	// Types are named element types for this element and the elements
	// written in it, like the types of the document. They hide types of
	// the same name of enclosing scopes.
	Types map[string]*Element `yaml:"types"`
	// Classes are styles of classes for this element and the elements
	// written in it, like the classes of the document.
	Classes map[string]*Element `yaml:"classes"`
	// Class are the classes of the element (a name or a list): their
	// styles (classes) are applied after the type styles, before the
	// styles of the element; restyle ~class changes the elements of a
	// class. In SVG they are the class attribute.
	Class StringList `yaml:"class"`
	// Restyle changes the look of styles and types for all nested elements
	// of this element, also inside of instances: keys are names of styles
	// or types, or paths of nested elements (.a.b), values are element
	// settings without type. Settings for a path override those of the
	// element; their restyle has the names of the content of the element.
	Restyle map[string]*Element `yaml:"restyle"`
	// Scope makes the definitions of the component of an instance (its
	// local types, styles, classes and components, with the parameters of
	// the instance) usable as scope with this name (s:chip), like a scope
	// with from; the instance is drawn as usual.
	Scope string `yaml:"scope"`
	// Namespace is the scope of an element given in a scope (set when the
	// scopes are resolved, outer:inner): its name is qualified with it
	// (ui:b), the names it refers to are looked up in it first.
	Namespace string `yaml:"namespace" internal:"true"`
	// ScopeRestyle are the restyles of the scopes of an element given in a
	// scope (outermost first, set when the scopes are resolved): they
	// change the element and its content.
	ScopeRestyle []map[string]*Element `yaml:"scopeRestyle" internal:"true"`

	// Origin is the source of the element (set by the parser).
	Origin *Origin `yaml:"-"`

	// lines
	// From and To are the start and the end of a line, also lists of
	// points: the line branches at the junction, from each start to the
	// junction and from there to each end. A shape with from and to is a
	// connector: it is stretched and turned so that its spots lie on them.
	From *Point `yaml:"from"`
	To   *Point `yaml:"to"`
	// Spots are the anchors of a shape with from and to that lie on from
	// and to (default: w and e).
	Spots []string `yaml:"spots"`
	// Thickness is the extent of a shape with from and to across the line
	// between its spots (the length follows from and to), a length
	// (relative: of the default thickness, the extent of the shape).
	Thickness *Length  `yaml:"thickness"`
	Via       []*Point `yaml:"via"`
	// Junction is the point where a branched line (from or to a list)
	// branches, default: the center of its ends.
	Junction *Point  `yaml:"junction"`
	Arrow    *Arrows `yaml:"arrow"`
	// Route is the routing of a line through its points: straight (default),
	// manhattan (horizontal and vertical segments, leaving and entering
	// elements in the direction of their anchors), curved (a smooth curve,
	// also in the direction of the anchors) or flash (a zigzag per segment).
	Route string `yaml:"route" values:"straight,manhattan,curved,flash"`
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
	MinSize   *Extent `yaml:"minSize"`
	MinWidth  *Length `yaml:"minWidth"`
	MinHeight *Length `yaml:"minHeight"`

	// drawing order
	Layer *Layer `yaml:"layer"`
	Above string `yaml:"above"`
	Below string `yaml:"below"`
	// Group is open or closed: the elements of an open component instance
	// are ordered together with the elements around it.
	Group string `yaml:"group" values:"open,closed"`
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

// FormatVersion is the format version of the picture descriptions (YAML,
// JSON and PIC) this program reads (vMAJOR.MINOR): descriptions may state
// the version they are written for with formatVersion: v1.0. A newer major
// version is an error; a newer minor version is read (its new features are
// errors).
const (
	FormatVersion = "v1.0"
	formatMajor   = 1
	formatMinor   = 0
)

var formatVersionExp = regexp.MustCompile(`^v?([0-9]+)(?:\.([0-9]+))?$`)

// checkVersion checks the format version of a description (the mapping of
// the document).
func checkVersion(m *yaml.Node) error {
	if v := mapGet(m, "version"); v != nil && v.Kind == yaml.ScalarNode && !strings.HasPrefix(v.Value, "v") {
		return errorf(v, "version: the version of a library (vMAJOR.MINOR.PATCH); the format version is formatVersion: %s", FormatVersion)
	}
	v := mapGet(m, "formatVersion")
	if v == nil {
		return nil
	}
	g := formatVersionExp.FindStringSubmatch(strings.TrimSpace(v.Value))
	if v.Kind != yaml.ScalarNode || g == nil {
		return errorf(v, "formatVersion: the format version vMAJOR.MINOR expected (current: %s)", FormatVersion)
	}
	major, _ := strconv.Atoi(g[1])
	if major < 1 {
		return errorf(v, "formatVersion: the format version vMAJOR.MINOR expected (current: %s)", FormatVersion)
	}
	if major > formatMajor {
		return errorf(v, "formatVersion: the description is written for format version %s, this program reads up to version %s (use a newer picture)", v.Value, FormatVersion)
	}
	return nil
}

// checkLibraryHeader checks the name and version of a description (a
// library).
func checkLibraryHeader(m *yaml.Node) error {
	name, version := mapGet(m, "name"), mapGet(m, "version")
	if name != nil && (name.Kind != yaml.ScalarNode || !IsLibraryName(name.Value)) {
		return errorf(name, "name: the name of a library expected (names separated by /, like cloud or team/shapes)")
	}
	if version != nil {
		if version.Kind != yaml.ScalarNode {
			return errorf(version, "version: the version of a library expected (vMAJOR.MINOR.PATCH)")
		}
		if _, err := parseLibraryVersion(version.Value); err != nil {
			return errorf(version, "%s", err)
		}
		if name == nil {
			return errorf(version, "version: a version needs the name of the library (name)")
		}
	}
	return nil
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
	markTexts(m)
	if m.Kind != yaml.MappingNode {
		return nil, errorf(m, "the picture description must be a mapping")
	}
	if err := checkVersion(m); err != nil {
		return nil, err
	}
	if err := checkLibraryHeader(m); err != nil {
		return nil, err
	}
	// the images relative to the description
	resolveSources(m, dir)
	m, sources, err := resolveIncludes(m, dir, nil)
	if err != nil {
		return nil, err
	}
	if m, err = resolveScopes(m, dir, nil); err != nil {
		return nil, err
	}
	doc.Include = nil
	components := map[string]bool{}
	if defs := mapGet(m, "components"); defs != nil && defs.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(defs.Content); i += 2 {
			components[defs.Content[i].Value] = true
		}
	}
	if err := checkDefinitions(m, components); err != nil {
		return nil, err
	}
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
	annotateDefs(mapGet(&c, "styles"), doc.Styles)
	annotateDefs(mapGet(&c, "types"), doc.Types)
	annotateDefs(mapGet(&c, "restyle"), doc.Restyle)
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

// Flash is the lightning bolt of a line: true (the default amplitude) or
// the amplitude.
type Flash struct {
	// Amplitude is the distance of the corners from the line (relative: of
	// its length, default 9%).
	Amplitude *Length `yaml:"amplitude"`
	// Width is the distance of the corners along the line (relative: of
	// its length, default 5%): smaller values give a narrower zigzag.
	Width   *Length `yaml:"width"`
	Enabled bool    `yaml:"-"`
}

func (f *Flash) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.MappingNode {
		type plain Flash
		if err := decodeStrict(n, (*plain)(f)); err != nil {
			return err
		}
		f.Enabled = true
		return nil
	}
	var b bool
	if err := decodeScalar(n, &b); err == nil && n.Kind == yaml.ScalarNode {
		f.Enabled = b
		return nil
	}
	var l Length
	if err := l.UnmarshalYAML(n); err != nil {
		return fmt.Errorf("flash: true, false, an amplitude (a length) or {amplitude: ..., width: ...} expected")
	}
	f.Enabled, f.Amplitude = true, &l
	return nil
}

// MarshalYAML returns true or the amplitude.
func (f Flash) MarshalYAML() (any, error) {
	switch {
	case f.Width != nil:
		type plain Flash
		return plain(f), nil
	case f.Amplitude != nil:
		return f.Amplitude, nil
	}
	return f.Enabled, nil
}

// Wave makes the edges of shapes and the lines wavy (true or the
// settings): regular waves or waves of different heights and lengths.
type Wave struct {
	// Form is the form of the waves: sine (default), zigzag or scallop
	// (arcs on the outer side).
	Form string `yaml:"form" values:"sine,zigzag,scallop"`
	// Amplitude is the (largest) height of the waves (default 3, relative:
	// of the wavelength).
	Amplitude *Length `yaml:"amplitude"`
	// Length is the wavelength (default 14, relative: of the length of the
	// edge or line); it is adapted to fit a whole number of waves.
	Length *Length `yaml:"length"`
	// Heights varies the heights of the waves: a fraction (60%: between
	// 40% and 100% of the amplitude) or the interval [min, max] (lengths,
	// relative: of the amplitude).
	Heights *Heights `yaml:"heights"`
	// Spacing varies the lengths of the waves (a fraction, 30%: between
	// 70% and 130% of the wavelength).
	Spacing *Length `yaml:"spacing"`
	// Seed selects the pattern of irregular waves (default 1).
	Seed *int `yaml:"seed"`
	// Sketch draws a second, slightly different wave on top: a
	// hand-drawn look.
	Sketch  *bool `yaml:"sketch"`
	Enabled bool  `yaml:"-"`
}

func (w *Wave) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.MappingNode {
		type plain Wave
		if err := decodeStrict(n, (*plain)(w)); err != nil {
			return err
		}
		w.Enabled = true
		return nil
	}
	var b bool
	if err := decodeScalar(n, &b); err == nil && n.Kind == yaml.ScalarNode {
		w.Enabled = b
		return nil
	}
	return fmt.Errorf("wave: true, false or {form: ..., amplitude: ..., length: ..., heights: ...} expected")
}

// MarshalYAML returns true, false or the settings.
func (w Wave) MarshalYAML() (any, error) {
	if w.Form == "" && w.Amplitude == nil && w.Length == nil && w.Heights == nil && w.Spacing == nil && w.Seed == nil && w.Sketch == nil {
		return w.Enabled, nil
	}
	type plain Wave
	return plain(w), nil
}

// Heights are the heights of waves: a variation (a fraction of the
// amplitude) or the interval [min, max].
type Heights struct {
	Variation *Length
	Min, Max  *Length
}

func (h *Heights) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.SequenceNode {
		if len(n.Content) != 2 {
			return fmt.Errorf("heights: the interval [min, max] expected")
		}
		var lo, hi Length
		if err := lo.UnmarshalYAML(n.Content[0]); err != nil {
			return fmt.Errorf("heights: %w", err)
		}
		if err := hi.UnmarshalYAML(n.Content[1]); err != nil {
			return fmt.Errorf("heights: %w", err)
		}
		h.Min, h.Max = &lo, &hi
		return nil
	}
	var l Length
	if err := l.UnmarshalYAML(n); err != nil {
		return fmt.Errorf("heights: a variation (60%%) or the interval [min, max] expected")
	}
	h.Variation = &l
	return nil
}

// MarshalYAML returns the variation or the interval.
func (h Heights) MarshalYAML() (any, error) {
	if h.Min != nil {
		return []*Length{h.Min, h.Max}, nil
	}
	return h.Variation, nil
}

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
// Warp is the path a shape is laid over: points (relative to the shape)
// and the route through them (straight, curved or arc).
type Warp struct {
	Points []Vec2 `yaml:"points"`
	Route  string `yaml:"route" values:"straight,curved,arc"`
	// Side is the position of the element at the path: center (default,
	// the path is its horizontal center line), above (standing on it) or
	// below (hanging below it), Gap the distance from the path.
	Side string  `yaml:"side" values:"center,above,below"`
	Gap  *Length `yaml:"gap"`
	// Mirror lays the element over the path from its end: mirrored, like
	// the back side of it.
	Mirror bool `yaml:"mirror"`
	// Stroke draws the path (for example dashed, as guide).
	Stroke *Stroke `yaml:"stroke"`
}

// Pull pulls the anchor At of a shape by the vector By (y up): the points
// within Radius around it follow, the less the farther they are (default:
// the distance of the farthest point of the outline, the whole shape
// follows).
type Pull struct {
	At     string  `yaml:"at"`
	By     Vec2    `yaml:"by"`
	Radius *Length `yaml:"radius"`
}

type Vec2 struct {
	X float64 `yaml:"x"`
	Y float64 `yaml:"y"`
}

// UnmarshalYAML reads coordinates: numbers (px), lengths with unit (2cm)
// or fractions (30%).
func (v *Vec2) UnmarshalYAML(n *yaml.Node) error {
	x, y, err := decodePair(n, coordinate)
	v.X, v.Y = x, y
	return err
}

// Magnify are the settings of a lens: the factor of the enlargement (200%
// or 2, in the middle), the point of the picture shown in the middle of
// the lens (default the center of the lens) and the distortion.
type Magnify struct {
	Factor *Length `yaml:"factor"`
	Source *Point  `yaml:"source"`
	// Distortion lets the enlargement decrease towards the edge (like a
	// real lens): 30% is 30% less enlargement at the edge than in the
	// middle, 0 (default) a plain enlargement.
	Distortion *Length `yaml:"distortion"`
}

// UnmarshalYAML reads the factor alone or the settings.
func (m *Magnify) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		var l Length
		if err := n.Decode(&l); err != nil {
			return err
		}
		m.Factor = &l
		return nil
	}
	type plain Magnify
	return decodeStrict(n, (*plain)(m))
}

// GradientPoint is the center or the focus of a radial or conic gradient:
// a pair of fractions of the box (from its lower left corner) or an anchor
// of the element, optionally with an offset (ne, @30, c + (10;-5)).
type GradientPoint struct {
	Frac   *Vec2
	Anchor string
}

// UnmarshalYAML reads a pair of fractions or an anchor.
func (p *GradientPoint) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		if strings.TrimSpace(n.Value) == "" {
			return fmt.Errorf("line %d:%d: an anchor or a pair of fractions expected", n.Line, n.Column)
		}
		p.Anchor = strings.TrimSpace(n.Value)
		return nil
	}
	var v Vec2
	if err := n.Decode(&v); err != nil {
		return err
	}
	p.Frac = &v
	return nil
}

// MarshalYAML writes the anchor or the pair.
func (p GradientPoint) MarshalYAML() (any, error) {
	if p.Anchor != "" {
		return p.Anchor, nil
	}
	if p.Frac == nil {
		return nil, nil
	}
	return []float64{p.Frac.X, p.Frac.Y}, nil
}

// Flip is the axis of a mirroring: its angle (degrees, counterclockwise
// from the x axis) and the name it was given by.
type Flip struct {
	Axis float64
	Name string
}

// flipAxes are the named axes of a mirroring.
var flipAxes = map[string]float64{"horizontal": 90, "vertical": 0, "diagonal": 45, "antidiagonal": -45}

// UnmarshalYAML reads the name of an axis or its angle.
func (f *Flip) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		if a, ok := flipAxes[n.Value]; ok {
			f.Axis, f.Name = a, n.Value
			return nil
		}
	}
	a, err := angleValue(n)
	if err != nil {
		return fmt.Errorf("line %d: flip: horizontal, vertical, diagonal, antidiagonal or the angle of the axis expected", n.Line)
	}
	f.Axis = a
	return nil
}

// MarshalYAML writes the name or the angle.
func (f Flip) MarshalYAML() (any, error) {
	if f.Name != "" {
		return f.Name, nil
	}
	return f.Axis, nil
}

// Skew are the angles of a shear: of the vertical (x) and horizontal (y)
// edges, numbers (degrees) or angles with unit (5deg, 0.1rad).
type Skew struct {
	X, Y float64
}

// UnmarshalYAML reads the angles [x, y] or {x: .., y: ..}.
func (s *Skew) UnmarshalYAML(n *yaml.Node) error {
	x, y, err := decodePair(n, angleValue)
	s.X, s.Y = x, y
	return err
}

// dimension returns the pair of a scalar whose text is a dimension
// (100x50, 5cmx2cm, (10%, 20mm)), otherwise the node.
func dimension(n *yaml.Node) *yaml.Node {
	if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!str" || isTextValue(n) || !strings.ContainsAny(n.Value, "x,") {
		return n
	}
	v, err := expr.Constant(n.Value)
	if _, ok := v.(expr.Dim); err != nil || !ok {
		return n
	}
	p := expr.ToNode(v)
	p.Line, p.Column = n.Line, n.Column
	for _, c := range p.Content {
		c.Line, c.Column = n.Line, n.Column
	}
	return p
}

// widthHeight returns the pair [width, height] of a mapping {width: ..,
// height: ..}, otherwise the node.
func widthHeight(n *yaml.Node) (*yaml.Node, error) {
	if n.Kind != yaml.MappingNode {
		return n, nil
	}
	var w, h *yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		switch k := n.Content[i].Value; k {
		case "width":
			w = n.Content[i+1]
		case "height":
			h = n.Content[i+1]
		default:
			return nil, Errorf(PosOf(n.Content[i]), "unknown field %q (width or height expected)", k)
		}
	}
	if w == nil || h == nil {
		return nil, Errorf(PosOf(n), "width and height required")
	}
	return &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: []*yaml.Node{w, h}, Line: n.Line, Column: n.Column}, nil
}

// decodePair decodes a pair [x, y] or {x: .., y: ..} of scalars.
func decodePair(n *yaml.Node, value func(*yaml.Node) (float64, error)) (float64, float64, error) {
	n = dimension(n)
	var comps []*yaml.Node
	switch n.Kind {
	case yaml.SequenceNode:
		if len(n.Content) != 2 {
			return 0, 0, Errorf(PosOf(n), "exactly two values required")
		}
		comps = n.Content
	case yaml.MappingNode:
		comps = make([]*yaml.Node, 2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			switch k := n.Content[i].Value; k {
			case "x":
				comps[0] = n.Content[i+1]
			case "y":
				comps[1] = n.Content[i+1]
			default:
				return 0, 0, Errorf(PosOf(n.Content[i]), "unknown field %q (x or y expected)", k)
			}
		}
	default:
		return 0, 0, Errorf(PosOf(n), "pair [x, y] expected")
	}
	var res [2]float64
	for i, c := range comps {
		if c == nil {
			continue
		}
		v, err := value(c)
		if err != nil {
			return 0, 0, err
		}
		res[i] = v
	}
	return res[0], res[1], nil
}

// coordinate reads a coordinate: a number (px), a length with unit (2cm)
// or a fraction (30%).
func coordinate(n *yaml.Node) (float64, error) {
	if n.Kind != yaml.ScalarNode {
		return 0, Errorf(PosOf(n), "a number expected")
	}
	l, err := ParseLength(n.Value)
	if err != nil {
		return 0, Errorf(PosOf(n), "%s", strings.Replace(err.Error(), "invalid length", "invalid coordinate", 1))
	}
	if l.Relative && l.x != nil {
		return 0, Errorf(PosOf(n), "invalid coordinate %q: a value depending on a base is not possible here", n.Value)
	}
	// a percentage is a fraction
	return l.Value, nil
}

// angleValue reads an angle: a number (degrees), an angle with unit or a
// percentage of the full circle.
func angleValue(n *yaml.Node) (float64, error) {
	var a Angle
	if err := a.UnmarshalYAML(n); err != nil {
		return 0, err
	}
	return a.Degrees(), nil
}

// number reads a number (also a percentage: the fraction).
func number(n *yaml.Node) (float64, error) {
	var f float64
	err := decodeScalar(n, &f)
	return f, err
}

// Size is a width/height pair; a single number sets both.
type Size struct {
	W, H float64
}

func (s *Size) UnmarshalYAML(n *yaml.Node) error {
	n, err := widthHeight(dimension(n))
	if err != nil {
		return err
	}
	if n.Kind == yaml.ScalarNode {
		var f float64
		if err := decodeScalar(n, &f); err != nil {
			return err
		}
		s.W, s.H = f, f
		return nil
	}
	w, h, err := decodePair(n, number)
	s.W, s.H = w, h
	return err
}

// Extent is a width/height pair of lengths; a single length sets both.
type Extent struct {
	W, H Length
}

// Both returns an extent with the same length for width and height.
func Both(l Length) Extent { return Extent{W: l, H: l} }

func (e *Extent) UnmarshalYAML(n *yaml.Node) error {
	n, err := widthHeight(dimension(n))
	if err != nil {
		return err
	}
	switch n.Kind {
	case yaml.ScalarNode:
		var l Length
		if err := l.UnmarshalYAML(n); err != nil {
			return err
		}
		e.W, e.H = l, l
		return nil
	case yaml.SequenceNode:
		if len(n.Content) != 2 {
			return Errorf(PosOf(n), "exactly two values required")
		}
		if err := e.W.UnmarshalYAML(n.Content[0]); err != nil {
			return err
		}
		return e.H.UnmarshalYAML(n.Content[1])
	}
	return Errorf(PosOf(n), "a length, a pair [width, height] or {width: .., height: ..} expected")
}

// MarshalYAML writes a single length for equal lengths, else the pair.
func (e Extent) MarshalYAML() (any, error) {
	if e.W == e.H {
		return e.W.MarshalYAML()
	}
	return []Length{e.W, e.H}, nil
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
	Style string `yaml:"style" values:"cut,round"`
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
	Color string `yaml:"color"`
	// Width is a length: a relative width refers to the width that applies
	// without it (of the defaults and styles, else 1).
	Width   *Length  `yaml:"width"`
	Opacity *float64 `yaml:"opacity"`
	Dash    *Dash    `yaml:"dash"`
	Cap     string   `yaml:"cap" values:"butt,round,square"`
	Join    string   `yaml:"join" values:"miter,round,bevel"`
	// Align places the stroke of closed shapes: center (default, centered on
	// the outline), inner (inside of the outline, the outer size of the
	// shape is not changed) or outer (around the outline).
	Align string `yaml:"align" values:"center,inner,outer"`
	// Pattern, Bitmap, Background, Scale and Gradient paint the stroke like a
	// fill (see Fill), Color is the foreground of patterns.
	Pattern    string   `yaml:"pattern"`
	Bitmap     []string `yaml:"bitmap"`
	Background string   `yaml:"background"`
	Scale      *float64 `yaml:"scale"`
	// Rotate rotates a pattern or bitmap (an angle).
	Rotate   *Angle    `yaml:"rotate"`
	Gradient *Gradient `yaml:"gradient"`
	// Tile is a pattern of an element (also pattern: {element: ...}).
	Tile *Tile `yaml:"tile"`
	// Lines draws the stroke as parallel lines: a number of lines of the
	// stroke width (2: double, 3: triple) or the list of their widths as
	// factors of the stroke width (for example [3, 1]: a thick and a thin
	// line). Spacing is the distance of the edges of adjacent lines
	// (default 2 times the width), a length (relative: of the width).
	Lines   *Lines  `yaml:"lines"`
	Spacing *Length `yaml:"spacing"`
	// Wave makes the edge of a shape or the line wavy: true or the form,
	// heights and wavelength.
	Wave *Wave `yaml:"wave"`
}

// multiLines are the names of multiple lines in stroke shorthands.
var multiLines = map[string][]float64{"single": {1}, "double": {1, 1}, "triple": {1, 1, 1},
	"thickthin": {3, 1}, "thinthick": {1, 3}, "thinthickthin": {1, 3, 1}}

func (s *Stroke) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		for _, tok := range splitTokens(n.Value) {
			if l, err := ParseLength(tok); err == nil {
				s.Width = &l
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
	n = tilePattern(n)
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
	Pattern    string   `yaml:"pattern"`
	Bitmap     []string `yaml:"bitmap"`
	Background string   `yaml:"background"`
	Scale      *float64 `yaml:"scale"`
	// Rotate rotates a pattern or bitmap (an angle).
	Rotate   *Angle    `yaml:"rotate"`
	Gradient *Gradient `yaml:"gradient"`
	// Tile is a pattern of an element repeated over the area (also given
	// as pattern: {element: ...}).
	Tile *Tile `yaml:"tile"`
	// Rule decides which parts of a path with several or intersecting
	// subpaths are inside: nonzero (default) or evenodd (rings inside rings
	// alternate, holes without reversed direction).
	Rule string `yaml:"rule" values:"nonzero,evenodd"`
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
	n = tilePattern(n)
	type plain Fill
	return decodeStrict(n, (*plain)(f))
}

// tilePattern returns a paint node with pattern: {element: ...} given as
// tile pattern.
func tilePattern(n *yaml.Node) *yaml.Node {
	if n.Kind != yaml.MappingNode {
		return n
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == "pattern" && n.Content[i+1].Kind == yaml.MappingNode {
			c := *n
			c.Content = append([]*yaml.Node{}, n.Content...)
			k := *n.Content[i]
			k.Value = "tile"
			c.Content[i] = &k
			return &c
		}
	}
	return n
}

// Tile is a pattern of an element: the element is drawn once and
// repeated over the area in tiles of Size (default: the size of the
// element plus Gap), centered in its tile. Scale and Rotate transform the
// whole pattern, Offset shifts every second row (relative: of the width of
// a tile, 50% gives a brick pattern).
type Tile struct {
	Element *Element `yaml:"element"`
	Size    *Vec2    `yaml:"size"`
	Gap     *Length  `yaml:"gap"`
	Scale   *float64 `yaml:"scale"`
	Rotate  *Angle   `yaml:"rotate"`
	Offset  *Length  `yaml:"offset"`
}

// Gradient is a linear or radial color gradient. A plain list is
// a list of stops for a linear gradient.
// Gradient is a color gradient: linear (default), radial or conic.
type Gradient struct {
	// Type is linear, radial or conic (a circular gradient around the center,
	// starting in direction angle, counterclockwise).
	Type  string `yaml:"type" values:"linear,radial,conic,along,across"`
	Angle Angle  `yaml:"angle"`
	Stops []Stop `yaml:"stops"`
	// Steps divides the gradient into bands of plain colors: a number (at
	// least 2) or true for one band per stop.
	Steps *Steps `yaml:"steps"`
	// Blend is the fraction of each step used for a smooth transition into
	// the next one (0: plain bands, default; 1: no plain parts).
	Blend *float64 `yaml:"blend"`
	// Cyclic returns to the first color at the end of the gradient.
	Cyclic *bool          `yaml:"cyclic"`
	Center *GradientPoint `yaml:"center"`
	Radius *Length        `yaml:"radius"`
	Focus  *GradientPoint `yaml:"focus"`
	// Centered measures along gradients from the middle of the line to
	// both ends.
	Centered *bool `yaml:"centered"`
	// Caps solid draws the caps of a gradient along a line in the plain
	// colors of its ends (the gradient covers the line itself).
	Caps string `yaml:"caps" values:"gradient,solid"`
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
	Angle   *Angle   `yaml:"angle"`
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
	Enabled *bool `yaml:"enabled"`
	// DX, DY and Blur are lengths (relative: of their defaults 3, -3, 2).
	DX      *Length  `yaml:"dx"`
	DY      *Length  `yaml:"dy"`
	Blur    *Length  `yaml:"blur"`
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

// Glow is a soft colored light around an element (behind it); true enables
// the default glow, a color the default glow in this color.
type Glow struct {
	Enabled *bool `yaml:"enabled"`
	// Radius is how far the glow reaches beyond the outline (a length,
	// relative: of the default 8).
	Radius  *Length  `yaml:"radius"`
	Color   string   `yaml:"color"`
	Opacity *float64 `yaml:"opacity"`
}

func (g *Glow) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		var b bool
		if err := decodeScalar(n, &b); err == nil {
			g.Enabled = &b
			return nil
		}
		// a color
		g.Color = n.Value
		return nil
	}
	type plain Glow
	return decodeStrict(n, (*plain)(g))
}

// IsEnabled reports whether a glow should be drawn.
func (g *Glow) IsEnabled() bool {
	return g != nil && (g.Enabled == nil || *g.Enabled)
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
	Style string `yaml:"style"`
	Font  string `yaml:"font"`
	// Size is the font size, a length: a relative size refers to the size
	// that applies without it (of the defaults and styles, else the default
	// size 12, for captions 10).
	Size  *Length `yaml:"size"`
	Color string  `yaml:"color"`
	// Gradient paints the text with a color gradient over its box (instead
	// of Color).
	Gradient  *Gradient `yaml:"gradient"`
	Bold      *bool     `yaml:"bold"`
	Italic    *bool     `yaml:"italic"`
	Underline *bool     `yaml:"underline"`
	// LineHeight is the line distance as factor of the font size (default 1.2).
	LineHeight *float64 `yaml:"lineHeight"`
	// Scale stretches the text: a single factor or [sx, sy].
	Scale *Size `yaml:"scale"`
	// Align aligns the lines of the text block: left, center or right.
	Align string `yaml:"align" values:"left,center,right"`
	// Markup enables the inline formatting of the value: **bold**, *italic*,
	// __underline__, ^{superscript}, _{subscript} and [text]{settings} with
	// text settings or a named style; a backslash escapes the next character.
	Markup *bool `yaml:"markup"`
	// Script makes a part of a text given as list a superscript (super) or
	// subscript (sub).
	Script string `yaml:"script" values:"super,sub"`
	// Element is an element used as label instead of a text: it is placed
	// like a text box of its size (position, anchor, offset, rotate,
	// upright; at lines side, along and gap).
	Element *Element `yaml:"element"`
	// VAlign aligns the parts of a line with markup vertically: baseline
	// (default), top, middle or bottom of the line.
	VAlign string `yaml:"valign" values:"baseline,top,middle,bottom"`

	// Position is the anchor of the element the text is attached to
	// (shapes: center, n, ne, @30, ...; lines: start, mid, end, 30%).
	Position string `yaml:"position"`
	// Anchor is the point of the text box put onto the position
	// (center, n, ne, ...).
	Anchor string `yaml:"anchor" values:"c,center,n,ne,e,se,s,sw,w,nw"`
	// Inside places a caption inside the bounding box of its element at
	// its position (elements with around make room for it).
	Inside *bool `yaml:"inside"`
	// Orient is the orientation of a caption: horizontal (default), side
	// (turned by 90 degrees at the left and right side) or tangent (along
	// the tangent of the outline at its position).
	Orient string `yaml:"orient" values:"horizontal,side,tangent"`
	Offset *Vec2  `yaml:"offset"`
	// Rotate rotates the text relative to the element.
	Rotate *Angle `yaml:"rotate"`
	// Upright keeps the text horizontal for rotated elements.
	Upright *bool `yaml:"upright"`
	// Resizable selects whether the label is scaled with its element when
	// enclosing groups or instances are scaled (default true); false keeps
	// its size relative to the canvas.
	Resizable *bool `yaml:"resizable"`
	// Gap is the distance of a caption from the element's bounding box
	// (default 4), of a line text from the line (default 2) or of a label
	// from its position, away from its anchor (default 0).
	Gap *Length `yaml:"gap"`
	// Side places a text of a line above (default), below or centered on
	// the line.
	Side string `yaml:"side" values:"above,below,center"`
	// Along rotates a text of a line in the direction of the line (turned
	// to stay readable).
	Along *bool `yaml:"along"`
	// Follow sets a text of a line (or a label of a shape between two
	// points) character by character along the line (the outline), also
	// around curves; the lines of the text are stacked beside the line
	// (centered on it with side center).
	Follow *bool `yaml:"follow"`
	// Fit forces the rendered text lines to the computed width, even if
	// the viewer uses another font (glyphs are stretched or compressed).
	Fit *bool `yaml:"fit"`
	// Wrap wraps the lines of the text at spaces: a number is the maximal
	// width of the lines, true the width of the element (inside its
	// padding).
	Wrap *Wrap `yaml:"wrap" flag:"true"`

	// Background fills the text box.
	Background string `yaml:"background"`
	// Border draws a frame around the text box.
	Border *Stroke `yaml:"border"`
	// Padding is the distance between text and box border, a length (
	// relative: of the font size).
	Padding *Length `yaml:"padding"`
	// Radius rounds the corners of the text box, a length (relative: of the
	// smaller side of the box, 50%: round ends).
	Radius  *Length  `yaml:"radius"`
	Opacity *float64 `yaml:"opacity"`
}

// Sector is a sector of a shape: the angles (degrees, counterclockwise, 0
// is east) seen from the center, an anchor of the shape (default: the
// center of its box). Inner cuts out the inner part (a ring segment):
// the fraction of the distance from the center to the outline.
type Sector struct {
	From   Angle    `yaml:"from"`
	To     Angle    `yaml:"to"`
	Center string   `yaml:"center"`
	Inner  *float64 `yaml:"inner"`
	// Chord closes the arc with the chord between its ends instead of
	// the rays to the center (a circular segment).
	Chord *bool `yaml:"chord"`
}

// Crop clips the drawing of an element: to its bounding box reduced by
// Inset (or the insets N, E, S, W of the sides; relative: of the width or
// height), with Shape rect (default, optionally with rounded Corners),
// circle or ellipse (in the reduced box); or to the closed polyline through
// Points (point expressions like via of lines; Route curved: a closed
// spline, Points are vectors relative to the center of the element). A
// scalar is the inset of all sides.
type Crop struct {
	Inset   *Length  `yaml:"inset"`
	N       *Length  `yaml:"n"`
	E       *Length  `yaml:"e"`
	S       *Length  `yaml:"s"`
	W       *Length  `yaml:"w"`
	Shape   string   `yaml:"shape" values:"rect,circle,ellipse,outline"`
	Corners *Length  `yaml:"corners"`
	Points  []*Point `yaml:"points"`
	Route   string   `yaml:"route" values:"straight,curved"`
	// AdjustAnchors makes the visible part the outline of the element
	// (default): anchors, the clipping of lines, the size and the labels
	// refer to it; false keeps those of the uncropped element.
	AdjustAnchors *bool `yaml:"adjustAnchors"`
	// Invert keeps everything except the region (a hole); the anchors stay
	// those of the element.
	Invert *bool `yaml:"invert"`
	// Transparency makes the region (with Invert the rest) transparent
	// instead of cutting: 100% removes it, 70% keeps it 30% visible; the
	// anchors stay those of the element.
	Transparency *float64 `yaml:"transparency"`
	// Fade is the width of a soft edge of the region.
	Fade *Length `yaml:"fade"`
	// Blur draws the region (with Invert the rest) blurred instead of
	// cutting: the radius of the blur; the anchors stay those of the
	// element. With Transparency the blurred part is also transparent.
	Blur *Length `yaml:"blur"`
	// Border draws the edge of the region with this stroke.
	Border *Stroke `yaml:"border"`
}

func (c *Crop) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		var l Length
		if err := l.UnmarshalYAML(n); err != nil {
			return err
		}
		c.Inset = &l
		return nil
	}
	type plain Crop
	return decodeStrict(n, (*plain)(c))
}

// WarpTexts is the mapping of the texts of a warped or distorted element.
type WarpTexts string

const (
	WarpChars   WarpTexts = "chars"
	WarpOutline WarpTexts = "outline"
	WarpKeep    WarpTexts = "keep"
)

// UnmarshalYAML reads chars, outline, keep or a boolean (true is chars,
// false keep).
func (w *WarpTexts) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		switch strings.ToLower(strings.TrimSpace(n.Value)) {
		case "true", "chars":
			*w = WarpChars
			return nil
		case "false", "keep":
			*w = WarpKeep
			return nil
		case "outline":
			*w = WarpOutline
			return nil
		}
	}
	return Errorf(PosOf(n), "warpTexts: chars, outline, keep or a boolean expected")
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
		if err := textError(n, ""); err != nil {
			return err
		}
		t.Value = textLiteral(n)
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
	if err := decodeStrict(n, (*plain)(t)); err != nil {
		return err
	}
	if v := mapValue(n, "value"); v != nil && v.Kind == yaml.ScalarNode {
		t.Value = textLiteral(v)
	}
	return nil
}

// textLiteral returns the text of a scalar given for a text: a literal
// without its leading backslash (\5mm is 5mm), a text value as it is.
func textLiteral(n *yaml.Node) string {
	if n.Style&yaml.TaggedStyle != 0 {
		return n.Value
	}
	return Unescape(n.Value)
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
	Color string `yaml:"color"`
	// Size (length) and Width of the symbol, lengths: relative ones refer
	// to the default (size: 6 + 3 times the stroke width, width: 70% of the
	// size).
	Size  *Length `yaml:"size"`
	Width *Length `yaml:"width"`

	// Hotspot is the point of the symbol put onto the line end: an anchor
	// of the symbol, optionally with vectors added, given for a horizontal
	// line ending on the right (n: the symbol is below the line). Default:
	// the tip of arrow heads, the center of other symbols.
	Hotspot string `yaml:"hotspot" values:"c,center,n,ne,e,se,s,sw,w,nw"`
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
	Anchor string `yaml:"anchor" values:"c,center,n,ne,e,se,s,sw,w,nw"`
	Rotate *Angle `yaml:"rotate"`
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
	Size  *Length `yaml:"size"`
	Width *Length `yaml:"width"`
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
		if t.ConvertibleTo(textType) && k.Value == "value" {
			// the content of a text: the value of an expression must be a text
			if err := textError(n.Content[i+1], k.Value+": "); err != nil {
				return err
			}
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
	"rect", "rectangle", "box", "square", "text", "curvedtext", "circle", "ellipse", "oval",
	"triangle", "trapezoid", "diamond", "rhombus", "polygon", "ngon", "pentagon", "hexagon",
	"octagon", "star", "path", "image", "picture", "group", "union", "cut", "intersection", "align", "table", "tree", "graph",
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
	if s == nil || (s.Pattern == "" && len(s.Bitmap) == 0 && s.Gradient == nil && s.Tile == nil) {
		return nil
	}
	return &Fill{Color: s.Color, Pattern: s.Pattern, Bitmap: s.Bitmap, Background: s.Background, Scale: s.Scale, Rotate: s.Rotate, Gradient: s.Gradient, Tile: s.Tile}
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
	X, Y *Length
}

// Apply returns the distances for the base lengths per axis (the values
// for 100%), def for an axis without distance.
func (g *Gap) Apply(def, bx, by float64) (float64, float64) {
	if g == nil {
		return def, def
	}
	return LengthOf(g.X, def, bx), LengthOf(g.Y, def, by)
}

func (g *Gap) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		var l Length
		if err := l.UnmarshalYAML(n); err != nil {
			return err
		}
		x, y := l, l
		g.X, g.Y = &x, &y
		return nil
	case yaml.SequenceNode:
		if len(n.Content) != 2 {
			return Errorf(PosOf(n), "gap: exactly two values [x, y] expected")
		}
		var x, y Length
		if err := x.UnmarshalYAML(n.Content[0]); err != nil {
			return err
		}
		if err := y.UnmarshalYAML(n.Content[1]); err != nil {
			return err
		}
		g.X, g.Y = &x, &y
		return nil
	case yaml.MappingNode:
		var p struct {
			X *Length `yaml:"x"`
			Y *Length `yaml:"y"`
		}
		if err := decodeStrict(n, &p); err != nil {
			return err
		}
		g.X, g.Y = p.X, p.Y
		return nil
	}
	return Errorf(PosOf(n), "gap: a length, [x, y] or {x: .., y: ..} expected")
}

// Cell is the cell size function per axis: one name for both axes or
// {x: .., y: ..}.
type Cell struct {
	X string `yaml:"x" values:"pack,max,min,avg"`
	Y string `yaml:"y" values:"pack,max,min,avg"`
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

// Fade is an opacity gradient of an element: linear (default, in
// direction angle), radial (from the center), along (lines: from the
// start to the end, following bends) or across (lines: from the middle to
// the edges of the stroke). Centered measures linear and along fades from
// the middle to both ends. The short forms are a list of stops or a
// single opacity (fading from 1 to it).
type Fade struct {
	Type     string     `yaml:"type" values:"linear,radial,conic,along,across"`
	Angle    *Angle     `yaml:"angle"`
	Stops    []FadeStop `yaml:"stops"`
	Centered *bool      `yaml:"centered"`
	// Center, Radius, Focus, Steps, Blend and Cyclic like for gradients.
	Center *GradientPoint `yaml:"center"`
	Radius *Length        `yaml:"radius"`
	Focus  *GradientPoint `yaml:"focus"`
	Steps  *Steps         `yaml:"steps"`
	Blend  *float64       `yaml:"blend"`
	Cyclic *bool          `yaml:"cyclic"`
}

func (f *Fade) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		var s FadeStop
		if err := n.Decode(&s); err != nil {
			return err
		}
		f.Stops = []FadeStop{{Opacity: 1}, s}
		return nil
	case yaml.SequenceNode:
		return n.Decode(&f.Stops)
	}
	type plain Fade
	return decodeStrict(n, (*plain)(f))
}

// Blur is the blur of an element: a radius (the short form, the element
// evenly blurred) or a blur gradient like a fade: linear (default, in
// direction angle), radial (from the center), along (lines: from the start
// to the end) or across (lines: from the middle to the edges of the
// stroke), the stops are radii (a list is the short form of a linear
// gradient). Radius alone with a type is the gradient from sharp to
// blurred with this radius.
type Blur struct {
	Radius   *Length    `yaml:"radius"`
	Type     string     `yaml:"type" values:"linear,radial,conic,along,across"`
	Angle    *Angle     `yaml:"angle"`
	Stops    []BlurStop `yaml:"stops"`
	Centered *bool      `yaml:"centered"`
	// Center, Focus, Steps, Blend and Cyclic like for gradients (Radius is
	// the blur radius: the radius of a radial blur is Extent).
	Center *GradientPoint `yaml:"center"`
	Extent *Length        `yaml:"extent"`
	Focus  *GradientPoint `yaml:"focus"`
	Steps  *Steps         `yaml:"steps"`
	Blend  *float64       `yaml:"blend"`
	Cyclic *bool          `yaml:"cyclic"`
}

func (b *Blur) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		b.Radius = &Length{}
		return n.Decode(b.Radius)
	case yaml.SequenceNode:
		return n.Decode(&b.Stops)
	}
	type plain Blur
	return decodeStrict(n, (*plain)(b))
}

// MarshalYAML writes an even blur as its radius.
func (b Blur) MarshalYAML() (any, error) {
	if b.Type == "" && b.Angle == nil && b.Stops == nil && b.Centered == nil && b.Center == nil && b.Extent == nil && b.Focus == nil && b.Steps == nil && b.Blend == nil && b.Cyclic == nil && b.Radius != nil {
		return b.Radius, nil
	}
	type plain Blur
	return plain(b), nil
}

// IsGradient tells whether the blur is a gradient.
func (b *Blur) IsGradient() bool {
	return b != nil && (b.Type != "" || b.Angle != nil || b.Stops != nil || b.Centered != nil)
}

// BlurStop is a stop of a blur gradient: a radius (a length) with an
// optional offset ("6 30%").
type BlurStop struct {
	Radius Length   `yaml:"radius"`
	Offset *float64 `yaml:"offset"`
}

func (s *BlurStop) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		f := strings.Fields(n.Value)
		if len(f) == 0 || len(f) > 2 {
			return fmt.Errorf("blur stop %q: a radius and an optional offset expected", n.Value)
		}
		if err := (&yaml.Node{Kind: yaml.ScalarNode, Value: f[0]}).Decode(&s.Radius); err != nil {
			return fmt.Errorf("blur stop %q: invalid radius", n.Value)
		}
		if len(f) == 2 {
			o, err := ParseOffset(f[1])
			if err != nil {
				return fmt.Errorf("blur stop %q: invalid offset", n.Value)
			}
			s.Offset = &o
		}
		return nil
	}
	type plain BlurStop
	return decodeStrict(n, (*plain)(s))
}

// FadeStop is a stop of a fade: an opacity (0.5 or 50%) with an optional
// offset ("0.5 30%").
type FadeStop struct {
	Opacity float64  `yaml:"opacity"`
	Offset  *float64 `yaml:"offset"`
}

func (s *FadeStop) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		f := strings.Fields(n.Value)
		if len(f) == 0 || len(f) > 2 {
			return fmt.Errorf("fade stop %q: an opacity and an optional offset expected", n.Value)
		}
		v, err := ParseOffset(f[0])
		if err != nil {
			return fmt.Errorf("fade stop %q: invalid opacity", n.Value)
		}
		s.Opacity = v
		if len(f) == 2 {
			o, err := ParseOffset(f[1])
			if err != nil {
				return fmt.Errorf("fade stop %q: invalid offset", n.Value)
			}
			s.Offset = &o
		}
		return nil
	}
	type plain FadeStop
	return decodeStrict(n, (*plain)(s))
}

// Project wraps an element around a surface seen from the front (an
// orthographic view): the middle of the element is in front, its width
// covers the angle Wrap of the surface. Axis is the direction of the axis
// of cylinders and cones, Tilt looks at them from above (positive) or
// below, Top is the radius at the narrow end of a cone relative to the
// wide one. The short form is the shape.
type Project struct {
	Shape string   `yaml:"shape" values:"sphere,cylinder,cone"`
	Axis  string   `yaml:"axis" values:"vertical,horizontal"`
	Wrap  *Angle   `yaml:"wrap"`
	Tilt  *Angle   `yaml:"tilt"`
	Top   *float64 `yaml:"top"`
}

func (p *Project) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		p.Shape = n.Value
		return nil
	}
	type plain Project
	return decodeStrict(n, (*plain)(p))
}
