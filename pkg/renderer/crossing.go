package renderer

import (
	"math"
	"sort"

	"github.com/mandelsoft/picture/pkg/geom"
)

// crossingLayout is the state of a graph layout used to reduce the
// crossings of its edges.
type crossingLayout struct {
	nodes     int
	cluster   []int // the free node a node moves with (-1: fixed)
	pos       []geom.Vec
	at        func(i int) geom.Vec
	boxes     []geom.Rect
	active    func(i int) bool
	free      []bool
	members   [][]int
	groupsOf  []map[int]bool
	obstacles []geom.Rect
	margin    float64
	length    float64
	split     bool
	groupGap  func(k int, r geom.Rect) geom.Rect
	edges     [][2]int
	// groupMargin is the distance of nodes to foreign groups (default margin)
	groupMargin float64
	// dist returns the ideal distance of two nodes and its weight
	dist func(i, j int) (float64, float64)
}

// edgeIndices maps the edges to node indices (edges between unknown or
// equal nodes are omitted).
func edgeIndices(edges [][2]string, index map[string]int) [][2]int {
	var res [][2]int
	for _, e := range edges {
		a, ok1 := index[e[0]]
		b, ok2 := index[e[1]]
		if ok1 && ok2 && a != b {
			res = append(res, [2]int{a, b})
		}
	}
	return res
}

func (c *crossingLayout) groupBox(k int) geom.Rect {
	return nestedGroupBoxes(c.members, func(j int) geom.Rect { return c.boxes[j].Shift(c.at(j)) }, c.groupGap)[k]
}

// nestedGroupBoxes returns the areas of the frames of groups: the frame
// of a group encloses its nodes and the frames of the groups it contains.
func nestedGroupBoxes(members [][]int, boxOf func(j int) geom.Rect, frame func(k int, r geom.Rect) geom.Rect) []geom.Rect {
	K := len(members)
	sets := make([]map[int]bool, K)
	for k, ms := range members {
		sets[k] = map[int]bool{}
		for _, j := range ms {
			sets[k][j] = true
		}
	}
	contains := func(l, k int) bool { // l contains k strictly
		if len(sets[l]) <= len(sets[k]) {
			return false
		}
		for j := range sets[k] {
			if !sets[l][j] {
				return false
			}
		}
		return true
	}
	order := make([]int, K)
	for k := range order {
		order[k] = k
	}
	sort.SliceStable(order, func(a, b int) bool { return len(sets[order[a]]) < len(sets[order[b]]) })
	res := make([]geom.Rect, K)
	for _, k := range order {
		var r geom.Rect
		for _, j := range members[k] {
			r.Union(boxOf(j))
		}
		for l := 0; l < K; l++ {
			if contains(k, l) {
				r.Union(res[l])
			}
		}
		res[k] = frame(k, r)
	}
	return res
}

// groupOf returns the first group containing node a but not node b (-1 if
// there is none).
func (c *crossingLayout) groupOf(a, b int) int {
	for k := range c.members {
		if c.groupsOf[a][k] && !c.groupsOf[b][k] {
			return k
		}
	}
	return -1
}

func center(r geom.Rect) geom.Vec { return r.Min.Add(r.Max).Mul(0.5) }

// boxHit returns the point where the line from the center of r to p leaves r.
func boxHit(r geom.Rect, p geom.Vec) geom.Vec {
	c := center(r)
	d := p.Sub(c)
	t := math.Inf(1)
	if d.X != 0 {
		t = math.Min(t, math.Abs(r.Width()/2/d.X))
	}
	if d.Y != 0 {
		t = math.Min(t, math.Abs(r.Height()/2/d.Y))
	}
	if math.IsInf(t, 1) || t > 1 {
		return p
	}
	return c.Add(d.Mul(t))
}

