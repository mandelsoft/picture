package geom

import (
	"math"
	"sort"
)

// Union returns the outline of the union of closed polygons: the parts of
// their edges outside of all other polygons, joined to closed loops
// (outer loops counterclockwise, holes clockwise). Curves are given as
// flattened polygons.
func Union(polys [][]Vec) [][]Vec { return boolean(polys, opUnion) }

// Cut returns the outline of the first polygon without the others: the
// parts of its edges outside of the others and the parts of the edges of
// the others inside it (reversed), joined to closed loops (outer loops
// counterclockwise, holes clockwise).
func Cut(polys [][]Vec) [][]Vec { return boolean(polys, opCut) }

// Intersection returns the outline of the area common to all polygons: the
// parts of their edges inside all other polygons, joined to closed loops.
func Intersection(polys [][]Vec) [][]Vec { return boolean(polys, opIntersection) }

const (
	opUnion = iota
	opCut
	opIntersection
)

func boolean(polys [][]Vec, op int) [][]Vec {
	const eps = 1e-7
	// counterclockwise polygons without repeated points
	var ps [][]Vec
	for _, p := range polys {
		q := dedup(p, eps)
		if len(q) < 3 {
			continue
		}
		if signedArea(q) < 0 {
			q = reverse(q)
		}
		ps = append(ps, q)
	}
	if len(ps) == 0 {
		return nil
	}
	type edge struct {
		poly int
		a, b Vec
	}
	// the split points of each edge (parameter t along the edge)
	type key struct{ p, i int }
	splits := map[key][]float64{}
	for i := range ps {
		for j := i + 1; j < len(ps); j++ {
			for ei := range ps[i] {
				a1, a2 := ps[i][ei], ps[i][(ei+1)%len(ps[i])]
				for ej := range ps[j] {
					b1, b2 := ps[j][ej], ps[j][(ej+1)%len(ps[j])]
					for _, t := range intersections(a1, a2, b1, b2) {
						splits[key{i, ei}] = append(splits[key{i, ei}], t[0])
						splits[key{j, ej}] = append(splits[key{j, ej}], t[1])
					}
				}
			}
		}
	}
	// the points shared by touching edges must be equal: snap them
	snap := func(v Vec) Vec {
		return Vec{X: math.Round(v.X/eps) * eps, Y: math.Round(v.Y/eps) * eps}
	}
	var kept []edge
	for i, p := range ps {
		for ei := range p {
			a, b := p[ei], p[(ei+1)%len(p)]
			ts := append([]float64{0, 1}, splits[key{i, ei}]...)
			sort.Float64s(ts)
			for k := 0; k+1 < len(ts); k++ {
				if ts[k+1]-ts[k] < 1e-9 {
					continue
				}
				s, e := a.Lerp(b, ts[k]), a.Lerp(b, ts[k+1])
				keep, rev := keepEdge(ps, i, s, e), false
				switch op {
				case opCut:
					keep, rev = keepCut(ps, i, s, e), i > 0
				case opIntersection:
					keep = keepIntersection(ps, i, s, e)
				}
				if rev {
					s, e = e, s
				}
				if keep {
					kept = append(kept, edge{i, snap(s), snap(e)})
				}
			}
		}
	}
	// join the edges to loops
	from := map[Vec][]int{}
	for k, e := range kept {
		from[e.a] = append(from[e.a], k)
	}
	used := make([]bool, len(kept))
	var res [][]Vec
	for k := range kept {
		if used[k] {
			continue
		}
		var loop []Vec
		cur := k
		for !used[cur] {
			used[cur] = true
			e := kept[cur]
			loop = append(loop, e.a)
			next := -1
			for _, c := range from[e.b] {
				if !used[c] {
					next = c
					break
				}
			}
			if next < 0 {
				break
			}
			cur = next
		}
		if q := simplify(dedup(loop, eps)); len(q) >= 3 {
			res = append(res, q)
		}
	}
	return res
}

// keepEdge reports whether the part s-e of an edge of polygon i belongs to
// the outline of the union: its middle is outside of all other polygons;
// on the outline of another polygon it is kept once if both run in the
// same direction, and dropped if they run against each other (touching).
func keepEdge(ps [][]Vec, i int, s, e Vec) bool {
	m := s.Lerp(e, 0.5)
	d := e.Sub(s)
	for j, q := range ps {
		if j == i {
			continue
		}
		if dir, on := onOutline(q, m); on {
			if d.X*dir.X+d.Y*dir.Y > 0 {
				if j < i {
					return false
				}
				continue
			}
			return false
		}
		if Inside(q, m) {
			return false
		}
	}
	return true
}

