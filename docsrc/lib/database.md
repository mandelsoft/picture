# Library: `database`

<!-- --- begin doc --- -->
Component `database`: a cylinder with a text, the usual symbol of a database.

```yaml
include: [database]
elements:
  - {name: db, type: database, params: {label: Orders}}
```

| parameter | type | default | meaning |
|-----------|------|---------|---------|
| `label` | any | `""` | the label: a text or an element |
| `w`, `h` | number | `80`, `90` | width and height |
| `rim` | number | `0.12` | height of the elliptic rim as fraction of the height |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |

The outline of the instances is the outline of the cylinder.
<!-- --- end doc --- -->

See also: [elements as labels](../README.md#elements-as-labels), [styles](../README.md#styles),
[include and library](../README.md#include-and-library).

![database](../examples/lib/database.png)

```yaml
{{include}{../../examples/lib/database.yaml}}
```
