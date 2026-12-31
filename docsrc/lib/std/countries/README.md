# Library: `countries`

<!-- --- begin doc --- -->
The outlines of the countries as components, named like the national flags
of the library [flags](../flags/README.md) (`germany`, `unitedKingdom`,
`unitedStates`, ...): the Admin 0 countries of
[Natural Earth](https://www.naturalearthdata.com) (public domain, 1:50m,
small countries like Luxembourg or Liechtenstein from 1:10m), simplified. Every country is drawn in a projection around its middle, its
larger extent is `size`; small far away parts (overseas territories,
remote islands) are left out, the United States are the lower 48 (without
Alaska and Hawaii). The smallest states (Monaco, Vatican City, San Marino)
have only a few points even at 1:10m. Included with a name, `countries:germany` is
available, also next to the flags of the same names.

```yaml
include: [std/countries]
elements:
  - {type: countries:germany, params: {size: 120, label: DE}}
  - {type: "countries:${countryCodes['FR']}"}
```

The variable `countryCodes` maps the ISO 3166-1 alpha-2 codes of the
countries (Kosovo: `XK`) to their names: `type: "countries:${countryCodes['FR']}"`,
`has(countryCodes, code)` tests for a country. The outline of the
instances is the outline of the country, the anchor `label` a point inside
it for a label (the label point of Natural Earth), the anchor `capital` the
capital (the Admin 0 capitals of Natural Earth; Bolivia: Sucre, South
Africa: Pretoria, Ivory Coast: Yamoussoukro). The outlines have the
[class]({{classes}}) `country` (`restyle: {"~country": {...}}`). The
[globe](../globe/README.md) offers anchors for all the countries.

The generator `lib/std/countries/gen.js` reads the GeoJSON files of Natural
Earth (`ne_50m_admin_0_countries.geojson`,
`ne_50m_populated_places_simple.geojson` and
`ne_10m_admin_0_countries.geojson`) and writes `countries.yaml`.

<!-- components -->
**Components**

| component | description |
|---|---|
| `countries:afghanistan`, `countries:albania`, `countries:algeria`, … (197 components) | components with the same parameters, for example the outline of Afghanistan |

**`countries:afghanistan`, `countries:albania`, `countries:algeria`, … (197 components)**: components with the same parameters, for example the outline of Afghanistan

All 197 components have these parameters (the descriptions are those of `afghanistan`).

| parameter | type | default | description |
|---|---|---|---|
| `size` | length | `100` | the larger extent (the outline is 100 x 75.8 at size 100) |
| `look` | style | `[]` | style of the country (fill, stroke, text, ...), overriding the default look |
| `flat` | bool | `false` | unused: the countries are flat (for the common parameters of the libraries) |
| `label` | any | `""` | text or element in the country (at the anchor label) |
| `capital` | bool | `false` | a point at the capital (Kabul, the anchor capital) |
| `places` | list | `[]` | points at geographic coordinates: {lat: 49.0069, lon: 8.4037, label: Karlsruhe, name: karlsruhe} (degrees, north and east positive; label and name optional, the name default place1, ...): a point (class place) with the label to its right, reachable as part (de.karlsruhe); places outside of the box of the country are left out |
| `placeLook` | style | `[]` | a style for the points of the places and their labels (default style placeLook: navy points, bold labels) |
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/countries.png" alt="countries"></p>

```yaml
{{include}{../../../../examples/lib/countries.yaml}}
```

The anchors of an instance: the compass anchors of the outline and `c`
(red), `label` and `capital` (blue):

<p align="center"><img src="../../../examples/lib/countriesanchors.png" alt="countries anchors"></p>

```yaml
{{include}{../../../../examples/lib/countriesanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/countries.go) offers the countries
for the Go API ([composer](../../../pkg/frontends/composer/README.md)),
including `countries` of the library into the document: the names get the
prefix `Country` (the flags have the same names),
`library.CountryGermany(d, name...)`, `library.CountryUnitedKingdom(d, name...)`, …
add a country (setters `Size`, `Look`, `Flat`, `Label`, `Capital`, `Places`,
`PlaceLook`),
`library.NewCountryGermany(d, name...)`, … return one for groups and
components (`Append`).
