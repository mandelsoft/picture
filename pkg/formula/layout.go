package formula

import (
	"fmt"
	"math"
	"strings"
)

// Metrics measures texts: the advance width of a text in a variant at a
// size (units of the drawing).
type Metrics interface {
	Width(text string, v Variant, size float64) float64
}

// ItemKind is the kind of a drawn item.
type ItemKind int

const (
	Glyphs ItemKind = iota // a text
	Glyph                  // a glyph of the math font
	Rule                   // a filled rectangle (fraction bars, lines)
	Stroke                 // a stroked path (radical signs, delimiters, accents)
)

// Item is a drawn part of a typeset formula. Coordinates are relative to
// the start of the baseline, y down.
type Item struct {
	Kind    ItemKind
	Text    string
	Variant Variant
	Size    float64
	// X, Y is the start of the baseline of a text, the top left corner of
	// a rule.
	X, Y float64
	// W, H is the size of a rule.
	W, H float64
	// Path is the SVG path of a stroke (absolute coordinates), Width its
	// line width.
	Path string
	// Glyph is the glyph of the math font of a Glyph item.
	Glyph uint16
	Width float64
}

// Box is a typeset formula: its width, its height above the baseline and
// its depth below it, and the items.
type Box struct {
	W, Asc, Desc float64
	Items        []Item
	// class of the box for the spacing of its neighbours
	class  Class
	limits bool
	// glyph: the box is a single glyph of the math font, italic its
	// italic correction
	glyph  uint16
	italic float64
	// text: the box is a quoted text (spaced from its neighbours)
	text bool
	// integral: the box is an integral sign (scripts close to it)
	integral bool
}

// shift moves all items.
func (b *Box) shift(dx, dy float64) []Item {
	res := make([]Item, len(b.Items))
	for i, it := range b.Items {
		it.X += dx
		it.Y += dy
		if it.Kind == Stroke {
			it.Path = MovePath(it.Path, dx, dy)
		}
		res[i] = it
	}
	return res
}

// MovePath moves the absolute coordinates of a path of M, L, C, Q and Z.
func MovePath(d string, dx, dy float64) string {
	f := strings.Fields(d)
	var b strings.Builder
	x := true
	for i, t := range f {
		if i > 0 {
			b.WriteByte(' ')
		}
		if len(t) == 1 && strings.ContainsAny(t, "MLCQZ") {
			b.WriteString(t)
			x = true
			continue
		}
		var v float64
		fmt.Sscan(t, &v)
		if x {
			v += dx
		} else {
			v += dy
		}
		x = !x
		b.WriteString(num(v))
	}
	return b.String()
}

func num(v float64) string {
	s := fmt.Sprintf("%.3f", v)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" {
		return "0"
	}
	return s
}

// typesetter lays out formulas.
type typesetter struct {
	m Metrics
	f Font
	// script > 0: typesetting scripts or limits
	script int
}

// Layout typesets a formula at a size: with the glyphs, metrics and
// constants of a math font, quoted texts and characters the math font
// lacks with the metrics of the text (without math font all texts with
// these metrics).
func Layout(n Node, size float64, m Metrics, f Font) *Box {
	t := &typesetter{m: m, f: f}
	return t.box(n, size, 0)
}

// glyph heights (fractions of the size)
const (
	ascent  = 0.72
	descent = 0.22
	xheight = 0.46
	axis    = 0.25 // the math axis above the baseline
	rule    = 0.05 // thickness of fraction bars
)

// arrow reports whether a text is an arrow (not reliably measured by
// metrics without its glyph).
func arrow(text string) bool {
	for _, r := range text {
		if !(r >= 0x2190 && r <= 0x21FF || r >= 0x27F0 && r <= 0x27FF || r == 0x27F9 || r == 0x27FA) {
			return false
		}
	}
	return text != ""
}

