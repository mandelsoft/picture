<img src="logo/logo.svg" alt="picture" width="360">

# picture

**[▶ Try it in the playground](https://mandelsoft.github.io/picture/editor.html)**:
edit a description and see the picture while typing, with help and
documentation beside it, or browse the
[examples](https://mandelsoft.github.io/picture/index.html), all in the
browser.

**[▶ GoLand plugin](ide/goland/README.md)**: the picture beside the
description in the IDE, rendered while typing, errors marked in the text,
a click on an element jumps to its description, also into included files
and the library (build it with `make goland`, install the zip from
`ide/goland/build/distributions`).

**▶ Local editor**: `make edit FILE=diagram.yaml` opens a file in the
browser editor and saves into it ([Local editor](web/README.md#web-local-editor)).

A few lines of YAML describe a picture: elements placed relative to each
other, arrows clipped at their borders, styles, types and components from
the library.

```yaml
{{include}{../examples/intro.yaml}}
```

<p align="center"><img src="examples/intro.png" alt="intro"></p>

> This project is developed and maintained with
> [Claude Code](https://claude.com/claude-code), Anthropic's AI coding
> assistant.

<!-- toc -->
  - [Help and browser]({{help-and-browser}})
- [Example]({{example}})
- [Coordinates]({{coordinates}})
- [Lengths]({{lengths}})
- [Document]({{document}})
- [Elements]({{elements}})
  - [Placement]({{placement}})
  - [Captions]({{captions}})
  - [Enclosing other elements]({{enclosing-other-elements}})
  - [Drawing order]({{drawing-order}})
- [Element types]({{element-types}})
- [Anchors]({{anchors}})
  - [Anchors of shapes]({{shape-anchors}})
  - [Anchors of lines]({{line-anchors}})
  - [Anchors of rotated elements]({{anchors-of-rotated-elements}})
  - [Further anchors]({{further-anchors}})
- [Shape elements]({{shape-elements}})
  - [Size from the label]({{autosize}})
    - [Who adapts]({{fit}})
  - [Rectangle]({{rectangle}})
  - [Square]({{square}})
  - [Circle]({{circle}})
  - [Ellipse]({{ellipse}})
  - [Triangle]({{triangle}})
  - [Trapezoid]({{trapezoid}})
  - [Diamond]({{diamond}})
  - [Polygon]({{polygon}})
  - [Star]({{star}})
  - [Path]({{path}})
  - [Image]({{image}})
  - [Text element]({{text-element}})
  - [Curved text]({{curved-text}})
  - [Point]({{point}})
- [Modifications of elements]({{element-modifications}})
  - [Rendering fields]({{rendering-fields}})
    - [Smooth outlines]({{smooth-outlines}})
    - [Sectors]({{sectors}})
    - [Crop]({{crop}})
    - [Warped shapes]({{warped-shapes}})
      - [Texts of warped and distorted shapes]({{texts-of-warped-shapes}})
    - [Distorted shapes]({{distorted-shapes}})
    - [Mirroring]({{flip}})
    - [Projections]({{projections}})
      - [Anchors of warped and distorted elements]({{anchor-base}})
  - [Modifying nested elements]({{modifying-nested-elements}})
    - [Upright elements]({{upright-elements}})
    - [Resizable elements]({{resizable-elements}})
    - [Not warpable elements]({{warpable-elements}})
- [Grouping elements]({{grouping-elements}})
  - [Group]({{group}})
  - [Union]({{union}})
  - [Cut and intersection]({{cut}})
  - [Align]({{align}})
  - [Table]({{table}})
  - [Tree]({{tree}})
  - [Graph]({{graph}})
    - [Groups of nodes]({{groups-of-nodes}})
    - [Nested groups]({{nested-groups}})
    - [Closed groups]({{closed-groups}})
- [Lines, arrows and connectors]({{lines-arrows-connectors}})
  - [Line]({{line}})
    - [Arcs]({{arcs}})
    - [Bowed lines]({{bowed-lines}})
    - [Arrow]({{arrow}})
    - [Hotspot and clipping]({{hotspot-and-clipping}})
    - [Connectors]({{connectors}})
    - [Clipping]({{clipping}})
    - [Block arrows]({{block-arrows}})
    - [Branched lines]({{branched-lines}})
    - [Flash lines]({{flash-lines}})
    - [Tapered lines]({{tapered-lines}})
    - [Shapes between two points]({{shapes-between}})
    - [Loops]({{loops}})
    - [Lanes]({{lanes}})
  - [Texts of lines]({{texts-of-lines}})
    - [Texts following lines]({{texts-following-lines}})
- [Definitions]({{definitions}})
  - [Components]({{components}})
    - [Typed parameters]({{typed-parameters}})
    - [Element references]({{element-references}})
    - [Components between two points]({{components-between}})
    - [Exports]({{exports}})
    - [Measuring elements]({{measuring-elements}})
    - [Recursion]({{recursion}})
    - [Local components]({{local-components}})
  - [Scopes]({{scopes}})
    - [Scopes from components]({{scopes-from-components}})
  - [Include and library]({{include-and-library}})
    - [Libraries and search roots]({{libraries-and-search-roots}})
  - [Styles]({{styles}})
    - [Style scopes]({{style-scopes}})
    - [Restyle]({{restyle}})
    - [Classes]({{classes}})
    - [Types]({{types}})
  - [Variables and expressions]({{variables-and-expressions}})
    - [Variables]({{variables}})
    - [Expressions]({{expressions}})
      - [Numbers, ratios, lengths and angles]({{value-types}})
    - [Built-in functions]({{built-in-functions}})
      - [Colors]({{color-functions}})
      - [Functions]({{functions}})
    - [User defined functions]({{user-defined-functions}})
    - [Repeat and conditions]({{repeat-and-conditions}})
- [Points]({{points}})
- [Corners]({{corners}})
- [Stroke]({{stroke}})
  - [Gradients along lines and fades]({{gradients-along-lines}})
- [Fill]({{fill}})
  - [Element patterns]({{element-patterns}})
- [Colors]({{colors}})
- [Shadow, glow and opacity]({{shadow-and-opacity}})
  - [Blur]({{blur}})
    - [Blur gradients]({{blur-gradients}})
    - [Gradient geometry]({{gradient-geometry}})
  - [Lens]({{lens}})
- [Text]({{text}})
  - [Elements as labels]({{elements-as-labels}})
  - [Formatted texts]({{formatted-texts}})
    - [Formulas]({{formulas}})
- [Fonts]({{fonts}})
- [PIC like format]({{pic-like-format}})
- [Go API]({{go-api}})
  - [Descriptions as Go components]({{go-components}})
- [Versions]({{versions}})
  - [Format version]({{format-version}})
  - [Versions of libraries]({{versions-of-libraries}})
- [Error messages]({{error-messages}})
- [Development]({{development}})
- [License]({{license}})
- [Libraries]({{libraries}})
  - [Library: cloud]({{library-cloud}})
  - [Library: database]({{library-database}})
  - [Library: document]({{library-document}})
  - [Library: note]({{library-note}})
  - [Library: callout]({{library-callout}})
  - [Library: scroll]({{library-scroll}})
  - [Library: seal]({{library-seal}})
  - [Library: paperclip]({{library-paperclip}})
  - [Library: actor]({{library-actor}})
  - [Library: chevron]({{library-chevron}})
  - [Library: heart]({{library-heart}})
  - [Library: prohibition]({{library-prohibition}})
  - [Library: bulb]({{library-bulb}})
  - [Library: magnifier]({{library-magnifier}})
  - [Library: globe]({{library-globe}})
  - [Library: countries]({{library-countries}})
  - [Library: hierarchy]({{library-hierarchy}})
  - [Library: flag]({{library-flag}})
  - [Library: flags]({{library-flags}})
  - [Library: k8s]({{library-k8s}})
  - [Library: puzzle]({{library-puzzle}})
  - [Library: pictureicon]({{library-pictureicon}})
<!-- /toc -->

`picture` renders a YAML description of a drawing to SVG. Elements are basic
shapes, lines and texts, positioned absolutely or relative to each other
(similar to the classic Unix tool PIC).

Try it in the browser: the **[playground](https://mandelsoft.github.io/picture/editor.html)**
(an editor rendering while typing) and the
[examples](https://mandelsoft.github.io/picture/index.html).

```
go install github.com/mandelsoft/picture/cmd/picture@latest

picture drawing.yaml            # writes drawing.svg
picture -o out.svg drawing.yaml
picture < drawing.yaml > out.svg
picture -patterns               # list fill patterns
picture -fontcheck drawing.yaml # embed a check of the text sizes, see Fonts

picture -o drawing.png drawing.yaml         # PNG, format by the file extension
picture -format jpeg -scale 2 drawing.yaml  # writes drawing.jpg, 2 pixels per unit

picture drawing.pic             # the PIC like format, see below
picture -format pic drawing.yaml # convert to the PIC like format (drawing.pic)
picture -o drawing.yaml drawing.pic # convert to YAML

picture -o deck.pptx drawing.yaml          # PowerPoint presentation with one slide
picture -o deck.pptx -O template=deck.pptx -O slide=3 -O keeptitle drawing.yaml
                                           # replace slide 3 of deck.pptx, keep its title
picture -o deck.pptx -O shapes drawing.yaml # PowerPoint shapes instead of a picture

picture -o slide.yaml deck.pptx             # translate slide 1 of a presentation
picture -I slide=3 -I titles -o slide.pic deck.pptx
                                           # slide 3 with title, as PIC like format

picture -resolve -format json drawing.yaml # self-contained JSON (includes, images, fonts)
picture -o diagrams/pipeline.go drawing.yaml # the drawing as Go component, see Go API
picture --help elements                    # help: element types, fields, functions, values
picture --help rect                        # an element type with an example
picture --help element/corners             # a field of a type

PICTURE_STDLIB=lib picture examples/lib/cloud.yaml
                                           # in a clone: the standard library of the clone
PICTURE_LIB=~/pics picture drawing.yaml    # own libraries (team/shapes) in ~/pics
```

The standard library (`include: [std/cloud]`) is loaded from GitHub Pages
(the version of `main`) unless `PICTURE_STDLIB` names a copy: in a clone
of the repository `PICTURE_STDLIB=lib` renders with its own `lib`, also
changed entries (see [Libraries and search roots]({{libraries-and-search-roots}})).

The output format is a backend (`-format svg|png|jpeg`, or the extension
of the output file), or a description format (`-format yaml|pic|json|pptx`) to convert
the description (`pptx` is the backend; it converts with option `shapes`), or `go`
for a [Go component]({{go-components}}); the input format (`-input yaml|pic|json|pptx`) is taken from the
extension of the input file, else YAML. The formats are the registered
[frontends](pkg/frontends/frontends.go) and
[backends](pkg/backends/backends.go), the command checks the option values
against their registries.

Backends have specific options, given by `-O name=value` (`-O name` for a
flag) and checked by the backend (listed by `picture -h`). The backend
`pptx` creates a PowerPoint presentation with the picture on one slide
(16:9), or replaces a slide of a presentation:

{{pptx-options}}

| option | meaning |
|--------|---------|
| `template=file` | the presentation whose slide is replaced (may be the output file) |
| `slide=n` | the number of the slide to replace (1 for the first slide) |
| `keeptitle` | keep the title of the slide: the picture is placed into the content area of the layout of the slide, or below the title |
| `shapes` | draw the picture with PowerPoint shapes, editable in PowerPoint |
| `math` | with `shapes`: [formulas](#formulas) as outlines (`outline`, default, looks like the SVG) or as PowerPoint formulas (`omml`, editable in PowerPoint) |

By default the picture is embedded as SVG (with a PNG for viewers before
PowerPoint 2016, rendered if a browser is available): it stays a vector
graphic, but it is one picture. With `shapes` it is drawn with PowerPoint
shapes in one group: rectangles, ellipses and free forms with their texts,
connectors with PowerPoint line ends (other line ends as free forms),
colors, gradients, patterns, dashes and shadows. Elements made of several
shapes (components, groups, shapes and lines with separate texts, the
characters of texts following curves) are groups of their own, so that
they can be moved as a whole. Straight lines and manhattan lines with up
to three bends become connectors (manhattan lines bent connectors)
attached to the shapes at their ends (an anchor or clip mode), so that
they follow the shapes moved in PowerPoint: PowerPoint has connection
sites instead of anchors and does not clip. The ends become connection
sites of free forms, for rectangles and ellipses only the sites of
PowerPoint are possible (the middles of the sides, for ellipses also the
points at 45°); other ends at them are not attached. The frontend reads
the attachments as anchors or clip mode. A picture with the size of
the slide covers the slide, others are fitted into it with a margin.

The frontend `pptx` reads PowerPoint slides: it translates a slide of a presentation into a
description, as close to the original as possible (options by `-I
name=value`):

{{pptx-import-options}}

| option | meaning |
|--------|---------|
| `slide=n` | the number of the slide (default 1) |
| `titles` | keep the title and the subtitle (omitted by default) |
| `crop` | crop the picture to its elements (default: the size of the slide) |

Rectangles, rounded rectangles, ellipses and diamonds become elements of
their type; triangles, polygons, stars, block arrows (also double, notched, bent and
multi-way arrows), lightning bolts, flow chart symbols and other presets
become polygons with the outline of PowerPoint, free forms
become paths (with their curves and arcs), pies, block arcs and donuts
become ellipses with a sector, pictures become images. Lines and
connectors become lines (bent connectors as manhattan, curved connectors as
curved routes), texts wrap at the width of their shape with their
line ends; connectors attached to rectangles or diamonds refer to their
anchors (`a.e`). Fills, gradients, patterns, lines, dashes, outer shadows,
rotations and texts (font, size, color, bold, italic, alignment, anchor)
are taken over, resolving the theme colors and the styles of the theme.
Groups are flattened. Not translated, listed in a comment of the elements:
pictures, tables, charts, SmartArt, 3D and other effects, automatic line
wrapping and preset shapes without known outline (drawn as rectangles).

The description format `json` is the data model of YAML in JSON (JSON is
a subset of YAML). With `-resolve` a conversion writes a self-contained
description: the definitions of the included descriptions are merged into
it (it has no include), images and font files are given as data URIs, and
the fonts found in the font directories (`fontDirs`, `systemFonts`) are
given by their files. It renders without file system, for example in the
browser (see [Help and browser]({{help-and-browser}})).

PNG and JPEG images are rendered to SVG first and converted by a headless
Chrome, Chromium or Edge browser, found at the usual locations or given by the environment
variable `CHROME`. `-scale` sets the pixels per unit (default 1), `-quality`
the JPEG quality (default 90). The background is white unless the document
sets `background`.

<p align="center"><img src="examples/showcase.png" alt="showcase"></p>

{{help-and-browser}}
### Help and browser

`picture --help topic` shows the documentation of element types, fields,
functions and values, with the link to the section of this document and, for
element types, the example of [examples/elements](examples/elements):

| topic | help |
|-------|------|
| `elements` | the element types |
| `functions` | the functions of expressions |
| `types` | the types with fields (`element`, `stroke`, `fill`, ...) |
| *type* | the fields of a type, for example `stroke` |
| *type*`/`*field* | a field of a type, for example `element/type` |
| *name* | an element type, field, function or value, for example `rect` or `manhattan` |

The help is generated by `go generate` from the comments of the model
([pkg/spec](pkg/spec)) and the tables of this document into one file per
topic ([pkg/help/topics](pkg/help/topics)); topics may also be written by
hand (without the generated marker in the first line).

The renderer also runs in the browser, compiled to WebAssembly: `make web`
builds it into `gen/web` (not checked in) with an example page
(`index.html`: the examples, an editor and a gallery), a split screen editor
(`editor.html`: the picture is rendered while typing, a click on an element
shows its description and its nesting, hovering a word shows its help,
`name.` completes parts and anchors) and a page with descriptions in place
(`minimal.html`), published by a [workflow](.github/workflows/pages.yaml) as
[playground](https://mandelsoft.github.io/picture/editor.html) on GitHub Pages. The pages work as files (`file://`), but load
the library and included descriptions only when served: the library is
copied to `gen/web/lib` and loaded by URL (`include: [std/cloud]` from
`lib/std/cloud/piclib.yaml` relative to the page), see [web/README.md](web/README.md).
Local files are edited in the browser with `make edit FILE=diagram.yaml`:
the editor saves into the file and opens the other files of its directory,
see [Local editor](web/README.md#web-local-editor).
**GoLand:** the [GoLand plugin](ide/goland/README.md) shows the picture beside the
description, with its errors and the same navigation (`make goland`).

More examples: [layout](examples/layout.svg), [fonts](examples/fonts.svg),
[components](examples/components.svg), [line ends](examples/lineends.svg),
[text](examples/text.svg), [patterns](examples/patterns.svg), and one example
per element type in [examples/elements](examples/elements) (sources:
`examples/**/*.yaml`).

{{example}}
## Example

```yaml
elements:
  - name: a
    type: rect
    size: [100, 50]
    corners: {size: 10, style: round}
    fill: {gradient: [lightsteelblue, white]}
    shadow: true
    text: Start
  - name: b
    type: diamond
    at: a.e + (60;0)       # place b's west anchor 60 units right of a's east anchor
    anchor: w
    fill: {color: gold, opacity: 0.6}
    text: Check?
  - type: line
    from: a.*              # clip mode: border point of a towards b
    to: b.*
    arrow: end
```

{{coordinates}}
## Coordinates

User coordinates are mathematical: the x axis points right, **the y axis
points up**. Angles are given in degrees, 0° points east, 90° north, and
positive rotations are counterclockwise. This applies to points, offsets,
polygon points, text offsets, shadow offsets and gradient centers.

Coordinates are numbers in px (the unit of the picture) or lengths with a
unit, angles numbers in degrees or angles with a unit (see
[Numbers, ratios, lengths and angles]({{value-types}})): `at: 2cm;1cm`,
`at: [1in, 1cm]`, `at: a.e + (1cm; 0)`, polar vectors `2cm@0.1turn`,
anchors at an angle `a.@0.5rad`, polygon points `[[0, 0], [1in, 0], [0,
1in]]`.

{{lengths}}
## Lengths

Distances are *lengths*: a number (absolute, in px, the unit of the
picture), a length with unit (`2cm`, `12pt`, `1in`), a percentage (`30%`) of
a reference given by the place the length is used, or an expression of
them (`2cm + 10%`, `min(30%, 1in)`, see
[Numbers, ratios, lengths and angles]({{value-types}})). Angles are
numbers (degrees), angles with unit (`0.5rad`, `0.25turn`, `45°`) or
percentages of the full circle.

| field | reference of a percentage |
|-------|---------------------------|
| `gap` of texts (labels, captions, follow labels, texts of lines) | the font size of the text |
| `gap` of `warp` | the height of the element |
| `gap` of the flow (document, components), `flowGap` of groups | the larger of the two neighbouring elements in flow direction |
| `gap` of `align`, `table`, `tree` and `graph` | the largest element along the axis |
| `gap` of `around` (also the frames of graph groups) | the width and height of the enclosed elements |
| `gap` of lines and shapes `between` points | the distance of the ends |
| `laneGap` | the width of the line |
| `radius` of `pull` | the distance of the farthest point of the outline (`100%`: the whole shape follows) |
| `size` of `corners` | the length of the respective edge |
| `size`, `width`, `height` of elements, `minSize`, `minWidth`, `minHeight` | the size given for the enclosing group or component instance, at the top level the canvas (`width`, `height` of the document); an error if it has no size |
| `radius` of elements | half of the smaller side of the enclosing element |
| `size` of texts | the size that applies without it (from the defaults and styles, else 12, for captions 10), as `em` in CSS; also for parts of formatted texts |
| `width` of strokes | the width that applies without it (from the defaults and styles, else 1) |
| `padding` of texts | the font size |
| `spacing` of strokes (parallel lines) | the stroke width |
| `amplitude` of `wave` | the wavelength |
| `length` of `wave` | the length of the edge or line |
| `heights` of `wave` (interval) | the amplitude |
| `margin` of the document | the larger side of the bounding box of all elements |
| `block` of lines | the distance of the ends (branched lines: the longest arm) |
| `thickness` of shapes between points | the default, the extent of the shape |
| `edgeLength` of graphs | the largest node |
| `minLength` of graph edges | the `edgeLength` |
| `dx`, `dy`, `blur` of shadows | their defaults (`3`, `-3`, `2`) |
| `radius` of glows | its default (`8`) |
| `radius` of text boxes | the smaller side of the box (`50%`: round ends; curved texts: the height of the band) |
| `size`, `width` of line end symbols | their default: size `6` + 3 times the stroke width, width 70% of the size (block arrows: their default) |
| `size` of `loop` | the default radius |
| `bend` of lines | manhattan and curved routes: the distance of the ends along the first segment; arc routes: the distance of the ends; flash routes: the length of a segment |
| `center` of `loop` | the radius of the loop |

Because the percentage is resolved where the length is used, it can be
passed as parameter of a component and applies to each use with its own
reference. This holds for arguments as for defaults of parameters: the
caller evaluates what it knows (variables, `${...}`), the percentage stays
open and refers to the field the parameter is used for in the component,
so the description of a parameter should name the reference. Scaled by a
number it stays a percentage (`${gap * 2}` with `gap: 30%` is `60%`). Here
50% of the font size of each label:

<p align="center"><img src="examples/lengths.png" alt="lengths"></p>

```yaml
{{include}{../examples/lengths.yaml}}
```

In the Go library a length is a `spec.Length` (`composer.Percent(30)`,
`composer.Absolute(5)` or a plain number).

For lengths a percentage is relative; for other numbers it is just another
notation of a fraction (`opacity: 50%` is `0.5`, see
[Expressions]({{expressions}})).

{{document}}
## Document

| field        | meaning                                                                   |
|--------------|---------------------------------------------------------------------------|
| `formatVersion` | the format version the description is written for (`vMAJOR.MINOR`, currently `v1.0`); optional, a newer major version than the program reads is an error, also in included descriptions (see [Versions]({{versions}})) |
| `name`, `version` | the name (`team/shapes`) and version (`vMAJOR.MINOR.PATCH`) of a library (see [Libraries and search roots]({{libraries-and-search-roots}})) |
| `width`, `height` | fixed canvas (origin bottom left); default: bounding box of all elements |
| `margin`     | margin around the bounding box (default 10), a [length]({{lengths}})       |
| `background` | canvas color                                                              |
| `flow`       | `right` (default), `left`, `up`, `down`: placement of elements without `at` |
| `gap`        | distance between elements placed by flow (default 0), a [length]({{lengths}})            |
| `defaults`   | element settings for all shapes and lines (text elements take only `text`) |
| `styles`     | named element settings, see [Styles]({{styles}})                             |
| `types`      | named element types: a type with settings and styles, see [Types]({{types}}) |
| `classes`    | styles of classes (field `class` of elements), see [Classes]({{classes}}) |
| `components` | parameterized graphics, see [Components]({{components}})         |
| `fonts`, `systemFonts`, `fontDirs`, `fontCheck` | font files, font lookup and check, see [Fonts]({{fonts}}) |
| `include`    | descriptions whose definitions are used, see [Include and library]({{include-and-library}}) |
| `vars`, `functions` | variables and functions for `${...}` expressions, see [Variables and expressions]({{variables-and-expressions}}) |
| `restyle` | changes styles, types and elements for all elements, see [Restyle]({{restyle}}) |
| `elements`   | the elements, drawn in this order                                         |

{{elements}}
## Elements

The `elements` of a document (and of groups and components) are drawn in the
given order. Every element has a `type`:

| type | description |
|------|-------------|
| `rect` (`box`, `rectangle`) | [rectangle]({{rectangle}}) |
| `square` | [square]({{square}}) |
| `circle` | [circle]({{circle}}) |
| `ellipse` (`oval`) | [ellipse]({{ellipse}}) |
| `triangle` | [triangle]({{triangle}}) |
| `trapezoid` | [trapezoid]({{trapezoid}}) |
| `diamond` (`rhombus`) | [diamond]({{diamond}}) |
| `polygon` (`ngon`), `pentagon`, `hexagon`, `octagon` | [regular or arbitrary polygon]({{polygon}}) |
| `star` | [star]({{star}}) |
| `path` | [free outline of lines, arcs and curves]({{path}}) |
| `image` (`picture`) | [image (PNG, JPEG, GIF, SVG)]({{image}}) |
| `text` | [text box]({{text-element}}) |
| `curvedtext` | [text along a path]({{curved-text}}) |
| `point` (`coordinate`) | [invisible point]({{point}}) to position other elements |
| `line` (`connector`) | [line]({{line}}) |
| `arrow` | [line with an arrow head]({{arrow}}) |
| `group` | [group of elements]({{group}}) |
| `union` | [one shape of the joined outlines of elements]({{union}}) |
| `cut` | [the outline of the first element without the others]({{cut}}) |
| `intersection` | [the area common to the outlines of elements]({{cut}}) |
| `align` | [aligned and distributed elements]({{align}}) |
| `scope` | [a namespace for definitions, drawn like a group]({{scopes}}) |
| `table` | [elements in rows and columns]({{table}}) |
| `tree` | [elements as a tree with levels]({{tree}}) |
| `graph` | [nodes and edges placed by a layout]({{graph}}) |
| *component name* | [instance of a component]({{components}}) |

Without `type`, elements with `from`/`to` are lines, elements with
`elements` are groups, elements with `rows` are tables, all others
rectangles.

Common fields of all elements:

| field | meaning |
|-------|---------|
| `name` | name used to refer to the element (unique in its scope: the document, a group or a component) |
| `type` | element type |
| `class` | a class name or a list of class names (their styles in `classes`, restyle `~class`), see [Classes]({{classes}}) |
| `style` | style name or list of style names, see [Styles]({{styles}}) |
| `if` | a condition: the element is only drawn if it is true (with `then` and `else`: a conditional element), see [Repeat and conditions]({{repeat-and-conditions}}) |
| `use` | an element specification (for example an element parameter) the element is based on: its fields are added or replaced, see [Repeat and conditions]({{repeat-and-conditions}}) |
| `at`, `anchor` | position: the `anchor` of the element is put onto the point `at`, see [Placement]({{placement}}) |
| `rotate` | rotation in degrees (counterclockwise) around the center |
| `upright` | keep the orientation relative to the canvas when enclosing groups or instances are rotated, see [Upright elements]({{upright-elements}}) |
| `resizable` | scale with enclosing groups or instances (default: false for texts, true for others), see [Resizable elements]({{resizable-elements}}) |
| `warpable` | warp and distort with enclosing groups or instances (`warp`, `skew`, `pull`; default true), see [Not warpable elements]({{warpable-elements}}) |
| `compass` | orientation of the compass anchors of a rotated element: `rotated` (default) or `fixed` (both are reachable with `x.rot.n` and `x.fix.n`, those of the whole picture with `x.abs.n`), see [Anchors of rotated elements]({{anchors-of-rotated-elements}}) |
| `scale` | scale factor (also scales strokes and texts) |
| `around`, `gap`, `minWidth`, `minHeight`, `minSize` | enclose other elements (with a minimal size), see [Enclosing other elements]({{enclosing-other-elements}}) |
| `stroke`, `fill` | outline and filling, see [Stroke]({{stroke}}) and [Fill]({{fill}}) |
| `openEdges` | edges of the outline without stroke: compass directions, edge numbers, for sectors `arc`, `inner`, `rays` or `chord`, see [Stroke]({{stroke}}) and [Sectors]({{sectors}}) |
| `corners` | cut or rounded corners, see [Corners]({{corners}}) |
| `smooth` | a smooth outline through the vertices of a polygonal shape, see [Smooth outlines]({{smooth-outlines}}) |
| `sector` | a pie slice, ring segment or circular segment (`chord`) of a shape, the sector of a group or component instance, see [Sectors]({{sectors}}) |
| `crop` | cut an element to a region (insets, a shape, its own outline, points), with a soft edge, a border, transparency or inverted, see [Crop]({{crop}}) |
| `warp` | lay a shape, group or component instance over a path, see [Warped shapes]({{warped-shapes}}) |
| `warpTexts` | how the texts of a warped or distorted element are mapped: `chars` (default), `outline` or `keep`, see [Texts of warped and distorted shapes]({{texts-of-warped-shapes}}) |
| `flip` | mirror an element at an axis: `horizontal`, `vertical`, `diagonal`, `antidiagonal` or an angle, see [Mirroring]({{flip}}) |
| `omitFlip` | the gradients not mirrored with `flip`: `fill`, `stroke`, `text`, `fade`, `blur` (a list or separated by commas), see [Mirroring]({{flip}}) |
| `skew`, `pull`, `anchorBase` | shear a shape, group or component instance, pull anchors of it, the anchors of the result or the original, see [Distorted shapes]({{distorted-shapes}}) |
| `project` | wrap a shape, group or component instance around a sphere, cylinder or cone, see [Projections]({{projections}}) |
| `shadow`, `glow`, `opacity` | a drop shadow, a soft colored light around the element, its opacity, see [Shadow, glow and opacity]({{shadow-and-opacity}}) |
| `fade` | an opacity gradient of the element (linear, radial, along or across lines), see [Gradients along lines and fades]({{gradients-along-lines}}) |
| `blur` | draws the element blurred, the radius of the blur, see [Blur]({{blur}}) |
| `magnify` | makes a shape a lens showing the picture below it enlarged, see [Lens]({{lens}}) |
| `text` | label, see [Text]({{text}}) |
| `caption` | text outside of the element, see [Captions]({{captions}}) |
| `labels` | further texts, see [Text]({{text}}) and [Texts of lines]({{texts-of-lines}}) |
| `styles` | named styles for the element and its nested elements, see [Style scopes]({{style-scopes}}) |
| `restyle` | changes styles, types and nested elements, also inside of instances, see [Restyle]({{restyle}}) |
| `types` | named types for the element and its nested elements, see [Types]({{types}}) |
| `classes` | styles of classes for the element and its nested elements, see [Classes]({{classes}}) |
| `layer`, `above`, `below`, `group` | drawing order, see [Drawing order]({{drawing-order}}) |

{{placement}}
### Placement

An element is positioned by putting its own `anchor` onto the point `at`.
Without `anchor` the reference point is the `centroid`, the visual center
(for triangles at a third of the height, for symmetric shapes and instances
the center of the box; `c` is always the center of the box). Rotated elements are rotated around their center; the anchor
rotates with the element:

```yaml
- name: b
  at: a.ne + (10;0)
  anchor: sw
  rotate: 30
```

Without `at`, an element follows the previous one in flow direction (`flow`,
default `right`) with distance `gap`: the bounding boxes of both outlines
(including rotation and scale) are put side by side and centered on each
other. After a line, the element starts at the end of the line. With an
explicit `anchor`, this anchor is put onto the middle of the respective side
of the previous element's box. The first element without `at` is placed at
the origin.

{{captions}}
### Captions

`caption` puts a text outside of an element, by default centered below it.
It is placed at the bounding box of the element's outline (after rotation
and scaling), so it does not depend on the shape, and it works for all
elements: shapes, texts, lines, groups and component instances.

```yaml
caption: "type: box"                # shorthand: the text
caption:
  value: REST service
  position: n                       # side of the element: n, s (default), e, w, ne, …
  gap: 6                            # distance from the bounding box (default 4)
  anchor: s                         # side of the text box (default: facing the element)
  inside: true                      # inside of the bounding box (default anchor: the position)
  orient: side                      # horizontal (default), side or tangent
  size: 9                           # all text settings, default size 10 (80%: 8), color dimgray
```

`orient` turns a caption: `horizontal` (default), `side` (at the left and
right side turned by 90 degrees, reading upwards at the left, downwards at
the right) or `tangent` (along the tangent of the outline at the point in
the direction of the position, for ellipses and circles; texts are never
upside down). The default anchor is the side of the turned text facing
the element.

<p align="center"><img src="examples/captionorient.png" alt="caption orient"></p>

```yaml
{{include}{../examples/captionorient.yaml}}
```

With `inside: true` the caption is placed inside of the bounding box at
its position, elements with `around` make room for it (a frame with its
title at the upper left corner: `position: nw, inside: true`).

Captions are part of the element's bounding box, so groups, `around` and the
canvas include them; a group caption is placed below the captions of its
elements. A common format for all captions can be given in `defaults` or in
[styles]({{styles}}): `defaults: {caption: {size: 9, italic: true}}`. The
[element examples]({{element-types}}) use captions.

With `style`, a caption (and also the `text` of an element) takes the text
settings of a named style as base; the fields given at the caption override
them. Styles are searched like element styles, from the inner scope
outwards, and a text style may itself refer to another one:

```yaml
styles:
  note: {text: {size: 9, color: gray, italic: true}}
  warn: {text: {style: note, color: crimson}}
elements:
  - {type: box, caption: {value: Server, style: note}}
  - {type: box, caption: {value: Legacy, style: warn, bold: true}}
```

{{enclosing-other-elements}}
### Enclosing other elements

`around` positions and sizes an element so that it encloses other elements
(their bounding boxes including labels) or points, with distance `gap` (a
[length]({{lengths}}) per axis, `%` of the size of the enclosed elements):

```yaml
- name: frame
  type: rect             # any shape, also ellipse, circle, diamond, polygons
  around: [a, b, s.box]  # elements (also nested) or points: a.ne + (10;0)
  gap: 10                # or [gx, gy]
  corners: {size: 10, style: round}
  rotate: 20             # optional: the box is computed in the rotated system
  minWidth: 120          # optional minimal outer size: minWidth, minHeight
  minSize: [120, 60]     # or both: one number or [w, h] (minWidth/minHeight override)
```

Position and size are computed, `at`, `anchor` and size fields are ignored.
With `minWidth`, `minHeight` or `minSize` the element gets at least this outer
size (including an outer stroke); it is enlarged in the respective direction
only, the enclosed elements stay centered. Circles and squares stay round
and square, component instances are scaled uniformly. The fields are only
possible with `around`.
Shapes keep their kind but take the aspect ratio needed to enclose the box
(ellipses, diamonds, polygons are enlarged until the box fits inside, also
taking cut or rounded corners into account). Component instances are scaled
uniformly so that their bounding box covers the box.

{{drawing-order}}
### Drawing order

Elements are drawn in document order, later elements cover earlier ones.
The order can be changed per *ordering context*:

```yaml
layer: 1                # layer in the context (default 0), higher is on top
above: b                # directly above element b
below: s.front          # directly below the nested element front of instance s
group: closed           # for component instances and groups: open or closed
layer: {parent: -1}     # inside a component: layer in the enclosing context
```

- The picture is an ordering context, and so is every **closed** group or component
  instance: its content is ordered internally and drawn as one unit.
- The elements of an **open** instance are ordered together with the elements
  around it, so outside elements can be put between them (`below: s.front`).
  Inside the instance they keep their relative layers.
- Instances are open by default. Instances with `opacity`, `shadow`, `glow`,
  `fade`, `crop` or `sector` are closed, because these effects apply to the instance as a whole.
- `above`/`below` reference elements by (nested) names like element
  references in points: in the element's scope, in enclosing scopes (an
  element of a group can be put below an element outside the group) and
  parameters of type `elementref` of the enclosing component (a marker
  component can draw parts of it below and above the element it marks).
  Both elements must be in the same ordering context: an open group or
  instance, or the picture. Cycles are reported as errors.
- `layer: {parent: n}` lets an element of a component (for example a
  background) take layer `n` in the context enclosing the instance. It is
  ignored if the instance is closed.

The three squares are drawn in document order, with layers (`1` on top,
`3` at the bottom) and with `above: 2` (`1` directly above `2`, still below
`3`). The bar is put between the parts of the open card (`below:
k1.front`, the shadow has `layer: {parent: -1}`), the closed card is one
unit above it; the badges are declared before the closed card and drawn
above it:

<p align="center"><img src="examples/order.png" alt="order"></p>

```yaml
{{include}{../examples/order.yaml}}
```


{{element-types}}
## Element types

The points of elements used to place and connect them are described in
[Anchors]({{anchors}}). The element types are grouped in
[Shape elements]({{shape-elements}}),
[Modifications of elements]({{element-modifications}}) (fields that
modify an existing element),
[Grouping elements]({{grouping-elements}}),
[Lines, arrows and connectors]({{lines-arrows-connectors}}) and
[Definitions]({{definitions}}) (components, libraries, styles and
variables). Each section shows an example of the element type (taken from
[examples/elements](examples/elements)) and its source. All shapes accept the
[common fields]({{elements}}); shapes with vertices also accept
[corners]({{corners}}). Sizes default to the values given in the tables.
Sizes (`size`, `width`, `height`, `radius`) are [lengths]({{lengths}}): a
percentage refers to the size of the enclosing element (top level: the
canvas).
A size is given as one value for both, a pair `[w, h]`, a mapping
`{width: w, height: h}` or a dimension: `100x50`, `5cmx2cm` or
`(10%, 20mm)`; a leading `\` keeps it a text (`\100x50`). The other
pairs (`scale`, `offset`, `skew`) take dimensions as well, for example
`scale: 2x1` or `offset: (10, -20)`.

{{anchors}}
## Anchors

Anchors are named points of elements: `a.ne` is the upper right point of
the element `a`, `l.30%` the point at 30% of the length of the line `l`.
They place elements (`at`, `anchor`), connect lines (`from`, `to`,
`via`) and are the terms of [point expressions]({{points}})
(`a.e + (20;0)`). Every element has the anchors of its kind; groups and
component instances add their own named anchors, see below.

<p align="center"><img src="examples/anchors.png" alt="anchors"></p>

```yaml
{{include}{../examples/anchors.yaml}}
```

{{shape-anchors}}
### Anchors of shapes

| anchor | meaning |
|--------|---------|
| `center`, `c` | center of the bounding box (for triangles not the visual center, see `centroid`) |
| `n`, `s`, `e`, `w`, `ne`, `nw`, `se`, `sw` (also `north`, …, `top`, `bottom`, `left`, `right`) | border point in direction of the corresponding point of the bounding box (rect: edge midpoints and corners; ellipse: points on the ellipse) |
| `@<angle>` | border point in direction `<angle>` (relative to the element's rotation, see `compass`) |
| `v<i>` | vertex `i` (1-based; rect: 1=nw, 2=ne, 3=se, 4=sw); for cut or rounded corners the middle of the corner |
| `origin` | origin of the element's coordinate system (for component instances the origin of the component) |
| `centroid` | area centroid of the outline: the default reference point (`at` without `anchor`, `a` without anchor, line end symbols) and the default position of labels; for instances the center |

All border anchors respect cut and rounded corners.

{{line-anchors}}
### Anchors of lines

| anchor | meaning |
|--------|---------|
| `start`, `end` | end points (the tips of the line end symbols) |
| `mid`, `center` | middle of the line |
| `<n>%`, `<f>` | point at `n` percent (or the fraction `f`) of the length from start to end (also along `via` points): `l.30%`, `l.0.3` |
| `v<i>` | point `i` of the line (`from`, `via`..., `to`) |
| `junction` | the junction of a [branched line]({{branched-lines}}) |
| `start<n>`, `end<n>` | the start or end of arm `n` of a branched line |

{{anchors-of-rotated-elements}}
### Anchors of rotated elements

The compass anchors (`n`, `ne`, …, `@<angle>`) of a rotated element rotate
with it by default (`compass: rotated`): `b.n` is the middle of the edge
that was the top edge before the rotation. With `compass: fixed` they refer
to the directions of the enclosing coordinate system (the canvas, or the
coordinate system of the enclosing group or instance, which may be rotated
itself): `b.n` is the highest point of the outline, `b.e` the rightmost
one; for an edge perpendicular to the direction it is the middle of the
edge. Without rotation both are the same.

`compass` also applies to the element's own `anchor`: with
`{rotate: 30, compass: fixed, anchor: s, at: base.n}` the lowest point of
the rotated element is put onto `base.n`. Other anchors (`v<i>`,
`centroid`, named anchors of components) always rotate with the element.

Both are available whatever `compass` says: `b.rot.<anchor>` is the
compass anchor rotated with the element (`b.rot.n`, `b.rot.@30`),
`b.fix.<anchor>` the one in the directions of the enclosing coordinate
system (`b.fix.n`, the highest point). Also for parts of instances:
`s.box.fix.e`.

`fix.` uses the directions of the enclosing coordinate system: in a
rotated group or instance they are rotated with it. `b.abs.<anchor>`
always uses the directions of the whole picture, all rotations of the
enclosing groups and instances included: `g.b.abs.n` is the highest point
of `b` as seen in the picture, `g.b.abs.@30` the border point in the
direction of 30° of the picture. On the top level of the picture `fix.`
and `abs.` are the same.

<p align="center"><img src="examples/compass.png" alt="compass"></p>

```yaml
{{include}{../examples/compass.yaml}}
```

{{further-anchors}}
### Further anchors

| anchor | meaning |
|--------|---------|
| `a.<name>` | named anchors of groups, aligns, tables, trees, graphs and component instances (`anchors: {in: box.w}`), see [Group]({{group}}) and [Components]({{components}}) |
| `s.box.<anchor>` | an anchor of a part of a group or instance (any depth) |
| `a.*` | the clip anchor at the ends of lines: the border point towards the other end, see [Clipping]({{clipping}}) |

The anchors of warped and distorted elements refer to the modified
outline, `anchorBase` selects the original one, see
[Anchors of warped and distorted elements]({{anchor-base}}).

{{shape-elements}}
## Shape elements

Shapes are the visible elements: closed outlines (rectangle, square, circle,
ellipse, triangle, trapezoid, diamond, polygon, star, path), images, texts
and points.
Their outlines can be modified, see
[Modifications of elements]({{element-modifications}}).

{{autosize}}
### Size from the label

Shapes without a size grow with their label (autosize, like in PIC):
rectangles, squares, circles, ellipses, diamonds, triangles, trapezoids,
regular polygons (`hexagon`, `octagon`, ...) and stars. The default size is
the minimal size, a longer label makes the shape larger so that it fits
inside without touching the outline: with a margin all around, the
`padding` of the text (a [length]({{lengths}}), relative: of the font
size), default half the font size.

- Only the sides not given grow: with `width` only the height, with
  `height` only the width; `size` and `radius` fix both.
- Circles and squares grow on both sides; ellipses and diamonds so that the
  corners of the text lie inside their outline; triangles, trapezoids and
  polygons keep their proportions and grow until the text, at their
  centroid, lies inside; stars until it lies inside the polygon of their
  inner corners.
- A wrapped label (`wrap: true`) wraps at the width and makes a box
  higher.
- `fit: none` (or `false`) keeps the default size (for rows of equal shapes),
  `fit: label` scales the label to the shape instead, see
  [Who adapts]({{fit}}).
- Instances of components grow too, by their parameters: with `w`, `h` and
  `label` (a plain text) those not given are set so that the label fits,
  the component field `fit` gives other parameters and the room of the
  label: `area: [70%, 60%]` (the part of the size, for the cloud) or
  `labelOutline: room`, an element of the component (a box, ellipse,
  circle or diamond, usually not drawn) the label must fit into, like the
  ellipse in the glass of the bulb, the text box of the scroll or the inner
  circle of the [prohibition sign]({{library-prohibition}}). The instance
  is evaluated with trial values until the element has the size needed, so
  it needs not grow proportionally with the parameters. An element as label
  (a symbol) counts with its size. The libraries note, cloud, callout, chevron, document,
  database, heart, scroll, bulb and prohibition grow so. Who gives one side only, like
  `h`, gets a distorted shape.
- A rotated label (`text: {rotate: 90}`) counts with the box around the
  rotated text: turned by 90° the shape grows in its height.
- Labels outside (`position`), along the outline or given as element do
  not change the size.

<p align="center"><img src="examples/autosize.png" alt="autosize"></p>

```yaml
{{include}{../examples/autosize.yaml}}
```

{{fit}}
#### Who adapts

The field `fit` says who adapts to whom when the label does not fit:
the shape to the label (`shape`, the default, also `true`), the label to
the shape (`label`: scaled, keeping its proportions) or nothing (`none`,
also `false`). The long form gives it per side and the directions:

```yaml
fit:
  width: label     # who adapts in this side: shape, label or none
  height: shape
  shape: grow      # the direction of the shape: grow (default), shrink, both
  label: both      # the direction of the label: grow, shrink, both (default)
  min: 6           # the limits of the font size of a scaled label
  max: 24
```

| side | meaning |
|------|---------|
| `shape` | the shape follows the label in this side (default for a side not given) |
| `label` | the label is scaled to the shape in this side |
| `none` | neither: the side stays, the label may stand out (default for a side given) |

The label is always scaled in both directions alike: the sides with
`label` give the factor (both: the smaller one), then the sides with
`shape` follow the scaled label.

| direction | `shape` | `label` |
|-----------|---------|---------|
| `grow` | only larger: the default (or given) size is the minimum (default) | only larger, until it fills the room |
| `shrink` | only smaller: the default size is the maximum | only smaller, if it does not fit |
| `both` | just the size of the label | just the room (default) |

| short form | long form |
|------------|-----------|
| `shape`, `true` (default) | the sides not given `shape`, the given ones `none`, `shape: grow` |
| `label` | the sides given `label`, the others `shape` (no side given: both `label`, in the default size), `label: both` |
| `none`, `false` | both sides `none` |

So with a given width `{width: label, height: shape}` scales the label
to the width and lets the height follow it, `{width: label, height:
none}` keeps the default height, `{shape: both}` makes shapes just as
large as their labels, also smaller than their default size. The room of
the label is that of the autosize: the inner area of the shape with the
margin (`padding`). Shapes with one size (squares, circles) take
`width`; a wrapped label (`wrap: true`) is scaled only in a given height.
Instances of components adapt only by their parameters (`shape` or
`none` per side, and the direction of the shape): their labels are not
scaled. `min` and `max` are font sizes: beyond them the label stays and
may stand out.

<p align="center"><img src="examples/fit.png" alt="who adapts"></p>

```yaml
{{include}{../examples/fit.yaml}}
```

{{rectangle}}
### Rectangle

Type `rect`, also `box` or `rectangle`. The default element type.

| field | meaning | default |
|-------|---------|---------|
| `width`, `height` | size | 80, 50, or larger with the label, see [Size from the label]({{autosize}}) |
| `size` | `[w, h]`, `{width: w, height: h}`, `wxh` or a single value for both | |
| `fit` | `false`: the default size, not grown with the label | |

Anchors: `center`, the compass directions (`n`, `ne`, … : edge midpoints and
corners), `@<angle>` (border point in this direction), `v1`…`v4` (vertices
clockwise from the top left: `nw`, `ne`, `se`, `sw`). With cut or rounded
corners the corner anchors are on the cut or arc.

<p align="center"><img src="examples/elements/rect.png" alt="rect"></p>

```yaml
{{include}{../examples/elements/rect.yaml}}
```

{{square}}
### Square

Type `square`: a rectangle with equal sides.

| field | meaning | default |
|-------|---------|---------|
| `size` or `width` | edge length | 50 |

Anchors and corners as for [rectangles]({{rectangle}}). Relative corner sizes
(`25%`) refer to the edge lengths, so `50%` with rounded corners gives a
quarter circle.

<p align="center"><img src="examples/elements/square.png" alt="square"></p>

```yaml
{{include}{../examples/elements/square.yaml}}
```

{{circle}}
### Circle

Type `circle`.

| field | meaning | default |
|-------|---------|---------|
| `radius` | radius | 25 |
| `size` or `width` | diameter | 50 |

The compass anchors are the points on the circle in the respective direction
(`ne` is the point at 45°), `@<angle>` any point on the circle. Lines in clip
mode (`c.*`) start or end where the line through the center crosses the
circle. Circles and ellipses have no corners.

<p align="center"><img src="examples/elements/circle.png" alt="circle"></p>

```yaml
{{include}{../examples/elements/circle.yaml}}
```

{{ellipse}}
### Ellipse

Type `ellipse`, also `oval`.

| field | meaning | default |
|-------|---------|---------|
| `width`, `height` | axes | 80, 50 |
| `size` | `[w, h]`, `{width: w, height: h}`, `wxh` or a single value for both | |
| `radius` | radius for both axes | |

The compass anchors are the points on the ellipse in direction of the
corresponding point of the bounding box (`ne` lies on the diagonal of the
box). With [`around`]({{enclosing-other-elements}}) an ellipse is scaled so
that it encloses the given elements.

<p align="center"><img src="examples/elements/ellipse.png" alt="ellipse"></p>

```yaml
{{include}{../examples/elements/ellipse.yaml}}
```

{{triangle}}
### Triangle

Type `triangle`: base at the bottom, tip at the top.

| field | meaning | default |
|-------|---------|---------|
| `width`, `height`, `size` | size of the bounding box | 60, 50 |
| `apex` | horizontal position of the tip: 0 left, 0.5 middle, 1 right | 0.5 |

Vertices (clockwise): `v1` tip, `v2` bottom right, `v3` bottom left. The
compass anchors are border points in direction of the corresponding point of
the bounding box seen from its center, so `w` of a right-angled triangle
lies on the hypotenuse. Labels are placed at the centroid by default.

<p align="center"><img src="examples/elements/triangle.png" alt="triangle"></p>

```yaml
{{include}{../examples/elements/triangle.yaml}}
```

{{trapezoid}}
### Trapezoid

Type `trapezoid`: a top and a bottom edge, centered, with the slanted
edges between them.

| field | meaning | default |
|-------|---------|---------|
| `width`, `height`, `size` | size of the bounding box | 80, 50 |
| `topWidth` | length of the top edge, a [length]({{lengths}}) (`%` of the width), 0 up to the width | 60% |
| `bottomWidth` | length of the bottom edge, like `topWidth` | 100% |

Vertices (clockwise): `v1` upper left, `v2` upper right, `v3` lower
right, `v4` lower left. With `topWidth: 0` (or `bottomWidth: 0`) the trapezoid is
a triangle with three vertices. The compass anchors are border points in
direction of the corresponding points of the bounding box: `ne` of the
default trapezoid lies on the right slanted edge, not at `v2`. A
parallelogram is a box with [`skew`]({{distorted-shapes}}).

<p align="center"><img src="examples/elements/trapezoid.png" alt="trapezoid"></p>

```yaml
{{include}{../examples/elements/trapezoid.yaml}}
```

{{diamond}}
### Diamond

Type `diamond`, also `rhombus`.

| field | meaning | default |
|-------|---------|---------|
| `width`, `height`, `size` | diagonals | 60, 60 |

Vertices (clockwise): `v1` top, `v2` right, `v3` bottom, `v4` left. The
anchors `n`, `e`, `s`, `w` are the vertices, typical for flow charts.

<p align="center"><img src="examples/elements/diamond.png" alt="diamond"></p>

```yaml
{{include}{../examples/elements/diamond.yaml}}
```

{{polygon}}
### Polygon

Type `polygon` (`ngon`) with `sides`, or `pentagon`, `hexagon`, `octagon`.
Regular polygons are inscribed into an ellipse; arbitrary polygons are given
by their points.

| field | meaning | default |
|-------|---------|---------|
| `sides` | number of vertices | 6 (5, 6, 8 for the named types) |
| `radius` | radius of the circumscribed circle | |
| `width`, `height`, `size` | axes of the circumscribed ellipse | 60, 60 |
| `startAngle` | direction of the first vertex | 90 (top) |
| `points` | `[[x, y], ...]`: arbitrary polygon (y up), recentered on its bounding box; `width`/`height` scale it | |

Vertices are numbered clockwise starting with the vertex at `startAngle`
(arbitrary polygons: in the order given, which determines *before* and
*after* for corner sizes). Note: angles count counterclockwise, the
vertices clockwise. The lower row shows the vertex anchors.

<p align="center"><img src="examples/elements/polygon.png" alt="polygon"></p>

```yaml
{{include}{../examples/elements/polygon.yaml}}
```

{{star}}
### Star

Type `star`.

| field | meaning | default |
|-------|---------|---------|
| `sides` | number of tips | 5 |
| `inner` | radius of the inner vertices relative to the outer radius | 0.5 |
| `radius`, `width`, `height`, `size` | outer circle or ellipse | 60, 60 |
| `startAngle` | direction of the first tip | 90 (top) |

The vertices alternate between tips and inner vertices, numbered
clockwise starting with the tip at `startAngle` (`v1` first tip, `v2`
following inner vertex, …; the tips are the odd anchors). The lower row
shows them. Corners apply to all vertices, so rounded
corners give a soft star.

<p align="center"><img src="examples/elements/star.png" alt="star"></p>

```yaml
{{include}{../examples/elements/star.yaml}}
```

{{path}}
### Path

Type `path`: an arbitrary outline given by SVG path data in `path`, with
the commands `M`, `L`, `H`, `V`, `C`, `S`, `Q`, `T`, `A` and `Z` (absolute,
or relative in lower case). Coordinates are y up, like all coordinates of
the picture; the sweep flag of arcs keeps its meaning on the screen (1:
clockwise). The outline is centered on its bounding box; `width`/`height`
(`size`) scale it. A path is filled if it is closed (`Z`); without `Z` it
is an open path, drawn with `fill: none`. The commands are mixed freely:
straight segments (`L`, `H`, `V`) meet at corners, curves (`C`, `S`, `Q`,
`T`, `A`) continue them, like the shield and the open pipe of the example
(`M -40 35 L 40 35 L 40 0 C 40 -25 15 -38 0 -45 C -15 -38 -40 -25 -40 0 Z`).
In lower case the coordinates are relative to the point before, like the
zigzag of the example (`m 0 0 l 20 30 l 20 -30 ... v -45 h -100 z`). The
heart of the example is also offered by the library as
[`heart`]({{library-heart}}).

`anchors` gives a path named anchors as points in the coordinates of its
path data (`(x;y)`, also with expressions), scaled and placed like the
path: `anchors: {tip: (0;-45)}` is the tip of the shield, `p.tip` follows
the path when it is scaled with `size` (in the example the shield is
scaled, the mark and the arrow are placed at `shield.tip`). The clouds of the library use them
for the outermost points of their lobes.

Instead of one string, `path` can be a list of segments, each a string
(`"L 10 20"`) or a list of the command and its numbers (`[L, 10, 20]`);
expressions are possible in every entry:

```yaml
path:
  - [M, 0, 0]
  - [L, "${w}", 0]
  - [A, 10, 10, 0, 0, 1, "${w}", 20]
  - Z
```

<p align="center"><img src="examples/elements/path.png" alt="path"></p>

```yaml
{{include}{../examples/elements/path.yaml}}
```

{{image}}
### Image

Type `image`, also `picture`: a bitmap or SVG image given by `src`, a file
or URL relative to the description that names it (also an included one or
a library: `svg/de.svg` in `lib/std/flags/piclib.yaml` is
`lib/std/flags/svg/de.svg`, loaded by URL when the library is; a value
starting with an expression, `${img}`, is kept as given), a URL
(`https://...`, loaded when rendered; the web editor loads it by
JavaScript, `-resolve` keeps it) or a data URI (`data:image/png;base64,...`).
PNG, JPEG, GIF and SVG are possible. Without `width` and `height` the image
has its natural size; with only one of them it keeps its aspect ratio.
`fit` selects how it fills the box: `contain` (default: complete, centered),
`cover` (filling the box, clipped) or `fill` (stretched). With `vector:
true` an SVG image is drawn as paths instead of an image: they can be
warped, pulled and skewed like shapes (the cloth of a waving
[flag](lib/std/flag/README.md)). Converted are paths, the basic shapes, groups
with transforms, `use` and `symbol`, markers, clip paths (convex: else
their convex hull) and the crop to the visible part; gradients get the
average color of their stops, texts, embedded images, masks, patterns and
filters are omitted. Images are
clipped by `corners` and `sector`; `stroke` draws a frame, `fill` the
background, and they rotate, scale and cast shadows like shapes.

<p align="center"><img src="examples/elements/image.png" alt="image"></p>

```yaml
{{include}{../examples/elements/image.yaml}}
```

{{text-element}}
### Text element

Type `text`: a box consisting of a text only. Its size is computed from the
text and the [font metrics]({{fonts}}) (plus padding, default 0.3 × font size),
unless `width`/`height` are given. All [text settings]({{text}}) are possible.
The box is not drawn by default: use `text.background`, `text.border` and
`text.radius`, or `stroke`, `fill` and `corners` like for a rectangle.

Text elements are positioned like other elements. Without `anchor`, the
anchor follows the alignment: `w` for `align: left`, `e` for `align: right`,
so left aligned texts are placed with their left side at `at`. Every other
element can carry a text as label (`text` field), the same settings apply.

<p align="center"><img src="examples/elements/text.png" alt="text"></p>

```yaml
{{include}{../examples/elements/text.yaml}}
```

{{curved-text}}
### Curved text

Type `curvedtext`: a text set along a path given by `points` (local
coordinates, `route: straight`, `curved` or `arc`), character by character like
[texts following lines]({{texts-following-lines}}). Its outline is the band
around the text along the path: `fill` and `stroke` draw it (default
none), and it gives the size of the element, its anchors and clipping
(`t.*`). So a curved text is placed like any element (`at`, flow, align
and table) and can be the label of another element (`labels: [{element:
{type: curvedtext, ...}}]`).

| field | meaning |
|-------|---------|
| `points` | the path, at least two points |
| `route` | `straight` (default), `curved`: a spline through the points, or `arc`: the circular arc through three points (start, a point on the arc, end) |
| `corners` | cut or rounded corners of the band, see [Corners]({{corners}}): the vertices 1 to 4 are the start and the end of the upper side, the end and the start of the lower side |
| `text` | the text; `side`: `center` (default: the path through the middle of the text), `above`, `below`, `left` or `right`, `position` and `gap` as for texts of lines; `padding`: the room around the text in the band (default 15% of the font size) |

<p align="center"><img src="examples/curvedtext.png" alt="curvedtext"></p>

```yaml
{{include}{../examples/curvedtext.yaml}}
```

{{point}}
### Point

Type `point`, also `coordinate`: an invisible element without size. Points
name positions used by other elements, for example to compute coordinates
once and use them several times. All anchors of a point are its position.

<p align="center"><img src="examples/elements/point.png" alt="point"></p>

```yaml
{{include}{../examples/elements/point.yaml}}
```

{{element-modifications}}
## Modifications of elements

Modifications are no element types of their own, they are fields of the
elements they modify. There are two kinds:

- [Rendering fields]({{rendering-fields}}) change how an element itself is
  drawn: they smooth, cut or crop its outline, warp, skew or pull it.
- [Modifying nested elements]({{modifying-nested-elements}}): a group or
  component instance with such a field (`rotate`, `scale`, `warp`,
  `skew`, `pull`) modifies its parts as a whole; fields of the parts
  exclude them from the rotation, the scaling or the distortion.

{{rendering-fields}}
### Rendering fields

Fields of an element that change its own form. For a shape they change its
outline, for a group or an instance the drawing of all of its parts.
A field is never silently ignored: where it has no meaning for a kind of
element it is reported as error (for example `smooth` for circles, paths,
groups and instances, `sector`, `rotate`, `scale` and `openEdges` for lines,
which follow their points: put them into a group to rotate or scale them).

{{smooth-outlines}}
#### Smooth outlines

`smooth: true` replaces the outline of a polygonal shape (triangle, diamond,
polygons, stars, `points`) by a closed spline through its vertices
(Catmull-Rom). Corners cannot be combined with it.

<p align="center"><img src="examples/elements/smooth.png" alt="smooth"></p>

```yaml
{{include}{../examples/elements/smooth.yaml}}
```

{{sectors}}
#### Sectors

`sector` cuts a sector out of a shape: pie slices, ring segments, rings.
Groups and instances are clipped to the sector of their box (see
[Crop]({{crop}})).

| field | meaning | default |
|-------|---------|---------|
| `from`, `to` | angles in degrees (counterclockwise, 0 is east), the sector runs counterclockwise from `from` to `to` | |
| `center` | anchor of the shape the rays start from (`c`, `sw`, `@30`, …) | the center |
| `inner` | inner radius as fraction of the outer one (ring segments) | 0 |
| `chord` | closes the arc with the chord between its ends instead of the rays to the center: a circular segment (not with `inner`) | `false` |

The border of ellipses and circles is followed exactly, other shapes are
cut along their outline. `from: 0, to: 360` with `inner` gives a ring. The
anchors of the element stay those of the complete shape.

<p align="center"><img src="examples/elements/sector.png" alt="sector"></p>

```yaml
{{include}{../examples/elements/sector.yaml}}
```

`openEdges` (see [Stroke]({{stroke}})) leaves parts of the border of a
sector without stroke: `arc` (the outer arc), `inner` (the inner arc of
ring segments), `rays` (the edges to the center, or to the inner arc) and
`chord` (with `chord: true`), for example a filled circular segment with a
stroke only along its arc (`openEdges: [chord]`). Rings (`from: 0, to:
360`) have no open edges.

<p align="center"><img src="examples/sectoredges.png" alt="sectoredges"></p>

```yaml
{{include}{../examples/sectoredges.yaml}}
```

{{crop}}
#### Crop

`crop` clips the drawing of any element (shapes, images, texts, lines,
groups and instances), not its labels and captions. The visible part is
the outline of the element then: its anchors (`n`, `e`, `@30`, the
center and the centroid, the default reference point for `at`), the
clipping of lines at its outline (`a.*`), its size for the layout and the
place of its labels refer to it. The vertices (`v1`, ...) stay those of
the element. With `adjustAnchors: false` all of them refer to the uncropped
element. Lines keep their anchors (their points).

```yaml
crop: 10                                    # 10 cut off on all sides
crop: {n: 20%, e: 10}                       # single sides, % of the height or width
crop: {inset: 5, corners: 8}                # the reduced box with rounded corners
crop: {shape: circle}                       # the circle (ellipse) in the (reduced) box
crop: {points: [(-40;0), (40;0), (0;40)], route: curved}   # a closed polyline or curve
crop: {shape: circle, inset: 10, invert: true}             # everything except the circle
crop: {shape: circle, transparency: 70%}                   # the circle 30% visible
crop: {shape: circle, blur: 6}                             # the circle blurred
```

| field | meaning |
|-------|---------|
| `inset` | the inset of all sides, a [length]({{lengths}}) (relative: of the width or height); a single value is the inset |
| `n`, `e`, `s`, `w` | the inset of a side (default `inset`) |
| `shape` | `rect` (default), `circle` or `ellipse`: the shape in the reduced box; `outline`: the outline of the element itself (with `fade` a soft edge inside it, fading out towards the outline, for example of a component instance) |
| `corners` | the radius of the rounded corners of `rect` (relative: of the smaller side) |
| `points` | the points of a closed polyline (at least three): vectors relative to the center of the element (`(-20;10)`, `30@45`), not with the insets and the shape |
| `route` | `curved`: a closed spline through the points |
| `adjustAnchors` | `true` (default): anchors, outline, size and labels of the visible part; `false`: of the uncropped element |
| `invert` | `true`: keeps everything except the region (a hole), the anchors stay those of the element |
| `fade` | a soft edge of the region, a [length]({{lengths}}) (relative: of the smaller side) |
| `border` | draws the edge of the region (the border to the cut off or transparent part) with this [stroke]({{stroke}}), for example `border: "2 crimson"` |
| `transparency` | instead of cutting: the transparency of the region (with `invert` of the rest), `100%` removes it, `70%` keeps it 30% visible; the anchors stay those of the element |
| `blur` | instead of cutting: the region (with `invert` the rest) is drawn blurred, the radius of the blur (a [length]({{lengths}}), relative: of the smaller side); with `transparency` also transparent; the anchors stay those of the element, see [Blur]({{blur}}) |

A [sector]({{sectors}}) of a group or an instance clips it to the sector of
its box in the same way, the sector is its outline then (with `crop`: the
sector of the cropped box). Cropped groups and instances are closed (like
with `opacity`). The example marks the anchors `n`, `e`, `s`, `w` and `c`
of each element red, those of the uncropped element gray. PowerPoint shapes (`-O shapes=true`) cannot be clipped:
there crop and sectors of groups are errors, the default picture slide
supports them.

With `shape: outline` the region is the outline of the element itself;
`fade` then gives it a soft edge inside, fading out towards the outline:
the white cloud in the example of the [cloud library]({{library-cloud}})
has `crop: {shape: outline, fade: 18}`. `border` draws the edge of the
region, in the example below for the transparent and the inverted crop.

<p align="center"><img src="examples/crop.png" alt="crop"></p>

```yaml
{{include}{../examples/crop.yaml}}
```

{{warped-shapes}}
#### Warped shapes

`warp` lays an element (a shape, a text, a line, an image, a group or a
component instance) over a path: the
width of the element runs along the path (stretched to its length), the
height across it, so that the horizontal center line of the element
becomes the path (for example bent arrows, banners, crescents).

All deformations (`warp`, `skew`, `pull`, `project`) work for every element
but points. Lines are mapped point by point and keep their center (`warp`)
or are deformed around it; texts follow `warpTexts`. Images are drawn with
the affine map fitting the deformation best (moved, rotated, scaled and
sheared, SVG cannot bend raster images), also as parts of deformed groups.

| field | meaning | default |
|-------|---------|---------|
| `points` | the points of the path, relative to the shape (y up) | |
| `route` | `straight`, `curved` (a spline through the points) or `arc` (the circular arc through three points) | `straight` |
| `side` | `center` (the path is the horizontal center line), `above` (the element stands on the path) or `below` (it hangs below it) | `center` |
| `gap` | distance of the element from the path (`above` and `below`), negative values move the path into the element; a [length]({{lengths}}), `%` of the height | 0 |
| `mirror` | `true`: the element is laid over the path from its end, mirrored like its back side (the flags of the library [flag](lib/std/flag/README.md) flying to the left) | `false` |
| `stroke` | draws the path (for example dashed as guide), see [Stroke]({{stroke}}) | none |

The outline is mapped point by point, corners, sectors and open edges
included; anchors, clipping and the size refer to the warped outline
(centered again). The text is warped with the shape: set character by
character along the warped center line of the text, like a [curved
text]({{curved-text}}) (no `position`, `anchor`, `offset`, `rotate` or
markup). With `warpTexts: outline` the outlines of the characters are
warped point by point instead, like the outline of the shape ([texts of
warped and distorted shapes]({{texts-of-warped-shapes}})). With
`warpTexts: keep` it keeps its form and is only moved: to the mapped
point where it stands in the original. Labels are placed at the anchors of the warped shape.
Of groups and component instances all parts are warped: shapes, their
texts, nested groups and instances, lines with their line ends; the
outline of the element is its warped box. Images cannot be warped (in
groups and instances they are kept), a part with `warpable: false` keeps
its form, see [Not warpable elements]({{warpable-elements}}).
On the inner side of a bend an element must not reach beyond the radius
of the bend, else its outline folds.

A diamond with [labels following its outline]({{texts-following-lines}})
and the same diamond laid over an arc (the path dashed):

<p align="center"><img src="examples/warpdiamond.png" alt="warpdiamond"></p>

```yaml
{{include}{../examples/warpdiamond.yaml}}
```

More warped shapes and component instances, each next to its original with the straight line that becomes the path:

<p align="center"><img src="examples/warp.png" alt="warp"></p>

```yaml
{{include}{../examples/warp.yaml}}
```

{{texts-of-warped-shapes}}
##### Texts of warped and distorted shapes

| `warpTexts` | texts of warped and distorted elements |
|---|---|
| `chars` (default, `true`) | character by character along the mapped center line: the positions and directions of the characters are mapped, their form is kept |
| `outline` | the outlines of the characters mapped point by point like the outline of the shape: they are bent and stretched with it (drawn as paths, also in PPTX) |
| `keep` (`false`) | unchanged, only the point it is placed at is mapped like the shape (with a `position` it is placed at the anchor of the result) |

The parts of groups and component instances inherit the setting of the
warped element, unless they set their own. Labels given by elements
(`text: {element: …}`, `labels`) are mapped the same way: placed at the
element before the deformation, then moved and turned with the mapped
center line (`chars`), warped with their parts and texts (`outline`) or
only moved (`keep`); with a `position` they are placed at the anchor of
the result.

With `outline` the outlines come from the font file; texts with fonts without a file
(the built-in metrics, for example the default `sans-serif`) are drawn
with the Go font (Go Regular or Go Bold, italic slanted). Texts with
markup are warped as outline with all their parts, [formulas]({{formulas}})
included.

<p align="center"><img src="examples/warptexts.png" alt="warptexts"></p>

```yaml
{{include}{../examples/warptexts.yaml}}
```

{{distorted-shapes}}
#### Distorted shapes

`skew` shears an element, `pull` pulls
anchors of it in a direction, the outline around them follows smoothly.

| field | meaning |
|-------|---------|
| `skew` | `[x, y]`: the angles (degrees or with unit: `5deg`, `0.1rad`) by which the vertical edges lean to the right (`x`) and the horizontal edges rise to the right (`y`), less than 80 |
| `pull` | list of pulls: `at` (a point of the element: an anchor `ne`, `s`, `v2`, `@30`, …, a point expression `c + (30;0)` or an anchor of a part `d.c`), `by` (the vector `[x, y]`, y up) and `radius` (a [length]({{lengths}}), `%` of the distance of the farthest point: the points within it follow, the less the farther they are; default the distance of the farthest point of the outline: the whole shape follows, only that point stays) |

The skew is applied first (around the center), then the pulls in their
order, each at the position of its anchor moved by the previous ones.
The outline, the parts of groups and component instances (with their
lines and line ends) and the texts are mapped as for [warped
shapes]({{warped-shapes}}) (`warpTexts`), also together with `warp` (after
it). With `warpTexts: outline` the characters are also sheared (`skew`)
or deformed (`pull`) with the shape, see [texts of warped and distorted
shapes]({{texts-of-warped-shapes}}). Anchors, clipping and the size refer to the distorted outline.
Images cannot be distorted, parts with `warpable: false` keep their form
(see [Not warpable elements]({{warpable-elements}})).

`pull` accepts any point of the element as `at`: an anchor, also angle
anchors (`@135`, the border point in that direction) and vertices
(`v2`), a point expression of its anchors and vectors (`c + (30;0)`,
also inside the shape: the outline within the radius around it
follows) and, for groups and component instances, anchors of their
parts (`d.c`).

<p align="center"><img src="examples/pull.png" alt="pull"></p>

```yaml
{{include}{../examples/pull.yaml}}
```

{{flip}}
#### Mirroring

`flip` mirrors an element at an axis through its center: a shape, a
group or a component instance, with its parts, lines and texts.

| value | axis | effect |
|-------|------|--------|
| `horizontal` | vertical axis | left and right swapped |
| `vertical` | horizontal axis | top and bottom swapped |
| `diagonal` | the rising diagonal (45°) | the right side goes to the top |
| `antidiagonal` | the falling diagonal (-45°) | the right side goes to the bottom |
| an angle | the axis in this direction (`30`, `0.5rad`) | |

The mirroring is applied first, before `skew`, `pull`, `project` and `rotate`
(the element is mirrored in its own coordinates, then rotated). Texts are
mirrored as a whole (`warpTexts: outline`, the default for `flip`): in the
SVG they stay texts with the mirroring as transformation, in the font of
the viewer like the other texts (with `project` or `pull` as well, and in
PowerPoint, they are drawn as outlines).
`warpTexts: keep` keeps them readable at their mirrored position. Parts
with `warpable: false` (for example an element passed as label of a
component) are not mirrored, only moved with their center, see [Not
warpable elements]({{warpable-elements}}). A label that is not mirrored is placed
at the mirrored place of its point (the center of the label area, also of
an asymmetric one), and [autosize and fit]({{autosize}}) use the room of
the mirrored shape: with `diagonal` or `antidiagonal` its sides are
swapped, a box grows in its height for a long label, so that it is wide
after the mirroring. The gradients of the element and its parts are
mirrored with it: of the fill, the stroke, the text, the fade and the
blur (their angles, centers and focuses; conic ones run the other way
round). `omitFlip` lists the ones that are kept, as a list or separated by
commas: `omitFlip: [fill, fade]`, `omitFlip: "fill, fade"`. Named
anchors (vertices, anchors of parts) follow the mirroring, the compass
anchors refer to the mirrored outline (`anchorBase: original`: to the
original one), see [Distorted shapes]({{distorted-shapes}}).

<p align="center"><img src="examples/flip.png" alt="flip"></p>

```yaml
{{include}{../examples/flip.yaml}}
```

{{projections}}
#### Projections

`project` wraps an element around a
surface seen from the front: `project: sphere`, `cylinder` or `cone`, or

```yaml
project: {shape: cylinder, axis: vertical, wrap: 120, tilt: 25}
project: {shape: cone, top: 0.4}
```

| field | meaning |
|-------|---------|
| `shape` | `sphere`, `cylinder` or `cone` |
| `axis` | the direction of the axis of cylinders and cones: `vertical` (default) or `horizontal` |
| `wrap` | the angle of the surface the width of the element (horizontal axes: its height) covers, default 120, at most 360 |
| `tilt` | cylinders and cones seen from above (positive) or below, an angle less than 80 |
| `top` | cones: the radius at the narrow end (top or left) relative to the wide one, default 0.4 (0: a pointed cone) |

The middle of the element stays in front. The outline, the parts of
groups and component instances and their texts are mapped (with
`warpTexts`, default `outline` for projections: the characters are mapped
as a whole); fill patterns and gradients stay unmapped, draw lines (like
the grid below) to show the surface. A projection follows skew and pull.

<p align="center"><img src="examples/project.png" alt="project"></p>

```yaml
{{include}{../examples/project.yaml}}
```

{{anchor-base}}
##### Anchors of warped and distorted elements

`anchorBase` selects the geometry the compass, angle and vertex anchors of a
warped or distorted element refer to (also those of `pull`, which always
refer to the original):

| value | anchors |
|-------|---------|
| `result` | (default) the border points of the warped or distorted outline in their directions |
| `original` | the anchors of the original, moved with the element |

Own anchors (`anchors`), the center and the centroid are not affected.

<p align="center"><img src="examples/anchorbase.png" alt="anchorbase"></p>

```yaml
{{include}{../examples/anchorbase.yaml}}
```

{{modifying-nested-elements}}
### Modifying nested elements

To modify an element as a whole it is put into a group (or it is the part
of a component instance, or an element given as a parameter, like the
cloth of the library component `flags:flag`); the group carries the
modification: `{type: group, warp: {...}, elements: [...]}`. Its parts are
rotated, scaled, warped, skewed and pulled with it. Fields of the parts
decide how they take part (they can also be set from outside with
[`restyle`]({{restyle}})):

| field | the part |
|-------|----------|
| `upright` | keeps its orientation, only its place is rotated |
| `resizable` | `false`: keeps its size, only its place is scaled; `true`: a text is scaled, too (texts keep their size by default, `scaleTexts: true` at the group scales all) |
| `warpable: false` | keeps its form, only its center is mapped by a warp or distortion |
| `warpTexts` | how its texts follow a warp or distortion (`chars`, `outline`, `keep`) |

{{upright-elements}}
#### Upright elements

Rotating a group or an instance rotates its elements with it. With
`upright: true` an element keeps its orientation relative to the canvas:
only its position (its center) is rotated with the enclosing elements, for
example a text in a rotated sign. A `rotate` of an upright element is the
rotation relative to the canvas. At an instance or group `upright` applies to it
as a whole (its parts keep their places in it); it is given where the
element is used, for elements of components from outside with
[`restyle`]({{restyle}}) (`restyle: {.c: {upright: true}}`).

`upright` only affects drawing: the layout always refers to the
orientation of the component. Anchors (`l.n`, `l.e`, …), the outline used
for clipping lines, `around`, flow placement and the bounding box of the
enclosing group are computed as without `upright` and rotate with the
enclosing elements, so the layout does not change when an instance is
rotated. Only the drawing (outline, text, label and caption) is turned
around the element's center. For elements that are not rotationally
symmetric, anchors and clipped line ends therefore lie on the outline of
the component, not on the drawn one. This works for all elements, through all
levels of groups and instances, and for line end symbols, which then do
not follow the direction of the line.

The `upright` of a [text]({{text}}) (`text: {upright: true}`) does the same
for the label of an element only.

<p align="center"><img src="examples/upright.png" alt="upright"></p>

```yaml
{{include}{../examples/upright.yaml}}
```

{{resizable-elements}}
#### Resizable elements

Scaling a group or an instance (`scale`, also by `around`) scales its
elements with it, except text elements: they are not resizable by default
and keep their size, so a text stays readable in a smaller or larger
instance. `resizable` selects this for any element: with `resizable: false`
an element keeps its size relative to the canvas, only its position (its
center) is scaled with the enclosing elements; `resizable: true` lets a
text element scale. An own `scale` of the element still applies. Like all settings,
`resizable` can be given from outside with [`restyle`]({{restyle}}). Like
`upright`, `resizable` only affects drawing, the layout refers to the size
of the component. Lines follow their points, `resizable: false` is not
possible for them; labels and captions scale with their element, unless
the text is not resizable: `text: {resizable: false}` keeps the size of a
label (or caption) relative to the canvas, while its shape scales; its
position is that of the scaled shape.

`scaleTexts: true` at a group or instance makes all its text elements
(also those of nested instances) resizable, so the same component can be
used in different sizes, texts included. A `resizable` of an element
still wins.

<p align="center"><img src="examples/resizable.png" alt="resizable"></p>

```yaml
{{include}{../examples/resizable.yaml}}
```

{{warpable-elements}}
#### Not warpable elements

Warping or distorting a group or an instance ([`warp`]({{warped-shapes}}),
[`skew` and `pull`]({{distorted-shapes}})) maps its parts with it:
shapes, texts, nested groups and instances and lines. With
`warpable: false` a part keeps its form: it is only moved with its center
(the center is mapped), its orientation and size stay, also for its own
parts. Unlike `upright` and `resizable`, its anchors and its outline for
clipping are those of the drawn, not distorted form. Lines of the
distorted element are mapped with it (they follow their points), so
`warpable: false` is not possible for them; for the text of a warped
shape there is `warpTexts: keep`.

<p align="center"><img src="examples/warpable.png" alt="warpable"></p>

```yaml
{{include}{../examples/warpable.yaml}}
```

{{grouping-elements}}
## Grouping elements

Elements that contain other elements and place them: groups, alignments,
tables, trees and graphs. They are placed, rotated, scaled and referenced
as a whole, their parts by `group.part`.

{{group}}
### Group

Type `group` (the default for elements with `elements`): elements given in
place, which are placed, rotated, scaled, ordered and referenced as a whole,
like an instance of a component without parameters.

| field | meaning | default |
|-------|---------|---------|
| `elements` | the elements of the group | |
| `anchors` | additional named anchors: `{in: a.w}` | |
| `flow` | flow direction of the elements without `at` | enclosing flow |
| `flowGap` | distance of elements placed by flow, a [length]({{lengths}}) | enclosing gap |
| `group` | ordering context: `open` or `closed` | open, closed with `fill`/`stroke`/`opacity`/`shadow`/`glow` |
| `fill`, `stroke` | a frame around the elements, drawn below them | no frame |
| `padding` | distance of the frame from the elements, a [length]({{lengths}}) or a pair `[x, y]` (`%`: of the width and height of the content) | 10 |
| `corners` | corners of the frame, see [Corners]({{corners}}) | |

- The elements are given with the same syntax as on the top level and may
  be groups or component instances themselves. Their names only have to
  be unique inside the group; from outside they are addressed by paths
  (`g.b.ne`, `g.row.x.*`).
- Points inside the group refer to the group's coordinate system. They
  can also refer to elements outside the group, from the inside out up to
  the next component (components are self-contained). Such a group is
  positioned by its content: its coordinate system is the one of the
  enclosing context, so it must not have `at`, `around`, `anchor`,
  `rotate` or `scale`, and it is not placed by flow. Its elements are
  placed relative to the outer elements, for example below a header:

  ```yaml
  - {name: head, type: box, size: [120, 30]}
  - name: body
    elements:
      - {name: x, type: box, anchor: nw, at: head.sw - (0;10)}
      - {name: y, type: box, anchor: w, at: x.e + (20;0)}
  ```

  An outer element cannot in turn depend on such a group (cyclic
  dependency).
- The outline of a group is the bounding box of its content, so `g.ne`,
  `g.*`, `around: [g]` and `around` on a group itself work like for
  instances. With `fill` or `stroke` the group gets a frame: the box of its
  content enlarged by `padding`, with `corners`, `shadow` and the label of
  the group; the frame is its outline then (lines end at it, the anchors
  are on it). A scope is no object and has no frame: it gets one by a
  named group in it (see [Scopes]({{scopes}})). `origin` is the origin of the group's coordinate system.
- Groups are open ordering contexts, with `fill`, `stroke`, `opacity`, `shadow`, `glow`, `fade`,
  `crop` or `sector` they are closed (see [Drawing order]({{drawing-order}})). The flow gap is `flowGap`,
  default the gap of the enclosing context (`gap` is the gap for `around`).
- `rotate` and `scale` of a single element are the short form of a group
  with one element.

<p align="center"><img src="examples/elements/group.png" alt="group"></p>

```yaml
{{include}{../examples/elements/group.yaml}}
```

Frames of groups, also of a group in a scope:

<p align="center"><img src="examples/groupframes.png" alt="group frames"></p>

```yaml
{{include}{../examples/groupframes.yaml}}
```

{{union}}
### Union

Type `union`: the outlines of its elements are joined to one shape, filled
and stroked once by the union, without the inner edges where they
overlap. The elements are laid out like those of a [group]({{group}}), in
the coordinates of the union, and only give their outlines: shapes,
closed lines and instances (their outline). They are not drawn
themselves; of instances the elements besides their outline element are
drawn above the union with their own look (the creases of the
[cloud]({{library-cloud}}), the emblem of a badge). The union is a shape:
`fill`, `stroke`, `shadow`, `text` and the anchors (on the joined
outline) are its own, its elements are referenced by `u.part`.

| field | meaning | default |
|-------|---------|---------|
| `elements` | the elements giving the outline | |
| `flow`, `flowGap` | like for groups | enclosing flow and gap |

The [callout]({{library-callout}}) of the library joins its bubble and
tail this way.

<p align="center"><img src="examples/elements/union.png" alt="union"></p>

```yaml
{{include}{../examples/elements/union.yaml}}
```

{{cut}}
### Cut and intersection

Type `cut`: the outline of its first element without the outlines of the
others: an element inside the first one gives a hole, one at its edge a
notch. Type `intersection`: the area common to the outlines of all its
elements. Like a [union]({{union}}) the elements are laid out like those of
a group, in the coordinates of the element, and only give their outlines
(shapes, closed lines and instances); give them `at`, else they are placed
by the flow. The result is one shape, filled and stroked once, also along
the cut edges, with the anchors on the new outline: lines end at it, and
`fill`, `stroke`, `shadow` and `text` are its own. Holes are parts of the
outline, in SVG and in PPTX shapes. Of instances the elements besides their
outline are drawn above a cut for the first element only, never above an
intersection.

| field | meaning | default |
|-------|---------|---------|
| `elements` | the elements giving the outlines; of a cut the first one is cut, at least two | |
| `flow`, `flowGap` | like for groups | enclosing flow and gap |

Unlike [crop]({{crop}}), which hides parts of any content when drawing
(also images, texts and components) and keeps the outline of the element
with `invert`, `cut` and `intersection` make a new shape of outlines.
This shows in the shadow, the stroke and the anchors: the hole of a cut is
no part of the shape, so the shadow falls into it and the stroke runs
around it; a crop only hides the region while drawing, the element keeps
its outline, the shadow is that of the whole element, cropped with it, and
there is no stroke at the edge of the region (`crop: {border: ...}` draws
one). With `transparency` the region keeps the content, dimmed.

<p align="center"><img src="examples/cutcrop.png" alt="cut and crop"></p>

```yaml
{{include}{../examples/cutcrop.yaml}}
```

<p align="center"><img src="examples/elements/cut.png" alt="cut and intersection"></p>

```yaml
{{include}{../examples/elements/cut.yaml}}
```

{{align}}
### Align

Type `align`: a group whose elements are aligned and distributed. Every
element has a reference point, its `anchor` (default `cellAnchor`,
default the `centroid`).

| field | meaning | default |
|-------|---------|---------|
| `elements` | the elements | |
| `gap` | distance per axis: a [length]({{lengths}}) (both axes, `%` of the largest element), `[x, y]` or `{x: 10}`, `{y: 10}` | no gap |
| `cell` | cell size on axes with gap: `max`, `min`, `avg`, `pack` or a function, also per axis: `{x: max, y: pack}` | `max` |
| `cellAnchor` | default anchor of the elements | `centroid` |
| `anchors` | additional named anchors | |

- On an axis **without gap** the anchors of all elements get the same
  coordinate: `gap: {x: 10}` puts the anchors on a horizontal line, the
  elements are aligned at their top (`n`), center (`c`) or bottom (`s`).
  Without any gap all anchors coincide.
- On an axis **with gap** the elements follow each other in list order
  (from left to right, from top to bottom). With `cell: pack` the bounding
  boxes have the distance gap. Otherwise the anchors have the distance
  cell + gap, where the cell is computed from the sizes (widths or heights)
  of all elements: `max` (all elements in cells of the largest size),
  `min`, `avg` or a [function]({{functions}}) of the document taking the list
  of sizes: `cell: pitch` with `functions: {"pitch(sizes)": "max(sizes) + 5"}`.
- Elements with `at` or `around`, and lines, are not arranged: they are
  placed as usual, relative to the arranged elements.
- The whole is placed like a group with `at` and `anchor` (or by flow),
  its outline is the bounding box of the content.

```yaml
- type: align              # bottom aligned, 10 between the boxes
  gap: {x: 10}
  cell: pack
  cellAnchor: s
  elements:
    - {type: square, size: 30}
    - {type: circle, radius: 25}
```

<p align="center"><img src="examples/align.png" alt="align"></p>

```yaml
{{include}{../examples/align.yaml}}
```

{{table}}
### Table

Type `table` (the default for elements with `rows`): elements arranged in
rows and columns.

| field | meaning | default |
|-------|---------|---------|
| `rows` | the rows: lists of cells | |
| `gap` | distance between columns and rows: a [length]({{lengths}}) (`%` of the largest element), `[x, y]` or `{x: .., y: ..}` | 0 |
| `cell` | cell size: `pack`, `max`, `min`, `avg` or a function, also per axis `{x: .., y: ..}` | `pack` |
| `cellAnchor` | default position of the elements in their cells: `c` or a compass direction | `c` |
| `anchors` | additional named anchors | |

- A cell is an element, a text (a text element, `"${s}"` too) or `~` (an
  empty cell). Rows may have different lengths: the number of columns is
  the length of the longest row.
- With `cell: pack` every column is as wide as its widest element and
  every row as high as its highest one. Otherwise all columns (rows) have
  the width (height) computed from the widths (heights) of all elements,
  like for [align]({{align}}).
- The `anchor` of an element (default `cellAnchor`) is a compass
  direction: the element's bounding box is put to this position of its
  cell, for example `w` to the middle of the left side. This is a position
  of the box, not a reference point: by default (`c`) the box is centered
  in its cell, also for triangles.
- Rows and cells can be repeated: a `repeat` entry in `rows` has `rows`
  as body, a `repeat` entry in a row `elements` (cells).
- The elements of the cells cannot have `at` or `around`. They are
  addressed by name like the elements of a group: `t.a.ne`.

```yaml
- type: table
  gap: {x: 20, y: 10}
  rows:
    - [{type: square, size: 30}, {type: circle, radius: 30}]
    - ["square", "circle"]           # texts below the largest element
    - repeat: {values: [1, 2], var: k}
      rows:
        - - repeat: {values: [5, 10], var: r}
            elements:
              - {type: circle, radius: "${r * k}"}
```

<p align="center"><img src="examples/table.png" alt="table"></p>

```yaml
{{include}{../examples/table.yaml}}
```

{{tree}}
### Tree

Type `tree`: a tree of elements. `elements` are the roots, every node is
an element (any shape, text, group, component instance) and may have
`children`, a list of nodes again with children. All nodes of a depth lie
on one level over all subtrees: a row (flow `down`, the default, or `up`)
or a column (`right` or `left`); within a level a node is centered on its
level. A node is centered over its children, subtrees do not overlap.

| field | meaning |
|-------|---------|
| `elements` | the roots of the tree (several roots give a forest) |
| `children` | (at a node) the child nodes |
| `flow` | the direction of growth: `down` (default), `up`, `right` or `left` |
| `gap` | the horizontal and vertical distance of the nodes (lengths `[x, y]`, `%` of the largest node, default `[20, 40]`, for `right` and `left` `[40, 12]`) |
| `edges` | the line specification of the edges: `type` (`line`, default, or `arrow`), `style`, `stroke`, `arrow`, `route` (for example `manhattan` or `curved`), labels, ... |

The edges run from the side of a node facing its children (`s` for flow
down) to the opposite side of the child (`n`). The nodes are placed by the
tree (`at` and `around` are not possible for them); with a `name` they can
be referenced from outside like the elements of groups (`org.c.ne`).

A node can be a tree itself, for example a subtree growing to the right in
a tree growing down (a **crosswise subtree**): it is one block on the
level of its root, the root (its first root) lies on the level line
like the other nodes of the level, the edge ends at the root, and the
whole subtree counts for the width and the extent of the level.

```yaml
- type: tree
  edges: {route: manhattan}
  elements:
    - {type: box, text: Root, children: [{type: box, text: A}, {type: box, text: B, children: [...]}]}
```

<p align="center"><img src="examples/tree.png" alt="tree"></p>

```yaml
{{include}{../examples/tree.yaml}}
```

{{graph}}
### Graph

Type `graph`: nodes and edges placed by a layout. `nodes` are the nodes
(all elements except lines), `edges` are the edges (lines between nodes,
`from` and `to` refer to nodes). Nodes without `at` are free: a stress layout places
them so that their distances approximate the lengths of the shortest paths
between them (times `edgeLength`), overlaps of nodes are removed
afterwards. Nodes with `at` are fixed:

- relative to other fixed nodes or to elements **outside** of the graph:
  they keep their position, the free nodes are placed around them (the
  graph is then positioned by its content, so `at` and `anchor` of the
  graph are not possible);
- relative to **one free node**: they form a rigid cluster with it, the
  layout moves the cluster as a whole;
- relative to several free nodes: they are placed by their `at` after the
  layout;
- relative to the **frame of a group** (`at: platform.e + (50;0)`, also
  together with nodes: `at: "(x(platform.w) - 50; y(lb))"`): they are
  placed by their `at` after the layout, when the frames are known, for
  example next to a group (see the [nested groups]({{nested-groups}})).

| field | meaning |
|-------|---------|
| `nodes` | the nodes: elements except lines |
| `edges` | the edges: lines (default type `line`) whose `from` and `to` refer to nodes |
| `edgeLength` | the ideal length of the edges, a [length]({{lengths}}) (`%` of the largest node, default `100`) |
| `minLength` | at an edge (or in `edgeDefaults`): the minimal length of the edge, the distance of the outlines of its nodes (joint layout), a [length]({{lengths}}) (`%` of `edgeLength`) |
| `edgeDefaults` | the defaults of the edges (`type`, `style`, `stroke`, `arrow`, `route`, ...), overridden by the settings of each edge |
| `avoid` | elements outside of the graph whose areas the free nodes do not overlap, for example elements that fixed nodes refer to |
| `groups` | groups of nodes laid out close together: frame elements (default type `box`, `gap` 10) whose `members` lists the names of their nodes (and groups); the frames are drawn behind the nodes, other free nodes are kept out of them |
| `groupEdges` | `direct` (default) or `split`: edges to nodes of other groups end at the frame of the group, edges from there lead to the nodes (see below) |
| `groupLayout`, `groupDefaults`, `groupLinks` | the layout, the defaults and the links of groups, see [Nested groups]({{nested-groups}}) |
| `collapsed` | the closed groups, see [Closed groups]({{closed-groups}}) |

The layout is deterministic. Nodes are referenced from outside by the
name of the graph: `g.x.n`.

<p align="center"><img src="examples/graph.png" alt="graph"></p>

```yaml
{{include}{../examples/graph.yaml}}
```

{{groups-of-nodes}}
#### Groups of nodes

The nodes of a graph can be grouped with `groups`: the layout prefers
short distances between the members of a group and longer ones to the
other nodes, the frame of a group is kept free of the other free nodes. A frame with `stroke: none` and
`fill: none` only keeps the nodes together. Frames are named (default
`group_N`) and can be referenced like other elements: `g.group_1.n`.

<p align="center"><img src="examples/graphgroups.png" alt="graph groups"></p>

```yaml
{{include}{../examples/graphgroups.yaml}}
```

With `groupEdges: split` an edge between nodes of different groups is
split: the edge ends at the frame of the group of its target, an edge
from there leads to the target node. If the source is a member of
another group, its part starts at the frame of that group, an edge from
the source node leads there. Edges with the same source (or source group)
and target group share the edge between them, which takes the settings
(and text) of the first of them; the edges inside of the groups take the
same settings without `via` and texts. Groups without common members are
kept apart by half of `edgeLength`.

<p align="center"><img src="examples/graphsplit.png" alt="graph split edges"></p>

```yaml
{{include}{../examples/graphsplit.yaml}}
```

{{nested-groups}}
#### Nested groups

Groups may contain groups: `members` lists nodes and the names of other
groups. Groups containing groups have a default `gap` of 30, room for
the pipes between the frames. With `groupLayout: nested` the groups are laid out recursively:
bottom up, the content of each group is laid out on its own, which gives
the size of its frame; top down, the frames are laid out as nodes of the
enclosing group (or the graph), and the points where the edges to the
other nodes meet a frame are fixed for the layout of its content. Nodes
with edges to the outside move towards these points. This needs groups
that are disjoint or nested (no partial overlaps) and no fixed nodes in
groups, otherwise the joint layout (`groupLayout: joint`, the default) is
used. Split edges pass the frames of all groups from the outside in.

| field | meaning |
|-------|---------|
| `groupLayout` | `joint` (default): all nodes are laid out together, the groups by attraction; `nested`: the groups are laid out recursively as nodes |
| `groupDefaults` | the defaults of the groups (like a style: `fill`, `stroke`, `corners`, `caption`, ...) |
| `groupLinks` | the settings of the parts of split edges between the frames of two groups, for example a double line as a pipe: `{stroke: {lines: 2, spacing: 2.5}}` |
| `linkCounts` | `true`: the pipes are annotated with the number of the edges they carry, for each direction at its start (like multiplicities in UML) |

Parts of edges in opposite directions between the same frames or nodes
are drawn as one part with line ends at both ends (also inside of the
groups). The caption of a group can be docked at every side or corner of
its frame (`position`, `anchor`), with `inside: true` inside of the
frame, for example at the upper left corner:
`caption: {value: apps, position: nw, anchor: nw, inside: true}`; the
layout makes room for it. A caption at a side (`n`, `s`, `e`, `w`, without
`offset` and `rotate`) moves along the side away from the edges crossing
the frame there.

<p align="center"><img src="examples/graphnested.png" alt="graph nested"></p>

```yaml
{{include}{../examples/graphnested.yaml}}
```

{{closed-groups}}
#### Closed groups

A closed group is shown as a node instead of its members: the frame
element with its caption (or text) inside. Edges to its members end at
the node, edges inside of the group are omitted, multiple edges between
the same nodes are merged. Enclosing groups contain the node instead of
the members. The closed groups are given by `collapsed`:

- at a group: `collapsed: true`;
- at the graph: the list of the names of the closed groups, or `true` for
  all groups. The list can be given by a parameter of a component:
  `collapsed: ${closed}`.

The groups are named by `name` (default `group_N`).

<p align="center"><img src="examples/graphcollapsed.png" alt="graph collapsed"></p>

```yaml
{{include}{../examples/graphcollapsed.yaml}}
```

{{lines-arrows-connectors}}
## Lines, arrows and connectors

Lines connect points and elements: plain lines, arrows, block arrows,
branched, flash and tapered lines, shapes between two points, loops and
lanes, and their texts.

{{line}}
### Line

Type `line`, also `connector`. A line is given by points, not by `at`:

| field | meaning |
|-------|---------|
| `from`, `to` | start and end point, also lists of points for a [branched line]({{branched-lines}}) |
| `via` | list of intermediate points |
| `junction` | the point where a [branched line]({{branched-lines}}) branches (default: the center of its ends) |
| `corners` | cut or rounded corners at the `via` points |
| `arrow` | line end symbols, see [Arrow]({{arrow}}) |
| `stroke` | line style |
| `route` | `straight` (default), `manhattan` (also `orthogonal`): horizontal and vertical segments, `curved` (also `smooth`, `spline`): a spline through the points, `flash` (also `lightning`): each segment as a zigzag like a lightning, see [Flash lines]({{flash-lines}}), `arc`: a circular arc, see [Arcs]({{arcs}}) |
| `gap` | distance of the line ends from their points, for clip mode (`a.*`) from the outlines: one [length]({{lengths}}) for both ends or `[start, end]` (`%` of the distance of the ends); negative values extend the line beyond its points (into the elements) |
| `lanes`, `laneGap` | parallel lanes, see [Lanes]({{lanes}}) |
| `block` | width of a block arrow, a [length]({{lengths}}) (`%` of the distance of the ends, branched lines: of the longest arm): the line is drawn as a filled outline, see [Block arrows]({{block-arrows}}) |
| `taper` | `true`: the line is a shape, thin at its ends and as wide as `block` in the middle, with the usual line ends, see [Tapered lines]({{tapered-lines}}) |
| `bend` | the position of the cross bar of a route over two corners (z and u forms, `manhattan`, or `curved` between anchors): the length of the first segment, a [length]({{lengths}}): a number or a percentage of the distance of the ends (`bend: 25%`, `bend: 70`); for `arc` routes the height of the arc, see [Arcs]({{arcs}}); for straight lines the height of a bow, see [Bowed lines]({{bowed-lines}}) |
| `bendAt` | straight lines with `bend`: the position of the belly along the line, a [length]({{lengths}}) from the start: a number or a percentage of the distance of the ends (default `50%`) |
| `bendForm` | straight lines with `bend`: `soft` (a round curve through the belly: a circular arc with the belly in the middle, else an elliptic arc, default) or `corner` (two straight segments with a corner at the belly) |
| `flash` | draws the routed line (also an arc or a curve) as a lightning bolt with two corners: `true` (amplitude 9% of the length), the amplitude, a [length]({{lengths}}), or `{amplitude: …, width: …}` (`width`: the distance of the corners along the line, default 5%), see [Flash lines]({{flash-lines}}) |
| `loop` | the loop of a line from an element to itself (`from: a.*, to: a.*`): its position, a compass direction (default `n`), or `{at: e, size: 12}` with the radius, see [Loops]({{loops}}) |
| `closed` | closes the line chain (from the last point back to `from`): a closed line is filled with `fill` |

```yaml
- type: line
  from: a.*                  # clip mode: border of a
  via: [a.s - (0;40), b.n + 30@90]
  to: b.n
  corners: {size: 10, style: round}
```

All points are [point expressions]({{points}}). The first term of `from` and
`to` may use clip mode (`a.*`): the line is computed between the centers (or
the neighboring `via` points), and ends where it crosses the border of the
element.

Points of `via` and `to` with a leading `+` are relative to the previous
point of the line: `from` or the last `via` point. A line is drawn by
steps (`from: a.s, via: [+(0;-30), +60@0], to: +30@90`) or with a
direction and a length from its start (`from: a.*, to: +80@30`: 80 in the
direction 30° from the center of `a`, the start is clipped at its outline
as usual). The start itself cannot be relative, and relative points are
only possible for lines.

Lines have anchors: `start`, `end`, `mid`, `v<i>` (the points `from`, `via`
…, `to`) and percentages of the length (`l.30%`), see
[anchors of lines]({{points}}). Labels are put at `position` along the line,
default the middle, above the line.

Routes: `manhattan` computes the bends between the points (`via` points
are passed through); line ends at compass anchors leave the element in
the direction of the anchor (`a.n` upward). Rounded or cut `corners` are
possible for straight and manhattan routes. `curved` lines leave and enter
connected elements in the direction of the anchor, too; arrow heads follow
the tangent. Closed lines must not have arrow heads.

<p align="center"><img src="examples/routes.png" alt="routes"></p>

```yaml
{{include}{../examples/routes.yaml}}
```

{{arcs}}
#### Arcs

`route: arc` draws a line or arrow as a circular arc: through the via
point (one point on the arc), or between the ends with the height `bend`
(the distance of the middle of the arc from the middle of the line between
the ends, a [length]({{lengths}}): `bend: 40` or a percentage of the
distance of the ends, default `25%`, positive to the left of the direction
of the line, negative to the right). The ends at elements are clipped toward
the middle of the arc, `gap` is measured along the arc. A closed arc
(`closed: true`) is closed by its chord and filled: a circular segment,
like a [sector]({{sectors}}) with `chord: true`. Rounded corners are not
possible.

<p align="center"><img src="examples/arcs.png" alt="arcs"></p>

```yaml
{{include}{../examples/arcs.yaml}}
```

{{bowed-lines}}
#### Bowed lines

A straight line or arrow with `bend` bows to the side: `bend` is the
height of the bow, the distance of its belly from the line between the
ends (a [length]({{lengths}}): a number or a percentage of the distance of
the ends, positive to the left of the direction of the line, negative to
the right). `bendAt` moves the belly along the line (default `50%`),
`bendForm` gives its form: `soft` (default), a round curve: with the belly
in the middle a circular arc (`bend: 50%` a half circle), else an elliptic
arc, the circular arc sheared along the line, its tangent at the belly
parallel to the line between the ends; or `corner`, two straight segments
with a corner at the belly. The ends at
elements are clipped toward the belly, so several lines can connect the
same elements, for example a request and its response in both directions
with the same `bend`. Via points are not possible.

<p align="center"><img src="examples/bows.png" alt="bowed lines"></p>

```yaml
{{include}{../examples/bows.yaml}}
```

<p align="center"><img src="examples/elements/line.png" alt="line"></p>

```yaml
{{include}{../examples/elements/line.yaml}}
```

{{arrow}}
#### Arrow

Type `arrow`: a [line]({{line}}) with an arrow head at the end by default.
Every line can get symbols at its start and end with `arrow`:

```yaml
arrow: end             # end, start, both, none (or ->, <-, <->)
arrow: hollow diamond  # shorthand for the end symbol
arrow:
  start: hollow circle           # [fill] type
  end: {type: square, fill: lightblue, color: navy, size: 10, width: 8}
  size: 12                       # defaults for both ends (lengths: 200% is twice the default)
```

Built-in line end symbols:

| type | default hotspot | `tip` | line |
|------|-----------------|-------|------|
| `arrow` (`triangle`), `stealth` | `tip` | the point of the head | ends at the symbol |
| `vee` (`open`), `half` (`half-left`), `half-right` | `tip` | the point of the head | ends at the hotspot |
| `diamond` | center | the front vertex | ends at the symbol |
| `circle` | center | the front point of the circle | ends at the symbol |
| `square` | center | the middle of the front side | ends at the symbol |
| `dot` | center | the center | ends at the symbol |
| `bar` (`tee`) | center | the bar (the center) | ends at the hotspot |
| `cross` | center | the middle of the front side of the cross | ends at the hotspot |
| `crow`, `fork` (crow without the middle prong) | the point where the prongs meet | the ends of the prongs | ends at the hotspot |
| `none` | | | |

The default hotspots put the arrow heads with their point onto the line
end, `crow` and `fork` with the point where the prongs meet (the prongs
reach beyond the end), all other symbols are centered on it. `hotspot: tip`
puts the front of any symbol onto the line end, so that the symbol lies in
front of it (on the line). The red dots in the picture below mark the line
ends.

The closed symbols are filled with the line color by default. `fill: none`
(shorthand `hollow ...`) draws only the outline, `fill: <color>` (shorthand
`<color> ...`, e.g. `white diamond`) fills with this color and draws the
outline in the line color. `color` replaces the line color for the symbol,
`size` is the length and `width` the width of the symbol (default length
6 + 3 × line width).

`half-left` and `half-right` draw one half of an open arrow head, on the
left or right side seen in the direction of the line (towards its end). So
two opposite lines with `half-left` give an equilibrium arrow ⇌.

<p align="center"><img src="examples/elements/arrow.png" alt="arrow"></p>

```yaml
{{include}{../examples/elements/arrow.yaml}}
```

{{hotspot-and-clipping}}
#### Hotspot and clipping

Every symbol is described for a horizontal line coming from the left and
ending on the right. Its **hotspot** is put onto the line end, then the
symbol is rotated in the direction of the line. The line either ends at the
border of the symbol (`clip: true`) or at the hotspot (`clip: false`):

```yaml
arrow:
  start: {type: circle, hotspot: n}        # circle hangs below the line
  end: {type: arrow, hotspot: w, clip: false}  # arrow behind the end point
```

| hotspot | meaning |
|---------|---------|
| `tip`, `hotspot` | the front of the symbol, see the table above (the default hotspot of arrow heads) |
| `c`, `n`, `e`, `sw`, … | anchors of the symbol's bounding box (for the horizontal line: `n` is the top, so the symbol is below the line) |
| `n + (0;2)`, `c - (3;0)` | anchors with vectors added (also in the orientation of the horizontal line) |

At the start of a line, the line runs towards the start, so the symbol is
mirrored compared to the end: `hotspot: n` puts it on the other side.
`clip` is true by default for closed symbols and elements, false for
open ones.

With `upright: true` (shorthand token `upright`, e.g. `"upright white square"`)
the symbol is not rotated in line direction: it keeps its orientation on
the canvas, also inside rotated groups. It is drawn as for a horizontal
line ending on the right, and the hotspot is given for this orientation
(`hotspot: e` is the east side on the canvas). The line is still clipped
at the border of the symbol. For element symbols, `upright: true` of the
element has the same effect.

Any element can be used as line end symbol, also instances of components:

```yaml
arrow:
  end:
    element: {type: star, radius: 8, fill: crimson}
    hotspot: c       # point of the element put onto the line end (default centroid)
    clip: true       # the line ends at the outline of the element (default)
    rotate: 0        # additional rotation
```

The element is described for a horizontal line ending on the right (its
east direction points along the line). Its hotspot is any anchor of the
element, for component instances also anchors of nested elements
(`pin.e`), optionally with vectors added; the default is the centroid (the
visual center: for triangles at a third of the height, for symmetric shapes
and instances the center)
(`anchor` is the former name of `hotspot`, its default was `e`).

<p align="center"><img src="examples/lineends.png" alt="lineends"></p>

```yaml
{{include}{../examples/lineends.yaml}}
```

Square line ends between offset triangles, a component with typed
parameters for the end points, the clipping and the hotspot:

| variant | result |
|---------|--------|
| `from: a.*, to: b.*` | clipped at the triangles: the squares are centered on the borders, the line ends at the squares |
| `from: a.centroid, to: b.centroid` | not clipped: the squares are centered on the centroids |
| `clip: false` | the line is not clipped at the symbols: it shows through the transparent square up to its center |
| `hotspot: e` | the middle of the east side of the squares (the front side in line direction) is put onto the end point at the triangle: the squares lie on the line outside of the triangles |

<p align="center"><img src="examples/squareends.png" alt="squareends"></p>

```yaml
{{include}{../examples/squareends.yaml}}
```

Upright line ends keep their orientation for every line direction:

<p align="center"><img src="examples/uprightends.png" alt="uprightends"></p>

```yaml
{{include}{../examples/uprightends.yaml}}
```

{{connectors}}
#### Connectors

Lines connect elements by referring to their anchors. With clip mode
(`a.*`, see [Points]({{points}})) the line is computed between the centroids
of the elements and ends at their borders; the line end symbols are then
put onto these end points by their hotspots.

Half arrows as connectors: two opposite lines with `half-left` give an
equilibrium arrow, `half-right` puts the barbs inside. A line with
`lanes` is drawn as parallel lanes, see [Lanes]({{lanes}}).

<p align="center"><img src="examples/halfarrows.png" alt="halfarrows"></p>

```yaml
{{include}{../examples/halfarrows.yaml}}
```

{{clipping}}
#### Clipping

There is no field to switch clipping on: a line end is clipped when it
refers to an element with the clip anchor `*` (or `clip`) instead of an
anchor:

```yaml
- {type: arrow, from: a.*, to: b.*}          # both ends at the outlines
- {type: arrow, from: a.e, to: b.*}          # only the end at b clipped
- {type: arrow, from: a.*, to: b.*, gap: 6}  # 6 units before the outlines
- {type: arrow, from: s.box.*, to: b.*}      # a part of an instance
```

The clip anchor is only possible as the first term of `from` and `to`
(see [Points]({{points}})). The line is computed between the centroids of
the elements (or towards the neighboring `via` point) and ends where it crosses the outline: so every element can
be connected without choosing an anchor, the line points to its center.
For distorted elements the distorted outline is used.

| field | effect at clipped ends |
|-------|------------------------|
| `gap` | distance from the outline (one length or `[start, end]`); negative values extend the line into the element |
| `fitEnds` | block arrows: `true` (default) fits flat ends to the form of the outline (also around corners, at the distance of `gap`) and moves heads back until they only touch it; `false` ends them straight at the clip points, see [Block arrows]({{block-arrows}}) |

A line from an element to itself in clip mode is a loop, see
[Loops]({{loops}}). Not to be confused with `clip` of line end symbols:
it decides whether the line ends at the border of the symbol or at its
hotspot, see [Hotspot and clipping]({{hotspot-and-clipping}}).

<p align="center"><img src="examples/clip.png" alt="clip"></p>

```yaml
{{include}{../examples/clip.yaml}}
```

{{block-arrows}}
#### Block arrows

`block: <width>` draws a line as a block arrow, like the block arrows of
presentation programs, but as a connector: a closed outline of this width
around the line (following `via` and the route, also `curved` and
`manhattan`), filled with `fill` and drawn with `stroke`. The line ends of
`arrow` give its heads: every line end symbol is a wide head (`size` its
length, default 0.8 times its width, `width` its width, default twice the
width of the block), `notch` notches the end (`size` the depth, default
half the width), without a line end the block ends flat. Heads take at
most 45% of the length of the line. Manhattan routes keep the last
segments long enough for the heads, the heads point in the direction of
the end of the line. `corners` rounds or cuts the corners of the route,
`bend` moves the cross bar of z and u forms. With `stroke: 0` (or `none`) a block
arrow has no outline, only its fill. With a type based on a line
and `block` the block arrow is a connector type of its own (see
[Types]({{types}})).

With clip anchors (`a.*`) the ends of a block arrow are fitted to the
outlines of the elements: a flat end follows the outline (at a box
corner, for example, it takes the form of the corner), a head moves back
until it only touches the outline, also at pointed or indented outlines.
At a corner of an element the end takes the form of the corner. Without `gap` a flat end lies on
the outline, as if the element covered the start of the arrow; with `gap` the ends keep this distance from the
outline. This holds for curved and manhattan routes as well, not for
loops. With `fitEnds: false` the ends are straight at the clip points
(on the right of the example):

<p align="center"><img src="examples/blockclip.png" alt="blockclip"></p>

```yaml
{{include}{../examples/blockclip.yaml}}
```

The other forms of block arrows:

<p align="center"><img src="examples/blockarrows.png" alt="block arrows"></p>

```yaml
{{include}{../examples/blockarrows.yaml}}
```

The same connectors as normal lines:

<p align="center"><img src="examples/connectors.png" alt="connectors"></p>

```yaml
{{include}{../examples/connectors.yaml}}
```

{{branched-lines}}
#### Branched lines

`from` and `to` can be lists of points (`to: [b.*, c.*]`): the line
branches at the `junction`. It runs from each start to the junction and
from there to each end, each of these arms routed like a line of its own
(`route`, clip mode, `gap` at the starts and ends); the start head of
`arrow` is drawn at every start, the end head at every end. Without
`junction` it is the center of the starts and ends (with clip mode: of
the centers of the elements). A list of two numbers is a vector
(`[10, 20]`), a list of vectors is given by nested lists
(`[[0, 0], [10, 20]]`). `via` and lanes are not possible for branched
lines.

A block arrow (`block`) gets one outline around all arms: the arms are
ordered around the junction and their sides meet there, like the T and
cross block arrows of presentation programs, but connected to the
elements. The arms should leave the junction in different directions
(manhattan arms leaving it in the same direction overlap).

The anchors of a branched line are those of the line from the first start
over the junction to the first end, and `junction`, `start<n>` and
`end<n>` (the ends of the arms).

<p align="center"><img src="examples/branches.png" alt="branches"></p>

```yaml
{{include}{../examples/branches.yaml}}
```

{{flash-lines}}
#### Flash lines

`route: flash` draws each segment of a line as a zigzag like a lightning:
forward beyond the middle on one side, back across the segment and to its
end. `bend` gives the amplitude, a number or a percentage of the length
of the segment (default `15%`). Flash lines can have line ends, be block
arrows and branch. A [tapered]({{tapered-lines}}) flash line is a lightning bolt.

`flash` turns any routed line into one lightning bolt: the line keeps its
route (straight, through via points, an [arc]({{arcs}}) or a curve) and
gets a single zigzag with two corners along its whole length, following
its bends. `flash: true` has the amplitude 9% of the length of the line,
`flash: 10%` or `flash: 12` another one (negative: mirrored).
`flash: {amplitude: 9%, width: 5%}` also gives the distance of the two
corners along the line (relative: of its length, default 5%): larger
values give a wider zigzag. So a curved lightning arrow is an arrow
with an arc route:

```yaml
- {type: arrow, from: pic.*, to: idea.*, route: arc, bend: 28%, flash: true}
```

<p align="center"><img src="examples/flash.png" alt="flash"></p>

```yaml
{{include}{../examples/flash.yaml}}
```

{{tapered-lines}}
#### Tapered lines

`taper: true` draws a line with a `block` width as a filled shape: thin at
its ends and as wide as `block` in the middle, over the whole length of
the line, also around its corners. With a [flash route]({{flash-lines}}) it
is a lightning bolt, with a curved route a swoosh. The line ends are the
usual heads of lines (in the color of the stroke, their size follows the
width) at the pointed ends, not the heads of block arrows.

<p align="center"><img src="examples/taper.png" alt="taper"></p>

```yaml
{{include}{../examples/taper.yaml}}
```

{{shapes-between}}
#### Shapes between two points

A shape (not a line) with `from` and `to` is a connector: it is
stretched along the line between two of its anchors, the `spots`
(default `w` and `e`), and turned so that they lie on `from` and `to`.
`thickness` is its extent across the line, the length follows the
points. Its `labels` are placed like the [texts of lines]({{texts-of-lines}})
(`position`, `side`, also `left` and `right`, `gap`), by default along
the outline: at the point of the outline beside their position, turned
along its tangent there (readable) and `gap` away from it. With
`follow: true` they follow the rounding of the outline, see
[Texts following lines]({{texts-following-lines}}).
The `text` stays inside the shape and turns with it. With the clip anchor (`a.*`) the shape ends at the outlines of the
elements without overlapping them (a wide end moves back until it only
touches the element). `at`, `around`, `anchor` and `rotate` are not possible then. In
a [graph]({{graph}}) such shapes are edges for the layout.

| field | meaning |
|-------|---------|
| `from`, `to` | the points the spots lie on |
| `spots` | the two anchors of the shape on `from` and `to` (default `[w, e]`) |
| `thickness` | the extent across the line, a [length]({{lengths}}) (default and 100%: the extent of the shape) |
| `gap` | distance of the ends from their points (or the outlines): one [length]({{lengths}}) or `[start, end]` (`%` of the distance of the points), negative values move them into the elements |

<p align="center"><img src="examples/between.png" alt="between"></p>

```yaml
{{include}{../examples/between.yaml}}
```

{{loops}}
#### Loops

Lines connect anchors of elements (`from: a.e, to: b.n`), also anchors of
the same element (with `via` or `route: curved`). A line from an element
to itself in clip mode (`from: a.*, to: a.*`) is a loop: an arc of a
circle around the point of the outline in the direction `loop` (a compass
direction, default `n`), from where it leaves the outline to where it
enters it again (counterclockwise). `loop: {at: ne, size: 14}` also gives
the radius, a [length]({{lengths}}) (default half the distance from the
center to the outline, 8 to 25; `150%` is 1.5 times the default). A line from an anchor to the same anchor (`from: a.w, to: a.w`)
is a loop at this side. `center` gives the distance of the center of the
circle from the outline, a [length]({{lengths}}): a number or a percentage of the radius (default
`70%`): `0` is a half circle, larger values give a larger part of a
circle with the ends closer to the position (`loop: {at: w, size: 14,
center: 90%}`). Line ends, `gap` and block arrows work as for other lines.

<p align="center"><img src="examples/loops.png" alt="loops"></p>

```yaml
{{include}{../examples/loops.yaml}}
```

{{lanes}}
#### Lanes

`lanes` draws a line as a bundle of parallel lines: each lane is a line
of its own (`stroke`, `arrow`, `type`, `style`, ...) on top of the settings
of the line, shifted from the line to its side. The line itself is not
drawn, it keeps its texts and anchors. The ends of every lane are clipped
at the outlines of the elements separately (clip mode `a.*`), so every
lane ends at the border, also for offset elements, circles or ellipses, and
the line end symbols of every lane sit at its end. A typical use is a
[type]({{types}}) for an equilibrium arrow: `{type: equilibrium, from: a.*, to: b.*, stroke: crimson}`.
The default distance of the lanes grows with the width of the stroke
(at least 6, 4 times the width).

| field | meaning |
|-------|---------|
| `lanes` | the lanes, listed from the left to the right of the direction of the line (like the ends start and end follow its direction): for a line to the east from top to bottom, for a line to the north from left to right |
| `laneGap` | the distance of the lanes, a [length]({{lengths}}) (`%` of the stroke width; default 4 times the stroke width, at least `6`); at a lane: its distance to the previous lane |
| `reverse` | at a lane: the lane runs in the opposite direction (its line ends are swapped) |

Lanes are lines: every setting of a line is possible at a lane (except the
points and the route given by the line), also `gap`, the distance of the
line ends from the outlines (given at the line, it applies to all lanes).

Lanes follow the route of the line (`via`, `manhattan`, `curved`); closed
lines have no lanes. The example shows an equilibrium style between a box
and a circle at different heights, three lanes on a curved route (an
arrow, a dashed line and a reversed arrow) and lanes on a manhattan route
with a wider gap before the last lane; the [connectors]({{connectors}})
use the equilibrium style as well.

<p align="center"><img src="examples/lanes.png" alt="lanes"></p>

```yaml
{{include}{../examples/lanes.yaml}}
```

{{texts-of-lines}}
### Texts of lines

Texts of lines (`text` and `labels`) are placed at `position` (`start`,
`mid`, `end`, `v<i>`, `30%` or `0.3`, default `mid`):

| field | meaning |
|-------|---------|
| `side` | `above` (default), `below`, `left`, `right` or `center` (on the line, e.g. with a `background` covering the line); `left` and `right` refer to the direction of the line (from `from` to `to`): the side stays the same however the text is turned, horizontal texts at steep lines are put beside the line |
| `gap` | distance from the line (default 2), a [length]({{lengths}}) (`%` of the font size) |
| `along` | `true`: the text is rotated in the direction of the line at its position; it is turned by 180° where needed so that it never stands on its head (lines from right to left, vertical lines read from bottom to top). `above` is the side above the readable text |
| `follow` | `true`: the text follows the line around its curves, character by character, see [Texts following lines]({{texts-following-lines}}) |

Texts at `start` are left aligned, they begin a little inside the line
(behind a line end symbol) and extend into the line; texts at `end` are
right aligned accordingly, like multiplicities in UML diagrams. With
`follow: true` a text follows the line around its curves, see
[Texts following lines]({{texts-following-lines}}). Other texts
are centered at their position, but moved along the line where needed, so
that they do not extend beyond the ends of the line and its line end
symbols (if the line is long enough). The lines of a multi-line text are
aligned the same way, unless `align` is given. Horizontal texts at the ends
of nearly vertical lines are centered. With `along`, `offset` is given in
the direction of the text; an explicit `anchor` replaces the automatic
placement. Without `along` the text stays horizontal and is put above,
below or centered on the position.

<p align="center"><img src="examples/linelabels.png" alt="linelabels"></p>

```yaml
{{include}{../examples/linelabels.yaml}}
```

Text sizes are computed from font metrics, see [Fonts]({{fonts}}).

{{texts-following-lines}}
#### Texts following lines

`follow: true` sets a text of a line (`text` and `labels`) or a label of
a shape character by character along the line or the outline of the
shape, also around curves and roundings. At a [shape between two
points]({{shapes-between}}) the position is a position of the line, at
other shapes a compass direction (default `n`): the text follows the
outline where the direction from the center meets it, outside of it with
the distance `gap`, with `inside: true` inside, with `side: center` on
it (for example an arch above a circle). Corners of the outline are rounded a
little for the text, so that it bends smoothly around them, for example
at the tip of a diamond:

<p align="center"><img src="examples/followlabels.png" alt="followlabels"></p>

```yaml
{{include}{../examples/followlabels.yaml}}
```

The text is turned to stay readable (the curve is walked from left to
right), `position`, `side` (also `left` and `right`) and `gap` work as
for other texts of lines. The lines of a text are set line by line beside
the curve: above it the last line is next to it and the others further
out, below it the first one; with `side: center` the curve runs through
the middle of the text. A text along any path is a line with
`stroke: none` (or a light stroke) through the points of the path, as
element with its own outline see [Curved text]({{curved-text}}). A
`background` or `border` of such a text is drawn as band around the text
along the curve, `radius` rounds its corners. Texts with `follow` cannot
have markup, nor `anchor`, `offset`, `rotate` or `upright`.

<p align="center"><img src="examples/follow.png" alt="follow"></p>

```yaml
{{include}{../examples/follow.yaml}}
```

{{definitions}}
## Definitions

Definitions are used by the elements: components (element types of their
own), includes and libraries, styles, variables, expressions and
functions.

{{components}}
### Components

Components are parameterized graphics declared in `components` of the
document (or of an [included description]({{include-and-library}})): a map
from the name of the component to its definition. Instances
are elements whose type is the name of the component; they can be
positioned, rotated and scaled like any other element (`at`, `anchor`,
`rotate`, `scale`, also `opacity`, `shadow` and `text`), and get their
parameter values with `params`.
The name of a component must not be a built-in element type (like `star`
or `box`, also with different case): this is reported as an error.

```yaml
components:
  server:
    description: a server box with a disk
    params:                # parameters with default values
      label: Server
      color: lightsteelblue
      w: 80
    anchors:               # additional named anchors of instances
      in: box.w
      out: box.e
    flow: right            # flow and gap for elements without at
    gap: 10
    elements:
      - {name: box, type: rect, size: ["${w}", 50], fill: "${color}", text: "${label}"}
      - {name: disk, type: ellipse, size: ["${w/2}", 14], at: box.s - (0;6), anchor: n}

elements:
  - {name: s1, type: server, params: {label: Web, w: 100}, rotate: 15}
  - {type: line, from: s1.out, to: s1.disk.*}
```

The fields of a component definition:

| field | meaning |
|-------|---------|
| `description` | text describing the component (shown by the help of editors) |
| `params` | the parameters: name and default value, or `{type: .., default: .., description: ..}` (types `any`, `number`, `length`, `int`, `string`, `bool`, `color`, `point`, `list`, `element`, `elements`, `elementref`, `elementrefs`, `style`); a parameter without default (`~`) is required |
| `elements` | the elements drawn for each instance, in the coordinate system of the component |
| `anchors` | additional named anchors of the instances: points relative to the elements (`in: box.w`) |
| `exports` | named values of the instances (numbers or lists): `s1.name` in points, [`exports(e)`]({{exports}}) in expressions |
| `outline` | the element whose outline is the outline of the instances, a shape or an instance, also a path (`shape.bubble`) (default: the bounding box) |
| `anchor` | the default anchor of the instances: the anchor put onto the point given by `at` when an instance gives no `anchor` (`anchor: clamp`) |
| `private` | names of elements of the component that are not visible outside the instances: references to them (`x.sheet`, `x.sheet.n`) and restyles by their path (`.sheet`) are errors; all other named elements are visible (`x.area.nw`), also elements given as parameters (`x.label`, see [elements as labels]({{elements-as-labels}})); an anchor of the same name as a private element is the anchor (`x.roll1`) |
| `anchorsOf` | the path of an inner element (`shape.bubble`) whose anchors (also the compass anchors, `c` and its named anchors) are the anchors of the instances, besides the anchors of the component and `origin` |
| `fit` | autosize of the instances with their label: `{width: w, height: h, size: s, label: label, area: [70%, 60%]}` or `{..., labelOutline: room}`, the parameters for the width and the height (or `size` for both) set so that the parameter `label` (a text with a margin, or an element) fits into the part `area` of them (default `100%`) or into the element `labelOutline` of the component, unless the instance gives them; `false` switches it off; default: by the parameters `w`, `h` and `label` if the component has all of them, see [Size from the label]({{autosize}}) |
| `ends` | `{from: anchor, to: anchor, orient: bool}`: the instances are placed with `from` and `to`, see [Components between two points]({{components-between}}) |
| `flow`, `gap` | direction and distance for elements without `at` (like the [document]({{placement}})) |
| `vars`, `functions` | [variables]({{variables-and-expressions}}) and [functions]({{user-defined-functions}}) evaluated per instance |
| `styles` | styles for the elements, see [Style scopes]({{style-scopes}}) |
| `restyle` | changes styles, types and elements for the elements, see [Restyle]({{restyle}}) |
| `types` | types for the elements, see [Types]({{types}}) |
| `classes` | styles of classes for the elements, see [Classes]({{classes}}) |
| `components` | local components for the elements: they see the parameters of the instance, see [Local components]({{local-components}}) |

An instance is an element with the name of the component as `type`, its
parameter values in `params`.

- Inside the component, the parameters are variables of
  [`${...}` expressions]({{variables-and-expressions}}): `${w/2+5}`,
  `"${label} 1"`. If a value consists only of `${name}`, it is replaced by the
  parameter value with its YAML type, so a parameter can also be a structure
  (for example a complete `stroke` specification or an element).
- `vars` and `functions` of a component are evaluated per instance and may
  use the parameters. Parameter defaults may use the variables of the
  document and the preceding parameters.
- Styles are passed to a component as parameters of type `style` (a
  style name or settings given in place, see [Styles]({{styles}})), or
  `restyle` of the instance changes the styles and types the component
  uses, and its elements given by their paths (see [Restyle]({{restyle}}));
  the example [styles](examples/styles.yaml) shows both.
- `styles` and `types` of a component are styles and types for its
  elements, see [Style scopes]({{style-scopes}}). A component only uses
  its own styles and types and those of the document, never those of the
  place of an instance.
- Element names only have to be unique inside their component. Nested
  elements are addressed by paths: `s1.box.ne`, `rack.top.disk.*`. If a
  name of the path is not the name of a nested element, it is taken as anchor.
- Instances behave like a shape whose outline is the bounding box of the
  content: `s1.ne`, `s1.@30`, `s1.*` and the default reference point (the
  center) refer to this box. `origin` is the origin of the component's coordinate system.
- Components may use other components, also themselves (see
  [recursion]({{recursion}})), and they use the styles of the document.

- `outline` names an element of the component whose outline is the outline
  of the instances (instead of the bounding box): anchors like `@30` and
  clipped line ends (`cloud.*`) then follow this element.

<p align="center"><img src="examples/elements/component.png" alt="component"></p>

```yaml
{{include}{../examples/elements/component.yaml}}
```

{{typed-parameters}}
#### Typed parameters

A parameter is given by its default value (any type), or by a declaration
with a type:

```yaml
params:
  label: Server                                   # default value, any type
  host: ~                                         # required, any type
  title: {type: string}                           # required
  color: {type: color, default: steelblue}
  icon: {type: element, default: {type: circle, radius: 8}}
  items: {type: elements, default: [], description: entries of the card}
```

| type | value |
|------|-------|
| `any` | any value (default) |
| `number`, `int` | number, integral number |
| `length` | a number (px) or an absolute [length]({{value-types}}) like `2cm`, given to the component as number in px |
| `string` | text |
| `bool` | `true` or `false` |
| `color` | [color]({{colors}}) |
| `point` | [point expression]({{points}}) (syntax checked, evaluated where it is used) |
| `list` | list of values |
| `element` | element specification (a mapping like an entry of `elements`, or the name of an element type or component) |
| `elements` | list of element specifications (a single one is taken as list) |
| `elementref` | reference to an element of the drawing (its name), see [Element references]({{element-references}}) |
| `elementrefs` | list of references to elements of the drawing |
| `style` | a style: the name of a style, a style specification (element settings, like the definition of a style) or a list of both, used with `style: "${param}"` |

Parameters without default are required. A declaration is recognized by a
mapping with `type` (one of the types above) and only the fields `type`,
`default` and `description`; other mappings are default values.

Element parameters are used in element lists:

- `- "${items}"` inserts the elements of a list (or a single element).
- `- {use: "${icon}", name: icon, at: head.w}` uses an element
  specification and adds or replaces fields, here name and position.
- `repeat: {var: item, values: "${items}"}` iterates over the elements, see
  [Repeat and conditions]({{repeat-and-conditions}}).

The name of an element type or component is short for an element
specification with this type: `icon: star` is `icon: {type: star}`.

The points of an element specification given as parameter value (`at`,
`from`, `to`, `via`, `around`) are evaluated at the call site: in the
environment and the coordinates of the instance, like the points of the
instance itself. Points added in the component (`use: "${icon}", at: head.w`)
and points of the component referring to the inserted element (`icon.e`) are
evaluated in the component. A specification passed on to a nested instance
keeps its call site.

<p align="center"><img src="examples/params.png" alt="params"></p>

```yaml
{{include}{../examples/params.yaml}}
```

{{element-references}}
#### Element references

A parameter of type `elementref` refers to an element of the drawing, given
by a path of element names like a reference in a [point]({{points}}) without
anchor (`a`, `g.b`, `c1.icon` for an element of an instance). Names are
searched at the instance, also in enclosing groups; a reference can be passed
on to nested instances. `elementrefs` takes a list of such names.

In the component a reference is used in points by the parameter name
(`target.n`, also `"${target}.n"`), the entries of a list by the values of
the parameter (`repeat: {var: m, values: "${members}"}` with `"${m}.*"`), also
in clip mode (`target.*`). A reference is no element specification: it can
not be used with `use`, and no element of the component may have the name of
the parameter.

Elements whose position depends on the outside of the component (on
references, or points of inserted element specifications evaluated at the
call site, also indirectly) are laid out after the drawing: they do not
count for the size and the outline of the instance.

<p align="center"><img src="examples/refs.png" alt="refs"></p>

```yaml
{{include}{../examples/refs.yaml}}
```

{{components-between}}
#### Components between two points

A component with `ends` is placed like a line with `from` and `to` (also
clip anchors `a.*` and `gap`). Its instances are built with the distance
and the direction of the points, the variables `lineLength` and
`lineAngle` (degrees; `lineSet` is `true`, without `from` and `to` it is
`false` and both are 0), and placed so that the anchor `ends.from` lies
on `from`. With `orient: true` (the default) the instance is turned so
that the direction from `ends.from` to `ends.to` is the direction of the
points: the component is drawn along the x axis (`lineAngle` is 0). With
`orient: false` it is not turned, the component points its anchor
`ends.to` at `to` itself with `lineAngle`, like the
[callout]({{library-callout}}) of the library. `at`, `anchor` and
`rotate` are not possible then.

| field | meaning |
|-------|---------|
| `from`, `to` | the anchors of the instances on `from` and `to` |
| `orient` | turn the instances (default `true`) |

<p align="center"><img src="examples/ends.png" alt="ends"></p>

```yaml
{{include}{../examples/ends.yaml}}
```

{{exports}}
#### Exports

`exports` defines named values of the instances of a component: numbers
or lists of numbers, computed with the parameters, variables and
functions of the component (also by [measuring]({{measuring-elements}})
elements). They are evaluated when the instance is created. In point
expressions an export is read with the instance name, an element of a
list with its index:

```yaml
components:
  frame:
    params: {content: {type: element}}
    exports:
      w: "${width(content) + 20}"
      dims: "${[width(content), height(content)]}"
    elements: [...]
elements:
  - {name: f, type: frame, params: {content: {type: box, text: hello}}}
  - {type: text, text: w, at: "(f.w; f.dims.1)"}   # f.dims.1: the second element
```

In expressions of components, `exports(e)` gives the exports of an
element specification `e` (for example a parameter) as a mapping:
`${exports(child).span}`. An export must not have the name of an element
of the component.

{{measuring-elements}}
#### Measuring elements

In the expressions of components, `width(e)` and `height(e)` give the
size of an element specification `e` (for example an element parameter):
the element is built (with the styles of the instance and of the
component, but not drawn) and its bounding box measured (rotation and
scale included). `exports(e)` gives the exports of an instance. So a
component can adapt to its arguments before they are placed, for example
a frame around an element or the levels of a tree.

`has(m, key)` and `with(m, key, value)` test and set fields of mappings,
for example to pass a parameter to an element given as argument:
`${with(e, 'params', with(e.params, 'level', 2))}`.

{{recursion}}
#### Recursion

Components may use themselves, for example for subtrees given by
parameters. A recursion must end: by a condition (`if`) or because each
level uses a part of the arguments. The nesting of instances is limited
(40 levels), an endless recursion is reported.

```yaml
components:
  nest:
    params: {n: {type: number}}
    elements:
      - {type: circle, radius: "${5 + 4 * n}", fill: none}
      - {if: "${n > 0}", type: nest, params: {n: "${n - 1}"}, at: (0;0)}
```

{{local-components}}
#### Local components

A component may define components in its `components`, like the
document. They are used by the elements of the component (and of its
local components) with their local names, hide components of the same
name outside, and are not directly visible outside of it (only through a
scope, see below). A local component sees
the parameters of the instance of the enclosing component besides its
own: here `chip` uses `color` of `kit` and its own `r`.

```yaml
components:
  kit:
    params: {color: {type: color, default: red}}
    components:
      chip:
        params: {r: {type: length, default: 10}}
        elements: [{type: circle, radius: "${r}", fill: "${color}"}]
    elements:
      - {type: chip}
      - {type: chip, params: {r: 15}}
elements:
  - {type: kit, params: {color: green}}     # two green chips
```

The definitions of a component (its local types, styles, classes and
components) are usable outside of it with fixed parameters through a
scope, see [Scopes from components]({{scopes-from-components}}) (with
an example; a larger application is the [puzzle library]({{library-puzzle}}):
the component `puzzle` and its pieces `logo:piece`): a scope with `from` only makes them usable, an instance with
`scope` draws the component and makes them usable:

```yaml
- {type: scope, name: green, from: kit, params: {color: green}}   # green:chip, nothing drawn
- {type: "green:chip", params: {r: 20}}
- {name: p, type: kit, params: {color: purple}, scope: purple}     # p is drawn, purple:chip
- {type: "purple:chip"}
```

{{scopes}}
### Scopes

An element of type `scope` is a namespace: it is written like a document
(`styles`, `types`, `classes`, `components`, `fonts`, `include`, `restyle`
and `elements`, among them further scopes) and needs a `name`. Its
definitions are used

- inside the scope by their local names; they hide those of the enclosing
  scopes and the document, the other names of these stay visible,
- outside of it with the qualified names `name:def`, for nested scopes
  `outer:inner:def` (`type: ui:button`, `class: ui:warn`, `style: ui:node`),
  like the definitions of an [include]({{include-and-library}}).

The same holds for the includes of a scope: the definitions of an
`include: [std/note]` in the scope `s` are `note:note` inside and
`s:note:note` outside, those of `include: [i: std/note]` are `i:note` inside
and `s:i:note` outside.

A scope is a namespace, **not an object**: it has no position, size,
anchors, frame or layout of its own (`at`, `fill`, `stroke`, `padding`,
`gap`, `flow` and the like are errors). Its elements are elements of the
enclosing level: they take part in its flow and layout as if they were
written there, only their names are in the namespace. In paths, `:` steps
into a namespace and `.` into an object:

| path | element |
|------|---------|
| `ui:b` | the element `b` of the scope `ui` |
| `ui:forms:c.n` | the anchor `n` of the element `c` of the scope `forms` in the scope `ui` |
| `ui:panel.b` | the element `b` of the group `panel` of the scope `ui` |
| `g.s:d` | the element `d` of the scope `s` in the group `g` |

Inside a scope its elements are referred to by their local names (`b`),
they hide elements of the same name outside. For a frame, a position or a
layout of its own a scope gets a named group (`ui:panel` above, see
[group frames]({{group}})). `restyle` of a scope changes its elements
(paths `.a` are not possible: a scope is no object). `vars`, `functions`
and `defaults` are those of the document; in a scope they are reported.
In the PIC syntax a scope is written `ui: scope [ ... ]`, in Go
`d.Scope("ui")`.

<p align="center"><img src="examples/scopes.png" alt="scopes"></p>

```yaml
{{include}{../examples/scopes.yaml}}
```

{{scopes-from-components}}
#### Scopes from components

A scope with `from` takes the definitions of a component (its local
types, styles, classes and [components]({{local-components}})) with the parameters given by
`params` (the others with their defaults): `{type: scope, name: green,
from: kit, params: {color: green}}` makes `green:chip` and `green:dot`
usable, with `color` fixed to `green`; inside the scope they are `chip`
and `dot`. The component is evaluated once for the scope; the elements of
the component are not drawn, a scope without elements draws nothing: it
works like an include of the component with parameters. Several scopes
take the same component with different parameters (`green`, `blue`), each
gets its own definitions. Local components still have their own
parameters (`green:chip` with `params: {r: 15}`). Element parameters are
not possible for a scope (it is no instance). In the PIC syntax:
`green: scope [ ... ] from kit params: {color: green}`.

The [puzzle library]({{library-puzzle}}) shows what this allows: the
component `puzzle` cuts any element into pieces, a scope with `from`
makes its local component `piece` usable with the parameters of the
puzzle (`logo:piece`), so single pieces are placed, turned and joined.

An instance with `scope` is both: it is drawn as usual (placed with `at`,
`anchor`, `rotate`, `scale`, …, a name for anchors) and its definitions
are usable as scope with the given name, with the parameters of the
instance: `{name: p, type: kit, params: {color: purple}, scope: purple}`
draws `p` and makes `purple:chip` and `purple:dot` usable (the
instance is the object `p`, `p.n`; the scope only the namespace
`purple:`). The scope has no elements of its own. A component without
elements is an instance of the size 0×0 (a point with anchors), so a
placed instance can carry only definitions. `scope` is possible for
instances in the document, its groups and scopes, not in the elements of
components. In the PIC syntax: `p: kit color: purple as scope purple`, in
Go `.AsScope("purple")`.

<p align="center"><img src="examples/kits.png" alt="scopes from components"></p>

```yaml
{{include}{../examples/kits.yaml}}
```

{{include-and-library}}
### Include and library

`include` lists descriptions whose definitions (`vars`, `functions`,
`styles`, `types`, `classes`, `components` and `fonts`) are used by the
document. Definitions of the document override included ones, later
includes override earlier ones; included descriptions may include further
ones (cycles are reported). Their elements are not drawn.

Every include has a **namespace** (its label), like an import in Go: the
names of the styles, types, classes, components and fonts of the
description get the prefix `label:`. The default label is the last element
of the name of the library: `include: [std/cloud]` makes its component
`cloud` the type `cloud:cloud`, `include: [team/shapes]` the components of
`team/shapes` the types `shapes:...`. An entry is

| entry | meaning |
|-------|---------|
| `std/cloud` | the library `std/cloud` of the standard library, label `cloud` |
| `team/shapes`, `shapes` | an own library (see [Libraries and search roots]({{libraries-and-search-roots}})), label `shapes` |
| `net: std/cloud` | the library `std/cloud` with the label `net` (`type: net:cloud`) |
| `.: std/cloud` | into the own namespace (`type: cloud`, like `import .` in Go): for a library extending another one (`std/flags` includes `std/flag` this way, so `flags:flag` is its flag) |
| `std/cloud@^v1.2` | a version in a range (see [Versions of libraries]({{versions-of-libraries}})) |
| `{name: net, ref: std/cloud, version: "^v1.2"}` | the long form |
| `./shapes.yaml`, `../common/styles.pic` | a file relative to the including description (label: its name, else its base name: `shapes`) |
| `./mylib` | a library given by its directory relative to the including description |
| `/opt/pics/x.yaml`, `C:/pics/lib/team/shapes`, `https://...` | an absolute file or library directory, a URL |

```yaml
include: [std/cloud, net: team/network, ./shapes.yaml]
elements:
  - {type: cloud:cloud}
  - {type: network:router}       # the library team/network has the label net here: net:router
  - {type: shapes:box3d}
```

A label is used once in a description (the same library can be included
under several labels, also in different versions). Inside the description
the definitions keep using their local names (the references by `type`,
`style` and `font` are renamed with them, local styles and types of
components hide them). A description included by an included description
gets both prefixes (`outer:inner:name`). Styles named like built-in
element types stay the defaults of these types, variables and functions
keep their names. In the PIC syntax a qualified name is written without
spaces (`net:cloud`); a named element needs a space after its colon
(`c: net:cloud`). In Go: `d.Include("std/cloud")`, `d.IncludeAs("net", "std/cloud")`.

<p align="center"><img src="examples/qualified.png" alt="labels of includes"></p>

```yaml
{{include}{../examples/qualified.yaml}}
```

{{libraries-and-search-roots}}
#### Libraries and search roots

A **library** is a directory with the description `piclib.yaml` (or
`piclib.pic`, `piclib.json`), which declares its `name` and `version`:

```yaml
name: team/shapes
version: v1.2.0
components:
  box3d: ...
```

Library names are names separated by `/` (`shapes`, `team/shapes`). Names
starting with `std/` (`std/cloud`, also deeper ones like `std/shapes/arrow`)
are reserved for the **standard library** of the project (the directory
[lib/std](lib/std) of the repository): they are only searched in the
locations of the standard library, `PICTURE_STDLIB` (directories or URLs
holding `std/<name>`, a copy of [lib](lib)), default
<https://mandelsoft.github.io/picture/lib/> (always the version of `main`)
for the command line tool and `lib/` relative to the page for the web
pages (option `library`); in a clone of the repository
`PICTURE_STDLIB=lib` takes its own copy. All other names are own libraries:
they are searched in the **search roots** of `PICTURE_LIB` (a list
separated like `PATH` of directories and base URLs), the library
`team/shapes` is the directory `team/shapes` in a root (a directory `std`
in a root is not used). The library `std/cloud` is the directory
`std/cloud` in a location of the standard library.

- All roots are searched: the newest version of the library in the range
  of the include over all roots is taken, of equal versions the one of the
  first root.
- A directory has one version (its `piclib.*`), several versions side by
  side are listed by an index `piclib.versions.yaml` in it (version: file,
  relative to the directory), which is taken first:

  ```yaml
  v1.0.0: v1.0.0/piclib.yaml
  v1.2.0: piclib.yaml
  ```

  A directory is never listed, so a root can be copied to a web server as
  it is: by URL the index is asked first, a missing one (404) is fine.
- The name declared by a library must be the searched one; a version
  needs the name (`vMAJOR.MINOR.PATCH`).
- Without `./` nothing is searched relative to the including description:
  `std/cloud/extra.yaml` is a further file of the library `std/cloud` (a
  helper file in its directory), a file relative to the description is
  written `./extra.yaml`.
- A library includes the libraries beside it in its root (a copy of the
  standard library given by its path includes `std/flag` from it).

The libraries of the standard library (each has its own description in
[lib/std](lib/std), and a section with pictures in [Libraries]({{libraries}})):

| name | content |
|------|---------|
| [`std/cloud`](lib/std/cloud/README.md) | a cloud: asymmetric puffs, the pictograms `round` and `flat`, or the `classic` cloud with creases |
| [`std/database`](lib/std/database/README.md) | a database cylinder |
| [`std/document`](lib/std/document/README.md) | a document with a wavy bottom edge, also stacked |
| [`std/note`](lib/std/note/README.md) | a note with a folded corner |
| [`std/callout`](lib/std/callout/README.md) | a speech bubble with a tail in any direction, placed by its tip |
| [`std/scroll`](lib/std/scroll/README.md) | a rolled sheet of parchment |
| [`std/seal`](lib/std/seal/README.md) | a wax seal with a ribbon, for example on a scroll |
| [`std/paperclip`](lib/std/paperclip/README.md) | a paper clip clamped to an element, which sits in the clip |
| [`std/actor`](lib/std/actor/README.md) | a stick figure for persons and roles |
| [`std/chevron`](lib/std/chevron/README.md) | an arrow shaped process step |
| [`std/heart`](lib/std/heart/README.md) | a heart |
| [`std/prohibition`](lib/std/prohibition/README.md) | a prohibition sign with any symbol, growing with it |
| [`std/globe`](lib/std/globe/README.md) | a globe with the continents seen from a side or a pole, with anchors for the countries |
| [`std/countries`](lib/std/countries/README.md) | the outlines of the countries (Natural Earth) |
| [`std/bulb`](lib/std/bulb/README.md) | a light bulb, lit or unlit, optionally with glowing rays |
| [`std/magnifier`](lib/std/magnifier/README.md) | a magnifying glass showing the picture below it enlarged, with rim and handle |
| [`std/flag`](lib/std/flag/README.md) | a waving flag on a pole with any element as cloth, and stripes |
| [`std/flags`](lib/std/flags/README.md) | the national flags (with `flag`); detailed ones by `icon` ([flag-icons](https://github.com/lipis/flag-icons), MIT license) |
| [`std/hierarchy`](lib/std/hierarchy/README.md) | a tree given by parameters, subtrees as arguments, levels aligned over the whole tree |
| [`std/k8s`](lib/std/k8s/README.md) | the Kubernetes helm wheel |
| [`std/puzzle`](lib/std/puzzle/README.md) | a jigsaw puzzle of any element, with its single pieces (tabs or wavy sides) |

All of them take a `label` (a text or an [element]({{elements-as-labels}})) and
a `look` (a [style]({{styles}}) overriding the default look), except
`flag` (its flag takes any element as cloth), `flags` (the national
flags), `seal` (initials, colors), `paperclip` (no text), `magnifier` (no text), `puzzle` (the content cut into pieces) and `k8s` (a caption, colors). In Go they are
offered as functions of package [`pkg/library`](pkg/library).

The components drawn with gradients (`pictureicon`, `heart`, `seal`,
`database`, `chevron`, `cloud`, `bulb`, `globe`, `scroll` and the pole of
`flag`) take `flat: true` for a flat shape with plain colors:

<p align="center"><img src="examples/lib/flat.png" alt="flat library components"></p>

```yaml
{{include}{../examples/lib/flat.yaml}}
```

The command `hack/lib2go` generates such a Go package also for other
descriptions (`go run ./hack/lib2go -src dir -out pkg/shapes -package
example.com/x/pkg/shapes [-ref dir/]`). The standard library is included
with its default labels (`cloud:cloud`): the functions of other packages
include their descriptions with labels (`Document.IncludePackage`), the prefix
belongs to the full import path of the package (its last element,
numbered if another package uses it: `shapes`, `shapes2`, or set with
`d.Qualifier("example.com/x/pkg/shapes", "xs")`). So Go packages are
distinguished by their import paths (aliases of imports do not matter),
and the written description names the prefixes
(`include: [shapes: ...]`, `type: shapes:tag`).

{{styles}}
### Styles

Styles are named element settings, defined in `styles` and applied with
`style` (a name or a list of names). They keep elements of the same kind
formatted the same way. A style only sets the look of an element, never
its type: `style` does not change what an element is. Named kinds of
elements are [types]({{types}}).

```yaml
defaults:                                    # for all elements
  stroke: {color: darkslategray, width: 1.5}
  caption: {size: 9}
styles:
  line: {arrow: end}                         # applied to all lines (also arrow, connector, untyped)
  look:
    fill: {gradient: [lightsteelblue, white]}
    shadow: true
  important:
    style: look                              # styles may be based on other styles
    stroke: "2 red"
    caption: {color: red}
elements:
  - {type: box, style: look, text: A}        # a box with the look
  - {type: rect, style: [look, important], caption: critical}
```

Settings are merged in this order: `defaults`, the style named like the
element type (for [types]({{types}}): their definitions, each with its type
style), the styles listed in `style` (in this order, each after the
styles it is based on), the element itself; [restyles]({{restyle}}) are
applied after the style or the type they change, those of element paths
and of classes after the element. Nested settings (like `stroke`,
`fill`, `text` or `caption`) are merged field by field, so an element can
change single settings of its style, and a style based on another style
extends it and overrides single settings. The paint of a fill or a stroke
(color, pattern, bitmap or gradient, for fills also `none`) is replaced as
a whole: `fill: black` replaces the gradient of a style, while other
settings like `opacity` or `width` are kept. Text elements take only `text`
and `caption` from `defaults`.

The style named like the element type (a **type style**) gives defaults per
element type. It is looked up for the effective type of the element: the
`type` of the element, otherwise the type inferred from its fields
(`from`/`to`: line, `elements`: group, else rect). Types defined in
[`types`]({{types}}) have type styles too. Aliases of a type share their type styles: a style `rect`
applies also to `box` and `rectangle`, `line` also to `arrow` and
`connector`, `ellipse` to `oval`, `diamond` to `rhombus`, `polygon` to
`ngon`, `point` to `coordinate`. In each scope a style with the name used
for the type is preferred to the aliases; a type style of an inner scope
wins over those of outer scopes. Instances of a component take the style
named like the component.

A style must not set `type`: a style with `type` (also a style
specification given in place) is an error that names the type definition
to use instead.

`style` also takes style specifications: element settings given in place,
like the definition of a style (`style: [node, {fill: gold}]`). This is
useful for parameters of type `style` of components: a component offers
one parameter for its look instead of a parameter per setting, and the
caller passes a style name or the settings. The `text` field of a style
is its sub-style for texts: it formats the texts (labels) of the elements
using the style, and may refer to a named style itself
(`text: {style: em}`).

```yaml
components:
  badge:
    params:
      label: ""
      look: {type: style, default: []}
    styles:
      badgeLook: {fill: lightsteelblue, text: {bold: true}}
    elements:
      - {type: rect, style: [badgeLook, "${look}"], text: "${label}"}
elements:
  - {type: badge, params: {label: A}}
  - {type: badge, params: {label: B, look: {fill: gold, text: {color: navy, italic: true}}}}
```

{{style-scopes}}
#### Style scopes

Not only the document, also every element (typically a group) and every
component can define `styles` (and [`types`]({{types}}), which are
scoped the same way). A name is searched where it is written, from the
inside out (the static chain):

1. the styles of the element itself,
2. the styles of the enclosing elements written around it (groups),
3. the styles of the component, for elements of a component,
4. the styles of the document.

The place of an instance does not count: a component uses its own styles
and those of the document, so all instances find the same definitions.
An inner style or type hides an outer one of the same name: inside, the
inner one is found, outside still the outer one. So a component can be
composed of other components without knowing the names they use inside.
A definition based on a style or a type of its own name
(`node: {style: node, …}`, `node: {type: node, …}`) is based on the one
of the enclosing scope: it is a new definition, the outer one is not
changed. To change the look of a style or a type for some elements,
[restyle]({{restyle}}) them.

A style named like a type is the type style of the type: it is no new
name, and an inner type style wins over the outer ones. So a group can,
for example, give all arrows written in it another color with
`styles: {arrow: {stroke: red}}` (`restyle: {arrow: {stroke: red}}` also
those inside of instances).

```yaml
styles:
  node: {fill: lightsteelblue}
elements:
  - {type: box, style: node, text: outer}    # lightsteelblue
  - name: g
    styles:
      node: {style: node, fill: palegreen}   # hides node, based on the outer one
      box: {corners: 5}                      # all boxes written in the group
    elements:
      - {type: box, style: node, text: inner} # palegreen, corners 5
```

{{restyle}}
#### Restyle

`restyle` changes the look of existing styles and types, and of single
elements, for the nested elements of an element, also inside of
instances (the dynamic chain). It is given at the document, at
components and at elements (groups, instances, ...):

```yaml
elements:
  - name: g
    restyle:
      node: {fill: palegreen}       # the style or type node, also in instances
      arrow: {stroke: "2 red"}      # all arrows (a built-in type)
      card: {shadow: true}          # all instances of the component card
      .c1.box: {fill: gold}         # the element box of the instance c1
    elements:
      - {name: c1, type: card}
      - {name: c2, type: card}
```

A key is

- the name of a style or a type (built-in, a component or a type of
  `types`), searched like a style where the restyle is written: the
  restyle changes this definition wherever it is used by a nested element,
  also by the elements of components. A component with a style or a type
  of its own of the same name is not changed, a component using the style
  or type of the document is (themes). Styles and types of
  [included descriptions]({{include-and-library}}) are restyled with their
  qualified names (`fl:wave`).
- a class, starting with `~`: `~warn` changes all nested elements of the
  class `warn`, `box~warn` only those of a type (built-in, a component or
  a type of `types`), `.c1~warn` those in the element `c1` (a path), see
  [Classes]({{classes}}).
- a path of a nested element, starting with a dot: `.c1` is the element
  `c1` written in the element, `.c1.box` the element `box` of the
  instance (or group) `c1`. A path that matches no element is an error.
  A `restyle` in the settings of a path is written as if it were inside
  of the element: its names are those of the element's content, for an
  instance those of the component. So the inner definitions of a
  component are changed from outside, also those hiding outer ones:
  `restyle: {.c1: {restyle: {node: {fill: gold}}}}` changes the `node`
  the component of `c1` uses.
- a type defined in a nested scope: `.a:tag` changes the elements of the
  type `tag` defined in the nested element `a` (in its `types`, or in the
  component of the instance `a`), `.a.b:tag` with a deeper path, `m:tag`
  the type `tag` defined in the component `m`, in all nested instances of
  `m`. With a class only those of the class: `.a:tag~warn`, `m:tag~warn`.
  A bare `tag` is searched where the restyle is written and does not find
  the local types of nested elements. A component without the type, or
  an element `a` without elements of the type, is an error.

The values are element settings without `type` (types are never
changed), and may use styles (`style`, searched where the restyle is
written). The settings for a style or a type are applied after the style
or the type, before the settings of the element; the settings for a path
or a class are applied after the settings of the element, they override
them; those of a path, after those of the classes, and
may themselves have a `restyle` for the content of the element. Restyles
of outer elements are applied first, inner ones win.

The look of a component is thus changed in three ways: by parameters (of
type `style` for a whole look), by restyles of the styles and types it
uses, and by restyles of its elements given by their paths.

```yaml
components:
  server:                     # a type of its own: looks the same everywhere
    types: {serverNode: {type: box, fill: lightsteelblue}}
    elements:
      - {name: box, type: serverNode, text: server}
  themed:                     # uses the type node of the document
    elements:
      - {name: box, type: node, text: themed}
elements:
  - {type: server, restyle: {node: {fill: palegreen}}}   # no effect
  - {type: themed, restyle: {node: {fill: palegreen}}}   # green
  - {type: themed, restyle: {.box: {fill: gold}}}        # gold
```

Restyles are not limited to the look: any setting of an element can be
given, also those that change how it is drawn, like `upright`,
`resizable`, `warpable`, `scale` or `rotate`. A path names an element
as a whole, so the element of a component that is not written by the user
of the component, for example one given by a parameter of type `element`
(`use: "${content}"`), is changed as a whole from outside; longer paths
(`.c.t`) or types (`text`) reach its parts:

```yaml
components:
  post:                       # a pole with any element at its top
    params: {content: {type: element}}
    elements:
      - {name: pole, type: box, size: [6, 80], fill: gray}
      - {use: "${content}", name: c, at: pole.n}
elements:
  - {type: post, rotate: 40, params: {content: {type: sign}},
     restyle: {.c: {upright: true, scale: 0.5}}}           # the sign upright and smaller
  - {type: post, rotate: 40, params: {content: {type: sign}},
     restyle: {text: {upright: true}}}                     # only its texts upright
```

{{classes}}
#### Classes

Elements belong to classes: `class` is a name or a list of names. The
styles of classes are defined in `classes` (at the document, at
components and at elements, searched like [styles]({{style-scopes}})
where the element is written). They are applied after the type styles
and before the styles of the element (`style`) and its own settings:

```yaml
classes:
  warn: {stroke: {width: 3, color: crimson}}
  note: {text: {italic: true}}
elements:
  - {type: box, class: warn}
  - {type: box, class: [warn, note], style: thin}   # warn, note, then thin
```

A class without a style is allowed, the classes are also written as the
`class` attribute of the element in SVG (for CSS, scripts or tests).
Types may set classes, the elements of the type then belong to them in
addition to their own.

[Restyle]({{restyle}}) changes the elements of a class for all nested
elements, also inside of instances, with a key starting with `~`:

| key | changes |
|-----|---------|
| `~warn` | the nested elements of the class `warn` |
| `box~warn` | the nested boxes of the class (a built-in type, a component or a type of `types`) |
| `.c~warn` | the elements of the class in the nested element `c` (a path, also `.c.d~warn`) |

The settings are applied like those of paths after the styles and
settings of the element, they override them (also a `style` or a `fill`
of the element). So a component marks its parts with classes and a user
changes them from outside without knowing their names, also private ones.
The [library]({{include-and-library}}) components do so, for example
`restyle: {"~ribbon": {fill: navy}}` for the ribbon of a seal; their
classes are listed in their descriptions.

`classes` is scoped: given at an element it applies to the elements
written in it and hides a class of the same name of the enclosing scopes;
the elements of a component use the classes where the component is
defined. `restyle: {~warn: …}` instead changes all nested elements of the
class, also those of instances.

<p align="center"><img src="examples/classes.png" alt="classes"></p>

```yaml
{{include}{../examples/classes.yaml}}
```

{{types}}
#### Types

Types are named kinds of elements, defined in `types`: an existing type
(a built-in type, a [component]({{components}}) or another type) given by
`type`, with settings and styles. An element uses a type with
`type: <name>`; it gets the settings of the type, and its own settings
override them. So a connector type is used like a line type, and a single
setting like the color or the width is given at the element:

```yaml
styles:
  look: {fill: {gradient: [lightsteelblue, white]}, shadow: true}
types:
  node: {type: box, style: look, corners: 6}   # a box with the look
  warn: {type: node, stroke: "2 red"}          # based on another type
  equilibrium:
    type: line
    gap: 4
    lanes: [{arrow: {end: half-left}}, {arrow: {end: half-left}, reverse: true}]
elements:
  - {name: a, type: node, text: A}
  - {name: b, type: warn, text: B, at: a.e + (80;0)}
  - {type: equilibrium, from: a.*, to: b.*, stroke: "2 crimson"}
```

The settings of an element of a type are merged in this order: `defaults`
(those of the built-in type the types are based on, for texts only `text`
and `caption`), the type style of the built-in type, the definitions of
the types from the innermost base outwards, each followed by its type
style (a style named like the type), the styles of the element, the
element itself. The element takes the built-in type (or the component) at
the end of the chain.

Rules:

- A type needs `type`; a definition without it is an error.
- A type must not be named like a built-in type (box, line, text, ...) or a
  component; to change the defaults of a built-in type, use its type
  style. Types that refer to each other are an error.
- Types are scoped like styles: the document, components and groups
  define `types`, searched where an element is written; an inner type
  hides an outer one of the same name. A definition based on a type of its
  own name (`node: {type: node, …}`) is based on the type of the
  enclosing scope, which is not changed. To change the look of a type for
  some elements, [restyle]({{restyle}}) it.
- Types of [included descriptions]({{include-and-library}}) are
  qualified like components and styles (`fl:wave`).

In the [PIC like format]({{pic-like-format}}) a type is declared with
`type` and used like a built-in type:

```
type equilibrium: line gap: 4 lanes: [{arrow: {end: "half-left"}}, {arrow: {end: "half-left"}, reverse}]
equilibrium from a.* to b.* stroke: "2 crimson"
```

<p align="center"><img src="examples/styles.png" alt="styles"></p>

```yaml
{{include}{../examples/styles.yaml}}
```

{{variables-and-expressions}}
### Variables and expressions

`${...}` evaluates an expression anywhere in the description: in numbers,
texts, colors, points and names.

```yaml
vars:
  w: 80
  main: steelblue
  gap: "${w / 4}"                     # variables may use the previous ones
functions:
  shade(i): mix(main, white, i * 20%)
  fact(n): "n <= 1 ? 1 : n * fact(n - 1)"
elements:
  - {name: a, type: box, width: "${w}", fill: "${shade(1)}", text: "${format('%d px', w)}"}
  - {name: "b${2 * 3}", type: box, anchor: w, at: "a.e + (${gap};0)"}
```

- A value that consists only of `${...}` gets the result with its type
  (number, text, boolean, list or structure). Otherwise the results are
  inserted as text: `"b${i}.e"`, `"${n} disks"`.
- `$${` gives a literal `${`.
- In [point expressions]({{points}}) a `${...}` is part of their syntax,
  with one of two roles:
  - next to a name (a name character, `.`, `@`, `:` or `%`) it is a
    **part of the name**: names and anchors are composed of variables,
    `"b${i}.e"`, `"x.joint${side}"`, `"a.@${angle}"`. Its value must be a name,
    a number or a path of them (`rot.n`), else it is an error;
  - otherwise it is an **operand**: its value is inserted as a whole, like
    in parentheses: `"(2 * ${d}; 0)"` with `d` = `1 + 1` is `(4;0)`.

  A `${...}` cannot contain parts of other constructs (an opening
  parenthesis without the closing one). Variables give values by their
  names in expressions (`${2 * d}`, in PIC `2 * d`), a `${...}` next to a
  name composes the name.
- Expressions are evaluated before the layout: they know variables,
  parameters and functions, but no element positions. Positions are computed
  by [point expressions]({{points}}), which can contain `${...}` parts:
  `"(${x0 + i * 50};0)"`.

{{variables}}
#### Variables

`vars` defines variables in the document, in components (evaluated per
instance, with access to the parameters), in elements (for the element and
its nested elements, for example the elements of a group) and in `repeat`
(per iteration). Inner variables hide outer ones. Values are YAML values,
expressions or structures; structures can be accessed with `.field` or
`["field"]`, lists with `[index]` (negative indices count from the end).

{{expressions}}
#### Expressions

| syntax | meaning |
|--------|---------|
| `12`, `1.5e3` | numbers |
| `30%`, `2cm`, `12pt`, `45deg`, `0.5rad` | ratios, lengths and angles, see [below]({{value-types}}) |
| `'text'`, `"text"` | texts (`\'`, `\"`, `\n`, `\t`) |
| `true`, `false`, `null`, `pi` | constants |
| `[1, 2, 3]` | list |
| `name`, `p.x`, `list[0]` | variables, fields, list elements |
| `red`, `steelblue` | color names that are no variable are texts |
| {{operators}}`+ - * /` | arithmetic; `+` also concatenates texts and lists, a text and another value cannot be added |
| `== != < <= > >=` | comparison of numbers (of the same kind) and texts |
| `&& \|\| !` | logical operators |
| `c ? a : b` | condition |
| `f(a, b)` | function call |

For number fields a percentage is another notation of a fraction: `30%`
and `0.3` are the same (`opacity: 50%`, text positions on lines `position:
0.3`, line anchors `l.0.3`, gradient stops, `between(a, b, 0.3)`). So a
number parameter can be used for these fields: `position: "${f}"` with `f:
30%` or `f: 0.3`. For [lengths]({{lengths}}) and angles a percentage is
relative to a base.

{{value-types}}
##### Numbers, ratios, lengths and angles

Numeric values have a kind, numbers with a unit are typed:

| kind | literals | stored as | a plain number with `+`, `-`, comparisons |
|------|----------|-----------|-------------------------------------------|
| number | `12`, `0.5` | | |
| ratio | `30%` | the fraction (0.3) | in the unit of the base: `30% + 5` is 30% of the base and 5 (it depends on the base, see below), percent points are written as ratio: `30% + 5%` is `35%` |
| length | `2px`, `12pt`, `1pc`, `5mm`, `2cm`, `1in` | px (the unit of the picture, 96 per inch) | px: `2cm + 3` is 2cm and 3px |
| angle | `45deg`, `45°`, `0.5rad`, `0.25turn` | degrees | degrees: `0.5turn + 10` is 190 degrees |

For the operators a value is one of five sorts, a value with a ratio
depends on the base of the place it is used (see below):

| sort | example | |
|------|---------|-|
| `n` number | `5` | a scale for `*` and `/`, else a value in the unit of the base (px, degrees) |
| `r` ratio | `10%` | the fraction of the base, with `n` scaled |
| `a` absolute | `2cm`, `90deg` | a length or an angle |
| `u` relative with unit | `2cm + 10%` | a length or an angle depending on the base |
| `z` relative without unit | `10 + 10%`, `2cm / (2cm + 10%)` | a value in the unit of the base depending on it |

The operators keep or refine the sort; `+` and `*` are commutative, the
order of the operands does not matter. Combinations without a meaning are
errors (`✗`), also when the value depends on the base: `(2cm + 10%) *
2cm` is an error where it is written. `+`, `-`, comparisons, `min`, `max`
and `clamp` (`a` with `a` of the same kind: length or angle):

| `+` | `n` | `r` | `a` | `u` | `z` |
|-----|-----|-----|-----|-----|-----|
| `n` | `n` | `z` | `a` | `u` | `z` |
| `r` | `z` | `r` | `u` | `u` | `z` |
| `a` | `a` | `u` | `a` | `u` | `u` |
| `u` | `u` | `u` | `u` | `u` | `u` |
| `z` | `z` | `z` | `u` | `u` | `z` |

`*`: a ratio as factor of a value with unit is the fraction, a number
scales:

| `*` | `n` | `r` | `a` | `u` | `z` |
|-----|-----|-----|-----|-----|-----|
| `n` | `n` | `r` | `a` | `u` | `z` |
| `r` | `r` | `r` | `a` | `u` | `z` |
| `a` | `a` | `a` | ✗ | ✗ | `a` |
| `u` | `u` | `u` | ✗ | ✗ | `u` |
| `z` | `z` | `z` | `a` | `u` | `z`¹ |

`/` (the dividend in the rows, the divisor in the columns) is analogous to
`*`: a ratio and a value without unit next to a value with unit are a
fraction (`(1 + 10%) / 2cm` is `1.1 / 2cm`, an error like `5 / 2cm`),
values of the same unit give a number:

| `/` | `n` | `r` | `a` | `u` | `z` |
|-----|-----|-----|-----|-----|-----|
| `n` | `n` | `n` | ✗ | ✗ | `z`¹ |
| `r` | `r` | `r` | ✗ | ✗ | `z`¹ |
| `a` | `a` | `a` | `n` | `z` | `a` |
| `u` | `u` | `u` | `z` | `z` | `u` |
| `z` | `z` | `z` | ✗ | ✗ | `z` |

¹ only in number fields (the base is 1): for a length `(10 + 10%) * (10 +
10%)` would be a length multiplied by a length.

Examples (a length field with the base 200px):

| expression | value |
|------------|-------|
| `2cm + 3`, `0.5turn + 10` | 2cm and 3px, 190 degrees |
| `10 + 10%`, `50% - 5` | 30px, 95px (`50% + 0.1` in a number field: 0.6) |
| `30% + 5%`, `30% * 2`, `30% * 50%`, `30% / 50%` | `35%`, `60%`, `15%`, `60%` (percent points are ratios) |
| `50% * 2cm`, `2cm / 50%` | `1cm`, `4cm` |
| `1turn / 90deg` | 4 |
| `2cm * (1 + 10%)`, `2cm / (1 + 25%)` | `2.2cm`, `1.6cm`: closed with the base 1 |
| `(2cm + 10%) * 10%`, `(2cm + 10%) * (1 + 10%)` | `(2cm + 10%)` times 0.1 and 1.1 |
| `2 * (1 + 10%)` | 42px (in a number field: 2.2) |
| `(10%, 20%) * 2`, `(2cm, 1cm) * (1 + 10%, 2)` | `(20%, 40%)`, `(2.2cm, 2cm)`: dimensions componentwise |

The functions `abs`, `floor`, `ceil`, `round`, `min`, `max`, `clamp`,
`mod` and `hypot` keep the kind (rounding in the unit of the value:
`floor(2.5cm)` is `2cm`), `sin`, `cos` and `tan` take angles (a number:
degrees), `asin`, `acos`, `atan` and `atan2` return angles, `sqrt`, `pow`,
`exp` and `log` take numbers and ratios.

A ratio refers to the *base* of the place the value is used: 30% of a
length is a length, 30% of an angle an angle. A value combining a ratio
with a length or angle beyond scaling (`2cm + 30%`, `min(2cm, 30%)`) has
its kind (a length), but its value depends on the base: it stays an
expression (of literals only) and is evaluated where it is used, for
example as width relative to the enclosing element. So such values can be
passed as parameters of components and are written unchanged by the
conversions (PIC, JSON, Go). Its kinds are checked where it is formed:
a combination that fits no base is an error at once (`(2cm + 10%) * 2cm`:
a length cannot be multiplied by a length), also in a parameter.

A ratio is closed by a value with unit only: as its factor or divisor it
is the fraction (`2cm * 10%` is `0.2cm`). A factor of ratios and numbers
(`z`) is closed the same way, it is evaluated with the base 1 (`2cm * (1 +
10%)` is `2.2cm`). A number only scales, the result keeps depending on the
base (`2 * 30%` is `60%`).

The result must fit the field: a plain number fits everywhere,

| field | number | ratio | length | angle |
|-------|--------|-------|--------|-------|
| [lengths]({{lengths}}) | px | of the base of the field | ✓ | error |
| angles (`rotate`, `startAngle`, the `angle` of gradients and their stops, `from` and `to` of a `sector`) | degrees | of the full circle (`25%` is 90 degrees) | error | ✓ |
| other numbers (`opacity`, `scale`, `inner`, text positions on lines, ...) | ✓ | the fraction | error | error |

Every value is an expression, a single literal too. A text with `${...}`
is an expression: `"${w}"` alone is the value of `w` with its type, a text
with more (`"w: ${w}"`) is a text (the texts of the values joined). A text
without `${...}` at a place without a fixed type (a parameter, a variable,
the values of a repetition) is read as expression of literals if that has a
number, a ratio, a length or an angle as value: `w: 5mm` is a length,
`w: 2cm + 10%` a length relative to the base of the place it is used. Other
texts are texts (`w: Start`, `c: red`, `t: a - b`). Quotes do not matter in
YAML and JSON (`"5mm"` is `5mm`); a leading backslash makes a text:
`w: \5mm` is the text `5mm`, `\\x` the text `\x`. Fields take the text
without the backslash (`text: \5mm` shows `5mm`). In PIC, a quoted string
is always a text and a value is written without quotes (`width: 5mm`).

A text value is a text: it is never read as value, not by an operator and
not in a field of a number, length or angle (`width: "${w}"` with the text
`w` is an error). `val(t)` reads a text as value (`${val(w) * 2}`),
`str(x)` converts a value into a text. `+` joins texts and adds values, a
text and another value cannot be added (`${'w: ' + str(w)}`, or
`"w: ${w}"`). Texts compared with texts are compared as texts.

Where a text is expected (the content of texts, labels and captions), the
value of an expression must be a text: `text: "${n}"` with a number `n` is
an error, `text: "${str(n)}"` or `text: "n = ${n}"` are texts.

Fields of lengths and angles also take such expressions directly, without
`${...}`: `width: 2cm + 10%`, `rotate: 0.25turn` (in a flow mapping
`{...}` quote values with commas: `width: "min(30%, 1in)"`).

<p align="center"><img src="examples/units.png" alt="units"></p>

```yaml
{{include}{../examples/units.yaml}}
```


{{built-in-functions}}
#### Built-in functions

Angles are given in degrees, fractions also as percentages.

{{color-functions}}
##### Colors

Colors are values of their own type: the color names (`steelblue`, `none`)
and the results of the color functions (`rgb`, `hsl`, `mix`, `lighten`,
`darken`, `alpha`). Color functions also accept texts of colors (`"#ffd700"`,
variables like `primary: steelblue`). This allows color variables for
particular purposes:

```yaml
vars:
  primary: steelblue
  accent: ${lighten(primary, 30%)}
  inverse: ${rgb(255 - primary.r, 255 - primary.g, 255 - primary.b)}
```

| field | meaning |
|---|---|
| `c.r`, `c.g`, `c.b` | components 0..255 |
| `c.alpha` | opacity 0..1 |
| `c.hex` | `#rrggbb` (`#rrggbbaa` with alpha) |

`==` compares the color values: `red == rgb(255, 0, 0)` is true. As text, a
named color is its name and other colors are `#rrggbb` or `#rrggbbaa`.

{{functions}}
##### Functions


{{execute}{go}{run}{../cmd/picture}{-functions}}

{{user-defined-functions}}
#### User defined functions

`functions` defines functions by a declaration `name(param, ...)` and an
expression. They can be given in the document, in components and in
elements like `vars`, may use the variables and functions visible where
they are defined, and may call themselves (recursion, with a condition to
end it):

```yaml
functions:
  area(w, h): w * h
  col(i): hsl(i * 60, 70%, 50%)
  fib(n): "n < 2 ? n : fib(n - 1) + fib(n - 2)"
```

Expressions containing `:` must be quoted in YAML.

{{repeat-and-conditions}}
#### Repeat and conditions

Element lists (`elements` of the document, groups and components, also
`nodes`, `edges` and `groups` of graphs, `children` of trees and `lanes`
of lines) support three special entries:

```yaml
elements:
  - repeat: {var: i, count: 5}                     # i = 0..4
    elements:
      - {name: "b${i}", type: box, at: "(${i * 90};0)"}
  - repeat: {var: i, from: 1, to: 4}               # i = 1..4, also step
    if: "${i != 2}"                                # skip an iteration
    vars: {x: "${i * 90}"}                         # per iteration
    elements:
      - {type: arrow, from: "b${i - 1}.*", to: "b${i}.*"}
  - repeat: {var: c, index: k, values: [red, green, blue]}   # or "${list}"
    elements:
      - {type: circle, fill: "${c}", at: "(${k * 30};-60)"}
  - if: "${debug}"                                 # element only if true
    type: text
    text: debug
```

- `repeat` creates the elements for every value of the loop variable `var`
  (default `i`): `count: n` (0..n-1), `from`/`to`/`step` (`to` included) or
  `values` (a list, also a list of elements). `index` names a variable with
  the number of the iteration. The shorthand `repeat: 3` repeats 3 times.
- The created elements are part of the enclosing list; their names must be
  unique, so they usually contain the loop variable.
- `if` on an element or a repeat removes it if the condition is false.
- A conditional element has `then` and `else` instead of a type: the
  elements of `then` if the condition `if` is true, else those of `else`
  (each a list of elements or an element, both optional). It opens a scope:
  its `vars` and `functions` are visible in the condition and in both
  branches, not outside. The elements become part of the enclosing list,
  like those of a repetition: their names are visible outside.
- `use` takes an element specification (for example an
  [element parameter]({{typed-parameters}})) and adds or replaces fields.
- An entry `- "${list}"` inserts a list of element specifications.

<p align="center"><img src="examples/expressions.png" alt="expressions"></p>

```yaml
{{include}{../examples/expressions.yaml}}
```

| field | meaning |
|-------|---------|
| `if` | the condition |
| `then` | the elements if the condition is true |
| `else` | the elements if the condition is false |
| `vars`, `functions` | variables and functions of both branches |

In PIC a conditional element is written `if cond { ... } else { ... }`, in Go
with `c.If(cond)` and the containers `Then()` and `Else()`.

<p align="center"><img src="examples/conditions.png" alt="conditions"></p>

```yaml
{{include}{../examples/conditions.yaml}}
```

{{points}}
## Points

A point is an expression: a sum of terms combined with `+` and `-`.

{{point-terms}}

| term | meaning |
|------|---------|
| `(100;50)` or `100;50` | vector: the components are separated by `;` |
| `20@45` | polar vector: length 20 in direction 45° (0° east, counterclockwise), the same as `polar(20, 45)`; before `@` a length (a number is px: `2cm@0.1turn`), after it an angle (a number is degrees); no percentage, a vector has no base (`10%@45` is an error). A vector like `(x;y)`: an offset added to a point (`a.e + 20@45`), multiplied by numbers (`2 * 20@45`), alone a point relative to the origin |
| `+20@45`, `+(30;0)` | in `via` and `to` of lines: relative to the previous point of the line (`from` or the last `via` point; of an element end like `a.*` its point before the clipping, the center), see [Lines]({{line}}) |
| `a` | reference point of element `a`: its `centroid` (the center for symmetric shapes and instances) |
| `a.<anchor>` | anchor of element `a`, see [Anchors]({{anchors}}) |
| `s.box.<anchor>` | anchor of element `box` inside the component instance `s` (any depth) |
| `a.*` or `a.clip` | clip mode, only as first term of a line's `from`/`to`: the line is computed from the centroid (the visual center: for triangles at a third of the height, for symmetric shapes the center), and the point is where the line crosses the border of `a` (also nested: `s.box.*`) |

A point may also be given as `[x, y]` or `{x: .., y: ..}`.

In clip mode the line is computed between the centroids, and only the clipped
end is moved to the border: here the arrow connects the centroids of two
overlapping triangles, it starts at the border of `t1` (`from: t1.*`) and
ends at the centroid of `t2` (`to: t2.centroid`, not clipped):

<p align="center"><img src="examples/clip.png" alt="clip"></p>

```yaml
{{include}{../examples/clip.yaml}}
```

Points can also be computed:

{{point-expressions}}

| expression | meaning |
|------------|---------|
| `2*(10;5)`, `(a.c - b.c) / 2` | vectors multiplied or divided by numbers |
| `(x(a.e); y(b.s))` | vector with computed components: x of one point, y of another |
| `mid(a, b)`, `between(a.c, b.c, 30%)` | middle, point at a fraction of the distance |
| `border(a, b)` | the point where the line from the center of `a` to `b` crosses the outline of `a` (like `a.*` at line ends) |
| `a.e + polar(width(a), 45)` | functions, see below |

With `border`, elements are put onto the imaginary connection of two
elements, for example labels or markers at the points where the
connection leaves the outlines:

<p align="center"><img src="examples/border.png" alt="border"></p>

```yaml
{{include}{../examples/border.yaml}}
```

The components of vectors are separated by `;`, which has no meaning in
YAML, so vectors need no quotes in flow collections: `{at: a.e + (10;-5)}`.
Parentheses without `;` group: `(a.e - b.w) / 2` is a difference. Spaces and
commas do not separate components: `(10 -5)` is the number 5 and an error.
Function arguments are separated by commas. Numbers are only allowed as
factors or function arguments; the result must be a point.

Point expressions are evaluated during the layout and can use element
positions and sizes (`mid`, `between`, `polar`, `rotate`, `dist`, `angle`,
`length`, `x`, `y`, `width`, `height`, `border`), and the numeric functions of
[expressions]({{built-in-functions}}): `(sqrt(2) * width(a); 0)`. In contrast,
`${...}` expressions are evaluated before the layout and know no positions
and no vectors (`(x;y)`, `20@45`; their pairs `(a, b)` are dimensions).

> **Note:** in YAML flow collections (`[...]`, `{...}`) commas and braces have
> a meaning, so expressions containing function calls with several arguments
> or `${...}` must be quoted there: `{at: "mid(a, b)"}`, `{at: "(${x};0)"}`.
> Vectors need no quotes: `via: [a.s - (0;20), b.n]`.

The anchors of elements (`a.<anchor>`) are described in
[Anchors]({{anchors}}).

{{corners}}
## Corners

Vertices of polygonal shapes (and inner points of lines) can be cut off or
rounded. `size` is the distance from the vertex along the adjacent edges:

```yaml
corners: 8                                      # cut all corners, 8 along both edges
corners: 20%                                    # 20% of the length of each edge
corners: {size: 10, style: round}               # round all corners
corners: {which: [ne, sw], size: 12}            # selected corners
corners: {which: [ne], size: [10, 25%]}         # [before, after]: different per edge
corners: {which: all, size: {before: 5, after: 30%}}
corners:                                        # different specifications
  - {which: [v1], size: 15}
  - {which: [2, 3], size: 8, style: round}
```

- `which` accepts `all` (default), vertex numbers (`2` or `v2`) and compass
  names, which select the vertex closest to this direction.
- A single value applies to both edges. Two values give the distance along
  the edge **before** and **after** the vertex in vertex order. Vertices are
  numbered clockwise (rect: 1=nw, 2=ne, 3=se, 4=sw; regular polygons start at
  the top), so for `ne` of a rect *before* is the top edge and *after* the
  right edge.
- Relative values (`25%`) refer to the length of the respective edge, so one
  specification can be applied to all selected corners. Distances are limited
  to half of the edge.
- Corner sizes are [lengths]({{lengths}}): `30%` is relative, `0.3` is an
  absolute length. To pass a relative length to a component, use a
  parameter of type `string` (`size: "${s}"` with `s: 30%`) or append the
  percent sign (`size: "${f * 100}%"`).
- Rounded corners with equal distances are circular arcs, otherwise curves
  tangent to both edges (elliptic arcs for right angles).

{{stroke}}
## Stroke

Shapes and lines are drawn with a black outline of width 1 by default;
`stroke: none` draws a shape without outline (only its fill).

```yaml
stroke: "2 dashed red"          # shorthand: width, dash style, color and align in any order
stroke: none
stroke:
  color: steelblue              # default black
  width: 2                      # default 1; a length: 50% of the width of the defaults and styles
  opacity: 0.5
  dash: dashdot                 # or an explicit list: [6, 2, 1, 2]
  cap: round                    # butt, round, square
  join: round                   # miter, round, bevel
  align: inner                  # center (default), inner, outer
  lines: [3, 1]                 # parallel lines: a number or their widths
  spacing: 2                    # distance of the parallel lines (a length, 100%: the width)
```

Strokes can be painted like fills, with the fields `pattern`, `bitmap`,
`background`, `scale` and `gradient` of [Fill]({{fill}}); `color` is the
foreground of patterns. This works for lines (including their line end
symbols), the edges of shapes and text borders. Gradients refer to the
extent of the stroked line or shape, so they also work for straight lines.

```yaml
stroke: {width: 8, pattern: wdupdiag, color: steelblue, background: aliceblue}
stroke: {width: 4, gradient: [royalblue, seagreen, gold]}
```

<p align="center"><img src="examples/strokepaint.png" alt="strokepaint"></p>

```yaml
{{include}{../examples/strokepaint.yaml}}
```

{{gradients-along-lines}}
### Gradients along lines and fades

Gradients (`gradient: {type: ..., stops: [...]}`) and fades (`fade:
{type: ..., stops: [...]}`) run from offset 0 (the first stop) to offset 1
(the last stop). The type decides where offset 0 and 1 are:

| type | offset 0 | offset 1 | with `centered: true` | possible for |
|------|----------|----------|------------------------|--------------|
| `linear` (default) | from one side of the box (default the left, `angle` turns the direction counterclockwise) | to the opposite side | centered: from the middle line of the box to both sides (fades) | fills, strokes, texts, fades, blurs |
| `radial` | from the center of the box | to its edge (the ellipse touching the sides) | | fills, strokes, texts, fades, blurs |
| `conic` | from the direction `angle` | once around the center | | fills, strokes, fades, blurs |
| `along` | from the outer edge of the start of the line (cap or tip of the head) | to the outer edge of its end, measured along the line through all bends, arcs and curves | centered: from the middle of the line (half its length) to both ends | strokes of lines and outlines, fades of lines |
| `across` | from the middle of the stroke (the line itself) | to both edges of the stroke (half the width beside the line) | | strokes of lines and outlines, fades of lines |

`linear`, `radial` and `conic` refer to the box of the element: on a
line they ignore its course (a vertical line with a left-to-right gradient
gets one color across its narrow width). `along` and `across` follow
the line instead:

- **along** colors the line in the order it is drawn: an arrow from gold
  to red is gold at its start and red at its tip, on a straight line as
  on an arc. The gradient covers everything drawn, from the outer edge of
  the start to the outer edge of the end: round and square caps (half the
  stroke width beyond the end) and heads up to their tips are graded, too.
  With `caps: solid` the gradient covers the line itself (from its start
  point to its end point) and the caps beyond its ends get the plain colors
  of the ends. For outlines of shapes the
  start is the first point of the outline (closed: the end is again the
  start), for open edges each stroked part runs on its own.
- **along with centered** is symmetric: the first stop is in the middle,
  the last at both ends (for a line fading out at both ends, or bright in
  the middle).
- **across** is the same at every point of the line: the first stop on the
  line itself, the last at the edges of the stroke, like a tube or a
  glowing wire, around round caps and joins, too. Heads are graded the
  same way: the whole arrow, line and heads, from its outer edge (the last
  stop) inward over half the stroke width to the first stop, also the
  backs of the heads beside the line.

```yaml
stroke: {width: 8, gradient: {type: along, stops: [gold, red]}}                    # start to end
stroke: {width: 20, cap: round, gradient: {type: along, caps: solid, stops: [gold, red]}}  # solid caps
stroke: {width: 10, gradient: {type: along, centered: true, stops: [red, gold]}}   # middle to ends
stroke: {width: 14, gradient: {type: across, stops: [white, steelblue]}}           # center to edges
```

Only centered strokes (not `align: inner` or `outer`) can have gradients
along and across. SVG has no such gradients: the line is drawn in short
pieces in their colors (along) or as nested strokes of decreasing width
(across).

`fade` is an opacity gradient of an element: its stops are opacities
(`0.5` or `50%`, optionally with an offset: `"0.5 30%"`). The short
forms are a list of stops, `fade: [1, 0]` (linear, left to right), or a
single opacity, `fade: 0.2` (from 1 to 0.2).

| field | meaning |
|-------|---------|
| `type` | `linear` (default), `radial`, `conic`, `along` or `across` (lines only), see the table above |
| `angle` | the direction of linear fades (default 0: left to right), the start of conic ones, in the frame of the element (it turns with it) |
| `stops` | the opacities |
| `centered` | linear and along fades: from the middle to both ends |
| `center`, `radius`, `focus`, `steps`, `blend`, `cyclic` | like for color gradients, see [Gradient geometry]({{gradient-geometry}}) |

Groups and instances with a fade are closed: the fade applies to them as
a whole. A soft edge along the outline of an element is `crop: {shape:
outline, fade: 20}`, see [Crop]({{crop}}).

A fade applies to the drawing of the element (for text elements to their
text), not to labels and captions; beyond the element the opacity of the
nearest end continues. Fades and gradients combine: a line with a gradient
along it can fade along it, too. `crop: {fade: 20}` gives a cropped
region a soft edge of this width ([Crop]({{crop}})). PowerPoint shapes
(`-O shapes=true`) have no fades: elements get the mean opacity of the
fade there, gradients along and across are linear.

<p align="center"><img src="examples/fades.png" alt="fades"></p>

```yaml
{{include}{../examples/fades.yaml}}
```

Parallel lines: `lines` draws a stroke as parallel lines, a number of
lines of the stroke width (`2`: double, `3`: triple) or the list of their
widths as factors of the stroke width (`[3, 1]`: a thick and a thin line).
`spacing` is the distance of the edges of adjacent lines, a [length]({{lengths}}) (`%` of the width, default 2 times
the width). The shorthand accepts `double`, `triple`, `thickthin`,
`thinthick` and `thinthickthin`. Parallel lines work for lines and for the
outlines of shapes (frames); for outlines `align` places them on, inside or
outside of the outline, the first width is the innermost line. Line end
symbols cover all lines, open (V shaped) line ends cut them at their arms.

<p align="center"><img src="examples/multilines.png" alt="multilines"></p>

```yaml
{{include}{../examples/multilines.yaml}}
```

{{wavy-lines}}
Wavy edges and lines: `wave` makes the outline of a shape (the fill
follows it) or a line wavy, `true` for the default or the settings:

| field | meaning |
|-------|---------|
| `form` | `sine` (default): round waves, `zigzag` (also `jagged`): sharp teeth, `scallop`: arcs, on the outer side of outlines, `stamp` (also `perforation`): half circles bitten into the edge like the perforation of a stamp (lines: on their left side) |
| `amplitude` | the (largest) height of the waves, a [length]({{lengths}}) (default 3, for `stamp` the radius of the bites, default 30% of the wavelength; `%` of the wavelength) |
| `length` | the wavelength (default 14, `%` of the length of the edge or line), adapted to fit a whole number of waves |
| `heights` | irregular heights: a variation (`60%`: between 40% and 100% of the amplitude) or the interval `[min, max]` (lengths, `%` of the amplitude) |
| `spacing` | irregular lengths: the variation of the wavelengths (`30%`: between 70% and 130%) |
| `seed` | the pattern of irregular waves (a number, default 1): the same settings give the same picture |
| `sketch` | `true`: a hand-drawn look, the edge drawn twice, slightly different (for lines: a slow wobble added) |

The waves end at the corners of outlines and lines (turns of more than
30°), so corners stay corners; round outlines get a whole number of waves.
The waves of lines fade out at their ends, the line ends (arrow heads) stay
straight. Block arrows get a wavy outline. Line ends attach to the wavy
outline. `wave` is not possible with `openEdges` and for images.

The waves follow the [alignment of the stroke]({{stroke-align}}): with
`center` (default) they swing around the outline, with `inner` they stay
inside of it (their tips on the outline, the outer size of the shape is
kept), with `outer` outside of it (the shape grows by the waves). Scallops
start at the outline with `outer`, stamps bite into it with `inner`.

<p align="center"><img src="examples/wave.png" alt="wave"></p>

```yaml
{{include}{../examples/wave.yaml}}
```

Dash styles (scaled with the width): `solid`, `dot`/`dotted`, `rounddot`,
`dash`/`dashed`, `dashdot`, `longdash`, `longdashdot`, `longdashdotdot`,
`sysdash`, `sysdot`, `sysdashdot`, `sysdashdotdot`.

`align` places the stroke of closed shapes relative to their outline:

{{stroke-align}}

| align | meaning |
|-------|---------|
| `center`, `middle` | centered on the outline (default): the drawn shape is larger by half the width on each side |
| `inner` | inside of the outline: the outer size of the shape is not changed by the width |
| `outer` | around the outline: the shape is larger by the full width on each side, the inner area keeps its size |

With `outer`, the outer edge of the stroke becomes the outline of the shape:
anchors (also `@angle` and vertices), clipped line ends (`a.*`), the flow
placement and the bounding box refer to it. Its corners follow `join`
(miter, falling back to bevel for very sharp corners, like SVG). With
`center` and `inner` they refer to the given outline (the red line in the
example). `align` has no effect on lines.

<p align="center"><img src="examples/strokealign.png" alt="strokealign"></p>

```yaml
{{include}{../examples/strokealign.yaml}}
```

`openEdges` leaves edges of a polygonal shape without stroke: compass
directions of rectangles (`n`, `e`, `s`, `w`) or edge numbers (edge `i`
starts at vertex `i`, see the vertex numbering of the shape types), for
[sectors]({{sectors}}) the parts `arc`, `inner`, `rays` and `chord`. The
fill is not changed. With `stroke: none` a shape has no border at all, it is
only filled (color, pattern or gradient).

<p align="center"><img src="examples/outlines.png" alt="outlines"></p>

```yaml
{{include}{../examples/outlines.yaml}}
```

{{fill}}
## Fill

Shapes are not filled by default.

```yaml
fill: lightblue
fill: none
fill: {color: gold, opacity: 0.5}
fill: {pattern: dkupdiag, color: navy, background: white, scale: 2}
fill: {pattern: horzbrick, color: firebrick, scale: 2, rotate: 30}
fill: {bitmap: ["1100", "0110", "0011", "1001"], color: red}
fill: {color: red, rule: evenodd}   # paths: rings inside rings alternate
fill: {gradient: [red, "yellow 30%", blue]}                 # linear, left to right
fill: {gradient: {angle: 90, stops: [white, steelblue]}}    # bottom to top
fill:
  gradient:
    type: radial
    center: [0.5, 0.5]         # fractions of the bounding box (from the lower left), or an anchor: ne, c + (10;-5)
    radius: 50%                # of the box (the ellipse touching the sides), or a length: 40
    focus: [0.3, 0.7]          # the start point, like center
    stops:
      - {color: white, offset: 0}
      - {color: red, offset: 1, opacity: 0.8}
```

`rule` decides which parts of a path with several or intersecting subpaths
are filled: `nonzero` (default: the direction of the subpaths counts) or
`evenodd` (inside every second boundary: a ring in a ring is a hole,
whatever its direction).

Gradients have the `type` `linear` (default), `radial` or `conic` (also
`angular`, `circular`: the colors run around `center`, starting at
`angle`). Further fields:

| field | meaning |
|-------|---------|
| `steps` | number of bands of plain colors instead of a smooth transition; `true`: one band per stop, in the color of the stop (explicit colors) |
| `blend` | fraction of each band used for a smooth transition into the next one (0: plain bands, default; 1: a smooth gradient through the band colors); without `steps` one band per stop |
| `cyclic` | returns to the first color at the end |
| stop `angle` | position of a stop of a conic gradient in degrees (instead of `offset`) |
| `centered` | `along` gradients: from the middle of the line to both ends (see [Gradients along lines and fades]({{gradients-along-lines}})) |
| `caps` | `along` gradients: `gradient` (default, the caps are graded) or `solid` (the gradient covers the line itself, the caps get the plain colors of the ends) |

Stops with the same position give hard color borders, so a gradient can mix hard borders and smooth transitions. Conic gradients are
drawn as pattern of wedges in SVG and the raster formats; PowerPoint has no
conic gradients, the pptx backend uses a linear gradient instead.

<p align="center"><img src="examples/gradients.png" alt="gradients"></p>

```yaml
{{include}{../examples/gradients.yaml}}
```

Patterns are 8×8 bitmaps modeled after the preset patterns of office
applications (`picture -patterns` lists them, see [examples/patterns.svg](examples/patterns.svg)):
`pct5` … `pct90`, `horz`, `lthorz`, `dkhorz`, `narhorz`, `wdhorz`, the same for
`vert`, `updiag`, `dndiag` (`ltupdiag`, `dkupdiag`, `wdupdiag`, …), `dashhorz`,
`dashvert`, `dashupdiag`, `dashdndiag`, `cross`, `smgrid`, `lggrid`, `dotgrid`,
`diagcross`, `smdiagcross`, `opendmnd`, `dotdmnd`, `soliddmnd`, `smcheck`,
`lgcheck`, `smconfetti`, `lgconfetti`, `horzbrick`, `diagbrick`, `zigzag`,
`wave`, `weave`, `trellis`, `sphere`, `plaid`, `divot`, `shingle`, and aliases
like `horizontal`, `vertical`, `diagonal`, `grid`, `checker`, `brick`.

| field | meaning |
|-------|---------|
| `pattern`, `bitmap` | a predefined pattern or an own bitmap (rows of `0` and `1`), `color` is the foreground, `background` the background |
| `scale` | the size of a bit of a pattern or bitmap (default 1) |
| `rotate` | rotates the pattern or bitmap, an angle (counterclockwise); it turns with a rotated shape, too (PowerPoint shapes, `-O shapes=true`, have only unrotated patterns) |

The same fields paint strokes (see [Stroke]({{stroke}})).

<p align="center"><img src="examples/patternrotate.png" alt="patternrotate"></p>

```yaml
{{include}{../examples/patternrotate.yaml}}
```

{{element-patterns}}
### Element patterns

A pattern can also be an element: `pattern: {element: ...}` draws the
element (a text, a shape, a group or a component instance, with the styles,
types and components of the document) once and repeats it in tiles over
the area, `background` fills the tiles. `pattern: {element: ...}` is the
short form of the field `tile: {element: ...}` of fills and strokes.

```yaml
fill: {pattern: {element: {type: text, text: demo}, gap: 8}}
fill: {pattern: {element: {type: logo}, size: [30, 20], rotate: 30, scale: 0.5, offset: 50%}, background: lightyellow}
```

| field | meaning |
|-------|---------|
| `element` | the element of a tile, centered in it |
| `size` | the size of a tile (default: the size of the element plus `gap`) |
| `gap` | the distance of the elements, a [length]({{lengths}}) (relative: of the larger side of the element) |
| `scale` | scales the whole pattern |
| `rotate` | rotates the whole pattern (an angle) |
| `offset` | shifts every second row, a length (relative: of the width of a tile, `50%` gives a brick pattern) |
| `tile` | the field of fills and strokes holding these fields (`pattern: {element: ...}` is its short form) |

Strokes can have element patterns, too (`stroke: {width: 12, pattern:
{element: ...}}`), for shapes and lines. The pattern belongs to the shape:
it is rotated and scaled with it.
PowerPoint shapes (`-O shapes=true`) have no element patterns, they are
filled with the color of the fill, else its background, else light gray.

<p align="center"><img src="examples/tiles.png" alt="tiles"></p>

```yaml
{{include}{../examples/tiles.yaml}}
```

{{colors}}
## Colors

All CSS/SVG color names (`cornflowerblue`, `rebeccapurple`, …), `#rgb`,
`#rgba`, `#rrggbb`, `#rrggbbaa`, `rgb(r, g, b)`, `rgba(r, g, b, a)` and
`none`/`transparent`. Alpha values are combined with the opacity settings.

{{shadow-and-opacity}}
## Shadow, glow and opacity

```yaml
shadow: true
shadow: {dx: 4, dy: -4, blur: 3, color: black, opacity: 0.4}   # defaults: 3, -3, 2, black, 0.5; lengths: 200% doubles
shadow: {enabled: false}                                      # switches off a shadow of a style
glow: true                                                    # a soft light around the element
glow: deepskyblue                                             # in this color
glow: {radius: 12, color: magenta, opacity: 0.6}              # defaults: 8, gold, 0.8; radius 200% doubles
glow: {enabled: false}                                        # switches off a glow of a style
opacity: 0.7                                                  # whole element
```

A glow is drawn behind the element (and behind its shadow): the outline
widened and blurred in the color of the glow, reaching `radius` beyond it.
Shapes, texts, lines, groups and component instances glow; groups and
instances with a glow (like those with a shadow or opacity) are closed
groups, the glow lies around all their parts. In PPTX it is the glow
effect of the shapes.

<p align="center"><img src="examples/glow.png" alt="glow"></p>

```yaml
{{include}{../examples/glow.yaml}}
```

{{blur}}
### Blur

```yaml
blur: 3                                   # the element blurred, a radius of 3
crop: {shape: circle, inset: 10, blur: 6} # only the circle blurred
crop: {shape: circle, blur: 6, invert: true}               # all but the circle blurred
crop: {n: 45%, blur: 6, transparency: 40%}                 # frosted glass
```

Blur is different from transparency: a blurred element keeps its colors
but loses its details, it looks out of focus. `blur` blurs the whole
element, its labels included, with a Gaussian blur of the given radius (a
[length]({{lengths}}), relative: of the smaller side; the edge of the blur
reaches about one and a half times the radius beyond the element, the
margin of the picture grows with it). It works for shapes, texts, images,
lines, groups and component instances; groups and instances with a blur are
closed groups.

`blur` in [crop]({{crop}}) blurs only a region: the part of the element
inside the region (with `invert` outside of it) is drawn blurred instead of
being cut off, the rest stays sharp. With `transparency` the blurred part
is also transparent (frosted glass), `fade` softens the edge between both,
`border` draws it. The anchors stay those of the element, the labels are
not blurred.

In PPTX (`-O shapes=true`) `blur` is the blur effect of the shapes, a blur
in `crop` and a blur gradient are errors there.

<p align="center"><img src="examples/blur.png" alt="blur"></p>

```yaml
{{include}{../examples/blur.yaml}}
```

{{blur-gradients}}
#### Blur gradients

```yaml
blur: {radius: 8, type: linear}           # sharp on the left, blurred on the right
blur: {radius: 8, type: linear, angle: 90} # sharp at the bottom
blur: {radius: 8, centered: true}         # sharp in the middle, blurred at both ends
blur: [8, 0, 8]                           # the same as stops (short form: linear)
blur: {stops: [8, 0], type: radial}       # blurred in the middle, sharp at the edge
blur: {stops: ["0", "0 60%", "10"], type: radial}  # sharp inside 60%
blur: {radius: 6, type: along}            # lines: from the start to the end
blur: {radius: 8, type: across}           # lines: from the middle of the stroke to its edges
```

A blur gradient blurs an element more and more, like a
[fade]({{gradients-along-lines}}) makes it more and more transparent: the same
`type` (`linear`, default, in direction `angle`; `radial` from the center;
`conic` around the center; `along` and `across` for lines), `centered` and
`stops`, and the further fields of the [gradient geometry]({{gradient-geometry}})
(the radius of a radial blur is `extent`, since `radius` is the blur radius), but the stops are
radii ([lengths]({{lengths}}), relative: of the smaller side) with optional
offsets (`"3 30%"`). `radius` alone with a `type` is the gradient from
sharp to this radius, a list is the short form of a linear gradient.

The element is drawn once per stop, blurred with its radius, and the
copies are blended between the stops. This approximates a blur growing
continuously; in the second half of a transition the element gets a little
lighter. The labels are blurred, too, the anchors stay those of the
element.

<p align="center"><img src="examples/blurs.png" alt="blurs"></p>

```yaml
{{include}{../examples/blurs.yaml}}
```

{{gradient-geometry}}
#### Gradient geometry

Color gradients (of fills, strokes and texts), fades and blurs work the
same way: they share their geometry and differ only in the values of their
stops, colors, opacities or blur radii. The same text can thus get more
and more blue, transparent or blurred from left to right, from the inside
outward or around its center.

| field | meaning | default |
|-------|---------|---------|
| `type` | `linear`, `radial` or `conic` (lines: also `along`, `across`), see [Gradients along lines and fades]({{gradients-along-lines}}) | `linear` |
| `angle` | direction of a linear gradient, start of a conic one (degrees, counterclockwise) | 0: to the right |
| `center` | center of radial and conic gradients: fractions of the box from its lower left corner (`[0.2, 0.3]`: left, below the middle) or an anchor of the element, optionally with an offset (`ne`, `@30`, `v1`, `c + (10;-5)`) | `[0.5, 0.5]` |
| `radius` | radius of radial gradients: a percentage of the box (`50%`: the ellipse touching the sides) or a length (`40`: a circle of this radius) (blurs: `extent`) | `50%` |
| `focus` | start point of radial gradients, like `center` | the center |
| `steps`, `blend` | bands of plain values instead of a smooth transition | smooth |
| `cyclic` | returns to the first value at the end (useful for conic ones) | |
| `stops` | the values with optional offsets (`"navy 30%"`, `"0.5 30%"`, `"3 30%"`) | |

The box is the box of the element: for a text element and the text of an
element it is the box of the text, for other elements their bounding box.
A text gets a color gradient with `text: {gradient: ...}` instead of
`color` (also radial and conic; with markup the runs without an own color),
the fill of the element keeps its own one, and a fade or blur of the element
applies to both:

```yaml
type: box
fill: {gradient: {angle: 180, stops: [lightyellow, lightskyblue]}}  # right to left
text: {value: "sharp inside, blurred outside", gradient: [darkred, navy]}  # left to right
blur: {type: radial, stops: ["0", "0 50%", "4"]}                    # from the inside outward
```

<p align="center"><img src="examples/gradientkinds.png" alt="gradient kinds"></p>

```yaml
{{include}{../examples/gradientkinds.yaml}}
```

Conic fades run around the center: stops at the same position give hard
borders, so a piece of a cake can be transparent or dimmed, and with
`cyclic` the opacity runs from a piece around to the opposite side and
back (with `steps` in bands):

```yaml
fade: {type: conic, stops: [1, "1 16.7%", "0 16.7%", "0 29.2%", "1 29.2%", 1]}  # a piece transparent
fade: {type: conic, angle: 90, stops: [1, 0], cyclic: true}                    # to the bottom and back
```

<p align="center"><img src="examples/conicfades.png" alt="conic fades"></p>

```yaml
{{include}{../examples/conicfades.yaml}}
```

{{lens}}
### Lens

```yaml
magnify: 250%                                    # enlarged 2.5 times
magnify: {factor: 3, distortion: 50%}            # less enlarged at the edge
magnify: {factor: 2, source: label.c}            # shows another point
```

`magnify` makes a shape a lens: inside its outline it shows the picture
drawn before it, enlarged around the middle of the lens.

| field | meaning | default |
|-------|---------|---------|
| `factor` | the enlargement in the middle, `250%` or `2.5` (`magnify: 250%` is short for it) | 2 |
| `distortion` | the enlargement decreases towards the edge by this share, like a real lens (fish eye); 0 to below 100% | 0 |
| `source` | the point shown in the middle of the lens, a point of the picture | the middle of the lens |

- The lens shows what is drawn before it on the top level of the picture,
  its background included; elements drawn after it lie on the lens. A
  group or instance containing a lens is a closed group.
- The `fill` of the lens tints the glass (use a transparent color like
  `"#bfe0ff22"`), the `stroke` is its rim.
- Any shape can be a lens: circles, boxes with corners, polygons, paths.
- In PPTX (`-O shapes=true`) a lens is an error, PowerPoint shapes cannot
  show the picture below them (PPTX as image works).
- The library component [`magnifier`]({{library-magnifier}}) is a
  magnifying glass with rim and handle.

<p align="center"><img src="examples/lens.png" alt="lens"></p>

```yaml
{{include}{../examples/lens.yaml}}
```

{{text}}
## Text

Every element can carry a text (a label); `type: text` is an element
consisting of a text box only. Text elements are positioned like every other
element (`at`, `anchor`, `rotate`, `scale`); their size is the size of the
text box (computed from the text and the font metrics, unless `width`/`height`
are given), see [Text element]({{text-element}}). The placement of the
texts of lines is described in [Texts of lines]({{texts-of-lines}}).

```yaml
text: "Hello\nWorld"
text:
  value: Hello
  font: "Helvetica, sans-serif"   # default sans-serif
  size: 14                        # default 12; 80%: of the size given by the defaults and styles
  color: navy
  gradient: [navy, deepskyblue]   # a color gradient instead of color (see Gradient geometry)
  opacity: 0.8
  bold: true
  italic: true
  underline: true
  lineHeight: 1.5                 # line distance as factor of the size (default 1.2)
  scale: [1.5, 1]                 # stretch (a single number scales both directions)
  align: left                     # alignment of the lines: left, center, right
  markup: true                    # inline formatting: **bold**, x^{2}, [red]{color: red}, see below
  wrap: true                      # wrap lines at the width of the element (or a width: wrap: 120)
  background: lightyellow         # fill of the text box
  border: "1 goldenrod"           # frame of the text box (stroke syntax)
  radius: 4                       # rounded box corners; 50%: of the smaller side (round ends)
  padding: 4                      # default: 30% of the size with background/border or for text elements, else 0; 50%: of the size
  position: n                     # anchor of the element the text is attached to
  anchor: s                       # anchor of the text box put onto the position
  offset: [0, 5]
  rotate: 10                      # additional rotation
  upright: true                   # do not rotate with the element
  resizable: false                # do not scale with enclosing groups and instances
  side: below                     # lines: above (default), below, center
  along: true                     # lines: rotate in line direction
  gap: 4                          # lines: distance from the line (default 2), shapes: from the position; 50%: of the font size
```

`position` is an anchor of the element (lines: `start`, `mid`, `end`, `v<i>`,
`30%`), default the centroid of the shape (lines: the middle). `anchor` is the point of the
text box (`center` or a compass direction) put onto this position, for example
`position: n, anchor: s` places the text above the element; `gap` moves it
away from the position (away from its anchor, at the sides by a quarter of
the size more, matching the space above and below the glyphs; captions use
the same). Line texts use
`anchor: s` by default, so they are placed above the line. For text elements
the position follows `align` (left: `w`, right: `e`).

`wrap` breaks long lines at word borders: `wrap: true` at the width of the
element (minus the padding), a number gives the maximal line width.
Explicit line breaks (`\n`) are kept.

<p align="center"><img src="examples/wrap.png" alt="wrap"></p>

```yaml
{{include}{../examples/wrap.yaml}}
```

`labels` adds further texts to an element, with the same fields as `text`
(they take the font settings of `defaults.text`, not its placement):

```yaml
labels:
  - {value: "1", position: start}
  - {value: "0..*", position: end, side: below}
```

{{elements-as-labels}}
### Elements as labels

`text` and the entries of `labels` can be an element instead of a text:
`element` gives its specification (any shape, text element, group or
component instance, also with a style). It is placed like a text box of
its size with the placement settings of texts: `position`, `anchor`,
`offset`, `rotate` and `upright`, at lines also `side`, `along` and `gap`.
It rotates and scales with its element (except `upright: true`). An
element label is an element of the drawing: with a `name` it can be
referenced like other elements; `at`, `anchor` and `around` are not
possible for it, the placement is given by the text settings.

```yaml
labels:
  - {element: {type: star, size: 16, fill: gold}, position: ne}
  - {element: {style: note, text: draft}, position: n, anchor: s}
```

The `label` of the [cloud](lib/std/cloud/README.md) of the library is a text
or an element; the built-in function `type` lets components distinguish
such values (`${type(label) == 'mapping' ? label : null}`). An element given
as value of a parameter of the type `element` or `any` without a `name`
gets the name of the parameter: `c.label` is the label element of the
instance `c`, also if the component draws it inside its elements (with a
`name` it is `c.<name>`). `private` of the component does not hide them
(the names of its own elements should differ from those of the parameters).

<p align="center"><img src="examples/elementlabels.png" alt="elementlabels"></p>

```yaml
{{include}{../examples/elementlabels.yaml}}
```

{{formatted-texts}}
### Formatted texts

With `markup: true` the value of a text contains inline formatting:

| markup | meaning |
|--------|---------|
| `**text**` | bold |
| `*text*` | italic |
| `__text__` | underlined |
| `^{text}` | superscript (0.7 × size, raised) |
| `_{text}` | subscript (0.7 × size, lowered) |
| `[text]{settings}` | text settings like `{color: red, size: 16, font: serif, bold: false}`, or a named style: `{style: warn}` (its text settings) |
| `$formula$` | a [formula](#formulas), for example `$x = frac{a}{b}$` |
| `\c` | the character `c` itself, for example `\*`, `\_`, `\[`, `\$` |

Formats can be nested (`***bold italic***`, `e^{-x^{2}}`, `[**a**]{color: red}`).
The settings of the text are the base of all parts. Lines (`\n`) and
`wrap` work as for plain texts; a word consisting of several parts
(`H_{2}O`) is not broken. The height of a line follows its largest text,
the parts of a line share the baseline, and `align` aligns the lines. In
PowerPoint (`-O shapes`) the parts become runs of their own; nested super-
and subscripts are written as one level there. The PowerPoint frontend
translates differently formatted runs into markup.

<p align="center"><img src="examples/richtext.png" alt="richtext"></p>

```yaml
{{include}{../examples/richtext.yaml}}
```

Instead of the markup, a text can be composed as list of parts: `text`
or its `value` is a list whose entries are texts or text settings with
`text` (again a text or a list of parts, like the text of an element), for
example `style` (the text settings of a named style), `color`, `size`,
`bold`, and `script: super` or `script: sub`. Nested parts take the
settings of the enclosing parts: a bold part in an italic one is bold and
italic. The list is translated into the markup (special characters
of the parts are escaped), so `markup: true` is not needed:

```yaml
text:
  - {text: "Warning:", style: warn}
  - " the formula H"
  - {text: "2", script: sub}
  - "O, x"
  - {text: "n+1", script: super, color: navy}
  - {text: [" italic and ", {text: bold, bold: true}], italic: true}
```

The parts of a line are laid out like a horizontal flow. `valign` aligns a
part vertically in its line: `baseline` (default: all parts share the
baseline), `top`, `middle` (also `center`) or `bottom` of the line. Given
for the whole text, it is the default of all parts. The pptx backend
writes all parts on the baseline (PowerPoint has no vertical alignment of
runs).

<p align="center"><img src="examples/textparts.png" alt="textparts"></p>

```yaml
{{include}{../examples/textparts.yaml}}
```

{{formulas}}
#### Formulas

<p align="center"><img src="examples/fourier.png" alt="fourier"></p>

In a text with markup, `$...$` is a mathematical formula. Formulas are set
like in LaTeX, but the known commands are written without backslash
(`\frac` is possible, too): `$x = frac{-b pm sqrt{b^2 - 4ac}}{2a}$`.
Other words are variables, one per letter (`ab` is *a* times *b*),
written in italics; numbers and operators are upright, texts are quoted
(`$v = "distance" / "time"$`). A formula is part of the line like a word:
it is not broken, and lines with high formulas get higher.

| notation | meaning |
|----------|---------|
| `x^2`, `x_i`, `x_i^2`, `x^{n+1}` | super- and subscripts (braces group) |
| `x'`, `f''(x)` | primes |
| `frac{a}{b}`, `binom{n}{k}` | fraction, binomial coefficient |
| `sqrt{x}`, `sqrt[3]{x}` | square root, root with index |
| `sum`, `prod`, `int`, `iint`, `oint`, `bigcup` … with `_{…}^{…}` | big operators: limits below and above (integrals: at the side) |
| `sin`, `cos`, `log`, `ln`, `exp`, `lim`, `max`, `min`, `det` … | functions, upright (`lim_{n -> infty}`: limit below) |
| `left( … right)`, also `[ ] { } \| < > .` | brackets growing with their content (`.`: none) |
| `pmatrix{a & b; c & d}` | matrix: `&` separates the columns, `;` the rows; `matrix` (no brackets), `bmatrix` `[ ]`, `Bmatrix` `{ }`, `vmatrix` `\| \|`, `Vmatrix` `‖ ‖` |
| `cases{1 & x >= 0; 0 & "else"}` | case distinction |
| `hat{x}`, `bar{x}`, `vec{v}`, `dot{x}`, `ddot{x}`, `tilde{x}`, `overline{ab}`, `underline{x}` | accents |
| `alpha` … `omega`, `Gamma` … `Omega` | Greek letters |
| `pm`, `times`, `cdot`, `div`, `cup`, `cap` …, `+ - * /` | binary operators (`*` is `·`) |
| `le`, `ge`, `ne`, `approx`, `equiv`, `in`, `subset`, `to`, `implies`, `iff` …, `<= >= != -> => <=>` | relations |
| `infty`, `partial`, `nabla`, `forall`, `exists`, `emptyset`, `dots`, `cdots` … | symbols |
| `mathbb{R}`, `mathcal{L}`, `mathbf{x}`, `mathrm{d}`, `text{…}`, `operatorname{tr}` | letter styles, upright texts and names |
| `quad`, `qquad`, `\,` | spaces |

Formulas are set with the math font STIX Two Math (SIL Open Font
License, built in): its glyphs, the constants of its MATH table and the
size variants of brackets, roots and big operators. Quoted texts use the
font of the text. A formula takes the size and color of its text and is
drawn as outlines, so no font has to be installed or embedded. Texts
[following lines]({{texts-following-lines}}) and [curved texts]({{curved-text}})
have no markup and so no formulas; a text with formulas can be
[warped]({{warped-shapes}}) along a path instead (it is warped as outline). In PowerPoint
shapes (`-O shapes`) the texts with formulas are drawn as outlines by
default (they look like the SVG); with `-O math=omml` the formulas become
PowerPoint formulas, editable and set by PowerPoint itself (older versions
show the source of the formula).

<p align="center"><img src="examples/formulas.png" alt="formulas"></p>

```yaml
{{include}{../examples/formulas.yaml}}
```

The sphere at the beginning is a text with formulas
[projected]({{projections}}) onto a sphere:

```yaml
{{include}{../examples/fourier.yaml}}
```

{{fonts}}
## Fonts

The size of texts is computed from the metrics of the font given by `font`
(a CSS like list, the first available family is used):

1. **Built-in metrics** of the standard fonts Helvetica, Times and Courier
   (regular, bold, italic, bold italic). They are used for `sans-serif`,
   `serif`, `monospace` and the metric compatible fonts Arial,
   Times New Roman, Courier New, Liberation Sans/Serif/Mono, Nimbus,
   Arimo/Tinos/Cousine. Other monospaced fonts use Courier metrics, unknown
   fonts Helvetica metrics. Beyond ASCII the widths are those of the metric
   compatible Liberation fonts (SIL Open Font License): accented letters,
   Greek, Cyrillic, arrows, mathematical and currency symbols, box drawing
   characters (characters without a width there count like an `o`).
2. **Font files** (TrueType/OpenType, also collections): exact advance widths
   including kerning.

```yaml
fonts:
  Corporate:                         # family name used in text.font
    regular: fonts/corp.ttf          # relative to the description file
    bold: fonts/corp-bold.ttf
    italic: fonts/corp-italic.ttf
    boldItalic: fonts/corp-bolditalic.ttf
    embed: true                      # embed the font files as @font-face
  Logo: {regular: fonts/logo.otf, outline: true}   # render texts as paths
  Georgia: {outline: true}           # options for a font found in the font directories
  Simple: fonts/simple.ttf           # shorthand: regular style only
systemFonts: true                    # search the font directories of the OS
fontDirs: [fonts]                    # additional font directories
```

The SVG viewer chooses the font when it displays the picture. The computed
size is only exact if it uses the same font, so for fonts that are not
installed everywhere:

- `embed: true` embeds the font files into the SVG (fonts from collections
  cannot be embedded). Mind the license of the font.
- `outline: true` converts the texts to paths: they look the same in every
  viewer, but are no longer selectable or searchable text.

Missing styles are synthesized (bold: stroke, italic: slant). With
`systemFonts: true` the font names are read from the font files in the font
directories (Windows `Fonts`, macOS `/Library/Fonts` etc., Linux
`/usr/share/fonts` etc.), which takes some time, and the result depends on
the fonts installed on the machine.

With `fontCheck: true` (or the command line option `-fontcheck`), a small
script is embedded into the SVG. When the picture is displayed, it compares
the rendered width of each text line with the computed width. If they differ
(more than 2%), the lines are marked with a dashed red frame, a notice
naming the fonts is shown on top of the picture (click to dismiss), and the
details are logged to the browser console. The check works only where SVG
scripts are executed, that is when the SVG is opened directly in a browser,
not when it is used as an image (`<img>`, Markdown, most office programs).
Texts rendered as paths are not checked. Generic families are resolved by
the viewer: on Windows browsers `monospace` is Consolas, not Courier, so
prefer explicit families like `Courier New, monospace`.

With `fit: true` in a text, the viewer is forced to render each line with
the computed width (`textLength`): the layout stays intact with any font,
the glyphs are slightly stretched or compressed if another font is used.
This works in all viewers, also for SVGs used as images.

The example [fonts](examples/fonts.svg) uses the fonts of the operating
system (`systemFonts`): its picture depends on the machine. With fonts of
the description only (files and `fontDirs`) the picture is the same
everywhere, also in the browser:

<p align="center"><img src="examples/gofonts.png" alt="gofonts"></p>

```yaml
{{include}{../examples/gofonts.yaml}}
```


{{pic-like-format}}
## PIC like format

Besides YAML, descriptions can be written in a compact PIC like text
format (files with the extension `.pic`, or `-input pic`). It is translated
into the YAML representation and supports all features. Attributes are
`key: value` with expressions as values without `${...}` (`fill:
lighten(c, 20%)`), quoted strings are texts (`stroke: "1 dashed gray"`),
and points are written with a comma (`at (k * 50, 0)`):

```
style node: fill: {gradient: [lightsteelblue, white]} shadow

a: rect "Start" 100x50 style node corners: {size: 10, round}
b: diamond "Check?" with .w at a.e + (60,0) fill: {color: gold, opacity: 0.6}
arrow from a.* to b.*
```

See [pkg/frontends/pic/README.md](pkg/frontends/pic/README.md) for the syntax. The showcase
above and the components example are also written in this format by hand
([showcase.pic](examples/pic/showcase.pic),
[components.pic](examples/pic/components.pic)); they render the same picture
as their YAML version (checked by `make check`). `-format pic` converts a
YAML description into this format, `-format yaml` back (in Go
`pic.FromYAML`, `pic.YAML`). All examples of this README are also given in
this format: see the [list of the PIC examples]({{pic-example}}).

{{go-api}}
## Go API

How to use the generator as a Go library (rendering and converting
descriptions in all formats, the backends and their options, composing
descriptions in Go) is described in [pkg/README.md](pkg/README.md).

Package [pkg/frontends/composer](pkg/frontends/composer/README.md) composes descriptions in Go,
with a Go type for every element type and structured value, and typed
expressions and points. The composed description is rendered with the
standard functions:

```go
d := composer.New().Background("white").Margin(20)
a := d.Box("a").Size(100, 50).Text("Start").Fill("gold").Shadow()
b := d.Diamond("b").With("w").At(a.Anchor("e").Offset(60, 0)).Text("Check?")
d.Connect(a.Clip(), b.Clip()).Text("go")
svg, err := d.Render()
```

Package [pkg/library](pkg/library/library.go) offers the components of the
library as Go functions: per component a function adding an
instance (and including the library by name: rendering needs the
standard library, see `PICTURE_STDLIB` or `spec.LibraryDirs`), a constructor for instances in
groups and components, and a setter per parameter. They are generated from
[lib](lib) by [hack/lib2go](hack/lib2go/main.go) (`go generate`).

{{go-components}}
### Descriptions as Go components

The output format `go` translates a description into a Go component that
can be composed further, like the components of the library:

```
picture -o diagrams/pipeline.go pipeline.yaml   # package diagrams, component pipeline
picture -format go -O package=shapes -O name=flow -o - pipeline.pic
```

The elements of the description become the elements of the component;
its global variables (`vars`) become parameters with their values as
defaults, styles, classes, types, `restyle`, `gap` and `flow` those of the
component. Includes, components and fonts stay part of the document,
`background` and `margin` are dropped (`defaults` are not possible: use
styles). The first line of the leading comment is the description of the
component.

| option | meaning |
|--------|---------|
| `package` | the package of the Go code (default: the name of the directory of the output file) |
| `name` | the name of the component, for a description of components the name of the function defining them (default: the name of the output file, else of the input file) |
| `outline` | the element whose outline is the outline of the instances |

The generated file offers (for the component `pipeline`):

- `DefinePipeline(d)` defines the component (and what it needs, like
  includes) in the document `d`, once;
- `Pipeline(d, name...)` adds an instance to `d`, `NewPipeline(d, name...)`
  returns one for groups and components (`Append`);
- `*PipelineInstance` has a setter per parameter (`Color`, `Last`) and all
  methods of instances (`At`, `With`, `Rotate`, ...).

```go
d := composer.New()
diagrams.Pipeline(d, "p1")
diagrams.Pipeline(d, "p2").Color("gold").Last("deploy").At(d.Pt("p1.s + (0;-40)")).With("n")
```

A description without elements that only defines components (like an
entry of the library) becomes a set of Go components: `Define<Name>(d)`
(`name`: default the name of the file) defines all of them and the other
definitions of the description (styles, types, includes, ...) in `d`, once,
and every component gets its instance type, its functions and a setter
per parameter (documented by the description of the parameter):

```
picture -o shapes/heart.go lib/std/heart/heart.yaml   # shapes.Heart(d).Label("Go")
```

Instances of library components are written as generic instances (with
the include of the entry): rendering needs the library.

```go
d := composer.New()
look := d.Style("backup").Fill(composer.Fill().Gradient(composer.Gradient("gold", "white")))
library.Cloud(d, "net").Label("Internet").Left(0.5).Peak("70%")
library.Cloud(d, "sat").Label("Backup").Look(look).At(d.Pt("net + (0;140)"))
```

All examples are also given as Go programs next to their YAML description
(see the [list of the Go examples]({{composer-examples}})), generated by
[hack/yaml2go](hack/yaml2go/main.go); `make test` checks that they render
the same SVG files, as do the descriptions after the conversion into the
PIC like format and back (`d.PIC()` returns the PIC like format of a composed
description). The test
([internal/descriptions](internal/descriptions/descriptions_test.go)) takes the
descriptions from the directories; the Go programs register themselves under
the name of their file (`table.yaml`: `Table`).

{{versions}}
## Versions

There are two kinds of versions: the *format version* of a description
says how picture understands the language, the *version of a library*
says what its components do. Both are written with a leading `v`
(`v1.2`, `v1.2.3`), so YAML always reads them as texts (`v1.10` stays
different from `v1.1`).

{{format-version}}
### Format version

The field `formatVersion` of a description (YAML, JSON and PIC alike,
see [Document]({{document}})) gives the format version in two levels:
`vMAJOR.MINOR` (currently `v1.0`). A newer major version than the
program reads is an error, also in included descriptions.

> **Planned.** The following rules apply from the first official release
> of picture: until then there is only `v1`.

| change | version | meaning |
|--------|---------|---------|
| additional features (new fields, element types, values, functions, anchors, units) | minor: `v1.2` → `v1.3` | a description of `v1.2` is read by programs reading `v1.3`; one of `v1.3` is not necessarily read by those reading `v1.2` |
| incompatible changes: something removed, renamed, or **a changed meaning** of something existing, even without new syntax (for example the computation with `%`) | major: `v1.3` → `v2.0` | a description of `v1` cannot be read as `v2` directly: picture converts it |

- **Older majors:** picture keeps converters between consecutive major
  versions (`v1` → `v2` → `v3`), applied one after the other, so
  descriptions of all older formats stay readable. Older programs cannot
  read newer majors.
- **Newer minors:** a description of a newer minor version than the
  program knows is read as far as possible; the first feature the
  program does not know is an error naming the version it needs
  (`bend: needs format v1.3, this program reads up to v1.2`).
- **No version:** a description without `version` is read as `v1.0`.
- **Includes:** every included description has its own format version
  and is converted on its own; a picture may mix them.
- **Writing:** conversions (`-format yaml`, `-format pic`, the Go
  backend) and the editors write the current format version.
- **Documentation:** the documentation and the help give the version a
  feature exists since (`since v1.3`).

{{versions-of-libraries}}
### Versions of libraries

A library has its own version (`version` beside its `name`, see
[Libraries and search roots]({{libraries-and-search-roots}})), independent
of the format version:
a component may get a parameter or change a default (and so change the
pictures) without any change of the language. It follows the rules of
semantic versioning in three levels, `vMAJOR.MINOR.PATCH`: major for
incompatible changes (a parameter removed or changed in meaning, other
pictures with the same parameters), minor for additions (new
parameters, anchors, classes), patch for fixes.

picture does not interpret these versions (it neither converts nor
checks libraries), it only uses them to choose one: an include may give
the accepted versions as a range, picture takes the newest available
version in it over all search roots. As every include has its own label,
several versions of a library can be used side by side.

```yaml
include:
  - {name: clip, ref: std/paperclip, version: "^v1.2"}   # v1.2.0 up to below v2.0.0
  - std/cloud@~v1.4.1                                     # v1.4.1 up to below v1.5.0
  - old: std/note@v1.0.3                                  # exactly this version, as old:note
  - std/note                                              # the newest version, as note:note
  - std/database                                          # the newest version
```

The ranges are those of [Masterminds/semver](https://github.com/Masterminds/semver#checking-version-constraints)
(the library used for them):

| range | accepted versions |
|-------|-------------------|
| `^v1.2` | `v1.2.0` up to below `v2.0.0` |
| `~v1.4.1` | `v1.4.1` up to below `v1.5.0` |
| `v1.2.x`, `v1.x` | any patch, any minor |
| `>= v1.2, < v1.5` | both conditions (`,` is *and*) |
| `^v1.2 \|\| ^v2.1` | one of them (*or*) |
| `v1.2 - v1.4.5` | from `v1.2.0` to `v1.4.5` |
| `v1.0.3` | exactly this version |

Without a range the newest available version is used, so a picture may
change when a new version of a library appears; a picture that must stay
the same gives an exact version. All libraries of the standard library
have the version `v1.0.0` for now.

> **Planned.** The standard library is versioned in the repository of
> picture: older versions of its libraries are available from its
> history. Includes will also accept repositories (`git://`, like Go
> modules) as search roots: the versions are the tags (`v1.2.0`, or tags
> of a library `lib/std/cloud/v1.2.0`).

{{error-messages}}
## Error messages

Errors are reported with the position in the description (file, line and
column of the field), followed by their context from the inside out, like
a call stack:

```
picture.yaml:8:38: element "g.c1.body.x": at: unknown element "head"
    in group "g.c1.body" (picture.yaml:6:9)
    in component "card" (picture.yaml:2:3)
    instantiated by element "g.c1" (picture.yaml:12:9)
    in group "g" (picture.yaml:10:5)
```

| context | meaning |
|---------|---------|
| `needed by element "d1" for at` | the failing element was needed to place another element (`at`, `around`, `from`, `to`, `via` or the flow placement); the chain shows the order of the dependencies, also for cyclic dependencies |
| `in repeat i=2` | the element was generated by a [repeat]({{repeat-and-conditions}}) in this iteration |
| `in group "g"` | the element is part of a group |
| `in component "card"`, `instantiated by element "g.c1"` | the element is part of a component; the position of the component and of the instance |

Elements are named by their path; elements without name by their index
(`g.#2`). Errors of `${...}` expressions name the field and the
expression: `width: "${title * 2}": *: "A" is no number`.
Invalid values name the field path: `stroke: width: invalid value "x" (a
number expected)`.

{{development}}
## Development

```
make                                  # build, test and generate (the targets below call go)
make build | test | vet | generate | check

go build -o bin/ ./cmd/picture      # build the command line tool
go test ./...                         # run the tests (Ginkgo/Gomega suites)
go tool ginkgo -r                     # the same with the Ginkgo runner
go vet -composites=false ./...
go generate ./...                     # render the examples and the logo (SVG, PNG), generate the Go programs of the examples and README.md
go run ./hack/generate -force         # convert all SVGs to PNG again (-scale f, -nopng)
go tool mdref docsrc                  # check the references in docsrc
```

`go generate` runs [hack/generate](hack/generate/main.go), which renders
all examples (`examples/**/*.yaml`) and the logo to SVG and converts
them to PNG with a headless Chrome or Chromium (see the environment
variable `CHROME`, the scale factor of the PNGs can be set with
`PNG_SCALE`). SVGs are only written if they change, PNGs only if they are
missing or older than their SVG.

`README.md` is generated by [mdref](https://github.com/mandelsoft/mdref) from
`docsrc/README.md`: the example sources and pictures are included from
`examples`, so the documentation always shows the actual examples. Edit
`docsrc/README.md` and run `go generate ./...`.

Sections and other places are referenced by explicit anchors of mdref
(stable against changes of the headings): a line <code>{{name}&rcub;</code> before a
heading is its anchor, links refer to it by <code>[text]({{name}&rcub;)</code>. A line
<code>{{name}&rcub;</code> elsewhere is an anchor of the text after it (for example of a
table): the rows of tables after it get this anchor in the help (see
[Help and browser]({{help-and-browser}})). New headings need an anchor
(`go generate` warns about headings without one).

The packages:

| package | content |
|---------|---------|
| [pkg/spec](pkg/spec) | the model of a description and its YAML parsing |
| [pkg/svgpath](pkg/svgpath) | SVG images as paths (images with `vector: true`) |
| [pkg/renderer](pkg/renderer) | layout and rendering of a description to SVG |
| [pkg/frontends](pkg/frontends/frontends.go) | the registry of the frontends (description formats): parsing, translation to YAML and back, conversion |
| [pkg/frontends/yaml](pkg/frontends/yaml) | the YAML format: parsing, encoding, rendering |
| [pkg/frontends/pic](pkg/frontends/pic/README.md) | the PIC like format: translation to YAML and back |
| [pkg/frontends/pptx](pkg/frontends/pptx/pptx.go) | the PowerPoint frontend: translation of slides into descriptions |
| [pkg/frontends/composer](pkg/frontends/composer/README.md) | composing descriptions in Go |
| [pkg/library](pkg/library/library.go) | the components of the library as Go functions (generated by hack/lib2go) |
| [pkg/backends](pkg/backends/backends.go) | the registry of the backends (output formats) and their options |
| [pkg/backends/svg](pkg/backends/svg/svg.go) | the SVG backend (package renderer) |
| [pkg/backends/raster](pkg/backends/raster) | the PNG and JPEG backends: the SVG converted by a headless browser |
| [pkg/backends/pptx](pkg/backends/pptx/pptx.go) | the PowerPoint backend: a new presentation, or a slide of a presentation replaced; the picture as SVG or as PowerPoint shapes |
| [pkg/registry](pkg/registry) | generic registries: of named entries and of formats (by name or file extension) |
| [pkg/expr](pkg/expr), [pkg/geom](pkg/geom), [pkg/color](pkg/color), [pkg/font](pkg/font) | expressions, geometry, colors, font metrics |
| [internal/ooxml](internal/ooxml) | reading and writing Office Open XML packages: parts, relationships, slides, placeholders |
| [pkg/renderer](pkg/renderer/scene.go) (Layout) | the laid out scene: shapes, lines and texts in canvas coordinates, used by the PowerPoint shapes |
| [internal/descriptions](internal/descriptions) | registry of the generated Go programs of the examples and the test of all examples, their Go programs and the conversions |

{{license}}
## License

picture is licensed under the [Apache License 2.0](LICENSE).

Third party content: the flags of
[flag-icons](https://github.com/lipis/flag-icons) (version 7.10.0, by
Panayiotis Lipiridis, MIT license, see [lib/std/flags/svg/LICENSE](lib/std/flags/svg/LICENSE)):
the SVG files in [lib/std/flags/svg](lib/std/flags/svg), drawn by the component
`icon` of [flags](lib/std/flags/README.md).

{{libraries}}
## Libraries

The components of the standard library (see [Include and library]({{include-and-library}})
for including them and the overview table there). Each is included by
its name, for example `include: [std/cloud]`; the pictures show the variants
of their parameters and their anchors.

{{library-cloud}}
### Library: `cloud`

{{include}{lib/std/cloud/README.md}{doc}}

<p align="center"><img src="examples/lib/cloud.png" alt="cloud"></p>

```yaml
{{include}{../examples/lib/cloud.yaml}}
```

The classic cloud with a fill, with shadow and glow of the look (the
creases get no shadow and glow of their own) and of the whole instance,
below projected onto a cylinder:

<p align="center"><img src="examples/lib/cloudlooks.png" alt="cloud looks"></p>

```yaml
{{include}{../examples/lib/cloudlooks.yaml}}
```

The anchors of the shapes: the compass anchors on the outline (red) and
`lobe1`, `lobe2`, ... the outermost points of the lobes, clockwise starting
with the top one (blue: 5 for `puffs`, 7 for `round`, 3 for `flat`, 11 for `classic`):

<p align="center"><img src="examples/lib/cloudanchors.png" alt="cloud anchors"></p>

```yaml
{{include}{../examples/lib/cloudanchors.yaml}}
```

{{library-database}}
### Library: `database`

{{include}{lib/std/database/README.md}{doc}}

<p align="center"><img src="examples/lib/database.png" alt="database"></p>

```yaml
{{include}{../examples/lib/database.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="examples/lib/databaseanchors.png" alt="database anchors"></p>

```yaml
{{include}{../examples/lib/databaseanchors.yaml}}
```

{{library-document}}
### Library: `document`

{{include}{lib/std/document/README.md}{doc}}

<p align="center"><img src="examples/lib/document.png" alt="document"></p>

```yaml
{{include}{../examples/lib/document.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="examples/lib/documentanchors.png" alt="document anchors"></p>

```yaml
{{include}{../examples/lib/documentanchors.yaml}}
```

{{library-note}}
### Library: `note`

{{include}{lib/std/note/README.md}{doc}}

<p align="center"><img src="examples/lib/note.png" alt="note"></p>

```yaml
{{include}{../examples/lib/note.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="examples/lib/noteanchors.png" alt="note anchors"></p>

```yaml
{{include}{../examples/lib/noteanchors.yaml}}
```

{{library-callout}}
### Library: `callout`

{{include}{lib/std/callout/README.md}{doc}}

<p align="center"><img src="examples/lib/callout.png" alt="callout"></p>

```yaml
{{include}{../examples/lib/callout.yaml}}
```

The anchors of a bubble and of an actor: the anchors of a callout are
those of its bubble (the compass anchors on the outline without the tail,
`c` its center), besides `tip`, the point of the tail. Below an own
component with the named anchors `hook` and `foot` (left) and a bubble with
it as body (right): it offers the same anchors, besides `tip`.

<p align="center"><img src="examples/lib/calloutanchors.png" alt="callout anchors"></p>

```yaml
{{include}{../examples/lib/calloutanchors.yaml}}
```

An own component as bubble: left the component itself, right as speech
bubble and as thought bubble. Its outline is joined with the tail, the
star and the text are drawn above it.

<p align="center"><img src="examples/lib/calloutbody.png" alt="callout with an own component"></p>

```yaml
{{include}{../examples/lib/calloutbody.yaml}}
```

{{library-scroll}}
### Library: `scroll`

{{include}{lib/std/scroll/README.md}{doc}}

<p align="center"><img src="examples/lib/scroll.png" alt="scroll"></p>

```yaml
{{include}{../examples/lib/scroll.yaml}}
```

The anchors of a vertical and a horizontal scroll: the compass anchors on
the outline of sheet and rolls (red), `roll1` and `roll2` the middles of the
rolls (blue), `area.nw` ... the corners of the visible part of the sheet
between the rolls (green):

<p align="center"><img src="examples/lib/scrollanchors.png" alt="scroll anchors"></p>

```yaml
{{include}{../examples/lib/scrollanchors.yaml}}
```

{{library-seal}}
### Library: `seal`

{{include}{lib/std/seal/README.md}{doc}}

<p align="center"><img src="examples/lib/seal.png" alt="seal"></p>

```yaml
{{include}{../examples/lib/seal.yaml}}
```

The anchors of an instance: the compass anchors on the outline (the wax)
and `c` (red), the ends of the tails of the ribbon `tail1` (left) and
`tail2` (right, blue):

<p align="center"><img src="examples/lib/sealanchors.png" alt="seal anchors"></p>

```yaml
{{include}{../examples/lib/sealanchors.yaml}}
```

{{library-paperclip}}
### Library: `paperclip`

{{include}{lib/std/paperclip/README.md}{doc}}

<p align="center"><img src="examples/lib/paperclip.png" alt="paperclip"></p>

```yaml
{{include}{../examples/lib/paperclip.yaml}}
```

The anchors of an instance: the compass anchors on the outline (the frame
of the clip) and `c` (red), `clamp` where the clip passes the edge, `end`
the outer end (the bend) `tip` the tip of the outer loop and `innerTip` the tip of the inner loop
(hidden behind the element, blue):

<p align="center"><img src="examples/lib/paperclipanchors.png" alt="paperclip anchors"></p>

```yaml
{{include}{../examples/lib/paperclipanchors.yaml}}
```

{{library-actor}}
### Library: `actor`

{{include}{lib/std/actor/README.md}{doc}}

<p align="center"><img src="examples/lib/actor.png" alt="actor"></p>

```yaml
{{include}{../examples/lib/actor.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red), the parts `head` and `body` (blue):

<p align="center"><img src="examples/lib/actoranchors.png" alt="actor anchors"></p>

```yaml
{{include}{../examples/lib/actoranchors.yaml}}
```

{{library-chevron}}
### Library: `chevron`

{{include}{lib/std/chevron/README.md}{doc}}

<p align="center"><img src="examples/lib/chevron.png" alt="chevron"></p>

```yaml
{{include}{../examples/lib/chevron.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="examples/lib/chevronanchors.png" alt="chevron anchors"></p>

```yaml
{{include}{../examples/lib/chevronanchors.yaml}}
```

{{library-heart}}
### Library: `heart`

{{include}{lib/std/heart/README.md}{doc}}

<p align="center"><img src="examples/lib/heart.png" alt="heart"></p>

```yaml
{{include}{../examples/lib/heart.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="examples/lib/heartanchors.png" alt="heart anchors"></p>

```yaml
{{include}{../examples/lib/heartanchors.yaml}}
```

{{library-prohibition}}
### Library: `prohibition`

{{include}{lib/std/prohibition/README.md}{doc}}

<p align="center"><img src="examples/lib/prohibition.png" alt="prohibition"></p>

```yaml
{{include}{../examples/lib/prohibition.yaml}}
```

{{library-bulb}}
### Library: `bulb`

{{include}{lib/std/bulb/README.md}{doc}}

<p align="center"><img src="examples/lib/bulb.png" alt="bulb"></p>

```yaml
{{include}{../examples/lib/bulb.yaml}}
```

The anchors of an instance: the compass anchors on the outline of the glass
and `c` (red), `light` and `base` (blue):

<p align="center"><img src="examples/lib/bulbanchors.png" alt="bulb anchors"></p>

```yaml
{{include}{../examples/lib/bulbanchors.yaml}}
```

{{library-magnifier}}
### Library: `magnifier`

{{include}{lib/std/magnifier/README.md}{doc}}

<p align="center"><img src="examples/lib/magnifier.png" alt="magnifier"></p>

```yaml
{{include}{../examples/lib/magnifier.yaml}}
```

The anchors of an instance: the compass anchors on the outline of the lens
and `c` (red), `lens` and `grip` (blue):

<p align="center"><img src="examples/lib/magnifieranchors.png" alt="magnifier anchors"></p>

```yaml
{{include}{../examples/lib/magnifieranchors.yaml}}
```

{{library-globe}}
### Library: `globe`

{{include}{lib/std/globe/README.md}{doc}}

<p align="center"><img src="examples/lib/globe.png" alt="globe"></p>

```yaml
{{include}{../examples/lib/globe.yaml}}
```

A `focus` chooses the view that shows a country best (with
`showCountry: true` also its projected outline) or a place given by
geographic coordinates (a point with a label); the anchor `focus`:

<p align="center"><img src="examples/lib/globefocus.png" alt="globe focus"></p>

```yaml
{{include}{../examples/lib/globefocus.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red), the middles of the continents (blue), some countries (orange):

<p align="center"><img src="examples/lib/globeanchors.png" alt="globe anchors"></p>

```yaml
{{include}{../examples/lib/globeanchors.yaml}}
```

{{library-countries}}
### Library: `countries`

{{include}{lib/std/countries/README.md}{doc}}

<p align="center"><img src="examples/lib/countries.png" alt="countries"></p>

A country projected onto a globe (and places at geographic coordinates on
it) is drawn by the library [`globe`](#library-globe) with `focus` and
`showCountry`; it brings its own projected outlines of the countries.

```yaml
{{include}{../examples/lib/countries.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red), `label`, a point inside the country, and `capital` (blue):

<p align="center"><img src="examples/lib/countriesanchors.png" alt="countries anchors"></p>

```yaml
{{include}{../examples/lib/countriesanchors.yaml}}
```

{{library-hierarchy}}
### Library: `hierarchy`

{{include}{lib/std/hierarchy/README.md}{doc}}

<p align="center"><img src="examples/lib/hierarchy.png" alt="hierarchy"></p>

```yaml
{{include}{../examples/lib/hierarchy.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red), the node `n` and the children `c0`, `c1`, … (of subtrees: `c0.n`) (blue):

<p align="center"><img src="examples/lib/hierarchyanchors.png" alt="hierarchy anchors"></p>

```yaml
{{include}{../examples/lib/hierarchyanchors.yaml}}
```

{{library-flag}}
### Library: `flag`

{{include}{lib/std/flag/README.md}{doc}}

<p align="center"><img src="examples/lib/flag.png" alt="flag"></p>

```yaml
{{include}{../examples/lib/flag.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red), the parts `pole`, `knob` and `cloth` (blue):

<p align="center"><img src="examples/lib/flaganchors.png" alt="flag anchors"></p>

```yaml
{{include}{../examples/lib/flaganchors.yaml}}
```

{{library-flags}}
### Library: `flags`

{{include}{lib/std/flags/README.md}{doc}}

<p align="center"><img src="examples/lib/flags.png" alt="flags"></p>

```yaml
{{include}{../examples/lib/flags.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="examples/lib/flagsanchors.png" alt="flags anchors"></p>

```yaml
{{include}{../examples/lib/flagsanchors.yaml}}
```

The national flags of the library ([all names](lib/std/flags/README.md#national-flags)):

<p align="center"><img src="examples/lib/nationalflags.png" alt="nationalflags"></p>

The detailed flags of [flag-icons](https://github.com/lipis/flag-icons) (component `icon`, the SVG files drawn as paths, they can wave; MIT license, see [License](lib/std/flags/README.md#license)):

<p align="center"><img src="examples/lib/flagicons.png" alt="flagicons"></p>

{{library-k8s}}
### Library: `k8s`

{{include}{lib/std/k8s/README.md}{doc}}

<p align="center"><img src="examples/lib/k8s.png" alt="k8s"></p>

```yaml
{{include}{../examples/lib/k8s.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="examples/lib/k8sanchors.png" alt="k8s anchors"></p>

```yaml
{{include}{../examples/lib/k8sanchors.yaml}}
```

{{library-puzzle}}
### Library: `puzzle`

{{include}{lib/std/puzzle/README.md}{doc}}

<p align="center"><img src="examples/lib/puzzle.png" alt="puzzle"></p>

```yaml
{{include}{../examples/lib/puzzle.yaml}}
```

The anchors of a piece: on the rectangle of the grid (red), of the
connectors (green, blue), neighbours joined by them:

<p align="center"><img src="examples/lib/puzzleanchors.png" alt="puzzle anchors"></p>

```yaml
{{include}{../examples/lib/puzzleanchors.yaml}}
```

{{library-pictureicon}}
### Library: `pictureicon`

{{include}{lib/std/pictureicon/README.md}{doc}}

<p align="center"><img src="examples/lib/pictureicon.png" alt="pictureicon"></p>

```yaml
{{include}{../examples/lib/pictureicon.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red), the shapes `tr`, `ci` and `sq` (blue):

<p align="center"><img src="examples/lib/pictureiconanchors.png" alt="pictureicon anchors"></p>

```yaml
{{include}{../examples/lib/pictureiconanchors.yaml}}
```
