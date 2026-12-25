package renderer

import (
	"fmt"
	"sort"
	"strings"

	"github.com/mandelsoft/picture/pkg/spec"
)

// bitmap is a monochrome tile; true marks foreground pixels.
type bitmap [][]bool

var bayer = [8][8]int{
	{0, 32, 8, 40, 2, 34, 10, 42},
	{48, 16, 56, 24, 50, 18, 58, 26},
	{12, 44, 4, 36, 14, 46, 6, 38},
	{60, 28, 52, 20, 62, 30, 54, 22},
	{3, 35, 11, 43, 1, 33, 9, 41},
	{51, 19, 59, 27, 49, 17, 57, 25},
	{15, 47, 7, 39, 13, 45, 5, 37},
	{63, 31, 55, 23, 61, 29, 53, 21},
}

func gen(fn func(x, y int) bool) bitmap {
	b := make(bitmap, 8)
	for y := range b {
		b[y] = make([]bool, 8)
		for x := range b[y] {
			b[y][x] = fn(x, y)
		}
	}
	return b
}

func percent(p int) bitmap {
	limit := (p*64 + 50) / 100
	return gen(func(x, y int) bool { return bayer[y][x] < limit })
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func mod(a, m int) int { return ((a % m) + m) % m }

// patterns are 8x8 tiles modeled after the preset patterns of office
// applications.
var patterns = map[string]bitmap{
	"horz":    gen(func(x, y int) bool { return y%8 == 0 }),
	"lthorz":  gen(func(x, y int) bool { return y%4 == 0 }),
	"dkhorz":  gen(func(x, y int) bool { return y%4 < 2 }),
	"narhorz": gen(func(x, y int) bool { return y%2 == 0 }),
	"wdhorz":  gen(func(x, y int) bool { return y%8 < 3 }),

	"vert":    gen(func(x, y int) bool { return x%8 == 0 }),
	"ltvert":  gen(func(x, y int) bool { return x%4 == 0 }),
	"dkvert":  gen(func(x, y int) bool { return x%4 < 2 }),
	"narvert": gen(func(x, y int) bool { return x%2 == 0 }),
	"wdvert":  gen(func(x, y int) bool { return x%8 < 3 }),

	"updiag":   gen(func(x, y int) bool { return (x+y)%8 == 0 }),
	"ltupdiag": gen(func(x, y int) bool { return (x+y)%4 == 0 }),
	"dkupdiag": gen(func(x, y int) bool { return (x+y)%4 < 2 }),
	"wdupdiag": gen(func(x, y int) bool { return (x+y)%8 < 3 }),

	"dndiag":   gen(func(x, y int) bool { return mod(x-y, 8) == 0 }),
	"ltdndiag": gen(func(x, y int) bool { return mod(x-y, 4) == 0 }),
	"dkdndiag": gen(func(x, y int) bool { return mod(x-y, 4) < 2 }),
	"wddndiag": gen(func(x, y int) bool { return mod(x-y, 8) < 3 }),

	"dashhorz":   gen(func(x, y int) bool { return (y == 0 && x < 4) || (y == 4 && x >= 4) }),
	"dashvert":   gen(func(x, y int) bool { return (x == 0 && y < 4) || (x == 4 && y >= 4) }),
	"dashupdiag": gen(func(x, y int) bool { return (x+y)%4 == 0 && y%8 < 4 }),
	"dashdndiag": gen(func(x, y int) bool { return mod(x-y, 4) == 0 && y%8 < 4 }),

	"cross":       gen(func(x, y int) bool { return x == 0 || y == 0 }),
	"smgrid":      gen(func(x, y int) bool { return x%4 == 0 || y%4 == 0 }),
	"lggrid":      gen(func(x, y int) bool { return x == 0 || y == 0 }),
	"dotgrid":     gen(func(x, y int) bool { return (y == 0 && x%2 == 0) || (x == 0 && y%2 == 0) }),
	"diagcross":   gen(func(x, y int) bool { return (x+y)%8 == 0 || mod(x-y, 8) == 0 }),
	"smdiagcross": gen(func(x, y int) bool { return (x+y)%4 == 0 || mod(x-y, 4) == 0 }),
	"opendmnd":    gen(func(x, y int) bool { return (x+y)%8 == 0 || mod(x-y, 8) == 0 }),
	"dotdmnd":     gen(func(x, y int) bool { return ((x+y)%8 == 0 || mod(x-y, 8) == 0) && x%2 == 0 }),
	"soliddmnd":   gen(func(x, y int) bool { return abs(2*x-7)+abs(2*y-7) <= 6 }),

	"smcheck": gen(func(x, y int) bool { return (x/2+y/2)%2 == 0 }),
	"lgcheck": gen(func(x, y int) bool { return (x/4+y/4)%2 == 0 }),

	"smconfetti": gen(func(x, y int) bool { return (x*3+y*5)%8 == 0 && y%2 == 0 }),
	"lgconfetti": gen(func(x, y int) bool { return (x*3+y*5)%8 < 2 }),

	"horzbrick": gen(func(x, y int) bool { return y%4 == 3 || (y < 4 && x == 0) || (y >= 4 && x == 4) }),
	"diagbrick": gen(func(x, y int) bool { return (x+y)%8 == 7 || (mod(x-y, 8) == 0 && x%8 < 4) }),
	"zigzag":    gen(func(x, y int) bool { return y%4 == []int{0, 1, 2, 1}[x%4] }),
	"wave":      gen(func(x, y int) bool { return y%4 == []int{1, 0, 0, 1, 2, 3, 3, 2}[x] }),
	"weave": gen(func(x, y int) bool {
		return (x+y)%8 == 0 && x%4 < 2 || mod(x-y, 8) == 4 && x%4 >= 2
	}),
	"trellis": gen(func(x, y int) bool { return (y%2 == 0) == (x%4 < 2) || y%4 == 0 }),
	"sphere":  gen(func(x, y int) bool { return (x-3)*(x-3)+(y-3)*(y-3) <= 7 && !(x == 2 && y == 2) }),
	"plaid": gen(func(x, y int) bool {
		return (y < 4 && (x+y)%2 == 0) || (x < 4 && y >= 4 && x%2 == 0) || (y >= 4 && x >= 4 && y%2 == 0)
	}),
	"divot": gen(func(x, y int) bool {
		return (y == 1 && x == 2) || (y == 2 && x == 3) || (y == 5 && x == 6) || (y == 6 && x == 5)
	}),
	"shingle": gen(func(x, y int) bool { return (x == y && y < 4) || (y == 3 && x > 3) || (x == 7-y+4 && y >= 4) }),
}

func init() {
	for _, p := range []int{5, 10, 20, 25, 30, 40, 50, 60, 70, 75, 80, 90} {
		patterns[fmt.Sprintf("pct%d", p)] = percent(p)
	}
	// convenient aliases
	alias := map[string]string{
		"horizontal": "horz", "vertical": "vert",
		"diagonal": "updiag", "diagonalup": "updiag", "diagonaldown": "dndiag",
		"grid": "smgrid", "checker": "smcheck", "checkerboard": "lgcheck",
		"brick": "horzbrick", "dots": "pct10", "diamond": "opendmnd",
	}
	for a, n := range alias {
		patterns[a] = patterns[n]
	}
}

// PatternNames returns the names of all predefined fill patterns.
func PatternNames() []string {
	var names []string
	for n := range patterns {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func patternBitmap(fl *spec.Fill) (bitmap, error) {
	if len(fl.Bitmap) > 0 {
		var b bitmap
		for _, row := range fl.Bitmap {
			row = strings.ReplaceAll(row, " ", "")
			if len(b) > 0 && len(row) != len(b[0]) {
				return nil, fmt.Errorf("all bitmap rows must have the same length")
			}
			var r []bool
			for _, c := range row {
				r = append(r, c != '0' && c != '.' && c != '_')
			}
			b = append(b, r)
		}
		if len(b[0]) == 0 {
			return nil, fmt.Errorf("empty bitmap")
		}
		return b, nil
	}
	b, ok := patterns[spec.NormalizeName(fl.Pattern)]
	if !ok {
		return nil, fmt.Errorf("unknown pattern %q (known: %s)", fl.Pattern, strings.Join(PatternNames(), ", "))
	}
	return b, nil
}
