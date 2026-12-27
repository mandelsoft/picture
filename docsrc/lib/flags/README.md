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
include: [{name: flags, ref: flags}]
elements:
  - {type: flags:flag, params: {cloth: flags:germany}}
  - {type: flags:france, params: {h: 40}}
```

| parameter | type | default | meaning |
|-----------|------|---------|---------|
| `h` | length | `60` | the height, the width follows the official ratio |

The variable `flagCodes` maps the ISO 3166-1 alpha-2 codes of the countries
(Kosovo: `XK`) to the names of their flags: `type: "flags:${flagCodes['FR']}"`,
`has(flagCodes, code)` tests for a flag.

The detailed flags, with coats of arms and emblems, are the components of
`flags/icons`, a further description of the library (included by
`include: [{name: fi, ref: flags/icons}]`, named like the flags of `flags`:
`fi:spain`, `fi:mexico`, ...): the flags of
[flag-icons](https://github.com/lipis/flag-icons) (MIT license, see
[License](#license)) converted into paths, in the ratio 4:3 (the width is
4/3 × `h`). Like the flags of `flags` they can wave: `fi:flag` (of
[flag](../flag/README.md), included) takes them as cloth. They need no
connection to the internet, but the description is large (about 4 MB):
including it takes a moment.

```yaml
include: [{name: fi, ref: flags/icons}]
elements:
  - {type: fi:mexico, params: {h: 40}}
  - {type: fi:flag, params: {cloth: fi:spain, w: 120}}
```

Component `icon` of `flags`: a detailed national flag from [flag-icons](https://github.com/lipis/flag-icons) (MIT license, see
[License](#license)): an [image]({{image}}) loaded by URL from a fixed
version (`https://cdn.jsdelivr.net/npm/flag-icons@7.10.0/...`), it
needs a connection to the internet. Its images have the ratio 4:3 (or 1:1),
not the official ratios, and as image it cannot wave (no cloth of `flag`).

| parameter of `icon` | type | default | meaning |
|-----------|------|---------|---------|
| `code` | string | `DE` | the country: ISO 3166-1 alpha-2 code (`DE`, `FR`, ..., Kosovo: `XK`) or the name of its flag (`germany`) |
| `h` | length | `60` | the height, the width is 4/3 × `h` (`h` if square) |
| `square` | bool | `false` | the square image (1:1) instead of 4:3 |
<!-- --- end doc --- -->

See also: [flag](../flag/README.md), [include and library]({{include-and-library}}).

![flags](../../examples/lib/flags.png)

```yaml
{{include}{../../../examples/lib/flags.yaml}}
```

## National flags

`afghanistan`, `albania`, `algeria`, `andorra`, `angola`, `antiguaAndBarbuda`, `argentina`, `armenia`, `australia`, `austria`, `azerbaijan`, `bahamas`, `bahrain`, `bangladesh`, `barbados`, `belarus`, `belgium`, `belize`, `benin`, `bhutan`, `bolivia`, `bosniaAndHerzegovina`, `botswana`, `brazil`, `brunei`, `bulgaria`, `burkinaFaso`, `burundi`, `caboVerde`, `cambodia`, `cameroon`, `canada`, `centralAfricanRepublic`, `chad`, `chile`, `china`, `colombia`, `comoros`, `congo`, `drCongo`, `costaRica`, `ivoryCoast`, `croatia`, `cuba`, `cyprus`, `czechia`, `denmark`, `djibouti`, `dominica`, `dominicanRepublic`, `ecuador`, `egypt`, `elSalvador`, `equatorialGuinea`, `eritrea`, `estonia`, `eswatini`, `ethiopia`, `fiji`, `finland`, `france`, `gabon`, `gambia`, `georgia`, `germany`, `ghana`, `greece`, `grenada`, `guatemala`, `guinea`, `guineaBissau`, `guyana`, `haiti`, `honduras`, `hungary`, `iceland`, `india`, `indonesia`, `iran`, `iraq`, `ireland`, `israel`, `italy`, `jamaica`, `japan`, `jordan`, `kazakhstan`, `kenya`, `kiribati`, `northKorea`, `southKorea`, `kosovo`, `kuwait`, `kyrgyzstan`, `laos`, `latvia`, `lebanon`, `lesotho`, `liberia`, `libya`, `liechtenstein`, `lithuania`, `luxembourg`, `madagascar`, `malawi`, `malaysia`, `maldives`, `mali`, `malta`, `marshallIslands`, `mauritania`, `mauritius`, `mexico`, `micronesia`, `moldova`, `monaco`, `mongolia`, `montenegro`, `morocco`, `mozambique`, `myanmar`, `namibia`, `nauru`, `nepal`, `netherlands`, `newZealand`, `nicaragua`, `niger`, `nigeria`, `northMacedonia`, `norway`, `oman`, `pakistan`, `palau`, `palestine`, `panama`, `papuaNewGuinea`, `paraguay`, `peru`, `philippines`, `poland`, `portugal`, `qatar`, `romania`, `russia`, `rwanda`, `saintKittsAndNevis`, `saintLucia`, `saintVincentAndTheGrenadines`, `samoa`, `sanMarino`, `saoTomeAndPrincipe`, `saudiArabia`, `senegal`, `serbia`, `seychelles`, `sierraLeone`, `singapore`, `slovakia`, `slovenia`, `solomonIslands`, `somalia`, `southAfrica`, `southSudan`, `spain`, `sriLanka`, `sudan`, `suriname`, `sweden`, `switzerland`, `syria`, `taiwan`, `tajikistan`, `tanzania`, `thailand`, `timorLeste`, `togo`, `tonga`, `trinidadAndTobago`, `tunisia`, `turkey`, `turkmenistan`, `tuvalu`, `uganda`, `ukraine`, `unitedArabEmirates`, `unitedKingdom`, `unitedStates`, `uruguay`, `uzbekistan`, `vanuatu`, `vaticanCity`, `venezuela`, `vietnam`, `yemen`, `zambia`, `zimbabwe`.

![nationalflags](../../examples/lib/nationalflags.png)

The detailed flags of `flags/icons` compared with the flags of `flags`:

![flagicons](../../examples/lib/flagicons.png)

```yaml
{{include}{../../../examples/lib/flagicons.yaml}}
```

The file [flags.yaml](flags.yaml) is generated by [gen.js](gen.js)
(`node lib/flags/gen.js`), which computes the geometry of the flags. The
file [icons.yaml](icons.yaml) (`flags/icons`) is generated by
[svg2pic.js](svg2pic.js) (`node lib/flags/svg2pic.js`) from the SVG files
of flag-icons in [svg](svg) (4:3): it converts paths, shapes, groups with
transforms, `use`, markers and clip paths into paths of picture (cropped to
the flag), gradients into the average color of their stops.

## License

The flags of `flags` are drawn by its generator. The flags of
`flags/icons` (converted from the SVG files in [svg](svg)) and of the
component `icon` (loaded by URL) are the flags of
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

Package [pkg/library](../../pkg/library/flags.go) offers the national flags
for the Go API ([composer](../../pkg/frontends/composer/README.md)),
including `flags` of the library into the document:
`library.Germany(d, name...)`, `library.UnitedKingdom(d, name...)`, …
add a national flag (setter `H`), `library.NewGermany(d, name...)`, … return one
for groups and components (`Append`). The example above in Go:

```go
{{include}{../../../examples/lib/flags.go}}
```
