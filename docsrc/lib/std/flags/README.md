# Library: `flags`

<!-- --- begin doc --- -->
The national flags as components, named by the countries (`germany`,
`unitedKingdom`, `unitedStates`, ...): flat rectangles in their official
ratios of the height `h` (default 60, the width follows the ratio). Their
designs are drawn from stripes, crosses, bands, stars, crescents and simple
shapes: coats of arms and detailed emblems are simplified or omitted. As
cloth of a waving flag they use `flag` of the library
[flag](../flag/README.md), which `flags` includes: included with a name,
`flags:flag` and `flags:germany` are available, and the editor offers the
flags after `type: flags:`.

```yaml
include: [std/flags]
elements:
  - {type: flags:flag, params: {cloth: flags:germany}}
  - {type: flags:france, params: {h: 40}}
```

The variable `flagCodes` maps the ISO 3166-1 alpha-2 codes of the countries
(Kosovo: `XK`) to the names of their flags: `type: "flags:${flagCodes['FR']}"`,
`has(flagCodes, code)` tests for a flag.

The detailed flags, with coats of arms and emblems, are drawn by the
component `icon`: the flags of [flag-icons](https://github.com/lipis/flag-icons)
(MIT license, see [License](#license)), the SVG files `svg/<code>.svg` of
the library entry, an [image]({{image}}) relative to `piclib.yaml` (also
when the library is loaded by URL), drawn as paths (`vector`): like the
flags of `flags` they can wave, `flag` takes them as cloth. Only the
image of a used flag is loaded. Their ratio is 4:3 (the width is 4/3 ×
`h`; square: the middle), not the official ratios.

```yaml
include: [std/flags]
elements:
  - {type: flags:icon, params: {code: MX, h: 40}}
  - {type: flags:flag, params: {cloth: {type: flags:icon, params: {code: ES}}, w: 120}}
```

<!-- components -->
**Components**

| component | description |
|---|---|
| `flags:icon` | a detailed national flag (with coat of arms and emblem): the image svg/<code>.svg of flag-icons (MIT) of the library entry, drawn as paths (vector): it can wave (the cloth of flag) |
| `flags:afghanistan`, `flags:albania`, `flags:algeria`, … (197 components) | components with the same parameters, for example the flag of Afghanistan |

**`flags:icon`**: a detailed national flag (with coat of arms and emblem): the image svg/<code>.svg of flag-icons (MIT) of the library entry, drawn as paths (vector): it can wave (the cloth of flag)

| parameter | type | default | description |
|---|---|---|---|
| `code` | string | `DE` | the country: ISO 3166-1 alpha-2 code (DE, FR, ..., Kosovo: XK) or the name of its flag (germany) |
| `h` | length | `60` | height (the width is 4/3 x h, or h if square) |
| `square` | bool | `false` | square (h x h): the middle of the 4x3 image |
| `vector` | bool | `true` | drawn as paths (it can wave), else as image (smaller SVG output) |

**`flags:afghanistan`, `flags:albania`, `flags:algeria`, … (197 components)**: components with the same parameters, for example the flag of Afghanistan

All 197 components have these parameters (the descriptions are those of `afghanistan`).

| parameter | type | default | description |
|---|---|---|---|
| `h` | length | `60` | height (the width follows the official ratio, 1.5 x h) |
<!-- /components -->
<!-- --- end doc --- -->

See also: [flag](../flag/README.md), [include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/flags.png" alt="flags"></p>

```yaml
{{include}{../../../../examples/lib/flags.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="../../../examples/lib/flagsanchors.png" alt="flags anchors"></p>

```yaml
{{include}{../../../../examples/lib/flagsanchors.yaml}}
```

## National flags

`afghanistan`, `albania`, `algeria`, `andorra`, `angola`, `antiguaAndBarbuda`, `argentina`, `armenia`, `australia`, `austria`, `azerbaijan`, `bahamas`, `bahrain`, `bangladesh`, `barbados`, `belarus`, `belgium`, `belize`, `benin`, `bhutan`, `bolivia`, `bosniaAndHerzegovina`, `botswana`, `brazil`, `brunei`, `bulgaria`, `burkinaFaso`, `burundi`, `caboVerde`, `cambodia`, `cameroon`, `canada`, `centralAfricanRepublic`, `chad`, `chile`, `china`, `colombia`, `comoros`, `congo`, `drCongo`, `costaRica`, `ivoryCoast`, `croatia`, `cuba`, `cyprus`, `czechia`, `denmark`, `djibouti`, `dominica`, `dominicanRepublic`, `ecuador`, `egypt`, `elSalvador`, `equatorialGuinea`, `eritrea`, `estonia`, `eswatini`, `ethiopia`, `fiji`, `finland`, `france`, `gabon`, `gambia`, `georgia`, `germany`, `ghana`, `greece`, `grenada`, `guatemala`, `guinea`, `guineaBissau`, `guyana`, `haiti`, `honduras`, `hungary`, `iceland`, `india`, `indonesia`, `iran`, `iraq`, `ireland`, `israel`, `italy`, `jamaica`, `japan`, `jordan`, `kazakhstan`, `kenya`, `kiribati`, `northKorea`, `southKorea`, `kosovo`, `kuwait`, `kyrgyzstan`, `laos`, `latvia`, `lebanon`, `lesotho`, `liberia`, `libya`, `liechtenstein`, `lithuania`, `luxembourg`, `madagascar`, `malawi`, `malaysia`, `maldives`, `mali`, `malta`, `marshallIslands`, `mauritania`, `mauritius`, `mexico`, `micronesia`, `moldova`, `monaco`, `mongolia`, `montenegro`, `morocco`, `mozambique`, `myanmar`, `namibia`, `nauru`, `nepal`, `netherlands`, `newZealand`, `nicaragua`, `niger`, `nigeria`, `northMacedonia`, `norway`, `oman`, `pakistan`, `palau`, `palestine`, `panama`, `papuaNewGuinea`, `paraguay`, `peru`, `philippines`, `poland`, `portugal`, `qatar`, `romania`, `russia`, `rwanda`, `saintKittsAndNevis`, `saintLucia`, `saintVincentAndTheGrenadines`, `samoa`, `sanMarino`, `saoTomeAndPrincipe`, `saudiArabia`, `senegal`, `serbia`, `seychelles`, `sierraLeone`, `singapore`, `slovakia`, `slovenia`, `solomonIslands`, `somalia`, `southAfrica`, `southSudan`, `spain`, `sriLanka`, `sudan`, `suriname`, `sweden`, `switzerland`, `syria`, `taiwan`, `tajikistan`, `tanzania`, `thailand`, `timorLeste`, `togo`, `tonga`, `trinidadAndTobago`, `tunisia`, `turkey`, `turkmenistan`, `tuvalu`, `uganda`, `ukraine`, `unitedArabEmirates`, `unitedKingdom`, `unitedStates`, `uruguay`, `uzbekistan`, `vanuatu`, `vaticanCity`, `venezuela`, `vietnam`, `yemen`, `zambia`, `zimbabwe`.

<p align="center"><img src="../../../examples/lib/nationalflags.png" alt="nationalflags"></p>

The detailed flags of `icon` compared with the flags of `flags`:

<p align="center"><img src="../../../examples/lib/flagicons.png" alt="flagicons"></p>

```yaml
{{include}{../../../../examples/lib/flagicons.yaml}}
```

The file [flags.yaml](flags.yaml) is generated by [gen.js](gen.js)
(`node lib/std/flags/gen.js`), which computes the geometry of the flags. The
SVG files of flag-icons in [svg](svg) (4:3) are used as they are.

## License

The flags of `flags` are drawn by its generator. The flags of the
component `icon` (the images in [svg](svg)) are the flags of
[flag-icons](https://github.com/lipis/flag-icons) version 7.10.0 by
Panayiotis Lipiridis under the MIT license ([svg/LICENSE](svg/LICENSE)):
copies of them, also in pictures, must include this notice.

```text
The MIT License (MIT)

Copyright (c) 2013 Panayiotis Lipiridis

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
of the Software, and to permit persons to whom the Software is furnished to do
so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Go

Package [pkg/library](../../../pkg/library/flags.go) offers the national flags
for the Go API ([composer](../../../pkg/frontends/composer/README.md)),
including `flags` of the library into the document:
`library.Germany(d, name...)`, `library.UnitedKingdom(d, name...)`, …
add a national flag (setter `H`), `library.NewGermany(d, name...)`, … return one
for groups and components (`Append`). The example above in Go:

```go
{{include}{../../../../examples/lib/flags.go}}
```
