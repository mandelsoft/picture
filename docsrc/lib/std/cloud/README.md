# Library: `cloud`

<!-- --- begin doc --- -->
Component `cloud`: a cloud with a flat bottom and a text, for example for
networks or services. The top consists of puffs of different size following
a height profile: the heights of the left side, the middle and the right side
are given relative to each other (the highest point gets the height `h`),
the middle lies at the fraction `peak` of the width. `shape` selects the
variant: `puffs` (the default), `round` (the pictogram of a ring of lobes,
also at the bottom), `flat` (the pictogram of three lobes, small left,
large in the middle and medium right, with a straight bottom edge) or
`classic` (the familiar cloud of presentation programs: lobes all around
with small creases between them; `creases: false` omits the creases).

```yaml
include: [std/cloud]
elements:
  - {name: c, type: cloud:cloud, params: {label: Internet}}
  - {type: arrow, from: (0;0), to: c.*}     # ends at the outline of the cloud
```

The outline of the instances is the outline of the cloud: clip mode and the
compass anchors (`c.n`, `c.@30`, …) refer to it. The anchors `lobe1`,
`lobe2`, … are the outermost points of the lobes, clockwise starting with
the top one (like the vertices of shapes),
for example to attach lines or labels to a puff.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~cloud": {...}}`): `cloud` (the outline), `crease` (the creases of the classic cloud).

<!-- components -->
**Components**

| component | description |
|---|---|
| `cloud:cloud` | a cloud with a text |

**`cloud:cloud`**: a cloud with a text

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label of the cloud: a text or an element |
| `w` | length | `140` | width |
| `h` | length | `80` | height |
| `left` | number | `0.6` | height of the left side (relative; `flat`: size of the left lobe) |
| `top` | number | `1` | height of the middle (relative) |
| `right` | number | `0.85` | height of the right side (relative; `flat`: size of the right lobe) |
| `peak` | number | `0.4` | position of the middle as fraction of the width from the left (`0.4` or `40%`; not for `round`) |
| `shape` | string | `puffs` | the variant: puffs (puffs of different size, flat bottom), round (pictogram of three lobes with a rounded bottom), flat (pictogram with a straight bottom edge) or classic (lobes all around with creases) |
| `creases` | bool | `true` | classic: draw the small creases between the lobes |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |
| `flat` | bool | `false` | a flat shape: plain colors without gradients |
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/cloud.png" alt="cloud"></p>

```yaml
{{include}{../../../../examples/lib/cloud.yaml}}
```

The classic cloud with a fill, with shadow and glow of the look (the
creases get no shadow and glow of their own) and of the whole instance,
below projected onto a cylinder:

<p align="center"><img src="../../../examples/lib/cloudlooks.png" alt="cloud looks"></p>

```yaml
{{include}{../../../../examples/lib/cloudlooks.yaml}}
```

The anchors of the shapes: the compass anchors on the outline (red) and
`lobe1`, `lobe2`, ... the outermost points of the lobes, clockwise starting
with the top one (blue: 5 for `puffs`, 7 for `round`, 3 for `flat`, 11 for `classic`):

<p align="center"><img src="../../../examples/lib/cloudanchors.png" alt="cloud anchors"></p>

```yaml
{{include}{../../../../examples/lib/cloudanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/cloud.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`cloud` of the library into the document:

- `library.Cloud(d, name...)` adds an instance to the document `d`, `library.NewCloud(d, name...)`
  returns one for groups and components (`Append`); `*library.CloudInstance` has a
  setter per parameter: `Label`, `W`, `H`, `Left`, `Top`, `Right`, `Peak`, `Shape`, `Creases`, `Look`, `Flat`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/cloud.go}}
```
