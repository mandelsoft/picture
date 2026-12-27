package renderer

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// branched reports whether a line branches: from or to are lists of points,
// or a junction is given.
func branched(el *spec.Element) bool {
	return (el.From != nil && len(el.From.List) > 0) || (el.To != nil && len(el.To.List) > 0) || el.Junction != nil
}

// arm is an arm of a branched line: the line from the junction to one of
// its starts or ends.
type arm struct {
	line  *node      // the line of the arm (from the start, or to the end)
	track []geom.Vec // from the junction outward
	start bool       // an arm to a start of the line
}

// resolveBranched resolves a branched line: from each start to the
// junction and from the junction to each end, each arm routed like a line
// of its own (with the start head at the starts, the end head at the ends).
// Lines are drawn as one path of all arms, block arrows as one outline.
func (s *scope) resolveBranched(n *node) error {
	el := n.el
	switch {
	case el.From == nil || el.To == nil:
		return fmt.Errorf("%s: a line requires from and to", n)
	case len(el.Via) > 0:
		return n.withField("via", func() error {
			return fmt.Errorf("%s: via is not possible for branched lines (from or to a list, or junction): the arms are routed by route", n)
		})
	case el.Closed != nil && *el.Closed:
		return fmt.Errorf("%s: a branched line cannot be closed", n)
	case el.Loop != nil:
		return fmt.Errorf("%s: loop is not possible for branched lines", n)
	case len(n.lanes) > 0 || n.laneHost != nil:
		return fmt.Errorf("%s: lanes are not possible for branched lines", n)
	case el.Block == nil && multiLines(el.Stroke, "") != nil:
		return fmt.Errorf("%s: parallel lines are not possible for branched lines", n)
	}
	froms, tos := el.From.Points(), el.To.Points()

	// the junction: given, or the center of the ends
	var j geom.Vec
	if el.Junction != nil {
		err := n.withField("junction", func() (err error) {
			j, err = s.eval(el.Junction, n)
			return err
		})
		if err != nil {
			return err
		}
	} else {
		for i, p := range append(append([]*spec.Point(nil), froms...), tos...) {
			field := "to"
			if i < len(froms) {
				field = "from"
			}
			err := n.withField(field, func() error {
				ep, err := s.endpoint(p, n)
				j = j.Add(ep.p)
				return err
			})
			if err != nil {
				return err
			}
		}
		j = j.Mul(1 / float64(len(froms)+len(tos)))
	}
	jp := spec.NewPoint(j.X, -j.Y) // user coordinates: y axis points up

	start, end := heads(n)
	none := &spec.Head{Type: "none"}
	or := func(h *spec.Head) *spec.Head {
		if h == nil {
			return none
		}
		return h
	}
	zero := 0.0
	line := func(from, to *spec.Point, toStart bool) (*arm, error) {
		e := *el
		e.From, e.To, e.Junction, e.Via = from, to, nil, nil
		if toStart {
			e.Arrow = &spec.Arrows{Start: or(start), End: none}
		} else {
			e.Arrow = &spec.Arrows{Start: none, End: or(end)}
		}
		if g := el.Gap; g != nil {
			gy := g.Y
			if gy == nil {
				gy = g.X
			}
			none := spec.Absolute(zero)
			if toStart {
				e.Gap = &spec.Gap{X: g.X, Y: &none}
			} else {
				e.Gap = &spec.Gap{X: &none, Y: gy}
			}
		}
		m := *n
		m.el = &e
		m.heads, m.path, m.pts, m.track = nil, nil, nil, nil
		m.trackOnly = el.Block != nil
		if err := s.resolveLine(&m); err != nil {
			return nil, err
		}
		a := &arm{line: &m, track: m.track, start: toStart}
		if toStart {
			a.track = reversed(m.track)
		}
		return a, nil
	}
	var arms []*arm
	for _, p := range froms {
		var a *arm
		err := n.withField("from", func() (err error) {
			a, err = line(p, jp, true)
			return err
		})
		if err != nil {
			return err
		}
		arms = append(arms, a)
	}
	for _, p := range tos {
		var a *arm
		err := n.withField("to", func() (err error) {
			a, err = line(jp, p, false)
			return err
		})
		if err != nil {
			return err
		}
		arms = append(arms, a)
	}

	// the track (for the anchors of the line): from the first start over
	// the junction to the first end
	first, last := arms[0], arms[len(froms)]
	n.track = append(reversed(first.track), last.track[1:]...)
	n.pts = []geom.Vec{first.track[len(first.track)-1], j, last.track[len(last.track)-1]}
	n.center = j
	n.junction = &j
	for _, a := range arms {
		if a.start {
			n.starts = append(n.starts, a.track[len(a.track)-1])
		} else {
			n.ends = append(n.ends, a.track[len(a.track)-1])
		}
	}

	if el.Block != nil {
		return n.branchedBlock(arms, start, end)
	}
	n.path = &geom.Path{}
	n.heads = nil
	for _, a := range arms {
		n.arms = append(n.arms, a.line)
		n.path.Append(a.line.path)
		n.heads = append(n.heads, a.line.heads...)
	}
	return nil
}

