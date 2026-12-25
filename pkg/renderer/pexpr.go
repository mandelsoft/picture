package renderer

import (
	"fmt"
	"math"
	"sort"

	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// pval is the value of a point expression: a number or a vector (in
// internal coordinates, y axis down).
type pval struct {
	vec bool
	v   geom.Vec
	n   float64
}

func (p pval) kind() string {
	if p.vec {
		return "point"
	}
	return "number"
}

func num(f float64) pval    { return pval{n: f} }
func vec(v geom.Vec) pval   { return pval{vec: true, v: v} }
func (p pval) user() string { return fmt.Sprintf("(%s %s)", geom.Num(p.v.X), geom.Num(-p.v.Y)) }

// pointFuncs are the functions of point expressions with their arguments:
// p point, n number, e element reference.
var pointFuncs = map[string]string{
	"mid":     "pp",
	"between": "ppn",
	"polar":   "nn",
	"rotate":  "pn",
	"dist":    "pp",
	"angle":   "pp",
	"length":  "p",
	"x":       "p",
	"y":       "p",
	"width":   "e",
	"height":  "e",
	"border":  "ep",
}

var pointFuncDocs = map[string]string{
	"mid":     "mid(p, q): middle between two points",
	"between": "between(p, q, t): point at fraction t from p to q, for example 30%",
	"polar":   "polar(length, angle): vector with length and direction",
	"rotate":  "rotate(v, angle): vector rotated counterclockwise",
	"dist":    "dist(p, q): distance of two points",
	"angle":   "angle(p, q): direction from p to q in degrees",
	"length":  "length(v): length of a vector",
	"x":       "x(p): x coordinate",
	"y":       "y(p): y coordinate",
	"width":   "width(e): width of element e (scaled, without rotation)",
	"height":  "height(e): height of element e (scaled, without rotation)",
	"border":  "border(e, p): point where the line from the center of element e to p crosses its outline",
}

// PointFunctions returns the names and descriptions of the functions of
// point expressions (besides the numeric built-in functions).
func PointFunctions() [][2]string {
	var res [][2]string
	for n := range pointFuncs {
		res = append(res, [2]string{n, pointFuncDocs[n]})
	}
	sort.Slice(res, func(i, j int) bool { return res[i][0] < res[j][0] })
	return res
}

func (s *scope) evalPExpr(e *spec.PExpr, self *node) (pval, error) {
	switch e.Op {
	case "num":
		return num(e.Num), nil
	case "term":
		if x, ok, err := s.exportValue(*e.Term, self); ok {
			return x, err
		}
		v, err := s.evalTerms([]spec.Term{*e.Term}, self)
		return vec(v), err
	case "neg":
		x, err := s.evalPExpr(e.Args[0], self)
		if err != nil {
			return pval{}, err
		}
		return pval{vec: x.vec, v: x.v.Mul(-1), n: -x.n}, nil
	case "vec":
		x, err := s.number(e.Args[0], self, "x coordinate")
		if err != nil {
			return pval{}, err
		}
		y, err := s.number(e.Args[1], self, "y coordinate")
		if err != nil {
			return pval{}, err
		}
		return vec(geom.Vec{X: x, Y: -y}), nil
	case "+", "-", "*", "/":
		l, err := s.evalPExpr(e.Args[0], self)
		if err != nil {
			return pval{}, err
		}
		r, err := s.evalPExpr(e.Args[1], self)
		if err != nil {
			return pval{}, err
		}
		return binaryPoint(e.Op, l, r)
	case "call":
		return s.callPoint(e, self)
	}
	return pval{}, fmt.Errorf("invalid point expression")
}

func binaryPoint(op string, l, r pval) (pval, error) {
	switch op {
	case "+", "-":
		if l.vec != r.vec {
			return pval{}, fmt.Errorf("%s: cannot combine a %s and a %s", op, l.kind(), r.kind())
		}
		if op == "-" {
			r = pval{vec: r.vec, v: r.v.Mul(-1), n: -r.n}
		}
		return pval{vec: l.vec, v: l.v.Add(r.v), n: l.n + r.n}, nil
	case "*":
		switch {
		case l.vec && r.vec:
			return pval{}, fmt.Errorf("*: two points cannot be multiplied")
		case l.vec:
			return vec(l.v.Mul(r.n)), nil
		case r.vec:
			return vec(r.v.Mul(l.n)), nil
		}
		return num(l.n * r.n), nil
	}
	if r.vec {
		return pval{}, fmt.Errorf("/: division by a point")
	}
	if r.n == 0 {
		return pval{}, fmt.Errorf("division by zero")
	}
	if l.vec {
		return vec(l.v.Mul(1 / r.n)), nil
	}
	return num(l.n / r.n), nil
}

func (s *scope) number(e *spec.PExpr, self *node, what string) (float64, error) {
	v, err := s.evalPExpr(e, self)
	if err != nil {
		return 0, err
	}
	if v.vec {
		return 0, fmt.Errorf("%s: number expected, found point %s", what, v.user())
	}
	return v.n, nil
}

func (s *scope) callPoint(e *spec.PExpr, self *node) (pval, error) {
	sig, ok := pointFuncs[e.Name]
	if !ok {
		f, ok := expr.Numeric(e.Name)
		if !ok {
			return pval{}, fmt.Errorf("unknown function %q in point expression", e.Name)
		}
		var args []float64
		for i, a := range e.Args {
			n, err := s.number(a, self, fmt.Sprintf("%s: argument %d", e.Name, i+1))
			if err != nil {
				return pval{}, err
			}
			args = append(args, n)
		}
		r, err := f(args)
		return num(r), err
	}
	if len(e.Args) != len(sig) {
		return pval{}, fmt.Errorf("%s: %d argument(s) expected, found %d", e.Name, len(sig), len(e.Args))
	}
	var pts []geom.Vec
	var ns []float64
	var elem *node
	var acc geom.Xform
	for i, a := range e.Args {
		switch sig[i] {
		case 'e':
			if a.Op != "term" || a.Term.Kind != spec.TermRef {
				return pval{}, fmt.Errorf("%s: element name expected", e.Name)
			}
			m, x, anchor, err := s.target(*a.Term, self)
			if err != nil {
				return pval{}, err
			}
			if anchor != "" {
				return pval{}, fmt.Errorf("%s: element name expected, found anchor %s", e.Name, anchor)
			}
			elem, acc = m, x
		default:
			v, err := s.evalPExpr(a, self)
			if err != nil {
				return pval{}, err
			}
			if v.vec != (sig[i] == 'p') {
				return pval{}, fmt.Errorf("%s: argument %d: %s expected, found %s", e.Name, i+1, map[byte]string{'p': "point", 'n': "number"}[sig[i]], v.kind())
			}
			if v.vec {
				pts = append(pts, v.v)
			} else {
				ns = append(ns, v.n)
			}
		}
	}
	switch e.Name {
	case "mid":
		return vec(pts[0].Lerp(pts[1], 0.5)), nil
	case "between":
		return vec(pts[0].Lerp(pts[1], ns[0])), nil
	case "polar":
		return vec(geom.Dir(ns[1]).Mul(ns[0])), nil
	case "rotate":
		return vec(pts[0].Rotate(ns[0])), nil
	case "dist":
		return num(pts[0].Dist(pts[1])), nil
	case "angle":
		d := pts[1].Sub(pts[0])
		return num(math.Atan2(-d.Y, d.X) * 180 / math.Pi), nil
	case "length":
		return num(pts[0].Len()), nil
	case "x":
		return num(pts[0].X), nil
	case "y":
		return num(-pts[0].Y), nil
	case "width":
		return num(elem.w * elem.scale * acc.S), nil
	case "height":
		return num(elem.h * elem.scale * acc.S), nil
	case "border":
		if elem.kind == lineKind {
			return pval{}, fmt.Errorf("border: element with an outline expected, found line %s", elem)
		}
		return vec(acc.Apply(elem.clipToward(acc.Invert(pts[0])))), nil
	}
	return pval{}, fmt.Errorf("unknown function %q", e.Name)
}
