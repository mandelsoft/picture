package renderer

import (
	"fmt"
	"math"
	"math/rand"
	"strings"

	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// waver makes outlines and lines wavy (the wave of a stroke).
type waver struct {
	form      string       // sine, zigzag, scallop, stamp
	amp       *spec.Length // the largest height (relative: of the wavelength)
	length    *spec.Length // the wavelength (relative: of the run)
	lo, hi    *spec.Length // the interval of the heights (relative: of amp)
	variation float64      // the variation of the heights (without interval)
	spacing   float64      // the variation of the wave lengths
	seed      int64
	sketch    bool
	// bias moves the wave of an outline to its inside (-1, the tips on
	// the outline: align inner) or outside (1: align outer)
	bias float64
}

// waveOf returns the waver of a stroke, nil without wave.
func waveOf(s *spec.Stroke) (*waver, error) {
	if s == nil || s.Wave == nil || !s.Wave.Enabled {
		return nil, nil
	}
	w := s.Wave
	r := &waver{form: strings.ToLower(w.Form), amp: w.Amplitude, length: w.Length, seed: 1}
	switch r.form {
	case "", "sine", "wave":
		r.form = "sine"
	case "jagged":
		r.form = "zigzag"
	case "perforation":
		r.form = "stamp"
	case "zigzag", "scallop", "stamp":
	default:
		return nil, fmt.Errorf("wave: unknown form %q (sine, zigzag, scallop or stamp)", w.Form)
	}
	if h := w.Heights; h != nil {
		switch {
		case h.Min != nil:
			r.lo, r.hi = h.Min, h.Max
		case h.Variation != nil:
			r.variation = h.Variation.Apply(1)
			if r.variation < 0 || r.variation > 1 {
				return nil, fmt.Errorf("wave: heights: a variation between 0 and 100%% expected")
			}
		}
	}
	r.spacing = spec.LengthOf(w.Spacing, 0, 1)
	if r.spacing < 0 || r.spacing >= 1 {
		return nil, fmt.Errorf("wave: spacing: a variation between 0 and 100%% (excluded) expected")
	}
	if w.Seed != nil {
		r.seed = int64(*w.Seed)
	}
	r.sketch = w.Sketch != nil && *w.Sketch
	return r, nil
}

// sizes returns the wavelength and the amplitude for a run of the length.
func (w *waver) sizes(run float64) (length, amp float64) {
	length = spec.LengthOf(w.length, 14, run)
	def := 3.0
	if w.form == "stamp" {
		// the bites of a stamp: their radius, 30% of the period
		def = 0.3 * length
	}
	amp = spec.LengthOf(w.amp, def, length)
	return math.Max(length, 1), math.Max(amp, 0)
}

// heightRange returns the interval of the heights for the amplitude.
func (w *waver) heightRange(amp float64) (float64, float64) {
	if w.lo != nil {
		lo, hi := w.lo.Apply(amp), w.hi.Apply(amp)
		if lo > hi {
			lo, hi = hi, lo
		}
		return math.Max(lo, 0), math.Max(hi, 0)
	}
	return amp * (1 - w.variation), amp
}

// path returns the wavy path: each subpath made wavy. Outlines (outline
// true) wave outwards for scallops; lines fade out at their ends.
func (w *waver) path(p *geom.Path, outline bool, salt int64) *geom.Path {
	if p == nil {
		return nil
	}
	parts, closed := p.Parts()
	rnd := rand.New(rand.NewSource(w.seed*7919 + salt))
	if len(parts) == 1 {
		return geom.Polygon(w.part(parts[0], closed[0], outline, rnd), closed[0], nil)
	}
	r := &geom.Path{}
	for i, pts := range parts {
		r.Append(geom.Polygon(w.part(pts, closed[i], outline, rnd), closed[i], nil))
	}
	r.Closed = p.Closed
	return r
}

// line returns the wavy points of a line.
func (w *waver) line(pts []geom.Vec, salt int64) []geom.Vec {
	rnd := rand.New(rand.NewSource(w.seed*7919 + salt))
	return w.part(pts, false, false, rnd)
}

// part makes a polyline wavy. The waves end at the corners (turns of more
// than 30°), so corners stay corners; a closed outline without corners
// gets a whole number of waves.
func (w *waver) part(pts []geom.Vec, closed, outline bool, rnd *rand.Rand) []geom.Vec {
	pts = dedup(pts, closed)
	n := len(pts)
	if n < 2 {
		return pts
	}
	// the corners: the ends of the runs
	var corners []int
	for i := 0; i < n; i++ {
		if !closed && (i == 0 || i == n-1) {
			corners = append(corners, i)
			continue
		}
		if !closed && (i == 0 || i == n-1) || n < 3 {
			continue
		}
		a, b, c := pts[(i-1+n)%n], pts[i], pts[(i+1)%n]
		u, v := b.Sub(a), c.Sub(b)
		if u.Len() < 1e-9 || v.Len() < 1e-9 {
			continue
		}
		cos := (u.X*v.X + u.Y*v.Y) / (u.Len() * v.Len())
		if cos < math.Cos(30*math.Pi/180) {
			corners = append(corners, i)
		}
	}
	sign := 1.0
	if closed && outline && signedArea(pts) > 0 {
		sign = -1 // the left side of a counterclockwise outline is inside
	}
	if closed && outline && w.bias != 0 {
		// the base line of the waves: the outline moved by the largest
		// height (mitered corners), the tips on the outline
		per := 0.0
		for i := range pts {
			per += pts[i].Dist(pts[(i+1)%n])
		}
		_, amp := w.sizes(per)
		_, hi := w.heightRange(amp)
		if (w.form == "scallop" && w.bias > 0) || (w.form == "stamp" && w.bias < 0) {
			hi = 0 // scallops wave outwards, stamps inwards from the outline
		}
		pts = offsetLoop(pts, sign*w.bias*hi)
	}
	if closed && len(corners) == 0 {
		// one run around the whole outline, back to its start
		run := append(append([]geom.Vec(nil), pts...), pts[0])
		res := w.run(run, true, false, sign, nil, rnd)
		return res[:len(res)-1]
	}
	var res []geom.Vec
	cnt := len(corners)
	if !closed {
		cnt--
	}
	for k := 0; k < cnt; k++ {
		i, j := corners[k], corners[(k+1)%len(corners)]
		var run []geom.Vec
		for m := i; ; m = (m + 1) % n {
			run = append(run, pts[m])
			if m == j && len(run) > 1 {
				break
			}
		}
		var dirs []float64
		if closed && outline {
			// the corners stay: the waves next to them inwards at convex
			// corners, outwards at concave ones
			dirs = []float64{cornerDir(pts, i), cornerDir(pts, j)}
		}
		seg := w.run(run, false, !closed, sign, dirs, rnd)
		if len(res) > 0 {
			seg = seg[1:]
		}
		res = append(res, seg...)
	}
	if closed && len(res) > 1 {
		res = res[:len(res)-1]
	}
	return res
}

// run makes one run (from corner to corner) wavy: loop runs need an even
// number of half waves (sine and zigzag alternate their sides); fade lets
// the waves of a line fade out at its ends.
func (w *waver) run(pts []geom.Vec, loop, fade bool, sign float64, dirs []float64, rnd *rand.Rand) []geom.Vec {
	// sines and zigzags of outlines with corners: the corners stay, the
	// half waves next to them go to the sides dirs (-1: inwards, 1:
	// outwards), the number of half waves fits them
	tips := dirs != nil && (w.form == "sine" || w.form == "zigzag")
	// the lengths along the run and the normals at the points
	n := len(pts)
	acc := make([]float64, n)
	for i := 1; i < n; i++ {
		acc[i] = acc[i-1] + pts[i].Dist(pts[i-1])
	}
	total := acc[n-1]
	length, amp := w.sizes(total)
	if total < length/4 || amp == 0 {
		return pts
	}
	segN := make([]geom.Vec, n-1)
	for i := 0; i+1 < n; i++ {
		segN[i] = leftNormal(pts[i], pts[i+1])
	}
	vn := make([]geom.Vec, n)
	for i := range pts {
		var a, b geom.Vec
		switch {
		case i == 0 && loop:
			a, b = segN[n-2], segN[0]
		case i == n-1 && loop:
			a, b = segN[n-2], segN[0]
		case i == 0:
			a, b = segN[0], segN[0]
		case i == n-1:
			a, b = segN[n-2], segN[n-2]
		default:
			a, b = segN[i-1], segN[i]
		}
		m := a.Add(b)
		if m.Len() < 1e-9 {
			m = b
		}
		vn[i] = m.Mul(1 / math.Max(m.Len(), 1e-12))
	}
	// the half waves: their lengths and heights
	half := int(math.Round(2 * total / length))
	if w.form == "stamp" {
		// the periods of the bites (with the gaps between them)
		half = int(math.Round(total / length))
	}
	if half < 1 {
		half = 1
	}
	if loop && half%2 == 1 && w.form != "scallop" && w.form != "stamp" {
		half++
	}
	if tips {
		// the first and the last half wave go to their sides: an even
		// number for equal sides, else an odd one
		if half < 2 {
			half = 2
		}
		if (half%2 == 0) != (dirs[0] == dirs[1]) {
			half++
		}
	}
	lens := make([]float64, half)
	sum := 0.0
	for k := range lens {
		lens[k] = 1 + w.spacing*(2*rnd.Float64()-1)
		sum += lens[k]
	}
	lo, hi := w.heightRange(amp)
	hs := make([]float64, half)
	starts := make([]float64, half+1)
	for k := range lens {
		lens[k] *= total / sum
		starts[k+1] = starts[k] + lens[k]
		hs[k] = lo + (hi-lo)*rnd.Float64()
	}
	// the tips at the boundaries of the half waves (tips: 0 at the corners,
	// alternating between them, the first to the side dirs[0])
	var tv []float64
	if tips {
		tv = make([]float64, half+1)
		for j := 1; j < half; j++ {
			h := (lo + (hi-lo)*rnd.Float64()) * dirs[0]
			if j%2 == 0 {
				h = -h
			}
			tv[j] = h
		}
	}
	// the sketch wobble: two slow waves of random phases
	var wob [2]float64
	wobA := 0.0
	if w.sketch {
		wob = [2]float64{rnd.Float64() * 2 * math.Pi, rnd.Float64() * 2 * math.Pi}
		wobA = math.Max(2, amp)
	}
	disp := func(s float64) float64 {
		k := 0
		for k+1 < half && s >= starts[k+1] {
			k++
		}
		t := (s - starts[k]) / lens[k]
		t = math.Min(math.Max(t, 0), 1)
		var d float64
		switch {
		case tips && w.form == "zigzag":
			d = tv[k] + (tv[k+1]-tv[k])*t
		case tips:
			d = tv[k] + (tv[k+1]-tv[k])*(1-math.Cos(math.Pi*t))/2
		case w.form == "zigzag":
			d = hs[k] * (1 - math.Abs(2*t-1))
		case w.form == "scallop":
			d = hs[k] * math.Sin(math.Pi*t)
		case w.form == "stamp":
			// a half circle bitten into the edge in the middle of the period
			r := math.Min(hs[k], 0.45*lens[k])
			if x := (t - 0.5) * lens[k]; math.Abs(x) < r {
				d = -math.Sqrt(r*r - x*x)
			}
		default:
			// a smooth height between the middles of the half waves
			h := hs[k]
			c := starts[k] + lens[k]/2
			if s < c && k > 0 {
				f := (s - (starts[k-1] + lens[k-1]/2)) / ((lens[k-1] + lens[k]) / 2)
				h = hs[k-1] + (hs[k]-hs[k-1])*(1-math.Cos(math.Pi*f))/2
			} else if s > c && k+1 < half {
				f := (s - c) / ((lens[k] + lens[k+1]) / 2)
				h = hs[k] + (hs[k+1]-hs[k])*(1-math.Cos(math.Pi*f))/2
			}
			d = h * math.Sin(math.Pi*t)
		}
		if !tips && w.form != "scallop" && w.form != "stamp" && k%2 == 1 {
			d = -d
		}
		if wobA > 0 {
			wv := wobA * (math.Sin(2*math.Pi*s/(3.1*length)+wob[0]) + math.Sin(2*math.Pi*s/(1.7*length)+wob[1])) / 2
			if tips {
				// the corners stay the common tips of both edges
				if e := math.Min(s, total-s) / (length / 2); e < 1 {
					wv *= e * e * (3 - 2*e)
				}
			}
			d += wv
		}
		if fade {
			e := math.Min(s, total-s) / (length / 2)
			if e < 1 {
				e = e * e * (3 - 2*e)
				d *= e
			}
		}
		return sign * d
	}
	// the samples: fine steps, the tips of zigzags exactly
	step := math.Min(length/16, 2)
	if w.form == "stamp" {
		step = math.Min(length/48, 0.5)
	}
	var res []geom.Vec
	seg := 0
	at := func(s float64) geom.Vec {
		for seg+1 < n-1 && acc[seg+1] < s {
			seg++
		}
		l := acc[seg+1] - acc[seg]
		t := 0.0
		if l > 1e-12 {
			t = (s - acc[seg]) / l
		}
		t = math.Min(math.Max(t, 0), 1)
		p := pts[seg].Add(pts[seg+1].Sub(pts[seg]).Mul(t))
		nv := vn[seg].Mul(1 - t).Add(vn[seg+1].Mul(t))
		nv = nv.Mul(1 / math.Max(nv.Len(), 1e-12))
		return p.Add(nv.Mul(disp(s)))
	}
	if w.form == "zigzag" && !w.sketch {
		for k := 0; k <= half; k++ {
			res = append(res, at(starts[k]))
			if k < half {
				res = append(res, at(starts[k]+lens[k]/2))
			}
		}
		res[len(res)-1] = at(total)
		return res
	}
	cnt := int(math.Ceil(total / step))
	for i := 0; i <= cnt; i++ {
		res = append(res, at(total*float64(i)/float64(cnt)))
	}
	return res
}

// offsetLoop moves a closed polyline by d along the left normals of its
// segments, with mitered corners.
func offsetLoop(pts []geom.Vec, d float64) []geom.Vec {
	res := make([]geom.Vec, len(pts))
	for i := range pts {
		res[i] = pts[i].Add(miter(pts, i).Mul(d))
	}
	return res
}

// miter returns the miter of the corner i of a closed polyline: the
// direction to the left of both segments, as long as a move of 1 along
// them needs (limited to 4).
func miter(pts []geom.Vec, i int) geom.Vec {
	n := len(pts)
	a, b, c := pts[(i-1+n)%n], pts[i], pts[(i+1)%n]
	n1, n2 := leftNormal(a, b), leftNormal(b, c)
	m := n1.Add(n2)
	if m.Len() < 1e-9 {
		return n2
	}
	m = m.Mul(1 / m.Len())
	k := m.X*n1.X + m.Y*n1.Y
	return m.Mul(1 / math.Max(k, 0.25))
}

// leftNormal returns the unit normal to the left of the segment.
func leftNormal(a, b geom.Vec) geom.Vec {
	v := b.Sub(a)
	l := v.Len()
	if l < 1e-12 {
		return geom.Vec{}
	}
	return geom.Vec{X: -v.Y / l, Y: v.X / l}
}

// dedup removes repeated points (and the closing point of closed parts).
func dedup(pts []geom.Vec, closed bool) []geom.Vec {
	var res []geom.Vec
	for _, p := range pts {
		if len(res) == 0 || res[len(res)-1].Dist(p) > 1e-9 {
			res = append(res, p)
		}
	}
	if closed && len(res) > 1 && res[0].Dist(res[len(res)-1]) < 1e-9 {
		res = res[:len(res)-1]
	}
	return res
}

// applyWave makes the outline of a shape or the path of a line wavy (the
// wave of its stroke). Lines keep their points (the line ends) and fade
// out the waves at their ends; block arrows get a wavy outline.
func (n *node) applyWave() error {
	w, err := waveOf(n.el.Stroke)
	if err != nil {
		return n.withField("stroke", func() error { return fmt.Errorf("%s: stroke: %w", n, err) })
	}
	if w == nil {
		return nil
	}
	salt := int64(len(n.name))
	for _, c := range n.name {
		salt = salt*31 + int64(c)
	}
	switch {
	case n.kind == lineKind:
		if n.path == nil || n.trackOnly {
			return nil
		}
		block := n.el.Block != nil
		p := w.path(n.path, block, salt)
		if w.sketch {
			p.Append(w.path(n.path, block, salt+1))
		}
		n.path = p
	case n.kind == shapeKind:
		if n.outline == nil || n.image != nil {
			return nil
		}
		if n.strokeRuns != nil {
			return n.withField("stroke", func() error {
				return fmt.Errorf("%s: stroke: wave is not possible with open edges", n)
			})
		}
		switch strings.ToLower(n.el.Stroke.Align) {
		case "inner":
			w.bias = -1
		case "outer":
			w.bias = 1
		}
		orig := n.outline
		n.outline = w.path(orig, true, salt)
		if w.sketch {
			// the stroke: the outline and a second, slightly different one
			r := w.path(orig, true, salt)
			r.Append(w.path(orig, true, salt+1))
			n.strokeRuns = r
		}
	default:
		return n.withField("stroke", func() error {
			return fmt.Errorf("%s: stroke: wave is only possible for shapes and lines", n)
		})
	}
	return nil
}

// cornerDir returns the side of the waves next to the corner i of a closed
// outline: -1 (inwards) at convex corners, 1 at concave ones.
func cornerDir(pts []geom.Vec, i int) float64 {
	n := len(pts)
	a, b, c := pts[(i-1+n)%n], pts[i], pts[(i+1)%n]
	u, v := b.Sub(a), c.Sub(b)
	cross := u.X*v.Y - u.Y*v.X
	if (cross > 0) == (signedArea(pts) > 0) {
		return -1
	}
	return 1
}
