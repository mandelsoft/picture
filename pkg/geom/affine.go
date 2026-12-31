package geom

import "fmt"

// Affine is an affine map: (x, y) -> (A x + C y + E, B x + D y + F), the
// order of the SVG matrix.
type Affine struct{ A, B, C, D, E, F float64 }

// Apply maps a point.
func (m Affine) Apply(p Vec) Vec {
	return Vec{X: m.A*p.X + m.C*p.Y + m.E, Y: m.B*p.X + m.D*p.Y + m.F}
}

// SVG returns the map as SVG transform.
func (m Affine) SVG() string {
	return fmt.Sprintf("matrix(%g %g %g %g %g %g)", m.A, m.B, m.C, m.D, m.E, m.F)
}

// FitAffine returns the affine map from src to dst with the least squares
// of the distances, false if the points do not span an area.
func FitAffine(src, dst []Vec) (Affine, bool) {
	// normal equations for (a, c, e) and (b, d, f) with rows (x, y, 1)
	var sxx, sxy, sx, syy, sy, n float64
	var tx, ty [3]float64
	for i, p := range src {
		q := dst[i]
		sxx += p.X * p.X
		sxy += p.X * p.Y
		sx += p.X
		syy += p.Y * p.Y
		sy += p.Y
		n++
		tx[0] += p.X * q.X
		tx[1] += p.Y * q.X
		tx[2] += q.X
		ty[0] += p.X * q.Y
		ty[1] += p.Y * q.Y
		ty[2] += q.Y
	}
	m := [3][3]float64{{sxx, sxy, sx}, {sxy, syy, sy}, {sx, sy, n}}
	det := m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) - m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) + m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])
	if det > -1e-12 && det < 1e-12 {
		return Affine{}, false
	}
	solve := func(t [3]float64) [3]float64 {
		var r [3]float64
		for k := 0; k < 3; k++ {
			c := m
			for i := 0; i < 3; i++ {
				c[i][k] = t[i]
			}
			r[k] = (c[0][0]*(c[1][1]*c[2][2]-c[1][2]*c[2][1]) - c[0][1]*(c[1][0]*c[2][2]-c[1][2]*c[2][0]) + c[0][2]*(c[1][0]*c[2][1]-c[1][1]*c[2][0])) / det
		}
		return r
	}
	x, y := solve(tx), solve(ty)
	return Affine{A: x[0], C: x[1], E: x[2], B: y[0], D: y[1], F: y[2]}, true
}

// IdentityAffine returns the identity map.
func IdentityAffine() Affine { return Affine{A: 1, D: 1} }

// Compose returns the map applying o first, then m.
func (m Affine) Compose(o Affine) Affine {
	return Affine{
		A: m.A*o.A + m.C*o.B,
		B: m.B*o.A + m.D*o.B,
		C: m.A*o.C + m.C*o.D,
		D: m.B*o.C + m.D*o.D,
		E: m.A*o.E + m.C*o.F + m.E,
		F: m.B*o.E + m.D*o.F + m.F,
	}
}
