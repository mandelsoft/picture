# Library: `prohibition`

<!-- --- begin doc --- -->
Component `prohibition`: a prohibition sign, a red ring with a bar across
a symbol.

```yaml
include: [std/prohibition]
elements:
  - {type: prohibition:prohibition, params: {label: {type: text, text: {value: P, size: 40, bold: true}}}}
```

The symbol is drawn in the inner circle, under the bar. Without `size` the
sign grows so that the symbol fits into the inner circle (the component
declares it as `fit: {size: size, labelOutline: room}`, see
[Size from the label]({{autosize}})); `fit: false` at the instance keeps
the default size. The outline of the instances is the outer circle. The
parts have [classes]({{classes}}) to change them from outside with
restyle: `ring`, `room` (the inner circle) and `bar`.

<!-- components -->
**Components**

| component | description |
|---|---|
| `prohibition:prohibition` | a prohibition sign with a symbol |

**`prohibition:prohibition`**: a prohibition sign with a symbol

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the symbol: a text or an element |
| `size` | length | `80` | the diameter of the sign |
| `color` | color | `#d0021b` | the color of the ring and the bar |
| `bar` | bool | `true` | the bar across the symbol (without it a ring, like a mandatory sign) |
| `look` | style | `[]` | a style (or a style specification) for the inner circle and the text, overriding the default look |
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/prohibition.png" alt="prohibition"></p>

```yaml
{{include}{../../../../examples/lib/prohibition.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/prohibition.go) offers the component
for the Go API ([composer](../../../pkg/frontends/composer/README.md)),
including `prohibition` of the library into the document:

- `library.Prohibition(d, name...)` adds an instance to the document `d`,
  `library.NewProhibition(d, name...)` returns one for groups and components
  (`Append`); `*library.ProhibitionInstance` has a setter per parameter:
  `Label`, `Size`, `Color`, `Bar`, `Look`.

All setters accept values and expressions (`composer.MustEval("size * 2")`),
see [Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/prohibition.go}}
```
