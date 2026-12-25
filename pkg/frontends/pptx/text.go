package pptx

import (
	"fmt"
	"math"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

type textInfo struct {
	node *yaml.Node
}

// default insets of text bodies (EMU)
const (
	insetLR = 91440
	insetTB = 45720
)

// bodyProps returns the body properties of a shape, inherited from its
// placeholder.
func bodyProps(sp, inh *elem) *elem {
	b := sp.path("txBody", "bodyPr")
	if inh == nil {
		return b
	}
	ib := inh.path("txBody", "bodyPr")
	if b == nil {
		return ib
	}
	if ib == nil {
		return b
	}
	m := &elem{name: "bodyPr", attrs: map[string]string{}, kids: b.kids}
	for k, v := range ib.attrs {
		m.attrs[k] = v
	}
	for k, v := range b.attrs {
		m.attrs[k] = v
	}
	return m
}

func insets(b *elem) (l, t, r, bt float64) {
	return b.num("lIns", insetLR), b.num("tIns", insetTB), b.num("rIns", insetLR), b.num("bIns", insetTB)
}

// text translates the text of a shape.
func (r *reader) text(sp, style, inh *elem, f frame, inShape bool) *textInfo {
	body := sp.child("txBody")
	if body == nil {
		return nil
	}
	var lines []string
	var runs [][]textRun // the runs of the lines
	var first *elem      // properties of the first run
	algn := ""
	for i, p := range body.children("p") {
		var b strings.Builder
		var line []textRun
		if i == 0 {
			algn = p.path("pPr").attr("algn")
		}
		for _, k := range p.kids {
			switch k.name {
			case "r", "fld":
				if first == nil {
					first = k.child("rPr")
					if first == nil {
						first = &elem{attrs: map[string]string{}}
					}
				}
				b.WriteString(k.path("t").text)
				line = append(line, textRun{text: k.path("t").text, rpr: k.child("rPr")})
			case "br":
				lines = append(lines, b.String())
				runs = append(runs, line)
				b.Reset()
				line = nil
			}
		}
		lines = append(lines, b.String())
		runs = append(runs, line)
		if first == nil && p.child("endParaRPr") != nil && strings.TrimSpace(b.String()) != "" {
			first = p.child("endParaRPr")
		}
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return nil
	}
	_, phType := placeholder(sp)
	t := newMap(true)
	t.add("value", strings.Join(lines, "\n"))

	// font: run, list style of the body, master text styles
	defs := r.defaults(body, phType)
	get := func(name string) string {
		if first != nil && first.has(name) {
			return first.attr(name)
		}
		for _, d := range defs {
			if d.has(name) {
				return d.attr(name)
			}
		}
		return ""
	}
	size := 18.0
	if s := get("sz"); s != "" {
		size = (&elem{attrs: map[string]string{"sz": s}}).num("sz", 1800) / 100
	}
	if fs := bodyProps(sp, inh).path("normAutofit"); fs != nil {
		size *= fs.num("fontScale", 100000) / 100000
	}
	t.add("size", math.Round(size*4/3*100)/100)
	t.add("padding", 0) // the insets of PowerPoint are applied by the placement
	face := ""
	for _, d := range append([]*elem{first}, defs...) {
		if l := d.child("latin"); l != nil {
			face = l.attr("typeface")
			break
		}
	}
	switch face {
	case "+mn-lt", "":
		if phType == "title" || phType == "ctrTitle" {
			face = r.th.major
		} else {
			face = r.th.minor
		}
	case "+mj-lt":
		face = r.th.major
	}
	t.add("font", face)
	// color: run, style reference, defaults, text color of the theme
	res := &resolver{th: r.th}
	var col *rgba
	// the color of the style reference precedes the master text styles
	fontRef := &elem{name: "defRPr", attrs: map[string]string{}}
	if c := style.child("fontRef"); c != nil && len(c.kids) > 0 {
		fontRef.kids = []*elem{{name: "solidFill", kids: c.kids}}
	}
	order := []*elem{first}
	if len(defs) > 0 && defs[0] == body.path("lstStyle", "lvl1pPr", "defRPr") {
		order = append(order, defs[0])
		defs = defs[1:]
	}
	order = append(append(order, fontRef), defs...)
	for _, d := range order {
		if fl := d.child("solidFill"); fl != nil {
			if c, ok := res.color(fl.kids); ok {
				col = &c
				break
			}
		}
	}
	if col == nil {
		c, _ := res.scheme("tx1")
		col = &c
	}
	t.add("color", col.hex())
	if col.a < 1 {
		t.add("opacity", col.a)
	}
	if get("b") == "1" {
		t.add("bold", true)
	}
	if get("i") == "1" {
		t.add("italic", true)
	}
	if u := get("u"); u != "" && u != "none" {
		t.add("underline", true)
	}
	if m, ok := r.markup(runs[:len(lines)], get, *col, size); ok {
		t.set("value", m)
		t.add("markup", true)
	}
	switch algn {
	case "l", "just", "dist":
		t.add("align", "left")
	case "r":
		t.add("align", "right")
	}

	// placement in a shape: the anchor and the alignment of the body
	if inShape {
		comp, off := r.bodyAnchor(sp, inh, algn)
		if comp != "" {
			t.add("position", comp)
			t.add("anchor", comp)
			if !off.IsZero() {
				t.add("offset", pair(off.X, off.Y))
			}
		}
	}
	if bodyProps(sp, inh).attr("vert") != "" && bodyProps(sp, inh).attr("vert") != "horz" {
		r.note("vertical texts")
	}
	if bodyProps(sp, inh).attr("wrap") != "none" {
		// the width inside the insets (with a little tolerance for the
		// metrics of replaced fonts)
		l, _, rr, _ := insets(bodyProps(sp, inh))
		if w := units(f.w-l-rr) * 1.02; w > 0 {
			t.add("wrap", w)
		}
	}
	return &textInfo{node: t.Node}
}

// defaults returns the default run properties of the first level: of the
// body, the layout and the master text styles.
func (r *reader) defaults(body *elem, phType string) []*elem {
	var res []*elem
	if d := body.path("lstStyle", "lvl1pPr", "defRPr"); d != nil {
		res = append(res, d)
	}
	styles := r.master.child("txStyles")
	var st *elem
	switch phType {
	case "":
		st = styles.child("otherStyle")
	case "title", "ctrTitle":
		st = styles.child("titleStyle")
	default:
		st = styles.child("bodyStyle")
	}
	if d := st.path("lvl1pPr", "defRPr"); d != nil {
		res = append(res, d)
	}
	return res
}

// bodyAnchor returns the compass anchor of a text in its shape and the
// offset from it (insets, units, y up).
func (r *reader) bodyAnchor(sp, inh *elem, algn string) (string, geom.Vec) {
	b := bodyProps(sp, inh)
	l, t, rr, bt := insets(b)
	v, h := "", ""
	var off geom.Vec
	switch b.attr("anchor") {
	case "", "t":
		v, off.Y = "n", -units(t)
	case "b":
		v, off.Y = "s", units(bt)
	default:
		off.Y = units(bt-t) / 2
	}
	switch algn {
	case "l", "just", "dist":
		h, off.X = "w", units(l)
	case "r":
		h, off.X = "e", -units(rr)
	default:
		off.X = units(l-rr) / 2
	}
	comp := v + h
	if comp == "" {
		if math.Abs(off.X) > 0.5 || math.Abs(off.Y) > 0.5 {
			return "c", off
		}
		return "", geom.Vec{}
	}
	return comp, off
}

// textAnchor returns the point (slide coordinates) and the anchor of a
// text element for a text box.
func (r *reader) textAnchor(sp, inh *elem, f frame) (geom.Vec, string) {
	b := bodyProps(sp, inh)
	l, t, rr, bt := insets(b)
	algn := sp.path("txBody", "p", "pPr").attr("algn")
	x, h := f.w/2+(l-rr)/2, ""
	switch algn {
	case "l", "just", "dist", "":
		x, h = l, "w"
	case "r":
		x, h = f.w-rr, "e"
	}
	if algn == "" && inh != nil {
		// placeholders: centered by default unless the layout says so
		if a := inh.path("txBody", "p", "pPr").attr("algn"); a == "ctr" {
			x, h = f.w/2, ""
		}
	}
	y, vv := f.h/2+(t-bt)/2, ""
	switch b.attr("anchor") {
	case "", "t":
		y, vv = t, "n"
	case "b":
		y, vv = f.h-bt, "s"
	}
	// flips do not mirror texts
	g := f
	g.flipH, g.flipV = false, false
	return g.local(geom.Vec{X: x, Y: y}), vv + h
}

// textRun is a run of a paragraph.
type textRun struct {
	text string
	rpr  *elem
}

// markup returns the text with markup for runs with different formatting:
// get returns the base properties, col and size (pt) are the base color and
// size. It reports false if all runs are formatted like the text.
func (r *reader) markup(lines [][]textRun, get func(string) string, col rgba, size float64) (string, bool) {
	res := &resolver{th: r.th}
	flag := func(rpr *elem, name string) bool {
		v := get(name)
		if rpr != nil && rpr.has(name) {
			v = rpr.attr(name)
		}
		if name == "u" {
			return v != "" && v != "none"
		}
		return v == "1" || v == "true"
	}
	base := map[string]bool{"b": flag(nil, "b"), "i": flag(nil, "i"), "u": flag(nil, "u")}
	rich := false
	var out []string
	for _, line := range lines {
		var b strings.Builder
		for _, run := range line {
			if run.text == "" {
				continue
			}
			s := spec.EscapeMarkup(run.text)
			var set []string
			if run.rpr != nil {
				if run.rpr.has("sz") {
					if sz := run.rpr.num("sz", 1800) / 100; math.Abs(sz-size) > 0.01 {
						set = append(set, fmt.Sprintf("size: %g", math.Round(sz*4/3*100)/100))
					}
				}
				if fl := run.rpr.child("solidFill"); fl != nil {
					if c, ok := res.color(fl.kids); ok && c.hex() != col.hex() {
						set = append(set, fmt.Sprintf("color: %q", c.hex()))
					}
				}
			}
			for _, f := range []struct{ attr, mark, field string }{{"u", "__", "underline"}, {"i", "*", "italic"}, {"b", "**", "bold"}} {
				switch on := flag(run.rpr, f.attr); {
				case on && !base[f.attr]:
					s = f.mark + s + f.mark
				case !on && base[f.attr]:
					set = append(set, f.field+": false")
				}
			}
			if len(set) > 0 {
				s = "[" + s + "]{" + strings.Join(set, ", ") + "}"
			}
			if run.rpr != nil {
				switch bl := run.rpr.num("baseline", 0); {
				case bl > 0:
					s = "^{" + s + "}"
				case bl < 0:
					s = "_{" + s + "}"
				}
			}
			if s != spec.EscapeMarkup(run.text) {
				rich = true
			}
			b.WriteString(s)
		}
		out = append(out, b.String())
	}
	return strings.Join(out, "\n"), rich
}
