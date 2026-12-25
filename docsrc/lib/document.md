# Library: `document`

<!-- --- begin doc --- -->
Component `document`: a sheet with a wavy bottom edge (the document
symbol of flow charts) and a text, optionally with further sheets behind it.

```yaml
include: [document]
elements:
  - {type: document, params: {label: Copies, stack: 2}}
```

| parameter | type | default | meaning |
|-----------|------|---------|---------|
| `label` | any | `""` | the label: a text or an element |
| `w`, `h` | number | `100`, `70` | width and height |
| `wave` | number | `0.12` | height of the wave as fraction of the height |
| `stack` | number | `0` | number of sheets drawn behind the document |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |

The outline of the instances is the outline of the front sheet.
<!-- --- end doc --- -->

See also: [elements as labels](../README.md#elements-as-labels), [styles](../README.md#styles),
[include and library](../README.md#include-and-library).

![document](../examples/lib/document.png)

```yaml
{{include}{../../examples/lib/document.yaml}}
```
