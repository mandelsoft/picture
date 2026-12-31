# Library: `note`

<!-- --- begin doc --- -->
Component `note`: a note with a folded corner and a text.

```yaml
include: [std/note]
elements:
  - {type: note:note, params: {label: remember the milk}}
```

The folded corner is drawn with the look of the note, darkened. The outline
of the instances is the outline of the note.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~sheet": {...}}`): `sheet` (the sheet), `fold` (the folded corner).

<!-- components -->
**Components**

| component | description |
|---|---|
| `note:note` | a note with a folded corner and a text |

**`note:note`**: a note with a folded corner and a text

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label: a text or an element |
| `w` | length | `100` | width |
| `h` | length | `60` | height |
| `fold` | length | `14` | size of the folded corner |
| `look` | style | `[]` | a style (or a style specification) for fill, stroke and text, overriding the default look |
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/note.png" alt="note"></p>

```yaml
{{include}{../../../../examples/lib/note.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="../../../examples/lib/noteanchors.png" alt="note anchors"></p>

```yaml
{{include}{../../../../examples/lib/noteanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/note.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`note` of the library into the document:

- `library.Note(d, name...)` adds an instance to the document `d`, `library.NewNote(d, name...)`
  returns one for groups and components (`Append`); `*library.NoteInstance` has a
  setter per parameter: `Label`, `W`, `H`, `Fold`, `Look`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/note.go}}
```
