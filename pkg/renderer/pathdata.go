package renderer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// pathSeg is a segment of parsed path data: M, L, C (absolute points) or Z.
type pathSeg struct {
	op  byte
	pts []geom.Vec
}

// parsePathData parses SVG like path data: the commands M, L, H, V, C, S,
// Q, T, A and Z (upper case absolute, lower case relative). Quadratic
// curves and arcs are converted to cubic curves.
func parsePathData(d string) ([]pathSeg, error) {
	toks, err := pathTokens(d)
	if err != nil {
		return nil, err
	}
	var segs []pathSeg
	var cur, start, lastCtrl geom.Vec
	var lastOp byte
	i := 0
	num := func() (float64, error) {
		if i >= len(toks) || toks[i].cmd != 0 {
			return 0, fmt.Errorf("path: number expected")
		}
		i++
		return toks[i-1].num, nil
	}
	pt := func(rel bool) (geom.Vec, error) {
		x, err := num()
		if err != nil {
			return geom.Vec{}, err
		}
		y, err := num()
		if err != nil {
			return geom.Vec{}, err
		}
		p := geom.Vec{X: x, Y: y}
		if rel {
			p = p.Add(cur)
		}
		return p, nil
	}
	var cmd byte
	for i < len(toks) {
		if toks[i].cmd != 0 {
			cmd = toks[i].cmd
			i++
		} else if cmd == 0 {
			return nil, fmt.Errorf("path: command expected")
		}
		rel := cmd >= 'a'
		up := cmd &^ 0x20
		if up != 'Z' && i >= len(toks) {
			return nil, fmt.Errorf("path: arguments of %c expected", cmd)
		}
		if len(segs) == 0 && up != 'M' {
			return nil, fmt.Errorf("path: must start with M")
		}
		ctrl := cur
		switch up {
		case 'M':
			p, err := pt(rel)
			if err != nil {
				return nil, err
			}
			segs = append(segs, pathSeg{'M', []geom.Vec{p}})
			cur, start = p, p
			// further pairs are line segments
			if rel {
				cmd = 'l'
			} else {
				cmd = 'L'
			}
		case 'L':
			p, err := pt(rel)
			if err != nil {
				return nil, err
			}
			segs = append(segs, pathSeg{'L', []geom.Vec{p}})
			cur = p
		case 'H', 'V':
			v, err := num()
			if err != nil {
				return nil, err
			}
			p := cur
			if up == 'H' {
				p.X = v
				if rel {
					p.X += cur.X
				}
			} else {
				p.Y = v
				if rel {
					p.Y += cur.Y
				}
			}
			segs = append(segs, pathSeg{'L', []geom.Vec{p}})
			cur = p
		case 'C', 'S':
			var c1 geom.Vec
			if up == 'C' {
				if c1, err = pt(rel); err != nil {
					return nil, err
				}
			} else {
				c1 = cur
				if lastOp == 'C' || lastOp == 'S' {
					c1 = cur.Mul(2).Sub(lastCtrl)
				}
			}
			c2, err := pt(rel)
			if err != nil {
				return nil, err
			}
			p, err := pt(rel)
			if err != nil {
				return nil, err
			}
			segs = append(segs, pathSeg{'C', []geom.Vec{c1, c2, p}})
			cur, ctrl = p, c2
		case 'Q', 'T':
			var c geom.Vec
			if up == 'Q' {
				if c, err = pt(rel); err != nil {
					return nil, err
				}
			} else {
				c = cur
				if lastOp == 'Q' || lastOp == 'T' {
					c = cur.Mul(2).Sub(lastCtrl)
				}
			}
			p, err := pt(rel)
			if err != nil {
				return nil, err
			}
			segs = append(segs, pathSeg{'C', []geom.Vec{cur.Add(c.Sub(cur).Mul(2.0 / 3)), p.Add(c.Sub(p).Mul(2.0 / 3)), p}})
			cur, ctrl = p, c
		case 'A':
			var v [5]float64
			for k := range v {
				if v[k], err = num(); err != nil {
					return nil, err
				}
			}
			p, err := pt(rel)
			if err != nil {
				return nil, err
			}
			if v[0] == 0 || v[1] == 0 {
				segs = append(segs, pathSeg{'L', []geom.Vec{p}})
			} else {
				// y up: the sweep flag keeps its meaning on the screen (1: clockwise)
				for _, c := range arcCubics(cur, p, v[0], v[1], -v[2], v[3] != 0, v[4] == 0) {
					segs = append(segs, pathSeg{'C', []geom.Vec{c[0], c[1], c[2]}})
				}
			}
			cur = p
		case 'Z':
			segs = append(segs, pathSeg{op: 'Z'})
			cur = start
		default:
			return nil, fmt.Errorf("path: unknown command %c", cmd)
		}
		lastOp, lastCtrl = up, ctrl
	}
	if len(segs) == 0 {
		return nil, fmt.Errorf("path: empty")
	}
	return segs, nil
}

