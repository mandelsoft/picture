package renderer

import (
	"math"

	"github.com/mandelsoft/picture/pkg/geom"
)

// The nested group layout (groupLayout: nested) lays out the groups of a
// graph recursively: the groups form a tree (groups may contain groups).
// Bottom up, the content of each group is laid out on its own, which
// gives the size of its box. Top down, the boxes of the groups are laid
// out as nodes of the enclosing container (with the nodes outside of
// groups); the points where the edges to the other items meet a box are
// fixed virtual nodes (ports) for the layout of the content of the
// group. This is done twice, because the boxes change with the ports.

// nestedItem is an item of a container: a group or a node.
type nestedItem struct {
	group int       // the group of a group item, -1 for node items
	node  int       // the node (cluster root or fixed node) of node items
	box   geom.Rect // the box of the item relative to pos
	pos   geom.Vec  // the position in the coordinates of the container
	fixed bool
	nodes map[int]bool // the nodes of the item
}

// nestedPort is a point on the border of a container where edges to
// the nodes outside of the container meet it.
type nestedPort struct {
	pos   geom.Vec // in the coordinates of the container
	nodes map[int]bool
}

type nestedGraph struct {
	c     *crossingLayout
	fixed []bool
	gm    float64 // the distance of groups
	// parent is the enclosing group of a group (-1: the graph)
	parent []int
	// items are the items of the containers: index k+1 for group k, 0 for
	// the graph
	items [][]*nestedItem
}

// nestedLayout computes the positions of the free nodes by the nested
// group layout. It reports false if it is not possible: groups overlap
// without being nested, or groups contain fixed nodes.
func nestedLayout(c *crossingLayout, fixed, late []bool, gm float64) bool {
	K := len(c.members)
	if K == 0 {
		return false
	}
	sets := make([]map[int]bool, K)
	for k, ms := range c.members {
		sets[k] = map[int]bool{}
		for _, j := range ms {
			sets[k][j] = true
		}
	}
	subset := func(a, b map[int]bool) bool {
		for j := range a {
			if !b[j] {
				return false
			}
		}
		return true
	}
	// the groups must form a tree
	parent := make([]int, K)
	for k := range parent {
		parent[k] = -1
	}
	for k := 0; k < K; k++ {
		for l := 0; l < K; l++ {
			if k == l {
				continue
			}
			inter := false
			for j := range sets[k] {
				inter = inter || sets[l][j]
			}
			if !inter {
				continue
			}
			sk, sl := subset(sets[k], sets[l]), subset(sets[l], sets[k])
			switch {
			case sk && sl:
				return false // equal groups
			case sk:
				// l contains k: the smallest one is the parent
				if parent[k] < 0 || len(sets[l]) < len(sets[parent[k]]) {
					parent[k] = l
				}
			case !sl:
				return false // overlapping groups
			}
		}
	}
	// the innermost groups of the nodes
	inner := make([]int, c.nodes)
	for i := range inner {
		inner[i] = -1
		for k := 0; k < K; k++ {
			if sets[k][i] && (inner[i] < 0 || len(sets[k]) < len(sets[inner[i]])) {
				inner[i] = k
			}
		}
		switch {
		case inner[i] < 0:
		case late[i] || fixed[i]:
			return false // fixed nodes in groups
		case c.cluster[i] >= 0 && inner[c.cluster[i]] != inner[i]:
			return false // clusters across groups
		}
	}
	ng := &nestedGraph{c: c, fixed: fixed, gm: gm, parent: parent, items: make([][]*nestedItem, K+1)}
	// the items of the containers
	for k := 0; k < K; k++ {
		ct := parent[k] + 1
		ng.items[ct] = append(ng.items[ct], &nestedItem{group: k, node: -1, nodes: sets[k]})
	}
	for i := 0; i < c.nodes; i++ {
		if late[i] || (c.cluster[i] >= 0 && c.cluster[i] != i) {
			continue
		}
		it := &nestedItem{group: -1, node: i, nodes: map[int]bool{}, fixed: fixed[i]}
		for j := 0; j < c.nodes; j++ {
			if j == i || c.cluster[j] == i {
				it.nodes[j] = true
				it.box.Union(c.boxes[j].Shift(c.at(j).Sub(c.at(i))))
			}
		}
		if it.fixed {
			it.pos = c.pos[i]
		}
		ct := inner[i] + 1
		ng.items[ct] = append(ng.items[ct], it)
	}
	ng.size(0)
	for round := 0; round < 2; round++ {
		ng.place(0, nil)
	}
	ng.assign(0, geom.Vec{})
	return true
}

