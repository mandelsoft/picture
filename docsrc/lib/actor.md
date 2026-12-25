# Library: `actor`

<!-- --- begin doc --- -->
Component `actor`: a stick figure with a name below it, for persons and
roles: a filled head and thick strokes with round ends.

```yaml
include: [actor]
elements:
  - {type: actor, params: {label: Operator}}
```

| parameter | type | default | meaning |
|-----------|------|---------|---------|
| `label` | any | `""` | the label below the figure: a text or an element |
| `h` | number | `60` | height of the figure (the width and the stroke width follow) |
| `look` | style | `[]` | a style for the color of the figure (`fill` of the head, `stroke` color) and the text |
<!-- --- end doc --- -->

See also: [elements as labels](../README.md#elements-as-labels), [styles](../README.md#styles),
[include and library](../README.md#include-and-library).

![actor](../examples/lib/actor.png)

```yaml
{{include}{../../examples/lib/actor.yaml}}
```
