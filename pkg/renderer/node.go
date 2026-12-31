package renderer

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

type kind int

const (
	shapeKind kind = iota
	lineKind
	pointKind
	instKind
)

const (
	unresolved = iota
	resolving
	resolved
	// deferred: a line referring to an element outside of its component
	// (element parameter), resolved after the layout of the drawing
	deferred
)

// node is an element of the picture with its computed geometry.
//
// Every node lives in a scope (the top level picture or the inside of a
// component instance). Shapes are described in their own local coordinate
// system; center, rot and scale map it into the coordinate system of the
// scope. Lines are described directly in scope coordinates.
type node struct {
	fixedCompass    bool   // compass anchors in the directions of the scope
	defAnchor       string // instances: the default anchor of the component
	upright         bool   // drawn with the orientation relative to the canvas
	keepSize        bool   // drawn with the size relative to the canvas
	built, building bool
	// outward is set for groups whose elements refer to elements outside of
	// the group: such groups are positioned by their content.
	outward     string
	field       string                // field currently evaluated (for errors)
	def         string                // component name of instances
	defComp     *spec.Component       // the component of instances
	outlineName string                // instances: the element giving the outline
	anchorsOf   string                // instances: the element offering further named anchors
	private     map[string]bool       // instances: the private elements of the component
	endsAt      *endsPlacement        // instances placed with from and to
	defPos      spec.Pos              // position of the component
	exports     map[string]expr.Value // exported values of instances
	idx         int
	scope       *scope
	el          *spec.Element
	styles      *spec.Styles // style scope of the element and its content
	name        string
	typ         string
	kind        kind

	w, h    float64
	lc      geom.Vec   // local center (origin, except for instances)
	verts   []geom.Vec // local vertices, nil for ellipses
	outline *geom.Path // local outline
	shape   *geom.Path // drawn outline if it differs (outer strokes)
	// strokeRuns is the stroked part of the outline of shapes with open
	// edges (nil: the outline)
	strokeRuns *geom.Path
	// image is the image of an image element
	image *imageData
	// imgWarp is the deformation of an image
	imgWarp *imageWarp
	// crop is the clipping of a cropped shape or instance (crop, the
	// sector of a group or an instance): outline, w, h and lc are those of
	// the visible part then
	crop *cropGeom

	center geom.Vec
	rot    float64
	scale  float64
	// labelHost is the element an element label belongs to, labelText its
	// text settings (placement)
	labelHost *node
	labelText *spec.Text
	// lanes are the lanes of a line with lanes (the line itself is not
	// drawn), laneHost is the line a lane belongs to, laneOff its offset
	// (to the left of the direction), laneRev reverses it
	lanes    []*node
	laneHost *node
	laneOff  float64
	laneRev  bool
	// the resolved ends, the route, closed and the end directions of a
	// line with lanes
	laneEnds   [2]endpoint
	laneRoute  string
	laneClosed bool
	laneDirs   [2]geom.Vec
	// blockEnds are the outlines the ends of a block arrow are clipped at
	// (clip mode), nil for other ends
	blockEnds [2]*blockEnd
	state     int

	// lines
	pts []geom.Vec // end points and via points (scope coordinates)
	// track is the polyline along the line (scope coordinates): the points,
	// or the flattened curve of curved lines
	track []geom.Vec
	path  *geom.Path // drawn path (scope coordinates)
	heads []*head
	// trackOnly: only the track of the line is computed (the arms of
	// branched block arrows)
	trackOnly bool
	// junction is the point where a branched line branches
	junction *geom.Vec
	// starts and ends are the ends of the arms of a branched line
	starts, ends []geom.Vec
	// arms are the lines of the arms of a branched line (not of block
	// arrows): the scene (PowerPoint shapes) draws them as lines
	arms []*node
	// between marks a shape between two points (from and to): pts and
	// track are the line between its spots, its labels are placed like
	// those of lines
	between bool
	// warpPath is the path of a warped element (local coordinates, inner
	// coordinates of groups and instances), drawn with warp.stroke
	warpPath []geom.Vec
	// orig is the geometry of a warped or distorted element before, for
	// the anchors of the original (anchorBase: original)
	orig *origGeom
	// pre is the geometry before warping or distorting and the map of
	// all deformations (for element labels)
	pre *origGeom
	// attached are the elements the ends of a line are attached to
	attached [2]*node
	// curved are the characters of a curvedtext, curvedBand the band
	// around them (local coordinates), curvedBlock the laid out text
	curved      []curvedGlyph
	curvedBand  []geom.Vec
	curvedBlock *textBlock
	// wholeText is the mapping of the text of a warped or distorted
	// element mapped as a whole (warpTexts: outline)
	wholeText *wholeText
	// textGrad is the gradient of the text in its own coordinates when
	// the element is mirrored (textGradSet), see textGradient
	textGrad    *spec.Gradient
	textGradSet bool
	// keptAt is the mapped point the text of a warped or distorted
	// element is placed at that keeps its texts (warpTexts: keep)
	keptAt *geom.Vec

	// component instances
	inner *scope
	// arranged describes the elements of align and table elements
	arranged *arrangement
	open     bool // elements are ordered in the enclosing context
	// framed: a group with fill or stroke, its outline is a frame drawn
	// below its elements
	framed  bool
	anchors map[string]*spec.Point
	// fixed are named anchors given as fixed points (paths: points of
	// their path data, transformed like the path)
	fixed map[string]geom.Vec
}

// path returns the qualified name of the node.
func (n *node) qualified() string {
	name := n.name
	if name == "" {
		name = fmt.Sprintf("#%d", n.idx+1)
	}
	if n.scope != nil && n.scope.owner != nil {
		return n.scope.owner.qualified() + "." + name
	}
	return name
}

func (n *node) String() string {
	if n == nil {
		return "anchor definition"
	}
	if n.name != "" || n.typ == "" {
		return fmt.Sprintf("element %q", n.qualified())
	}
	return fmt.Sprintf("element %s (%s)", n.qualified(), n.typ)
}

