package font

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/go-fonts/stix/stix2mathregular"
	xfont "golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// MathFont is a font with an OpenType MATH table: the constants, italic
// corrections, accent attachments and size variants of formulas. All
// lengths are in em.
type MathFont struct {
	*File
	once sync.Once
	err  error

	// Constants are the MATH constants (in em, percentages as fractions).
	Constants MathConstants
	italics   map[sfnt.GlyphIndex]float64
	accents   map[sfnt.GlyphIndex]float64
	vert      map[sfnt.GlyphIndex]*construction
	horiz     map[sfnt.GlyphIndex]*construction
	overlap   float64
}

// MathConstants are the constants of the MATH table used for formulas.
type MathConstants struct {
	ScriptScale, ScriptScriptScale             float64
	DisplayOperatorMinHeight                   float64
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

// GlyphVariant is a size variant of a glyph: its glyph and its size along
// the direction of the variants (em).
type GlyphVariant struct {
	Glyph sfnt.GlyphIndex
	Size  float64
}

// GlyphPart is a part of a glyph assembly.
type GlyphPart struct {
	Glyph               sfnt.GlyphIndex
	StartConnector, End float64
	Advance             float64
	Extender            bool
}

type construction struct {
	variants []GlyphVariant
	parts    []GlyphPart
}

var (
	mathOnce sync.Once
	mathFont *MathFont
)

// Math returns the math font (STIX Two Math).
func Math() *MathFont {
	mathOnce.Do(func() {
		mathFont = &MathFont{File: &File{Path: "STIXTwoMath-Regular.otf", Family: "STIX Two Math", src: stix2mathregular.TTF}}
	})
	return mathFont
}

// Load loads the font and its MATH table.
func (m *MathFont) Load() error {
	m.once.Do(func() {
		if m.err = m.File.load(); m.err != nil {
			return
		}
		m.err = m.parse()
	})
	return m.err
}

// table returns a table of the font.
func (f *File) table(tag string) []byte {
	d := f.data
	if len(d) < 12 {
		return nil
	}
	n := int(binary.BigEndian.Uint16(d[4:]))
	for i := 0; i < n && 12+16*i+16 <= len(d); i++ {
		r := d[12+16*i:]
		if string(r[:4]) == tag {
			off, l := binary.BigEndian.Uint32(r[8:]), binary.BigEndian.Uint32(r[12:])
			if int(off+l) <= len(d) {
				return d[off : off+l]
			}
		}
	}
	return nil
}

type reader []byte

func (r reader) u16(o int) int {
	if o+2 > len(r) {
		return 0
	}
	return int(binary.BigEndian.Uint16(r[o:]))
}

func (r reader) i16(o int) int { return int(int16(r.u16(o))) }

// sub returns the part of the table at an offset.
func (r reader) sub(o int) reader {
	if o <= 0 || o >= len(r) {
		return nil
	}
	return r[o:]
}

// coverage returns the glyphs of a coverage table in the order of their
// coverage index.
func (r reader) coverage() []sfnt.GlyphIndex {
	var res []sfnt.GlyphIndex
	switch r.u16(0) {
	case 1:
		for i := 0; i < r.u16(2); i++ {
			res = append(res, sfnt.GlyphIndex(r.u16(4+2*i)))
		}
	case 2:
		n := r.u16(2)
		for i := 0; i < n; i++ {
			s, e, idx := r.u16(4+6*i), r.u16(6+6*i), r.u16(8+6*i)
			for g := s; g <= e; g++ {
				for len(res) <= idx+g-s {
					res = append(res, 0)
				}
				res[idx+g-s] = sfnt.GlyphIndex(g)
			}
		}
	}
	return res
}

func (m *MathFont) parse() error {
	t := reader(m.table("MATH"))
	if t == nil {
		return fmt.Errorf("font %s: no MATH table", m.Path)
	}
	em := func(v int) float64 { return float64(v) / m.upem }
	// constants: 4 values, then value records (4 bytes)
	c := t.sub(t.u16(4))
	rec := func(i int) float64 { return em(c.i16(8 + 4*i)) }
	m.Constants = MathConstants{
		ScriptScale: float64(c.i16(0)) / 100, ScriptScriptScale: float64(c.i16(2)) / 100,
		DisplayOperatorMinHeight: em(c.u16(6)),
		AxisHeight:               rec(1), AccentBaseHeight: rec(2),
		SubscriptShiftDown: rec(4), SubscriptTopMax: rec(5),
		SuperscriptShiftUp: rec(7), SuperscriptBottomMin: rec(9),
		SubSuperscriptGapMin: rec(11),
		UpperLimitGapMin:     rec(14), LowerLimitGapMin: rec(16),
		FractionNumShiftUp: rec(28), FractionDenomShiftDown: rec(30),
		FractionNumGapMin: rec(32), FractionRuleThickness: rec(34), FractionDenomGapMin: rec(35),
		OverbarGap: rec(39), OverbarRule: rec(40),
		UnderbarGap: rec(42), UnderbarRule: rec(43),
		RadicalGap: rec(45), RadicalRule: rec(47), RadicalAscender: rec(48),
		RadicalKernBefore: rec(49), RadicalKernAfter: rec(50),
		RadicalDegreeRaise: float64(c.i16(8+4*51)) / 100,
	}
	// glyph info: italic corrections and accent attachments
	gi := t.sub(t.u16(6))
	values := func(r reader) map[sfnt.GlyphIndex]float64 {
		res := map[sfnt.GlyphIndex]float64{}
		if r == nil {
			return res
		}
		cov := r.sub(r.u16(0)).coverage()
		for i := 0; i < r.u16(2) && i < len(cov); i++ {
			res[cov[i]] = em(r.i16(4 + 4*i))
		}
		return res
	}
	m.italics, m.accents = values(gi.sub(gi.u16(0))), values(gi.sub(gi.u16(2)))
	// variants
	v := t.sub(t.u16(8))
	m.overlap = em(v.u16(0))
	constructions := func(covOff, count, first int) map[sfnt.GlyphIndex]*construction {
		res := map[sfnt.GlyphIndex]*construction{}
		cov := v.sub(covOff).coverage()
		for i := 0; i < count && i < len(cov); i++ {
			g := v.sub(v.u16(first + 2*i))
			if g == nil {
				continue
			}
			k := &construction{}
			for j := 0; j < g.u16(2); j++ {
				k.variants = append(k.variants, GlyphVariant{Glyph: sfnt.GlyphIndex(g.u16(4 + 4*j)), Size: em(g.u16(6 + 4*j))})
			}
			if a := g.sub(g.u16(0)); a != nil {
				for j := 0; j < a.u16(4); j++ {
					p := 6 + 10*j
					k.parts = append(k.parts, GlyphPart{Glyph: sfnt.GlyphIndex(a.u16(p)), StartConnector: em(a.u16(p + 2)),
						End: em(a.u16(p + 4)), Advance: em(a.u16(p + 6)), Extender: a.u16(p+8)&1 != 0})
				}
			}
			res[cov[i]] = k
		}
		return res
	}
	nv, nh := v.u16(6), v.u16(8)
	m.vert = constructions(v.u16(2), nv, 10)
	m.horiz = constructions(v.u16(4), nh, 10+2*nv)
	return nil
}

// Glyph returns the glyph of a rune (0 if the font lacks it).
func (m *MathFont) Glyph(r rune) sfnt.GlyphIndex {
	if m.Load() != nil {
		return 0
	}
	g, err := m.f.GlyphIndex(&m.buf, r)
	if err != nil {
		return 0
	}
	return g
}

// Advance returns the advance width of a glyph (em).
func (m *MathFont) Advance(g sfnt.GlyphIndex) float64 {
	if m.Load() != nil {
		return 0
	}
	a, err := m.f.GlyphAdvance(&m.buf, g, m.ppem(), xfont.HintingNone)
	if err != nil {
		return 0
	}
	return float64(a) / 64 / m.upem
}

// Bounds returns the extent of a glyph (em, y up): its height above the
// baseline and its depth below, and its horizontal extent.
func (m *MathFont) Bounds(g sfnt.GlyphIndex) (asc, desc, xmin, xmax float64) {
	if m.Load() != nil {
		return 0, 0, 0, 0
	}
	b, _, err := m.f.GlyphBounds(&m.buf, g, m.ppem(), xfont.HintingNone)
	if err != nil {
		return 0, 0, 0, 0
	}
	k := 64 * m.upem
	return -float64(b.Min.Y) / k, float64(b.Max.Y) / k, float64(b.Min.X) / k, float64(b.Max.X) / k
}

// Italic returns the italic correction of a glyph (em).
func (m *MathFont) Italic(g sfnt.GlyphIndex) float64 {
	if m.Load() != nil {
		return 0
	}
	return m.italics[g]
}

// TopAccent returns the horizontal position for accents of a glyph (em),
// and whether the font defines it.
func (m *MathFont) TopAccent(g sfnt.GlyphIndex) (float64, bool) {
	if m.Load() != nil {
		return 0, false
	}
	v, ok := m.accents[g]
	return v, ok
}

// Variants returns the size variants of a glyph, vertical (heights) or
// horizontal (widths), and the parts of its assembly (nil if none).
func (m *MathFont) Variants(g sfnt.GlyphIndex, vertical bool) ([]GlyphVariant, []GlyphPart) {
	if m.Load() != nil {
		return nil, nil
	}
	c := m.horiz[g]
	if vertical {
		c = m.vert[g]
	}
	if c == nil {
		return nil, nil
	}
	return c.variants, c.parts
}

// Overlap returns the minimal overlap of the connectors of assembly parts.
func (m *MathFont) Overlap() float64 { _ = m.Load(); return m.overlap }

// GlyphOutline returns the SVG path of a glyph at a size, the start of its
// baseline at x, y (y axis down).
func (m *MathFont) GlyphOutline(g sfnt.GlyphIndex, size, x, y float64) string {
	if m.Load() != nil {
		return ""
	}
	segs, err := m.f.LoadGlyph(&m.buf, g, m.ppem(), nil)
	if err != nil {
		return ""
	}
	scale := size / m.upem
	var b strings.Builder
	num := func(v float64) string { return fmt.Sprintf("%.2f", v) }
	pt := func(p fixed.Point26_6) string {
		return num(x+float64(p.X)/64*scale) + " " + num(y+float64(p.Y)/64*scale)
	}
	for _, sg := range segs {
		switch sg.Op {
		case sfnt.SegmentOpMoveTo:
			if b.Len() > 0 {
				b.WriteString("Z")
			}
			b.WriteString("M" + pt(sg.Args[0]))
		case sfnt.SegmentOpLineTo:
			b.WriteString("L" + pt(sg.Args[0]))
		case sfnt.SegmentOpQuadTo:
			b.WriteString("Q" + pt(sg.Args[0]) + " " + pt(sg.Args[1]))
		case sfnt.SegmentOpCubeTo:
			b.WriteString("C" + pt(sg.Args[0]) + " " + pt(sg.Args[1]) + " " + pt(sg.Args[2]))
		}
	}
	if b.Len() > 0 {
		b.WriteString("Z")
	}
	return b.String()
}

// GlyphContours returns the outline of a glyph as closed polygons (see
// Contours).
func (m *MathFont) GlyphContours(g sfnt.GlyphIndex, size, x, y, maxSeg float64) [][][2]float64 {
	if m.Load() != nil {
		return nil
	}
	segs, err := m.f.LoadGlyph(&m.buf, g, m.ppem(), nil)
	if err != nil {
		return nil
	}
	return contours(segs, func(p fixed.Point26_6) [2]float64 {
		return [2]float64{x + float64(p.X)/64*size/m.upem, y + float64(p.Y)/64*size/m.upem}
	}, maxSeg)
}

// contours flattens the segments of a glyph to closed polygons.
func contours(segs []sfnt.Segment, pt func(fixed.Point26_6) [2]float64, maxSeg float64) [][][2]float64 {
	dist := func(a, b [2]float64) float64 { return math.Hypot(b[0]-a[0], b[1]-a[1]) }
	steps := func(l float64) int { return int(math.Max(1, math.Min(64, math.Ceil(l/maxSeg)))) }
	var res [][][2]float64
	var cur [][2]float64
	line := func(b [2]float64) {
		a := cur[len(cur)-1]
		n := steps(dist(a, b))
		for k := 1; k <= n; k++ {
			t := float64(k) / float64(n)
			cur = append(cur, [2]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t})
		}
	}
	flush := func() {
		if len(cur) > 2 {
			line(cur[0])
			res = append(res, cur[:len(cur)-1])
		}
		cur = nil
	}
	for _, sg := range segs {
		if sg.Op != sfnt.SegmentOpMoveTo && len(cur) == 0 {
			continue
		}
		switch sg.Op {
		case sfnt.SegmentOpMoveTo:
			flush()
			cur = append(cur, pt(sg.Args[0]))
		case sfnt.SegmentOpLineTo:
			line(pt(sg.Args[0]))
		case sfnt.SegmentOpQuadTo:
			a, c, b := cur[len(cur)-1], pt(sg.Args[0]), pt(sg.Args[1])
			n := steps(dist(a, c) + dist(c, b))
			for k := 1; k <= n; k++ {
				t := float64(k) / float64(n)
				u := 1 - t
				cur = append(cur, [2]float64{u*u*a[0] + 2*u*t*c[0] + t*t*b[0], u*u*a[1] + 2*u*t*c[1] + t*t*b[1]})
			}
		case sfnt.SegmentOpCubeTo:
			a, c, d, b := cur[len(cur)-1], pt(sg.Args[0]), pt(sg.Args[1]), pt(sg.Args[2])
			n := steps(dist(a, c) + dist(c, d) + dist(d, b))
			for k := 1; k <= n; k++ {
				t := float64(k) / float64(n)
				u := 1 - t
				cur = append(cur, [2]float64{
					u*u*u*a[0] + 3*u*u*t*c[0] + 3*u*t*t*d[0] + t*t*t*b[0],
					u*u*u*a[1] + 3*u*u*t*c[1] + 3*u*t*t*d[1] + t*t*t*b[1]})
			}
		}
	}
	flush()
	return res
}
