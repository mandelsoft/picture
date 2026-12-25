# Library: `heart`

<!-- --- begin doc --- -->
Component `heart`: a heart with a text.

```yaml
include: [heart]
elements:
  - {type: heart, params: {label: love}}
```

| parameter | type | default | meaning |
|-----------|------|---------|---------|
| `label` | any | `""` | the label: a text or an element |
| `w`, `h` | number | `80`, `72` | width and height |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |

The outline of the instances is the outline of the heart.
<!-- --- end doc --- -->

See also: [elements as labels](../README.md#elements-as-labels), [styles](../README.md#styles),
[include and library](../README.md#include-and-library).

![heart](../examples/lib/heart.png)

```yaml
{{include}{../../examples/lib/heart.yaml}}
```