var compass = map[string]geom.Vec{
	"n": {0, -1}, "north": {0, -1}, "top": {0, -1},
	"s": {0, 1}, "south": {0, 1}, "bottom": {0, 1},
	"e": {1, 0}, "east": {1, 0}, "right": {1, 0},
	"w": {-1, 0}, "west": {-1, 0}, "left": {-1, 0},
	"ne": {1, -1}, "northeast": {1, -1},
	"nw": {-1, -1}, "northwest": {-1, -1},
	"se": {1, 1}, "southeast": {1, 1},
	"sw": {-1, 1}, "southwest": {-1, 1},
	"c": {0, 0}, "center": {0, 0},
}

var opposite = map[string]string{"e": "w", "w": "e", "n": "s", "s": "n"}

var flowDirs = map[string]string{"right": "e", "left": "w", "up": "n", "down": "s"}

func f(p *float64, def float64) float64 {
	if p == nil {
		return def
	}
	return *p
}

func dims(el *spec.Element, dw, dh float64) (float64, float64) {
	w, h := dw, dh
	// (relative sizes are resolved by resolveSizes)
	if el.Size != nil {
		w, h = el.Size.W.Value, el.Size.H.Value
	}
	if el.Radius != nil {
		w, h = 2*el.Radius.Value, 2*el.Radius.Value
	}
	if el.Width != nil {
		w = el.Width.Value
	}
	if el.Height != nil {
		h = el.Height.Value
	}
	return w, h
}

// fitLabel returns the default size of a shape (dw x dh) adapted to its
// label (autosize, like PIC) by the field fit (see spec.FitPlanOf): the
// sides the shape adapts in follow the label (by default the sides not
// given grow), in the sides the label adapts in it is scaled to the
// shape (fit: label). Not for a label outside, along the outline, or an
// element as label. form is the outline: rect, square, circle, ellipse or
// diamond; a box with a wrapped label grows only in its height, its label
// is only scaled in the height given.
//
// form poly: a convex polygon, the vertices for a size w x h by verts.
func (n *node) fitLabel(dw, dh float64, form string, verts ...func(w, h float64) []geom.Vec) (float64, float64, error) {
	el := n.el
	t := el.Text
	if t == nil || t.Value == "" || t.Element != nil ||
		(t.Along != nil && *t.Along) || (t.Follow != nil && *t.Follow) ||
		n.scope == nil || n.scope.l == nil {
		return dw, dh, nil
	}
	switch strings.ToLower(t.Position) {
	case "", "c", "center", "middle":
	default:
		return dw, dh, nil
	}
	fixedW := el.Width != nil || el.Size != nil || el.Radius != nil
	fixedH := el.Height != nil || el.Size != nil || el.Radius != nil
	p := spec.FitPlanOf(el.Fit, fixedW, fixedH)
	// a given side cannot follow the label
	if fixedW && p.Width == "shape" {
		p.Width = "none"
	}
	if fixedH && p.Height == "shape" {
		p.Height = "none"
	}
	if p.Off() {
		return dw, dh, nil
	}
	aw, ah := dims(el, dw, dh)
	if t.Wrap != nil {
		// a wrapped text: only a box adapts, in its height (the width
		// wraps the text)
		if form != "rect" {
			return dw, dh, nil
		}
		p.Width = "none"
		if p.Height == "label" && !fixedH {
			p.Height = "none"
		}
	}
	layout := func(k float64) (*textBlock, float64, float64, error) {
		var avail []float64
		if t.Wrap != nil {
			avail = []float64{aw / k}
		}
		b, err := n.scope.l.layoutText(t, false, n.styles, avail...)
		if err != nil {
			return nil, 0, 0, fmt.Errorf("%s: %w", n, err)
		}
		// the text with a margin to the outline: the padding of the text (in
		// the text box already), else half the font size
		m := 0.5 * b.fs.size
		if t.Padding != nil {
			m = 0
		}
		cw := (b.bw + 2*m) * b.fs.sx
		ch := (b.bh + 2*m) * b.fs.sy
		if t.Scale != nil {
			cw *= t.Scale.W
			ch *= t.Scale.H
		}
		r := 0.0
		if t.Rotate != nil {
			r = t.Rotate.Degrees()
		}
		if el.Flip != nil && textsOf(el, textsOutline) == textsKept {
			// a label not mirrored with the flipped shape: seen from the
			// shape before the mirroring it is mirrored at the axis (the
			// box rotated by twice the axis)
			r = 2*el.Flip.Axis - r
		}
		if r != 0 {
			// a rotated label: the box around the rotated text
			cw, ch = rotatedBox(cw, ch, r)
		}
		return b, cw, ch, nil
	}
	b, cw, ch, err := layout(1)
	if err != nil {
		return 0, 0, err
	}

	// the forms with one size (square, circle): one side
	single := form == "square" || form == "circle"
	if single {
		switch {
		case p.Width == "label" || p.Height == "label":
			p.Width, p.Height = "label", "label"
		case p.Width == "shape" || p.Height == "shape":
			p.Width, p.Height = "shape", "shape"
		}
	}
	k0 := 1.0 // the room of the label in a side of an ellipse or diamond
	switch form {
	case "ellipse":
		k0 = math.Sqrt2
	case "diamond":
		k0 = 2
	}
	var fits func(w, h, k float64) bool // for poly
	if form == "poly" {
		fits = func(w, h, k float64) bool {
			vs := verts[0](w, h)
			// the label is placed at the centroid (the visual center)
			return boxInConvex(vs, geom.Centroid(vs), k*cw/2, k*ch/2)
		}
	}

	// the scale of the label: by the sides it adapts in
	k := 1.0
	if p.Scales() {
		kfit := math.Inf(1)
		lim := func(v float64) {
			if v < kfit {
				kfit = v
			}
		}
		switch form {
		case "rect":
			if t.Wrap != nil {
				// the wrapped text in the height: the scale found by bisection
				ok := func(k float64) bool {
					_, _, h, err := layout(k)
					return err == nil && k*h <= ah
				}
				lo, hi := 0.01, 64.0
				if ok(hi) {
					lo = hi
				}
				for i := 0; i < 40 && hi-lo > 1e-4; i++ {
					if m := (lo + hi) / 2; ok(m) {
						lo = m
					} else {
						hi = m
					}
				}
				lim(lo)
				break
			}
			if p.Width == "label" {
				lim(aw / cw)
			}
			if p.Height == "label" {
				lim(ah / ch)
			}
		case "square":
			lim(aw / math.Max(cw, ch))
		case "circle":
			lim(aw / math.Hypot(cw, ch))
		case "ellipse", "diamond":
			switch {
			case p.Width == "label" && p.Height == "label":
				if form == "ellipse" {
					lim(1 / math.Hypot(cw/aw, ch/ah))
				} else {
					lim(1 / (cw/aw + ch/ah))
				}
			case p.Width == "label":
				lim(aw / (k0 * cw))
			default:
				lim(ah / (k0 * ch))
			}
		case "poly":
			lo, hi := 0.0, 64.0
			for i := 0; i < 50; i++ {
				if m := (lo + hi) / 2; fits(aw, ah, m) {
					lo = m
				} else {
					hi = m
				}
			}
			lim(lo)
		}
		switch p.Label {
		case "grow":
			k = math.Max(1, kfit)
		case "shrink":
			k = math.Min(1, kfit)
		default:
			k = kfit
		}
		if fs := b.fs.size; fs > 0 {
			if p.Min > 0 && k*fs < p.Min {
				k = p.Min / fs
			}
			if p.Max > 0 && k*fs > p.Max {
				k = p.Max / fs
			}
		}
		if k > 0 && !math.IsInf(k, 0) && math.Abs(k-1) > 1e-9 {
			// the label scaled (a copy of the text)
			nt := *t
			s := spec.Size{W: k, H: k}
			if t.Scale != nil {
				s = spec.Size{W: t.Scale.W * k, H: t.Scale.H * k}
			}
			nt.Scale = &s
			el.Text = &nt
		} else {
			k = 1
		}
	}

	// the sides the shape adapts in: the size needed by the scaled label,
	// in the direction of fit (grow: at least the default size)
	adapt := func(def, need float64) float64 {
		switch p.Shape {
		case "shrink":
			return math.Min(def, need)
		case "both":
			return need
		}
		return math.Max(def, need)
	}
	sw, sh := p.Width == "shape", p.Height == "shape"
	if !sw && !sh {
		return dw, dh, nil
	}
	lw, lh := k*cw, k*ch
	w, h := dw, dh
	switch form {
	case "rect":
		if sw {
			w = adapt(dw, lw)
		}
		if sh {
			h = adapt(dh, lh)
		}
	case "square":
		d := adapt(dw, math.Max(lw, lh))
		return d, d, nil
	case "circle":
		d := adapt(dw, math.Hypot(lw, lh))
		return d, d, nil
	case "poly":
		// the free sides scaled until the label fits
		size := func(s float64) (float64, float64) {
			w, h := aw, ah
			if sw {
				w = dw * s
			}
			if sh {
				h = dh * s
			}
			return w, h
		}
		ok := func(s float64) bool { w, h := size(s); return fits(w, h, k) }
		hi := 1.0
		for !ok(hi) {
			if hi > 64 {
				return dw, dh, nil // no size fits (a fixed side too small)
			}
			hi *= 2
		}
		lo := 0.0
		for i := 0; i < 40; i++ {
			if s := (lo + hi) / 2; ok(s) {
				hi = s
			} else {
				lo = s
			}
		}
		nw, nh := size(hi)
		if sw {
			w = adapt(dw, nw)
		}
		if sh {
			h = adapt(dh, nh)
		}
	case "ellipse", "diamond":
		// the corners of the text box on the outline: x/a + y/b <= 1
		// (diamond) or (x/a)² + (y/b)² <= 1 (ellipse)
		other := func(c, fixed, oc float64) float64 {
			if c >= fixed {
				return oc * 2
			}
			if form == "diamond" {
				return oc / (1 - c/fixed)
			}
			return oc / math.Sqrt(1-(c/fixed)*(c/fixed))
		}
		switch {
		case sw && sh:
			// both free: in the ratio of the text box
			w, h = adapt(dw, k0*lw), adapt(dh, k0*lh)
		case sh:
			h = adapt(dh, other(lw, aw, lh))
		default:
			w = adapt(dw, other(lh, ah, lw))
		}
	}
	return w, h, nil
}

