package formula

import (
	"testing"
)

type mono struct{}

func (mono) Width(s string, v Variant, size float64) float64 {
	return float64(len([]rune(s))) * 0.5 * size
}

func TestParse(t *testing.T) {
	for _, s := range []string{
		`x = frac{-b pm sqrt{b^2 - 4ac}}{2a}`,
		`sum_{i=1}^n i = frac{n(n+1)}{2}`,
		`alpha + beta = pi`, `f(x) = sin x`, `v = "Weg" / "Zeit"`,
		`\frac{a}{b} \cdot \sqrt[3]{x}`, `left( frac{a}{b} right)^2`,
		`pmatrix{a & b; c & d}`, `f(x) = cases{1 & x >= 0; 0 & "sonst"}`,
		`hat{x} + vec{v} + bar{z} + dot{q} + tilde{n}`, `mathbb{R}^n`, `e^{i pi} + 1 = 0`,
		`int_0^infty e^{-x^2} dx = frac{sqrt{pi}}{2}`, `lim_{n -> infty} (1 + 1/n)^n = e`, `x'' + f'(x)`,
	} {
		n, err := Parse(s)
		if err != nil {
			t.Fatalf("%s: %s", s, err)
		}
		b := Layout(n, 20, mono{}, nil)
		if b.W <= 0 || b.Asc <= 0 {
			t.Fatalf("%s: empty box %+v", s, b)
		}
	}
	for _, s := range []string{`frac{a}`, `x^`, `\foo`, `left( x`, `"abc`, `x^1^2`} {
		if _, err := Parse(s); err == nil {
			t.Fatalf("%s: error expected", s)
		}
	}
}
