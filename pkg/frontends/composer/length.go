package composer

import "github.com/mandelsoft/picture/pkg/spec"

// Percent returns a length (spec.Length) relative to the reference of the
// place it is used, in percent: Percent(30) is "30%". The reference is,
// for example, the font size for the gap of a text, the height of the
// element for the gap of a warp, the farthest point of the outline for the
// radius of a pull and the length of the edge for a corner size. A length
// can be given wherever one is accepted (TextSpec.Gap, the gap of a warp,
// the radius of a pull, ...), also as value of a parameter of a
// component, and applies at the place it is used.
func Percent(p float64) spec.Length { return spec.Percent(p) }

// Absolute returns an absolute length (spec.Length, in the units of the
// description).
func Absolute(v float64) spec.Length { return spec.Absolute(v) }

// Len returns the length (spec.Length) of a text: a number, a length with
// unit (2cm, 12pt), a percentage or an expression of them (2cm + 30%,
// min(2cm, 30%)). It panics for an invalid text.
func Len(src string) spec.Length {
	l, err := spec.ParseLength(src)
	if err != nil {
		panic(err)
	}
	return l
}

// Deg returns an angle (spec.Angle) in degrees.
func Deg(v float64) spec.Angle { return spec.Deg(v) }

// Ang returns the angle (spec.Angle) of a text: a number of degrees, an
// angle with unit (0.5rad, 0.25turn, 45°), a percentage (of the full
// circle) or an expression of them. It panics for an invalid text.
func Ang(src string) spec.Angle {
	a, err := spec.ParseAngle(src)
	if err != nil {
		panic(err)
	}
	return a
}