// branchedBlock draws a branched line as block arrow: one outline around
// all arms, the arms ordered around the junction, the sides of neighbour
// arms meeting at the junction.
func (n *node) branchedBlock(arms []*arm, start, end *spec.Head) error {
	// relative: of the longest arm
	w := n.el.Block.Value
	if n.el.Block.Relative {
		longest := 0.0
		for _, a := range arms {
			longest = math.Max(longest, geom.PolylineLength(a.track))
		}
		w = n.el.Block.Apply(longest)
	}
	if t := n.el.Taper; t != nil && *t {
		return fmt.Errorf("%s: taper is not possible for branched block arrows", n)
	}
	if w <= 0 {
		return n.withField("block", func() error {
			return fmt.Errorf("%s: block: a positive width expected", n)
		})
	}
	type side struct {
		dir         geom.Vec   // direction at the junction
		left, right []geom.Vec // the sides from the junction outward
		cap         []geom.Vec // the end, from the left to the right side
	}
	var sides []*side
	for _, a := range arms {
		h, what := end, "end"
		if a.start {
			h, what = start, "start"
		}
		c, err := n.blockCap(h, what, w)
		if err != nil {
			return err
		}
		track := a.track
		if len(n.el.Corners) > 0 && len(track) > 2 {
			corners, err := n.cornerList(track, false)
			if err != nil {
				return err
			}
			track = geom.Polygon(track, false, corners).Flat
		}
		L := geom.PolylineLength(track)
		if L < 1e-9 || len(track) < 2 {
			return fmt.Errorf("%s: block: an arm of the line has no length", n)
		}
		if c.length > 0.9*L {
			c.length = 0.9 * L
		}
		body := track
		if c.kind == "head" {
			body = trimPolyline(body, c.length, true)
		}
		sd := &side{dir: chord(track[0], track[1], geom.Vec{X: 1})}
		sd.left = offsetPolyline(append([]geom.Vec(nil), body...), false, w/2)
		sd.right = offsetPolyline(append([]geom.Vec(nil), body...), false, -w/2)
		nb := len(body)
		switch c.kind {
		case "head":
			tip := track[len(track)-1]
			b := body[nb-1]
			dir := chord(b, tip, endDirection(track, true))
			nv := geom.Vec{X: -dir.Y, Y: dir.X}
			sd.cap = []geom.Vec{b.Add(nv.Mul(c.width / 2)), tip, b.Sub(nv.Mul(c.width / 2))}
		case "notch":
			d := body[nb-1].Sub(body[nb-2]).Norm()
			sd.cap = []geom.Vec{body[nb-1].Sub(d.Mul(c.length))}
		}
		sides = append(sides, sd)
	}
	// the arms around the junction: the right side of an arm faces the
	// next arm
	j := *n.junction
	angle := func(d geom.Vec) float64 { return math.Atan2(d.Y, d.X) }
	rightTurn := cross(sides[0].dir, sides[0].right[0].Sub(j)) < 0
	sort.SliceStable(sides, func(a, b int) bool {
		if rightTurn {
			return angle(sides[a].dir) > angle(sides[b].dir)
		}
		return angle(sides[a].dir) < angle(sides[b].dir)
	})
	// corner returns the points where the right side of a meets the left
	// side of b
	corner := func(a, b *side) []geom.Vec {
		p, q := a.right[0], b.left[0]
		da := a.right[1].Sub(a.right[0])
		db := b.left[1].Sub(b.left[0])
		den := cross(da, db)
		if math.Abs(den) < 1e-9*da.Len()*db.Len() {
			if p.Dist(q) < 1e-6 {
				return []geom.Vec{p}
			}
			return []geom.Vec{p, q}
		}
		t := cross(q.Sub(p), db) / den
		u := cross(q.Sub(p), da) / den
		if t < 0 || u < 0 {
			// the sides diverge (an angle of more than 180° between the
			// arms): around the junction
			return []geom.Vec{p, q}
		}
		return []geom.Vec{p.Add(da.Mul(t))}
	}
	var out []geom.Vec
	k := len(sides)
	for i, sd := range sides {
		if k > 1 {
			out = append(out, corner(sides[(i+k-1)%k], sd)...)
		} else {
			out = append(out, sd.left[0])
		}
		out = append(out, sd.left[1:]...)
		out = append(out, sd.cap...)
		r := reversed(sd.right)
		if k > 1 {
			r = r[:len(r)-1]
		}
		out = append(out, r...)
	}
	n.heads = nil
	n.path = geom.Polygon(out, true, nil)
	return nil
}

// blockCap is the end of a block arrow.
type blockCap struct {
	kind          string // head, notch or flat
	length, width float64
}

// blockCap returns the end of a block arrow of width w for a line end.
func (n *node) blockCap(h *spec.Head, what string, w float64) (blockCap, error) {
	if h == nil {
		return blockCap{kind: "flat"}, nil
	}
	if h.Element != nil {
		return blockCap{}, fmt.Errorf("%s: block: %s: elements are not possible as heads of block arrows", n, what)
	}
	switch t := strings.ToLower(strings.TrimSpace(h.Type)); t {
	case "", "none":
		return blockCap{kind: "flat"}, nil
	case "notch", "notched":
		return blockCap{kind: "notch", length: spec.LengthOf(h.Size, w/2, w/2)}, nil
	default:
		hw := spec.LengthOf(h.Width, 2*w, 2*w)
		if hw < w {
			hw = w
		}
		return blockCap{kind: "head", width: hw, length: spec.LengthOf(h.Size, 0.8*hw, 0.8*hw)}, nil
	}
}

func cross(a, b geom.Vec) float64 { return a.X*b.Y - a.Y*b.X }

// errList is the error for a list of points where a point is expected.
func errList(n *node, p *spec.Point) error {
	return fmt.Errorf("%s: %s: a list of points is only possible for from and to of lines", n, p)
}
