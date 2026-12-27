package expr

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Kind is the kind of a numeric value.
type Kind int

const (
	// KindNumber is a plain number, it fits everywhere (in the unit of
	// the place it is used: px for lengths, degrees for angles).
	KindNumber Kind = iota
	// KindRatio is a fraction (30%): of the base of the place it is used.
	KindRatio
	// KindLength is a length in px (the unit of the picture).
	KindLength
	// KindAngle is an angle in degrees.
	KindAngle
)

func (k Kind) String() string {
	switch k {
	case KindRatio:
		return "ratio"
	case KindLength:
		return "length"
	case KindAngle:
		return "angle"
	}
	return "number"
}

func (k Kind) article() string {
	if k == KindAngle {
		return "an angle"
	}
	return "a " + k.String()
}

// Quantity is a ratio, a length or an angle. V is the fraction (ratio),
// the length in px or the angle in degrees; Unit is the unit it is shown
// in (for example cm).
type Quantity struct {
	Kind Kind
	V    float64
	Unit string
}

type unit struct {
	kind Kind
	f    float64 // the value of 1 unit in px or degrees
}

// units are the units of lengths (px: the unit of the picture, 96 per
// inch) and angles (degrees).
var units = map[string]unit{
	"px": {KindLength, 1}, "pt": {KindLength, 96.0 / 72}, "pc": {KindLength, 16},
	"mm": {KindLength, 96 / 25.4}, "cm": {KindLength, 96 / 2.54}, "in": {KindLength, 96},
	"deg": {KindAngle, 1}, "°": {KindAngle, 1}, "rad": {KindAngle, 180 / math.Pi}, "turn": {KindAngle, 360},
}

// Units returns the names of the units of a kind.
func Units(k Kind) []string {
	order := []string{"px", "pt", "pc", "mm", "cm", "in", "deg", "°", "rad", "turn"}
	var res []string
	for _, u := range order {
		if units[u].kind == k {
			res = append(res, u)
		}
	}
	return res
}

func unitNames() string {
	return "%, " + strings.Join(Units(KindLength), ", ") + ", " + strings.Join(Units(KindAngle), ", ")
}

// Ratio returns the ratio of the fraction f (0.3 for 30%).
func Ratio(f float64) Quantity { return Quantity{Kind: KindRatio, V: f, Unit: "%"} }

// Px returns the length v in px.
func Px(v float64) Quantity { return Quantity{Kind: KindLength, V: v, Unit: "px"} }

// Degrees returns the angle v in degrees.
func Degrees(v float64) Quantity { return Quantity{Kind: KindAngle, V: v, Unit: "deg"} }

// In returns the quantity of v given in a unit (cm, deg, %, ...).
func In(v float64, u string) (Quantity, error) {
	if u == "%" {
		return Ratio(v / 100), nil
	}
	d, ok := units[u]
	if !ok {
		return Quantity{}, fmt.Errorf("unknown unit %q", u)
	}
	return Quantity{Kind: d.kind, V: v * d.f, Unit: u}, nil
}

// String shows the quantity in its unit (30%, 2cm, 45deg).
func (q Quantity) String() string {
	switch q.Kind {
	case KindRatio:
		return FormatNumber(q.V*100) + "%"
	case KindLength, KindAngle:
		u := q.Unit
		d, ok := units[u]
		if !ok || d.kind != q.Kind {
			u, d = "px", units["px"]
			if q.Kind == KindAngle {
				u, d = "deg", units["deg"]
			}
		}
		return FormatNumber(q.V/d.f) + u
	}
	return FormatNumber(q.V)
}

// in returns the value in its unit (2 for 2cm).
func (q Quantity) in() float64 {
	if q.Kind == KindRatio {
		return q.V * 100
	}
	if d, ok := units[q.Unit]; ok && d.kind == q.Kind {
		return q.V / d.f
	}
	return q.V
}

// with returns a quantity of the kind and unit of q with the value given
// in its unit.
func (q Quantity) with(v float64) Quantity {
	r := q
	switch {
	case q.Kind == KindRatio:
		r.V = v / 100
	default:
		if d, ok := units[q.Unit]; ok && d.kind == q.Kind {
			r.V = v * d.f
		} else {
			r.V = v
		}
	}
	return r
}

// ParseQuantity parses a number with a unit or percent sign (2cm, 30%,
// 45deg) as written in an expression.
func ParseQuantity(s string) (Quantity, bool) {
	t := strings.TrimSpace(s)
	i := len(t)
	for i > 0 && !(isDigit(t[i-1]) || t[i-1] == '.') {
		i--
	}
	if i == 0 || i == len(t) {
		return Quantity{}, false
	}
	v, err := strconv.ParseFloat(t[:i], 64)
	if err != nil {
		return Quantity{}, false
	}
	q, err := In(v, t[i:])
	return q, err == nil
}

func (q Quantity) value() Value { return q }