func diameter(el *spec.Element, def float64) float64 {
	switch {
	case el.Radius != nil:
		return 2 * el.Radius.Value
	case el.Width != nil:
		return el.Width.Value
	case el.Height != nil:
		return el.Height.Value
	case el.Size != nil:
		return el.Size.W.Value
	}
	return def
}

func rectVerts(w, h float64) []geom.Vec {
	return []geom.Vec{{-w / 2, -h / 2}, {w / 2, -h / 2}, {w / 2, h / 2}, {-w / 2, h / 2}}
}

func regularVerts(n int, w, h, start float64) []geom.Vec {
	var res []geom.Vec
	for i := 0; i < n; i++ {
		// clockwise, like the vertices of all other shapes
		d := geom.Dir(start - float64(i)*360/float64(n))
		res = append(res, geom.Vec{X: d.X * w / 2, Y: d.Y * h / 2})
	}
	return res
}

// build computes the local geometry of an element.
func (n *node) build() error {
	if err := n.resolveSizes(); err != nil {
		return err
	}
	if err := n.buildShape(); err != nil {
		return err
	}
	if err := n.checkFields(); err != nil {
		return err
	}
	if n.kind != lineKind {
		if err := n.applyWave(); err != nil {
			return err
		}
		// lines are deformed when their points are known
		if err := n.applyWarp(); err != nil {
			return err
		}
	}
	if n.el.Scope != "" {
		// not resolved: in the elements of a component
		return fmt.Errorf("%s: scope %s: scopes of instances are only possible in the document, its groups and scopes, not in components", n, n.el.Scope)
	}
	if n.kind == lineKind && n.el.Resizable != nil && !*n.el.Resizable {
		return fmt.Errorf("%s: resizable: false is not possible for lines (they follow their points)", n)
	}
	if n.kind == lineKind && n.el.Warpable != nil && !*n.el.Warpable {
		return fmt.Errorf("%s: warpable: false is not possible for lines (they follow their points)", n)
	}
	if err := n.alignStroke(); err != nil {
		return err
	}
	return n.applyCrop()
}

