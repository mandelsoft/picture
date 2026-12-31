# Library: `seal`

<!-- --- begin doc --- -->
Component `seal`: a wax seal with a ribbon, for example to attach to a
[scroll](../scroll/README.md). The origin of the instances is the center of
the seal, the two tails of the ribbon hang down from it.

```yaml
include: [std/scroll, std/seal]
elements:
  - {name: s, type: scroll:scroll, params: {label: Charter}}
  - {type: seal:seal, params: {label: P}, at: s.roll2}
```

The outline of the instances is the outline of the seal (the wax, the
ribbon hangs below it). The anchors `tail1` and `tail2` are the ends of the
tails of the ribbon (the tips of the notches). The compass anchors and `c`
are those of the wax.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~wax": {...}}`): `wax` (the wax), `ring` (the inner ring), `ribbon` (the tails of the ribbon).

<!-- components -->
**Components**

| component | description |
|---|---|
| `seal:seal` | a wax seal with a ribbon |

**`seal:seal`**: a wax seal with a ribbon

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label: a text (initials) or an element, for example the shapes of the picture icon: `{type: pictureicon:pictureicon, params: {size: 39, background: none, frame: false}}` (include `pictureicon`; with a size of about 1.15 times `r` the shapes fit into the inner ring) |
| `r` | length | `24` | radius of the seal |
| `color` | color | `#B22222` | color of the wax |
| `ribbon` | bool | `true` | draw the ribbon |
| `ribbonColor` | color | `#8B1A1A` | color of the ribbon |
| `length` | length | `45` | length of the tails of the ribbon |
| `angle` | number | `20` | angle between a tail and the vertical |
| `look` | style | `[]` | style of the seal (fill, stroke, text, ...), overriding the default look |
| `flat` | bool | `false` | a flat shape: plain colors without gradients |

Own anchors: `tail1`, `tail2`.
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/seal.png" alt="seal"></p>

```yaml
{{include}{../../../../examples/lib/seal.yaml}}
```

The anchors of an instance: the compass anchors on the outline (the wax)
and `c` (red), the ends of the tails of the ribbon `tail1` (left) and
`tail2` (right, blue):

<p align="center"><img src="../../../examples/lib/sealanchors.png" alt="seal anchors"></p>

```yaml
{{include}{../../../../examples/lib/sealanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/seal.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`seal` of the library into the document:

- `library.Seal(d, name...)` adds an instance to the document `d`, `library.NewSeal(d, name...)`
  returns one for groups and components (`Append`); `*library.SealInstance` has a
  setter per parameter: `Label`, `R`, `Color`, `Ribbon`, `RibbonColor`, `Length`, `Angle`, `Look`, `Flat`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/seal.go}}
```
