# Library: `note`

<!-- --- begin doc --- -->
Component `note`: a note with a folded corner and a text.

```yaml
include: [note]
elements:
  - {type: note, params: {label: remember the milk}}
```

| parameter | type | default | meaning |
|-----------|------|---------|---------|
| `label` | any | `""` | the label: a text or an element |
| `w`, `h` | number | `100`, `60` | width and height |
| `fold` | number | `14` | size of the folded corner |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |

The folded corner is drawn with the look of the note, darkened. The outline
of the instances is the outline of the note.
<!-- --- end doc --- -->

See also: [elements as labels](../README.md#elements-as-labels), [styles](../README.md#styles),
[include and library](../README.md#include-and-library).

![note](../examples/lib/note.png)

```yaml
{{include}{../../examples/lib/note.yaml}}
```