func (t *typesetter) glyphs(text string, v Variant, size float64, class Class) *Box {
	w := t.m.Width(text, v, size)
	if arrow(text) {
		// arrows: a fixed width, the glyph centered
		min := 1.0 * size
		if r := []rune(text); len(r) == 1 && r[0] >= 0x27F0 {
			min = 1.4 * size
		}
		if w < min {
			b := &Box{W: min, Asc: (axis + 0.3) * size, Desc: 0.05 * size, class: class,
				Items: []Item{{Kind: Glyphs, Text: text, Variant: v, Size: size, X: (min - 0.95*min) / 2}}}
			return b
		}
	}
	asc, desc := ascent*size, descent*size
	if class == Bin || class == Rel {
		asc, desc = (axis+0.3)*size, 0.05*size
	}
	return &Box{W: w, Asc: asc, Desc: desc, class: class, Items: []Item{{Kind: Glyphs, Text: text, Variant: v, Size: size}}}
}

// scriptSize returns the size of scripts and fractions at a depth.
func scriptSize(size float64, depth int) float64 {
	s := 0.7
	if depth > 1 {
		s = 0.8
	}
	return size * s
}

func (t *typesetter) box(n Node, size float64, depth int) *Box {
	switch v := n.(type) {
	case *Atom:
		if t.f != nil && !v.IsText {
			if v.Big {
				if b := t.fbig(v, size); b != nil {
					return b
				}
			} else {
				b := t.fglyphs(v.Text, v.Variant, size, v.Class)
				b.limits = v.Limits
				return b
			}
		}
		if v.Big {
			b := t.glyphs(v.Text, v.Variant, size*1.6, Op)
			// a fixed width: the metrics may lack the glyph
			n := float64(len([]rune(v.Text)))
			if strings.ContainsAny(v.Text, "∫∬∭∮") {
				b.integral = true
				b.W = 0.55 * size * n
				if v.Text == "∬" {
					b.W = 0.85 * size
				} else if v.Text == "∭" {
					b.W = 1.1 * size
				}
			} else {
				b.W = 1.15 * size
			}
			b.Items[0].X = math.Max(0, (b.W-t.m.Width(v.Text, v.Variant, size*1.6))/2)
			if b.integral {
				b.Items[0].X = 0.08 * size
			}
			// centered on the axis
			h := 1.35 * size
			b.Asc, b.Desc = axis*size+h/2, h/2-axis*size
			b.Items[0].Y = (0.33*size*1.6 - axis*size) // move the glyph down onto the axis
			b.limits = v.Limits
			return b
		}
		b := t.glyphs(v.Text, v.Variant, size, v.Class)
		b.limits = v.Limits
		b.text = v.IsText
		return b
	case *Row:
		return t.row(v.Items, size, depth)
	case *Space:
		return &Box{W: v.Em * size, class: Ord}
	case *Frac:
		if t.f != nil {
			return t.ffrac(v, size, depth)
		}
		return t.frac(v, size, depth)
	case *Scripts:
		if t.f != nil {
			return t.fscripts(v, t.box(v.Base, size, depth), size, depth)
		}
		return t.scripts(v, size, depth)
	case *Sqrt:
		if t.f != nil {
			if b := t.fsqrt(v, size, depth); b != nil {
				return b
			}
		}
		return t.sqrt(v, size, depth)
	case *Delim:
		return t.delim(v, size, depth)
	case *Matrix:
		return t.matrix(v, size, depth)
	case *Accent:
		if t.f != nil {
			if b := t.faccent(v, t.box(v.Body, size, depth), size); b != nil {
				return b
			}
		}
		return t.accent(v, size, depth)
	}
	return &Box{}
}

// spacing between classes (em), after TeX (simplified)
func spacing(a, b Class) float64 {
	switch {
	case a == Bin || b == Bin:
		return 0.22
	case a == Rel || b == Rel:
		return 0.28
	case a == Punct:
		return 0.17
	case a == Op && (b == Ord || b == Open || b == Inner):
		return 0.17
	case a == Inner || b == Inner:
		return 0.17
	}
	return 0
}

