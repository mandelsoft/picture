package renderer

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"github.com/mandelsoft/picture/pkg/font"
	"github.com/mandelsoft/picture/pkg/formula"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
	"golang.org/x/image/font/sfnt"
)

// script sizes and baseline shifts (fractions of the size of the
// enclosing text)
const (
	scriptScale = 0.7
	superShift  = 0.35
	subShift    = 0.2
)

// run is a part of a line of a text with markup with uniform settings.
type run struct {
	text   string
	fs     fontStyle // the size is the drawn size (reduced for scripts)
	base   float64   // the size without script reduction
	shift  float64   // baseline shift (up), in text units
	level  int       // script: >0 superscript, <0 subscript
	valign string    // vertical alignment in the line: baseline, top, middle, bottom
	w      float64
	id     int // the span the run is part of
	// math is the typeset formula of a run with a formula ($...$, text is
	// its source), formula its parsed form, mfs the fonts of its variants
	math    *formula.Box
	formula formula.Node
	mfs     *mathFonts
}

// mathFonts are the fonts of the variants of a formula.
type mathFonts [4]fontStyle

func (m *mathFonts) Width(text string, v formula.Variant, size float64) float64 {
	return m[v].font.Face.Width(text) * size
}

// mathFontsOf returns the fonts of the variants of a formula in a text.
func (l *layout) mathFontsOf(st *spec.Text) (*mathFonts, error) {
	var res mathFonts
	for v, bi := range [][2]bool{{false, true}, {false, false}, {true, false}, {true, true}} {
		t := *st
		t.Bold, t.Italic = ptr(bi[0]), ptr(bi[1])
		fs, err := l.fontOf(&t)
		if err != nil {
			return nil, err
		}
		res[v] = fs
	}
	return &res, nil
}

// central returns the distance of the central baseline from the
// alphabetic one in fractions of the size.
func (fs fontStyle) central() float64 {
	if f := fs.font.File; f != nil {
		return (f.Ascent() - f.Descent()) / 2
	}
	return 0.35
}

