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
| `h` | length | `60` | height of the figure (the width and the stroke width follow) |
| `look` | style | `[]` | a style for the color of the figure (`fill` of the head, `stroke` color) and the text |
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../examples/lib/actor.png" alt="actor"></p>

```yaml
{{include}{../../../examples/lib/actor.yaml}}
```

## Go

Package [pkg/library](../../pkg/library/actor.go) offers the component for
the Go API ([composer](../../pkg/frontends/composer/README.md)), including
`actor` of the library into the document:

- `library.Actor(d, name...)` adds an instance to the document `d`, `library.NewActor(d, name...)`
  returns one for groups and components (`Append`); `*library.ActorInstance` has a
  setter per parameter: `Label`, `H`, `Look`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../examples/lib/actor.go}}
```
