package formula

import (
	"math"
)

// Font is a math font (OpenType MATH): its glyphs, their metrics and the
// constants and size variants for formulas. Lengths are in em.
type Font interface {
	// Glyph returns the glyph of a rune, 0 if the font lacks it.
	Glyph(r rune) uint16
	Advance(g uint16) float64
	// Bounds returns the height of a glyph above the baseline, its depth
	// below it and its horizontal extent.
	Bounds(g uint16) (asc, desc, xmin, xmax float64)
	Italic(g uint16) float64
	TopAccent(g uint16) (float64, bool)
	// Variants returns the size variants of a glyph and the parts of its
	// assembly (vertical: bottom to top, horizontal: left to right).
	Variants(g uint16, vertical bool) ([]GlyphVariant, []GlyphPart)
	Overlap() float64
	Constants() Constants
}

// GlyphVariant is a size variant of a glyph (size along its direction).
type GlyphVariant struct {
	Glyph uint16
	Size  float64
}

// GlyphPart is a part of a glyph assembly.
type GlyphPart struct {
	Glyph    uint16
	Advance  float64
	Extender bool
}

// Constants are the MATH constants used for formulas (em; scales as
// fractions).
type Constants struct {
	ScriptScale, ScriptScriptScale             float64
	AxisHeight, AccentBaseHeight               float64
	SubscriptShiftDown, SubscriptTopMax        float64
	SuperscriptShiftUp, SuperscriptBottomMin   float64
	SubSuperscriptGapMin                       float64
	UpperLimitGapMin, LowerLimitGapMin         float64
	FractionNumShiftUp, FractionDenomShiftDown float64
	FractionNumGapMin, FractionDenomGapMin     float64
	FractionRuleThickness                      float64
	OverbarGap, OverbarRule                    float64
	UnderbarGap, UnderbarRule                  float64
	RadicalGap, RadicalRule, RadicalAscender   float64
	RadicalKernBefore, RadicalKernAfter        float64
	RadicalDegreeRaise                         float64
}

// mathChar returns the character of a letter in a variant: the letters of
// the Unicode block of mathematical alphanumeric symbols.
func mathChar(r rune, v Variant) rune {
	switch v {
	case Italic:
		switch {
		case r == 'h':
			return 0x210E
		case r >= 'a' && r <= 'z':
			return 0x1D44E + r - 'a'
		case r >= 'A' && r <= 'Z':
			return 0x1D434 + r - 'A'
		case r >= 'α' && r <= 'ω':
			return 0x1D6FC + r - 'α'
		case r == 'ϵ':
			return 0x1D716
		case r == 'ϑ':
			return 0x1D717
		case r == 'ϕ':
			return 0x1D719
		case r == 'ϱ':
			return 0x1D71A
		case r == 'ϖ':
			return 0x1D71B
		}
	case Bold:
		switch {
		case r >= 'a' && r <= 'z':
			return 0x1D41A + r - 'a'
		case r >= 'A' && r <= 'Z':
			return 0x1D400 + r - 'A'
		case r >= '0' && r <= '9':
			return 0x1D7CE + r - '0'
		}
	case BoldItalic:
		switch {
		case r >= 'a' && r <= 'z':
			return 0x1D482 + r - 'a'
		case r >= 'A' && r <= 'Z':
			return 0x1D468 + r - 'A'
		}
	}
	return r
}

// fglyphs typesets a text with the glyphs of the math font (texts of
// characters the font lacks with the metrics of the text font).
func (t *typesetter) fglyphs(text string, v Variant, size float64, class Class) *Box {
	b := &Box{class: class}
	n := 0
	for _, r := range text {
		g := t.f.Glyph(mathChar(r, v))
		if g == 0 {
			g = t.f.Glyph(r)
		}
		if g == 0 {
			s := string(r)
			w := t.m.Width(s, v, size)
			b.Items = append(b.Items, Item{Kind: Glyphs, Text: s, Variant: v, Size: size, X: b.W})
			b.W += w
			b.Asc, b.Desc = math.Max(b.Asc, ascent*size), math.Max(b.Desc, descent*size)
			b.italic = 0
			continue
		}
		asc, desc, _, _ := t.f.Bounds(g)
		b.Items = append(b.Items, Item{Kind: Glyph, Glyph: g, Size: size, X: b.W})
		b.W += t.f.Advance(g) * size
		b.Asc, b.Desc = math.Max(b.Asc, asc*size), math.Max(b.Desc, desc*size)
		b.italic = t.f.Italic(g) * size
		b.glyph = g
		n++
	}
	if n != 1 || len(b.Items) != 1 {
		b.glyph = 0
	}
	return b
}

