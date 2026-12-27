package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// gradientType returns the normalized type of a gradient.
func gradientType(g *spec.Gradient) (string, error) {
	switch t := strings.ToLower(g.Type); t {
	case "", "linear":
		return "linear", nil
	case "radial":
		return t, nil
	case "conic", "angular", "circular":
		return "conic", nil
	case modeAlong, modeAcross:
		return t, nil
	default:
		return "", fmt.Errorf("gradient: invalid type %q (use linear, radial, conic, along or across)", g.Type)
	}
}

// gradientStops returns the color stops of a gradient: offsets (or angles
// of conic gradients), the return to the first color of cyclic gradients
// and the bands of stepped gradients.
func gradientStops(g *spec.Gradient) ([]Stop, error) {
	if len(g.Stops) < 2 && !(len(g.Stops) == 1 && g.Cyclic != nil && *g.Cyclic) {
		return nil, fmt.Errorf("gradient: at least two stops required")
	}
	cyclic := g.Cyclic != nil && *g.Cyclic
	cnt := len(g.Stops)
	if cyclic {
		cnt++
	}
	var res []Stop
	for i, s := range g.Stops {
		off := float64(i) / float64(cnt-1)
		switch {
		case s.Offset != nil:
			off = *s.Offset
		case s.Angle != nil:
			off = s.Angle.Degrees() / 360
		}
		c, err := color.Parse(s.Color)
		if err != nil {
			return nil, fmt.Errorf("gradient: %w", err)
		}
		op := c.A * f(s.Opacity, 1)
		if c.None {
			op = 0
		}
		res = append(res, Stop{Offset: math.Max(0, math.Min(1, off)), Color: c, Opacity: op})
	}
	if cyclic {
		first := res[0]
		first.Offset = 1
		res = append(res, first)
	}
	steps := 0
	switch {
	case g.Steps != nil && g.Steps.N > 0:
		steps = g.Steps.N
	case g.Steps != nil && !g.Steps.Auto:
		if g.Steps.N < 0 {
			return nil, fmt.Errorf("gradient: steps must be at least 2")
		}
	case g.Steps != nil || g.Blend != nil:
		// one band per stop
		steps = len(g.Stops)
	}
	if steps != 0 {
		n := steps
		if n < 2 {
			return nil, fmt.Errorf("gradient: steps must be at least 2")
		}
		blend := f(g.Blend, 0)
		if blend < 0 || blend > 1 {
			return nil, fmt.Errorf("gradient: blend must be between 0 and 1")
		}
		cols := make([]Stop, n)
		for k := range cols {
			t := float64(k) / float64(n-1)
			if cyclic {
				t = float64(k) / float64(n) // the last band is not the first color again
			}
			cols[k] = colorAt(res, t)
		}
		// band k is plain between k/n+h and (k+1)/n-h, the transitions
		// between neighboring bands are smooth
		h := blend / float64(2*n)
		at := func(s Stop, o float64) Stop { s.Offset = o; return s }
		var st []Stop
		for k, s := range cols {
			a, b := float64(k)/float64(n)+h, float64(k+1)/float64(n)-h
			if k == 0 && !cyclic {
				a = 0
			}
			if k == n-1 && !cyclic {
				b = 1
			}
			st = append(st, at(s, a), at(s, b))
		}
		if cyclic && h > 0 {
			// the transition from the last band to the first one is split
			// at the end and the start of the gradient
			mid := colorAt([]Stop{at(cols[n-1], 0), at(cols[0], 1)}, 0.5)
			st = append(append([]Stop{at(mid, 0)}, st...), at(mid, 1))
		}
		res = st
	}
	return res, nil
}

// colorAt interpolates the color of a gradient at offset t.
func colorAt(stops []Stop, t float64) Stop {
	if t <= stops[0].Offset {
		return stops[0]
	}
	for i := 1; i < len(stops); i++ {
		a, b := stops[i-1], stops[i]
		if t <= b.Offset {
			k := 0.0
			if b.Offset > a.Offset {
				k = (t - a.Offset) / (b.Offset - a.Offset)
			}
			mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*k)) }
			return Stop{Offset: t, Color: color.Color{R: mix(a.Color.R, b.Color.R), G: mix(a.Color.G, b.Color.G),
				B: mix(a.Color.B, b.Color.B), A: a.Color.A + (b.Color.A-a.Color.A)*k}, Opacity: a.Opacity + (b.Opacity-a.Opacity)*k}
		}
	}
	return stops[len(stops)-1]
}

// conic creates a conic gradient as pattern of wedges around the center.
// box is the painted box in user space (nil: the bounding box of the
// element, the angles are relative to it).
func (r *renderer) conic(g *spec.Gradient, stops []Stop, box *geom.Rect) string {
	var b strings.Builder
	unit := box == nil
	bb := geom.Rect{Min: geom.Vec{}, Max: geom.Vec{X: 1, Y: 1}, Valid: true}
	if unit {
		b.WriteString(`<pattern id="@ID@" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width="1" height="1">`)
	} else {
		bb = *box
		fmt.Fprintf(&b, `<pattern id="@ID@" patternUnits="userSpaceOnUse" x="%s" y="%s" width="%s" height="%s">`,
			n(bb.Min.X), n(bb.Min.Y), n(bb.Width()), n(bb.Height()))
	}
	cx, cy := 0.5, 0.5
	if g.Center != nil {
		cx, cy = g.Center.X, 1-g.Center.Y
	}
	// the content of the pattern is relative to the tile
	c := geom.Vec{X: cx * bb.Width(), Y: cy * bb.Height()}
	rad := 2 * math.Hypot(bb.Width(), bb.Height())
	// the intervals: between the stops, smooth parts divided into 2°
	var ts []float64
	for i, s := range stops {
		ts = append(ts, s.Offset)
		if i+1 < len(stops) && !sameColor(s, stops[i+1]) {
			for t := s.Offset + 1.0/180; t < stops[i+1].Offset; t += 1.0 / 180 {
				ts = append(ts, t)
			}
		}
	}
	ts = append([]float64{0}, append(ts, 1)...)
	for i := 0; i+1 < len(ts); i++ {
		t0, t1 := ts[i], ts[i+1]
		if t1-t0 < 1e-9 {
			continue
		}
		s := colorAt(stops, (t0+t1)/2)
		// wedges of smooth parts are drawn without antialiasing: their
		// borders would be visible as seams
		crisp := ""
		if !sameColor(colorAt(stops, t0), colorAt(stops, t1)) {
			crisp = ` shape-rendering="crispEdges"`
		}
		// slightly overlapping wedges: no gaps by antialiasing
		a0, a1 := g.Angle.Degrees()+t0*360, g.Angle.Degrees()+t1*360+0.3
		p0, p1 := c.Add(geom.Dir(a0).Mul(rad)), c.Add(geom.Dir(a1).Mul(rad))
		large := 0
		if a1-a0 > 180 {
			large = 1
		}
		fmt.Fprintf(&b, `<path d="M %s %s L %s %s A %s %s 0 %d 0 %s %s Z" fill="%s"%s%s/>`,
			n(c.X), n(c.Y), n(p0.X), n(p0.Y), n(rad), n(rad), large, n(p1.X), n(p1.Y), s.Color.Hex(), opacityAttr("fill-opacity", s.Opacity), crisp)
	}
	b.WriteString("</pattern>\n")
	return r.def("grad", b.String())
}

func sameColor(a, b Stop) bool {
	return a.Color.R == b.Color.R && a.Color.G == b.Color.G && a.Color.B == b.Color.B && a.Opacity == b.Opacity
}
