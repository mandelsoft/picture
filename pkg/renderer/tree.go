package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// treeInfo describes the nodes of a tree element: the first n elements of
// the inner scope, in depth first order.
type treeInfo struct {
	n      int
	parent []int // index of the parent node, -1 for roots
	depth  []int
	kids   [][]int
	roots  []int
}

// treeAnchors are the anchors of the edges (parent, child) per flow.
var treeAnchors = map[string][2]string{
	"down": {"s", "n"}, "up": {"n", "s"}, "right": {"e", "w"}, "left": {"w", "e"},
}

// buildTree builds a tree element: a group of the nodes (the elements and
// their children, recursively) and the edges, the nodes are arranged in
// levels.
func (n *node) buildTree() error {
	el := n.el
	if len(el.Params) > 0 {
		return fmt.Errorf("%s: a tree has no parameters", n)
	}
	if el.Rows != nil || el.Cell != nil || el.CellAnchor != "" {
		return fmt.Errorf("%s: rows, cell and cellAnchor are not possible for a tree", n)
	}
	flow := strings.ToLower(el.Flow)
	if flow == "" {
		flow = "down"
	}
	anchors, ok := treeAnchors[flow]
	if !ok {
		return fmt.Errorf("%s: invalid flow %q (use down, up, right or left)", n, el.Flow)
	}
	t := &treeInfo{}
	var nodes []*spec.Element
	names := map[string]bool{}
	var add func(e *spec.Element, parent, depth int, path string) error
	add = func(e *spec.Element, parent, depth int, path string) error {
		if e == nil {
			return fmt.Errorf("%s: %s is empty", n, path)
		}
		if e.At != nil || len(e.Around) > 0 {
			return n.fieldError("elements", fmt.Errorf("%s: %s: the nodes of a tree are placed by the tree (no at or around)", n, path))
		}
		if spec.InferType(e) == "line" {
			return n.fieldError("elements", fmt.Errorf("%s: %s: lines are not possible as nodes of a tree", n, path))
		}
		c := *e
		c.Children = nil
		if c.Name != "" {
			names[c.Name] = true
		}
		idx := len(nodes)
		nodes = append(nodes, &c)
		t.parent = append(t.parent, parent)
		t.depth = append(t.depth, depth)
		t.kids = append(t.kids, nil)
		if parent < 0 {
			t.roots = append(t.roots, idx)
		} else {
			t.kids[parent] = append(t.kids[parent], idx)
		}
		for i, k := range e.Children {
			if err := add(k, idx, depth+1, fmt.Sprintf("%s.children[%d]", path, i+1)); err != nil {
				return err
			}
		}
		return nil
	}
	for i, e := range el.Elements {
		if err := add(e, -1, 0, fmt.Sprintf("elements[%d]", i+1)); err != nil {
			return err
		}
	}
	t.n = len(nodes)
	// unnamed nodes get internal names for the edges
	for i, e := range nodes {
		if e.Name == "" {
			name := fmt.Sprintf("node_%d", i+1)
			for names[name] {
				name += "_"
			}
			names[name] = true
			e.Name = name
		}
	}
	elems := append([]*spec.Element(nil), nodes...)
	for i, p := range t.parent {
		if p < 0 {
			continue
		}
		l := &spec.Element{}
		if el.Edges != nil && el.Edges.Spec != nil {
			c := *el.Edges.Spec
			l = &c
		}
		if l.Type == "" && len(l.Style) == 0 {
			l.Type = "line"
		}
		if l.From != nil || l.To != nil || l.At != nil {
			return n.fieldError("edges", fmt.Errorf("%s: edges: from, to and at are given by the tree", n))
		}
		var err error
		if l.From, err = spec.ParsePoint(nodes[p].Name + "." + anchors[0]); err != nil {
			return err
		}
		// a subtree as node: the edge ends at its (first) root
		to := nodes[i].Name
		if r := subtreeRoot(nodes[i]); r != "" {
			to += "." + r
		}
		if l.To, err = spec.ParsePoint(to + "." + anchors[1]); err != nil {
			return err
		}
		elems = append(elems, l)
	}
	n.arranged = &arrangement{tree: t}
	gap := spec.Absolute(0)
	return n.buildContent(n.typ, &spec.ComponentBody{Flow: "right", Gap: &gap, Anchors: el.Anchors, Elements: elems}, n.styles, nil)
}

// subtreeRoot names the first root of a node that is a tree (an unnamed root
// gets a name), "" for other nodes.
func subtreeRoot(e *spec.Element) string {
	if !strings.EqualFold(e.Type, "tree") || len(e.Elements) == 0 || e.Elements[0] == nil {
		return ""
	}
	roots := append([]*spec.Element(nil), e.Elements...)
	if roots[0].Name == "" {
		r := *roots[0]
		r.Name = "root"
		roots[0] = &r
	}
	e.Elements = roots
	return roots[0].Name
}