// segments returns the drawn segments of the edges (split at the frames of
// groups with groupEdges: split).
func (c *crossingLayout) segments() [][2]geom.Vec {
	var res [][2]geom.Vec
	for _, e := range c.edges {
		a, b := c.at(e[0]), c.at(e[1])
		gs, gt := -1, -1
		if c.split {
			gs, gt = c.groupOf(e[0], e[1]), c.groupOf(e[1], e[0])
		}
		if gs < 0 && gt < 0 {
			res = append(res, [2]geom.Vec{a, b})
			continue
		}
		s, t := a, b
		var bs, bt geom.Rect
		if gs >= 0 {
			bs = c.groupBox(gs)
			s = center(bs)
		}
		if gt >= 0 {
			bt = c.groupBox(gt)
			t = center(bt)
		}
		ps, pt := a, b
		if gs >= 0 {
			ps = boxHit(bs, t)
			res = append(res, [2]geom.Vec{a, ps})
		}
		if gt >= 0 {
			pt = boxHit(bt, s)
			res = append(res, [2]geom.Vec{pt, b})
		}
		res = append(res, [2]geom.Vec{ps, pt})
	}
	return res
}

// crosses reports whether two segments cross properly (segments with a
// common end point do not cross).
func crosses(p, q [2]geom.Vec) bool {
	const eps = 1e-6
	for _, a := range p {
		for _, b := range q {
			if a.Dist(b) < eps {
				return false
			}
		}
	}
	cross := func(o, a, b geom.Vec) float64 {
		return (a.X-o.X)*(b.Y-o.Y) - (a.Y-o.Y)*(b.X-o.X)
	}
	d1 := cross(q[0], q[1], p[0])
	d2 := cross(q[0], q[1], p[1])
	d3 := cross(p[0], p[1], q[0])
	d4 := cross(p[0], p[1], q[1])
	return d1*d2 < -eps && d3*d4 < -eps
}

// score returns the number of crossings (including edges through other
// nodes) and the stress of the layout.
func (c *crossingLayout) score() (int, float64) {
	segs := c.segments()
	n := 0
	for i := range segs {
		for j := i + 1; j < len(segs); j++ {
			if crosses(segs[i], segs[j]) {
				n++
			}
		}
	}
	// edges through other nodes count as crossings
	for _, sg := range segs {
		for i := 0; i < c.nodes; i++ {
			if !c.active(i) {
				continue
			}
			b := c.boxes[i].Shift(c.at(i))
			if inBox(b, sg[0]) || inBox(b, sg[1]) {
				continue
			}
			// with a clearance: edges passing closely count as well
			if b = b.Expand(c.margin / 2); inBox(b, sg[0]) || inBox(b, sg[1]) {
				continue
			}
			if segmentHitsBox(sg, b) {
				n++
			}
		}
	}
	// the stress of the layout
	stress := 0.0
	for i := 0; i < c.nodes; i++ {
		for j := i + 1; j < c.nodes; j++ {
			if !c.active(i) || !c.active(j) {
				continue
			}
			d, w := c.dist(i, j)
			l := c.at(i).Dist(c.at(j)) - d
			stress += w * l * l
		}
	}
	return n, stress
}

func overlaps(a, b geom.Rect, margin float64) bool {
	return math.Min(a.Max.X, b.Max.X)-math.Max(a.Min.X, b.Min.X)+margin > 0 &&
		math.Min(a.Max.Y, b.Max.Y)-math.Max(a.Min.Y, b.Min.Y)+margin > 0
}

// violations counts the overlaps of free nodes with other nodes, obstacles
// or foreign groups, and of groups.
func (c *crossingLayout) violations() map[[3]int]bool {
	n := map[[3]int]bool{}
	box := func(i int) geom.Rect { return c.boxes[i].Shift(c.at(i)) }
	for i := 0; i < c.nodes; i++ {
		if !c.active(i) || c.cluster[i] < 0 {
			continue
		}
		bi := box(i)
		for j := 0; j < c.nodes; j++ {
			if j == i || !c.active(j) || (c.cluster[j] == c.cluster[i]) {
				continue
			}
			if overlaps(bi, box(j), c.margin*0.99) {
				n[[3]int{0, i, j}] = true
			}
		}
		for o, ob := range c.obstacles {
			if overlaps(bi, ob, c.margin*0.99) {
				n[[3]int{1, i, o}] = true
			}
		}
		for k := range c.members {
			if !c.groupsOf[i][k] && overlaps(bi, c.groupBox(k), math.Max(c.margin, c.groupMargin)*0.99) {
				n[[3]int{2, i, k}] = true
			}
		}
	}
	gm := math.Max(c.margin, c.length/2) * 0.99
	for k := range c.members {
		for l := k + 1; l < len(c.members); l++ {
			common := false
			for _, j := range c.members[l] {
				common = common || c.groupsOf[j][k]
			}
			if !common && overlaps(c.groupBox(k), c.groupBox(l), gm) {
				n[[3]int{3, k, l}] = true
			}
		}
	}
	return n
}