// layoutRich lays out a text with markup.
func (l *layout) layoutRich(b *textBlock, styles *spec.Styles, textElement bool, avail ...float64) error {
	t := b.t
	spans, err := parseMarkup(strings.TrimRight(t.Value, "\n"), styles)
	if err != nil {
		return err
	}
	lines := [][]run{nil}
	for id, sp := range spans {
		st := *t
		st.Value, st.Markup = "", nil
		spec.Merge(&st, &sp.set)
		fs, err := l.fontOf(&st)
		if err != nil {
			return err
		}
		base := fs.size
		shift, level := 0.0, 0
		valign := strings.ToLower(st.VAlign)
		switch valign {
		case "", "baseline":
			valign = ""
		case "center":
			valign = "middle"
		case "top", "middle", "bottom":
		default:
			return fmt.Errorf("text: invalid valign %q (use baseline, top, middle or bottom)", st.VAlign)
		}
		for _, d := range sp.shifts {
			if d > 0 {
				shift += superShift * fs.size
			} else {
				shift -= subShift * fs.size
			}
			level = d
			fs.size *= scriptScale
		}
		if sp.math {
			n, err := formula.Parse(sp.text)
			if err != nil {
				return fmt.Errorf("text: $%s$: %w", sp.text, err)
			}
			mfs, err := l.mathFontsOf(&st)
			if err != nil {
				return err
			}
			box := formula.Layout(n, fs.size, mfs, formulaFont())
			lines[len(lines)-1] = append(lines[len(lines)-1], run{text: sp.text, fs: fs, base: base, shift: shift, level: level, valign: valign, id: id, math: box, formula: n, mfs: mfs})
			continue
		}
		for i, part := range strings.Split(sp.text, "\n") {
			if i > 0 {
				lines = append(lines, nil)
			}
			if part != "" {
				lines[len(lines)-1] = append(lines[len(lines)-1], run{text: part, fs: fs, base: base, shift: shift, level: level, valign: valign, id: id})
			}
		}
	}
	if width := wrapWidth(t, b.fs, avail...); width > 0 {
		var wrapped [][]run
		for _, line := range lines {
			wrapped = append(wrapped, wrapRuns(line, width/b.fs.sx)...)
		}
		lines = wrapped
	}
	factor := 1.2
	if t.LineHeight != nil {
		factor = *t.LineHeight
	}
	b.rich = lines
	for _, line := range lines {
		var text strings.Builder
		w, h := 0.0, 0.0
		big, k := 0.0, b.fs.central()
		asc, desc := 0.0, 0.0
		for i := range line {
			r := &line[i]
			if r.math != nil {
				r.w = r.math.W
				asc = math.Max(asc, r.math.Asc+r.shift)
				desc = math.Max(desc, r.math.Desc-r.shift)
			} else {
				r.w = r.fs.width(r.text)
			}
			w += r.w
			h = math.Max(h, factor*r.base)
			if r.base > big {
				big, k = r.base, r.fs.central()
			}
			text.WriteString(r.text)
		}
		if h == 0 {
			h = b.fs.lh
		}
		// formulas higher than the line: the baseline moves down, the line
		// gets higher
		lift := 0.0
		if off := h/2 + k*big; asc+0.1*big > off {
			lift = asc + 0.1*big - off
			h += lift
		}
		if off := h/2 + k*big + lift/2; off+desc+0.1*big > h {
			h = off + desc + 0.1*big
		}
		b.lift = append(b.lift, lift)
		b.lines = append(b.lines, text.String())
		b.widths = append(b.widths, w)
		b.lineH = append(b.lineH, h)
		b.w = math.Max(b.w, w)
		b.h += h
	}
	b.pad = textPadding(t, b.fs, textElement)
	b.bw, b.bh = b.w+2*b.pad, b.h+2*b.pad
	return nil
}

// wrapWidth returns the width lines are wrapped at (0: no wrapping).
func wrapWidth(t *spec.Text, fs fontStyle, avail ...float64) float64 {
	if t == nil || t.Wrap == nil {
		return 0
	}
	width := t.Wrap.Width
	if width == 0 && t.Wrap.Auto && len(avail) > 0 && avail[0] > 0 {
		// inside the padding, at least a margin of the text
		pad := spec.LengthOf(t.Padding, 0.3*fs.size, fs.size)
		width = avail[0] - 2*pad
	}
	return width
}

// textPadding returns the padding of a text block.
func textPadding(t *spec.Text, fs fontStyle, textElement bool) float64 {
	switch {
	case t != nil && t.Padding != nil:
		return t.Padding.Apply(fs.size)
	case textElement || (t != nil && (t.Background != "" || t.Border != nil)):
		return 0.3 * fs.size
	}
	return 0
}