// adjacent reports whether an edge connects the node sets.
func (ng *nestedGraph) adjacent(a, b map[int]bool) bool {
	for _, e := range ng.c.edges {
		if (a[e[0]] && b[e[1]]) || (a[e[1]] && b[e[0]]) {
			return true
		}
	}
	return false
}

// size lays out the containers bottom up (without ports) and returns the
// box of the content of a container.
func (ng *nestedGraph) size(ct int) geom.Rect {
	for _, it := range ng.items[ct] {
		if it.group >= 0 {
			it.box = ng.size(it.group + 1)
		}
	}
	return ng.layout(ct, nil, true)
}

// place lays out a container with its ports and then its groups with the
// ports given by the layout of the container. It returns the box of the
// content.
func (ng *nestedGraph) place(ct int, ports []nestedPort) geom.Rect {
	ng.layout(ct, ports, false)
	for _, it := range ng.items[ct] {
		if it.group < 0 {
			continue
		}
		b := it.box.Shift(it.pos)
		var sub []nestedPort
		for _, o := range ng.items[ct] {
			if o != it && ng.adjacent(it.nodes, o.nodes) {
				sub = append(sub, nestedPort{pos: boxHit(b, o.pos).Sub(it.pos), nodes: o.nodes})
			}
		}
		for _, p := range ports {
			if ng.adjacent(it.nodes, p.nodes) {
				sub = append(sub, nestedPort{pos: boxHit(b, p.pos).Sub(it.pos), nodes: p.nodes})
			}
		}
		it.box = ng.place(it.group+1, sub)
	}
	// the boxes of the groups have changed: overlaps are removed again
	ng.separate(ct)
	return ng.box(ct)
}

// box returns the box of the content of a container (with the gap of its
// group).
func (ng *nestedGraph) box(ct int) geom.Rect {
	var r geom.Rect
	for _, it := range ng.items[ct] {
		r.Union(it.box.Shift(it.pos))
	}
	if ct > 0 {
		r = ng.c.groupGap(ct-1, r)
	}
	return r
}

// layout places the items of a container by stress majorization (ports
// and fixed items keep their positions) and removes their overlaps.
func (ng *nestedGraph) layout(ct int, ports []nestedPort, initial bool) geom.Rect {
	c := ng.c
	its := ng.items[ct]
	n := len(its)
	N := n + len(ports)
	P := make([]geom.Vec, N)
	movable := make([]bool, N)
	radius := make([]float64, N)
	nodes := make([]map[int]bool, N)
	for i, it := range its {
		P[i], movable[i], nodes[i] = it.pos, !it.fixed, it.nodes
		radius[i] = math.Hypot(it.box.Width(), it.box.Height()) / 2
	}
	for i, p := range ports {
		P[n+i], nodes[n+i] = p.pos, p.nodes
	}
	if initial {
		var center geom.Vec
		cnt := 0
		for i := 0; i < N; i++ {
			if !movable[i] {
				center = center.Add(P[i])
				cnt++
			}
		}
		if cnt > 0 {
			center = center.Mul(1 / float64(cnt))
		}
		r0 := c.length * math.Max(1, float64(n)) / (2 * math.Pi)
		for i := 0; i < n; i++ {
			if movable[i] {
				a := 2*math.Pi*float64(i)/math.Max(1, float64(n)) + 0.3
				P[i] = center.Add(geom.Vec{X: r0 * math.Cos(a), Y: r0 * math.Sin(a)})
			}
		}
	}
	// the graph of the items and ports
	adj := make([][]int, N)
	for i := 0; i < N; i++ {
		for j := i + 1; j < N; j++ {
			if (i < n || j < n) && ng.adjacent(nodes[i], nodes[j]) {
				adj[i] = append(adj[i], j)
				adj[j] = append(adj[j], i)
			}
		}
	}
	hops, maxHops := hopMatrix(adj)
	dist := func(i, j int) (float64, float64) {
		h, w := hops[i][j], 1.0
		if h < 0 {
			h, w = maxHops+1, 0.1
		}
		d := float64(h)*c.length + (radius[i]+radius[j])*0.5
		if i >= n || j >= n {
			// ports are on the border
			d = float64(h)*c.length*0.5 + (radius[i]+radius[j])*0.5
		}
		return d, w / (d * d)
	}
	stressSolve(P, movable, dist)
	for i, it := range its {
		it.pos = P[i]
	}
	// overlap removal of the items
	ng.separate(ct)
	r := ng.box(ct)
	if initial && ct > 0 {
		// centered: the position of the group is the center of its box
		m := center(r)
		for _, it := range its {
			it.pos = it.pos.Sub(m)
		}
		r = r.Shift(m.Mul(-1))
	}
	return r
}

