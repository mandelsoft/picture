# Library: `callout`

<!-- --- begin doc --- -->
Component `callout`: a speech bubble with a tail and a text.

```yaml
include: [callout, actor]
elements:
  - {name: a, type: actor, params: {label: Alice}}
  - {type: callout, params: {label: Hello!}, at: a.ne, anchor: sw}
```

| parameter | type | default | meaning |
|-----------|------|---------|---------|
| `label` | any | `""` | the label: a text or an element |
| `w`, `h` | number | `110`, `50` | width and height of the bubble (without the tail) |
| `tail` | number | `0.3` | position of the tail as fraction of the width from the left (0.15 … 0.85) |
| `length` | number | `18` | length of the tail |
| `lean` | number | `-10` | horizontal offset of the tip of the tail (negative: to the left) |
| `radius` | number | `10` | corner radius |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |

The outline of the instances is the outline of the bubble with the tail:
with `at: x.ne, anchor: sw` (`tail` left) or `at: x.nw, anchor: se`
(`tail` right, positive `lean`) it speaks for the element `x`.
<!-- --- end doc --- -->

See also: [elements as labels](../README.md#elements-as-labels), [styles](../README.md#styles),
[include and library](../README.md#include-and-library).

![callout](../examples/lib/callout.png)

```yaml
{{include}{../../examples/lib/callout.yaml}}
```