func (t *typesetter) row(items []Node, size float64, depth int) *Box {
	res := &Box{class: Ord}
	prev := Class(-1)
	prevText := false
	for i, n := range items {
		b := t.box(n, size, depth)
		c := b.class
		// binary operators at the start or after operators are unary
		if c == Bin && (i == 0 || prev == Bin || prev == Rel || prev == Open || prev == Punct || prev == Op) {
			c = Ord
		}
		if prev >= 0 {
			pc := prev
			if c == Bin && pc == Bin {
				pc = Ord
			}
			sp := spacing(pc, c)
			if t.script > 0 && (c == Bin || c == Rel || pc == Bin || pc == Rel) {
				// no spaces around operators in scripts
				sp = 0
			}
			if (b.text || prevText) && sp < 0.3 {
				// quoted texts are words of their own
				sp = 0.3
			}
			res.W += sp * size
		}
		res.Items = append(res.Items, b.shift(res.W, 0)...)
		res.W += b.W
		res.Asc = math.Max(res.Asc, b.Asc)
		res.Desc = math.Max(res.Desc, b.Desc)
		prev = c
		prevText = b.text
	}
	if len(items) == 1 {
		res.class = prev
	}
	return res
}

func (t *typesetter) frac(f *Frac, size float64, depth int) *Box {
	s := scriptSize(size, depth+1)
	if depth == 0 {
		s = size * 0.85
	}
	num := t.box(f.Num, s, depth+1)
	den := t.box(f.Den, s, depth+1)
	pad := 0.12 * size
	w := math.Max(num.W, den.W) + 2*pad
	th := rule * size
	gap := 0.12 * size
	ax := axis * size
	// y down: the bar centered on the axis
	numBase := -(ax + th/2 + gap + num.Desc)
	denBase := -ax + th/2 + gap + den.Asc
	b := &Box{W: w, class: Inner}
	b.Items = append(b.Items, num.shift((w-num.W)/2, numBase)...)
	b.Items = append(b.Items, den.shift((w-den.W)/2, denBase)...)
	if !f.NoBar {
		b.Items = append(b.Items, Item{Kind: Rule, X: pad / 2, Y: -ax - th/2, W: w - pad, H: th})
	}
	b.Asc = -numBase + num.Asc
	b.Desc = denBase + den.Desc
	return b
}

func (t *typesetter) scripts(s *Scripts, size float64, depth int) *Box {
	base := t.box(s.Base, size, depth)
	ss := scriptSize(size, depth+1)
	var sup, sub *Box
	if s.Sup != nil {
		sup = t.box(s.Sup, ss, depth+1)
	}
	if s.Sub != nil {
		sub = t.box(s.Sub, ss, depth+1)
	}
	b := &Box{class: base.class, Asc: base.Asc, Desc: base.Desc}
	if base.limits {
		// limits above and below, centered
		w := base.W
		if sup != nil {
			w = math.Max(w, sup.W)
		}
		if sub != nil {
			w = math.Max(w, sub.W)
		}
		b.W = w
		b.Items = append(b.Items, base.shift((w-base.W)/2, 0)...)
		gap := 0.12 * size
		if sup != nil {
			y := -(base.Asc + gap + sup.Desc)
			b.Items = append(b.Items, sup.shift((w-sup.W)/2, y)...)
			b.Asc = -y + sup.Asc
		}
		if sub != nil {
			y := base.Desc + gap + sub.Asc
			b.Items = append(b.Items, sub.shift((w-sub.W)/2, y)...)
			b.Desc = y + sub.Desc
		}
		return b
	}
	b.Items = append(b.Items, base.Items...)
	b.W = base.W
	x := base.W + 0.03*size
	subX := x
	if base.integral {
		// the scripts at the ends of the slanted sign
		x -= 0.05 * size
		subX = x - 0.12*size
	}
	w := 0.0
	up := math.Max(0.38*size, base.Asc-0.3*size)
	down := math.Max(0.18*size, base.Desc-0.1*size)
	if sup != nil && sub != nil {
		down = math.Max(down, 0.25*size)
		// keep the scripts apart
		if gapNeed := 0.15*size - ((up - sup.Desc) - (sub.Asc - down)); gapNeed > 0 {
			up += gapNeed / 2
			down += gapNeed / 2
		}
	}
	if sup != nil {
		b.Items = append(b.Items, sup.shift(x, -up)...)
		w = sup.W
		b.Asc = math.Max(b.Asc, up+sup.Asc)
	}
	if sub != nil {
		b.Items = append(b.Items, sub.shift(subX, down)...)
		w = math.Max(w, sub.W-(x-subX))
		b.Desc = math.Max(b.Desc, down+sub.Desc)
	}
	b.W = x + w + 0.03*size
	return b
}

