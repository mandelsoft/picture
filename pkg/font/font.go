// Package font provides text metrics: built-in metrics of the standard
// fonts and metrics, outlines and data of TrueType/OpenType font files.
package font

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	xfont "golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"github.com/mandelsoft/picture/pkg/datauri"
)

// Style is one of the four font styles.
type Style int

const (
	Regular Style = iota
	Bold
	Italic
	BoldItalic
)

var styleNames = []string{"regular", "bold", "italic", "boldItalic"}

func (s Style) String() string { return styleNames[s] }
func (s Style) IsBold() bool   { return s == Bold || s == BoldItalic }
func (s Style) IsItalic() bool { return s == Italic || s == BoldItalic }
func StyleOf(bold, italic bool) Style {
	switch {
	case bold && italic:
		return BoldItalic
	case bold:
		return Bold
	case italic:
		return Italic
	}
	return Regular
}

// Face provides metrics in em.
type Face interface {
	Width(s string) float64
	Ascent() float64
	Descent() float64
	String() string
}

////////////////////////////////////////////////////////////////////////////////

// File is a font face from a TrueType/OpenType file (or a font of a
// collection). It is loaded on first use.
type File struct {
	Path   string
	Index  int // index in a collection
	Family string
	Style  Style

	data   []byte
	src    []byte // the content, if not read from Path
	f      *sfnt.Font
	upem   float64
	asc    float64
	desc   float64
	buf    sfnt.Buffer
	loaded bool
	err    error
}

func (f *File) String() string { return fmt.Sprintf("%s (%s)", f.Family, f.Path) }

func isCollection(path string) bool {
	if datauri.Is(path) {
		return strings.HasPrefix(path, datauri.Prefix+"font/collection")
	}
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".ttc" || ext == ".otc"
}

func (f *File) load() error {
	if f.loaded {
		return f.err
	}
	f.loaded = true
	data, err := f.src, error(nil)
	if data == nil {
		if data, err = readFile(f.Path); err != nil {
			f.err = err
			return err
		}
	}
	var font *sfnt.Font
	if isCollection(f.Path) {
		var c *sfnt.Collection
		if c, err = sfnt.ParseCollection(data); err == nil {
			font, err = c.Font(f.Index)
		}
	} else {
		font, err = sfnt.Parse(data)
	}
	if err != nil {
		f.err = fmt.Errorf("font %s: %w", f.Path, err)
		return f.err
	}
	f.data, f.f = data, font
	f.upem = float64(font.UnitsPerEm())
	m, err := font.Metrics(&f.buf, f.ppem(), xfont.HintingNone)
	if err == nil {
		f.asc, f.desc = float64(m.Ascent)/64/f.upem, float64(m.Descent)/64/f.upem
	} else {
		f.asc, f.desc = 0.8, 0.2
	}
	return nil
}

// ppem requests values in font units (26.6 fixed point).
func (f *File) ppem() fixed.Int26_6 { return fixed.I(int(f.upem)) }

// Load loads the font and reports errors.
func (f *File) Load() error { return f.load() }

func (f *File) Ascent() float64  { _ = f.load(); return f.asc }
func (f *File) Descent() float64 { _ = f.load(); return f.desc }

// glyphs returns the glyph indices and positions (in font units) of s
// including kerning, and the total advance.
func (f *File) glyphs(s string) ([]sfnt.GlyphIndex, []float64, float64) {
	if f.load() != nil {
		return nil, nil, 0
	}
	var idx []sfnt.GlyphIndex
	var pos []float64
	x := 0.0
	prev := sfnt.GlyphIndex(0)
	for i, r := range []rune(s) {
		g, err := f.f.GlyphIndex(&f.buf, r)
		if err != nil {
			g = 0
		}
		if i > 0 {
			if k, err := f.f.Kern(&f.buf, prev, g, f.ppem(), xfont.HintingNone); err == nil {
				x += float64(k) / 64
			}
		}
		idx = append(idx, g)
		pos = append(pos, x)
		if a, err := f.f.GlyphAdvance(&f.buf, g, f.ppem(), xfont.HintingNone); err == nil {
			x += float64(a) / 64
		}
		prev = g
	}
	return idx, pos, x
}

// Width returns the advance width of s in em, including kerning.
func (f *File) Width(s string) float64 {
	_, _, w := f.glyphs(s)
	if f.upem == 0 {
		return 0
	}
	return w / f.upem
}

