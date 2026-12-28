package renderer

import (
	"math"

	"github.com/mandelsoft/picture/pkg/font"
	"github.com/mandelsoft/picture/pkg/formula"
	"github.com/mandelsoft/picture/pkg/geom"
	"golang.org/x/image/font/sfnt"
)

// hasMath reports whether a text with markup contains formulas.
func (b *textBlock) hasMath() bool {
	for _, l := range b.rich {
		for _, r := range l {
			if r.math != nil {
				return true
			}
		}
	}
	return false
}

// OutlineStroke is a stroked part of a text drawn as outlines (the lines
// of radical signs, delimiters and accents of formulas).
type OutlineStroke struct {
	Path  Path
	Width float64
}

// glyphPolys returns the outlines of a text (y down, the start of its
// baseline at x, base). Texts of fonts without outlines (the built-in
// metrics) use a Go font.
func glyphPolys(fs fontStyle, text string, x, base float64) ([][]geom.Vec, error) {
	file, italic := fs.font.File, fs.font.SyntheticItalic
	sx := 1.0
	if file == nil {
		file, italic = font.Fallback(fs.bold), fs.italic
		// the width of the metrics the text was laid out with
		if w := file.Width(text); w > 0 {
			sx = fs.width(text) / (w * fs.size)
		}
	}
	cs, err := file.Contours(text, fs.size, x, base, fs.size/8)
	if err != nil {
		return nil, err
	}
	res := make([][]geom.Vec, len(cs))
	for i, c := range cs {
		poly := make([]geom.Vec, len(c))
		for k, p := range c {
			px := x + (p[0]-x)*sx
			if italic {
				px -= 0.2 * (p[1] - base)
			}
			poly[k] = geom.Vec{X: px, Y: p[1]}
		}
		res[i] = poly
	}
	return res, nil
}

// outlines returns a text with markup as outlines (text coordinates):
// the filled polygons of its glyphs and rules, and the stroked lines of
// its formulas.
func (b *textBlock) outlines(tl geom.Vec) ([][]geom.Vec, []OutlineStroke, error) {
	var polys [][]geom.Vec
	var strokes []OutlineStroke
	rect := func(x, y, w, h float64) {
		polys = append(polys, []geom.Vec{{X: x, Y: y}, {X: x + w, Y: y}, {X: x + w, Y: y + h}, {X: x, Y: y + h}})
	}
	err := b.richLines(tl, func(rn run, x, base float64) error {
		if rn.math == nil {
			ps, err := glyphPolys(rn.fs, rn.text, x, base)
			if err != nil {
				return err
			}
			polys = append(polys, ps...)
			if rn.fs.underline {
				rect(x, base+0.1*rn.fs.size, rn.w, 0.06*rn.fs.size)
			}
			return nil
		}
		for _, it := range rn.math.Items {
			switch it.Kind {
			case formula.Glyphs:
				fs := rn.mfs[it.Variant]
				fs.size = it.Size
				ps, err := glyphPolys(fs, it.Text, x+it.X, base+it.Y)
				if err != nil {
					return err
				}
				polys = append(polys, ps...)
			case formula.Glyph:
				for _, c := range font.Math().GlyphContours(sfnt.GlyphIndex(it.Glyph), it.Size, x+it.X, base+it.Y, it.Size/8) {
					poly := make([]geom.Vec, len(c))
					for k, p := range c {
						poly[k] = geom.Vec{X: p[0], Y: p[1]}
					}
					polys = append(polys, poly)
				}
			case formula.Rule:
				rect(x+it.X, base+it.Y, it.W, it.H)
			case formula.Stroke:
				strokes = append(strokes, OutlineStroke{Path: parsePath(formula.MovePath(it.Path, x, base), geom.Identity()), Width: it.Width})
			}
		}
		return nil
	})
	return polys, strokes, err
}

// mathFont adapts the math font to the typesetting of formulas.
type mathFont struct{ m *font.MathFont }