// variant returns the smallest size variant of a glyph at least of a size
// (em), or an assembly of its parts: the items (at the origin, the
// direction up or right) and their extent.
func (t *typesetter) variant(g uint16, target, size float64, vertical bool) []Item {
	vs, parts := t.f.Variants(g, vertical)
	for _, v := range vs {
		if v.Size >= target {
			return []Item{{Kind: Glyph, Glyph: v.Glyph, Size: size}}
		}
	}
	if len(parts) == 0 {
		if len(vs) > 0 {
			return []Item{{Kind: Glyph, Glyph: vs[len(vs)-1].Glyph, Size: size}}
		}
		return []Item{{Kind: Glyph, Glyph: g, Size: size}}
	}
	// an assembly: the extenders repeated until it is large enough
	ov := t.f.Overlap()
	var res []Item
	for n := 0; n < 100; n++ {
		total, count := 0.0, 0
		for _, p := range parts {
			k := 1
			if p.Extender {
				k = n
			}
			total += float64(k) * p.Advance
			count += k
		}
		total -= float64(max(count-1, 0)) * ov
		if total < target && n < 99 {
			continue
		}
		pos := 0.0
		for _, p := range parts {
			k := 1
			if p.Extender {
				k = n
			}
			for i := 0; i < k; i++ {
				it := Item{Kind: Glyph, Glyph: p.Glyph, Size: size}
				if vertical {
					it.Y = -pos * size
				} else {
					it.X = pos * size
				}
				res = append(res, it)
				pos += p.Advance - ov
			}
		}
		break
	}
	return res
}

// extent returns the vertical extent and width of items of glyphs.
func (t *typesetter) extent(items []Item) (asc, desc, w float64) {
	asc, desc = math.Inf(-1), math.Inf(-1)
	for _, it := range items {
		a, d, _, _ := t.f.Bounds(it.Glyph)
		asc = math.Max(asc, a*it.Size-it.Y)
		desc = math.Max(desc, d*it.Size+it.Y)
		w = math.Max(w, it.X+t.f.Advance(it.Glyph)*it.Size)
	}
	return asc, desc, w
}

// centered moves items of glyphs vertically onto the axis.
func (t *typesetter) centered(items []Item, size float64) *Box {
	asc, desc, w := t.extent(items)
	ax := t.f.Constants().AxisHeight * size
	dy := (asc-desc)/2 - ax
	for i := range items {
		items[i].Y += dy
	}
	return &Box{W: w, Asc: asc - dy, Desc: desc + dy, Items: items}
}

func (t *typesetter) fbig(a *Atom, size float64) *Box {
	g := t.f.Glyph([]rune(a.Text)[0])
	if g == 0 {
		return nil
	}
	// the largest variant not larger than 1.5 em (texts are not set in
	// display style)
	chosen, h := g, 0.0
	vs, _ := t.f.Variants(g, true)
	for _, v := range vs {
		if v.Size <= 1.5 {
			chosen, h = v.Glyph, v.Size
		}
	}
	// small operators (integrals) enlarged
	gs := size
	if h > 0 && h < 1.3 {
		gs = size * 1.3 / h
	}
	b := t.centered([]Item{{Kind: Glyph, Glyph: chosen, Size: gs}}, size)
	b.class, b.limits, b.glyph = Op, a.Limits, chosen
	b.italic = t.f.Italic(chosen) * gs
	b.integral = !a.Limits
	return b
}

