package font

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Builtin is a font face with built-in metrics of the standard PDF fonts
// (Helvetica, Times, Courier). Arial, Liberation Sans/Serif/Mono, Nimbus
// and Tinos/Arimo/Cousine are metric compatible with these fonts.
type Builtin struct {
	Name    string
	widths  []int // 1/1000 em for runes 32..126
	special map[rune]int
	asc     float64
	desc    float64
	// ext are the widths of the runes beyond ASCII (from the metric
	// compatible Liberation fonts, see extWidths)
	extOnce sync.Once
	ext     map[rune]int
}

// extended returns the widths of the runes beyond ASCII.
func (b *Builtin) extended() map[rune]int {
	b.extOnce.Do(func() {
		b.ext = map[rune]int{}
		for _, run := range strings.Split(extWidths[b.Name], ";") {
			first, ws, ok := strings.Cut(run, ":")
			if !ok {
				continue
			}
			r, err := strconv.ParseInt(first, 16, 32)
			if err != nil {
				continue
			}
			for i, w := range strings.Fields(ws) {
				if v, err := strconv.Atoi(w); err == nil {
					b.ext[rune(r)+rune(i)] = v
				}
			}
		}
	})
	return b.ext
}

func (b *Builtin) String() string { return b.Name }

func (b *Builtin) Ascent() float64  { return b.asc }
func (b *Builtin) Descent() float64 { return b.desc }

func (b *Builtin) rune(r rune) int {
	if r >= 32 && r <= 126 {
		return b.widths[r-32]
	}
	if w, ok := b.extended()[r]; ok {
		return w
	}
	if w, ok := b.special[r]; ok {
		return w
	}
	if base, ok := latin1Base[r]; ok {
		return b.widths[base-32]
	}
	switch {
	case r == 0xa0: // no-break space
		return b.widths[0]
	case r == '–' || r == '€':
		return b.widths['0'-32]
	case r == '—' || r == '…':
		return 1000
	case r == '‘' || r == '’' || r == '‚':
		return b.widths['\''-32]
	case r == '“' || r == '”' || r == '„':
		return b.widths['"'-32]
	case r >= 0x2e80:
		return 1000 // CJK
	}
	return b.widths['o'-32]
}

// Width returns the advance width of s in em (without kerning).
func (b *Builtin) Width(s string) float64 {
	w := 0
	for _, r := range s {
		w += b.rune(r)
	}
	return float64(w) / 1000
}

func widths(name, src string) []int {
	var res []int
	for _, f := range strings.Fields(src) {
		var v int
		fmt.Sscan(f, &v)
		res = append(res, v)
	}
	if len(res) != 95 {
		panic(fmt.Sprintf("builtin font %s: %d widths", name, len(res)))
	}
	return res
}

// widths for the runes 32..126
const (
	helvetica = `
278 278 355 556 556 889 667 191 333 333 389 584 278 333 278 278
556 556 556 556 556 556 556 556 556 556 278 278 584 584 584 556 1015
667 667 722 722 667 611 778 722 278 500 667 556 833 722 778 667 778 722 667 611 722 667 944 667 667 611
278 278 278 469 556 333
556 556 500 556 556 278 556 556 222 222 500 222 833 556 556 556 556 333 500 278 556 500 722 500 500 500
334 260 334 584`
	helveticaBold = `
278 333 474 556 556 889 722 238 333 333 389 584 278 333 278 278
556 556 556 556 556 556 556 556 556 556 333 333 584 584 584 611 975
722 722 722 722 667 611 778 722 278 556 722 611 833 722 778 667 778 722 667 611 722 667 944 667 667 611
333 278 333 584 556 333
556 611 556 611 556 333 611 611 278 278 556 278 889 611 611 611 611 389 556 333 611 556 778 556 556 500
389 280 389 584`
	times = `
250 333 408 500 500 833 778 180 333 333 500 564 250 333 250 278
500 500 500 500 500 500 500 500 500 500 278 278 564 564 564 444 921
722 667 667 722 611 556 722 722 333 389 722 611 889 722 722 556 722 667 556 611 722 722 944 722 722 611
333 278 333 469 500 333
444 500 444 500 444 333 500 500 278 278 500 278 778 500 500 500 500 333 389 278 500 500 722 500 500 444
480 200 480 541`
	timesBold = `
250 333 555 500 500 1000 833 278 333 333 500 570 250 333 250 278
500 500 500 500 500 500 500 500 500 500 333 333 570 570 570 500 930
722 667 722 722 667 611 778 778 389 500 778 667 944 722 778 611 778 722 556 667 722 722 1000 722 722 667
333 278 333 581 500 333
500 556 444 556 444 333 500 556 278 333 556 278 833 556 500 556 556 444 389 333 556 500 722 500 500 444
394 220 394 520`
	timesItalic = `
250 333 420 500 500 833 778 214 333 333 500 675 250 333 250 278
500 500 500 500 500 500 500 500 500 500 333 333 675 675 675 500 920
611 611 667 722 611 611 722 722 333 444 667 556 833 667 722 611 722 611 500 556 722 611 833 611 556 556
389 278 389 422 500 333
500 500 444 500 444 278 500 500 278 278 444 278 722 500 500 500 500 389 389 278 500 444 667 444 444 389
400 275 400 541`
	timesBoldItalic = `
250 389 555 500 500 833 778 278 333 333 500 570 250 333 250 278
500 500 500 500 500 500 500 500 500 500 333 333 570 570 570 500 832
667 667 667 722 667 667 722 778 389 500 667 611 889 722 722 611 722 667 556 611 722 667 889 667 611 611
333 278 333 570 500 333
500 500 444 500 444 333 500 556 278 278 500 278 778 556 500 500 500 389 389 278 556 444 667 500 444 389
348 220 348 570`
)

