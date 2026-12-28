# Library: `pictureicon`

<!-- --- begin doc --- -->
Component `pictureicon`: the icon of picture, three shapes connected like
a diagram on a rounded tile. The tile is dark (the default, as in the
[logo](../../../logo/logo.svg)), light or transparent; the light and the
transparent tile get a frame. An optional label is shown below the icon.

```yaml
include: [pictureicon]
elements:
  - {type: pictureicon}
  - {type: pictureicon, params: {size: 48, background: light, label: docs}}
```

| parameter | type | default | meaning |
|-----------|------|---------|---------|
| `size` | length | `100` | size of the tile |
| `background` | string | `dark` | the background of the tile: `dark`, `light` or `none` (transparent, with a frame) |
| `flat` | bool | `false` | a flat shape: plain colors, no gradients |
| `frame` | bool | `true` | draw the frame of a light or transparent tile; `false` omits it, for example to place the shapes alone on an own background (as label of a [seal]({{library-seal}})) |
| `label` | string | `""` | a label below the icon |

The outline of the instances is the tile; all parts scale with `size`.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~tile": {...}}`): `tile` (the tile), `shape` (the three shapes), `link` (their connections).
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../examples/lib/pictureicon.png" alt="pictureicon"></p>

```yaml
{{include}{../../../examples/lib/pictureicon.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red), the shapes `tr`, `ci` and `sq` (blue):

<p align="center"><img src="../../examples/lib/pictureiconanchors.png" alt="pictureicon anchors"></p>

```yaml
{{include}{../../../examples/lib/pictureiconanchors.yaml}}
```

## Go

Package [pkg/library](../../pkg/library/pictureicon.go) offers the component for
the Go API ([composer](../../pkg/frontends/composer/README.md)), including
`pictureicon` of the library into the document:

- `library.Pictureicon(d, name...)` adds an instance to the document `d`, `library.NewPictureicon(d, name...)`
  returns one for groups and components (`Append`); `*library.PictureiconInstance` has a
  setter per parameter: `Size`, `Background`, `Flat`, `Frame`, `Label`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../examples/lib/pictureicon.go}}
```
