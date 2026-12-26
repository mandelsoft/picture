<img src="logo/logo.svg" alt="picture" width="360">

# picture

**[▶ Try it in the playground](https://mandelsoft.github.io/picture/editor.html)**:
edit a description and see the picture while typing, with help and
documentation beside it, or browse the
[examples](https://mandelsoft.github.io/picture/index.html), all in the
browser.

> This project is developed and maintained with
> [Claude Code](https://claude.com/claude-code), Anthropic's AI coding
> assistant.

<!-- toc -->
  - [Help and browser]({{help-and-browser}})
- [Example]({{example}})
- [Coordinates]({{coordinates}})
- [Document]({{document}})
- [Elements]({{elements}})
  - [Placement]({{placement}})
  - [Captions]({{captions}})
  - [Enclosing other elements]({{enclosing-other-elements}})
  - [Drawing order]({{drawing-order}})
- [Element types]({{element-types}})
  - [Rectangle]({{rectangle}})
  - [Square]({{square}})
  - [Circle]({{circle}})
  - [Ellipse]({{ellipse}})
  - [Triangle]({{triangle}})
  - [Diamond]({{diamond}})
  - [Polygon]({{polygon}})
  - [Star]({{star}})
  - [Path]({{path}})
  - [Image]({{image}})
  - [Smooth outlines]({{smooth-outlines}})
  - [Sectors]({{sectors}})
  - [Text element]({{text-element}})
  - [Point]({{point}})
  - [Line]({{line}})
  - [Arrow]({{arrow}})
    - [Hotspot and clipping]({{hotspot-and-clipping}})
    - [Connectors]({{connectors}})
    - [Block arrows]({{block-arrows}})
    - [Loops]({{loops}})
    - [Lanes]({{lanes}})
  - [Align]({{align}})
  - [Table]({{table}})
  - [Tree]({{tree}})
  - [Graph]({{graph}})
    - [Groups of nodes]({{groups-of-nodes}})
    - [Nested groups]({{nested-groups}})
    - [Closed groups]({{closed-groups}})
  - [Group]({{group}})
    - [Upright elements]({{upright-elements}})
    - [Resizable elements]({{resizable-elements}})
  - [Components]({{components}})
    - [Typed parameters]({{typed-parameters}})
    - [Element references]({{element-references}})
    - [Exports]({{exports}})
    - [Measuring elements]({{measuring-elements}})
    - [Recursion]({{recursion}})
  - [Include and library]({{include-and-library}})
    - [Library: cloud]({{library-cloud}})
    - [Library: database]({{library-database}})
    - [Library: document]({{library-document}})
    - [Library: note]({{library-note}})
    - [Library: callout]({{library-callout}})
    - [Library: actor]({{library-actor}})
    - [Library: chevron]({{library-chevron}})
    - [Library: heart]({{library-heart}})
    - [Library: hierarchy]({{library-hierarchy}})
- [Points]({{points}})
  - [Anchors of rotated elements]({{anchors-of-rotated-elements}})
- [Corners]({{corners}})
- [Stroke]({{stroke}})
- [Fill]({{fill}})
- [Colors]({{colors}})
- [Shadow and opacity]({{shadow-and-opacity}})
- [Text]({{text}})
  - [Elements as labels]({{elements-as-labels}})
  - [Formatted texts]({{formatted-texts}})
  - [Texts of lines]({{texts-of-lines}})
- [Fonts]({{fonts}})
- [Variables and expressions]({{variables-and-expressions}})
  - [Variables]({{variables}})
  - [Expressions]({{expressions}})
  - [Built-in functions]({{built-in-functions}})
    - [Colors]({{color-functions}})
    - [Functions]({{functions}})
  - [User defined functions]({{user-defined-functions}})
  - [Repeat and conditions]({{repeat-and-conditions}})
- [Styles]({{styles}})
  - [Style scopes]({{style-scopes}})
    - [Static and dynamic scope of components]({{static-and-dynamic-scope-of-components}})
- [PIC like format]({{pic-like-format}})
- [Go API]({{go-api}})
- [Error messages]({{error-messages}})
- [Development]({{development}})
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
picture --help elements                    # help: element types, fields, functions, values
picture --help rect                        # an element type with an example
picture --help element/corners             # a field of a type
```

The output format is a backend (`-format svg|png|jpeg`, or the extension
of the output file), or a description format (`-format yaml|pic|json|pptx`) to convert
the description (`pptx` is the backend; it converts with option `shapes`); the input format (`-input yaml|pic|json|pptx`) is taken from the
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

By default the picture is embedded as SVG (with a PNG for viewers before
PowerPoint 2016, rendered if a browser is available): it stays a vector
graphic, but it is one picture. With `shapes` it is drawn with PowerPoint
shapes in one group: rectangles, ellipses and free forms with their texts,
connectors with PowerPoint line ends (other line ends as free forms),
colors, gradients, patterns, dashes and shadows. A picture with the size of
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
their type; triangles, polygons, stars, block arrows, flow chart symbols
and other presets become polygons with the outline of PowerPoint, free forms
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

![showcase](examples/showcase.png)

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
[playground](https://mandelsoft.github.io/picture/editor.html) on GitHub Pages. The pages work as files (`file://`). Included descriptions
are taken from the built-in library or loaded by URLs (`include:
[lib/cloud.yaml]`, relative to the page; the library is copied to
`gen/web/lib`), see [web/README.md](web/README.md).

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

{{document}}
## Document

| field        | meaning                                                                   |
|--------------|---------------------------------------------------------------------------|
| `width`, `height` | fixed canvas (origin bottom left); default: bounding box of all elements |
| `margin`     | margin around the bounding box (default 10)                               |
| `background` | canvas color                                                              |
| `flow`       | `right` (default), `left`, `up`, `down`: placement of elements without `at` |
| `gap`        | distance between elements placed by flow (default 0)                      |
| `defaults`   | element settings for all shapes and lines (text elements take only `text`) |
| `styles`     | named element settings, see [Styles]({{styles}})                             |
| `components` | parameterized graphics, see [Components]({{components}})         |
| `fonts`, `systemFonts`, `fontDirs`, `fontCheck` | font files, font lookup and check, see [Fonts]({{fonts}}) |
| `include`    | descriptions whose definitions are used, see [Include and library]({{include-and-library}}) |
| `vars`, `functions` | variables and functions for `${...}` expressions, see [Variables and expressions]({{variables-and-expressions}}) |
| `styleScope` | default style scope of components: `static` (default) or `dynamic`, see [Style scopes]({{static-and-dynamic-scope-of-components}}) |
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
| `diamond` (`rhombus`) | [diamond]({{diamond}}) |
| `polygon` (`ngon`), `pentagon`, `hexagon`, `octagon` | [regular or arbitrary polygon]({{polygon}}) |
| `star` | [star]({{star}}) |
| `path` | [free outline of lines, arcs and curves]({{path}}) |
| `image` (`picture`) | [image (PNG, JPEG, GIF, SVG)]({{image}}) |
| `text` | [text box]({{text-element}}) |
| `point` (`coordinate`) | [invisible point]({{point}}) to position other elements |
| `line` (`connector`) | [line]({{line}}) |
| `arrow` | [line with an arrow head]({{arrow}}) |
| `group` | [group of elements]({{group}}) |
| `align` | [aligned and distributed elements]({{align}}) |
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
| `style` | style name or list of style names, see [Styles]({{styles}}) |
| `at`, `anchor` | position: the `anchor` of the element is put onto the point `at`, see [Placement]({{placement}}) |
| `rotate` | rotation in degrees (counterclockwise) around the center |
| `upright` | keep the orientation relative to the canvas when enclosing groups or instances are rotated, see [Upright elements]({{upright-elements}}) |
| `resizable` | scale with enclosing groups or instances (default: false for texts, true for others), see [Resizable elements]({{resizable-elements}}) |
| `compass` | orientation of the compass anchors of a rotated element: `rotated` (default) or `fixed`, see [Anchors of rotated elements]({{anchors-of-rotated-elements}}) |
| `scale` | scale factor (also scales strokes and texts) |
| `around`, `gap`, `minWidth`, `minHeight`, `minSize` | enclose other elements (with a minimal size), see [Enclosing other elements]({{enclosing-other-elements}}) |
| `stroke`, `fill` | outline and filling, see [Stroke]({{stroke}}) and [Fill]({{fill}}) |
| `corners` | cut or rounded corners, see [Corners]({{corners}}) |
| `shadow`, `opacity` | see [Shadow and opacity]({{shadow-and-opacity}}) |
| `text` | label, see [Text]({{text}}) |
| `caption` | text outside of the element, see [Captions]({{captions}}) |
| `labels` | further texts, see [Text]({{text}}) and [Texts of lines]({{texts-of-lines}}) |
| `styles` | named styles for the element and its nested elements, see [Style scopes]({{style-scopes}}) |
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
  size: 9                           # all text settings, default size 10, color dimgray
```

`orient` turns a caption: `horizontal` (default), `side` (at the left and
right side turned by 90 degrees, reading upwards at the left, downwards at
the right) or `tangent` (along the tangent of the outline at the point in
the direction of the position, for ellipses and circles; texts are never
upside down). The default anchor is the side of the turned text facing
the element.

![caption orient](examples/captionorient.png)

```yaml
{{include}{../examples/captionorient.yaml}}
```

In the PIC like format: [captionorient.pic](examples/captionorient.pic)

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
  note: {type: text, text: {size: 9, color: gray, italic: true}}
  warn: {text: {style: note, color: crimson}}
elements:
  - {type: box, caption: {value: Server, style: note}}
  - {type: box, caption: {value: Legacy, style: warn, bold: true}}
```

{{enclosing-other-elements}}
### Enclosing other elements

`around` positions and sizes an element so that it encloses other elements
(their bounding boxes including labels) or points, with distance `gap`:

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
- Instances are open by default. Instances with `opacity` or `shadow` are
  closed, because these effects apply to the instance as a whole.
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


{{element-types}}
## Element types

Each section shows an example of the element type (taken from
[examples/elements](examples/elements)) and its source. All shapes accept the
[common fields]({{elements}}); shapes with vertices also accept
[corners]({{corners}}). Sizes default to the values given in the tables.

{{rectangle}}
### Rectangle

Type `rect`, also `box` or `rectangle`. The default element type.

| field | meaning | default |
|-------|---------|---------|
| `width`, `height` | size | 80, 50 |
| `size` | `[w, h]` or a single value for both | |

Anchors: `center`, the compass directions (`n`, `ne`, … : edge midpoints and
corners), `@<angle>` (border point in this direction), `v1`…`v4` (vertices
clockwise from the top left: `nw`, `ne`, `se`, `sw`). With cut or rounded
corners the corner anchors are on the cut or arc.

![rect](examples/elements/rect.png)

```yaml
{{include}{../examples/elements/rect.yaml}}
```

In the PIC like format: [elements/rect.pic](examples/elements/rect.pic)

{{square}}
### Square

Type `square`: a rectangle with equal sides.

| field | meaning | default |
|-------|---------|---------|
| `size` or `width` | edge length | 50 |

Anchors and corners as for [rectangles]({{rectangle}}). Relative corner sizes
(`25%`) refer to the edge lengths, so `50%` with rounded corners gives a
quarter circle.

![square](examples/elements/square.png)

```yaml
{{include}{../examples/elements/square.yaml}}
```

In the PIC like format: [elements/square.pic](examples/elements/square.pic)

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

![circle](examples/elements/circle.png)

```yaml
{{include}{../examples/elements/circle.yaml}}
```

In the PIC like format: [elements/circle.pic](examples/elements/circle.pic)

{{ellipse}}
### Ellipse

Type `ellipse`, also `oval`.

| field | meaning | default |
|-------|---------|---------|
| `width`, `height` | axes | 80, 50 |
| `size` | `[w, h]` or a single value for both | |
| `radius` | radius for both axes | |

The compass anchors are the points on the ellipse in direction of the
corresponding point of the bounding box (`ne` lies on the diagonal of the
box). With [`around`]({{enclosing-other-elements}}) an ellipse is scaled so
that it encloses the given elements.

![ellipse](examples/elements/ellipse.png)

```yaml
{{include}{../examples/elements/ellipse.yaml}}
```

In the PIC like format: [elements/ellipse.pic](examples/elements/ellipse.pic)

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

![triangle](examples/elements/triangle.png)

```yaml
{{include}{../examples/elements/triangle.yaml}}
```

In the PIC like format: [elements/triangle.pic](examples/elements/triangle.pic)

{{diamond}}
### Diamond

Type `diamond`, also `rhombus`.

| field | meaning | default |
|-------|---------|---------|
| `width`, `height`, `size` | diagonals | 60, 60 |

Vertices (clockwise): `v1` top, `v2` right, `v3` bottom, `v4` left. The
anchors `n`, `e`, `s`, `w` are the vertices, typical for flow charts.

![diamond](examples/elements/diamond.png)

```yaml
{{include}{../examples/elements/diamond.yaml}}
```

In the PIC like format: [elements/diamond.pic](examples/elements/diamond.pic)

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
*after* for corner sizes).

![polygon](examples/elements/polygon.png)

```yaml
{{include}{../examples/elements/polygon.yaml}}
```

In the PIC like format: [elements/polygon.pic](examples/elements/polygon.pic)

{{star}}
### Star

Type `star`.

| field | meaning | default |
|-------|---------|---------|
| `sides` | number of tips | 5 |
| `inner` | radius of the inner vertices relative to the outer radius | 0.5 |
| `radius`, `width`, `height`, `size` | outer circle or ellipse | 60, 60 |
| `startAngle` | direction of the first tip | 90 (top) |

The vertices alternate between tips and inner vertices (`v1` first tip,
`v2` following inner vertex, …). Corners apply to all vertices, so rounded
corners give a soft star.

![star](examples/elements/star.png)

```yaml
{{include}{../examples/elements/star.yaml}}
```

In the PIC like format: [elements/star.pic](examples/elements/star.pic)

{{path}}
### Path

Type `path`: an arbitrary outline given by SVG path data in `path`, with
the commands `M`, `L`, `H`, `V`, `C`, `S`, `Q`, `T`, `A` and `Z` (absolute,
or relative in lower case). Coordinates are y up, like all coordinates of
the picture; the sweep flag of arcs keeps its meaning on the screen (1:
clockwise). The outline is centered on its bounding box; `width`/`height`
(`size`) scale it. A path is filled if it is closed (`Z`); without `Z` it
is an open path, drawn with `fill: none`.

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

![path](examples/elements/path.png)

```yaml
{{include}{../examples/elements/path.yaml}}
```

In the PIC like format: [elements/path.pic](examples/elements/path.pic)

{{image}}
### Image

Type `image`, also `picture`: a bitmap or SVG image given by `src`, a file
(relative to the description) or a data URI (`data:image/png;base64,...`).
PNG, JPEG, GIF and SVG are possible. Without `width` and `height` the image
has its natural size; with only one of them it keeps its aspect ratio.
`fit` selects how it fills the box: `contain` (default: complete, centered),
`cover` (filling the box, clipped) or `fill` (stretched). Images are
clipped by `corners` and `sector`; `stroke` draws a frame, `fill` the
background, and they rotate, scale and cast shadows like shapes.

![image](examples/elements/image.png)

```yaml
{{include}{../examples/elements/image.yaml}}
```

In the PIC like format: [elements/image.pic](examples/elements/image.pic)

{{smooth-outlines}}
### Smooth outlines

`smooth: true` replaces the outline of a polygonal shape (triangle, diamond,
polygons, stars, `points`) by a closed spline through its vertices
(Catmull-Rom). Corners cannot be combined with it.

![smooth](examples/elements/smooth.png)

```yaml
{{include}{../examples/elements/smooth.yaml}}
```

In the PIC like format: [elements/smooth.pic](examples/elements/smooth.pic)

{{sectors}}
### Sectors

`sector` cuts a sector out of a shape: pie slices, ring segments, rings.

| field | meaning | default |
|-------|---------|---------|
| `from`, `to` | angles in degrees (counterclockwise, 0 is east), the sector runs counterclockwise from `from` to `to` | |
| `center` | anchor of the shape the rays start from (`c`, `sw`, `@30`, …) | the center |
| `inner` | inner radius as fraction of the outer one (ring segments) | 0 |

The border of ellipses and circles is followed exactly, other shapes are
cut along their outline. `from: 0, to: 360` with `inner` gives a ring. The
anchors of the element stay those of the complete shape.

![sector](examples/elements/sector.png)

```yaml
{{include}{../examples/elements/sector.yaml}}
```

In the PIC like format: [elements/sector.pic](examples/elements/sector.pic)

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

![text](examples/elements/text.png)

```yaml
{{include}{../examples/elements/text.yaml}}
```

In the PIC like format: [elements/text.pic](examples/elements/text.pic)

{{point}}
### Point

Type `point`, also `coordinate`: an invisible element without size. Points
name positions used by other elements, for example to compute coordinates
once and use them several times. All anchors of a point are its position.

![point](examples/elements/point.png)

```yaml
{{include}{../examples/elements/point.yaml}}
```

In the PIC like format: [elements/point.pic](examples/elements/point.pic)

{{line}}
### Line

Type `line`, also `connector`. A line is given by points, not by `at`:

| field | meaning |
|-------|---------|
| `from`, `to` | start and end point |
| `via` | list of intermediate points |
| `corners` | cut or rounded corners at the `via` points |
| `arrow` | line end symbols, see [Arrow]({{arrow}}) |
| `stroke` | line style |
| `route` | `straight` (default), `manhattan` (also `orthogonal`): horizontal and vertical segments, `curved` (also `smooth`, `spline`): a spline through the points |
| `gap` | distance of the line ends from their points, for clip mode (`a.*`) from the outlines: one number for both ends or `[start, end]` |
| `lanes`, `laneGap` | parallel lanes, see [Lanes]({{lanes}}) |
| `block` | width of a block arrow: the line is drawn as a filled outline, see [Block arrows]({{block-arrows}}) |
| `bend` | the position of the cross bar of a route over two corners (z and u forms, `manhattan`, or `curved` between anchors): the length of the first segment, a number or a percentage of the distance of the ends (`bend: 25%`, `bend: 70`) |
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

![routes](examples/routes.png)

```yaml
{{include}{../examples/routes.yaml}}
```

In the PIC like format: [routes.pic](examples/routes.pic)

![line](examples/elements/line.png)

```yaml
{{include}{../examples/elements/line.yaml}}
```

In the PIC like format: [elements/line.pic](examples/elements/line.pic)

{{arrow}}
### Arrow

Type `arrow`: a [line]({{line}}) with an arrow head at the end by default.
Every line can get symbols at its start and end with `arrow`:

```yaml
arrow: end             # end, start, both, none (or ->, <-, <->)
arrow: hollow diamond  # shorthand for the end symbol
arrow:
  start: hollow circle           # [fill] type
  end: {type: square, fill: lightblue, color: navy, size: 10, width: 8}
  size: 12                       # defaults for both ends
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

![arrow](examples/elements/arrow.png)

```yaml
{{include}{../examples/elements/arrow.yaml}}
```

In the PIC like format: [elements/arrow.pic](examples/elements/arrow.pic)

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

![lineends](examples/lineends.png)

```yaml
{{include}{../examples/lineends.yaml}}
```

In the PIC like format: [lineends.pic](examples/lineends.pic)

{{connectors}}
#### Connectors

Lines connect elements by referring to their anchors. With clip mode
(`a.*`, see [Points]({{points}})) the line is computed between the centroids
of the elements and ends at their borders; the line end symbols are then
put onto these end points by their hotspots.

Half arrows as connectors: two opposite lines with `half-left` give an
equilibrium arrow, `half-right` puts the barbs inside. A line with
`lanes` is drawn as parallel lanes, see [Lanes]({{lanes}}).

![halfarrows](examples/halfarrows.png)

```yaml
{{include}{../examples/halfarrows.yaml}}
```

In the PIC like format: [halfarrows.pic](examples/halfarrows.pic)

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
arrow has no outline, only its fill. With a style setting `type` and
`block` the block arrow is a connector type of its own (see
[Styles]({{styles}})).

![block arrows](examples/blockarrows.png)

```yaml
{{include}{../examples/blockarrows.yaml}}
```

In the PIC like format: [blockarrows.pic](examples/blockarrows.pic)

The same connectors as normal lines:

![connectors](examples/connectors.png)

```yaml
{{include}{../examples/connectors.yaml}}
```

In the PIC like format: [connectors.pic](examples/connectors.pic)

{{loops}}
#### Loops

Lines connect anchors of elements (`from: a.e, to: b.n`), also anchors of
the same element (with `via` or `route: curved`). A line from an element
to itself in clip mode (`from: a.*, to: a.*`) is a loop: an arc of a
circle around the point of the outline in the direction `loop` (a compass
direction, default `n`), from where it leaves the outline to where it
enters it again (counterclockwise). `loop: {at: ne, size: 14}` also gives
the radius (default half the distance from the center to the outline, 8
to 25). A line from an anchor to the same anchor (`from: a.w, to: a.w`)
is a loop at this side. `center` gives the distance of the center of the
circle from the outline, a number or a percentage of the radius (default
`70%`): `0` is a half circle, larger values give a larger part of a
circle with the ends closer to the position (`loop: {at: w, size: 14,
center: 90%}`). Line ends, `gap` and block arrows work as for other lines.

![loops](examples/loops.png)

```yaml
{{include}{../examples/loops.yaml}}
```

In the PIC like format: [loops.pic](examples/loops.pic)

{{lanes}}
#### Lanes

`lanes` draws a line as a bundle of parallel lines: each lane is a line
of its own (`stroke`, `arrow`, `type`, `style`, ...) on top of the settings
of the line, shifted from the line to its side. The line itself is not
drawn, it keeps its texts and anchors. The ends of every lane are clipped
at the outlines of the elements separately (clip mode `a.*`), so every
lane ends at the border, also for offset elements, circles or ellipses, and
the line end symbols of every lane sit at its end. A typical use is a
style for an equilibrium arrow, used as a type of its own (see
[Styles]({{styles}})): `{type: equilibrium, from: a.*, to: b.*, stroke: crimson}`.
The default distance of the lanes grows with the width of the stroke
(at least 6, 4 times the width).

| field | meaning |
|-------|---------|
| `lanes` | the lanes, listed from the left to the right of the direction of the line (like the ends start and end follow its direction): for a line to the east from top to bottom, for a line to the north from left to right |
| `laneGap` | the distance of the lanes (default 4 times the stroke width, at least `6`); at a lane: its distance to the previous lane |
| `reverse` | at a lane: the lane runs in the opposite direction (its line ends are swapped) |

Lanes are lines: every setting of a line is possible at a lane (except the
points and the route given by the line), also `gap`, the distance of the
line ends from the outlines (given at the line, it applies to all lanes).

Lanes follow the route of the line (`via`, `manhattan`, `curved`); closed
lines have no lanes. In the example above the equilibrium style connects a
box and an ellipse at different heights; a further example:

```yaml
- {from: a.*, to: b.*, route: curved, via: [a.c + (0;-60)], laneGap: 8,
   lanes: [{type: arrow}, {stroke: {dash: dashed}}, {type: arrow, reverse: true}]}
```

Square line ends between offset triangles, a component with typed
parameters for the end points, the clipping and the hotspot:

| variant | result |
|---------|--------|
| `from: a.*, to: b.*` | clipped at the triangles: the squares are centered on the borders, the line ends at the squares |
| `from: a.centroid, to: b.centroid` | not clipped: the squares are centered on the centroids |
| `clip: false` | the line is not clipped at the symbols: it shows through the transparent square up to its center |
| `hotspot: e` | the middle of the east side of the squares (the front side in line direction) is put onto the end point at the triangle: the squares lie on the line outside of the triangles |

![squareends](examples/squareends.png)

```yaml
{{include}{../examples/squareends.yaml}}
```

In the PIC like format: [squareends.pic](examples/squareends.pic)

Upright line ends keep their orientation for every line direction:

![uprightends](examples/uprightends.png)

```yaml
{{include}{../examples/uprightends.yaml}}
```

In the PIC like format: [uprightends.pic](examples/uprightends.pic)

{{align}}
### Align

Type `align`: a group whose elements are aligned and distributed. Every
element has a reference point, its `anchor` (default `cellAnchor`,
default the `centroid`).

| field | meaning | default |
|-------|---------|---------|
| `elements` | the elements | |
| `gap` | distance per axis: a number (both axes), `[x, y]` or `{x: 10}`, `{y: 10}` | no gap |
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

![align](examples/align.png)

```yaml
{{include}{../examples/align.yaml}}
```

In the PIC like format: [align.pic](examples/align.pic)

{{table}}
### Table

Type `table` (the default for elements with `rows`): elements arranged in
rows and columns.

| field | meaning | default |
|-------|---------|---------|
| `rows` | the rows: lists of cells | |
| `gap` | distance between columns and rows: a number, `[x, y]` or `{x: .., y: ..}` | 0 |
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

![table](examples/table.png)

```yaml
{{include}{../examples/table.yaml}}
```

In the PIC like format: [table.pic](examples/table.pic)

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
| `gap` | the horizontal and vertical distance of the nodes (`[x, y]`, default `[20, 40]`, for `right` and `left` `[40, 12]`) |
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

![tree](examples/tree.png)

```yaml
{{include}{../examples/tree.yaml}}
```

In the PIC like format: [tree.pic](examples/tree.pic)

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
  layout.

| field | meaning |
|-------|---------|
| `nodes` | the nodes: elements except lines |
| `edges` | the edges: lines (default type `line`) whose `from` and `to` refer to nodes |
| `edgeLength` | the ideal length of the edges (default `100`) |
| `minLength` | at an edge (or in `edgeDefaults`): the minimal length of the edge, the distance of the outlines of its nodes (joint layout) |
| `edgeDefaults` | the defaults of the edges (`type`, `style`, `stroke`, `arrow`, `route`, ...), overridden by the settings of each edge |
| `avoid` | elements outside of the graph whose areas the free nodes do not overlap, for example elements that fixed nodes refer to |
| `groups` | groups of nodes laid out close together: frame elements (default type `box`, `gap` 10) whose `members` lists the names of their nodes (and groups); the frames are drawn behind the nodes, other free nodes are kept out of them |
| `groupEdges` | `direct` (default) or `split`: edges to nodes of other groups end at the frame of the group, edges from there lead to the nodes (see below) |
| `groupLayout`, `groupDefaults`, `groupLinks` | the layout, the defaults and the links of groups, see [Nested groups]({{nested-groups}}) |
| `collapsed` | the closed groups, see [Closed groups]({{closed-groups}}) |

The layout is deterministic. Nodes are referenced from outside by the
name of the graph: `g.x.n`.

![graph](examples/graph.png)

```yaml
{{include}{../examples/graph.yaml}}
```

In the PIC like format: [graph.pic](examples/graph.pic)

{{groups-of-nodes}}
#### Groups of nodes

The nodes of a graph can be grouped with `groups`: the layout prefers
short distances between the members of a group and longer ones to the
other nodes, the frame of a group is kept free of the other free nodes. A frame with `stroke: none` and
`fill: none` only keeps the nodes together. Frames are named (default
`group_N`) and can be referenced like other elements: `g.group_1.n`.

![graph groups](examples/graphgroups.png)

```yaml
{{include}{../examples/graphgroups.yaml}}
```

In the PIC like format: [graphgroups.pic](examples/graphgroups.pic)

With `groupEdges: split` an edge between nodes of different groups is
split: the edge ends at the frame of the group of its target, an edge
from there leads to the target node. If the source is a member of
another group, its part starts at the frame of that group, an edge from
the source node leads there. Edges with the same source (or source group)
and target group share the edge between them, which takes the settings
(and text) of the first of them; the edges inside of the groups take the
same settings without `via` and texts. Groups without common members are
kept apart by half of `edgeLength`.

![graph split edges](examples/graphsplit.png)

```yaml
{{include}{../examples/graphsplit.yaml}}
```

In the PIC like format: [graphsplit.pic](examples/graphsplit.pic)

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

![graph nested](examples/graphnested.png)

```yaml
{{include}{../examples/graphnested.yaml}}
```

In the PIC like format: [graphnested.pic](examples/graphnested.pic)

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

![graph collapsed](examples/graphcollapsed.png)

```yaml
{{include}{../examples/graphcollapsed.yaml}}
```

In the PIC like format: [graphcollapsed.pic](examples/graphcollapsed.pic)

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
| `flowGap` | distance of elements placed by flow | enclosing gap |
| `group` | ordering context: `open` or `closed` | open, closed with `opacity`/`shadow` |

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
  instances. `origin` is the origin of the group's coordinate system.
- Groups are open ordering contexts, with `opacity` or `shadow` they are
  closed (see [Drawing order]({{drawing-order}})). The flow gap is `flowGap`,
  default the gap of the enclosing context (`gap` is the gap for `around`).
- `rotate` and `scale` of a single element are the short form of a group
  with one element.

![group](examples/elements/group.png)

```yaml
{{include}{../examples/elements/group.yaml}}
```

In the PIC like format: [elements/group.pic](examples/elements/group.pic)

{{upright-elements}}
#### Upright elements

Rotating a group or an instance rotates its elements with it. With
`upright: true` an element keeps its orientation relative to the canvas:
only its position (its center) is rotated with the enclosing elements, for
example a text in a rotated sign. A `rotate` of an upright element is the
rotation relative to the canvas.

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

![upright](examples/upright.png)

```yaml
{{include}{../examples/upright.yaml}}
```

In the PIC like format: [upright.pic](examples/upright.pic)

{{resizable-elements}}
#### Resizable elements

Scaling a group or an instance (`scale`, also by `around`) scales its
elements with it, except text elements: they are not resizable by default
and keep their size, so a text stays readable in a smaller or larger
instance. `resizable` selects this for any element: with `resizable: false`
an element keeps its size relative to the canvas, only its position (its
center) is scaled with the enclosing elements; `resizable: true` lets a
text element scale. An own `scale` of the element still applies. Like
`upright`, `resizable` only affects drawing, the layout refers to the size
of the component. Lines follow their points, `resizable: false` is not
possible for them; labels and captions scale with their element.

`scaleTexts: true` at a group or instance makes all its text elements
(also those of nested instances) resizable, so the same component can be
used in different sizes, texts included. A `resizable` of an element
still wins.

![resizable](examples/resizable.png)

```yaml
{{include}{../examples/resizable.yaml}}
```

In the PIC like format: [resizable.pic](examples/resizable.pic)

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
| `params` | the parameters: name and default value, or `{type: .., default: .., description: ..}` (types `any`, `number`, `int`, `string`, `bool`, `color`, `point`, `list`, `element`, `elements`, `elementref`, `elementrefs`, `style`); a parameter without default (`~`) is required |
| `elements` | the elements drawn for each instance, in the coordinate system of the component |
| `anchors` | additional named anchors of the instances: points relative to the elements (`in: box.w`) |
| `exports` | named values of the instances (numbers or lists): `s1.name` in points, [`exports(e)`]({{exports}}) in expressions |
| `outline` | the element whose outline is the outline of the instances (default: the bounding box) |
| `flow`, `gap` | direction and distance for elements without `at` (like the [document]({{placement}})) |
| `vars`, `functions` | [variables]({{variables-and-expressions}}) and [functions]({{user-defined-functions}}) evaluated per instance |
| `styles`, `styleScope` | styles for the elements and the scope of further styles, see [Style scopes]({{style-scopes}}) |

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
  style name or settings given in place, see [Styles]({{styles}})) or, with
  `styleScope: dynamic`, as `styles` of the instance; the example
  [styles](examples/styles.yaml) shows both.
- `styles` of a component are styles for its elements, see
  [Style scopes]({{style-scopes}}). `styleScope` selects whether further styles
  are searched at the instance (`dynamic`) or only in the document
  (`static`, default), see [Static and dynamic scope]({{static-and-dynamic-scope-of-components}}).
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

![component](examples/elements/component.png)

```yaml
{{include}{../examples/elements/component.yaml}}
```

In the PIC like format: [elements/component.pic](examples/elements/component.pic)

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

![params](examples/params.png)

```yaml
{{include}{../examples/params.yaml}}
```

In the PIC like format: [params.pic](examples/params.pic)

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

![refs](examples/refs.png)

```yaml
{{include}{../examples/refs.yaml}}
```

In the PIC like format: [refs.pic](examples/refs.pic)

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

{{include-and-library}}
### Include and library

`include` lists descriptions whose definitions (`vars`, `functions`,
`styles`, `components` and `fonts`) are used by the document. Definitions of
the document override included ones, later includes override earlier ones;
included descriptions may include further ones (cycles are reported). Their
elements are not drawn.

```yaml
include: [cloud, ./shapes.yaml, ../common/styles.pic]
```

An entry can be **named**: `{name: net, ref: cloud}` qualifies the
names of the styles, components and fonts of the description with the
prefix `net:`, so its component `cloud` is used as `type: net:cloud`.
Inside the description the definitions keep using their local names (the
references by `type`, `style` and `font` are renamed with them, local
styles of components hide them). A description included with a name by a
named include gets both prefixes (`outer:inner:name`). Styles named like
built-in element types stay the defaults of these types, variables and
functions keep their names. The same description can be included under
several names. In the PIC syntax a qualified name is written without
spaces (`net:cloud`); a named element needs a space after its colon
(`c: net:cloud`). In Go: `d.IncludeAs("net", "cloud")`.

![named includes](examples/qualified.png)

```yaml
{{include}{../examples/qualified.yaml}}
```

In the PIC like format: [qualified.pic](examples/qualified.pic)

An entry without directory and extension is taken from the library: first
from the directories listed in the environment variable `PICTURE_LIB`
(separated like `PATH`), then from the built-in library (directory
[lib](lib) of the repository). Other entries are files relative to the
including description, in any supported input format.

The built-in library (each entry has its own description in [lib](lib)):

| name | content |
|------|---------|
| [`cloud`](lib/cloud.md) | a cloud: asymmetric puffs, or the pictograms `round` and `flat` |
| [`database`](lib/database.md) | a database cylinder |
| [`document`](lib/document.md) | a document with a wavy bottom edge, also stacked |
| [`note`](lib/note.md) | a note with a folded corner |
| [`callout`](lib/callout.md) | a speech bubble with a tail |
| [`actor`](lib/actor.md) | a stick figure for persons and roles |
| [`chevron`](lib/chevron.md) | an arrow shaped process step |
| [`heart`](lib/heart.md) | a heart |
| [`hierarchy`](lib/hierarchy.md) | a tree given by parameters, subtrees as arguments, levels aligned over the whole tree |

All of them take a `label` (a text or an [element]({{elements-as-labels}})) and
a `look` (a [style]({{styles}}) overriding the default look). In Go they are
offered as functions of package [`pkg/library`](pkg/library).

The command `hack/lib2go` generates such a Go package also for other
descriptions (`go run ./hack/lib2go -src dir -out pkg/shapes -package
example.com/x/pkg/shapes [-ref dir/]`). Only the built-in library is
included without prefix: the functions of other packages include their
descriptions as named includes (`Document.IncludePackage`), the prefix
belongs to the full import path of the package (its last element,
numbered if another package uses it: `shapes`, `shapes2`, or set with
`d.Qualifier("example.com/x/pkg/shapes", "xs")`). So Go packages are
distinguished by their import paths (aliases of imports do not matter),
and the written description names the prefixes
(`include: [{name: shapes, ref: ...}]`, `type: shapes:tag`).

{{library-cloud}}
#### Library: `cloud`

{{include}{lib/cloud.md}{doc}}

![cloud](examples/lib/cloud.png)

```yaml
{{include}{../examples/lib/cloud.yaml}}
```

In the PIC like format: [lib/cloud.pic](examples/lib/cloud.pic)

{{library-database}}
#### Library: `database`

{{include}{lib/database.md}{doc}}

![database](examples/lib/database.png)

```yaml
{{include}{../examples/lib/database.yaml}}
```

In the PIC like format: [lib/database.pic](examples/lib/database.pic)

{{library-document}}
#### Library: `document`

{{include}{lib/document.md}{doc}}

![document](examples/lib/document.png)

```yaml
{{include}{../examples/lib/document.yaml}}
```

In the PIC like format: [lib/document.pic](examples/lib/document.pic)

{{library-note}}
#### Library: `note`

{{include}{lib/note.md}{doc}}

![note](examples/lib/note.png)

```yaml
{{include}{../examples/lib/note.yaml}}
```

In the PIC like format: [lib/note.pic](examples/lib/note.pic)

{{library-callout}}
#### Library: `callout`

{{include}{lib/callout.md}{doc}}

![callout](examples/lib/callout.png)

```yaml
{{include}{../examples/lib/callout.yaml}}
```

In the PIC like format: [lib/callout.pic](examples/lib/callout.pic)

{{library-actor}}
#### Library: `actor`

{{include}{lib/actor.md}{doc}}

![actor](examples/lib/actor.png)

```yaml
{{include}{../examples/lib/actor.yaml}}
```

In the PIC like format: [lib/actor.pic](examples/lib/actor.pic)

{{library-chevron}}
#### Library: `chevron`

{{include}{lib/chevron.md}{doc}}

![chevron](examples/lib/chevron.png)

```yaml
{{include}{../examples/lib/chevron.yaml}}
```

In the PIC like format: [lib/chevron.pic](examples/lib/chevron.pic)

{{library-heart}}
#### Library: `heart`

{{include}{lib/heart.md}{doc}}

![heart](examples/lib/heart.png)

```yaml
{{include}{../examples/lib/heart.yaml}}
```

In the PIC like format: [lib/heart.pic](examples/lib/heart.pic)

{{library-hierarchy}}
#### Library: `hierarchy`

{{include}{lib/hierarchy.md}{doc}}

![hierarchy](examples/lib/hierarchy.png)

```yaml
{{include}{../examples/lib/hierarchy.yaml}}
```

In the PIC like format: [lib/hierarchy.pic](examples/lib/hierarchy.pic)

{{points}}
## Points

A point is an expression: a sum of terms combined with `+` and `-`.

{{point-terms}}

| term | meaning |
|------|---------|
| `(100;50)` or `100;50` | vector: the components are separated by `;` |
| `20@45` | polar vector: length 20 in direction 45° |
| `a` | reference point of element `a`: its `centroid` (the center for symmetric shapes and instances) |
| `a.<anchor>` | anchor of element `a` |
| `s.box.<anchor>` | anchor of element `box` inside the component instance `s` (any depth) |
| `a.*` or `a.clip` | clip mode, only as first term of a line's `from`/`to`: the line is computed from the centroid (the visual center: for triangles at a third of the height, for symmetric shapes the center), and the point is where the line crosses the border of `a` (also nested: `s.box.*`) |

A point may also be given as `[x, y]` or `{x: .., y: ..}`.

In clip mode the line is computed between the centroids, and only the clipped
end is moved to the border: here the arrow connects the centroids of two
overlapping triangles, it starts at the border of `t1` (`from: t1.*`) and
ends at the centroid of `t2` (`to: t2.centroid`, not clipped):

![clip](examples/clip.png)

```yaml
{{include}{../examples/clip.yaml}}
```

In the PIC like format: [clip.pic](examples/clip.pic)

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

![border](examples/border.png)

```yaml
{{include}{../examples/border.yaml}}
```

In the PIC like format: [border.pic](examples/border.pic)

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
`${...}` expressions are evaluated before the layout and know no positions.

> **Note:** in YAML flow collections (`[...]`, `{...}`) commas and braces have
> a meaning, so expressions containing function calls with several arguments
> or `${...}` must be quoted there: `{at: "mid(a, b)"}`, `{at: "(${x};0)"}`.
> Vectors need no quotes: `via: [a.s - (0;20), b.n]`.

Anchors of shapes:

{{shape-anchors}}

| anchor | meaning |
|--------|---------|
| `center`, `c` | center of the bounding box (for triangles not the visual center, see `centroid`) |
| `n`, `s`, `e`, `w`, `ne`, `nw`, `se`, `sw` (also `north`, …, `top`, `bottom`, `left`, `right`) | border point in direction of the corresponding point of the bounding box (rect: edge midpoints and corners; ellipse: points on the ellipse) |
| `@<angle>` | border point in direction `<angle>` (relative to the element's rotation, see `compass`) |
| `v<i>` | vertex `i` (1-based; rect: 1=nw, 2=ne, 3=se, 4=sw); for cut or rounded corners the middle of the corner |
| `origin` | origin of the element's coordinate system (for component instances the origin of the component) |
| `centroid` | area centroid of the outline: the default reference point (`at` without `anchor`, `a` without anchor, line end symbols) and the default position of labels; for instances the center |

All border anchors respect cut and rounded corners.

Anchors of lines:

{{line-anchors}}

| anchor | meaning |
|--------|---------|
| `start`, `end` | end points (the tips of the line end symbols) |
| `mid`, `center` | middle of the line |
| `<n>%`, `<f>` | point at `n` percent (or the fraction `f`) of the length from start to end (also along `via` points): `l.30%`, `l.0.3` |
| `v<i>` | point `i` of the line (`from`, `via`..., `to`) |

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

![compass](examples/compass.png)

```yaml
{{include}{../examples/compass.yaml}}
```

In the PIC like format: [compass.pic](examples/compass.pic)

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
- Lengths are the exception to the rule that a percentage is another notation
  of a fraction (see [Expressions]({{expressions}})): here `30%` is relative,
  `0.3` is an absolute length. To pass a relative length to a component, use
  a parameter of type `string` (`size: "${s}"` with `s: 30%`) or append the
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
  width: 2                      # default 1
  opacity: 0.5
  dash: dashdot                 # or an explicit list: [6, 2, 1, 2]
  cap: round                    # butt, round, square
  join: round                   # miter, round, bevel
  align: inner                  # center (default), inner, outer
  lines: [3, 1]                 # parallel lines: a number or their widths
  spacing: 2                    # distance of the parallel lines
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

![strokepaint](examples/strokepaint.png)

```yaml
{{include}{../examples/strokepaint.yaml}}
```

In the PIC like format: [strokepaint.pic](examples/strokepaint.pic)

Parallel lines: `lines` draws a stroke as parallel lines, a number of
lines of the stroke width (`2`: double, `3`: triple) or the list of their
widths as factors of the stroke width (`[3, 1]`: a thick and a thin line).
`spacing` is the distance of the edges of adjacent lines (default 2 times
the width). The shorthand accepts `double`, `triple`, `thickthin`,
`thinthick` and `thinthickthin`. Parallel lines work for lines and for the
outlines of shapes (frames); for outlines `align` places them on, inside or
outside of the outline, the first width is the innermost line. Line end
symbols cover all lines, open (V shaped) line ends cut them at their arms.

![multilines](examples/multilines.png)

```yaml
{{include}{../examples/multilines.yaml}}
```

In the PIC like format: [multilines.pic](examples/multilines.pic)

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

![strokealign](examples/strokealign.png)

```yaml
{{include}{../examples/strokealign.yaml}}
```

In the PIC like format: [strokealign.pic](examples/strokealign.pic)

`openEdges` leaves edges of a polygonal shape without stroke: compass
directions of rectangles (`n`, `e`, `s`, `w`) or edge numbers (edge `i`
starts at vertex `i`, see the vertex numbering of the shape types). The
fill is not changed. With `stroke: none` a shape has no border at all, it is
only filled (color, pattern or gradient).

![outlines](examples/outlines.png)

```yaml
{{include}{../examples/outlines.yaml}}
```

In the PIC like format: [outlines.pic](examples/outlines.pic)

{{fill}}
## Fill

Shapes are not filled by default.

```yaml
fill: lightblue
fill: none
fill: {color: gold, opacity: 0.5}
fill: {pattern: dkupdiag, color: navy, background: white, scale: 2}
fill: {bitmap: ["1100", "0110", "0011", "1001"], color: red}
fill: {gradient: [red, "yellow 30%", blue]}                 # linear, left to right
fill: {gradient: {angle: 90, stops: [white, steelblue]}}    # bottom to top
fill:
  gradient:
    type: radial
    center: [0.5, 0.5]         # fractions of the bounding box
    radius: 0.5
    focus: [0.3, 0.7]
    stops:
      - {color: white, offset: 0}
      - {color: red, offset: 1, opacity: 0.8}
```

Gradients have the `type` `linear` (default), `radial` or `conic` (also
`angular`, `circular`: the colors run around `center`, starting at
`angle`). Further fields:

| field | meaning |
|-------|---------|
| `steps` | number of bands of plain colors instead of a smooth transition; `true`: one band per stop, in the color of the stop (explicit colors) |
| `blend` | fraction of each band used for a smooth transition into the next one (0: plain bands, default; 1: a smooth gradient through the band colors); without `steps` one band per stop |
| `cyclic` | returns to the first color at the end |
| stop `angle` | position of a stop of a conic gradient in degrees (instead of `offset`) |

Stops with the same position give hard color borders, so a gradient can mix hard borders and smooth transitions. Conic gradients are
drawn as pattern of wedges in SVG and the raster formats; PowerPoint has no
conic gradients, the pptx backend uses a linear gradient instead.

![gradients](examples/gradients.png)

```yaml
{{include}{../examples/gradients.yaml}}
```

In the PIC like format: [gradients.pic](examples/gradients.pic)

Patterns are 8×8 bitmaps modeled after the preset patterns of office
applications (`picture -patterns` lists them, see [examples/patterns.svg](examples/patterns.svg)):
`pct5` … `pct90`, `horz`, `lthorz`, `dkhorz`, `narhorz`, `wdhorz`, the same for
`vert`, `updiag`, `dndiag` (`ltupdiag`, `dkupdiag`, `wdupdiag`, …), `dashhorz`,
`dashvert`, `dashupdiag`, `dashdndiag`, `cross`, `smgrid`, `lggrid`, `dotgrid`,
`diagcross`, `smdiagcross`, `opendmnd`, `dotdmnd`, `soliddmnd`, `smcheck`,
`lgcheck`, `smconfetti`, `lgconfetti`, `horzbrick`, `diagbrick`, `zigzag`,
`wave`, `weave`, `trellis`, `sphere`, `plaid`, `divot`, `shingle`, and aliases
like `horizontal`, `vertical`, `diagonal`, `grid`, `checker`, `brick`.

{{colors}}
## Colors

All CSS/SVG color names (`cornflowerblue`, `rebeccapurple`, …), `#rgb`,
`#rgba`, `#rrggbb`, `#rrggbbaa`, `rgb(r, g, b)`, `rgba(r, g, b, a)` and
`none`/`transparent`. Alpha values are combined with the opacity settings.

{{shadow-and-opacity}}
## Shadow and opacity

```yaml
shadow: true
shadow: {dx: 4, dy: -4, blur: 3, color: black, opacity: 0.4}   # defaults: 3, -3, 2, black, 0.5
shadow: {enabled: false}                                      # switches off a shadow of a style
opacity: 0.7                                                  # whole element
```

{{text}}
## Text

Every element can carry a text (a label); `type: text` is an element
consisting of a text box only. Text elements are positioned like every other
element (`at`, `anchor`, `rotate`, `scale`); their size is the size of the
text box (computed from the text and the font metrics, unless `width`/`height`
are given), see [Text element]({{text-element}}).

```yaml
text: "Hello\nWorld"
text:
  value: Hello
  font: "Helvetica, sans-serif"   # default sans-serif
  size: 14                        # default 12
  color: navy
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
  radius: 4                       # rounded box corners
  padding: 4                      # default: 0.3*size with background/border or for text elements, else 0
  position: n                     # anchor of the element the text is attached to
  anchor: s                       # anchor of the text box put onto the position
  offset: [0, 5]
  rotate: 10                      # additional rotation
  upright: true                   # do not rotate with the element
  side: below                     # lines: above (default), below, center
  along: true                     # lines: rotate in line direction
  gap: 4                          # lines: distance from the line (default 2)
```

`position` is an anchor of the element (lines: `start`, `mid`, `end`, `v<i>`,
`30%`), default the centroid of the shape (lines: the middle). `anchor` is the point of the
text box (`center` or a compass direction) put onto this position, for example
`position: n, anchor: s` places the text above the element. Line texts use
`anchor: s` by default, so they are placed above the line. For text elements
the position follows `align` (left: `w`, right: `e`).

`wrap` breaks long lines at word borders: `wrap: true` at the width of the
element (minus the padding), a number gives the maximal line width.
Explicit line breaks (`\n`) are kept.

![wrap](examples/wrap.png)

```yaml
{{include}{../examples/wrap.yaml}}
```

In the PIC like format: [wrap.pic](examples/wrap.pic)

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

The `label` of the [cloud](lib/cloud.md) of the library is a text
or an element; the built-in function `type` lets components distinguish
such values (`${type(label) == 'mapping' ? label : null}`).

![elementlabels](examples/elementlabels.png)

```yaml
{{include}{../examples/elementlabels.yaml}}
```

In the PIC like format: [elementlabels.pic](examples/elementlabels.pic)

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
| `\c` | the character `c` itself, for example `\*`, `\_`, `\[` |

Formats can be nested (`***bold italic***`, `e^{-x^{2}}`, `[**a**]{color: red}`).
The settings of the text are the base of all parts. Lines (`\n`) and
`wrap` work as for plain texts; a word consisting of several parts
(`H_{2}O`) is not broken. The height of a line follows its largest text,
the parts of a line share the baseline, and `align` aligns the lines. In
PowerPoint (`-O shapes`) the parts become runs of their own; nested super-
and subscripts are written as one level there. The PowerPoint frontend
translates differently formatted runs into markup.

![richtext](examples/richtext.png)

```yaml
{{include}{../examples/richtext.yaml}}
```

In the PIC like format: [richtext.pic](examples/richtext.pic)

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

![textparts](examples/textparts.png)

```yaml
{{include}{../examples/textparts.yaml}}
```

In the PIC like format: [textparts.pic](examples/textparts.pic)

{{texts-of-lines}}
### Texts of lines

Texts of lines (`text` and `labels`) are placed at `position` (`start`,
`mid`, `end`, `v<i>`, `30%` or `0.3`, default `mid`):

| field | meaning |
|-------|---------|
| `side` | `above` (default), `below` or `center` (on the line, e.g. with a `background` covering the line) |
| `gap` | distance from the line (default 2) |
| `along` | `true`: the text is rotated in the direction of the line at its position; it is turned by 180° where needed so that it never stands on its head (lines from right to left, vertical lines read from bottom to top). `above` is the side above the readable text |

Texts at `start` are left aligned, they begin a little inside the line
(behind a line end symbol) and extend into the line; texts at `end` are
right aligned accordingly, like multiplicities in UML diagrams. Other texts
are centered at their position, but moved along the line where needed, so
that they do not extend beyond the ends of the line and its line end
symbols (if the line is long enough). The lines of a multi-line text are
aligned the same way, unless `align` is given. Horizontal texts at the ends
of nearly vertical lines are centered. With `along`, `offset` is given in
the direction of the text; an explicit `anchor` replaces the automatic
placement. Without `along` the text stays horizontal and is put above,
below or centered on the position.

![linelabels](examples/linelabels.png)

```yaml
{{include}{../examples/linelabels.yaml}}
```

In the PIC like format: [linelabels.pic](examples/linelabels.pic)

Text sizes are computed from font metrics, see [Fonts]({{fonts}}).

{{fonts}}
## Fonts

The size of texts is computed from the metrics of the font given by `font`
(a CSS like list, the first available family is used):

1. **Built-in metrics** of the standard fonts Helvetica, Times and Courier
   (regular, bold, italic, bold italic). They are used for `sans-serif`,
   `serif`, `monospace` and the metric compatible fonts Arial,
   Times New Roman, Courier New, Liberation Sans/Serif/Mono, Nimbus,
   Arimo/Tinos/Cousine. Other monospaced fonts use Courier metrics, unknown
   fonts Helvetica metrics.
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

![gofonts](examples/gofonts.png)

```yaml
{{include}{../examples/gofonts.yaml}}
```

In the PIC like format: [gofonts.pic](examples/gofonts.pic)


{{variables-and-expressions}}
## Variables and expressions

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
- Expressions are evaluated before the layout: they know variables,
  parameters and functions, but no element positions. Positions are computed
  by [point expressions]({{points}}), which can contain `${...}` parts:
  `"(${x0 + i * 50};0)"`.

{{variables}}
### Variables

`vars` defines variables in the document, in components (evaluated per
instance, with access to the parameters), in elements (for the element and
its nested elements, for example the elements of a group) and in `repeat`
(per iteration). Inner variables hide outer ones. Values are YAML values,
expressions or structures; structures can be accessed with `.field` or
`["field"]`, lists with `[index]` (negative indices count from the end).

{{expressions}}
### Expressions

| syntax | meaning |
|--------|---------|
| `12`, `1.5e3`, `30%` | numbers (`30%` is 0.3, see below) |
| `'text'`, `"text"` | texts (`\'`, `\"`, `\n`, `\t`) |
| `true`, `false`, `null`, `pi` | constants |
| `[1, 2, 3]` | list |
| `name`, `p.x`, `list[0]` | variables, fields, list elements |
| `red`, `steelblue` | color names that are no variable are texts |
| {{operators}}`+ - * /` | arithmetic; `+` also concatenates texts and lists |
| `== != < <= > >=` | comparison of numbers and texts |
| `&& \|\| !` | logical operators |
| `c ? a : b` | condition |
| `f(a, b)` | function call |

A percentage is another notation of a fraction, everywhere: `30%` and `0.3`
are the same number, in expressions as well as in fields (`opacity: 50%`, text
positions on lines `position: 0.3`, line anchors `l.0.3`, gradient stops,
`between(a, b, 0.3)`). So a number parameter can be used for these fields:
`position: "${f}"` with `f: 30%` or `f: 0.3`. The only exception are lengths
(corner sizes), where a percentage is relative to the edge, see
[Corners]({{corners}}).

{{built-in-functions}}
### Built-in functions

Angles are given in degrees, fractions also as percentages.

{{color-functions}}
#### Colors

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
#### Functions


{{execute}{go}{run}{../cmd/picture}{-functions}}

{{user-defined-functions}}
### User defined functions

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
### Repeat and conditions

Element lists (`elements` of the document, groups and components) support
three special entries:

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
- `use` takes an element specification (for example an
  [element parameter]({{typed-parameters}})) and adds or replaces fields.
- An entry `- "${list}"` inserts a list of element specifications.

![expressions](examples/expressions.png)

```yaml
{{include}{../examples/expressions.yaml}}
```

In the PIC like format: [expressions.pic](examples/expressions.pic)

{{styles}}
## Styles

Styles are named element settings, defined in `styles` and applied with
`style` (a name or a list of names). They keep elements of the same kind
formatted the same way:

```yaml
defaults:                                    # for all elements
  stroke: {color: darkslategray, width: 1.5}
  caption: {size: 9}
styles:
  line: {arrow: end}                         # applied to all lines (also arrow, connector, untyped)
  node:
    type: box                                # a style may also set the type
    fill: {gradient: [lightsteelblue, white]}
    shadow: true
  important:
    style: node                              # styles may be based on other styles
    stroke: "2 red"
    caption: {color: red}
elements:
  - {style: node, text: A}                   # a box with the node format
  - {type: rect, style: [node, important], caption: critical}
```

Settings are merged in this order: `defaults`, the style named like the
element type, the styles listed in `style` (in this order, each after the
styles it is based on), the element itself. Nested settings (like `stroke`,
`fill`, `text` or `caption`) are merged field by field, so an element can
change single settings of its style, and a style based on another style
extends it and overrides single settings. The paint of a fill or a stroke
(color, pattern, bitmap or gradient, for fills also `none`) is replaced as
a whole: `fill: black` replaces the gradient of a style, while other
settings like `opacity` or `width` are kept. Text elements take only `text`
and `caption` from `defaults`.

The style named like the element type (a **type style**) gives defaults per
element type. It is looked up for the effective type of the element: the
`type` of the element, otherwise the type set by its styles, otherwise the
type inferred from its fields (`from`/`to`: line, `elements`: group,
else rect). Aliases of a type share their type styles: a style `rect`
applies also to `box` and `rectangle`, `line` also to `arrow` and
`connector`, `ellipse` to `oval`, `diamond` to `rhombus`, `polygon` to
`ngon`, `point` to `coordinate`. In each scope a style with the name used
for the type is preferred to the aliases; a type style of an inner scope
wins over those of outer scopes. Instances of a component take the style
named like the component.

A style that sets a type defines a **type of its own**: an element with
the name of the style as `type` gets the type of the style and its
settings (after the type style of that type), the settings of the element
override them. So a connector style is used like a line type, and a
single setting like the color or the width is given at the element. The
names of the built-in types (line, arrow, connector, box, ...) stay the
built-in types; a style with such a name only sets the defaults of that
type:

```yaml
styles:
  equilibrium:
    type: line
    gap: 4
    lanes: [{arrow: {end: half-left}}, {arrow: {end: half-left}, reverse: true}]
elements:
  - {type: equilibrium, from: a.*, to: b.*, stroke: "2 crimson"}
```

Such types may be based on each other (a style with `type: equilibrium`);
built-in types and components are not replaced by styles.
In the [PIC like format]({{pic-like-format}}) such a type is used like a
built-in one:

```
style equilibrium: line gap 4 lanes [{arrow: {end: half-left}}, {arrow: {end: half-left}, reverse: true}]
equilibrium from a.* to b.* stroke 2 crimson
```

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
### Style scopes

Not only the document, also every element (typically a group or a
component instance) and every component can define `styles`. Style names
are scoped: a name is searched from the inside out:

1. the styles of the element itself,
2. the styles of the component, for elements of a component,
3. the styles of the enclosing elements (groups, instances), from the inner
   to the outer ones (for elements of a component only with
   [`styleScope: dynamic`]({{static-and-dynamic-scope-of-components}})),
4. the styles of the document.

An inner style hides an outer one with the same name. If it is based on a
style with its own name (`node: {style: node, …}`), it extends the outer
style: the base is searched further outside. The style named like the
element type is searched the same way, so a group can, for example, give
all its arrows another color with `styles: {arrow: {stroke: red}}`.

```yaml
styles:
  node: {type: box, fill: lightsteelblue}
elements:
  - {style: node, text: outer}               # lightsteelblue
  - name: g
    styles:
      node: {style: node, fill: palegreen}   # extends the outer node
      box: {corners: 5}                      # all boxes of the group
    elements:
      - {style: node, text: inner}           # box, palegreen, corners 5
```

{{static-and-dynamic-scope-of-components}}
#### Static and dynamic scope of components

For groups, the place where they are written and the place where they are
used are the same. Components are written in `components` but used by
instances anywhere; `styleScope` selects where the styles are searched that
the component does not define itself:

| `styleScope` | styles searched after the component's own styles |
|--------------|---------------------------------------------------|
| `dynamic` | the instance and its enclosing elements, then the document: instances can be formatted differently (themes) |
| `static` (default) | only the document: all instances look the same, wherever they are used |

```yaml
components:
  server:                     # static (default): looks the same everywhere
    elements:
      - {name: box, style: node, text: server}
  themed:
    styleScope: dynamic       # can be styled by its instances
    elements:
      - {name: box, style: node, text: themed}
elements:
  - {type: server, styles: {node: {style: node, fill: palegreen}}}   # no effect
  - {type: themed, styles: {node: {style: node, fill: palegreen}}}   # green
```

`styleScope: dynamic` in the document makes dynamic the default for all
components; a component with `styleScope: static`
always uses the styles where it is written.

![styles](examples/styles.png)

```yaml
{{include}{../examples/styles.yaml}}
```

In the PIC like format: [styles.pic](examples/styles.pic)

{{pic-like-format}}
## PIC like format

Besides YAML, descriptions can be written in a compact PIC like text
format (files with the extension `.pic`, or `-input pic`). It is translated
into the YAML representation and supports all features. Values are
expressions without `${...}` (`fill lighten(c, 20%)`, `at (k * 50, 0)`), and
vectors are written with a comma:

```
style node: fill {gradient: [lightsteelblue, white]} shadow

a: rect "Start" 100x50 style node corners {size: 10, style: round}
b: diamond "Check?" with .w at a.e + (60;0) fill {color: gold, opacity: 0.6}
arrow from a.* to b.*
```

See [pkg/frontends/pic/README.md](pkg/frontends/pic/README.md) for the syntax. The showcase
above and the components example are also given in this format
([showcase.pic](examples/showcase.pic),
[components.pic](examples/components.pic)); they render the same picture
as their YAML version (checked by `make check`). `-format pic` converts a
YAML description into this format, `-format yaml` back (in Go
`pic.FromYAML`, `pic.YAML`).

{{go-api}}
## Go API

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
built-in library as Go functions: per component a function adding an
instance (and including the library entry), a constructor for instances in
groups and components, and a setter per parameter. They are generated from
[lib](lib) by [hack/lib2go](hack/lib2go/main.go) (`go generate`).

```go
d := composer.New()
look := d.Style("backup").Fill(composer.Fill().Gradient(composer.Gradient("gold", "white")))
library.Cloud(d, "net").Label("Internet").Left(0.5).Peak("70%")
library.Cloud(d, "sat").Label("Backup").Look(look).At(d.Pt("net + (0;140)"))
```

All examples are also given as Go programs next to their YAML description
(for example [examples/table.go](examples/table.go)), generated by
[hack/yaml2go](hack/yaml2go/main.go); `make test` checks that they render
the same SVG files, as do the descriptions after the conversion into the
PIC like format and back (`d.PIC()` returns the PIC like format of a composed
description). The test
([internal/descriptions](internal/descriptions/descriptions_test.go)) takes the
descriptions from the directories; the Go programs register themselves under
the name of their file (`table.yaml`: `Table`).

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
| [pkg/renderer](pkg/renderer) | layout and rendering of a description to SVG |
| [pkg/frontends](pkg/frontends/frontends.go) | the registry of the frontends (description formats): parsing, translation to YAML and back, conversion |
| [pkg/frontends/yaml](pkg/frontends/yaml) | the YAML format: parsing, encoding, rendering |
| [pkg/frontends/pic](pkg/frontends/pic/README.md) | the PIC like format: translation to YAML and back |
| [pkg/frontends/pptx](pkg/frontends/pptx/pptx.go) | the PowerPoint frontend: translation of slides into descriptions |
| [pkg/frontends/composer](pkg/frontends/composer/README.md) | composing descriptions in Go |
| [pkg/library](pkg/library/library.go) | the components of the built-in library as Go functions (generated by hack/lib2go) |
| [pkg/backends](pkg/backends/backends.go) | the registry of the backends (output formats) and their options |
| [pkg/backends/svg](pkg/backends/svg/svg.go) | the SVG backend (package renderer) |
| [pkg/backends/raster](pkg/backends/raster) | the PNG and JPEG backends: the SVG converted by a headless browser |
| [pkg/backends/pptx](pkg/backends/pptx/pptx.go) | the PowerPoint backend: a new presentation, or a slide of a presentation replaced; the picture as SVG or as PowerPoint shapes |
| [pkg/registry](pkg/registry) | generic registries: of named entries and of formats (by name or file extension) |
| [pkg/expr](pkg/expr), [pkg/geom](pkg/geom), [pkg/color](pkg/color), [pkg/font](pkg/font) | expressions, geometry, colors, font metrics |
| [internal/ooxml](internal/ooxml) | reading and writing Office Open XML packages: parts, relationships, slides, placeholders |
| [pkg/renderer](pkg/renderer/scene.go) (Layout) | the laid out scene: shapes, lines and texts in canvas coordinates, used by the PowerPoint shapes |
| [internal/descriptions](internal/descriptions) | registry of the generated Go programs of the examples and the test of all examples, their Go programs and the conversions |