// alignStroke makes the outer edge of an outer stroke the outline of the
// shape: anchors, clipping, flow and size refer to it. The given outline
// is kept for drawing.
func (n *node) alignStroke() error {
	n.shape = nil
	if n.kind != shapeKind || n.outline == nil {
		return nil
	}
	st, err := strokeOf(n.el.Stroke, n.stroked())
	if err != nil {
		return fmt.Errorf("%s: %w", n, err)
	}
	if st.none || st.align != "outer" {
		return nil
	}
	n.shape = n.outline
	n.outline = geom.Polygon(geom.Offset(n.outline.Flat, st.width, st.join, 4), true, nil)
	n.w += 2 * st.width
	n.h += 2 * st.width
	return nil
}

// drawn returns the outline to draw (without an outer stroke).
func (n *node) drawn() *geom.Path {
	if n.shape != nil {
		return n.shape
	}
	return n.outline
}

func (n *node) buildShape() error {
	el := n.el
	n.name = el.Name
	n.typ = strings.ToLower(el.Type)
	if n.typ == "" {
		if el.From != nil || el.To != nil {
			n.typ = "line"
		} else if el.Elements != nil {
			n.typ = "group"
		} else {
			n.typ = "rect"
		}
	}
	n.rot = spec.AngleOf(el.Rotate, 0)
	n.upright = el.Upright != nil && *el.Upright
	n.keepSize = n.typ == "text" && !n.scope.scalesTexts()
	if el.Resizable != nil {
		n.keepSize = !*el.Resizable
	}
	switch strings.ToLower(el.Compass) {
	case "", "rotated":
	case "fixed":
		n.fixedCompass = true
	default:
		return fmt.Errorf("%s: invalid compass %q (use rotated or fixed)", n, el.Compass)
	}
	n.scale = f(el.Scale, 1)
	if n.scale <= 0 {
		return fmt.Errorf("%s: scale must be positive", n)
	}
	if el.Around == nil && (el.MinSize != nil || el.MinWidth != nil || el.MinHeight != nil) {
		return fmt.Errorf("%s: minSize, minWidth and minHeight are only possible with around", n)
	}
	arranged := n.typ == "align" || n.typ == "table" || n.typ == "tree" || n.typ == "graph"
	if el.Children != nil {
		return fmt.Errorf("%s: children are only possible for the nodes of a tree (type tree)", n)
	}
	if (el.Avoid != nil || el.EdgeLength != nil || el.Groups != nil || el.GroupEdges != "" || el.GroupLayout != "" || el.Collapsed != nil || el.GroupDefaults != nil || el.GroupLinks != nil || el.Nodes != nil || el.EdgeDefaults != nil || el.LinkCounts != nil) && n.typ != "graph" {
		return fmt.Errorf("%s: nodes, edgeDefaults, linkCounts, avoid, edgeLength, groups, groupEdges, groupLayout, groupDefaults, groupLinks and collapsed are only possible for graphs (and their groups)", n)
	}
	if el.MinLength != nil && (n.scope == nil || n.scope.owner == nil || n.scope.owner.typ != "graph") {
		return fmt.Errorf("%s: minLength is only possible for the edges of graphs", n)
	}
	if el.Block != nil && n.typ != "line" && n.typ != "arrow" && n.typ != "connector" {
		return fmt.Errorf("%s: block is only possible for lines", n)
	}
	if el.Taper != nil && el.Block == nil {
		return fmt.Errorf("%s: taper is only possible for block arrows (block)", n)
	}
	if el.Members != nil && n.typ != "graph" {
		return fmt.Errorf("%s: members are only possible for the groups of graphs", n)
	}
	if el.Edges != nil && n.typ != "tree" && n.typ != "graph" {
		return fmt.Errorf("%s: edges are only possible for trees and graphs", n)
	}
	if el.Edges != nil && n.typ == "tree" && el.Edges.Spec == nil {
		return fmt.Errorf("%s: edges: the line specification of the edges of a tree expected (a mapping)", n)
	}
	if !arranged && (el.Rows != nil || el.Cell != nil || el.CellAnchor != "") {
		return fmt.Errorf("%s: rows, cell and cellAnchor are only possible for align and table", n)
	}
	if !arranged && el.Gap != nil && el.Around == nil && el.From == nil && el.To == nil && n.typ != "line" && n.typ != "arrow" && n.typ != "connector" {
		return fmt.Errorf("%s: gap is only possible with around, for lines, shapes between two points and for align and table", n)
	}
	if n.typ != "group" && n.typ != "path" && !arranged && len(el.Anchors) > 0 {
		return fmt.Errorf("%s: anchors are only possible for groups and paths (paths: points of their path data)", n)
	}
	if n.typ != "group" && !isBoolean(n.typ) && !arranged && (el.Elements != nil || el.Flow != "" || el.FlowGap != nil) {
		return fmt.Errorf("%s: elements, flow and flowGap are only possible for groups, unions, cuts and intersections", n)
	}
	if (el.Spots != nil || el.Thickness != nil) && (el.From == nil || el.To == nil) {
		return fmt.Errorf("%s: spots and thickness are only possible for shapes with from and to", n)
	}
	ellipse := false
	switch n.typ {
	case "line", "arrow", "connector":
		if el.Spots != nil || el.Thickness != nil {
			return fmt.Errorf("%s: spots and thickness are only possible for shapes with from and to (lines: block)", n)
		}
		n.kind = lineKind
		n.scale = 1
		return nil
	case "point", "coordinate":
		n.kind = pointKind
		n.outline = &geom.Path{}
		return nil
	case "rect", "rectangle", "box":
		dw, dh, err := n.fitLabel(80, 50, "rect")
		if err != nil {
			return err
		}
		n.w, n.h = dims(el, dw, dh)
		n.verts = rectVerts(n.w, n.h)
	case "square":
		dw, _, err := n.fitLabel(50, 50, "square")
		if err != nil {
			return err
		}
		d := diameter(el, dw)
		n.w, n.h = d, d
		n.verts = rectVerts(d, d)
	case "text":
		aw, _ := dims(el, 0, 0)
		w, h, err := n.scope.l.textBoxSize(el.Text, aw, n.styles)
		if err != nil {
			return fmt.Errorf("%s: %w", n, err)
		}
		n.w, n.h = dims(el, w, h)
		n.verts = rectVerts(n.w, n.h)
	case "circle":
		dw, _, err := n.fitLabel(50, 50, "circle")
		if err != nil {
			return err
		}
		d := diameter(el, dw)
		n.w, n.h = d, d
		ellipse = true
	case "ellipse", "oval":
		dw, dh, err := n.fitLabel(80, 50, "ellipse")
		if err != nil {
			return err
		}
		n.w, n.h = dims(el, dw, dh)
		ellipse = true
	case "triangle":
		apex := f(el.Apex, 0.5)
		dw, dh, err := n.fitLabel(60, 50, "poly", func(w, h float64) []geom.Vec {
			return []geom.Vec{{X: -w/2 + apex*w, Y: -h / 2}, {X: w / 2, Y: h / 2}, {X: -w / 2, Y: h / 2}}
		})
		if err != nil {
			return err
		}
		n.w, n.h = dims(el, dw, dh)
		n.verts = []geom.Vec{{-n.w/2 + apex*n.w, -n.h / 2}, {n.w / 2, n.h / 2}, {-n.w / 2, n.h / 2}}
	case "trapezoid":
		dw, dh, err := n.fitLabel(80, 50, "poly", func(w, h float64) []geom.Vec {
			top := spec.LengthOf(el.TopWidth, 0.6*w, w)
			bottom := spec.LengthOf(el.BottomWidth, w, w)
			return []geom.Vec{{X: -top / 2, Y: -h / 2}, {X: top / 2, Y: -h / 2}, {X: bottom / 2, Y: h / 2}, {X: -bottom / 2, Y: h / 2}}
		})
		if err != nil {
			return err
		}
		n.w, n.h = dims(el, dw, dh)
		top := spec.LengthOf(el.TopWidth, 0.6*n.w, n.w)
		bottom := spec.LengthOf(el.BottomWidth, n.w, n.w)
		if top < 0 || bottom < 0 || top > n.w+1e-9 || bottom > n.w+1e-9 || top+bottom <= 0 {
			return fmt.Errorf("%s: the edges of a trapezoid (topWidth, bottomWidth) must lie between 0 and the width", n)
		}
		// clockwise from the upper left corner (y down)
		n.verts = []geom.Vec{{-top / 2, -n.h / 2}, {top / 2, -n.h / 2}, {bottom / 2, n.h / 2}, {-bottom / 2, n.h / 2}}
		if top == 0 {
			n.verts = n.verts[1:]
		} else if bottom == 0 {
			n.verts = n.verts[:3]
		}
	case "diamond", "rhombus":
		dw, dh, err := n.fitLabel(60, 60, "diamond")
		if err != nil {
			return err
		}
		n.w, n.h = dims(el, dw, dh)
		n.verts = []geom.Vec{{0, -n.h / 2}, {n.w / 2, 0}, {0, n.h / 2}, {-n.w / 2, 0}}
	case "polygon", "ngon", "pentagon", "hexagon", "octagon":
		if len(el.Points) > 0 {
			if err := n.customPolygon(); err != nil {
				return err
			}
			break
		}
		sides := map[string]int{"pentagon": 5, "hexagon": 6, "octagon": 8}[n.typ]
		if el.Sides != nil {
			sides = *el.Sides
		}
		if sides == 0 {
			sides = 6
		}
		if sides < 3 {
			return fmt.Errorf("%s: a polygon needs at least 3 sides", n)
		}
		dw, dh, err := n.fitLabel(60, 60, "poly", func(w, h float64) []geom.Vec {
			return regularVerts(sides, w, h, spec.AngleOf(el.StartAngle, 90))
		})
		if err != nil {
			return err
		}
		n.w, n.h = dims(el, dw, dh)
		n.verts = regularVerts(sides, n.w, n.h, spec.AngleOf(el.StartAngle, 90))
	case "star":
		sides := 5
		if el.Sides != nil {
			sides = *el.Sides
		}
		if sides < 2 {
			return fmt.Errorf("%s: a star needs at least 2 points", n)
		}
		inner := f(el.Inner, 0.5)
		// the label in the polygon of the inner corners
		dw, dh, err := n.fitLabel(60, 60, "poly", func(w, h float64) []geom.Vec {
			return regularVerts(sides, w*inner, h*inner, spec.AngleOf(el.StartAngle, 90)-180/float64(sides))
		})
		if err != nil {
			return err
		}
		n.w, n.h = dims(el, dw, dh)
		outer := regularVerts(sides, n.w, n.h, spec.AngleOf(el.StartAngle, 90))
		in := regularVerts(sides, n.w*inner, n.h*inner, spec.AngleOf(el.StartAngle, 90)-180/float64(sides))
		for i := range outer {
			n.verts = append(n.verts, outer[i], in[i])
		}
	case "path":
		if n.el.Path == "" {
			return fmt.Errorf("%s: a path requires path", n)
		}
		if len(el.Corners) > 0 {
			return fmt.Errorf("%s: a path has no corners", n)
		}
		if err := n.pathOutline(); err != nil {
			return err
		}
		return n.finishOutline(false)
	case "curvedtext":
		return n.buildCurvedText()
	case "image", "picture":
		n.typ = "image"
		if err := n.buildImage(); err != nil {
			return err
		}
		if n.typ == "group" {
			return nil // vector: the paths of an SVG image
		}
	case "group":
		return n.buildGroup()
	case "union", "cut", "intersection":
		return n.buildUnion()
	case "align", "table":
		return n.buildArranged()
	case "tree":
		return n.buildTree()
	case "graph":
		return n.buildGraph()
	default:
		def := n.component(el.Type)
		if def == nil {
			return fmt.Errorf("%s: unknown element type %q", n, el.Type)
		}
		return n.buildInstance(el.Type, def)
	}
	if ellipse {
		if len(el.Corners) > 0 {
			return fmt.Errorf("%s: a %s has no corners", n, n.typ)
		}
		n.outline = geom.Ellipse(n.w/2, n.h/2)
		return n.finishOutline(true)
	}
	if el.Smooth != nil && *el.Smooth {
		if len(el.Corners) > 0 {
			return fmt.Errorf("%s: a smooth shape has no corners", n)
		}
		n.outline = geom.Spline(n.verts, true, geom.Vec{}, geom.Vec{})
		return n.finishOutline(false)
	}
	corners, err := n.cornerList(n.verts, true)
	if err != nil {
		return err
	}
	n.outline = geom.Polygon(n.verts, true, corners)
	return n.finishOutline(false)
}

