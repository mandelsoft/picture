package spec

import (
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/expr"
)

// Length is a length: absolute (a number: px, or with a unit: 2cm, 12pt)
// or relative, a fraction of a base given by the place it is used (for
// example the length of the edge for a corner size, the font size for the
// gap of a text, the farthest point of the outline for the radius of a
// pull). In YAML it is a number, a length with unit, a percentage ("30%")
// or an expression of them (2cm + 30%, min(2cm, 30%)), so it can also be
// passed as parameter of a component and applies at the place it is used.
type Length struct {
	// Value is the absolute length or the fraction of the base (0.3 for
	// 30%); not used for an expression depending on the base.
	Value    float64
	Relative bool
	// x is the value if not a plain number or percentage (a length with
	// unit, an expression depending on the base)
	x expr.Value
}

// Absolute returns an absolute length.
func Absolute(v float64) Length { return Length{Value: v} }

// Percent returns a length relative to the base, in percent.
func Percent(p float64) Length { return Length{Value: p / 100, Relative: true} }

// Apply returns the absolute length for the base length (the value for
// 100%).
func (l Length) Apply(base float64) float64 {
	return applyQuantity(l.x, l.Value, l.Relative, expr.Px(base))
}

// LengthOf returns the absolute length of l for the base length, def if l
// is nil.
func LengthOf(l *Length, def, base float64) float64 {
	if l == nil {
		return def
	}
	return l.Apply(base)
}

// String returns the number, the length with unit, the percentage or the
// expression.
func (l Length) String() string { return quantityString(l.x, l.Value, l.Relative) }

// ParseLength parses a length: a number (10), with unit (2cm), a
// percentage (25%) or an expression of them.
func ParseLength(s string) (Length, error) {
	v, rel, x, err := parseQuantity(s, expr.KindLength, "length", "a number, a length like 2cm or a percentage like 30%")
	return Length{Value: v, Relative: rel, x: x}, err
}

func (l *Length) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.ScalarNode {
		return Errorf(PosOf(n), "a length (a number, a length like 2cm or a percentage like 30%%) expected")
	}
	if isTextValue(n) {
		return Errorf(PosOf(n), "a length expected, found the text %q (val(t) reads a text as value)", n.Value)
	}
	v, err := ParseLength(n.Value)
	if err != nil {
		return Errorf(PosOf(n), "%s", err)
	}
	*l = v
	return nil
}

// MarshalYAML writes the number or the text of the length.
func (l Length) MarshalYAML() (any, error) { return quantityYAML(l.x, l.Value, l.Relative), nil }

// MarshalJSON writes the number or the text of the length (as string).
func (l Length) MarshalJSON() ([]byte, error) { return quantityJSON(l.x, l.Value, l.Relative), nil }

// UnmarshalJSON reads a length.
func (l *Length) UnmarshalJSON(b []byte) error {
	v, err := ParseLength(unquoteJSON(b))
	if err != nil {
		return err
	}
	*l = v
	return nil
}

// Angle is an angle: absolute (a number: degrees, or with a unit: 0.5rad,
// 0.25turn, 45°) or relative, a fraction of a base given by the place it
// is used (default the full circle: 25% is 90 degrees). In YAML it is a
// number, an angle with unit, a percentage or an expression of them.
type Angle struct {
	// Value is the absolute angle in degrees or the fraction of the base.
	Value    float64
	Relative bool
	x        expr.Value
}

// Deg returns an angle in degrees.
func Deg(v float64) Angle { return Angle{Value: v} }

// Apply returns the angle in degrees for the base angle (the value for
// 100%).
func (a Angle) Apply(base float64) float64 {
	return applyQuantity(a.x, a.Value, a.Relative, expr.Degrees(base))
}

// Degrees returns the angle in degrees (relative: of the full circle).
func (a Angle) Degrees() float64 { return a.Apply(360) }

// AngleOf returns the angle of a in degrees (relative: of the full
// circle), def if a is nil.
func AngleOf(a *Angle, def float64) float64 {
	if a == nil {
		return def
	}
	return a.Degrees()
}

// String returns the number, the angle with unit, the percentage or the
// expression.
func (a Angle) String() string { return quantityString(a.x, a.Value, a.Relative) }

