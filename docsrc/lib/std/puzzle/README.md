# Library: `puzzle`

<!-- --- begin doc --- -->
Component `puzzle`: a jigsaw puzzle of an element, cut into `cols` x
`rows` pieces, with the local component `piece` for a single piece. As
element it draws the complete puzzle; a [scope from the
component]({{scopes-from-components}}) (or an instance with
[`scope`]({{scopes-from-components}})) makes its pieces usable:

```yaml
include: [std/puzzle]
elements:
  - {type: scope, name: logo, from: puzzle:puzzle, params: {content: {type: pictureicon:pictureicon, params: {size: 200}}}}
  - {type: "logo:piece", params: {x: 1, y: 2}, rotate: 30}
```

The parameters of `piece` are `x` and `y`, the column and the row (from the
left and the top, `0` is the first). A connector is a number: `1` to `10`
selects one of ten forms, the sign its direction (positive: to the right
or down, the tab belongs to the left or upper piece), `0` a straight side.
The ten tabs differ in the place on the side, the width of the neck, the
size and the roundness of the head and its shift (bent tabs), the ten waves
in the length and the height of the waves. The place of the tabs stays
close to the middle of the side, so the blanks of two sides never meet at
a corner. Only the corners of the pieces lie on the grid: the sides with
tabs are bent beside the neck (`bow`), the sides at the border of the
puzzle stay straight.
Without `vertical` and `horizontal` a fixed random choice is taken. The
connectors are defined in units of the smaller side of a piece, so they
keep their form for any size and proportion of the pieces.

The pieces are the content clipped ([crop]({{crop}})) by their outline:
the outline of an instance is that of the piece (for shadows, lines
ending at it). The compass anchors and `c` (also `core`) are those of the
rectangle of the grid, not of the outline with the connectors: neighbours
join with `at: a.e, anchor: w`, also turned. The connectors have the
anchors `jointN`, `jointE`, `jointS`, `jointW` (the middle of the
connector on the side of the rectangle) and `tipN`, `tipE`, `tipS`,
`tipW` (the outer edge of a tab, the inner edge of a blank; the crest of a
wave next to the middle); a straight side has both in its middle. Like every instance a piece
(and the complete puzzle) can be scaled with `scale`. The piece has the
[class]({{classes}}) `piece`.

<!-- components -->
**Components**

| component | description |
|---|---|
| `puzzle:puzzle` | a jigsaw puzzle of an element, with the local component piece |
| `puzzle:puzzle` › `piece` | the piece x, y of the puzzle (from the left and the top) |

**`puzzle:puzzle`**: a jigsaw puzzle of an element, with the local component piece

| parameter | type | default | description |
|---|---|---|---|
| `content` | any | `""` | the element cut into pieces (default a gradient of 160 x 160) |
| `w` | length | `0` | the width of the content (default: measured, without content 160) |
| `h` | length | `0` | the height of the content (default: measured, without content 160) |
| `cols` | number | `4` | the number of pieces in a row |
| `rows` | number | `4` | the number of pieces in a column |
| `form` | any | `tabs` | the connectors: `tabs` (the usual tabs and blanks) or `waves` (wavy sides) |
| `vertical` | any | `[]` | the connectors between the columns: rows lists of cols-1 numbers, 1..10 the form, the sign the direction (positive: to the right), 0 a straight side; default a fixed random choice |
| `horizontal` | any | `[]` | the connectors between the rows: rows-1 lists of cols numbers (positive: down) |
| `border` | any | `0.8 #00000080` | the stroke of the outlines of the pieces (also dashed or dotted), `none`: no outlines |
| `gap` | length | `0` | the distance of the pieces in the complete puzzle |
| `bow` | number | `0.03` | the bend of the shoulders of the tabs (beside the neck, away from the tab; in units of the shorter side of a piece, different for the forms), `0`: straight |

Local components: `piece`.

**`puzzle:puzzle` › `piece`**: the piece x, y of the puzzle (from the left and the top)

A local component of `puzzle:puzzle`: usable through a scope of it (`{type: scope, name: s, from: …}` or an instance with `scope: s`) as `s:piece`, seeing the parameters of the enclosing component.

| parameter | type | default | description |
|---|---|---|---|
| `x` | number | `0` | the column of the piece (0: the first) |
| `y` | number | `0` | the row of the piece (0: the first) |

Own anchors: `core`, `c`, `n`, `s`, `e`, `w`, `ne`, `nw`, `se`, `sw`, `jointN`, `jointE`, `jointS`, `jointW`, `tipN`, `tipE`, `tipS`, `tipW`.
<!-- /components -->
<!-- --- end doc --- -->

See also: [local components]({{local-components}}), [scopes from components]({{scopes-from-components}}),
[crop]({{crop}}), [include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/puzzle.png" alt="puzzle"></p>

```yaml
{{include}{../../../../examples/lib/puzzle.yaml}}
```

The anchors of a piece: on the rectangle of the grid (red), of the
connectors (green, blue), neighbours joined by them:

<p align="center"><img src="../../../examples/lib/puzzleanchors.png" alt="puzzle anchors"></p>

```yaml
{{include}{../../../../examples/lib/puzzleanchors.yaml}}
```
