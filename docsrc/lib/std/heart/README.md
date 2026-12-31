# Library: `heart`

<!-- --- begin doc --- -->
Component `heart`: a heart with a text.

```yaml
include: [std/heart]
elements:
  - {type: heart:heart, params: {label: love}}
```

The outline of the instances is the outline of the heart.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~heart": {...}}`): `heart` (the shape).

<!-- components -->
**Components**

| component | description |
|---|---|
| `heart:heart` | a heart with a text |

**`heart:heart`**: a heart with a text

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label: a text or an element |
| `w` | length | `80` | width |
| `h` | length | `72` | height |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |
| `flat` | bool | `false` | a flat shape: plain colors without gradients |
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/heart.png" alt="heart"></p>

```yaml
{{include}{../../../../examples/lib/heart.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="../../../examples/lib/heartanchors.png" alt="heart anchors"></p>

```yaml
{{include}{../../../../examples/lib/heartanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/heart.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`heart` of the library into the document:

- `library.Heart(d, name...)` adds an instance to the document `d`, `library.NewHeart(d, name...)`
  returns one for groups and components (`Append`); `*library.HeartInstance` has a
  setter per parameter: `Label`, `W`, `H`, `Look`, `Flat`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/heart.go}}
```