func (n *node) customPolygon() error {
	if len(n.el.Points) < 3 {
		return fmt.Errorf("%s: a polygon needs at least 3 points", n)
	}
	var bb geom.Rect
	for _, p := range n.el.Points {
		bb.Add(geom.Vec{X: p.X, Y: p.Y})
	}
	c := bb.Min.Lerp(bb.Max, 0.5)
	w, h := dims(n.el, bb.Width(), bb.Height())
	sx, sy := 1.0, 1.0
	if bb.Width() > 0 {
		sx = w / bb.Width()
	}
	if bb.Height() > 0 {
		sy = h / bb.Height()
	}
	n.w, n.h = bb.Width()*sx, bb.Height()*sy
	for _, p := range n.el.Points {
		// user coordinates: y axis points up
		n.verts = append(n.verts, geom.Vec{X: (p.X - c.X) * sx, Y: -(p.Y - c.Y) * sy})
	}
	return nil
}

// cornerList maps the corner specifications to the vertices.
func (n *node) cornerList(verts []geom.Vec, closed bool) ([]geom.Corner, error) {
	if len(n.el.Corners) == 0 {
		return nil, nil
	}
	res := make([]geom.Corner, len(verts))
	for _, c := range n.el.Corners {
		round := false
		switch strings.ToLower(c.Style) {
		case "", "cut", "chamfer", "bevel":
		case "round", "rounded":
			round = true
		default:
			return nil, fmt.Errorf("%s: unknown corner style %q (use cut or round)", n, c.Style)
		}
		which := c.Which
		if len(which) == 0 {
			which = spec.StringList{"all"}
		}
		for _, w := range which {
			idxs, err := n.cornerIndices(w, verts)
			if err != nil {
				return nil, err
			}
			for _, i := range idxs {
				cnt := len(verts)
				before := verts[i].Dist(verts[(i-1+cnt)%cnt])
				after := verts[i].Dist(verts[(i+1)%cnt])
				res[i] = geom.Corner{In: c.Size.Before.Apply(before), Out: c.Size.After.Apply(after), Round: round}
			}
		}
	}
	return res, nil
}

