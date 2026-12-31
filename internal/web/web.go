// Package web is the rendering of descriptions in the browser (see
// cmd/picture-wasm and web/README.md): it renders a description given as
// text without file system. Included descriptions are taken from the
// library (loaded by URL from a copy of the directory lib, see
// Options.Library) or loaded by URLs (by JavaScript, see
// Options.Includes),
// like images given by URLs; other images and font files must be given as
// data URIs: descriptions converted with picture -resolve are self-contained.
package web

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mandelsoft/picture/pkg/backends"
	"github.com/mandelsoft/picture/pkg/frontends"
	"github.com/mandelsoft/picture/pkg/help"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"

	// the output formats
	_ "github.com/mandelsoft/picture/pkg/backends/pptx"
	_ "github.com/mandelsoft/picture/pkg/backends/svg"

	// the description formats
	_ "github.com/mandelsoft/picture/pkg/frontends/json"
	_ "github.com/mandelsoft/picture/pkg/frontends/pic"
	_ "github.com/mandelsoft/picture/pkg/frontends/yaml"
)

// Options are the options of Render.
type Options struct {
	// Input is the description format: json (default), yaml or pic.
	Input string
	// Format is the output format: svg (default) or pptx.
	Format string
	// FontCheck embeds the script reporting texts whose rendered size
	// differs from the computed size (SVG).
	FontCheck bool
	// SourcePositions adds the source positions of the elements to the SVG
	// (data-src="line:column", see renderer.Options.SourcePositions).
	SourcePositions bool
	// Settings are the options of the backend (name=value).
	Settings map[string]string
	// Base is the URL of the description: relative includes are URLs
	// relative to it (the page in the browser).
	Base string
	// Includes are the included descriptions and images given by URLs that
	// have been loaded (by JavaScript) by URL: texts, binary images as data
	// URIs.
	Includes map[string]string
	// Library is the URL of the library (a copy of the directory lib) for
	// the entries not built in (the browser version embeds none, see
	// spec.LibraryURL); default: lib/ relative to Base.
	Library string
	// Absent are the URLs that do not exist (HTTP 404): the next possible
	// file is tried (the index of a library, then its description).
	Absent []string
	// Loaded, if set, gets the URLs of Includes used by the description
	// (also for errors): the editor offers the documentation of the
	// library entries used.
	Loaded *[]string
}

// MissingError is the error of Render for included descriptions and images
// given by URLs that are not loaded (see Options.Includes): they must be loaded and
// the description rendered again.
type MissingError struct {
	URLs []string
}

func (e *MissingError) Error() string {
	return "included descriptions or images not loaded: " + strings.Join(e.URLs, ", ")
}

// Formats returns the description formats and the output formats.
func Formats() ([]string, []string) { return frontends.Names(), backends.Names() }

// Render renders a description.
func Render(src []byte, o Options) ([]byte, error) {
	in := o.Input
	if in == "" {
		in = "json"
	}
	f, ok := frontends.Lookup(strings.ToLower(in))
	if !ok {
		return nil, fmt.Errorf("unknown description format %q (%s)", in, strings.Join(frontends.Names(), ", "))
	}
	out := o.Format
	if out == "" {
		out = "svg"
	}
	b, ok := backends.Lookup(strings.ToLower(out))
	if !ok {
		return nil, fmt.Errorf("unknown output format %q (%s)", out, strings.Join(backends.Names(), ", "))
	}
	var missing []string
	spec.URLLoader = func(url string) ([]byte, error) {
		if slices.Contains(o.Absent, url) {
			return nil, fmt.Errorf("%s: %w", url, spec.ErrNotFound)
		}
		if s, ok := o.Includes[url]; ok {
			if o.Loaded != nil && !slices.Contains(*o.Loaded, url) {
				*o.Loaded = append(*o.Loaded, url)
			}
			return []byte(s), nil
		}
		if !slices.Contains(missing, url) {
			missing = append(missing, url)
		}
		return nil, fmt.Errorf("not loaded")
	}
	dir := ""
	if spec.IsURL(o.Base) {
		dir = o.Base
		if i := strings.LastIndex(dir, "/"); i >= 0 {
			dir = dir[:i+1]
		}
	}
	spec.LibraryURL = o.Library
	if spec.LibraryURL == "" && dir != "" {
		spec.LibraryURL = dir + "lib/"
	}
	doc, err := frontends.ParseIn(f, src, nil, dir)
	if len(missing) > 0 {
		return nil, &MissingError{URLs: missing}
	}
	if err != nil {
		return nil, err
	}
	res, err := b.Render(doc, backends.Options{Options: renderer.Options{FontCheck: o.FontCheck, SourcePositions: o.SourcePositions}, Settings: o.Settings})
	if len(missing) > 0 {
		return nil, &MissingError{URLs: missing}
	}
	return res, err
}

// Convert converts a description from one format into another (default
// json into yaml).
func Convert(src []byte, input, output string) ([]byte, error) {
	if input == "" {
		input = "json"
	}
	if output == "" {
		output = "yaml"
	}
	from, ok := frontends.Lookup(strings.ToLower(input))
	if !ok {
		return nil, fmt.Errorf("unknown description format %q (%s)", input, strings.Join(frontends.Names(), ", "))
	}
	to, ok := frontends.Lookup(strings.ToLower(output))
	if !ok {
		return nil, fmt.Errorf("unknown description format %q (%s)", output, strings.Join(frontends.Names(), ", "))
	}
	return frontends.Convert(src, from, to)
}

// Help returns the help index (JSON, see package help).
func Help() []byte { return help.JSON() }
