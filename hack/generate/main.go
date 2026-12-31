// Command generate renders the examples (examples/*.yaml,
// examples/*/*.yaml) and the logo (logo/*.yaml) to SVG and converts the
// SVGs to PNG for the documentation. It is run by go generate in the root
// of the module. SVG files are only written if their content changes, PNG
// files only if they are missing or older than their SVG (see -force).
//
// It writes the PIC version of every example next to it (examples/x.pic,
// converted from the YAML description), except for PIC files written by
// hand (without the generated marker in the first line). The examples
// written by hand in the PIC like format (examples/pic/*.pic) are rendered
// to SVG like the YAML descriptions.
//
// It writes the help topics of package help (pkg/help/topics: the comments
// of the fields of pkg/spec by type and the terms of the tables of
// docsrc/README.md, one file per topic; topics written by hand are kept).
//
// It also updates the table of the PIC examples in
// docsrc/pkg/frontends/pic/README.md and docsrc/pkg/frontends/composer/README.md
// and the tables of contents of docsrc/README.md and
// docsrc/pkg/frontends/pic/README.md.
//
//	go run ./hack/generate [-scale f] [-force] [-nopng]
//
// The PNG conversion needs Chrome or Chromium (see CHROME); the device
// scale factor can also be set by the environment variable PNG_SCALE.
package main

import (
	"bytes"
	"flag"
	"fmt"
	yamlfe "github.com/mandelsoft/picture/pkg/frontends/yaml"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/internal/urlload"
	"github.com/mandelsoft/picture/pkg/backends/raster"
	"github.com/mandelsoft/picture/pkg/frontends/pic"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

var patterns = []string{"examples/*.yaml", "examples/*/*.yaml", "examples/pic/*.pic", "logo/*.yaml"}

func main() {
	// the library of the repository (run in its root)
	spec.LibraryDirs = append(spec.LibraryDirs, "lib")
	// images given by URLs (detailed flags of the library flags)
	spec.URLLoader = urlload.Load
	scale := 1.0
	if s := os.Getenv("PNG_SCALE"); s != "" {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			fail(fmt.Errorf("PNG_SCALE: %w", err))
		}
		scale = v
	}
	flag.Float64Var(&scale, "scale", scale, "device scale factor of the PNGs")
	force := flag.Bool("force", false, "convert all SVGs to PNG")
	nopng := flag.Bool("nopng", false, "do not convert the SVGs to PNG")
	flag.Parse()

	var files []string
	for _, p := range patterns {
		m, err := filepath.Glob(p)
		if err != nil {
			fail(err)
		}
		files = append(files, m...)
	}
	svgs, pngs, pics := 0, 0, 0
	for _, f := range files {
		changed, err := render(f)
		if err != nil {
			fail(err)
		}
		if changed {
			svgs++
		}
		if filepath.Ext(f) == ".pic" {
			// written by hand: no PIC version, no PNG for the documentation
			continue
		}
		if strings.HasPrefix(filepath.ToSlash(f), "examples/") {
			changed, err := writePIC(f)
			if err != nil {
				fail(err)
			}
			if changed {
				pics++
			}
		}
		if *nopng {
			continue
		}
		svg := strings.TrimSuffix(f, filepath.Ext(f)) + ".svg"
		png := strings.TrimSuffix(f, filepath.Ext(f)) + ".png"
		if *force || stale(png, svg) {
			if err := raster.Convert(svg, png, scale); err != nil {
				fail(err)
			}
			pngs++
		}
	}
	fmt.Printf("%d descriptions: %d SVG, %d PNG and %d PIC files written\n", len(files), svgs, pngs, pics)
	if written, removed, err := writeHelp("pkg/help/topics"); err != nil {
		fail(err)
	} else if written+removed > 0 {
		fmt.Printf("help topics: %d written, %d removed\n", written, removed)
	}
	for _, t := range []struct{ file, ext string }{
		{"docsrc/pkg/frontends/pic/README.md", ".pic"},
		{"docsrc/pkg/frontends/composer/README.md", ".go"},
	} {
		if changed, err := examplesTable(t.file, t.ext); err != nil {
			fail(err)
		} else if changed {
			fmt.Printf("table of the examples of %s updated\n", t.file)
		}
	}
	if dirs, err := filepath.Glob("lib/std/*"); err != nil {
		fail(err)
	} else {
		for _, d := range dirs {
			if st, err := os.Stat(filepath.Join(d, "piclib.yaml")); err != nil || st.IsDir() {
				continue
			}
			if changed, err := libraryComponents(d); err != nil {
				fail(err)
			} else if changed {
				fmt.Printf("components of %s written\n", d)
			}
		}
	}
	if changed, err := writeIDEWords("ide/goland/src/main/resources/picture-pic/words.txt"); err != nil {
		fail(err)
	} else if changed {
		fmt.Println("words of the PIC format for the GoLand plugin written")
	}
	for _, f := range []string{"docsrc/README.md", "docsrc/pkg/frontends/pic/README.md", "docsrc/pkg/README.md"} {
		changed, err := toc(f)
		if err != nil {
			fail(err)
		}
		if changed {
			fmt.Printf("table of contents of %s updated\n", f)
		}
	}
}

// render renders a description to SVG and reports whether the SVG file
// changed.
func render(file string) (bool, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return false, err
	}
	opts := renderer.Options{BaseDir: filepath.Dir(file)}
	var svg []byte
	if filepath.Ext(file) == ".pic" {
		var doc *spec.Document
		if doc, err = pic.Parse(data); err == nil {
			svg, err = renderer.Render(doc, opts)
		}
	} else {
		svg, err = yamlfe.Render(data, opts)
	}
	if err != nil {
		spec.SetFile(err, file)
		return false, err
	}
	out := strings.TrimSuffix(file, filepath.Ext(file)) + ".svg"
	if old, err := os.ReadFile(out); err == nil && bytes.Equal(old, svg) {
		return false, nil
	}
	return true, os.WriteFile(out, svg, 0o644)
}

// stale reports whether the file out is missing or older than in.
func stale(out, in string) bool {
	o, err := os.Stat(out)
	if err != nil {
		return true
	}
	i, err := os.Stat(in)
	return err != nil || o.ModTime().Before(i.ModTime())
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	os.Exit(1)
}

// picMarker starts the PIC versions of the examples written by generate.
// PIC files of examples without it are written by hand and kept.
const picMarker = "# Generated by go generate (hack/generate) from "

// writePIC writes the PIC version of an example next to it (converted from
// the YAML description) and reports whether the file changed. An existing
// PIC file without the marker is written by hand and kept.
func writePIC(file string) (bool, error) {
	out := strings.TrimSuffix(file, filepath.Ext(file)) + ".pic"
	old, err := os.ReadFile(out)
	if err == nil && !bytes.HasPrefix(old, []byte(picMarker)) {
		return false, nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return false, err
	}
	src, err := pic.FromYAMLText(data)
	if err != nil {
		spec.SetFile(err, file)
		return false, err
	}
	src = append([]byte(picMarker+filepath.Base(file)+", do not edit.\n"), src...)
	if bytes.Equal(old, src) {
		return false, nil
	}
	return true, os.WriteFile(out, src, 0o644)
}
