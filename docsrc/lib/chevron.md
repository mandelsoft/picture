# Library: `chevron`

<!-- --- begin doc --- -->
Component `chevron`: an arrow shaped block with a text, for the steps of a
process. In a flow with the gap `-depth * h` the chevrons fit into each
other; the first one of a row gets a flat left side with `first: true`.

```yaml
include: [chevron]
gap: -8
elements:
  - {type: chevron, params: {label: Plan, first: true}}
  - {type: chevron, params: {label: Build}}
```

| parameter | type | default | meaning |
|-----------|------|---------|---------|
| `label` | any | `""` | the label: a text or an element |
| `w`, `h` | number | `110`, `44` | width and height |
| `depth` | number | `0.4` | depth of the point (and the notch) as fraction of the height |
| `first` | bool | `false` | flat left side, for the first step of a row |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |

The outline of the instances is the outline of the chevron.
<!-- --- end doc --- -->

See also: [elements as labels](../README.md#elements-as-labels), [styles](../README.md#styles),
[include and library](../README.md#include-and-library).

![chevron](../examples/lib/chevron.png)

```yaml
{{include}{../../examples/lib/chevron.yaml}}
```
