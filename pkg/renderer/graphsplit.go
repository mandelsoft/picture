package renderer

import (
	"fmt"
	"sort"
	"strings"

	"github.com/mandelsoft/picture/pkg/spec"
)

// edgeSplitter splits the edges of a graph between nodes of different
// groups (groupEdges: split): an edge from the source (or the frame of its
// group) to the frame of the group of the target, and edges from the
// frames to the nodes. Edges with the same source and target group share
// the edge between the frames.
type edgeSplitter struct {
	seen  map[string]string // keys of the generated edges -> names
	elems map[string]*spec.Element
	// links are the settings of the edges between the frames of groups
	links *spec.Element
	// counts are the numbers of the edges of the shared parts in their
	// direction and in the opposite one
	counts map[string]*[2]int
	// reversed marks the keys of parts reused in the opposite direction
	reversed map[string]bool
	// order are the names of the counted parts
	order []string
	count int
}

// groupChain returns the frames of the groups containing node a but not
// node b, the outermost (largest) first.
func groupChain(g *graphInfo, frames []string, a, b string) []string {
	type entry struct {
		frame string
		size  int
	}
	var es []entry
	for k, ms := range g.groups {
		in, other := false, false
		for _, m := range ms {
			in = in || m == a
			other = other || m == b
		}
		if in && !other {
			es = append(es, entry{frames[k], len(ms)})
		}
	}
	sort.SliceStable(es, func(i, j int) bool { return es[i].size > es[j].size })
	res := make([]string, len(es))
	for i, e := range es {
		res[i] = e.frame
	}
	return res
}

// endKey identifies the end of an edge.
func endKey(p *spec.Point) string {
	t := p.Terms[0]
	return t.Ref + "." + strings.Join(t.Path, ".") + "@" + t.Anchor
}

func noHead(a *spec.Arrows, start, end bool) *spec.Arrows {
	r := &spec.Arrows{}
	if a != nil {
		*r = *a
	}
	if start {
		r.Start = &spec.Head{Type: "none"}
	}
	if end {
		r.End = &spec.Head{Type: "none"}
	}
	return r
}