func (n *node) cornerIndices(name string, verts []geom.Vec) ([]int, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "all" || name == "*" {
		var res []int
		for i := range verts {
			res = append(res, i)
		}
		return res, nil
	}
	if i, err := strconv.Atoi(strings.TrimPrefix(name, "v")); err == nil {
		if i < 1 || i > len(verts) {
			return nil, fmt.Errorf("%s: vertex %d out of range (1..%d)", n, i, len(verts))
		}
		return []int{i - 1}, nil
	}
	if d, ok := compass[name]; ok && n.kind == shapeKind && !d.IsZero() {
		dir := geom.Vec{X: d.X * n.w / 2, Y: d.Y * n.h / 2}.Norm()
		best, bestDot := -1, -2.0
		for i, v := range verts {
			if dot := v.Norm().Dot(dir); dot > bestDot+1e-9 {
				best, bestDot = i, dot
			}
		}
		return []int{best}, nil
	}
	return nil, fmt.Errorf("%s: invalid corner selector %q", n, name)
}

// frame maps the node's local coordinates into scope coordinates.
func (n *node) frame() geom.Xform {
	if n.kind == lineKind {
		return geom.Identity()
	}
	return geom.Xform{T: n.center, Rot: n.rot, S: n.scale}
}

// xform maps the node's local coordinates into canvas coordinates.
func (n *node) xform() geom.Xform {
	return n.scope.xform().Compose(n.frame())
}

// border returns the local border point in direction dir seen from the
// local center.
func (n *node) border(dir geom.Vec) geom.Vec {
	if n.outline == nil || dir.IsZero() {
		return n.lc
	}
	t, ok := geom.RayHit(n.lc, dir, n.outline.Flat, true)
	if !ok {
		return n.lc
	}
	return n.lc.Add(dir.Mul(t))
}

// localAnchor returns an anchor of a shape or instance in local coordinates.
// gradientAnchor returns an anchor of the element in its coordinates,
// optionally with an offset: ne, @30, c + (10;-5).
func (n *node) gradientAnchor(s string) (geom.Vec, error) {
	s = strings.TrimSpace(s)
	name, off := s, geom.Vec{}
	if m := gradientAnchorRE.FindStringSubmatch(s); m != nil {
		name = m[1]
		x, err1 := strconv.ParseFloat(m[3], 64)
		y, err2 := strconv.ParseFloat(m[4], 64)
		if err1 != nil || err2 != nil {
			return geom.Vec{}, fmt.Errorf("gradient: invalid offset in %q", s)
		}
		// the offset in the directions of the picture (y up)
		off = geom.Vec{X: x, Y: -y}
		if m[2] == "-" {
			off = off.Mul(-1)
		}
	}
	p, err := n.localAnchor(name)
	if err != nil {
		return geom.Vec{}, fmt.Errorf("gradient: %w", err)
	}
	return p.Add(off), nil
}

var gradientAnchorRE = regexp.MustCompile(`^(@-?[0-9.]+|[^+\-\s(]+)\s*([+-])\s*\(\s*(-?[0-9.]+)\s*;\s*(-?[0-9.]+)\s*\)$`)

