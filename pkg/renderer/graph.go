package renderer

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// graphInfo describes the nodes and edges of a graph element.
type graphInfo struct {
	edges [][2]string // the names of the nodes connected by edges
	// minLengths are the minimal lengths of the edges (0 for none)
	minLengths []*spec.Length
	// groups are the members of the groups, frames the names of their frames
	groups [][]string
	frames map[string]bool
	// specs are the specifications of the frames of the groups
	specs []*spec.Element
}

// buildGraph builds a graph element: a group of nodes (all elements except
// lines) and edges (lines between nodes). Nodes without at are placed by
// a stress layout, nodes with at are fixed (relative to other nodes or to
// elements outside of the graph).
func (n *node) buildGraph() error {
	if err := n.normalizeGraph(); err != nil {
		return err
	}
	if err := n.collapseGroups(); err != nil {
		return err
	}
	el := n.el
	if len(el.Params) > 0 {
		return fmt.Errorf("%s: a graph has no parameters", n)
	}
	if el.Rows != nil || el.Cell != nil || el.CellAnchor != "" || el.Flow != "" {
		return fmt.Errorf("%s: rows, cell, cellAnchor and flow are not possible for a graph", n)
	}
	if el.EdgeLength != nil && el.EdgeLength.Value <= 0 {
		return fmt.Errorf("%s: edgeLength must be positive", n)
	}
	g := &graphInfo{frames: map[string]bool{}}
	var frameNames []string
	switch el.GroupEdges {
	case "", "direct", "split":
	default:
		return n.fieldError("groupEdges", fmt.Errorf("%s: groupEdges: direct or split expected", n))
	}
	switch el.GroupLayout {
	case "", "joint", "nested":
	default:
		return n.fieldError("groupLayout", fmt.Errorf("%s: groupLayout: joint or nested expected", n))
	}
	var elems []*spec.Element
	// the frames of the groups (behind the nodes)
	groupNames := map[string]bool{}
	for i, gr := range el.Groups {
		if gr != nil {
			name := gr.Name
			if name == "" {
				name = fmt.Sprintf("group_%d", i+1)
			}
			groupNames[name] = true
		}
	}
	for i, gr := range el.Groups {
		if gr == nil || len(gr.Around) == 0 {
			return n.fieldError("groups", fmt.Errorf("%s: groups[%d]: members expected", n, i+1))
		}
		if gr.At != nil {
			return n.fieldError("groups", fmt.Errorf("%s: groups[%d]: a group is placed around its members (no at)", n, i+1))
		}
		c := &spec.Element{}
		spec.Merge(c, gr)
		if c.Name == "" {
			c.Name = fmt.Sprintf("group_%d", i+1)
		}
		if c.Type == "" && len(c.Style) == 0 {
			c.Type = "box"
		}
		if c.Gap == nil {
			// groups containing groups leave room for the links between
			// their frames
			gap := 10.0
			for _, p := range c.Around {
				if groupNames[pointRef(p)] {
					gap = 30
				}
			}
			gx, gy := spec.Absolute(gap), spec.Absolute(gap)
			c.Gap = &spec.Gap{X: &gx, Y: &gy}
		}
		var members []string
		for j, p := range c.Around {
			name := pointRef(p)
			if name == "" {
				return n.fieldError("groups", fmt.Errorf("%s: groups[%d]: around[%d]: node name expected", n, i+1, j+1))
			}
			members = append(members, name)
		}
		g.groups = append(g.groups, members)
		frameNames = append(frameNames, c.Name)
		g.specs = append(g.specs, c)
		g.frames[c.Name] = true
		elems = append(elems, c)
	}
	// groups may contain groups (given by their names)
	if err := g.expand(frameNames); err != nil {
		return n.fieldError("groups", fmt.Errorf("%s: groups: %w", n, err))
	}
	// the frames of enclosing groups are drawn first
	sort.SliceStable(elems, func(a, b int) bool { return len(g.groups[a]) > len(g.groups[b]) })
	sp := &edgeSplitter{seen: map[string]string{}, reversed: map[string]bool{}, links: el.GroupLinks}
	for i, e := range el.Elements {
		if e == nil {
			return fmt.Errorf("%s: elements[%d] is empty", n, i+1)
		}
		if spec.InferType(e) != "line" {
			// shapes between two nodes are edges for the layout
			if a, b := pointRef(e.From), pointRef(e.To); a != "" && b != "" {
				g.edges = append(g.edges, [2]string{a, b})
				g.minLengths = append(g.minLengths, e.MinLength)
			}
			elems = append(elems, e)
			continue
		}
		l := e
		if d := el.EdgeDefaults; d != nil {
			if d.From != nil || d.To != nil || d.At != nil {
				return n.fieldError("edgeDefaults", fmt.Errorf("%s: edgeDefaults: from, to and at are given by the edges", n))
			}
			// a deep copy of the defaults, overridden by the edge
			c := &spec.Element{}
			spec.Merge(c, d)
			spec.Merge(c, e)
			l = c
		}
		if a, b := pointRef(l.From), pointRef(l.To); a != "" && b != "" {
			g.edges = append(g.edges, [2]string{a, b})
			g.minLengths = append(g.minLengths, l.MinLength)
		}
		if el.GroupEdges == "split" {
			elems = append(elems, sp.split(l, g, frameNames)...)
		} else {
			elems = append(elems, l)
		}
	}
	if el.LinkCounts != nil && *el.LinkCounts && el.GroupEdges == "split" {
		sp.annotate()
	}
	n.arranged = &arrangement{graph: g}
	gap := spec.Absolute(0)
	return n.buildContent(n.typ, &spec.ComponentBody{Flow: "right", Gap: &gap, Anchors: el.Anchors, Elements: elems}, n.styles, nil)
}

