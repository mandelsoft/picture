# Library: `database`

<!-- --- begin doc --- -->
Component `database`: a cylinder with a text, the usual symbol of a database.

```yaml
include: [std/database]
elements:
  - {name: db, type: database:database, params: {label: Orders}}
```

The outline of the instances is the outline of the cylinder.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~body": {...}}`): `body` (the cylinder), `top` (its top).

<!-- components -->
**Components**

| component | description |
|---|---|
| `database:database` | a database cylinder with a text |

**`database:database`**: a database cylinder with a text

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label: a text or an element |
| `w` | length | `80` | width |
| `h` | length | `90` | height |
| `rim` | number | `0.12` | height of the elliptic rim as fraction of the height |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |
| `flat` | bool | `false` | a flat shape: plain colors without gradients |
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/database.png" alt="database"></p>

```yaml
{{include}{../../../../examples/lib/database.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="../../../examples/lib/databaseanchors.png" alt="database anchors"></p>

```yaml
{{include}{../../../../examples/lib/databaseanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/database.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`database` of the library into the document:

- `library.Database(d, name...)` adds an instance to the document `d`, `library.NewDatabase(d, name...)`
  returns one for groups and components (`Append`); `*library.DatabaseInstance` has a
  setter per parameter: `Label`, `W`, `H`, `Rim`, `Look`, `Flat`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/database.go}}
```