type pathToken struct {
	cmd byte
	num float64
}

func pathTokens(d string) ([]pathToken, error) {
	var res []pathToken
	for i := 0; i < len(d); {
		c := d[i]
		switch {
		case c == ' ' || c == ',' || c == '\t' || c == '\n' || c == '\r':
			i++
		case strings.IndexByte("MLHVCSQTAZmlhvcsqtaz", c) >= 0:
			res = append(res, pathToken{cmd: c})
			i++
		case c == '-' || c == '+' || c == '.' || unicode.IsDigit(rune(c)):
			j := i + 1
			dot := c == '.'
			for j < len(d) {
				e := d[j]
				switch {
				case unicode.IsDigit(rune(e)):
				case e == '.' && !dot:
					dot = true
				case (e == 'e' || e == 'E') && j+1 < len(d):
					j++
					if d[j] == '-' || d[j] == '+' {
						j++
					}
					for j < len(d) && unicode.IsDigit(rune(d[j])) {
						j++
					}
					goto done
				default:
					goto done
				}
				j++
			}
		done:
			f, err := strconv.ParseFloat(d[i:j], 64)
			if err != nil {
				return nil, fmt.Errorf("path: invalid number %q", d[i:j])
			}
			res = append(res, pathToken{num: f})
			i = j
		default:
			return nil, fmt.Errorf("path: unexpected character %q", c)
		}
	}
	return res, nil
}

// pathOutline builds the outline of a path element: the path data (user
// coordinates, y up) centered at the center of its bounding box, scaled to
// the size of the element if given. It returns the outline and the end
// points of the segments (the vertices).
func (n *node) pathOutline() error {
	segs, err := parsePathData(string(n.el.Path))
	if err != nil {
		return fmt.Errorf("%s: %w", n, err)
	}
	// bounding box of the drawn curve
	probe := buildPath(segs, func(p geom.Vec) geom.Vec { return p })
	var bb geom.Rect
	for _, p := range probe.Flat {
		bb.Add(p)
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
	tr := func(p geom.Vec) geom.Vec { return geom.Vec{X: (p.X - c.X) * sx, Y: -(p.Y - c.Y) * sy} }
	n.outline = buildPath(segs, tr)
	if len(n.el.Anchors) > 0 {
		n.fixed = map[string]geom.Vec{}
		for name, p := range n.el.Anchors {
			v, err := fixedPoint(p)
			if err != nil {
				return fmt.Errorf("%s: anchor %q: %w", n, name, err)
			}
			n.fixed[name] = tr(v)
		}
	}
	for _, s := range segs {
		if len(s.pts) > 0 {
			n.verts = append(n.verts, tr(s.pts[len(s.pts)-1]))
		}
	}
	return nil
}

func buildPath(segs []pathSeg, tr func(geom.Vec) geom.Vec) *geom.Path {
	p := &geom.Path{}
	for _, s := range segs {
		switch s.op {
		case 'M':
			p.MoveTo(tr(s.pts[0]))
		case 'L':
			p.LineTo(tr(s.pts[0]))
		case 'C':
			p.CubicTo(tr(s.pts[0]), tr(s.pts[1]), tr(s.pts[2]))
		case 'Z':
			p.Close()
		}
	}
	return p
}

// fixedPoint evaluates a point given by coordinates only: (x;y), polar
// vectors and their sums, for example the anchors of paths in the
// coordinates of their path data.
func fixedPoint(p *spec.Point) (geom.Vec, error) {
	if p == nil || len(p.Terms) == 0 || p.Relative || len(p.List) > 0 {
		return geom.Vec{}, fmt.Errorf("a point in the coordinates of the path data expected: (x;y)")
	}
	var v geom.Vec
	for _, t := range p.Terms {
		var d geom.Vec
		switch t.Kind {
		case spec.TermVec:
			d = geom.Vec{X: t.X, Y: t.Y}
		case spec.TermPolar:
			d = geom.Dir(t.Angle).Mul(t.Length)
		default:
			return geom.Vec{}, fmt.Errorf("%q: only coordinates in the path data, (x;y), allowed", p.Src)
		}
		v = v.Add(d.Mul(t.Sign))
	}
	return v, nil
}