// Outline returns the SVG path data of s with the given size, starting at
// x with the baseline at y (y axis down).
func (f *File) Outline(s string, size, x, y float64) (string, error) {
	if err := f.load(); err != nil {
		return "", err
	}
	idx, pos, _ := f.glyphs(s)
	scale := size / f.upem
	var b strings.Builder
	num := func(v float64) string { return fmt.Sprintf("%.2f", v) }
	pt := func(p fixed.Point26_6, gx float64) string {
		return num(x+(gx+float64(p.X)/64)*scale) + " " + num(y+float64(p.Y)/64*scale)
	}
	for i, g := range idx {
		segs, err := f.f.LoadGlyph(&f.buf, g, f.ppem(), nil)
		if err != nil {
			continue
		}
		for _, sg := range segs {
			switch sg.Op {
			case sfnt.SegmentOpMoveTo:
				if b.Len() > 0 {
					b.WriteString("Z")
				}
				b.WriteString("M" + pt(sg.Args[0], pos[i]))
			case sfnt.SegmentOpLineTo:
				b.WriteString("L" + pt(sg.Args[0], pos[i]))
			case sfnt.SegmentOpQuadTo:
				b.WriteString("Q" + pt(sg.Args[0], pos[i]) + " " + pt(sg.Args[1], pos[i]))
			case sfnt.SegmentOpCubeTo:
				b.WriteString("C" + pt(sg.Args[0], pos[i]) + " " + pt(sg.Args[1], pos[i]) + " " + pt(sg.Args[2], pos[i]))
			}
		}
	}
	if b.Len() > 0 {
		b.WriteString("Z")
	}
	return b.String(), nil
}

// Fallback returns a font with outlines for texts whose font has none (the
// built-in metrics): Go Regular or Go Bold (italic must be synthesized).
func Fallback(bold bool) *File {
	if bold {
		return &File{Path: "Go-Bold.ttf", Family: "Go", Style: Bold, src: gobold.TTF}
	}
	return &File{Path: "Go-Regular.ttf", Family: "Go", src: goregular.TTF}
}

// Contours returns the outlines of s like Outline as closed polygons (y
// axis down): the curves flattened, all edges at most maxSeg long, so that
// they can be mapped point by point.
func (f *File) Contours(s string, size, x, y, maxSeg float64) ([][][2]float64, error) {
	if err := f.load(); err != nil {
		return nil, err
	}
	idx, pos, _ := f.glyphs(s)
	scale := size / f.upem
	pt := func(p fixed.Point26_6, gx float64) [2]float64 {
		return [2]float64{x + (gx+float64(p.X)/64)*scale, y + float64(p.Y)/64*scale}
	}
	dist := func(a, b [2]float64) float64 { return math.Hypot(b[0]-a[0], b[1]-a[1]) }
	steps := func(l float64) int { return int(math.Max(1, math.Min(64, math.Ceil(l/maxSeg)))) }
	var res [][][2]float64
	var cur [][2]float64
	line := func(b [2]float64) {
		a := cur[len(cur)-1]
		n := steps(dist(a, b))
		for k := 1; k <= n; k++ {
			t := float64(k) / float64(n)
			cur = append(cur, [2]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t})
		}
	}
	flush := func() {
		if len(cur) > 2 {
			line(cur[0])
			res = append(res, cur[:len(cur)-1])
		}
		cur = nil
	}
	for i, g := range idx {
		segs, err := f.f.LoadGlyph(&f.buf, g, f.ppem(), nil)
		if err != nil {
			continue
		}
		for _, sg := range segs {
			if sg.Op != sfnt.SegmentOpMoveTo && len(cur) == 0 {
				continue
			}
			switch sg.Op {
			case sfnt.SegmentOpMoveTo:
				flush()
				cur = append(cur, pt(sg.Args[0], pos[i]))
			case sfnt.SegmentOpLineTo:
				line(pt(sg.Args[0], pos[i]))
			case sfnt.SegmentOpQuadTo:
				a, c, b := cur[len(cur)-1], pt(sg.Args[0], pos[i]), pt(sg.Args[1], pos[i])
				n := steps(dist(a, c) + dist(c, b))
				for k := 1; k <= n; k++ {
					t := float64(k) / float64(n)
					u := 1 - t
					cur = append(cur, [2]float64{u*u*a[0] + 2*u*t*c[0] + t*t*b[0], u*u*a[1] + 2*u*t*c[1] + t*t*b[1]})
				}
			case sfnt.SegmentOpCubeTo:
				a, c, d, b := cur[len(cur)-1], pt(sg.Args[0], pos[i]), pt(sg.Args[1], pos[i]), pt(sg.Args[2], pos[i])
				n := steps(dist(a, c) + dist(c, d) + dist(d, b))
				for k := 1; k <= n; k++ {
					t := float64(k) / float64(n)
					u := 1 - t
					cur = append(cur, [2]float64{
						u*u*u*a[0] + 3*u*u*t*c[0] + 3*u*t*t*d[0] + t*t*t*b[0],
						u*u*u*a[1] + 3*u*u*t*c[1] + 3*u*t*t*d[1] + t*t*t*b[1]})
				}
			}
		}
		flush()
	}
	return res, nil
}

