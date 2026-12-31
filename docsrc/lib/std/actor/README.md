# Library: `actor`

<!-- --- begin doc --- -->
Component `actor`: a stick figure with a name below it, for persons and
roles: a filled head and thick strokes with round ends.

```yaml
include: [std/actor]
elements:
  - {type: actor:actor, params: {label: Operator}}
```

The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~head": {...}}`): `head` (the head), `body` (the body).

<!-- components -->
**Components**

| component | description |
|---|---|
| `actor:actor` | a stick figure with a label |

**`actor:actor`**: a stick figure with a label

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label below the figure: a text or an element |
| `h` | length | `60` | height of the figure (the width and the stroke width follow) |
| `look` | style | `[]` | style of the figure (stroke and fill of the head, text), overriding the default look |

Own anchors: `handL`, `handR`, `footL`, `footR`.
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/actor.png" alt="actor"></p>

```yaml
{{include}{../../../../examples/lib/actor.yaml}}
```

The anchors of an instance: the compass anchors and `c` (red), the parts
`head` and `body`, and `handL`, `handR`, `footL`, `footR`, the outer points of
the arms and legs (the ends of the strokes with their round caps), left and right as seen in the picture (blue). The compass
anchors are those of the bounding box of the figure and its label: with a
label (left) `s` and the lower anchors are below the label and `c` is
lower, without a label (right) they are those of the figure:

<p align="center"><img src="../../../examples/lib/actoranchors.png" alt="actor anchors"></p>

```yaml
{{include}{../../../../examples/lib/actoranchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/actor.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`actor` of the library into the document:

- `library.Actor(d, name...)` adds an instance to the document `d`, `library.NewActor(d, name...)`
  returns one for groups and components (`Append`); `*library.ActorInstance` has a
  setter per parameter: `Label`, `H`, `Look`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/actor.go}}
```
