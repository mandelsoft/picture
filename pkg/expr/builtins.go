package expr

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/color"
)

type builtin struct {
	min, max int // number of arguments, max -1: any
	fn       func(args []Value) (Value, error)
	doc      string
}

var builtins map[string]builtin

// Builtins returns the names of the built-in functions.
func Builtins() []string {
	var names []string
	for n := range builtins {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Numeric returns the built-in function name if it maps numbers to a
// number, for use in other expression languages (point expressions).
func Numeric(name string) (func(args []float64) (float64, error), bool) {
	b, ok := builtins[name]
	if !ok || !numericNames[name] {
		return nil, false
	}
	return func(args []float64) (float64, error) {
		if len(args) < b.min || (b.max >= 0 && len(args) > b.max) {
			return 0, fmt.Errorf("%s: invalid number of arguments (%d)", name, len(args))
		}
		var vals []Value
		for _, a := range args {
			vals = append(vals, a)
		}
		v, err := b.fn(vals)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", name, err)
		}
		return Number(v)
	}, true
}

var numericNames = map[string]bool{}

const deg = math.Pi / 180

func num1(f func(float64) float64) func([]Value) (Value, error) {
	return func(args []Value) (Value, error) {
		x, err := Number(args[0])
		if err != nil {
			return nil, err
		}
		return f(x), nil
	}
}

func nums(args []Value) ([]float64, error) {
	var res []float64
	for _, a := range args {
		if l, ok := a.([]Value); ok {
			sub, err := nums(l)
			if err != nil {
				return nil, err
			}
			res = append(res, sub...)
			continue
		}
		f, err := Number(a)
		if err != nil {
			return nil, err
		}
		res = append(res, f)
	}
	return res, nil
}

func colorArg(v Value) (color.Color, error) {
	c, err := ColorOf(v)
	return c.Color, err
}

func colorValue(c color.Color) Value {
	return Color{Color: c}
}

func mixColors(a, b color.Color, t float64) color.Color {
	t = math.Max(0, math.Min(1, t))
	m := func(x, y uint8) uint8 { return uint8(math.Round(float64(x)*(1-t) + float64(y)*t)) }
	return color.Color{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: a.A*(1-t) + b.A*t}
}

func hsl(h, s, l float64) color.Color {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g = c, x
	case h < 120:
		r, g = x, c
	case h < 180:
		g, b = c, x
	case h < 240:
		g, b = x, c
	case h < 300:
		r, b = x, c
	default:
		r, b = c, x
	}
	v := func(f float64) uint8 { return uint8(math.Round(math.Max(0, math.Min(1, f+m)) * 255)) }
	return color.Color{R: v(r), G: v(g), B: v(b), A: 1}
}

func format(args []Value) (Value, error) {
	f, err := String(args[0])
	if err != nil {
		return nil, err
	}
	var out []any
	ai := 1
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			continue
		}
		j := i + 1
		for j < len(f) && strings.ContainsRune("+-# 0123456789.", rune(f[j])) {
			j++
		}
		if j >= len(f) {
			break
		}
		verb := f[j]
		i = j
		if verb == '%' {
			continue
		}
		if ai >= len(args) {
			return nil, fmt.Errorf("missing argument for %%%c", verb)
		}
		a := args[ai]
		ai++
		switch verb {
		case 'd', 'x', 'X', 'o', 'c', 'b':
			n, err := Number(a)
			if err != nil {
				return nil, err
			}
			out = append(out, int64(math.Round(n)))
		case 'f', 'g', 'e', 'G', 'E':
			n, err := Number(a)
			if err != nil {
				return nil, err
			}
			out = append(out, n)
		default:
			s, err := String(a)
			if err != nil {
				return nil, err
			}
			out = append(out, s)
		}
	}
	if ai < len(args) {
		return nil, fmt.Errorf("too many arguments")
	}
	return fmt.Sprintf(f, out...), nil
}