func (n *node) localAnchor(a string) (geom.Vec, error) {
	a = strings.TrimSpace(a)
	if n.kind == pointKind {
		return geom.Vec{}, nil
	}
	if p, ok := n.fixed[a]; ok {
		return p, nil
	}
	if p, ok := n.anchors[a]; ok {
		return n.inner.eval(p, nil)
	}
	if p, ok, err := n.originalAnchor(a); ok {
		return p, err
	}
	if rest, mode, ok := compassMode(a); ok {
		// rot.<anchor>, fix.<anchor>, abs.<anchor>: the compass anchors
		// rotated with the element, in the directions of the scope or in
		// those of the whole picture, whatever compass says
		saved, rot := n.fixedCompass, n.rot
		n.fixedCompass = mode != "rot"
		if mode == "abs" && n.scope != nil {
			// the rotation of the element in the picture
			n.rot += n.scope.xform().Rot
		}
		defer func() { n.fixedCompass, n.rot = saved, rot }()
		return n.localAnchor(rest)
	}
	if n.anchorsOf != "" && !strings.EqualFold(a, "origin") {
		// all anchors of the element given by anchorsOf
		m, x, err := n.anchorsElement()
		if err != nil {
			return geom.Vec{}, err
		}
		p, err := m.localAnchor(a)
		if err != nil {
			return p, fmt.Errorf("%s: unknown anchor %q", n, a)
		}
		return x.Apply(p), nil
	}
	a = strings.ToLower(a)
	switch {
	case a == "":
		// default reference point: the centroid (the visual center)
		return n.centroid(), nil
	case a == "centroid":
		return n.centroid(), nil
	case a == "origin":
		return geom.Vec{}, nil
	case strings.HasPrefix(a, "@"):
		ang, err := strconv.ParseFloat(a[1:], 64)
		if err != nil {
			return geom.Vec{}, fmt.Errorf("%s: invalid angle anchor %q", n, a)
		}
		if n.fixedCompass {
			return n.border(geom.Dir(ang).Rotate(-n.rot)), nil
		}
		return n.border(geom.Dir(ang)), nil
	}
	if d, ok := compass[a]; ok && n.fixedCompass && !d.IsZero() {
		return n.extreme(d), nil
	}
	if d, ok := compass[a]; ok {
		if n.outlineName != "" && n.outline != nil {
			// an instance with an own outline: the compass anchors of the
			// outline (from its middle, scaled by its box)
			ob := pathBox(n.outline.Flat)
			oc := ob.Min.Lerp(ob.Max, 0.5)
			dir := geom.Vec{X: d.X * ob.Width() / 2, Y: d.Y * ob.Height() / 2}
			if dir.IsZero() {
				return oc, nil
			}
			if t, ok := geom.RayHit(oc, dir, n.outline.Flat, true); ok {
				return oc.Add(dir.Mul(t)), nil
			}
			return oc, nil
		}
		return n.border(geom.Vec{X: d.X * n.w / 2, Y: d.Y * n.h / 2}), nil
	}
	if strings.HasPrefix(a, "v") {
		if i, err := strconv.Atoi(a[1:]); err == nil {
			if n.verts == nil {
				return geom.Vec{}, fmt.Errorf("%s: a %s has no vertices", n, n.typ)
			}
			if i < 1 || i > len(n.verts) {
				return geom.Vec{}, fmt.Errorf("%s: vertex %d out of range (1..%d)", n, i, len(n.verts))
			}
			// the border point towards the vertex: the vertex itself or the
			// middle of a cut or rounded corner
			return n.border(n.verts[i-1].Sub(n.lc)), nil
		}
	}
	return geom.Vec{}, fmt.Errorf("%s: unknown anchor %q", n, a)
}

// compassMode splits the prefix rot., fix. or abs. off an anchor name: the
// anchor with the compass anchors rotated with the element (rot), in the
// directions of the scope (fix) or in those of the picture (abs).
func compassMode(a string) (string, string, bool) {
	l := strings.ToLower(a)
	for _, m := range []string{"rot", "fix", "abs"} {
		if strings.HasPrefix(l, m+".") {
			return a[len(m)+1:], m, true
		}
	}
	return a, "", false
}

// isCompassMode tells whether a name is the prefix rot or fix of an anchor.
func isCompassMode(c string) bool {
	return strings.EqualFold(c, "rot") || strings.EqualFold(c, "fix") || strings.EqualFold(c, "abs")
}

// anchor returns an anchor in scope coordinates.
func (n *node) anchor(a string) (geom.Vec, error) {
	if n.kind == lineKind {
		return n.lineAnchor(a)
	}
	p, err := n.localAnchor(a)
	if err != nil {
		return geom.Vec{}, err
	}
	return n.frame().Apply(p), nil
}

func (n *node) lineAnchor(a string) (geom.Vec, error) {
	a = strings.ToLower(strings.TrimSpace(a))
	if n.junction != nil {
		// a branched line: the junction and the ends of the arms (start1,
		// end2, ...)
		if a == "junction" {
			return *n.junction, nil
		}
		for _, e := range []struct {
			prefix string
			pts    []geom.Vec
		}{{"start", n.starts}, {"end", n.ends}} {
			if s, ok := strings.CutPrefix(a, e.prefix); ok && s != "" {
				if i, err := strconv.Atoi(s); err == nil && i >= 1 && i <= len(e.pts) {
					return e.pts[i-1], nil
				}
			}
		}
	}
	switch a {
	case "start", "from", "begin":
		return n.pts[0], nil
	case "end", "to":
		return n.pts[len(n.pts)-1], nil
	case "", "c", "center", "mid", "middle":
		return geom.PolylineAt(n.track, 0.5), nil
	}
	if strings.HasPrefix(a, "v") {
		if i, err := strconv.Atoi(a[1:]); err == nil && i >= 1 && i <= len(n.pts) {
			return n.pts[i-1], nil
		}
	}
	if v, err := spec.ParseOffset(a); err == nil {
		return geom.PolylineAt(n.track, math.Max(0, math.Min(1, v))), nil
	}
	return geom.Vec{}, fmt.Errorf("%s: unknown line anchor %q (use start, mid, end, v<n>, <n>%% or a fraction like 0.3; for branched lines also junction, start<n> and end<n>)", n, a)
}

// clipToward returns the border point (scope coordinates) on the line
// from the centroid (the visual center, for symmetric shapes the center)
// towards p (scope coordinates).
func (n *node) clipToward(p geom.Vec) geom.Vec {
	fr := n.frame()
	c := n.centroid()
	dir := fr.Invert(p).Sub(c)
	if n.outline == nil || dir.IsZero() {
		return fr.Apply(c)
	}
	t, ok := geom.RayHit(c, dir, n.outline.Flat, true)
	if !ok {
		return fr.Apply(c)
	}
	return fr.Apply(c.Add(dir.Mul(t)))
}