// separate removes the overlaps of the items of a container.
func (ng *nestedGraph) separate(ct int) {
	its := ng.items[ct]
	P := make([]geom.Vec, len(its))
	boxes := make([]geom.Rect, len(its))
	movable := make([]bool, len(its))
	for i, it := range its {
		P[i], boxes[i], movable[i] = it.pos, it.box, !it.fixed
	}
	separate(P, boxes, movable, func(i, j int) float64 {
		if its[i].group >= 0 && its[j].group >= 0 {
			return ng.gm
		}
		if its[i].group >= 0 || its[j].group >= 0 {
			return ng.gm
		}
		return ng.c.margin
	})
	for i, it := range its {
		it.pos = P[i]
	}
}

// assign sets the positions of the free nodes.
func (ng *nestedGraph) assign(ct int, off geom.Vec) {
	for _, it := range ng.items[ct] {
		p := off.Add(it.pos)
		if it.group >= 0 {
			ng.assign(it.group+1, p)
		} else if !it.fixed {
			ng.c.pos[it.node] = p
		}
	}
}

// hopMatrix returns the lengths of the shortest paths (-1: not connected)
// and the maximum length.
func hopMatrix(adj [][]int) ([][]int, int) {
	N := len(adj)
	hops := make([][]int, N)
	maxHops := 1
	for i := range adj {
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
	return hops, maxHops
}

// stressSolve moves the movable points to minimize the stress (localized
// stress majorization).
func stressSolve(P []geom.Vec, movable []bool, dist func(i, j int) (float64, float64)) {
	for iter := 0; iter < 300; iter++ {
		moved := 0.0
		for i := range P {
			if !movable[i] {
				continue
			}
			var sum geom.Vec
			wsum := 0.0
			for j := range P {
				if j == i {
					continue
				}
				d, w := dist(i, j)
				v := P[i].Sub(P[j])
				l := v.Len()
				if l < 1e-9 {
					v, l = geom.Vec{X: 1e-3 * float64(i+1), Y: 1e-3}, 1e-3
				}
				sum = sum.Add(P[j].Add(v.Mul(d / l)).Mul(w))
				wsum += w
			}
			if wsum > 0 {
				p := sum.Mul(1 / wsum)
				moved = math.Max(moved, p.Dist(P[i]))
				P[i] = p
			}
		}
		if moved < 1e-3 {
			break
		}
	}
}

// separate removes the overlaps of boxes (relative to the points) by
// pushing them apart along the axis of the minimal overlap.
func separate(P []geom.Vec, boxes []geom.Rect, movable []bool, margin func(i, j int) float64) {
	for iter := 0; iter < 100; iter++ {
		any := false
		for i := range P {
			for j := i + 1; j < len(P); j++ {
				if !movable[i] && !movable[j] {
					continue
				}
				m := margin(i, j)
				bi, bj := boxes[i].Shift(P[i]), boxes[j].Shift(P[j])
				ox := math.Min(bi.Max.X, bj.Max.X) - math.Max(bi.Min.X, bj.Min.X) + m
				oy := math.Min(bi.Max.Y, bj.Max.Y) - math.Max(bi.Min.Y, bj.Min.Y) + m
				if ox <= 0 || oy <= 0 {
					continue
				}
				any = true
				d := center(bj).Sub(center(bi))
				var push geom.Vec
				if ox < oy {
					push = geom.Vec{X: math.Copysign(ox, d.X+1e-9)}
				} else {
					push = geom.Vec{Y: math.Copysign(oy, d.Y+1e-9)}
				}
				switch {
				case movable[i] && movable[j]:
					P[i], P[j] = P[i].Sub(push.Mul(0.5)), P[j].Add(push.Mul(0.5))
				case movable[i]:
					P[i] = P[i].Sub(push)
				default:
					P[j] = P[j].Add(push)
				}
			}
		}
		if !any {
			break
		}
	}
}
