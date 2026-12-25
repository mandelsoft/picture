package pptx

import (
	"fmt"
	"math"
	"strings"
)

// rgba is a resolved color.
type rgba struct {
	r, g, b float64 // 0..1
	a       float64
}

func (c rgba) hex() string {
	v := func(f float64) int { return int(math.Round(math.Max(0, math.Min(1, f)) * 255)) }
	return fmt.Sprintf("#%02x%02x%02x", v(c.r), v(c.g), v(c.b))
}

func parseHex(s string) (rgba, bool) {
	var r, g, b int
	if _, err := fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b); err != nil || len(s) != 6 {
		return rgba{}, false
	}
	return rgba{float64(r) / 255, float64(g) / 255, float64(b) / 255, 1}, true
}

// theme holds the color scheme, the fonts and the format scheme of a
// master, and its color map.
type theme struct {
	colors map[string]rgba
	clrMap map[string]string
	major  string
	minor  string
	fills  []*elem // fill styles (1..3), background fills (1001..)
	bgs    []*elem
	lines  []*elem
	effs   []*elem
}

func newTheme(t, master *elem) *theme {
	th := &theme{colors: map[string]rgba{}, clrMap: map[string]string{}, major: "Calibri Light", minor: "Calibri"}
	te := t.child("themeElements")
	if cs := te.child("clrScheme"); cs != nil {
		for _, k := range cs.kids {
			if c, ok := (&resolver{}).color(k.kids); ok {
				th.colors[k.name] = c
			}
		}
	}
	if fs := te.child("fontScheme"); fs != nil {
		if v := fs.path("majorFont", "latin").attr("typeface"); v != "" {
			th.major = v
		}
		if v := fs.path("minorFont", "latin").attr("typeface"); v != "" {
			th.minor = v
		}
	}
	if fm := te.child("fmtScheme"); fm != nil {
		th.fills = fm.child("fillStyleLst").kids
		th.bgs = fm.child("bgFillStyleLst").kids
		th.lines = fm.child("lnStyleLst").kids
		th.effs = fm.child("effectStyleLst").kids
	}
	for k, v := range master.child("clrMap").attrs {
		th.clrMap[k] = v
	}
	return th
}

// resolver resolves colors: scheme colors by the theme, phClr by the
// color of a style reference.
type resolver struct {
	th    *theme
	phClr *rgba
}

// color resolves the first color element of a list.
func (r *resolver) color(list []*elem) (rgba, bool) {
	for _, e := range list {
		var c rgba
		ok := true
		switch e.name {
		case "srgbClr":
			c, ok = parseHex(e.attr("val"))
		case "sysClr":
			c, ok = parseHex(e.attr("lastClr"))
			if !ok {
				c, ok = map[string]rgba{"windowText": {0, 0, 0, 1}, "window": {1, 1, 1, 1}}[e.attr("val")]
			}
		case "scrgbClr":
			c = rgba{e.num("r", 0) / 100000, e.num("g", 0) / 100000, e.num("b", 0) / 100000, 1}
		case "hslClr":
			c = hsl(e.num("hue", 0)/60000, e.num("sat", 0)/100000, e.num("lum", 0)/100000)
		case "prstClr":
			c, ok = presetColor(e.attr("val"))
		case "schemeClr":
			c, ok = r.scheme(e.attr("val"))
		default:
			continue
		}
		if !ok {
			return rgba{}, false
		}
		return modify(c, e.kids), true
	}
	return rgba{}, false
}

func (r *resolver) scheme(name string) (rgba, bool) {
	if name == "phClr" {
		if r.phClr != nil {
			return *r.phClr, true
		}
		return rgba{0, 0, 0, 1}, true
	}
	if r.th == nil {
		return rgba{}, false
	}
	if m, ok := r.th.clrMap[name]; ok {
		name = m
	}
	switch name { // defaults without color map
	case "tx1":
		name = "dk1"
	case "bg1":
		name = "lt1"
	case "tx2":
		name = "dk2"
	case "bg2":
		name = "lt2"
	}
	c, ok := r.th.colors[name]
	return c, ok
}

// modify applies the color transformations.
func modify(c rgba, mods []*elem) rgba {
	for _, m := range mods {
		v := m.num("val", 0) / 100000
		switch m.name {
		case "alpha":
			c.a = v
		case "alphaMod":
			c.a *= v
		case "lumMod", "lumOff", "satMod", "satOff":
			h, s, l := toHSL(c)
			switch m.name {
			case "lumMod":
				l *= v
			case "lumOff":
				l += v
			case "satMod":
				s *= v
			case "satOff":
				s += v
			}
			a := c.a
			c = hsl(h, clamp(s), clamp(l))
			c.a = a
		case "tint":
			c.r, c.g, c.b = 1-(1-c.r)*v, 1-(1-c.g)*v, 1-(1-c.b)*v
		case "shade":
			c.r, c.g, c.b = c.r*v, c.g*v, c.b*v
		case "inv":
			c.r, c.g, c.b = 1-c.r, 1-c.g, 1-c.b
		case "gray":
			g := 0.3*c.r + 0.59*c.g + 0.11*c.b
			c.r, c.g, c.b = g, g, g
		}
	}
	return c
}

func clamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func toHSL(c rgba) (float64, float64, float64) {
	mx, mn := math.Max(c.r, math.Max(c.g, c.b)), math.Min(c.r, math.Min(c.g, c.b))
	l := (mx + mn) / 2
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	s := d / (1 - math.Abs(2*l-1))
	var h float64
	switch mx {
	case c.r:
		h = math.Mod((c.g-c.b)/d, 6)
	case c.g:
		h = (c.b-c.r)/d + 2
	default:
		h = (c.r-c.g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, s, l
}

func hsl(h, s, l float64) rgba {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return rgba{r + m, g + m, b + m, 1}
}

// presetColor maps the preset colors of DrawingML (CSS names with the
// prefixes dk, lt and med).
func presetColor(name string) (rgba, bool) {
	n := strings.ToLower(name)
	for p, r := range map[string]string{"dk": "dark", "lt": "light", "med": "medium"} {
		if strings.HasPrefix(n, p) && !strings.HasPrefix(n, r) {
			n = r + n[len(p):]
			break
		}
	}
	if hex, ok := cssColors[n]; ok {
		return parseHex(hex)
	}
	return rgba{}, false
}

// the CSS colors used as preset colors (the most common ones; others are
// reported as unknown)
var cssColors = map[string]string{
	"black": "000000", "white": "ffffff", "red": "ff0000", "green": "008000", "blue": "0000ff", "yellow": "ffff00",
	"cyan": "00ffff", "magenta": "ff00ff", "gray": "808080", "grey": "808080", "orange": "ffa500", "purple": "800080",
	"brown": "a52a2a", "pink": "ffc0cb", "navy": "000080", "teal": "008080", "olive": "808000", "maroon": "800000",
	"lime": "00ff00", "silver": "c0c0c0", "gold": "ffd700", "darkblue": "00008b", "darkred": "8b0000",
	"darkgreen": "006400", "darkgray": "a9a9a9", "lightgray": "d3d3d3", "lightblue": "add8e6", "lightgreen": "90ee90",
	"mediumblue": "0000cd", "darkorange": "ff8c00", "lightyellow": "ffffe0", "steelblue": "4682b4",
}
