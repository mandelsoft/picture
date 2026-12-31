# Library: `callout`

<!-- --- begin doc --- -->
Component `callout`: a speech bubble with a tail and a text. Without `dir`
the tail is at the bottom (`tail`, `lean`); with `dir` it points away from
the bubble in any direction: `dir` is the direction from the tip to the
bubble (`0`: the bubble is right of the tip, `90`: above it), `length` the
distance of the tip from the bubble. The anchor `tip` is the point of the
tail: `at: x.ne, anchor: tip` puts the tip at `x.ne` and pulls the bubble
out in the direction `dir`. All other anchors are those of the bubble,
without the tail: the compass anchors on its outline, `c` its center.

With `from` and `to` the bubble is placed with its center on `from` and
the tip on `to` (`{type: callout:callout, from: a + (-110;100), to: a.n}`), see
[components between two points]({{components-between}}).

`shape` selects the bubble: `rect` (a rounded rectangle, the default),
`oval` or `cloud` (the classic [cloud]({{library-cloud}})); `body` takes an
own element as bubble (a star, an instance, ...). For these the bubble and
the tail are joined to one shape (a [union]({{union}})) drawn with the
look (`look`): the outline of the element gives the shape, the fill and
stroke are those of the look, the other elements of an instance (like the
emblem of a badge) are drawn above it. The instance also offers the named
anchors of such an own component (`anchorsOf`). `thought: true` gives the tail of a thought bubble for all
bubbles: three circles getting smaller towards the tip.

```yaml
include: [std/callout, std/actor]
elements:
  - {name: a, type: actor:actor, params: {label: Alice}}
  - {type: callout:callout, params: {label: Hello!}, at: a.ne, anchor: tip}
  - {type: callout:callout, params: {label: up right, dir: 35}, at: a.e, anchor: tip}
```

The outline of the instances is the outline of the bubble (without the
tail): lines with `x.*` end at the bubble.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~bubble": {...}}`): `bubble` (the bubble with its pointer).

<!-- components -->
**Components**

| component | description |
|---|---|
| `callout:callout` | a speech bubble with a text |

**`callout:callout`**: a speech bubble with a text

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label: a text or an element |
| `w` | length | `110` | width and height of the bubble (without the tail) |
| `h` | length | `50` | width and height of the bubble (without the tail) |
| `tail` | number | `0.3` | without `dir`: position of the tail as fraction of the width from the left (0.15 … 0.85) |
| `length` | length | `18` | length of the tail |
| `lean` | length | `-10` | without `dir`: horizontal offset of the tip of the tail (negative: to the left) |
| `dir` | any | `""` | direction from the tip to the bubble in degrees (0: right, 90: up); empty: tail at the bottom |
| `base` | length | `8` | half width of the tail at the bubble |
| `radius` | length | `10` | corner radius |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |
| `shape` | string | `rect` | the bubble: rect (rounded rectangle), oval or cloud |
| `body` | any | `""` | an own element as bubble (instead of shape): its outline joined with the tail, drawn with the look |
| `thought` | bool | `false` | the tail of a thought bubble: three circles |

Own anchors: `tip`.
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/callout.png" alt="callout"></p>

```yaml
{{include}{../../../../examples/lib/callout.yaml}}
```

The anchors of a bubble and of an actor: the anchors of a callout are
those of its bubble (the compass anchors on the outline without the tail,
`c` its center), besides `tip`, the point of the tail. Below an own
component with the named anchors `hook` and `foot` (left) and a bubble with
it as body (right): it offers the same anchors, besides `tip`.

<p align="center"><img src="../../../examples/lib/calloutanchors.png" alt="callout anchors"></p>

```yaml
{{include}{../../../../examples/lib/calloutanchors.yaml}}
```

An own component as bubble: left the component itself, right as speech
bubble and as thought bubble. Its outline is joined with the tail, the
star and the text are drawn above it.

<p align="center"><img src="../../../examples/lib/calloutbody.png" alt="callout with an own component"></p>

```yaml
{{include}{../../../../examples/lib/calloutbody.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/callout.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`callout` of the library into the document:

- `library.Callout(d, name...)` adds an instance to the document `d`, `library.NewCallout(d, name...)`
  returns one for groups and components (`Append`); `*library.CalloutInstance` has a
  setter per parameter: `Label`, `W`, `H`, `Tail`, `Length`, `Lean`, `Dir`, `Base`, `Radius`, `Look`, `Shape`, `Body`, `Thought`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/callout.go}}
```
