// Package pptx is the PowerPoint backend: it renders a description as
// picture of a slide. It registers itself as backend pptx.
//
// The picture is embedded as SVG (PowerPoint 2016 and later, the vector
// graphic is kept) with a PNG for older viewers, rendered by the raster
// backend if a browser is available (otherwise a blank PNG). By default a
// new presentation with one slide (16:9) is created. With the option
// template a slide (option slide) of an existing presentation is replaced
// by the picture, optionally keeping the title of the slide (option
// keeptitle): the picture is placed into the content area of the layout of
// the slide, or below the title.
//
// With the option shapes the picture is drawn with PowerPoint shapes
// instead: rectangles and ellipses as preset shapes, other shapes as free
// forms, texts as text of their shape or as text boxes, straight lines as
// connectors with native line ends where possible. The slide can be edited
// in PowerPoint, but some features are approximated (radial gradients,
// patterns without preset, opacity of groups, inner and outer strokes).
package pptx

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"regexp"
	"strconv"

	"github.com/mandelsoft/picture/internal/ooxml"

	"github.com/mandelsoft/picture/pkg/backends"
	"github.com/mandelsoft/picture/pkg/backends/raster"
	"github.com/mandelsoft/picture/pkg/backends/svg"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Name is the name of the backend.
const Name = "pptx"

// The options of the backend.
const (
	OptTemplate  = "template"
	OptSlide     = "slide"
	OptKeepTitle = "keeptitle"
	OptShapes    = "shapes"
	OptMath      = "math"
)

// Backend is the PowerPoint backend.
var Backend backends.Configurable = backend{}

func init() { backends.Register(Backend) }

type backend struct{}

func (backend) Name() string         { return Name }
func (backend) Extensions() []string { return []string{".pptx"} }

func (backend) Options() []backends.Option {
	return []backends.Option{
		{Name: OptTemplate, Usage: "PowerPoint presentation whose slide (option slide) is replaced by the picture (may be the output file)", Check: checkFile},
		{Name: OptSlide, Usage: "number of the slide of the template replaced by the picture (1 for the first slide)", Check: checkSlide},
		{Name: OptKeepTitle, Usage: "keep the title of the replaced slide, the picture is placed below", Bool: true, Check: checkBool},
		{Name: OptShapes, Usage: "the picture as PowerPoint shapes (editable) instead of an SVG picture", Bool: true, Check: checkBool},
		{Name: OptMath, Usage: "formulas of the shapes: outline (drawn as outlines, default) or omml (editable PowerPoint formulas)", Check: checkMath},
	}
}

func checkFile(v string) error {
	_, err := os.Stat(v)
	return err
}

func checkSlide(v string) error {
	if n, err := strconv.Atoi(v); err != nil || n < 1 {
		return fmt.Errorf("slide number expected, found %q", v)
	}
	return nil
}

func checkMath(v string) error {
	if v != "outline" && v != "omml" {
		return fmt.Errorf("outline or omml expected, found %q", v)
	}
	return nil
}

func checkBool(v string) error {
	_, err := strconv.ParseBool(v)
	return err
}

func (backend) CheckSettings(s map[string]string) error {
	_, template := s[OptTemplate]
	_, slide := s[OptSlide]
	switch {
	case template && !slide:
		return fmt.Errorf("backend %s: option %s: the slide to replace is missing (option %s)", Name, OptTemplate, OptSlide)
	case slide && !template:
		return fmt.Errorf("backend %s: option %s: the presentation is missing (option %s)", Name, OptSlide, OptTemplate)
	case s[OptMath] != "" && s[OptShapes] == "":
		return fmt.Errorf("backend %s: option %s: only for shapes (option %s)", Name, OptMath, OptShapes)
	case s[OptKeepTitle] != "" && !template:
		return fmt.Errorf("backend %s: option %s: only for a slide of a presentation (option %s)", Name, OptKeepTitle, OptTemplate)
	}
	return nil
}

// Settings returns the settings of the backend for a slide of a
// presentation (template) replaced by the picture.
func Settings(template string, slide int, keepTitle bool) map[string]string {
	return map[string]string{OptTemplate: template, OptSlide: strconv.Itoa(slide), OptKeepTitle: strconv.FormatBool(keepTitle)}
}

func (b backend) Render(doc *spec.Document, opts backends.Options) ([]byte, error) {
	if err := backends.CheckSettings(b, opts.Settings); err != nil {
		return nil, err
	}
	s := opts.Settings
	var c content
	if shapes, _ := strconv.ParseBool(s[OptShapes]); shapes {
		sc, err := renderer.Layout(doc, opts.Options)
		if err != nil {
			return nil, err
		}
		c = drawing{scene: sc, name: "picture", omml: s[OptMath] == "omml"}
	} else {
		pic, err := newPicture(doc, opts)
		if err != nil {
			return nil, err
		}
		c = pic
	}
	var data []byte
	var err error
	slide, keepTitle := 1, false
	if t, ok := s[OptTemplate]; ok {
		if data, err = os.ReadFile(t); err != nil {
			return nil, err
		}
		slide, _ = strconv.Atoi(s[OptSlide])
		keepTitle, _ = strconv.ParseBool(s[OptKeepTitle])
	} else {
		data = newPresentation(ooxml.DefaultWidth, ooxml.DefaultHeight, "")
	}
	p, err := ooxml.Open(data)
	if err != nil {
		return nil, err
	}
	if err := replaceSlide(p, slide, keepTitle, c); err != nil {
		if t, ok := s[OptTemplate]; ok {
			return nil, fmt.Errorf("%s: %w", t, err)
		}
		return nil, err
	}
	return p.Bytes()
}

var sizeExp = regexp.MustCompile(`<svg[^>]*\swidth="([0-9.]+)"[^>]*\sheight="([0-9.]+)"`)

// newPicture renders the picture: SVG and PNG.
func newPicture(doc *spec.Document, opts backends.Options) (picture, error) {
	data, err := svg.Render(doc, opts)
	if err != nil {
		return picture{}, err
	}
	m := sizeExp.FindSubmatch(data)
	if m == nil {
		return picture{}, fmt.Errorf("no size of the SVG found")
	}
	pic := picture{svg: data}
	pic.width, _ = strconv.ParseFloat(string(m[1]), 64)
	pic.height, _ = strconv.ParseFloat(string(m[2]), 64)
	if pic.width <= 0 || pic.height <= 0 {
		return picture{}, fmt.Errorf("empty picture")
	}
	scale := max(opts.Scale, 2)
	if _, err := raster.Browser(); err == nil {
		if pic.png, err = raster.Rasterize(data, raster.PNG, scale, 0); err != nil {
			return picture{}, err
		}
	} else {
		var b bytes.Buffer
		png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 1, 1)))
		pic.png = b.Bytes()
	}
	return pic, nil
}