func (t *typesetter) fscripts(s *Scripts, base *Box, size float64, depth int) *Box {
	c := t.f.Constants()
	ss := size * c.ScriptScale
	if depth > 0 {
		ss = size * c.ScriptScriptScale / c.ScriptScale
	}
	var sup, sub *Box
	t.script++
	if s.Sup != nil {
		sup = t.box(s.Sup, ss, depth+1)
	}
	if s.Sub != nil {
		sub = t.box(s.Sub, ss, depth+1)
	}
	t.script--
	b := &Box{class: base.class, Asc: base.Asc, Desc: base.Desc}
	if base.limits {
		w := base.W
		for _, x := range []*Box{sup, sub} {
			if x != nil {
				w = math.Max(w, x.W)
			}
		}
		b.W = w
		b.Items = append(b.Items, base.shift((w-base.W)/2, 0)...)
		if sup != nil {
			y := -(base.Asc + c.UpperLimitGapMin*size + sup.Desc)
			b.Items = append(b.Items, sup.shift((w-sup.W)/2+base.italic/2, y)...)
			b.Asc = -y + sup.Asc
		}
		if sub != nil {
			y := base.Desc + c.LowerLimitGapMin*size + sub.Asc
			b.Items = append(b.Items, sub.shift((w-sub.W)/2-base.italic/2, y)...)
			b.Desc = y + sub.Desc
		}
		return b
	}
	b.Items = append(b.Items, base.Items...)
	up := math.Max(c.SuperscriptShiftUp*size, base.Asc-0.25*size)
	down := math.Max(c.SubscriptShiftDown*size, base.Desc-0.1*size)
	if sup != nil {
		up = math.Max(up, sup.Desc+c.SuperscriptBottomMin*size)
	}
	if sub != nil {
		down = math.Max(down, sub.Asc-c.SubscriptTopMax*size)
	}
	if sup != nil && sub != nil {
		if gap := (up - sup.Desc) - (sub.Asc - down); gap < c.SubSuperscriptGapMin*size {
			down += c.SubSuperscriptGapMin*size - gap
		}
	}
	w := base.W
	if sup != nil {
		x := base.W + base.italic
		if base.integral {
			x = base.W
		}
		b.Items = append(b.Items, sup.shift(x, -up)...)
		w = math.Max(w, x+sup.W)
		b.Asc = math.Max(b.Asc, up+sup.Asc)
	}
	if sub != nil {
		x := base.W
		if base.integral {
			x -= base.italic
		}
		b.Items = append(b.Items, sub.shift(x, down)...)
		w = math.Max(w, x+sub.W)
		b.Desc = math.Max(b.Desc, down+sub.Desc)
	}
	b.W = w + 0.05*size
	return b
}

func (t *typesetter) ffrac(f *Frac, size float64, depth int) *Box {
	c := t.f.Constants()
	s := size * 0.85
	if depth > 0 {
		s = size * c.ScriptScale
	}
	num := t.box(f.Num, s, depth+1)
	den := t.box(f.Den, s, depth+1)
	pad := 0.1 * size
	w := math.Max(num.W, den.W) + 2*pad
	th := c.FractionRuleThickness * size
	if f.NoBar {
		th = 0
	}
	ax := c.AxisHeight * size
	up := math.Max(c.FractionNumShiftUp*s, ax+th/2+c.FractionNumGapMin*size+num.Desc)
	down := math.Max(c.FractionDenomShiftDown*s, -ax+th/2+c.FractionDenomGapMin*size+den.Asc)
	b := &Box{W: w, class: Inner}
	b.Items = append(b.Items, num.shift((w-num.W)/2, -up)...)
	b.Items = append(b.Items, den.shift((w-den.W)/2, down)...)
	if !f.NoBar {
		b.Items = append(b.Items, Item{Kind: Rule, X: pad / 2, Y: -ax - th/2, W: w - pad, H: th})
	}
	b.Asc, b.Desc = up+num.Asc, down+den.Desc
	return b
}

