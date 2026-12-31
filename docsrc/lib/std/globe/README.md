# Library: `globe`

<!-- --- begin doc --- -->
Component `globe`: a globe with the continents, seen from a side or from
a pole, and a grid of meridians and parallels.

```yaml
include: [std/globe]
elements:
  - {type: globe:globe, params: {view: asia, label: World}}
```

The land is drawn from the countries of
[Natural Earth](https://www.naturalearthdata.com) (public domain, 1:50m),
simplified, in an orthographic projection, cut at the horizon; countries
too small for visible land (Malta, Singapore, the island states of the
Pacific, ...) are dots (class `land`); the grid has a meridian every 30° and the parallels
at 30° and 60°. The outline of the instances is the circle of the globe.
The anchors `europe`, `africa`, `asia`, `namerica`, `samerica`,
`australia` and `antarctica` are the middles of the continents in the
view, on the horizon if they are on the far side (for `view: none` the
middle of the globe). Every country of the library
[countries](../countries/README.md) is an anchor too (`germany`,
`unitedStates`, `newZealand`, ..., Australia: the continent `australia`):
its label point, on the horizon if it is on the far side. The generator
`lib/std/globe/gen.js` reads the GeoJSON file of Natural Earth and writes
`globe.yaml`.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~land": {...}}`): `place` (the points of the places), `globe` (the globe), `land` (the
continents), `grid` (the meridians and parallels), `shade` (the shading).

<!-- components -->
**Components**

| component | description |
|---|---|
| `globe:globe` | a globe with continents and a grid |

**`globe:globe`**: a globe with continents and a grid

| parameter | type | default | description |
|---|---|---|---|
| `label` | any | `""` | the label: a text or an element |
| `size` | length | `80` | the diameter |
| `view` | string | `europe` | the side seen: `europe` (Europe and Africa), `asia`, `america`, `australia` (the southern hemisphere), `north` or `south` (from the pole), or `none` (only a grid) |
| `southUp` | bool | `false` | south at the top: the upside down map (for New Zealanders) |
| `meridians` | int | `3` | for view none: the number of meridians on each side of the middle one |
| `parallels` | int | `2` | for view none: the number of parallels on each side of the equator |
| `flat` | bool | `false` | a flat shape: plain colors, without the shading of the sphere |
| `look` | style | `[]` | style of the globe, the sea (fill, stroke, text, ...), overriding the default look |
| `landLook` | style | `[]` | style of the continents |
| `places` | list | `[]` | points at geographic coordinates: `{lat: 49.0069, lon: 8.4037, label: Karlsruhe, name: ka}` (degrees, north and east positive; `label` and `name` optional, the name default `place1`, …): a point (class `place`) with the label to its right, reachable as part (`g.ka`); places on the far side are left out |
| `focus` | any | `""` | a country (`germany`, …) or geographic coordinates `{lat: -33.9, lon: 151.2, label: Sydney}`: the view showing it best is chosen instead of `view`, the anchor `focus` is the country (its label point) or the coordinates, coordinates get a point (class `focus`, the part `focusPoint`) |
| `showCountry` | bool | `false` | with a country as `focus`: the country drawn on the globe (class `focus`, style `focusLook`) |
| `focusLook` | style | `[]` | a style for the country and the point of the focus (default style `focusLook`: crimson) |
| `placeLook` | style | `[]` | a style for the points of the places and their labels (default style `placeLook`: gold points, bold labels) |
| `gridLook` | style | `[]` | style of the grid lines |