// Data returns the font file content and its CSS format name for embedding.
func (f *File) Data() ([]byte, string, error) {
	if err := f.load(); err != nil {
		return nil, "", err
	}
	if isCollection(f.Path) {
		return nil, "", fmt.Errorf("font %s: fonts of collections cannot be embedded", f.Path)
	}
	ext := filepath.Ext(f.Path)
	if datauri.Is(f.Path) {
		_, mime, _ := strings.Cut(strings.SplitN(f.Path, ";", 2)[0], ":")
		ext = datauri.Ext(mime)
	}
	switch strings.ToLower(ext) {
	case ".otf":
		return f.data, "opentype", nil
	case ".woff":
		return f.data, "woff", nil
	case ".woff2":
		return f.data, "woff2", nil
	}
	return f.data, "truetype", nil
}

////////////////////////////////////////////////////////////////////////////////

// Family is a font family given by font files.
type Family struct {
	Name    string
	Faces   [4]*File
	Embed   bool
	Outline bool
}

// face returns the best matching face and whether it has the requested style.
func (f *Family) face(s Style) (*File, bool) {
	if f.Faces[s] != nil {
		return f.Faces[s], true
	}
	fallback := map[Style][]Style{
		Regular: {Italic, Bold, BoldItalic}, Bold: {Regular, BoldItalic}, Italic: {Regular, BoldItalic}, BoldItalic: {Bold, Italic, Regular},
	}[s]
	for _, o := range fallback {
		if f.Faces[o] != nil {
			return f.Faces[o], false
		}
	}
	return nil, false
}

// Registry resolves font family lists to faces.
type Registry struct {
	families map[string]*Family
	dirs     []string
	system   map[string]*Family
	options  map[string][2]bool // embed, outline (also for fonts found in directories)
}

func NewRegistry() *Registry {
	return &Registry{families: map[string]*Family{}, options: map[string][2]bool{}}
}

func key(name string) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(name), `"'`))
}

// Add registers a font file for a family and style.
func (r *Registry) Add(family string, style Style, path string) error {
	if datauri.Is(path) {
		if _, _, err := datauri.Decode(path); err != nil {
			return fmt.Errorf("font %q: %w", family, err)
		}
	} else if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("font %q: %w", family, err)
	}
	f := r.family(family)
	f.Faces[style] = &File{Path: path, Family: family, Style: style}
	return nil
}

func (r *Registry) family(name string) *Family {
	f := r.families[key(name)]
	if f == nil {
		f = &Family{Name: strings.TrimSpace(name)}
		r.families[key(name)] = f
	}
	return f
}

// SetOptions sets the rendering options of a configured family.
func (r *Registry) SetOptions(family string, embed, outline bool) {
	r.options[key(family)] = [2]bool{embed, outline}
	if f := r.families[key(family)]; f != nil {
		f.Embed, f.Outline = embed, outline
	}
}

// AddDirs enables the lookup of fonts in the given directories.
func (r *Registry) AddDirs(dirs ...string) {
	r.dirs = append(r.dirs, dirs...)
	r.system = nil
}

// SystemDirs returns the usual font directories of the operating system.
func SystemDirs() []string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		win := os.Getenv("WINDIR")
		if win == "" {
			win = `C:\Windows`
		}
		return []string{filepath.Join(win, "Fonts"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts")}
	case "darwin":
		return []string{"/System/Library/Fonts", "/Library/Fonts", filepath.Join(home, "Library", "Fonts")}
	default:
		return []string{"/usr/share/fonts", "/usr/local/share/fonts", filepath.Join(home, ".local", "share", "fonts"), filepath.Join(home, ".fonts")}
	}
}