func (t *typesetter) fsqrt(s *Sqrt, size float64, depth int) *Box {
	c := t.f.Constants()
	g := t.f.Glyph('√')
	if g == 0 {
		return nil
	}
	body := t.box(s.Body, size, depth)
	gap, rule := c.RadicalGap*size, c.RadicalRule*size
	need := body.Asc + body.Desc + gap + rule
	items := t.variant(g, need/size, size, true)
	asc, desc, gw := t.extent(items)
	// the top of the sign at the top of the rule, extra height as gap
	if extra := asc + desc - need; extra > 0 {
		gap += extra / 2
	}
	dy := asc - (body.Asc + gap + rule)
	for i := range items {
		items[i].Y += dy
	}
	b := &Box{class: Ord}
	x0 := 0.0
	if s.Index != nil {
		deg := t.box(s.Index, size*c.ScriptScriptScale, depth+2)
		bottom := dy + desc
		y := bottom - c.RadicalDegreeRaise*(asc+desc)
		x := c.RadicalKernBefore * size
		b.Items = append(b.Items, deg.shift(x, y)...)
		b.Asc = math.Max(b.Asc, -y+deg.Asc)
		x0 = math.Max(0, x+deg.W+c.RadicalKernAfter*size)
	}
	for i := range items {
		items[i].X += x0
	}
	b.Items = append(b.Items, items...)
	top := body.Asc + gap + rule
	b.Items = append(b.Items, Item{Kind: Rule, X: x0 + gw - 0.01*size, Y: -top, W: body.W + 0.03*size, H: rule})
	b.Items = append(b.Items, body.shift(x0+gw, 0)...)
	b.W = x0 + gw + body.W + 0.05*size
	b.Asc = math.Max(b.Asc, top+c.RadicalAscender*size)
	b.Desc = math.Max(body.Desc, dy+desc)
	return b
}

func (t *typesetter) fdelimiter(d string, asc, desc, size float64) *Box {
	if d == "" {
		return &Box{W: 0.12 * size}
	}
	g := t.f.Glyph([]rune(d)[0])
	if g == 0 {
		return nil
	}
	ax := t.f.Constants().AxisHeight * size
	half := math.Max(asc-ax, desc+ax)
	target := math.Max(2*half*0.901, 2*half-0.1*size)
	return t.centered(t.variant(g, target/size, size, true), size)
}

func (t *typesetter) faccent(a *Accent, body *Box, size float64) *Box {
	c := t.f.Constants()
	b := &Box{class: body.class, W: body.W, Asc: body.Asc, Desc: body.Desc, glyph: body.glyph, italic: body.italic}
	b.Items = append(b.Items, body.Items...)
	switch a.Kind {
	case "overline":
		y := -(body.Asc + c.OverbarGap*size + c.OverbarRule*size)
		b.Items = append(b.Items, Item{Kind: Rule, X: 0, Y: y, W: body.W, H: c.OverbarRule * size})
		b.Asc = -y + c.OverbarRule*size
		return b
	case "underline":
		y := body.Desc + c.UnderbarGap*size
		b.Items = append(b.Items, Item{Kind: Rule, X: 0, Y: y, W: body.W, H: c.UnderbarRule * size})
		b.Desc = y + c.UnderbarRule*size
		return b
	}
	r := map[string]rune{"hat": 0x0302, "widehat": 0x0302, "bar": 0x0305, "vec": 0x20D7, "dot": 0x0307,
		"ddot": 0x0308, "tilde": 0x0303, "widetilde": 0x0303}[a.Kind]
	g := t.f.Glyph(r)
	if g == 0 && a.Kind == "bar" {
		g = t.f.Glyph(0x0304)
	}
	if g == 0 {
		return nil
	}
	items := []Item{{Kind: Glyph, Glyph: g, Size: size}}
	if a.Kind == "widehat" || a.Kind == "widetilde" || body.W > 0.8*size && (a.Kind == "hat" || a.Kind == "tilde") {
		items = t.variant(g, body.W/size, size, false)
	}
	// the attachment points of the accent and of the base
	_, _, xmin, xmax := t.f.Bounds(items[0].Glyph)
	ax := (xmin + xmax) / 2 * size
	if len(items) == 1 {
		if v, ok := t.f.TopAccent(items[0].Glyph); ok {
			ax = v * size
		}
	} else {
		_, _, w := t.extent(items)
		ax = w / 2
	}
	bx := body.W / 2
	if body.glyph != 0 {
		if v, ok := t.f.TopAccent(body.glyph); ok {
			bx = v * size
		}
	}
	dy := 0.0
	if body.Asc > c.AccentBaseHeight*size {
		dy = body.Asc - c.AccentBaseHeight*size
	}
	for i := range items {
		items[i].X += bx - ax
		items[i].Y -= dy
	}
	asc, _, _ := t.extent(items)
	b.Items = append(b.Items, items...)
	b.Asc = math.Max(b.Asc, asc)
	return b
}
