package raster

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"

	"github.com/mandelsoft/picture/pkg/backends"
	"github.com/mandelsoft/picture/pkg/backends/svg"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Raster formats.
const (
	PNG  = "png"
	JPEG = "jpeg"
)

// The backends.
var (
	PNGBackend  backends.Backend = backend{PNG, []string{".png"}}
	JPEGBackend backends.Backend = backend{JPEG, []string{".jpg", ".jpeg"}}
)

func init() {
	backends.Register(PNGBackend)
	backends.Register(JPEGBackend)
}

type backend struct {
	name string
	exts []string
}

func (b backend) Name() string         { return b.name }
func (b backend) Extensions() []string { return b.exts }

func (b backend) Render(doc *spec.Document, opts backends.Options) ([]byte, error) {
	if err := backends.CheckSettings(b, opts.Settings); err != nil {
		return nil, err
	}
	data, err := svg.Render(doc, opts)
	if err != nil {
		return nil, err
	}
	scale, quality := opts.Scale, opts.Quality
	if scale == 0 {
		scale = 1
	}
	if quality == 0 {
		quality = 90
	}
	return Rasterize(data, b.name, scale, quality)
}

// Rasterize converts an SVG document to PNG or JPEG with the device scale
// factor scale. quality is the JPEG quality (1-100). The background is
// white.
func Rasterize(svg []byte, format string, scale float64, quality int) ([]byte, error) {
	if format != PNG && format != JPEG {
		return nil, fmt.Errorf("no raster format: %q", format)
	}
	if scale <= 0 {
		return nil, fmt.Errorf("invalid scale %g", scale)
	}
	if format == JPEG && (quality < 1 || quality > 100) {
		return nil, fmt.Errorf("invalid JPEG quality %d (1-100)", quality)
	}
	dir, err := os.MkdirTemp("", "picture-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in := filepath.Join(dir, "picture.svg")
	out := filepath.Join(dir, "picture.png")
	if err := os.WriteFile(in, svg, 0o600); err != nil {
		return nil, err
	}
	if err := Convert(in, out, scale); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(out)
	if err != nil || format == PNG {
		return data, err
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
