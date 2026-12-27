# picture as a Go library

The generator is a set of Go packages: everything the command line tool
does, a Go program can do as well, from a description in one of the text
formats or from a description composed in Go. This page shows how the
packages work together; the description itself is documented in the
[main README](../README.md).

<!-- toc -->
- [Packages]({{lib-packages}})
- [Rendering a description]({{lib-rendering-a-description}})
- [Formats by name or file]({{lib-formats}})
- [Converting descriptions]({{lib-converting-descriptions}})
- [Composing descriptions in Go]({{lib-composing-in-go}})
- [Errors]({{lib-errors}})
<!-- /toc -->

{{lib-packages}}
## Packages

| package | purpose |
|---------|---------|
| [pkg/spec](spec) | the model of a description (`spec.Document`), parsing of the YAML representation |
| [pkg/svgpath](svgpath) | the conversion of SVG images into paths (images with `vector: true`, which can be warped) |
| [pkg/renderer](renderer) | the layout and the SVG output (`renderer.Render`), the layout as a scene of shapes (`renderer.Layout`) for other backends |
| [pkg/frontends](frontends) | the registry of the description formats: [yaml](frontends/yaml), [pic](frontends/pic/README.md), [json](frontends/json), [pptx](frontends/pptx) (import of PowerPoint slides) |
| [pkg/frontends/composer](frontends/composer/README.md) | the Go frontend: composing descriptions in Go |
| [pkg/library](library) | the components of the library as Go functions for the composer |
| [pkg/backends](backends) | the registry of the output formats: [svg](backends/svg), [raster](backends/raster) (PNG, JPEG), [pptx](backends/pptx) |
| [pkg/help](help) | the help texts of the fields and terms (as `picture --help`) |

The frontends and backends register themselves when their packages are
imported: a program selects the formats it supports by its imports.

{{lib-rendering-a-description}}
## Rendering a description

The shortest way from a YAML description to SVG:

```go
import "github.com/mandelsoft/picture/pkg/frontends/yaml"

svg, err := yaml.Render([]byte("elements:\n  - {type: box, text: Hello}\n"))
```

`renderer.Options` (optional last argument) gives the directory relative
paths of font files are resolved against (`BaseDir`), the font check
script (`FontCheck`) and the source positions in the SVG for editors
(`SourcePositions`).

{{lib-formats}}
## Formats by name or file

With the registries, a program handles all imported formats the same way:
the frontend parses the description into a `*spec.Document`, the backend
renders it.

```go
import (
	"github.com/mandelsoft/picture/pkg/backends"
	_ "github.com/mandelsoft/picture/pkg/backends/pptx"
	_ "github.com/mandelsoft/picture/pkg/backends/raster"
	_ "github.com/mandelsoft/picture/pkg/backends/svg"
	"github.com/mandelsoft/picture/pkg/frontends"
	_ "github.com/mandelsoft/picture/pkg/frontends/pic"
	_ "github.com/mandelsoft/picture/pkg/frontends/yaml"
	"github.com/mandelsoft/picture/pkg/renderer"
)

src, err := os.ReadFile("examples/flash.yaml")
fe, ok := frontends.ForFile("examples/flash.yaml")     // or frontends.Lookup("pic")
doc, err := frontends.ParseIn(fe, src, nil, "examples") // includes relative to the directory

be, ok := backends.Lookup("png")                        // or backends.ForFile("out.png")
png, err := be.Render(doc, backends.Options{
	Options: renderer.Options{BaseDir: "examples"},
	Scale:   2,
})
```

`backends.Options` adds the scale of raster images, the JPEG quality and
the settings of the options of a backend by name (as `-O name=value` on
the command line), checked by the backend:

| backend | settings |
|---------|----------|
| `pptx` | `shapes=true`: shapes instead of a picture; `template`, `slide`, `keepTitle`: a slide of a presentation replaced by the picture (`pptx.Settings(template, slide, keepTitle)`) |

`frontends.OptionsOf` and `backends.OptionsOf` list the options of a format.
The raster backends render the SVG with a headless browser (Chrome or Edge,
see `raster.Browser`).

{{lib-converting-descriptions}}
## Converting descriptions

Every frontend also writes descriptions, so descriptions can be converted
between all formats:

```go
pf, _ := frontends.Lookup("pic")
yf, _ := frontends.Lookup("yaml")
out, err := frontends.Convert([]byte("a: box \"A\"\nb: circle at a.e + (60,0)\narrow from a.* to b.*\n"), pf, yf)
```

`frontends.ResolveWith` writes a self-contained description (includes and
files resolved), `frontends.ConvertWith` takes the settings of the source
frontend.

{{lib-composing-in-go}}
## Composing descriptions in Go

Package [composer](frontends/composer/README.md) builds descriptions with Go
types for all element types and values, typed expressions and points; the
components of the library are offered by package [library](library) (see the
Go sections of the [library](../lib) READMEs). A composed description is
rendered directly or handed to any backend as a `*spec.Document`:

```go
import (
	"github.com/mandelsoft/picture/pkg/frontends/composer"
	"github.com/mandelsoft/picture/pkg/library"
)

d := composer.New().Background("white").Margin(20)
a := d.Box("a").Size(100, 50).Text("Start").Fill("gold")
library.Cloud(d, "net").Label("Internet").At(a.Anchor("e").Offset(160, 0))
d.Connect(a.Clip(), d.Pt("net.*"))

svg, err := d.Render()  // SVG
doc, err := d.Document() // *spec.Document for the backends
y, err := d.YAML()       // the YAML representation
p, err := d.PIC()        // the PIC like format

pp, _ := backends.Lookup("pptx")
deck, err := pp.Render(doc, backends.Options{Settings: map[string]string{"shapes": "true"}})
```

All examples of the main README are also given as Go programs, see the
[list of the Go examples]({{composer-examples}}).

{{lib-errors}}
## Errors

The errors of parsing and rendering carry the position in the description
(file, line and column) and their context, like a call stack (see
[Error messages]({{error-messages}})). `spec.SetFile(err, name)`
sets the file name for descriptions not read from a file.