// centroid returns the area centroid of the outline (local coordinates);
// for instances the center of the bounding box.
func (n *node) centroid() geom.Vec {
	if n.kind == instKind || n.outline == nil || len(n.outline.Flat) < 3 {
		return n.lc
	}
	c := geom.Centroid(n.outline.Flat)
	if parts, _ := n.outline.Parts(); len(parts) > 1 {
		// several loops (holes): the centroid of the area
		c = geom.CentroidOf(parts)
	}
	// symmetric shapes with curved corners: deviations caused by the
	// flattening of the outline are no visual offset
	if c.Dist(n.lc) < 1e-4*math.Max(n.w, n.h) {
		return n.lc
	}
	return c
}

// drawFrame maps the node's local coordinates into the scope coordinates
// for drawing. It differs from frame only for upright elements: they are
// laid out like other elements (anchors, outline and bounding box refer
// to the orientation of the component and rotate with the enclosing
// elements), but drawn rotated around their center so that their
// orientation relative to the canvas is the element's own rotation.
func (n *node) drawFrame() geom.Xform {
	f := n.frame()
	if (!n.upright && !n.keepSize) || n.kind == lineKind {
		return f
	}
	// rotation and scaling about the local center, cancelling those of the
	// enclosing scopes
	sx := n.scope.drawXform()
	c, k := 0.0, 1.0
	if n.upright {
		c = -sx.Rot
	}
	if n.keepSize && sx.S != 0 {
		k = 1 / sx.S
	}
	return f.Compose(geom.Xform{T: n.lc.Sub(n.lc.Mul(k).Rotate(c)), Rot: c, S: k})
}

// frameFor returns the layout or the drawing frame.
func (n *node) frameFor(draw bool) geom.Xform {
	if draw {
		return n.drawFrame()
	}
	return n.frame()
}

// drawXform maps the node's local coordinates into canvas coordinates for
// drawing.
func (n *node) drawXform() geom.Xform {
	return n.scope.drawXform().Compose(n.drawFrame())
}

// drawXform maps scope coordinates into canvas coordinates for drawing.
func (s *scope) drawXform() geom.Xform {
	if s.owner == nil {
		return geom.Identity()
	}
	return s.owner.drawXform()
}

// extreme returns the outermost point of the outline in a direction of the
// scope (local coordinates): the point of the outline with the largest
// projection onto the (rotated) direction; for an edge perpendicular to
// the direction the middle of the edge. Without rotation this is the
// compass anchor of rectangles (edge middle, corner).
func (n *node) extreme(d geom.Vec) geom.Vec {
	if n.outline == nil || len(n.outline.Flat) == 0 {
		return n.lc
	}
	// the direction in local coordinates
	l := d.Rotate(-n.rot)
	perp := geom.Vec{X: -l.Y, Y: l.X}
	pts := n.outline.Flat
	max := math.Inf(-1)
	for _, p := range pts {
		max = math.Max(max, p.Dot(l))
	}
	eps := 1e-6 * math.Max(1, math.Max(n.w, n.h)) * math.Hypot(l.X, l.Y)
	var lo, hi geom.Vec
	first := true
	for _, p := range pts {
		if p.Dot(l) < max-eps {
			continue
		}
		if first || p.Dot(perp) < lo.Dot(perp) {
			lo = p
		}
		if first || p.Dot(perp) > hi.Dot(perp) {
			hi = p
		}
		first = false
	}
	return lo.Lerp(hi, 0.5)
}

// scalesTexts reports whether the text elements of the scope are scaled
// with the enclosing instances (scaleTexts of the nearest instance setting
// it).
func (s *scope) scalesTexts() bool {
	for sc := s; sc != nil && sc.owner != nil; sc = sc.owner.scope {
		if b := sc.owner.el.ScaleTexts; b != nil {
			return *b
		}
	}
	return false
}

// checkFields reports fields without an effect for the kind of element.
func (n *node) checkFields() error {
	el := n.el
	smooth := el.Smooth != nil && *el.Smooth
	if el.Flash != nil && n.kind != lineKind {
		return fmt.Errorf("%s: flash is only possible for lines", n)
	}
	if el.Magnify != nil && n.kind != shapeKind {
		return fmt.Errorf("%s: magnify is only possible for shapes (a lens has one outline)", n)
	}
	if el.Padding != nil && n.kind != instKind {
		return fmt.Errorf("%s: padding is only possible for groups with fill or stroke (the distance of the frame)", n)
	}
	switch {
	case n.kind == lineKind:
		switch {
		case el.Sector != nil:
			return fmt.Errorf("%s: sector is not possible for lines", n)
		case el.Rotate != nil:
			return fmt.Errorf("%s: rotate is not possible for lines (they follow their points, use a group to rotate them)", n)
		case el.Scale != nil:
			return fmt.Errorf("%s: scale is not possible for lines (they follow their points, use a group to scale them)", n)
		case smooth:
			return fmt.Errorf("%s: smooth is not possible for lines (use route: curved)", n)
		case len(el.OpenEdges) > 0:
			return fmt.Errorf("%s: openEdges is not possible for lines", n)
		}
	case n.kind == instKind:
		switch {
		case smooth:
			return fmt.Errorf("%s: smooth is not possible for groups and instances", n)
		case len(el.OpenEdges) > 0:
			return fmt.Errorf("%s: openEdges is not possible for groups and instances", n)
		}
	case smooth:
		switch n.typ {
		case "circle", "ellipse", "path", "curvedtext":
			return fmt.Errorf("%s: smooth is not possible for a %s (only for polygonal shapes)", n, n.typ)
		}
	}
	return nil
}

// boxInConvex reports whether the box of the half extents hx, hy around c
// lies in the convex polygon verts.
func boxInConvex(verts []geom.Vec, c geom.Vec, hx, hy float64) bool {
	n := len(verts)
	if n < 3 {
		return false
	}
	area := 0.0
	for i := range verts {
		a, b := verts[i], verts[(i+1)%n]
		area += a.X*b.Y - b.X*a.Y
	}
	for _, d := range []geom.Vec{{X: -hx, Y: -hy}, {X: hx, Y: -hy}, {X: hx, Y: hy}, {X: -hx, Y: hy}} {
		c := c.Add(d)
		for i := range verts {
			a, b := verts[i], verts[(i+1)%n]
			cr := (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
			if cr*area < -1e-9 {
				return false
			}
		}
	}
	return true
}