func init() {
	numeric := map[string]builtin{
		"sin":   {1, 1, num1(func(x float64) float64 { return math.Sin(x * deg) }), "sine (degrees)"},
		"cos":   {1, 1, num1(func(x float64) float64 { return math.Cos(x * deg) }), "cosine (degrees)"},
		"tan":   {1, 1, num1(func(x float64) float64 { return math.Tan(x * deg) }), "tangent (degrees)"},
		"asin":  {1, 1, num1(func(x float64) float64 { return math.Asin(x) / deg }), "arc sine in degrees"},
		"acos":  {1, 1, num1(func(x float64) float64 { return math.Acos(x) / deg }), "arc cosine in degrees"},
		"atan":  {1, 1, num1(func(x float64) float64 { return math.Atan(x) / deg }), "arc tangent in degrees"},
		"sqrt":  {1, 1, num1(math.Sqrt), "square root"},
		"exp":   {1, 1, num1(math.Exp), "e^x"},
		"log":   {1, 1, num1(math.Log), "natural logarithm"},
		"abs":   {1, 1, num1(math.Abs), "absolute value"},
		"floor": {1, 1, num1(math.Floor), "round down"},
		"ceil":  {1, 1, num1(math.Ceil), "round up"},
		"atan2": {2, 2, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil {
				return nil, err
			}
			return math.Atan2(f[0], f[1]) / deg, nil
		}, "angle of (x, y) in degrees: atan2(y, x)"},
		"pow": {2, 2, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil {
				return nil, err
			}
			return math.Pow(f[0], f[1]), nil
		}, "power"},
		"hypot": {2, 2, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil {
				return nil, err
			}
			return math.Hypot(f[0], f[1]), nil
		}, "sqrt(x*x + y*y)"},
		"mod": {2, 2, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil {
				return nil, err
			}
			if f[1] == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			r := math.Mod(f[0], f[1])
			if r != 0 && (r < 0) != (f[1] < 0) {
				r += f[1]
			}
			return r, nil
		}, "remainder (sign of the divisor)"},
		"round": {1, 2, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil {
				return nil, err
			}
			if len(f) == 1 {
				return math.Round(f[0]), nil
			}
			p := math.Pow(10, math.Round(f[1]))
			return math.Round(f[0]*p) / p, nil
		}, "round(x) or round(x, digits)"},
		"min": {1, -1, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil || len(f) == 0 {
				return nil, fmt.Errorf("numbers expected")
			}
			m := f[0]
			for _, v := range f[1:] {
				m = math.Min(m, v)
			}
			return m, nil
		}, "minimum of numbers or lists"},
		"max": {1, -1, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil || len(f) == 0 {
				return nil, fmt.Errorf("numbers expected")
			}
			m := f[0]
			for _, v := range f[1:] {
				m = math.Max(m, v)
			}
			return m, nil
		}, "maximum of numbers or lists"},
		"clamp": {3, 3, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil {
				return nil, err
			}
			return math.Max(f[1], math.Min(f[2], f[0])), nil
		}, "clamp(x, min, max)"},
	}
	builtins = map[string]builtin{
		"str": {1, 1, func(a []Value) (Value, error) { return String(a[0]) }, "text representation"},
		"error": {1, 1, func(a []Value) (Value, error) {
			s, err := String(a[0])
			if err != nil {
				return nil, err
			}
			return nil, errors.New(s)
		}, "reports an error, for example for invalid parameters"},
		"type": {1, 1, func(a []Value) (Value, error) { return TypeName(a[0]), nil }, "type of a value: null, number, string, bool, list, mapping, color"},
		"num":  {1, 1, func(a []Value) (Value, error) { return Number(a[0]) }, "number from text"},
		"has": {2, 2, func(a []Value) (Value, error) {
			m, ok := a[0].(*yaml.Node)
			if !ok || m.Kind != yaml.MappingNode {
				return false, nil
			}
			k, err := String(a[1])
			if err != nil {
				return nil, err
			}
			for i := 0; i+1 < len(m.Content); i += 2 {
				if m.Content[i].Value == k {
					return true, nil
				}
			}
			return false, nil
		}, "has(m, key): whether the mapping m has the field key"},
		"with": {3, 3, func(a []Value) (Value, error) {
			m, ok := a[0].(*yaml.Node)
			if a[0] == nil {
				m, ok = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}, true
			}
			if !ok || m.Kind != yaml.MappingNode {
				return nil, fmt.Errorf("mapping expected, found %s", TypeName(a[0]))
			}
			k, err := String(a[1])
			if err != nil {
				return nil, err
			}
			c := *m
			c.Content = nil
			found := false
			for i := 0; i+1 < len(m.Content); i += 2 {
				v := m.Content[i+1]
				if m.Content[i].Value == k {
					v, found = ToNode(a[2]), true
				}
				c.Content = append(c.Content, m.Content[i], v)
			}
			if !found {
				c.Content = append(c.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, ToNode(a[2]))
			}
			return &c, nil
		}, "with(m, key, value): the mapping m with the field key set to value"},
		"len": {1, 1, func(a []Value) (Value, error) {
			if s, ok := a[0].(string); ok {
				return float64(len([]rune(s))), nil
			}
			l, err := List(a[0])
			if err != nil {
				return nil, err
			}
			return float64(len(l)), nil
		}, "length of a text or list"},
		"upper": {1, 1, func(a []Value) (Value, error) {
			s, err := String(a[0])
			return strings.ToUpper(s), err
		}, "upper case"},
		"lower": {1, 1, func(a []Value) (Value, error) {
			s, err := String(a[0])
			return strings.ToLower(s), err
		}, "lower case"},
		"trim": {1, 1, func(a []Value) (Value, error) {
			s, err := String(a[0])
			return strings.TrimSpace(s), err
		}, "remove surrounding spaces"},
		"substr": {2, 3, func(a []Value) (Value, error) {
			s, err := String(a[0])
			if err != nil {
				return nil, err
			}
			f, err := nums(a[1:])
			if err != nil {
				return nil, err
			}
			r := []rune(s)
			start := int(math.Max(0, math.Min(float64(len(r)), f[0])))
			end := len(r)
			if len(f) > 1 {
				end = int(math.Max(float64(start), math.Min(float64(len(r)), f[0]+f[1])))
			}
			return string(r[start:end]), nil
		}, "substr(text, start[, length])"},
		"replace": {3, 3, func(a []Value) (Value, error) {
			var s [3]string
			for i := range s {
				v, err := String(a[i])
				if err != nil {
					return nil, err
				}
				s[i] = v
			}
			return strings.ReplaceAll(s[0], s[1], s[2]), nil
		}, "replace(text, old, new)"},
		"format": {1, -1, format, "printf like formatting: format('%d disks', n)"},
		"join": {1, 2, func(a []Value) (Value, error) {
			l, err := List(a[0])
			if err != nil {
				return nil, err
			}
			sep := ""
			if len(a) > 1 {
				if sep, err = String(a[1]); err != nil {
					return nil, err
				}
			}
			var parts []string
			for _, e := range l {
				s, err := String(e)
				if err != nil {
					return nil, err
				}
				parts = append(parts, s)
			}
			return strings.Join(parts, sep), nil
		}, "join(list[, separator])"},
		"split": {2, 2, func(a []Value) (Value, error) {
			s, err := String(a[0])
			if err != nil {
				return nil, err
			}
			sep, err := String(a[1])
			if err != nil {
				return nil, err
			}
			res := []Value{}
			for _, p := range strings.Split(s, sep) {
				res = append(res, p)
			}
			return res, nil
		}, "split(text, separator)"},
		"range": {1, 3, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil {
				return nil, err
			}
			from, to, step := 0.0, f[0], 1.0
			if len(f) > 1 {
				from, to = f[0], f[1]
			}
			if len(f) > 2 {
				step = f[2]
			}
			if step == 0 || (to-from)/step > 10000 {
				return nil, fmt.Errorf("invalid step")
			}
			res := []Value{}
			for x := from; (step > 0 && x < to-1e-9) || (step < 0 && x > to+1e-9); x += step {
				res = append(res, x)
			}
			return res, nil
		}, "range(n): 0..n-1, range(from, to[, step]): to excluded"},
		"mix": {2, 3, func(a []Value) (Value, error) {
			c1, err := colorArg(a[0])
			if err != nil {
				return nil, err
			}
			c2, err := colorArg(a[1])
			if err != nil {
				return nil, err
			}
			t := 0.5
			if len(a) > 2 {
				if t, err = Number(a[2]); err != nil {
					return nil, err
				}
			}
			return colorValue(mixColors(c1, c2, t)), nil
		}, "mix(color1, color2[, fraction of color2])"},
		"lighten": {2, 2, func(a []Value) (Value, error) {
			c, err := colorArg(a[0])
			if err != nil {
				return nil, err
			}
			t, err := Number(a[1])
			if err != nil {
				return nil, err
			}
			return colorValue(mixColors(c, color.Color{R: 255, G: 255, B: 255, A: c.A}, t)), nil
		}, "lighten(color, fraction): mix with white"},
		"darken": {2, 2, func(a []Value) (Value, error) {
			c, err := colorArg(a[0])
			if err != nil {
				return nil, err
			}
			t, err := Number(a[1])
			if err != nil {
				return nil, err
			}
			return colorValue(mixColors(c, color.Color{A: c.A}, t)), nil
		}, "darken(color, fraction): mix with black"},
		"alpha": {2, 2, func(a []Value) (Value, error) {
			c, err := colorArg(a[0])
			if err != nil {
				return nil, err
			}
			t, err := Number(a[1])
			if err != nil {
				return nil, err
			}
			c.A = math.Max(0, math.Min(1, t))
			return colorValue(c), nil
		}, "alpha(color, opacity)"},
		"rgb": {3, 4, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil {
				return nil, err
			}
			v := func(x float64) uint8 { return uint8(math.Max(0, math.Min(255, math.Round(x)))) }
			c := color.Color{R: v(f[0]), G: v(f[1]), B: v(f[2]), A: 1}
			if len(f) > 3 {
				c.A = math.Max(0, math.Min(1, f[3]))
			}
			return colorValue(c), nil
		}, "rgb(r, g, b[, alpha]): components 0..255"},
		"hsl": {3, 4, func(a []Value) (Value, error) {
			f, err := nums(a)
			if err != nil {
				return nil, err
			}
			c := hsl(f[0], f[1], f[2])
			if len(f) > 3 {
				c.A = math.Max(0, math.Min(1, f[3]))
			}
			return colorValue(c), nil
		}, "hsl(hue in degrees, saturation, lightness[, alpha]): for example hsl(200, 60%, 50%)"},
	}
	for n, b := range numeric {
		builtins[n] = b
		numericNames[n] = true
	}
}

// Doc returns the description of a built-in function.
func Doc(name string) string { return builtins[name].doc }

// IsNumeric reports whether a built-in function maps numbers to a number
// (usable in point expressions).
func IsNumeric(name string) bool { return numericNames[name] }