func styleFromName(sub string) (Style, bool) {
	s := strings.ReplaceAll(strings.ToLower(sub), " ", "")
	s = strings.ReplaceAll(s, "oblique", "italic")
	switch s {
	case "regular", "normal", "roman", "book", "plain", "":
		return Regular, true
	case "bold":
		return Bold, true
	case "italic":
		return Italic, true
	case "bolditalic":
		return BoldItalic, true
	}
	return Regular, false
}

// scan reads the family names of all fonts in the configured directories.
func (r *Registry) scan() {
	if r.system != nil {
		return
	}
	r.system = map[string]*Family{}
	var files []string
	for _, d := range r.dirs {
		_ = filepath.WalkDir(d, func(p string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return nil
			}
			switch strings.ToLower(filepath.Ext(p)) {
			case ".ttf", ".otf", ".ttc", ".otc":
				files = append(files, p)
			}
			return nil
		})
	}
	sort.Strings(files)
	var buf sfnt.Buffer
	for _, p := range files {
		fd, err := os.Open(p)
		if err != nil {
			continue
		}
		var fonts []*sfnt.Font
		if isCollection(p) {
			if c, err := sfnt.ParseCollectionReaderAt(fd); err == nil {
				for i := 0; i < c.NumFonts(); i++ {
					f, _ := c.Font(i)
					fonts = append(fonts, f)
				}
			}
		} else if f, err := sfnt.ParseReaderAt(fd); err == nil {
			fonts = append(fonts, f)
		}
		for i, f := range fonts {
			if f == nil {
				continue
			}
			for _, ids := range [][2]sfnt.NameID{{sfnt.NameIDTypographicFamily, sfnt.NameIDTypographicSubfamily}, {sfnt.NameIDFamily, sfnt.NameIDSubfamily}} {
				fam, err := f.Name(&buf, ids[0])
				if err != nil || fam == "" {
					continue
				}
				sub, _ := f.Name(&buf, ids[1])
				st, ok := styleFromName(sub)
				if !ok {
					continue
				}
				sf := r.system[key(fam)]
				if sf == nil {
					sf = &Family{Name: fam}
					r.system[key(fam)] = sf
				}
				if sf.Faces[st] == nil {
					sf.Faces[st] = &File{Path: p, Index: i, Family: fam, Style: st}
				}
			}
		}
		fd.Close()
	}
}

// Resolved is the result of a font lookup.
type Resolved struct {
	Face Face
	// File and Family are set for fonts given by files.
	File   *File
	Family *Family
	// Synthetic is set if the requested style is not available and must
	// be synthesized by the renderer.
	SyntheticBold   bool
	SyntheticItalic bool
}

// Resolve finds the face for a CSS like family list, for example
// "Georgia, serif". Configured families are preferred, then fonts found in
// the font directories, then the built-in metrics. Unknown families fall
// back to Helvetica metrics.
func (r *Registry) Resolve(families string, style Style) (*Resolved, error) {
	for _, name := range strings.Split(families, ",") {
		k := key(name)
		if k == "" {
			continue
		}
		fam := r.families[k]
		if fam == nil && len(r.dirs) > 0 {
			r.scan()
			fam = r.system[k]
			if o, ok := r.options[k]; ok && fam != nil {
				fam.Embed, fam.Outline = o[0], o[1]
			}
		}
		if fam != nil {
			if f, exact := fam.face(style); f != nil {
				if err := f.load(); err != nil {
					return nil, err
				}
				res := &Resolved{Face: f, File: f, Family: fam}
				if !exact {
					res.SyntheticBold = style.IsBold() && !f.Style.IsBold()
					res.SyntheticItalic = style.IsItalic() && !f.Style.IsItalic()
				}
				return res, nil
			}
		}
		if b := builtinFor(k, style); b != nil {
			return &Resolved{Face: b}, nil
		}
	}
	return &Resolved{Face: builtinHelvetica[style]}, nil
}

// readFile reads a font file: a file or a data URI.
func readFile(path string) ([]byte, error) {
	if datauri.Is(path) {
		data, _, err := datauri.Decode(path)
		return data, err
	}
	return os.ReadFile(path)
}

// Files returns the font files of a family found in the font directories
// by style ("" for missing styles) and whether the family was found. Faces
// of font collections are not returned (they cannot be given by a file).
func (r *Registry) Files(family string) ([4]string, bool) {
	var res [4]string
	if len(r.dirs) == 0 {
		return res, false
	}
	r.scan()
	fam := r.system[key(family)]
	if fam == nil {
		return res, false
	}
	found := false
	for st, f := range fam.Faces {
		if f != nil && !isCollection(f.Path) {
			res[st], found = f.Path, true
		}
	}
	return res, found
}
