package renderer

import (
	"fmt"
	"strings"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

type strokeStyle struct {
	none    bool
	color   color.Color
	opacity float64
	width   float64
	dash    []float64
	cap     string
	join    string
	align   string     // center, inner or outer
	paint   *spec.Fill // pattern or gradient
	url     string     // paint server of the pattern or gradient
}

// strokeOf evaluates a stroke specification. def selects whether a
// missing specification means a default stroke (black, 1) or none.
func strokeOf(s *spec.Stroke, def bool) (strokeStyle, error) {
	st := strokeStyle{color: color.Black, opacity: 1, width: 1, align: "center"}
	if s == nil {
		st.none = !def
		return st, nil
	}
	if s.Color != "" {
		c, err := color.Parse(s.Color)
		if err != nil {
			return st, fmt.Errorf("stroke: %w", err)
		}
		st.color = c
	}
	st.width = spec.LengthOf(s.Width, 1, 1)
	st.opacity = st.color.A * f(s.Opacity, 1)
	st.paint = s.Paint()
	if st.paint != nil {
		st.opacity = f(s.Opacity, 1)
	}
	if (st.color.None && st.paint == nil) || st.width <= 0 {
		st.none = true
		return st, nil
	}
	switch strings.ToLower(s.Cap) {
	case "", "butt", "round", "square":
		st.cap = strings.ToLower(s.Cap)
	default:
		return st, fmt.Errorf("stroke: invalid cap %q (use butt, round or square)", s.Cap)
	}
	switch a := strings.ToLower(s.Align); a {
	case "", "center", "middle":
		st.align = "center"
	case "inner", "outer":
		st.align = a
	default:
		return st, fmt.Errorf("stroke: invalid align %q (use center, inner or outer)", s.Align)
	}
	switch strings.ToLower(s.Join) {
	case "", "miter", "round", "bevel":
		st.join = strings.ToLower(s.Join)
	default:
		return st, fmt.Errorf("stroke: invalid join %q (use miter, round or bevel)", s.Join)
	}
	if s.Dash != nil {
		if s.Dash.Name == "" {
			st.dash = s.Dash.Pattern
		} else {
			name := spec.NormalizeName(s.Dash.Name)
			d, ok := spec.Dashes[name]
			if !ok {
				return st, fmt.Errorf("stroke: unknown dash style %q", s.Dash.Name)
			}
			for _, v := range d {
				st.dash = append(st.dash, v*st.width)
			}
			if name == "rounddot" && st.cap == "" {
				st.cap = "round"
			}
		}
	}
	return st, nil
}

func strokeWidth(s *spec.Stroke, def bool) float64 {
	st, err := strokeOf(s, def)
	if err != nil || st.none {
		return 0
	}
	return st.width
}

func (st strokeStyle) attrs() string {
	if st.none {
		return ` stroke="none"`
	}
	var b strings.Builder
	paint := st.color.Hex()
	if st.url != "" {
		paint = "url(#" + st.url + ")"
	}
	fmt.Fprintf(&b, ` stroke="%s" stroke-width="%s"`, paint, geom.Num(st.width))
	b.WriteString(opacityAttr("stroke-opacity", st.opacity))
	if len(st.dash) > 0 {
		var l []string
		for _, d := range st.dash {
			l = append(l, geom.Num(d))
		}
		fmt.Fprintf(&b, ` stroke-dasharray="%s"`, strings.Join(l, " "))
	}
	if st.cap != "" {
		fmt.Fprintf(&b, ` stroke-linecap="%s"`, st.cap)
	}
	if st.join != "" {
		fmt.Fprintf(&b, ` stroke-linejoin="%s"`, st.join)
	}
	return b.String()
}

func opacityAttr(name string, v float64) string {
	if v >= 1 {
		return ""
	}
	if v < 0 {
		v = 0
	}
	return fmt.Sprintf(` %s="%s"`, name, geom.Num(v))
}

type shadowStyle struct {
	dx, dy, blur float64
	color        color.Color
	opacity      float64
}

func shadowOf(s *spec.Shadow) (shadowStyle, error) {
	sh := shadowStyle{dx: spec.LengthOf(s.DX, 3, 3), dy: -spec.LengthOf(s.DY, -3, -3), blur: spec.LengthOf(s.Blur, 2, 2), color: color.Black}
	if s.Color != "" {
		c, err := color.Parse(s.Color)
		if err != nil {
			return sh, fmt.Errorf("shadow: %w", err)
		}
		sh.color = c
	}
	sh.opacity = sh.color.A * f(s.Opacity, 0.5)
	return sh, nil
}

type glowStyle struct {
	radius  float64
	color   color.Color
	opacity float64
}

func glowOf(g *spec.Glow) (glowStyle, error) {
	gl := glowStyle{radius: spec.LengthOf(g.Radius, 8, 8), color: color.Color{R: 255, G: 215, B: 0, A: 1}}
	if g.Color != "" {
		c, err := color.Parse(g.Color)
		if err != nil {
			return gl, fmt.Errorf("glow: %w", err)
		}
		gl.color = c
	}
	gl.opacity = gl.color.A * f(g.Opacity, 0.8)
	return gl, nil
}

// extent returns how far the stroke reaches beyond the outline of a closed
// shape.
func (st strokeStyle) extent() float64 {
	if st.none {
		return 0
	}
	switch st.align {
	case "inner":
		return 0
	case "outer":
		return 0 // part of the outline, see alignStroke
	}
	return st.width / 2
}

// doubled returns the stroke with doubled width, used to draw inner and
// outer strokes as the clipped or masked half of a centered stroke.
func (st strokeStyle) doubled() strokeStyle {
	st.width *= 2
	return st
}
