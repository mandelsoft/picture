# Library: `magnifier`

<!-- --- begin doc --- -->
Component `magnifier`: a magnifying glass. Its lens shows the picture
below it enlarged (a shape with [magnify]({{lens}})), with a rim and a
handle.

```yaml
include: [std/magnifier]
elements:
  - {name: t, type: text, text: "the small print"}
  - {type: magnifier:magnifier, at: t.c, anchor: lens, params: {factor: 250%}}
```

The outline of the instances is the outline of the lens: the compass
anchors and `c` are on the lens, lines attach to it. `lens` is the middle
of the lens (place the lens with `anchor: lens`, the instance's box
includes the handle), `grip` the end of the handle.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~handle": {...}}`): `lens` (the lens with its rim),
`handle` (the handle).

The lens shows the picture drawn before it on the top level; PowerPoint
shapes cannot show it (`-O shapes=true` is an error, PPTX as image works).

<!-- components -->
**Components**

| component | description |
|---|---|
| `magnifier:magnifier` | a magnifying glass showing the picture below it enlarged |

**`magnifier:magnifier`**: a magnifying glass showing the picture below it enlarged

| parameter | type | default | description |
|---|---|---|---|
| `factor` | any | `200%` | the enlargement (in the middle of the lens): 200% or 2 |
| `distortion` | any | `0` | the enlargement decreases towards the edge by this share (like a real lens), 0: none |
| `offset` | point | `(0;0)` | the point shown in the middle of the lens, relative to the middle of the lens: (-90;40) shows a point 90 left and 40 up |
| `shape` | any | `circle` | the lens: circle, oval, rect or an own shape element |
| `w` | length | `80` | the width of the lens |
| `h` | length | `0` | the height of the lens (0: like w, for circles always w) |
| `rim` | bool | `true` | a rim around the lens |
| `rimWidth` | length | `5` | the width of the rim |
| `handle` | any | `straight` | the handle: `none`, `straight`, `curved`, `turned` (wood) or an own element, lying along the x axis with its left end `w` at the lens |
| `length` | length | `0` | the length of the handle (0: 1.3 times w) |
| `angle` | number | `-45` | the direction of the handle in degrees (counterclockwise from the x axis, -45: down to the right) |
| `tint` | any | `#bfe0ff22` | the tint of the glass, none: clear |
| `look` | style | `[]` | style of the rim (stroke) |
| `handleLook` | style | `[]` | style of the handle (fill, stroke) |

Own anchors: `lens`, `grip`.
<!-- /components -->
<!-- --- end doc --- -->

See also: [lens]({{lens}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/magnifier.png" alt="magnifier"></p>

```yaml
{{include}{../../../../examples/lib/magnifier.yaml}}
```

The anchors of an instance: the compass anchors on the outline of the lens
and `c` (red), `lens` and `grip` (blue):

<p align="center"><img src="../../../examples/lib/magnifieranchors.png" alt="magnifier anchors"></p>

```yaml
{{include}{../../../../examples/lib/magnifieranchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/magnifier.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`magnifier` of the library into the document:

- `library.Magnifier(d, name...)` adds an instance to the document `d`, `library.NewMagnifier(d, name...)`
  returns one for groups and components (`Append`); `*library.MagnifierInstance` has a
  setter per parameter: `Factor`, `Distortion`, `Offset`, `Shape`, `W`, `H`, `Rim`, `RimWidth`, `Handle`, `Length`, `Angle`, `Tint`, `Look`, `HandleLook`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/magnifier.go}}
```
