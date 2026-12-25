package expr

import (
	"fmt"
	"math"

	"github.com/mandelsoft/picture/pkg/color"
)

// Color is the color type of expressions: named colors (red), the results
// of the color functions (rgb, hsl, mix, lighten, darken, alpha, color).
// As text, a named color is its name, other colors are #rrggbb or
// #rrggbbaa (with alpha).
type Color struct {
	color.Color
	// Name is the name of a named color.
	Name string
}

// String returns the text of a color.
func (c Color) String() string {
	switch {
	case c.Name != "":
		return c.Name
	case c.None:
		return "none"
	case c.A < 1:
		return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, uint8(math.Round(c.A*255)))
	}
	return c.Hex()
}

// Equal compares the color values (not the names).
func (c Color) Equal(o Color) bool {
	if c.None || o.None {
		return c.None == o.None
	}
	return c.R == o.R && c.G == o.G && c.B == o.B && math.Abs(c.A-o.A) < 1e-9
}

// field returns a component of a color: r, g, b (0..255), alpha (0..1) or
// hex (the text #rrggbb[aa]).
func (c Color) field(name string) (Value, error) {
	switch name {
	case "r":
		return float64(c.R), nil
	case "g":
		return float64(c.G), nil
	case "b":
		return float64(c.B), nil
	case "alpha":
		return c.A, nil
	case "hex":
		return Color{Color: c.Color}.String(), nil
	}
	return nil, fmt.Errorf("a color has no field %s (r, g, b, alpha, hex)", name)
}

// ColorOf converts a value to a color: colors and texts of colors (names,
// #hex, rgb(...)).
func ColorOf(v Value) (Color, error) {
	switch v := v.(type) {
	case Color:
		return v, nil
	case string:
		c, err := color.Parse(v)
		if err != nil {
			return Color{}, err
		}
		if color.IsNamed(v) || v == "none" || v == "transparent" {
			return Color{Color: c, Name: v}, nil
		}
		return Color{Color: c}, nil
	}
	return Color{}, fmt.Errorf("color expected, found %s", TypeName(v))
}

// namedColor returns the color value of a name, if it is a color.
func namedColor(name string) (Color, bool) {
	if !color.IsNamed(name) && name != "none" && name != "transparent" {
		return Color{}, false
	}
	c, err := color.Parse(name)
	if err != nil {
		return Color{}, false
	}
	return Color{Color: c, Name: name}, true
}
