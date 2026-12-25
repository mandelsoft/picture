# Library: `cloud`

<!-- --- begin doc --- -->
Component `cloud`: a cloud with a flat bottom and a text, for example for
networks or services. The top consists of puffs of different size following
a height profile: the heights of the left side, the middle and the right side
are given relative to each other (the highest point gets the height `h`),
the middle lies at the fraction `peak` of the width. `shape` selects the
variant: `puffs` (the default), `round` (the pictogram of a ring of lobes,
also at the bottom) or `flat` (the pictogram of three lobes, small left,
large in the middle and medium right, with a straight bottom edge).

```yaml
include: [cloud]
elements:
  - {name: c, type: cloud, params: {label: Internet}}
  - {type: arrow, from: (0;0), to: c.*}     # ends at the outline of the cloud
```

| parameter | type | default | meaning |
|-----------|------|---------|---------|
| `label` | any | `""` | the label: a text or an element |
| `w`, `h` | number | `140`, `80` | width and height |
| `left` | number | `0.6` | height of the left side (relative; `flat`: size of the left lobe) |
| `top` | number | `1` | height of the middle (relative) |
| `right` | number | `0.85` | height of the right side (relative; `flat`: size of the right lobe) |
| `peak` | number | `0.4` | position of the middle as fraction of the width from the left (`0.4` or `40%`; not for `round`) |
| `shape` | string | `puffs` | the variant: `puffs`, `round` or `flat` |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |

The outline of the instances is the outline of the cloud: clip mode and the
compass anchors (`c.n`, `c.@30`, …) refer to it.
<!-- --- end doc --- -->

See also: [elements as labels](../README.md#elements-as-labels), [styles](../README.md#styles),
[include and library](../README.md#include-and-library).

![cloud](../examples/lib/cloud.png)

```yaml
{{include}{../../examples/lib/cloud.yaml}}
```
