package geom

import "strings"

// Xform is a similarity transformation: p -> T + Rotate(S*p, Rot).
type Xform struct {
	T   Vec
	Rot float64
	S   float64
}

// Identity returns the identity transformation.
func Identity() Xform { return Xform{S: 1} }

// Apply transforms a point.
func (x Xform) Apply(p Vec) Vec { return x.T.Add(p.Mul(x.S).Rotate(x.Rot)) }

// Inverse returns the inverse transformation.
func (x Xform) Inverse() Xform {
	return Xform{T: x.T.Rotate(-x.Rot).Mul(-1 / x.S), Rot: -x.Rot, S: 1 / x.S}
}

// Invert applies the inverse transformation.
func (x Xform) Invert(p Vec) Vec { return p.Sub(x.T).Rotate(-x.Rot).Mul(1 / x.S) }

// Compose returns the transformation applying in first and then x.
func (x Xform) Compose(in Xform) Xform {
	return Xform{T: x.Apply(in.T), Rot: x.Rot + in.Rot, S: x.S * in.S}
}

// SVG returns the transformation as SVG transform list (empty for identity).
func (x Xform) SVG() string {
	var parts []string
	if !x.T.IsZero() {
		parts = append(parts, "translate("+Num(x.T.X)+" "+Num(x.T.Y)+")")
	}
	if Num(x.Rot) != "0" {
		parts = append(parts, "rotate("+Num(-x.Rot)+")")
	}
	if x.S != 1 {
		parts = append(parts, "scale("+Num(x.S)+")")
	}
	return strings.Join(parts, " ")
}