func (t *typesetter) sqrt(s *Sqrt, size float64, depth int) *Box {
	body := t.box(s.Body, size, depth)
	gap := 0.1 * size
	th := rule * size
	top := body.Asc + gap + th
	bottom := math.Max(body.Desc, 0.05*size)
	sw := 0.55 * size
	h := top + bottom
	lw := 0.07 * size
	b := &Box{class: Ord, Asc: top + th, Desc: bottom}
	ix := 0.0
	if s.Index != nil {
		idx := t.box(s.Index, size*0.55, depth+2)
		ix = math.Max(0, idx.W-0.3*sw)
		b.Items = append(b.Items, idx.shift(0, -(h*0.45-bottom)-idx.Desc)...)
		b.Asc = math.Max(b.Asc, h*0.45-bottom+idx.Desc+idx.Asc)
	}
	// the radical sign: a short tick, down to the bottom, up to the bar
	x0 := ix
	path := fmt.Sprintf("M %s %s L %s %s L %s %s L %s %s L %s %s",
		num(x0), num(-h*0.4+bottom), num(x0+0.15*sw), num(-h*0.47+bottom),
		num(x0+0.45*sw), num(bottom),
		num(x0+sw), num(-top+th/2),
		num(x0+sw+body.W+0.1*size), num(-top+th/2))
	b.Items = append(b.Items, Item{Kind: Stroke, Path: path, Width: lw})
	b.Items = append(b.Items, body.shift(x0+sw+0.05*size, 0)...)
	b.W = x0 + sw + body.W + 0.15*size
	return b
}

// delimiter draws a delimiter of a height centered on the axis: a glyph
// for small heights, a stroked path for larger ones.
func (t *typesetter) delimiter(d string, asc, desc, size float64) *Box {
	if d == "" {
		return &Box{W: 0.05 * size}
	}
	ax := axis * size
	half := math.Max(asc-ax, desc+ax) + 0.08*size
	if half <= 0.62*size {
		b := t.glyphs(d, Upright, size, Ord)
		return b
	}
	h := 2 * half
	lw := 0.07 * size
	w := math.Min(0.5*size, 0.25*size+0.04*h)
	top, bot := -ax-half, -ax+half
	mid := -ax
	var p string
	switch d {
	case "(":
		p = fmt.Sprintf("M %s %s Q %s %s %s %s", num(w*0.8), num(top), num(w*0.05), num(mid), num(w*0.8), num(bot))
	case ")":
		p = fmt.Sprintf("M %s %s Q %s %s %s %s", num(w*0.2), num(top), num(w*0.95), num(mid), num(w*0.2), num(bot))
	case "[", "⌈", "⌊":
		p = fmt.Sprintf("M %s %s L %s %s L %s %s L %s %s", num(w*0.8), num(top), num(w*0.3), num(top), num(w*0.3), num(bot), num(w*0.8), num(bot))
		if d == "⌈" {
			p = fmt.Sprintf("M %s %s L %s %s L %s %s", num(w*0.8), num(top), num(w*0.3), num(top), num(w*0.3), num(bot))
		} else if d == "⌊" {
			p = fmt.Sprintf("M %s %s L %s %s L %s %s", num(w*0.3), num(top), num(w*0.3), num(bot), num(w*0.8), num(bot))
		}
	case "]", "⌉", "⌋":
		p = fmt.Sprintf("M %s %s L %s %s L %s %s L %s %s", num(w*0.2), num(top), num(w*0.7), num(top), num(w*0.7), num(bot), num(w*0.2), num(bot))
		if d == "⌉" {
			p = fmt.Sprintf("M %s %s L %s %s L %s %s", num(w*0.2), num(top), num(w*0.7), num(top), num(w*0.7), num(bot))
		} else if d == "⌋" {
			p = fmt.Sprintf("M %s %s L %s %s L %s %s", num(w*0.7), num(top), num(w*0.7), num(bot), num(w*0.2), num(bot))
		}
	case "{":
		q := h / 4
		p = fmt.Sprintf("M %s %s Q %s %s %s %s L %s %s Q %s %s %s %s Q %s %s %s %s L %s %s Q %s %s %s %s",
			num(w*0.85), num(top), num(w*0.45), num(top), num(w*0.45), num(top+q*0.5),
			num(w*0.45), num(mid-q*0.5), num(w*0.45), num(mid), num(w*0.1), num(mid),
			num(w*0.45), num(mid), num(w*0.45), num(mid+q*0.5),
			num(w*0.45), num(bot-q*0.5), num(w*0.45), num(bot), num(w*0.85), num(bot))
	case "}":
		q := h / 4
		p = fmt.Sprintf("M %s %s Q %s %s %s %s L %s %s Q %s %s %s %s Q %s %s %s %s L %s %s Q %s %s %s %s",
			num(w*0.15), num(top), num(w*0.55), num(top), num(w*0.55), num(top+q*0.5),
			num(w*0.55), num(mid-q*0.5), num(w*0.55), num(mid), num(w*0.9), num(mid),
			num(w*0.55), num(mid), num(w*0.55), num(mid+q*0.5),
			num(w*0.55), num(bot-q*0.5), num(w*0.55), num(bot), num(w*0.15), num(bot))
	case "|":
		w = 0.3 * size
		p = fmt.Sprintf("M %s %s L %s %s", num(w/2), num(top), num(w/2), num(bot))
	case "‖":
		w = 0.45 * size
		p = fmt.Sprintf("M %s %s L %s %s M %s %s L %s %s", num(w*0.3), num(top), num(w*0.3), num(bot), num(w*0.7), num(top), num(w*0.7), num(bot))
	case "⟨":
		p = fmt.Sprintf("M %s %s L %s %s L %s %s", num(w*0.8), num(top), num(w*0.2), num(mid), num(w*0.8), num(bot))
	case "⟩":
		p = fmt.Sprintf("M %s %s L %s %s L %s %s", num(w*0.2), num(top), num(w*0.8), num(mid), num(w*0.2), num(bot))
	default:
		return t.glyphs(d, Upright, size, Ord)
	}
	return &Box{W: w, Asc: -top + lw, Desc: bot + lw, Items: []Item{{Kind: Stroke, Path: toCubic(p), Width: lw}}}
}

