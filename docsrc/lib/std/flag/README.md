# Library: `flag`

<!-- --- begin doc --- -->
Component `flag`: a waving flag on a pole. Its cloth is any element: a
component, a box with a text, `stripes`, a national flag of the library
[flags](../flags/README.md). The cloth is laid over a wave
([warp]({{warped-shapes}})), its width stretched to `w`; its upper corner at
the pole stays at the top of the pole, the texts of the cloth wave with it
(a text alone: a box without fill and stroke with a text). Like a real
flag the waves grow to the free end, there they get higher and longer, and
the end falls (`droop`). Flying to the left (`side: left`) the flag shows
its back side: the cloth mirrored, its hoist at the pole (`back: false`
keeps it readable, its hoist at the end). `stripes` draws a rectangle of
stripes of equal width.

```yaml
include: [std/flag]
elements:
  - {type: flag:flag, params: {cloth: {type: box, size: [90, 60], fill: gold, text: Hello}}}
  - {type: flag:flag, params: {cloth: {type: flag:stripes, params: {colors: [black, red, gold]}}, side: left}}
```

The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~pole": {...}}`): `pole`, `knob`, `cloth` (of the flag), `stripe` (the stripes of a cloth of stripes).

<!-- components -->
**Components**

| component | description |
|---|---|
| `flag:flag` | a waving flag on a pole, any element as cloth |
| `flag:stripes` | a rectangle of stripes of equal width |

**`flag:flag`**: a waving flag on a pole, any element as cloth

| parameter | type | default | description |
|---|---|---|---|
| `cloth` | element | `{type: box, size: [90, 60], fill: white}` | the cloth: a component, a box with a text, `stripes`, a national flag of flags or any other element |
| `w` | length | `90` | width of the cloth along the wave |
| `waves` | number | `1.5` | number of waves along the cloth |
| `wave` | length | `7` | height of the waves at the end of the cloth (0: a flat cloth), less at the pole; a high cloth needs low waves, else it folds |
| `droop` | length | `8` | how far the end of the cloth falls |
| `side` | string | `right` | the side the flag flies to: right or left |
| `back` | bool | `true` | flying to the left, show the back side: the cloth mirrored, its hoist at the pole like at a real flag (false: readable, its hoist at the end) |
| `pole` | length | `160` | height of the pole (0 without pole) |
| `poleColor` | color | `gray` | color of the pole |
| `look` | style | `[]` | style of the pole (fill, stroke), overriding the default look |
| `flat` | bool | `false` | a flat shape: plain colors without gradients |

**`flag:stripes`**: a rectangle of stripes of equal width

| parameter | type | default | description |
|---|---|---|---|
| `colors` | list |  | the colors of the stripes |
| `vertical` | bool | `false` | vertical stripes (from left to right), else horizontal ones (from top to bottom) |
| `w` | length | `90` | width of the cloth along the wave |
| `h` | length | `60` | height |
<!-- /components -->
<!-- --- end doc --- -->

See also: [warped shapes]({{warped-shapes}}), [include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/flag.png" alt="flag"></p>

```yaml
{{include}{../../../../examples/lib/flag.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red), the parts `pole`, `knob` and `cloth` (blue):

<p align="center"><img src="../../../examples/lib/flaganchors.png" alt="flag anchors"></p>

```yaml
{{include}{../../../../examples/lib/flaganchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/flag.go) offers the components for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`flag` of the library into the document:

- `library.Flag(d, name...)` adds a flag to the document `d`, `library.NewFlag(d, name...)`
  returns one for groups and components (`Append`); `*library.FlagInstance` has a
  setter per parameter: `Cloth`, `W`, `Waves`, `Wave`, `Droop`, `Side`, `Back`, `Pole`, `PoleColor`, `Look`, `Flat`.
- `library.Stripes(d, name...)` adds stripes (setters `Colors`, `Vertical`, `W`, `H`).

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/flag.go}}
```
