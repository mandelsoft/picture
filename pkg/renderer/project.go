package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// projectMap returns the map of a projection onto a surface for the box
// of the element (local coordinates, y down): the middle of the box stays,
// its width (horizontal axes: its height) covers the wrap angle.
func projectMap(p *spec.Project, box geom.Rect) (func(geom.Vec) geom.Vec, error) {
	shape := strings.ToLower(p.Shape)
	switch shape {
	case "sphere", "cylinder", "cone":
	case "":
		return nil, fmt.Errorf("the shape is missing (sphere, cylinder or cone)")
	default:
		return nil, fmt.Errorf("invalid shape %q (use sphere, cylinder or cone)", p.Shape)
	}
	horizontal := false
	switch strings.ToLower(p.Axis) {
	case "", "vertical":
	case "horizontal":
		horizontal = true
	default:
		return nil, fmt.Errorf("invalid axis %q (use vertical or horizontal)", p.Axis)
	}
	wrap := 120.0
	if p.Wrap != nil {
		wrap = p.Wrap.Degrees()
	}
	if wrap <= 0 || wrap > 360 {
		return nil, fmt.Errorf("wrap must be more than 0 and at most 360 degrees")
	}
	tilt := 0.0
	if p.Tilt != nil {
		tilt = p.Tilt.Degrees()
	}
	if math.Abs(tilt) >= 80 {
		return nil, fmt.Errorf("tilt must be less than 80 degrees")
	}
	top := 1.0
	if shape == "cone" {
		top = 0.4
		if p.Top != nil {
			top = *p.Top
		}
		if top < 0 || top > 1 {
			return nil, fmt.Errorf("top must be between 0 and 1")
		}
	}
	a := wrap * math.Pi / 180
	ct, st := math.Cos(tilt*math.Pi/180), math.Sin(tilt*math.Pi/180)
	c := box.Min.Lerp(box.Max, 0.5)
	w, h := math.Max(box.Width(), 1e-6), math.Max(box.Height(), 1e-6)
	if shape == "sphere" {
		r := math.Max(w, h) / a
		return func(q geom.Vec) geom.Vec {
			d := q.Sub(c)
			lon, lat := d.X/r, d.Y/r
			return c.Add(geom.Vec{X: r * math.Cos(lat) * math.Sin(lon), Y: r * math.Sin(lat)})
		}, nil
	}
	// cylinders and cones: u around the axis, v along it
	ext, along := w, h
	if horizontal {
		ext, along = h, w
	}
	r := ext / a
	return func(q geom.Vec) geom.Vec {
		d := q.Sub(c)
		u, v := d.X, d.Y
		if horizontal {
			u, v = d.Y, d.X
		}
		// the radius at v: narrow at the top (vertical) or left
		k := top + (1-top)*(v+along/2)/along
		t := u / r
		pu := k * r * math.Sin(t)
		// seen from above, the back of the surface rises
		pv := v*ct - k*r*(1-math.Cos(t))*st
		if horizontal {
			return c.Add(geom.Vec{X: pv, Y: pu})
		}
		return c.Add(geom.Vec{X: pu, Y: pv})
	}, nil
}