func (t *typesetter) delim(d *Delim, size float64, depth int) *Box {
	body := t.box(d.Body, size, depth)
	delimiter := func(s string) *Box {
		if t.f != nil {
			if b := t.fdelimiter(s, body.Asc, body.Desc, size); b != nil {
				return b
			}
		}
		return t.delimiter(s, body.Asc, body.Desc, size)
	}
	l, r := delimiter(d.Left), delimiter(d.Right)
	b := &Box{class: Inner}
	b.Items = append(b.Items, l.Items...)
	x := l.W + 0.05*size
	b.Items = append(b.Items, body.shift(x, 0)...)
	x += body.W + 0.05*size
	b.Items = append(b.Items, r.shift(x, 0)...)
	b.W = x + r.W
	b.Asc = math.Max(body.Asc, math.Max(l.Asc, r.Asc))
	b.Desc = math.Max(body.Desc, math.Max(l.Desc, r.Desc))
	return b
}

func (t *typesetter) matrix(m *Matrix, size float64, depth int) *Box {
	rows := len(m.Cells)
	cols := 0
	for _, r := range m.Cells {
		cols = max(cols, len(r))
	}
	boxes := make([][]*Box, rows)
	colW := make([]float64, cols)
	asc := make([]float64, rows)
	desc := make([]float64, rows)
	for i, r := range m.Cells {
		boxes[i] = make([]*Box, len(r))
		for j, c := range r {
			b := t.box(c, size, depth)
			boxes[i][j] = b
			colW[j] = math.Max(colW[j], b.W)
			asc[i] = math.Max(asc[i], math.Max(b.Asc, ascent*size))
			desc[i] = math.Max(desc[i], math.Max(b.Desc, descent*size))
		}
	}
	cgap, rgap := 0.8*size, 0.25*size
	if m.Align == "l" {
		cgap = 1.0 * size
	}
	total := 0.0
	for i := range boxes {
		total += asc[i] + desc[i]
		if i > 0 {
			total += rgap
		}
	}
	b := &Box{class: Inner}
	// vertically centered on the axis
	y := -axis*size - total/2
	for i, r := range boxes {
		y += asc[i]
		x := 0.0
		for j, c := range r {
			dx := (colW[j] - c.W) / 2
			if m.Align == "l" {
				dx = 0
			}
			b.Items = append(b.Items, c.shift(x+dx, y)...)
			x += colW[j] + cgap
		}
		y += desc[i] + rgap
	}
	for j, w := range colW {
		b.W += w
		if j > 0 {
			b.W += cgap
		}
	}
	b.Asc = axis*size + total/2
	b.Desc = total/2 - axis*size
	return b
}