// keepCut reports whether the part s-e of an edge of polygon i belongs to
// the outline of the first polygon without the others: of the first one
// outside of the others, of the others inside the first one and outside of
// the other cut polygons. Parts on another outline are dropped, except of
// the first polygon where a cut polygon touches it from outside.
func keepCut(ps [][]Vec, i int, s, e Vec) bool {
	m := s.Lerp(e, 0.5)
	d := e.Sub(s)
	for j, q := range ps {
		if j == i {
			continue
		}
		if dir, on := onOutline(q, m); on {
			if i == 0 && d.X*dir.X+d.Y*dir.Y < 0 {
				continue // touching from outside
			}
			if i > 0 && j > 0 && d.X*dir.X+d.Y*dir.Y > 0 && j < i {
				return false
			}
			if i > 0 && j > 0 && d.X*dir.X+d.Y*dir.Y > 0 {
				continue
			}
			return false
		}
		in := Inside(q, m)
		if j == 0 && !in || j > 0 && in {
			return false
		}
	}
	return true
}

// keepIntersection reports whether the part s-e of an edge of polygon i
// belongs to the outline of the intersection: its middle is inside of all
// other polygons; on the outline of another polygon it is kept once if
// both run in the same direction.
func keepIntersection(ps [][]Vec, i int, s, e Vec) bool {
	m := s.Lerp(e, 0.5)
	d := e.Sub(s)
	for j, q := range ps {
		if j == i {
			continue
		}
		if dir, on := onOutline(q, m); on {
			if d.X*dir.X+d.Y*dir.Y > 0 && j > i {
				continue
			}
			return false
		}
		if !Inside(q, m) {
			return false
		}
	}
	return true
}

// onOutline reports whether p lies on an edge of the polygon and returns
// the direction of the edge.
func onOutline(q []Vec, p Vec) (Vec, bool) {
	for k := range q {
		a, b := q[k], q[(k+1)%len(q)]
		d := b.Sub(a)
		l := d.Len()
		if l < 1e-12 {
			continue
		}
		t := ((p.X-a.X)*d.X + (p.Y-a.Y)*d.Y) / (l * l)
		if t < -1e-9 || t > 1+1e-9 {
			continue
		}
		if a.Lerp(b, t).Dist(p) < 1e-6*math.Max(1, l) {
			return d, true
		}
	}
	return Vec{}, false
}

// intersections returns the parameters (t on a1-a2, u on b1-b2) of the
// crossings of two segments; for overlapping collinear segments the ends
// of the overlap.
func intersections(a1, a2, b1, b2 Vec) [][2]float64 {
	r, s := a2.Sub(a1), b2.Sub(b1)
	den := r.X*s.Y - r.Y*s.X
	qp := b1.Sub(a1)
	if math.Abs(den) < 1e-12*math.Max(1, r.Len()*s.Len()) {
		// parallel: collinear overlap
		if math.Abs(qp.X*r.Y-qp.Y*r.X) > 1e-9*math.Max(1, r.Len()) {
			return nil
		}
		rr := r.X*r.X + r.Y*r.Y
		ss := s.X*s.X + s.Y*s.Y
		if rr < 1e-18 || ss < 1e-18 {
			return nil
		}
		var res [][2]float64
		add := func(t, u float64) {
			if t >= 0 && t <= 1 && u >= 0 && u <= 1 {
				res = append(res, [2]float64{t, u})
			}
		}
		proj := func(p Vec, o, d Vec, dd float64) float64 {
			return ((p.X-o.X)*d.X + (p.Y-o.Y)*d.Y) / dd
		}
		add(proj(b1, a1, r, rr), 0)
		add(proj(b2, a1, r, rr), 1)
		add(0, proj(a1, b1, s, ss))
		add(1, proj(a2, b1, s, ss))
		return res
	}
	t := (qp.X*s.Y - qp.Y*s.X) / den
	u := (qp.X*r.Y - qp.Y*r.X) / den
	if t < -1e-12 || t > 1+1e-12 || u < -1e-12 || u > 1+1e-12 {
		return nil
	}
	return [][2]float64{{math.Min(1, math.Max(0, t)), math.Min(1, math.Max(0, u))}}
}

func signedArea(p []Vec) float64 {
	a := 0.0
	for i := range p {
		j := (i + 1) % len(p)
		a += p[i].X*p[j].Y - p[j].X*p[i].Y
	}
	return a / 2
}

func reverse(p []Vec) []Vec {
	q := make([]Vec, len(p))
	for i, v := range p {
		q[len(p)-1-i] = v
	}
	return q
}

// dedup removes repeated points (also the closing point).
func dedup(p []Vec, eps float64) []Vec {
	var q []Vec
	for _, v := range p {
		if len(q) > 0 && q[len(q)-1].Dist(v) < eps {
			continue
		}
		q = append(q, v)
	}
	for len(q) > 1 && q[0].Dist(q[len(q)-1]) < eps {
		q = q[:len(q)-1]
	}
	return q
}

// simplify removes points on straight lines between their neighbors.
func simplify(p []Vec) []Vec {
	if len(p) < 4 {
		return p
	}
	var q []Vec
	for i, v := range p {
		a, b := p[(i+len(p)-1)%len(p)], p[(i+1)%len(p)]
		d1, d2 := v.Sub(a), b.Sub(v)
		cross := d1.X*d2.Y - d1.Y*d2.X
		if math.Abs(cross) < 1e-9*math.Max(1, d1.Len()*d2.Len()) && d1.X*d2.X+d1.Y*d2.Y > 0 {
			continue
		}
		q = append(q, v)
	}
	return q
}