// wrapRuns breaks a line of runs at spaces so that it fits into width. A
// word may consist of several runs (like H₂O).
func wrapRuns(line []run, width float64) [][]run {
	// pieces: words and spaces
	type piece struct {
		runs  []run
		space bool
		w     float64
	}
	var pieces []piece
	for _, r := range line {
		if r.math != nil {
			// a formula is not broken
			if n := len(pieces); n > 0 && !pieces[n-1].space {
				pieces[n-1].runs = append(pieces[n-1].runs, r)
				pieces[n-1].w += r.math.W
				continue
			}
			pieces = append(pieces, piece{runs: []run{r}, w: r.math.W})
			continue
		}
		for _, tok := range splitSpaces(r.text) {
			p := r
			p.text = tok
			w := r.fs.width(tok)
			space := strings.TrimSpace(tok) == ""
			if n := len(pieces); n > 0 && !space && !pieces[n-1].space {
				pieces[n-1].runs = append(pieces[n-1].runs, p)
				pieces[n-1].w += w
				continue
			}
			pieces = append(pieces, piece{runs: []run{p}, space: space, w: w})
		}
	}
	var res [][]run
	var cur []run
	curW := 0.0
	var sep *piece
	for i := range pieces {
		p := &pieces[i]
		if p.space {
			sep = p
			continue
		}
		sw := 0.0
		if sep != nil && len(cur) > 0 {
			sw = sep.w
		}
		if len(cur) > 0 && curW+sw+p.w > width {
			res = append(res, cur)
			cur, curW, sep, sw = nil, 0, nil, 0
		}
		if sep != nil && len(cur) > 0 {
			cur = append(cur, sep.runs...)
		}
		cur = append(cur, p.runs...)
		curW += sw + p.w
		sep = nil
	}
	if len(cur) > 0 || len(res) == 0 {
		res = append(res, cur)
	}
	// join the parts of the same span
	for i, l := range res {
		var joined []run
		for _, r := range l {
			if n := len(joined); n > 0 && joined[n-1].id == r.id && r.math == nil {
				joined[n-1].text += r.text
				continue
			}
			joined = append(joined, r)
		}
		res[i] = joined
	}
	return res
}

// splitSpaces splits a text into words and sequences of spaces.
func splitSpaces(s string) []string {
	var res []string
	start := 0
	rs := []rune(s)
	for i := 1; i <= len(rs); i++ {
		if i == len(rs) || unicode.IsSpace(rs[i]) != unicode.IsSpace(rs[i-1]) {
			res = append(res, string(rs[start:i]))
			start = i
		}
	}
	return res
}

// richLines calls f for the runs of a text with markup with their
// positions: x is the left end, base the alphabetic baseline (text
// coordinates of the block at tl).
func (b *textBlock) richLines(tl geom.Vec, f func(r run, x, base float64) error) error {
	y := tl.Y + b.pad
	for i, line := range b.rich {
		h := b.lineH[i]
		// the baseline of the line: the central baseline of the largest
		// text of the line is in the middle of the line
		big, k := 0.0, b.fs.central()
		for _, r := range line {
			if r.base > big {
				big, k = r.base, r.fs.central()
			}
		}
		base := y + h/2 + k*big
		if i < len(b.lift) {
			// a formula higher than the line
			base = y + (h-b.lift[i])/2 + k*big + b.lift[i]
		}
		x := tl.X + b.pad
		switch b.fs.align {
		case "middle":
			x += (b.w - b.widths[i]) / 2
		case "end":
			x += b.w - b.widths[i]
		}
		factor := 1.2
		if b.t.LineHeight != nil {
			factor = *b.t.LineHeight
		}
		for _, r := range line {
			rb := base
			// aligned parts: the central baseline of the box of the part
			// (its line height) at the top, middle or bottom of the line
			bh := factor * r.base
			switch r.valign {
			case "top":
				rb = y + bh/2 + r.base*r.fs.central()
			case "middle":
				rb = y + h/2 + r.base*r.fs.central()
			case "bottom":
				rb = y + h - bh/2 + r.base*r.fs.central()
			}
			if err := f(r, x, rb-r.shift); err != nil {
				return err
			}
			x += r.w
		}
		y += h
	}
	return nil
}

// richText renders a text with markup.
func (r *renderer) richText(b *textBlock, tl geom.Vec) error {
	fit := b.t.Fit != nil && *b.t.Fit
	return b.richLines(tl, func(rn run, x, base float64) error {
		if rn.math != nil {
			if b.fs.paint != "" && rn.fs.color == b.fs.color {
				rn.fs.paint = b.fs.paint
			}
			return r.formula(rn, x, base)
		}
		if b.fs.paint != "" && rn.fs.color == b.fs.color {
			rn.fs.paint = b.fs.paint
		}
		return r.runText(rn.fs, rn.text, rn.w, x, base, fit)
	})
}

