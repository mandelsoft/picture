package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/color"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// tile creates the pattern of a tile fill: the element is laid out and
// drawn on its own (with the styles, types and components of the
// document) and repeated in tiles.
func (r *renderer) tile(fl *spec.Fill) (string, error) {
	t := fl.Tile
	if t.Element == nil {
		return "", fmt.Errorf("fill: pattern: element required")
	}
	doc := *r.l.doc
	doc.Elements = []*spec.Element{t.Element}
	doc.Background = ""
	zero := spec.Absolute(0)
	doc.Margin = &zero
	doc.Restyle = nil
	l, err := newLayout(&doc, r.l.opts)
	if err != nil {
		return "", fmt.Errorf("fill: pattern: %w", err)
	}
	sub := &renderer{l: l, ids: r.ids, count: r.count}
	if sub.canvas, err = l.canvasRect(); err != nil {
		return "", fmt.Errorf("fill: pattern: %w", err)
	}
	if err := sub.context(l.root); err != nil {
		return "", fmt.Errorf("fill: pattern: %w", err)
	}
	r.count = sub.count
	r.defs.WriteString(sub.defs.String())

	bb := sub.canvas
	gap := spec.LengthOf(t.Gap, 0, math.Max(bb.Width(), bb.Height()))
	w, h := bb.Width()+gap, bb.Height()+gap
	if t.Size != nil {
		w, h = t.Size.X, t.Size.Y
	}
	if w <= 0 || h <= 0 {
		return "", fmt.Errorf("fill: pattern: the tiles must have a size")
	}
	s := f(t.Scale, 1)
	if s <= 0 {
		return "", fmt.Errorf("fill: pattern: scale must be positive")
	}
	off := spec.LengthOf(t.Offset, 0, w)
	content := sub.body.String()
	c := bb.Min.Lerp(bb.Max, 0.5)
	var b strings.Builder
	bgRect := func(h float64) error {
		if fl.Background == "" {
			return nil
		}
		bg, err := color.Parse(fl.Background)
		if err != nil {
			return fmt.Errorf("fill: background: %w", err)
		}
		if !bg.None {
			fmt.Fprintf(&b, `<rect width="%s" height="%s" fill="%s"%s/>`, n(w), n(h), bg.Hex(), opacityAttr("fill-opacity", bg.A))
		}
		return nil
	}
	place := func(x, y float64) {
		fmt.Fprintf(&b, `<g transform="translate(%s %s)">%s</g>`, n(x+w/2-c.X), n(y+h/2-c.Y), content)
	}
	ph := h
	if off != 0 {
		ph = 2 * h
	}
	if err := bgRect(ph); err != nil {
		return "", err
	}
	place(0, 0)
	if off != 0 {
		// every second row shifted
		off = math.Mod(off, w)
		place(off, h)
		place(off-w, h)
		place(off+w, h)
	}
	x := geom.Xform{Rot: spec.AngleOf(t.Rotate, 0), S: s}
	tr := ""
	if x.Rot != 0 || s != 1 {
		tr = attr("patternTransform", x.SVG())
	}
	return r.def("pattern", fmt.Sprintf(`<pattern id="@ID@" patternUnits="userSpaceOnUse" width="%s" height="%s"%s>`, n(w), n(ph), tr)+b.String()+"</pattern>\n"), nil
}
