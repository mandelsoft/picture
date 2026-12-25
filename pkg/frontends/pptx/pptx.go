// Package pptx is the PowerPoint frontend: it translates a slide of a
// presentation into a description, keeping it as close to the original
// as possible. It registers itself as frontend pptx (options slide and
// titles).
//
// Shapes become elements with their position, size and rotation:
// rectangles, rounded rectangles, ellipses and diamonds their element
// types, other preset shapes (triangles, polygons, stars, arrows, flow
// chart symbols) and free forms polygons with the outline of PowerPoint.
// Lines and connectors become lines with their line ends; connectors
// attached to rectangles or diamonds refer to their anchors. Fills (colors,
// gradients, patterns), lines (width, color, dashes), shadows and texts
// (font, size, color, bold, italic, alignment and anchor) are translated,
// resolving the colors and format styles of the theme. Groups are
// flattened. Titles and subtitles are omitted (option titles keeps them),
// as are dates, footers and slide numbers. The picture has the size of the
// slide (option crop crops it to its elements).
//
// Not translated (listed as comment of the elements): pictures, tables,
// charts, SmartArt, 3D and other effects than outer shadows, automatic
// line wrapping and preset shapes without polygon outline (drawn as
// rectangles).
//
// Writing (FromYAML) renders the description into a new presentation with
// PowerPoint shapes (backend pptx with option shapes).
package pptx

import (
	"fmt"
	"strconv"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/backends"
	pptxbe "github.com/mandelsoft/picture/pkg/backends/pptx"
	"github.com/mandelsoft/picture/pkg/frontends"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Name is the name of the frontend.
const Name = "pptx"

// The options of the frontend.
const (
	OptSlide  = "slide"
	OptTitles = "titles"
	OptCrop   = "crop"
)

// Frontend is the PowerPoint frontend.
var Frontend frontends.Configurable = frontend{}

func init() { frontends.Register(Frontend) }

type frontend struct{}

func (frontend) Name() string         { return Name }
func (frontend) Extensions() []string { return []string{".pptx"} }

func (frontend) Options() []frontends.Option {
	return []frontends.Option{
		{Name: OptSlide, Usage: "number of the slide (default 1)", Check: func(v string) error {
			if n, err := strconv.Atoi(v); err != nil || n < 1 {
				return fmt.Errorf("slide number expected, found %q", v)
			}
			return nil
		}},
		{Name: OptTitles, Usage: "keep the title and the subtitle of the slide", Bool: true, Check: func(v string) error {
			_, err := strconv.ParseBool(v)
			return err
		}},
		{Name: OptCrop, Usage: "crop the picture to its elements instead of the size of the slide", Bool: true, Check: func(v string) error {
			_, err := strconv.ParseBool(v)
			return err
		}},
	}
}

func (frontend) CheckSettings(map[string]string) error { return nil }

func (f frontend) Parse(src []byte) (*spec.Document, error) {
	return frontends.Parse(f, src, nil)
}

func (f frontend) ToYAML(src []byte) (*yaml.Node, error) { return f.ToYAMLWith(src, nil) }

func (frontend) ToYAMLWith(src []byte, s map[string]string) (*yaml.Node, error) {
	slide := 1
	if v, ok := s[OptSlide]; ok {
		slide, _ = strconv.Atoi(v)
	}
	titles, _ := strconv.ParseBool(s[OptTitles])
	crop, _ := strconv.ParseBool(s[OptCrop])
	return readSlide(src, slide, titles, crop)
}

// FromYAML renders a description into a presentation with PowerPoint
// shapes.
func (frontend) FromYAML(n *yaml.Node) ([]byte, error) {
	doc, err := spec.ParseNode(n)
	if err != nil {
		return nil, err
	}
	return pptxbe.Backend.Render(doc, backends.Options{Settings: map[string]string{pptxbe.OptShapes: "true"}})
}

// ReadSlide translates a slide (1-based) of a presentation into the YAML
// representation of a description.
func ReadSlide(src []byte, slide int, titles, crop bool) (*yaml.Node, error) {
	return readSlide(src, slide, titles, crop)
}