// ParseAngle parses an angle: a number (degrees), with unit (0.5rad), a
// percentage (of the base) or an expression of them.
func ParseAngle(s string) (Angle, error) {
	v, rel, x, err := parseQuantity(s, expr.KindAngle, "angle", "a number of degrees, an angle like 0.5rad or a percentage like 25%")
	return Angle{Value: v, Relative: rel, x: x}, err
}

func (a *Angle) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.ScalarNode {
		return Errorf(PosOf(n), "an angle (a number of degrees, an angle like 0.5rad or a percentage like 25%%) expected")
	}
	if isTextValue(n) {
		return Errorf(PosOf(n), "an angle expected, found the text %q (val(t) reads a text as value)", n.Value)
	}
	v, err := ParseAngle(n.Value)
	if err != nil {
		return Errorf(PosOf(n), "%s", err)
	}
	*a = v
	return nil
}

// MarshalYAML writes the number or the text of the angle.
func (a Angle) MarshalYAML() (any, error) { return quantityYAML(a.x, a.Value, a.Relative), nil }

// MarshalJSON writes the number or the text of the angle (as string).
func (a Angle) MarshalJSON() ([]byte, error) { return quantityJSON(a.x, a.Value, a.Relative), nil }

// UnmarshalJSON reads an angle.
func (a *Angle) UnmarshalJSON(b []byte) error {
	v, err := ParseAngle(unquoteJSON(b))
	if err != nil {
		return err
	}
	*a = v
	return nil
}

////////////////////////////////////////////////////////////////////////////////
// common parts of lengths and angles

// parseQuantity parses a value of a kind (length or angle): the absolute
// value or the fraction of the base, and the value of the expression if it
// is no plain number or percentage.
func parseQuantity(s string, kind expr.Kind, what, expected string) (float64, bool, expr.Value, error) {
	t := strings.TrimSpace(s)
	if f, err := strconv.ParseFloat(t, 64); err == nil {
		return f, false, nil, nil
	}
	invalid := fmt.Errorf("invalid %s %q (%s expected)", what, t, expected)
	if t == "" || expr.Check(t) != nil {
		return 0, false, nil, invalid
	}
	v, err := expr.Constant(t)
	if err != nil {
		if strings.Contains(err.Error(), "unknown variable") || strings.Contains(err.Error(), "unknown function") {
			return 0, false, nil, invalid
		}
		return 0, false, nil, fmt.Errorf("invalid %s %q: %w", what, t, err)
	}
	switch q := v.(type) {
	case float64:
		return q, false, nil, nil
	case expr.Quantity:
		switch q.Kind {
		case expr.KindRatio:
			if t == q.String() {
				return q.V, true, nil, nil
			}
			return q.V, true, q, nil
		case kind:
			return q.V, false, q, nil
		}
		return 0, false, nil, fmt.Errorf("invalid %s %q: %s is not allowed here (%s expected)", what, t, article(q.Kind), article(kind))
	case expr.Relative:
		// the kinds do not depend on the value of the base
		if _, err := expr.KindOf(q, kind); err != nil {
			return 0, false, nil, fmt.Errorf("invalid %s %q: %w", what, t, err)
		}
		return 0, true, q, nil
	}
	return 0, false, nil, invalid
}

func article(k expr.Kind) string {
	if k == expr.KindAngle {
		return "an angle"
	}
	return "a " + k.String()
}

func applyQuantity(x expr.Value, v float64, rel bool, base expr.Quantity) float64 {
	if r, ok := x.(expr.Relative); ok {
		// the kinds were checked when parsing
		f, _ := expr.Resolve(r, base)
		return f
	}
	if rel {
		return v * base.V
	}
	return v
}

func quantityString(x expr.Value, v float64, rel bool) string {
	if x != nil {
		s, _ := expr.String(x)
		return s
	}
	if rel {
		return strconv.FormatFloat(v*100, 'f', -1, 64) + "%"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func quantityYAML(x expr.Value, v float64, rel bool) any {
	if x == nil && !rel {
		return v
	}
	return quantityString(x, v, rel)
}

func quantityJSON(x expr.Value, v float64, rel bool) []byte {
	s := quantityString(x, v, rel)
	if x == nil && !rel {
		return []byte(s)
	}
	return []byte(strconv.Quote(s))
}

func unquoteJSON(b []byte) string {
	s := string(b)
	if u, err := strconv.Unquote(s); err == nil {
		s = u
	}
	return s
}