// arrangeTree puts the nodes of each depth onto one level (a row for the
// flows down and up, a column for right and left); the nodes are centered
// over their children, subtrees do not overlap.
func (s *scope) arrangeTree() error {
	o := s.owner
	t := o.arranged.tree
	flow := strings.ToLower(o.el.Flow)
	if flow == "" {
		flow = "down"
	}
	vertical := flow == "down" || flow == "up"
	sign := 1.0
	if flow == "up" || flow == "left" {
		sign = -1
	}
	// gaps: x horizontal, y vertical distance
	gx, gy := 20.0, 40.0
	if !vertical {
		gx, gy = 40, 12
	}
	if g := o.el.Gap; g != nil {
		// relative: of the largest node per axis
		var lw, lh float64
		for _, m := range s.nodes[:t.n] {
			b := m.flowBox(geom.Xform{Rot: m.rot, S: m.scale})
			lw, lh = math.Max(lw, b.Width()), math.Max(lh, b.Height())
		}
		gx, gy = spec.LengthOf(g.X, gx, lw), spec.LengthOf(g.Y, gy, lh)
	}
	sibling, level := gx, gy
	if !vertical {
		sibling, level = gy, gx
	}
	nodes := s.nodes[:t.n]
	// per node (relative to its center): the full box and the reference
	// box (the box of the root for subtrees), cross: the axis of the
	// siblings, main: the axis of the levels
	type extent struct{ min, max float64 }
	type boxes struct{ cross, main, rcross, rmain extent }
	ax := func(b geom.Rect) (extent, extent) {
		if vertical {
			return extent{b.Min.X, b.Max.X}, extent{b.Min.Y, b.Max.Y}
		}
		return extent{b.Min.Y, b.Max.Y}, extent{b.Min.X, b.Max.X}
	}
	bx := make([]boxes, t.n)
	depths := 0
	for i, m := range nodes {
		x := geom.Xform{Rot: m.rot, S: m.scale}
		full := m.flowBox(x)
		ref := full
		if r := m.subtreeRoot(); r != nil {
			ref = geom.Rect{}
			rb := r.flowBox(geom.Xform{T: r.center, Rot: r.rot, S: r.scale})
			for _, p := range []geom.Vec{rb.Min, rb.Max, {X: rb.Min.X, Y: rb.Max.Y}, {X: rb.Max.X, Y: rb.Min.Y}} {
				ref.Add(x.Apply(p))
			}
		}
		b := &bx[i]
		b.cross, b.main = ax(full)
		b.rcross, b.rmain = ax(ref)
		depths = max(depths, t.depth[i]+1)
	}
	mid := func(e extent) float64 { return (e.min + e.max) / 2 }
	// the levels: the extent before and after their center lines (through
	// the reference boxes)
	before, after := make([]float64, depths), make([]float64, depths)
	for i := range nodes {
		b, d := bx[i], t.depth[i]
		c := mid(b.rmain)
		if sign < 0 {
			before[d] = max(before[d], b.main.max-c)
			after[d] = max(after[d], c-b.main.min)
		} else {
			before[d] = max(before[d], c-b.main.min)
			after[d] = max(after[d], b.main.max-c)
		}
	}
	lines := make([]float64, depths)
	for d := range lines {
		if d == 0 {
			lines[d] = before[0]
		} else {
			lines[d] = lines[d-1] + after[d-1] + level + before[d]
		}
	}
	// the widths of the subtrees
	width := make([]float64, t.n)
	var measure func(i int) float64
	measure = func(i int) float64 {
		w := 0.0
		for k, c := range t.kids[i] {
			if k > 0 {
				w += sibling
			}
			w += measure(c)
		}
		width[i] = max(w, bx[i].cross.max-bx[i].cross.min)
		return width[i]
	}
	// rc: the cross coordinate of the reference center, pos: of the node
	// center
	rc, pos := make([]float64, t.n), make([]float64, t.n)
	var place func(i int, x0 float64)
	place = func(i int, x0 float64) {
		b := bx[i]
		if len(t.kids[i]) == 0 {
			pos[i] = x0 + width[i]/2 - mid(b.cross)
		} else {
			span := -sibling
			for _, c := range t.kids[i] {
				span += width[c] + sibling
			}
			x := x0 + (width[i]-span)/2
			for _, c := range t.kids[i] {
				place(c, x)
				x += width[c] + sibling
			}
			first, last := t.kids[i][0], t.kids[i][len(t.kids[i])-1]
			p := (rc[first]+rc[last])/2 - mid(b.rcross)
			pos[i] = min(max(p, x0-b.cross.min), x0+width[i]-b.cross.max)
		}
		rc[i] = pos[i] + mid(b.rcross)
	}
	x := 0.0
	for _, r := range t.roots {
		measure(r)
		place(r, x)
		x += width[r] + sibling
	}
	s.positions = map[*node]geom.Vec{}
	for i, m := range nodes {
		v := sign*lines[t.depth[i]] - mid(bx[i].rmain)
		if vertical {
			s.positions[m] = geom.Vec{X: pos[i], Y: v}
		} else {
			s.positions[m] = geom.Vec{X: v, Y: pos[i]}
		}
	}
	return nil
}

// subtreeRoot returns the first root of a node that is a tree, nil for
// other nodes.
func (n *node) subtreeRoot() *node {
	if n.arranged == nil || n.arranged.tree == nil || len(n.arranged.tree.roots) == 0 {
		return nil
	}
	return n.inner.nodes[n.arranged.tree.roots[0]]
}