func (f mathFont) Glyph(r rune) uint16 { return uint16(f.m.Glyph(r)) }
func (f mathFont) Advance(g uint16) float64 {
	return f.m.Advance(sfnt.GlyphIndex(g))
}
func (f mathFont) Bounds(g uint16) (float64, float64, float64, float64) {
	return f.m.Bounds(sfnt.GlyphIndex(g))
}
func (f mathFont) Italic(g uint16) float64 { return f.m.Italic(sfnt.GlyphIndex(g)) }
func (f mathFont) TopAccent(g uint16) (float64, bool) {
	return f.m.TopAccent(sfnt.GlyphIndex(g))
}
func (f mathFont) Overlap() float64 { return f.m.Overlap() }
func (f mathFont) Variants(g uint16, vertical bool) ([]formula.GlyphVariant, []formula.GlyphPart) {
	vs, ps := f.m.Variants(sfnt.GlyphIndex(g), vertical)
	rv := make([]formula.GlyphVariant, len(vs))
	for i, v := range vs {
		rv[i] = formula.GlyphVariant{Glyph: uint16(v.Glyph), Size: v.Size}
	}
	rp := make([]formula.GlyphPart, len(ps))
	for i, p := range ps {
		rp[i] = formula.GlyphPart{Glyph: uint16(p.Glyph), Advance: p.Advance, Extender: p.Extender}
	}
	return rv, rp
}
func (f mathFont) Constants() formula.Constants {
	c := f.m.Constants
	return formula.Constants{
		ScriptScale: c.ScriptScale, ScriptScriptScale: c.ScriptScriptScale,
		AxisHeight: c.AxisHeight, AccentBaseHeight: c.AccentBaseHeight,
		SubscriptShiftDown: c.SubscriptShiftDown, SubscriptTopMax: c.SubscriptTopMax,
		SuperscriptShiftUp: c.SuperscriptShiftUp, SuperscriptBottomMin: c.SuperscriptBottomMin,
		SubSuperscriptGapMin: c.SubSuperscriptGapMin,
		UpperLimitGapMin:     c.UpperLimitGapMin, LowerLimitGapMin: c.LowerLimitGapMin,
		FractionNumShiftUp: c.FractionNumShiftUp, FractionDenomShiftDown: c.FractionDenomShiftDown,
		FractionNumGapMin: c.FractionNumGapMin, FractionDenomGapMin: c.FractionDenomGapMin,
		FractionRuleThickness: c.FractionRuleThickness,
		OverbarGap:            c.OverbarGap, OverbarRule: c.OverbarRule,
		UnderbarGap: c.UnderbarGap, UnderbarRule: c.UnderbarRule,
		RadicalGap: c.RadicalGap, RadicalRule: c.RadicalRule, RadicalAscender: c.RadicalAscender,
		RadicalKernBefore: c.RadicalKernBefore, RadicalKernAfter: c.RadicalKernAfter,
		RadicalDegreeRaise: c.RadicalDegreeRaise,
	}
}

// formulaFont returns the math font for formulas (nil if it cannot be
// loaded).
func formulaFont() formula.Font {
	m := font.Math()
	if m.Load() != nil {
		return nil
	}
	return mathFont{m}
}

// strokePolys returns the stroked lines of a path as filled polygons: a
// quadrilateral around each piece of the flattened path (edges at most
// maxSeg long).
func strokePolys(s OutlineStroke, maxSeg float64) [][]geom.Vec {
	var res [][]geom.Vec
	var cur geom.Vec
	hw := s.Width / 2
	piece := func(a, b geom.Vec) {
		d := b.Sub(a)
		l := d.Len()
		if l < 1e-9 {
			return
		}
		// extended by half the width: round joins are approximated
		u := d.Mul(1 / l)
		a, b = a.Sub(u.Mul(hw*0.5)), b.Add(u.Mul(hw*0.5))
		nv := geom.Vec{X: -u.Y * hw, Y: u.X * hw}
		n := int(math.Max(1, math.Ceil(l/maxSeg)))
		var left, right []geom.Vec
		for k := 0; k <= n; k++ {
			p := a.Add(b.Sub(a).Mul(float64(k) / float64(n)))
			left = append(left, p.Add(nv))
			right = append(right, p.Sub(nv))
		}
		for i := len(right) - 1; i >= 0; i-- {
			left = append(left, right[i])
		}
		res = append(res, left)
	}
	for _, sg := range s.Path {
		switch sg.Op {
		case 'M':
			cur = sg.Points[0]
		case 'L':
			piece(cur, sg.Points[0])
			cur = sg.Points[0]
		case 'C':
			p0, c1, c2, p3 := cur, sg.Points[0], sg.Points[1], sg.Points[2]
			const n = 12
			prev := p0
			for k := 1; k <= n; k++ {
				t := float64(k) / n
				u := 1 - t
				p := p0.Mul(u * u * u).Add(c1.Mul(3 * u * u * t)).Add(c2.Mul(3 * u * t * t)).Add(p3.Mul(t * t * t))
				piece(prev, p)
				prev = p
			}
			cur = p3
		}
	}
	return res
}
