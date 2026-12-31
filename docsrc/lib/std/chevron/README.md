# Library: `chevron`

<!-- --- begin doc --- -->
Component `chevron`: an arrow shaped block with a text, for the steps of a
process. In a flow with the gap `-depth * h` the chevrons fit into each
other; the first one of a row gets a flat left side with `first: true`.

```yaml
include: [std/chevron]
gap: -8
elements:
  - {type: chevron:chevron, params: {label: Plan, first: true}}
  - {type: chevron:chevron, params: {label: Build}}
```

The outline of the instances is the outline of the chevron.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~chevron": {...}}`): `chevron` (the shape).

<!-- components -->
**Components**

| component | description |
|---|---|
| `chevron:chevron` | an arrow shaped process step with a text |

**`chevron:chevron`**: an arrow shaped process step with a text

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label: a text or an element |
| `w` | length | `110` | width |
| `h` | length | `44` | height |
| `depth` | number | `0.4` | depth of the point (and the notch) as fraction of the height |
| `first` | bool | `false` | flat left side (the first step of a row) |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |
| `flat` | bool | `false` | a flat shape: plain colors without gradients |
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/chevron.png" alt="chevron"></p>

```yaml
{{include}{../../../../examples/lib/chevron.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="../../../examples/lib/chevronanchors.png" alt="chevron anchors"></p>

```yaml
{{include}{../../../../examples/lib/chevronanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/chevron.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`chevron` of the library into the document:

- `library.Chevron(d, name...)` adds an instance to the document `d`, `library.NewChevron(d, name...)`
  returns one for groups and components (`Append`); `*library.ChevronInstance` has a
  setter per parameter: `Label`, `W`, `H`, `Depth`, `First`, `Look`, `Flat`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/chevron.go}}
```