// pointRef returns the element a point refers to if it is a plain
// reference (a, a.e, a.*), otherwise "".
func pointRef(p *spec.Point) string {
	if p == nil || len(p.Terms) != 1 || p.Terms[0].Kind != spec.TermRef {
		return ""
	}
	return p.Terms[0].Ref
}

// refs collects the names of the elements a point refers to.
func refs(p *spec.Point) []string {
	if p == nil {
		return nil
	}
	var res []string
	var expr func(e *spec.PExpr)
	term := func(t *spec.Term) {
		switch t.Kind {
		case spec.TermRef:
			res = append(res, t.Ref)
		case spec.TermExpr:
			expr(t.Expr)
		}
	}
	expr = func(e *spec.PExpr) {
		if e == nil {
			return
		}
		if e.Term != nil {
			term(e.Term)
		}
		for _, a := range e.Args {
			expr(a)
		}
	}
	for i := range p.Terms {
		term(&p.Terms[i])
	}
	return res
}

// arrangeGraph places the free nodes of a graph by stress majorization:
// the distances of the nodes approximate their graph theoretic distances
// (times edgeLength). Fixed nodes (with at, not depending on free nodes)
// are resolved first and keep their positions. A node fixed relative to
// one free node forms a rigid cluster with it: the cluster is placed as a
// whole. Nodes depending on several free nodes are placed afterwards by
// their at. Overlaps of nodes are removed.
func (s *scope) arrangeGraph() error {
	o := s.owner
	g := o.arranged.graph
	var nodes []*node
	index := map[string]int{}
	for _, m := range s.nodes {
		if m.kind == lineKind || m.labelHost != nil || g.frames[m.name] || m.el.From != nil || m.el.To != nil {
			continue
		}
		if m.name != "" {
			index[m.name] = len(nodes)
		}
		nodes = append(nodes, m)
	}
	N := len(nodes)
	if N == 0 {
		return nil
	}
	// relative: of the largest node
	largest := 0.0
	for _, m := range nodes {
		largest = math.Max(largest, math.Max(m.w*m.scale, m.h*m.scale))
	}
	length := spec.LengthOf(o.el.EdgeLength, 100, largest)
	free := make([]bool, N)
	deps := make([][]int, N) // the graph nodes a node refers to
	for i, m := range nodes {
		free[i] = m.el.At == nil && len(m.el.Around) == 0
		var rs []string
		rs = append(rs, refs(m.el.At)...)
		for _, p := range m.el.Around {
			rs = append(rs, refs(p)...)
		}
		for _, r := range rs {
			if j, ok := index[r]; ok && j != i {
				deps[i] = append(deps[i], j)
			}
		}
	}
	// roots: the free nodes a node depends on (transitively)
	roots := make([]map[int]bool, N)
	var rootsOf func(i int, seen map[int]bool) map[int]bool
	rootsOf = func(i int, seen map[int]bool) map[int]bool {
		if roots[i] != nil {
			return roots[i]
		}
		res := map[int]bool{}
		if free[i] {
			res[i] = true
		} else if !seen[i] {
			seen[i] = true
			for _, j := range deps[i] {
				for r := range rootsOf(j, seen) {
					res[r] = true
				}
			}
		}
		roots[i] = res
		return res
	}
	// cluster: the free node a node belongs to (-1: fixed or late)
	cluster := make([]int, N)
	late := make([]bool, N)
	for i := range nodes {
		cluster[i] = -1
		rs := rootsOf(i, map[int]bool{})
		switch {
		case free[i]:
			cluster[i] = i
		case len(rs) == 1:
			for r := range rs {
				cluster[i] = r
			}
		case len(rs) > 1:
			late[i] = true
		}
	}
	// nodes placed relative to the frames of groups (and the nodes
	// depending on them) are placed after the layout, when the frames are
	// known
	for i, m := range nodes {
		if free[i] {
			continue
		}
		for _, r := range refs(m.el.At) {
			if g.frames[r] {
				late[i], cluster[i] = true, -1
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for i := range nodes {
			if free[i] || late[i] {
				continue
			}
			for _, j := range deps[i] {
				if late[j] {
					late[i], cluster[i], changed = true, -1, true
					break
				}
			}
		}
	}
	// the fixed nodes are resolved first
	pos := make([]geom.Vec, N)
	fixed := make([]bool, N)
	nfixed := 0
	for i, m := range nodes {
		if cluster[i] >= 0 || late[i] {
			continue
		}
		if err := s.resolve(m); err != nil {
			return err
		}
		pos[i], fixed[i] = m.center, true
		nfixed++
	}
	// the offsets of the members of clusters: resolved with the free
	// nodes at the origin, then reset
	off := make([]geom.Vec, N)
	s.positions = map[*node]geom.Vec{}
	for i, m := range nodes {
		if free[i] {
			s.positions[m] = geom.Vec{}
		}
	}
	for i, m := range nodes {
		if cluster[i] >= 0 && !free[i] {
			if err := s.resolve(m); err != nil {
				return err
			}
			off[i] = m.center
		}
	}
	for i, m := range nodes {
		if cluster[i] >= 0 {
			m.state = unresolved
		}
	}
	s.positions = nil
	// the graph theoretic distances (breadth first search)
	adj := make([][]int, N)
	for _, e := range g.edges {
		a, ok1 := index[e[0]]
		b, ok2 := index[e[1]]
		if ok1 && ok2 && a != b {
			adj[a] = append(adj[a], b)
			adj[b] = append(adj[b], a)
		}
	}
	hops := make([][]int, N)
	maxHops := 1
	for i := range nodes {
		h := make([]int, N)
		for j := range h {
			h[j] = -1
		}
		h[i] = 0
		queue := []int{i}
		for len(queue) > 0 {
			c := queue[0]
			queue = queue[1:]
			for _, k := range adj[c] {
				if h[k] < 0 {
					h[k] = h[c] + 1
					maxHops = max(maxHops, h[k])
					queue = append(queue, k)
				}
			}
		}
		hops[i] = h
	}
	// the sizes of the nodes: ideal distances include their extents
	radius := make([]float64, N)
	boxes := make([]geom.Rect, N)
	for i, m := range nodes {
		boxes[i] = m.flowBox(geom.Xform{Rot: m.rot, S: m.scale})
		radius[i] = math.Hypot(boxes[i].Width(), boxes[i].Height()) / 2
	}
	// the groups of the nodes
	groupsOf := make([]map[int]bool, N)
	members := make([][]int, len(g.groups))
	for k, gr := range g.groups {
		for _, name := range gr {
			j, ok := index[name]
			if !ok {
				return o.fieldError("groups", fmt.Errorf("%s: groups[%d]: %s is no node of the graph", o, k+1, name))
			}
			if groupsOf[j] == nil {
				groupsOf[j] = map[int]bool{}
			}
			groupsOf[j][k] = true
			members[k] = append(members[k], j)
		}
	}
	shared := func(i, j int) (bool, bool) {
		for k := range groupsOf[i] {
			if groupsOf[j][k] {
				return true, true
			}
		}
		return false, len(groupsOf[i]) > 0 || len(groupsOf[j]) > 0
	}
	// the minimal lengths of edges: the distance of the outlines
	minLen := map[[2]int]float64{}
	for k, e := range edgeIndices(g.edges, index) {
		// relative: of the edge length
		if k < len(g.minLengths) && spec.LengthOf(g.minLengths[k], 0, length) > 0 && e[0] >= 0 && e[1] >= 0 {
			minLen[e] = math.Max(minLen[e], g.minLengths[k].Apply(length))
			minLen[[2]int{e[1], e[0]}] = minLen[e]
		}
	}
	dist := func(i, j int) (float64, float64) {
		h := hops[i][j]
		w := 1.0
		if h < 0 {
			// not connected: kept apart, with low weight
			h, w = maxHops+1, 0.1
		}
		d := float64(h)*length + (radius[i]+radius[j])*0.5
		// groups: members close together, others apart
		if same, grouped := shared(i, j); same {
			d, w = d*0.9, w*3
		} else if grouped {
			d += length * 0.6
		}
		if m := minLen[[2]int{i, j}]; m > 0 {
			if md := m + (radius[i]+radius[j])*0.8; d < md {
				d = md
			}
			w *= 2
		}
		return d, w / (d * d)
	}
	// positions of the free nodes (cluster roots); members follow
	at := func(i int) geom.Vec {
		if c := cluster[i]; c >= 0 {
			return pos[c].Add(off[i])
		}
		return pos[i]
	}
	active := func(i int) bool { return !late[i] }
	// initial positions: on a circle around the fixed nodes (deterministic)
	var c geom.Vec
	if nfixed > 0 {
		for i := range nodes {
			if fixed[i] {
				c = c.Add(pos[i])
			}
		}
		c = c.Mul(1 / float64(nfixed))
	}
	nfree := 0
	for i := range nodes {
		if free[i] {
			nfree++
		}
	}
	r0 := length * math.Max(1, float64(nfree)) / (2 * math.Pi)
	k := 0
	for i := range nodes {
		if free[i] {
			a := 2*math.Pi*float64(k)/math.Max(1, float64(nfree)) + 0.3
			pos[i] = c.Add(geom.Vec{X: r0 * math.Cos(a), Y: r0 * math.Sin(a)})
			k++
		}
	}
	// the nested group layout replaces the joint layout
	nested := o.el.GroupLayout == "nested" && nestedLayout(&crossingLayout{
		nodes: N, cluster: cluster, pos: pos, at: at, boxes: boxes,
		active: active, free: free, members: members, groupsOf: groupsOf,
		margin: 10, length: length,
		groupGap: func(k int, r geom.Rect) geom.Rect { return groupFrame(g.specs[k], r) },
		edges:    edgeIndices(g.edges, index),
	}, fixed, late, math.Max(10, length*0.6))
	// stress majorization, localized: each cluster moves to the weighted
	// average of the ideal positions of its members relative to the other
	// nodes
	for iter := 0; iter < 300 && !nested; iter++ {
		moved := 0.0
		for r := range nodes {
			if !free[r] {
				continue
			}
			var sum geom.Vec
			wsum := 0.0
			for i := range nodes {
				if cluster[i] != r {
					continue
				}
				pi := at(i)
				for j := range nodes {
					if cluster[j] == r || !active(j) {
						continue
					}
					d, w := dist(i, j)
					pj := at(j)
					v := pi.Sub(pj)
					l := v.Len()
					if l < 1e-9 {
						v, l = geom.Vec{X: 1e-3 * float64(i+1), Y: 1e-3}, 1e-3
					}
					// the ideal position of the member, as position of the root
					sum = sum.Add(pj.Add(v.Mul(d / l)).Sub(off[i]).Mul(w))
					wsum += w
				}
			}
			if wsum > 0 {
				p := sum.Mul(1 / wsum)
				moved = math.Max(moved, p.Dist(pos[r]))
				pos[r] = p
			}
		}
		if moved < 1e-3 {
			break
		}
	}
	// the areas to avoid: elements outside of the graph (the graph is then
	// positioned by its content)
	var obstacles []geom.Rect
	for i, p := range o.el.Avoid {
		name := pointRef(p)
		if name == "" {
			return o.fieldError("avoid", fmt.Errorf("%s: avoid[%d]: element name expected", o, i+1))
		}
		if _, ok := index[name]; ok {
			return o.fieldError("avoid", fmt.Errorf("%s: avoid[%d]: %s is a node of the graph", o, i+1, name))
		}
		m, acc, err := s.refOrOuter(name, nodes[0])
		if err != nil {
			return o.fieldError("avoid", err)
		}
		b, err := m.bbox(acc, false)
		if err != nil {
			return err
		}
		obstacles = append(obstacles, b)
	}
	// overlap removal: clusters are pushed apart (minimal axis)
	margin := 10.0
	for iter := 0; iter < 100; iter++ {
		any := false
		for i := range nodes {
			for j := i + 1; j < N; j++ {
				ci, cj := cluster[i], cluster[j]
				if !active(i) || !active(j) || (ci < 0 && cj < 0) || (ci >= 0 && ci == cj) {
					continue
				}
				bi, bj := boxes[i].Shift(at(i)), boxes[j].Shift(at(j))
				ox := math.Min(bi.Max.X, bj.Max.X) - math.Max(bi.Min.X, bj.Min.X) + margin
				oy := math.Min(bi.Max.Y, bj.Max.Y) - math.Max(bi.Min.Y, bj.Min.Y) + margin
				if ox <= 0 || oy <= 0 {
					continue
				}
				any = true
				d := at(j).Sub(at(i))
				var push geom.Vec
				if ox < oy {
					push = geom.Vec{X: math.Copysign(ox, d.X+1e-9)}
				} else {
					push = geom.Vec{Y: math.Copysign(oy, d.Y+1e-9)}
				}
				switch {
				case ci >= 0 && cj >= 0:
					pos[ci], pos[cj] = pos[ci].Sub(push.Mul(0.5)), pos[cj].Add(push.Mul(0.5))
				case ci >= 0:
					pos[ci] = pos[ci].Sub(push)
				default:
					pos[cj] = pos[cj].Add(push)
				}
			}
			// the obstacles
			if ci := cluster[i]; ci >= 0 {
				for _, ob := range obstacles {
					bi := boxes[i].Shift(at(i))
					ox := math.Min(bi.Max.X, ob.Max.X) - math.Max(bi.Min.X, ob.Min.X) + margin
					oy := math.Min(bi.Max.Y, ob.Max.Y) - math.Max(bi.Min.Y, ob.Min.Y) + margin
					if ox <= 0 || oy <= 0 {
						continue
					}
					any = true
					d := at(i).Sub(ob.Min.Add(ob.Max).Mul(0.5))
					if ox < oy {
						pos[ci] = pos[ci].Add(geom.Vec{X: math.Copysign(ox, d.X+1e-9)})
					} else {
						pos[ci] = pos[ci].Add(geom.Vec{Y: math.Copysign(oy, d.Y+1e-9)})
					}
				}
			}
		}
		// groups without common members are pushed apart
		groupMargin := math.Max(margin, length/2)
		frame := func(k int, r geom.Rect) geom.Rect { return groupFrame(g.specs[k], r) }
		boxOf := func(j int) geom.Rect { return boxes[j].Shift(at(j)) }
		groupBox := func(k int) geom.Rect { return nestedGroupBoxes(members, boxOf, frame)[k] }
		moveGroup := func(k int, d geom.Vec) {
			done := map[int]bool{}
			for _, j := range members[k] {
				if c := cluster[j]; c >= 0 && !done[c] {
					done[c] = true
					pos[c] = pos[c].Add(d)
				}
			}
		}
		movable := func(k int) bool {
			for _, j := range members[k] {
				if fixed[j] || late[j] {
					return false
				}
			}
			return true
		}
		for k := range members {
			for l := k + 1; l < len(members); l++ {
				common := false
				for _, j := range members[l] {
					common = common || groupsOf[j][k]
				}
				mk, ml := movable(k), movable(l)
				if common || (!mk && !ml) {
					continue
				}
				bk, bl := groupBox(k), groupBox(l)
				ox := math.Min(bk.Max.X, bl.Max.X) - math.Max(bk.Min.X, bl.Min.X) + groupMargin
				oy := math.Min(bk.Max.Y, bl.Max.Y) - math.Max(bk.Min.Y, bl.Min.Y) + groupMargin
				if ox <= 0 || oy <= 0 {
					continue
				}
				any = true
				d := bl.Min.Add(bl.Max).Sub(bk.Min.Add(bk.Max))
				var push geom.Vec
				if ox < oy {
					push = geom.Vec{X: math.Copysign(ox, d.X+1e-9)}
				} else {
					push = geom.Vec{Y: math.Copysign(oy, d.Y+1e-9)}
				}
				switch {
				case mk && ml:
					moveGroup(k, push.Mul(-0.5))
					moveGroup(l, push.Mul(0.5))
				case mk:
					moveGroup(k, push.Mul(-1))
				default:
					moveGroup(l, push)
				}
			}
		}
		// the groups: their boxes are obstacles for the other free nodes
		for k := range members {
			gb := groupBox(k)
			for i := range nodes {
				ci := cluster[i]
				if ci < 0 || groupsOf[i][k] || !active(i) {
					continue
				}
				bi := boxes[i].Shift(at(i))
				ox := math.Min(bi.Max.X, gb.Max.X) - math.Max(bi.Min.X, gb.Min.X) + margin
				oy := math.Min(bi.Max.Y, gb.Max.Y) - math.Max(bi.Min.Y, gb.Min.Y) + margin
				if ox <= 0 || oy <= 0 {
					continue
				}
				any = true
				d := at(i).Sub(gb.Min.Add(gb.Max).Mul(0.5))
				if ox < oy {
					pos[ci] = pos[ci].Add(geom.Vec{X: math.Copysign(ox, d.X+1e-9)})
				} else {
					pos[ci] = pos[ci].Add(geom.Vec{Y: math.Copysign(oy, d.Y+1e-9)})
				}
			}
		}
		if !any {
			break
		}
	}
	// the distance of nodes to foreign groups (larger for nested layouts)
	groupNodeMargin := margin
	if nested {
		groupNodeMargin = math.Max(10, length*0.6)
	}
	// crossing reduction: clusters are moved or swapped if this reduces
	// the crossings of the edges (without new overlaps)
	reduceCrossings(&crossingLayout{
		nodes: N, cluster: cluster, pos: pos, at: at, boxes: boxes,
		active: active, free: free, members: members, groupsOf: groupsOf,
		obstacles: obstacles, margin: margin, length: length,
		split: o.el.GroupEdges == "split", groupGap: func(k int, r geom.Rect) geom.Rect { return groupFrame(g.specs[k], r) },
		edges:       edgeIndices(g.edges, index),
		dist:        dist,
		groupMargin: groupNodeMargin,
	})
	if len(minLen) > 0 && !nested {
		enforceMinLengths(minLen, boxes, cluster, pos, at, active)
	}
	s.positions = map[*node]geom.Vec{}
	for i, m := range nodes {
		if free[i] {
			s.positions[m] = pos[i]
		}
	}
	return nil
}

// groupGap returns the distance of the frame of a group to its members
// (relative: of the size of the box of the members).
func groupGap(e *spec.Element, r geom.Rect) float64 {
	gx, gy := e.Gap.Apply(10, r.Width(), r.Height())
	return math.Max(gx, gy)
}

// expand replaces the names of groups in the members of groups by their
// members.
func (g *graphInfo) expand(frames []string) error {
	idx := map[string]int{}
	for k, f := range frames {
		idx[f] = k
	}
	done := make([][]string, len(g.groups))
	state := make([]int, len(g.groups))
	var exp func(k int) ([]string, error)
	exp = func(k int) ([]string, error) {
		switch state[k] {
		case 1:
			return nil, fmt.Errorf("group %s contains itself", frames[k])
		case 2:
			return done[k], nil
		}
		state[k] = 1
		seen := map[string]bool{}
		var res []string
		for _, m := range g.groups[k] {
			names := []string{m}
			if l, ok := idx[m]; ok {
				sub, err := exp(l)
				if err != nil {
					return nil, err
				}
				names = sub
			}
			for _, n := range names {
				if !seen[n] {
					seen[n] = true
					res = append(res, n)
				}
			}
		}
		state[k], done[k] = 2, res
		return res, nil
	}
	for k := range g.groups {
		if _, err := exp(k); err != nil {
			return err
		}
	}
	g.groups = done
	return nil
}

// groupFrame returns the area of the frame of a group around the box of
// its members: expanded by the gap and the caption above or below.
func groupFrame(e *spec.Element, r geom.Rect) geom.Rect {
	r = r.Expand(groupGap(e, r))
	if t := e.Caption; t != nil && t.Value != "" {
		lines := float64(strings.Count(t.Value, "\n") + 1)
		h := captionSize(t.Size).Value*1.3*lines + spec.LengthOf(t.Gap, 4, captionSize(t.Size).Value)
		chars := 0
		for _, s := range strings.Split(t.Value, "\n") {
			chars = max(chars, len([]rune(s)))
		}
		w := captionSize(t.Size).Value*0.6*float64(chars) + spec.LengthOf(t.Gap, 4, captionSize(t.Size).Value)
		if o := strings.ToLower(strings.TrimSpace(t.Orient)); o == "side" || o == "tangent" {
			w = h
		}
		pos := strings.ToLower(strings.TrimSpace(t.Position))
		if pos == "" {
			pos = "s"
		}
		d := compass[pos]
		switch {
		case d.Y < 0:
			r.Min.Y -= h
		case d.Y > 0:
			r.Max.Y += h
		case d.X < 0:
			r.Min.X -= w
		case d.X > 0:
			r.Max.X += w
		}
	}
	return r
}

// enforceMinLengths moves free nodes apart along their edges until the
// distance of their outlines (approximated by their boxes) is at least the
// minimal length of the edge.
func enforceMinLengths(minLen map[[2]int]float64, boxes []geom.Rect, cluster []int, pos []geom.Vec, at func(int) geom.Vec, active func(int) bool) {
	// the distance from the center of a box to its border in direction u
	extent := func(r geom.Rect, u geom.Vec) float64 {
		hw, hh := r.Width()/2, r.Height()/2
		t := math.Inf(1)
		if math.Abs(u.X) > 1e-9 {
			t = hw / math.Abs(u.X)
		}
		if math.Abs(u.Y) > 1e-9 {
			t = math.Min(t, hh/math.Abs(u.Y))
		}
		return t
	}
	var edges [][2]int
	for e := range minLen {
		if e[0] < e[1] {
			edges = append(edges, e)
		}
	}
	sort.Slice(edges, func(a, b int) bool {
		if edges[a][0] != edges[b][0] {
			return edges[a][0] < edges[b][0]
		}
		return edges[a][1] < edges[b][1]
	})
	for it := 0; it < 50; it++ {
		moved := false
		for _, e := range edges {
			i, j, m := e[0], e[1], minLen[e]
			ri, rj := cluster[i], cluster[j]
			mi, mj := ri >= 0 && active(i), rj >= 0 && active(j)
			if (!mi && !mj) || (ri == rj && ri >= 0) {
				continue
			}
			v := at(j).Sub(at(i))
			l := v.Len()
			if l < 1e-9 {
				v, l = geom.Vec{X: 1}, 1
			}
			u := v.Mul(1 / l)
			gap := l - extent(boxes[i], u) - extent(boxes[j], u)
			if gap >= m-0.5 {
				continue
			}
			delta := m - gap
			switch {
			case mi && mj:
				pos[ri] = pos[ri].Sub(u.Mul(delta / 2))
				pos[rj] = pos[rj].Add(u.Mul(delta / 2))
			case mi:
				pos[ri] = pos[ri].Sub(u.Mul(delta))
			default:
				pos[rj] = pos[rj].Add(u.Mul(delta))
			}
			moved = true
		}
		if !moved {
			return
		}
	}
}