var latin1Base = map[rune]rune{}

func init() {
	for base, chars := range map[rune]string{
		'A': "ÀÁÂÃÄÅĀĂĄ", 'C': "ÇĆČ", 'D': "ÐĎ", 'E': "ÈÉÊËĒĘĚ", 'I': "ÌÍÎÏĪ", 'N': "ÑŃŇ",
		'O': "ÒÓÔÕÖØŌŐ", 'U': "ÙÚÛÜŪŮŰ", 'Y': "ÝŸ", 'P': "Þ", 'S': "ŚŠ", 'Z': "ŹŻŽ", 'L': "Ł", 'R': "Ř",
		'a': "àáâãäåāăą", 'c': "çćč", 'd': "ď", 'e': "èéêëēęě", 'i': "ìíîïī", 'n': "ñńň",
		'o': "ðòóôõöøōő", 'u': "ùúûüūůű", 'y': "ýÿ", 'p': "þ", 's': "śš", 'z': "źżž", 'l': "ł", 'r': "ř",
		'+': "×÷±",
	} {
		for _, c := range chars {
			latin1Base[c] = base
		}
	}
}

func newBuiltin(name, w string, special map[rune]int, asc, desc float64) *Builtin {
	return &Builtin{Name: name, widths: widths(name, w), special: special, asc: asc, desc: desc}
}

var (
	builtinHelvetica = [4]*Builtin{
		newBuiltin("Helvetica", helvetica, map[rune]int{'ß': 611, 'Æ': 1000, 'æ': 889}, 0.718, 0.207),
		newBuiltin("Helvetica-Bold", helveticaBold, map[rune]int{'ß': 611, 'Æ': 1000, 'æ': 889}, 0.718, 0.207),
		newBuiltin("Helvetica-Oblique", helvetica, map[rune]int{'ß': 611, 'Æ': 1000, 'æ': 889}, 0.718, 0.207),
		newBuiltin("Helvetica-BoldOblique", helveticaBold, map[rune]int{'ß': 611, 'Æ': 1000, 'æ': 889}, 0.718, 0.207),
	}
	builtinTimes = [4]*Builtin{
		newBuiltin("Times-Roman", times, map[rune]int{'ß': 500, 'Æ': 889, 'æ': 667}, 0.683, 0.217),
		newBuiltin("Times-Bold", timesBold, map[rune]int{'ß': 556, 'Æ': 1000, 'æ': 722}, 0.683, 0.217),
		newBuiltin("Times-Italic", timesItalic, map[rune]int{'ß': 500, 'Æ': 889, 'æ': 667}, 0.683, 0.217),
		newBuiltin("Times-BoldItalic", timesBoldItalic, map[rune]int{'ß': 500, 'Æ': 944, 'æ': 722}, 0.683, 0.217),
	}
	courier        = strings.Repeat("600 ", 95)
	builtinCourier = [4]*Builtin{
		newBuiltin("Courier", courier, nil, 0.629, 0.157),
		newBuiltin("Courier-Bold", courier, nil, 0.629, 0.157),
		newBuiltin("Courier-Oblique", courier, nil, 0.629, 0.157),
		newBuiltin("Courier-BoldOblique", courier, nil, 0.629, 0.157),
	}
)

// builtinFamilies maps font family names to the metric compatible
// built-in fonts.
var builtinFamilies = map[string]*[4]*Builtin{
	"helvetica": &builtinHelvetica, "arial": &builtinHelvetica, "liberation sans": &builtinHelvetica,
	"nimbus sans": &builtinHelvetica, "nimbus sans l": &builtinHelvetica, "arimo": &builtinHelvetica,
	"sans-serif": &builtinHelvetica, "sans": &builtinHelvetica, "helvetica neue": &builtinHelvetica,

	"times": &builtinTimes, "times new roman": &builtinTimes, "liberation serif": &builtinTimes,
	"nimbus roman": &builtinTimes, "nimbus roman no9 l": &builtinTimes, "tinos": &builtinTimes,
	"serif": &builtinTimes,

	"courier": &builtinCourier, "courier new": &builtinCourier, "liberation mono": &builtinCourier,
	"nimbus mono": &builtinCourier, "nimbus mono l": &builtinCourier, "cousine": &builtinCourier,
	"monospace": &builtinCourier,
}

// builtinFor returns the built-in font for a family name, if there is one.
func builtinFor(name string, style Style) *Builtin {
	if f, ok := builtinFamilies[name]; ok {
		return f[style]
	}
	// monospaced fonts have similar advances
	for _, m := range []string{"mono", "consol", "menlo", "courier"} {
		if strings.Contains(name, m) {
			return builtinCourier[style]
		}
	}
	return nil
}