func (sp *edgeSplitter) split(l *spec.Element, g *graphInfo, frames []string) []*spec.Element {
	a, b := pointRef(l.From), pointRef(l.To)
	if a == "" || b == "" {
		return []*spec.Element{l}
	}
	sc, tc := groupChain(g, frames, a, b), groupChain(g, frames, b, a)
	if len(sc) == 0 && len(tc) == 0 {
		return []*spec.Element{l}
	}
	var res []*spec.Element
	// segment adds a part of the edge from the end fk to the end tk (keys of
	// the ends), without the heads at the start or the end. Parts with the
	// same ends are shared, a part in the opposite direction is reused with
	// heads at both ends (reversed is then reported).
	count := func(name string, rev bool) {
		if sp.counts == nil {
			sp.counts = map[string]*[2]int{}
		}
		c := sp.counts[name]
		if c == nil {
			c = &[2]int{}
			sp.counts[name] = c
			sp.order = append(sp.order, name)
		}
		if rev {
			c[1]++
		} else {
			c[0]++
		}
	}
	segment := func(fk, tk string, from, to *spec.Point, start, end, main, link bool) (string, bool) {
		if name, ok := sp.seen[fk+"->"+tk]; ok {
			rev := sp.elems[name] != nil && sp.reversed[fk+"->"+tk]
			if link {
				count(name, rev)
			}
			return name, rev
		}
		c := &spec.Element{}
		spec.Merge(c, l)
		if link && sp.links != nil {
			spec.Merge(c, sp.links)
		}
		if name, ok := sp.seen[tk+"->"+fk]; ok {
			// the reverse part: its start gets the end head of this one
			if r := sp.elems[name]; r != nil && !end {
				if h := endHead(c); h != nil {
					arrows := &spec.Arrows{}
					if r.Arrow != nil {
						*arrows = *r.Arrow
					}
					arrows.Start = h
					r.Arrow = arrows
				}
			}
			sp.seen[fk+"->"+tk] = name
			sp.reversed[fk+"->"+tk] = true
			if link {
				count(name, true)
			}
			return name, true
		}
		if !main || c.Name == "" {
			sp.count++
			c.Name = fmt.Sprintf("edge_%d", sp.count)
		}
		if !main {
			c.Via, c.Text, c.Labels = nil, nil, nil
		}
		c.From, c.To = from, to
		c.Arrow = noHead(l.Arrow, start, end)
		sp.seen[fk+"->"+tk] = c.Name
		if sp.elems == nil {
			sp.elems = map[string]*spec.Element{}
		}
		sp.elems[c.Name] = c
		res = append(res, c)
		if link {
			count(c.Name, false)
		}
		return c.Name, false
	}
	clip := func(name string) *spec.Point {
		p, _ := spec.ParsePoint(name + ".*")
		return p
	}
	point := func(s string) *spec.Point {
		p, _ := spec.ParsePoint(s)
		return p
	}
	// the anchors of a part at its start and end, swapped for reused
	// reverse parts
	ends := func(name string, rev bool) (string, string) {
		if rev {
			return name + ".end", name + ".start"
		}
		return name + ".start", name + ".end"
	}
	from, to := l.From, l.To
	fk, tk := endKey(l.From), endKey(l.To)
	if len(sc) > 0 {
		from, fk = clip(sc[0]), "group:"+sc[0]
	}
	if len(tc) > 0 {
		to, tk = clip(tc[0]), "group:"+tc[0]
	}
	mid, rev := segment(fk, tk, from, to, len(sc) > 0, false, true, len(sc) > 0 && len(tc) > 0)
	midStart, midEnd := ends(mid, rev)
	// the source side: from the inner frames to the outer ones
	next, nk := midStart, mid
	for _, fr := range tail(sc) {
		name, rev := segment("group:"+fr, nk, clip(fr), point(next), true, false, false, true)
		next, _ = ends(name, rev)
		nk = name
	}
	if len(sc) > 0 {
		segment(endKey(l.From), nk, l.From, point(next), false, true, false, false)
	}
	// the target side: from the outer frames to the inner ones
	prev, pk := midEnd, mid
	for _, fr := range tail(tc) {
		name, rev := segment(pk, "group:"+fr, point(prev), clip(fr), true, false, false, true)
		_, prev = ends(name, rev)
		pk = name
	}
	if len(tc) > 0 {
		segment(pk, endKey(l.To), point(prev), l.To, true, false, false, false)
	}
	return res
}

// endHead returns the head at the end of an edge (nil for none).
func endHead(e *spec.Element) *spec.Head {
	if e.Arrow != nil && e.Arrow.End != nil {
		if strings.EqualFold(e.Arrow.End.Type, "none") {
			return nil
		}
		h := *e.Arrow.End
		return &h
	}
	if strings.EqualFold(e.Type, "arrow") {
		return &spec.Head{Type: "arrow"}
	}
	return nil
}

// tail returns the elements after the first one.
func tail(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return s[1:]
}

// annotate adds the numbers of the edges to the shared parts: for each
// direction near its start.
func (sp *edgeSplitter) annotate() {
	size := 8.0
	for _, name := range sp.order {
		c, e := sp.counts[name], sp.elems[name]
		if e == nil {
			continue
		}
		gap := 3.0
		if par := multiLines(e.Stroke, ""); par != nil {
			gap += par.total / 2
		} else if e.Stroke != nil && e.Stroke.Width != nil {
			gap += e.Stroke.Width.Apply(1) / 2
		}
		add := func(n int, pos, side string) {
			if n == 0 {
				return
			}
			g, sz := spec.Absolute(gap), spec.Absolute(size)
			e.Labels = append(e.Labels, &spec.Text{Value: fmt.Sprint(n), Position: pos, Size: &sz, Color: "dimgray", Gap: &g, Side: side})
		}
		add(c[0], "start", "above")
		add(c[1], "end", "below")
	}
}