// formula draws a typeset formula with the start of its baseline at x,
// base.
func (r *renderer) formula(rn run, x, base float64) error {
	out := &r.body
	c := rn.fs.hex() + `"` + opacityAttr("fill-opacity", rn.fs.opacity)
	for _, it := range rn.math.Items {
		switch it.Kind {
		case formula.Glyphs:
			fs := rn.mfs[it.Variant]
			fs.size = it.Size
			fs.color, fs.opacity, fs.underline, fs.paint = rn.fs.color, rn.fs.opacity, false, rn.fs.paint
			if err := r.runText(fs, it.Text, fs.width(it.Text), x+it.X, base+it.Y, false); err != nil {
				return err
			}
		case formula.Glyph:
			fmt.Fprintf(out, `<path d="%s" fill="%s/>`, font.Math().GlyphOutline(sfnt.GlyphIndex(it.Glyph), it.Size, x+it.X, base+it.Y), c)
		case formula.Rule:
			fmt.Fprintf(out, `<rect x="%s" y="%s" width="%s" height="%s" fill="%s/>`, n(x+it.X), n(base+it.Y), n(it.W), n(it.H), c)
		case formula.Stroke:
			fmt.Fprintf(out, `<path d="%s" fill="none" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"%s/>`,
				formula.MovePath(it.Path, x, base), rn.fs.hex(), n(it.Width), opacityAttr("stroke-opacity", rn.fs.opacity))
		}
	}
	return nil
}

// runText draws a text of a line of a text with markup.
func (r *renderer) runText(fs fontStyle, text string, w, x, base float64, fit bool) error {
	out := &r.body
	rn := struct {
		text string
		w    float64
	}{text, w}
	{
		if fs.outline() {
			file := fs.font.File
			paint := fmt.Sprintf(` fill="%s"%s`, fs.hex(), opacityAttr("fill-opacity", fs.opacity))
			if fs.font.SyntheticBold {
				paint += fmt.Sprintf(` stroke="%s" stroke-width="%s" stroke-linejoin="round"%s`, fs.hex(), n(fs.size*0.03), opacityAttr("stroke-opacity", fs.opacity))
			}
			skew := ""
			if fs.font.SyntheticItalic {
				skew = fmt.Sprintf(` transform="translate(%s %s) skewX(-12) translate(%s %s)"`, n(x), n(base), n(-x), n(-base))
			}
			d, err := file.Outline(rn.text, fs.size, x, base)
			if err != nil {
				return err
			}
			if d != "" {
				fmt.Fprintf(out, `<path d="%s"%s%s/>`, d, paint, skew)
			}
			if fs.underline {
				fmt.Fprintf(out, `<rect x="%s" y="%s" width="%s" height="%s" fill="%s"%s%s/>`,
					n(x), n(base+0.1*fs.size), n(rn.w), n(0.06*fs.size), fs.hex(), opacityAttr("fill-opacity", fs.opacity), skew)
			}
			return nil
		}
		if fs.font.Family != nil && fs.font.Family.Embed {
			if err := r.embedFont(fs.font); err != nil {
				return err
			}
		}
		fmt.Fprintf(out, `<text xml:space="preserve" x="%s" y="%s" font-family="%s" font-size="%s" fill="%s"%s dominant-baseline="central"`,
			n(x), n(base-fs.central()*fs.size), esc(fs.family), n(fs.size), fs.hex(), opacityAttr("fill-opacity", fs.opacity))
		if fs.bold {
			out.WriteString(` font-weight="bold"`)
		}
		if fs.italic {
			out.WriteString(` font-style="italic"`)
		}
		if fs.underline {
			out.WriteString(` text-decoration="underline"`)
		}
		if fit && rn.w > 0 {
			out.WriteString(` textLength="` + n(rn.w) + `" lengthAdjust="spacingAndGlyphs"`)
		} else {
			out.WriteString(r.checkAttr(rn.w))
		}
		fmt.Fprintf(out, ">%s</text>", esc(rn.text))
		return nil
	}
}
