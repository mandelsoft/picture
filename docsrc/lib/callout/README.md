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
| `w`, `h` | length | `110`, `50` | width and height of the bubble (without the tail) |
| `tail` | number | `0.3` | position of the tail as fraction of the width from the left (0.15 … 0.85) |
| `length` | length | `18` | length of the tail |
| `lean` | length | `-10` | horizontal offset of the tip of the tail (negative: to the left) |
| `radius` | length | `10` | corner radius |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |

The outline of the instances is the outline of the bubble with the tail:
with `at: x.ne, anchor: sw` (`tail` left) or `at: x.nw, anchor: se`
(`tail` right, positive `lean`) it speaks for the element `x`.
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../examples/lib/callout.png" alt="callout"></p>

```yaml
{{include}{../../../examples/lib/callout.yaml}}
```

## Go

Package [pkg/library](../../pkg/library/callout.go) offers the component for
the Go API ([composer](../../pkg/frontends/composer/README.md)), including
`callout` of the library into the document:

- `library.Callout(d, name...)` adds an instance to the document `d`, `library.NewCallout(d, name...)`
  returns one for groups and components (`Append`); `*library.CalloutInstance` has a
  setter per parameter: `Label`, `W`, `H`, `Tail`, `Length`, `Lean`, `Radius`, `Look`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../examples/lib/callout.go}}
```
