# Library: `paperclip`

<!-- --- begin doc --- -->
Component `paperclip`: a paper clip clamped to an element, shaped like a
real one. The element sits in the clip, between its outer loop (in front
of the element) and its inner loop (behind it). The bend joining both loops
and the ends of the wire are outside of the element; the inner loop is
hidden by the element, except where it is outside of it. For that the wire
is drawn below the element and the outer loop above it (see
[Drawing order]({{drawing-order}})).

```yaml
include: [std/paperclip]
elements:
  - {name: p, type: rect, size: [120, 160], fill: white}
  - {type: paperclip:paperclip, params: {target: p}, at: p.n + (30;0)}
  - {type: paperclip:paperclip, params: {target: p, flip: true}, at: p.e + (0;-40), rotate: -90}
```

The instances are placed with the point where the clip passes the edge of
the element (anchor `clamp`, the default anchor of the component):
`at: p.n + (30;0)` clamps it at the top edge, `rotate` turns it
(`rotate: -90` at the right edge, `rotate: 90` at the left one). The
outline is the frame of the clip. The clip and the element must be in the
same ordering context (for example both in the picture).

One clip holds several elements when the target is a group of them, for
example notes slightly offset and rotated: the wire is drawn below the
group and the outer loop above it
(`{type: paperclip:paperclip, params: {target: stack}, at: stack.top.n + (25;0)}`).
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~wire": {...}}`): `wire` (the wire), `highlight` (its highlight).

<!-- components -->
**Components**

| component | description |
|---|---|
| `paperclip:paperclip` | a paper clip clamped to an element |

**`paperclip:paperclip`**: a paper clip clamped to an element

| parameter | type | default | description |
|---|---|---|---|
| `target` | elementref | `~` | the element the clip is clamped to |
| `size` | length | `64` | length of the clip |
| `shape` | string | `pointed` | the ends of the loops: pointed or round |
| `flip` | bool | `false` | the inner loop in front and the outer loop behind the element |
| `color` | color | `#8C9399` | color of the wire |
| `width` | length | `${size * 0.0375}` | thickness of the wire, grows with `size` (2.4 at 64); `scale` of the element scales it, too |

Own anchors: `clamp`, `end`, `tip`, `innerTip`.
<!-- /components -->
<!-- --- end doc --- -->

See also: [element references]({{element-references}}), [drawing order]({{drawing-order}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/paperclip.png" alt="paperclip"></p>

```yaml
{{include}{../../../../examples/lib/paperclip.yaml}}
```

The anchors of an instance: the compass anchors on the outline (the frame
of the clip) and `c` (red), `clamp` where the clip passes the edge, `end`
the outer end (the bend) `tip` the tip of the outer loop and `innerTip` the tip of the inner loop
(hidden behind the element, blue):

<p align="center"><img src="../../../examples/lib/paperclipanchors.png" alt="paperclip anchors"></p>

```yaml
{{include}{../../../../examples/lib/paperclipanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/paperclip.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`paperclip` of the library into the document:

- `library.Paperclip(d, name...)` adds an instance to the document `d`, `library.NewPaperclip(d, name...)`
  returns one for groups and components (`Append`); `*library.PaperclipInstance` has a
  setter per parameter: `Target`, `Size`, `Flip`, `Color`, `Width`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/paperclip.go}}
```
