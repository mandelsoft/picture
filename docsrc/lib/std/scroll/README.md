# Library: `scroll`

<!-- --- begin doc --- -->
Component `scroll`: a sheet of parchment rolled up at two ends, with a text,
shaped like the scroll shapes of presentation programs.
`orient` selects where the rolls are: `vertical` (the default: at the top
and the bottom) or `horizontal` (left and right). The text is wrapped to the
free part of the sheet.

```yaml
include: [std/scroll, std/seal]
elements:
  - {name: s, type: scroll:scroll, params: {label: Charter}}
  - {type: seal:seal, params: {label: P}, at: s.roll2}
```

The outline of the instances is the outline of sheet and rolls, the compass
anchors lie on it. The anchors `roll1` (the upper or left roll) and `roll2`
(the lower or right roll) are the middles of the rolls, for example for a
[seal](../seal/README.md). The element `area` is the visible part of the
sheet between the rolls (not drawn: to the inner sides of rolls above the
sheet, to the axes of rolls below it), its anchors are those of the free
area, for example its corners `s.area.nw`, `s.area.ne`, `s.area.se` and
`s.area.sw`. The other elements of the component are private. The edges of the sheet continue around the ends
of the rolls into the spirals of the rolled sheet, both rolls show the same
end (`side`, as seen a bit from that side).

<p align="center"><img src="../../../examples/lib/scrollanchors.png" alt="scroll anchors"></p>

```yaml
{{include}{../../../../examples/lib/scrollanchors.yaml}}
```
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~sheet": {...}}`): `sheet` (the sheet), `roll` (the rolls), `edge` (their edges).

<!-- components -->
**Components**

| component | description |
|---|---|
| `scroll:scroll` | a rolled sheet of parchment with a text |

**`scroll:scroll`**: a rolled sheet of parchment with a text

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label: a text or an element |
| `w` | length | `140` | width |
| `h` | length | `170` | height |
| `roll` | length | `24` | diameter of the rolls |
| `side` | string | `start` | the end of the rolls that shows: start (left of a vertical, bottom of a horizontal scroll) or end (right or top) |
| `roll1` | string | `above` | the upper (left) and the lower (right) roll: `above` the sheet (in front of it, starting at the side of the sheet, reaching beyond the other side by its diameter; at its end the sheet runs over its outer side and curls into it) or `below` it (behind the sheet, which runs around its outer side; its end shows beyond the side) |
| `roll2` | string | `below` | the upper (left) and the lower (right) roll: `above` the sheet (in front of it, starting at the side of the sheet, reaching beyond the other side by its diameter; at its end the sheet runs over its outer side and curls into it) or `below` it (behind the sheet, which runs around its outer side; its end shows beyond the side) |
| `orient` | string | `vertical` | where the rolls are: vertical (top and bottom) or horizontal (left and right) |
| `look` | style | `[]` | style of the sheet (fill, stroke, text, ...), overriding the default look |
| `flat` | bool | `false` | a flat shape: plain colors without gradients |
| `rollLook` | style | `[]` | style of the rolls, overriding the default look of the rolls |

Own anchors: `roll1`, `roll2`.
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/scroll.png" alt="scroll"></p>

```yaml
{{include}{../../../../examples/lib/scroll.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/scroll.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`scroll` of the library into the document:

- `library.Scroll(d, name...)` adds an instance to the document `d`, `library.NewScroll(d, name...)`
  returns one for groups and components (`Append`); `*library.ScrollInstance` has a
  setter per parameter: `Label`, `W`, `H`, `Roll`, `Orient`, `Look`, `Flat`, `RollLook`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/scroll.go}}
```