// reduceCrossings moves or swaps free clusters as long as this improves
// the score without violating the overlap conditions (deterministic).
func reduceCrossings(c *crossingLayout) {
	if len(c.edges) < 2 {
		return
	}
	var roots []int
	for i := 0; i < c.nodes; i++ {
		if c.free[i] {
			roots = append(roots, i)
		}
	}
	if len(roots) == 0 {
		return
	}
	cr, stress := c.score()
	if cr == 0 {
		return
	}
	// moves must reduce the crossings, without adding overlaps (the overlap
	// removal may have left some) and without distorting the layout too much
	viol := c.violations()
	limit := stress*1.5 + 1e-3
	better := func(ncr int, ns float64, bcr int, bs float64) bool {
		return ncr < bcr || (ncr == bcr && ns < bs-1e-9)
	}
	accept := func() (int, float64, bool) {
		ncr, ns := c.score()
		if ncr >= cr || ns > limit || !subsetOf(c.violations(), viol) {
			return 0, 0, false
		}
		return ncr, ns, true
	}
	// candidate offsets: a grid within two edge lengths
	var offsets []geom.Vec
	for x := -8; x <= 8; x++ {
		for y := -8; y <= 8; y++ {
			if x != 0 || y != 0 {
				offsets = append(offsets, geom.Vec{X: float64(x), Y: float64(y)}.Mul(c.length/4))
			}
		}
	}
	for pass := 0; pass < 20 && cr > 0; pass++ {
		improved := false
		for _, r := range roots {
			// the best candidate position
			old, bestPos := c.pos[r], c.pos[r]
			bcr, bs, found := cr, math.Inf(1), false
			for _, d := range offsets {
				c.pos[r] = old.Add(d)
				if ncr, ns, ok := accept(); ok && better(ncr, ns, bcr, bs) {
					bcr, bs, bestPos, found = ncr, ns, c.pos[r], true
				}
			}
			c.pos[r] = bestPos
			if found {
				cr, improved = bcr, true
			}
		}
		for x, r := range roots {
			for _, q := range roots[x+1:] {
				pr, pq := c.pos[r], c.pos[q]
				c.pos[r], c.pos[q] = pq, pr
				if ncr, _, ok := accept(); ok {
					cr, improved = ncr, true
				} else {
					c.pos[r], c.pos[q] = pr, pq
				}
			}
		}
		if !improved {
			break
		}
	}
}

// segmentHitsBox reports whether a segment intersects a rectangle.
func segmentHitsBox(s [2]geom.Vec, r geom.Rect) bool {
	if inBox(r, s[0]) || inBox(r, s[1]) {
		return true
	}
	c := [4]geom.Vec{r.Min, {X: r.Max.X, Y: r.Min.Y}, r.Max, {X: r.Min.X, Y: r.Max.Y}}
	for k := 0; k < 4; k++ {
		if crosses(s, [2]geom.Vec{c[k], c[(k+1)%4]}) {
			return true
		}
	}
	return false
}

// inBox reports whether p is inside of r.
func inBox(r geom.Rect, p geom.Vec) bool {
	return p.X > r.Min.X && p.X < r.Max.X && p.Y > r.Min.Y && p.Y < r.Max.Y
}

// subsetOf reports whether all elements of a are elements of b.
func subsetOf(a, b map[[3]int]bool) bool {
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}