func (t *typesetter) accent(a *Accent, size float64, depth int) *Box {
	body := t.box(a.Body, size, depth)
	b := &Box{class: body.class, W: body.W, Asc: body.Asc, Desc: body.Desc}
	b.Items = append(b.Items, body.Items...)
	lw := 0.06 * size
	top := -math.Max(body.Asc, xheight*size) - 0.1*size
	l, r := 0.1*body.W, 0.9*body.W
	if body.W < 0.4*size {
		c := body.W / 2
		l, r = c-0.22*size, c+0.22*size
	}
	c := (l + r) / 2
	var p string
	h := 0.18 * size
	switch a.Kind {
	case "hat", "widehat":
		p = fmt.Sprintf("M %s %s L %s %s L %s %s", num(l), num(top), num(c), num(top-h), num(r), num(top))
	case "bar", "overline":
		if a.Kind == "overline" {
			l, r = 0, body.W
		}
		p = fmt.Sprintf("M %s %s L %s %s", num(l), num(top-h/2), num(r), num(top-h/2))
	case "vec":
		p = fmt.Sprintf("M %s %s L %s %s M %s %s L %s %s L %s %s", num(l), num(top-h/2), num(r), num(top-h/2),
			num(r-0.12*size), num(top-h/2-0.09*size), num(r), num(top-h/2), num(r-0.12*size), num(top-h/2+0.09*size))
	case "tilde", "widetilde":
		p = fmt.Sprintf("M %s %s C %s %s %s %s %s %s", num(l), num(top-h/3), num(c), num(top-h*1.4), num(c), num(top+h*0.4), num(r), num(top-h*0.7))
	case "dot", "ddot":
		dr := 0.06 * size
		dot := func(x float64) {
			b.Items = append(b.Items, Item{Kind: Rule, X: x - dr, Y: top - h/2 - dr, W: 2 * dr, H: 2 * dr})
		}
		if a.Kind == "dot" {
			dot(c)
		} else {
			dot(c - 0.1*size)
			dot(c + 0.1*size)
		}
		b.Asc = -top + h
		return b
	case "underline":
		y := body.Desc + 0.08*size
		b.Items = append(b.Items, Item{Kind: Rule, X: 0, Y: y, W: body.W, H: lw})
		b.Desc = y + lw
		return b
	}
	b.Items = append(b.Items, Item{Kind: Stroke, Path: p, Width: lw})
	b.Asc = -top + h + lw
	return b
}

// toCubic converts the quadratic curves (Q) of a path of absolute
// coordinates to cubic ones (C).
func toCubic(d string) string {
	f := strings.Fields(d)
	var out []string
	var cx, cy float64
	val := func(s string) float64 {
		var v float64
		fmt.Sscan(s, &v)
		return v
	}
	for i := 0; i < len(f); {
		switch f[i] {
		case "M", "L":
			cx, cy = val(f[i+1]), val(f[i+2])
			out = append(out, f[i:i+3]...)
			i += 3
		case "C":
			cx, cy = val(f[i+5]), val(f[i+6])
			out = append(out, f[i:i+7]...)
			i += 7
		case "Q":
			qx, qy, x, y := val(f[i+1]), val(f[i+2]), val(f[i+3]), val(f[i+4])
			out = append(out, "C", num(cx+2.0/3*(qx-cx)), num(cy+2.0/3*(qy-cy)), num(x+2.0/3*(qx-x)), num(y+2.0/3*(qy-y)), num(x), num(y))
			cx, cy = x, y
			i += 5
		default:
			out = append(out, f[i])
			i++
		}
	}
	return strings.Join(out, " ")
}
