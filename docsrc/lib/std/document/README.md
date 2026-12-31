# Library: `document`

<!-- --- begin doc --- -->
Component `document`: a sheet with a wavy bottom edge (the document
symbol of flow charts) and a text, optionally with further sheets behind it.

```yaml
include: [std/document]
elements:
  - {type: document:document, params: {label: Copies, stack: 2}}
```

The outline of the instances is the outline of the front sheet.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~sheet": {...}}`): `sheet` (the sheets), `back` (the sheets behind the front one).

<!-- components -->
**Components**

| component | description |
|---|---|
| `document:document` | a document with a wavy bottom edge and a text |

**`document:document`**: a document with a wavy bottom edge and a text

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label: a text or an element |
| `w` | length | `100` | width |
| `h` | length | `70` | height |
| `wave` | number | `0.12` | height of the wave as fraction of the height |
| `stack` | number | `0` | number of sheets drawn behind the document |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/document.png" alt="document"></p>

```yaml
{{include}{../../../../examples/lib/document.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="../../../examples/lib/documentanchors.png" alt="document anchors"></p>

```yaml
{{include}{../../../../examples/lib/documentanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/document.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`document` of the library into the document:

- `library.Document(d, name...)` adds an instance to the document `d`, `library.NewDocument(d, name...)`
  returns one for groups and components (`Append`); `*library.DocumentInstance` has a
  setter per parameter: `Label`, `W`, `H`, `Wave`, `Stack`, `Look`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/document.go}}
```
