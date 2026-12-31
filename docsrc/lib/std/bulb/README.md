# Library: `bulb`

<!-- --- begin doc --- -->
Component `bulb`: a light bulb with a text, optionally with rays around
it, for example for an idea.

```yaml
include: [std/bulb]
elements:
  - {type: bulb:bulb, params: {label: Idea, rays: true, glow: true}}
```

The outline of the instances is the outline of the glass, so lines attach
to it; `light` is the middle of the glass, `base` the bottom of the screw
base.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~glass": {...}}`): `glass` (the glass), `base` (the
screw base), `ray` (the rays).

<!-- components -->
**Components**

| component | description |
|---|---|
| `bulb:bulb` | a light bulb with a text, optionally with rays |

**`bulb:bulb`**: a light bulb with a text, optionally with rays

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label: a text or an element |
| `size` | length | `80` | the width of the glass (the height is 1.5 times it) |
| `lit` | bool | `true` | a lit (yellow) or an unlit (grey) bulb |
| `rays` | bool | `false` | rays around the glass |
| `count` | int | `9` | the number of rays (over the upper three quarters) |
| `glow` | bool | `false` | the glass and the rays glow |
| `flat` | bool | `false` | a flat shape: plain colors without gradients |
| `ray` | any | `""` | an element as ray instead of a line: centered on the ray, rotated with it (its top pointing outward), for example a star |
| `rayGap` | length | `7` | the distance of the rays from the glass (for size 64, scaled with size) |
| `rayLength` | length | `13` | the length of the rays (for size 64, scaled with size) |
| `look` | style | `[]` | style of the glass (fill, stroke, text, ...), overriding the default look |
| `rayLook` | style | `[]` | style of the rays |

Own anchors: `light`, `base`.
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/bulb.png" alt="bulb"></p>

```yaml
{{include}{../../../../examples/lib/bulb.yaml}}
```

The anchors of an instance: the compass anchors on the outline of the glass
and `c` (red), `light` and `base` (blue):

<p align="center"><img src="../../../examples/lib/bulbanchors.png" alt="bulb anchors"></p>

```yaml
{{include}{../../../../examples/lib/bulbanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/bulb.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`bulb` of the library into the document:

- `library.Bulb(d, name...)` adds an instance to the document `d`, `library.NewBulb(d, name...)`
  returns one for groups and components (`Append`); `*library.BulbInstance` has a
  setter per parameter: `Label`, `Size`, `Lit`, `Rays`, `Count`, `Glow`, `Flat`, `Ray`, `RayGap`, `RayLength`, `Look`, `RayLook`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/bulb.go}}
```
