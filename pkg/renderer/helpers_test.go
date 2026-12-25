package renderer

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"

	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// layoutOf parses and lays out a description.
func layoutOf(src string) *layout {
	doc := MustWithOffset(1, R(spec.Parse([]byte(src))))
	l := MustWithOffset(1, R(newLayout(doc)))
	return l
}

// renderString renders a description to SVG.
func renderString(src string) string {
	svg := MustWithOffset(1, R(renderYAML([]byte(src))))
	ExpectWithOffset(1, wellFormed(svg)).To(Succeed())
	return string(svg)
}

// renderError renders a description that must fail.
func renderError(src string) error {
	_, err := renderYAML([]byte(src))
	ExpectWithOffset(1, err).To(HaveOccurred())
	return err
}

func near(a, b geom.Vec) bool { return a.Dist(b) < 1e-6 }

// BeNear matches a vector near the expected one (distance below 1e-6, or
// the given tolerance).
func BeNear(exp geom.Vec, tolerance ...float64) types.GomegaMatcher {
	tol := 1e-6
	if len(tolerance) > 0 {
		tol = tolerance[0]
	}
	return WithTransform(func(v geom.Vec) float64 { return v.Dist(exp) }, BeNumerically("<", tol))
}

// user returns a node anchor in user coordinates (y axis up).
func user(l *layout, name, anchor string) geom.Vec {
	p := MustWithOffset(1, R(l.root.byName[name].anchor(anchor)))
	return geom.Vec{X: p.X, Y: -p.Y}
}

// wellFormed checks that the SVG is well formed XML.
func wellFormed(svg []byte) error {
	d := xml.NewDecoder(bytes.NewReader(svg))
	for {
		_, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// mustPoint parses a point expression.
func mustPoint(s string) *spec.Point {
	p := MustWithOffset(1, R(spec.ParsePoint(s)))
	return p
}

// pointOf evaluates a point expression in user coordinates (y axis up).
func pointOf(l *layout, src string) geom.Vec {
	p := MustWithOffset(1, R(l.root.eval(mustPoint(src), nil)))
	return geom.Vec{X: p.X, Y: -p.Y}
}

// labelsOf returns the laid out texts of a node (scope coordinates).
func labelsOf(n *node) []*label {
	lbs := MustWithOffset(1, R(n.labels(geom.Identity(), true)))
	return lbs
}

// axisParallel reports whether all edges of a closed polygon are axis
// parallel.
func axisParallel(pts []geom.Vec) bool {
	for i := range pts {
		q := pts[(i+1)%len(pts)]
		if math.Abs(pts[i].X-q.X) > 1e-6 && math.Abs(pts[i].Y-q.Y) > 1e-6 {
			return false
		}
	}
	return true
}

// renderYAML parses a YAML description and renders it.
func renderYAML(data []byte, opts ...Options) ([]byte, error) {
	doc, err := spec.Parse(data)
	if err != nil {
		return nil, err
	}
	return Render(doc, opts...)
}