Own anchors: `focus`, `europe`, `africa`, `asia`, `namerica`, `samerica`, `australia`, `antarctica`, `afghanistan`, `albania`, `algeria`, `andorra`, `angola`, `antiguaAndBarbuda`, `argentina`, `armenia`, `austria`, `azerbaijan`, `bahamas`, `bahrain`, `bangladesh`, `barbados`, `belarus`, `belgium`, `belize`, `benin`, `bhutan`, `bolivia`, `bosniaAndHerzegovina`, `botswana`, `brazil`, `brunei`, `bulgaria`, `burkinaFaso`, `burundi`, `caboVerde`, `cambodia`, `cameroon`, `canada`, `centralAfricanRepublic`, `chad`, `chile`, `china`, `colombia`, `comoros`, `congo`, `costaRica`, `croatia`, `cuba`, `cyprus`, `czechia`, `denmark`, `djibouti`, `dominica`, `dominicanRepublic`, `drCongo`, `ecuador`, `egypt`, `elSalvador`, `equatorialGuinea`, `eritrea`, `estonia`, `eswatini`, `ethiopia`, `fiji`, `finland`, `france`, `gabon`, `gambia`, `georgia`, `germany`, `ghana`, `greece`, `grenada`, `guatemala`, `guinea`, `guineaBissau`, `guyana`, `haiti`, `honduras`, `hungary`, `iceland`, `india`, `indonesia`, `iran`, `iraq`, `ireland`, `israel`, `italy`, `ivoryCoast`, `jamaica`, `japan`, `jordan`, `kazakhstan`, `kenya`, `kiribati`, `kosovo`, `kuwait`, `kyrgyzstan`, `laos`, `latvia`, `lebanon`, `lesotho`, `liberia`, `libya`, `liechtenstein`, `lithuania`, `luxembourg`, `madagascar`, `malawi`, `malaysia`, `maldives`, `mali`, `malta`, `marshallIslands`, `mauritania`, `mauritius`, `mexico`, `micronesia`, `moldova`, `monaco`, `mongolia`, `montenegro`, `morocco`, `mozambique`, `myanmar`, `namibia`, `nauru`, `nepal`, `netherlands`, `newZealand`, `nicaragua`, `niger`, `nigeria`, `northKorea`, `northMacedonia`, `norway`, `oman`, `pakistan`, `palau`, `palestine`, `panama`, `papuaNewGuinea`, `paraguay`, `peru`, `philippines`, `poland`, `portugal`, `qatar`, `romania`, `russia`, `rwanda`, `saintKittsAndNevis`, `saintLucia`, `saintVincentAndTheGrenadines`, `samoa`, `sanMarino`, `saoTomeAndPrincipe`, `saudiArabia`, `senegal`, `serbia`, `seychelles`, `sierraLeone`, `singapore`, `slovakia`, `slovenia`, `solomonIslands`, `somalia`, `southAfrica`, `southKorea`, `southSudan`, `spain`, `sriLanka`, `sudan`, `suriname`, `sweden`, `switzerland`, `syria`, `taiwan`, `tajikistan`, `tanzania`, `thailand`, `timorLeste`, `togo`, `tonga`, `trinidadAndTobago`, `tunisia`, `turkey`, `turkmenistan`, `tuvalu`, `uganda`, `ukraine`, `unitedArabEmirates`, `unitedKingdom`, `unitedStates`, `uruguay`, `uzbekistan`, `vanuatu`, `vaticanCity`, `venezuela`, `vietnam`, `yemen`, `zambia`, `zimbabwe`.
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/globe.png" alt="globe"></p>

```yaml
{{include}{../../../../examples/lib/globe.yaml}}
```

With `focus` the globe shows a country or a place from the side showing it
best, with the anchor `focus` for an arrow or a label:

<p align="center"><img src="../../../examples/lib/globefocus.png" alt="globe focus"></p>

```yaml
{{include}{../../../../examples/lib/globefocus.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red), the middles of the continents (blue), some countries (orange):

<p align="center"><img src="../../../examples/lib/globeanchors.png" alt="globe anchors"></p>

```yaml
{{include}{../../../../examples/lib/globeanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/globe.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`globe` of the library into the document:

- `library.Globe(d, name...)` adds an instance to the document `d`, `library.NewGlobe(d, name...)`
  returns one for groups and components (`Append`); `*library.GlobeInstance` has a
  setter per parameter: `Label`, `Size`, `View`, `SouthUp`, `Meridians`, `Parallels`, `Flat`, `Look`, `LandLook`, `GridLook`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/globe.go}}
```
