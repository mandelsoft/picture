# PIC like format

<!-- toc -->
- [Example]({{pic-example}})
- [Usage]({{pic-usage}})
- [Statements]({{pic-statements}})
- [Elements]({{pic-elements}})
  - [Values]({{pic-values}})
  - [Placement]({{pic-placement}})
  - [Lines and arrows]({{pic-lines-and-arrows}})
  - [Groups]({{pic-groups}})
  - [Align and tables]({{pic-align-and-tables}})
  - [Graphs, trees and lists of elements]({{pic-lists}})
- [Document settings]({{pic-document-settings}})
- [Variables and functions]({{pic-variables-and-functions}})
- [Styles and types]({{pic-styles}})
- [Components]({{pic-components}})
- [Expressions]({{pic-expressions}})
- [Repetitions]({{pic-repetitions}})
- [Syntax]({{pic-syntax}})
- [Translation to YAML]({{pic-translation-to-yaml}})
- [Translation from YAML]({{pic-translation-from-yaml}})
<!-- /toc -->

The package `github.com/mandelsoft/picture/pkg/frontends/pic` implements a compact
text format for picture descriptions, inspired by the classic Unix tool PIC.
It is an alternative notation for the [YAML format](../../../README.md): a
description is translated into the YAML representation, so every feature
(element types, points, anchors, components, styles, expressions,
repetitions) is available and works the same way. Error messages refer to
the lines and columns of the `.pic` source.

{{pic-example}}
## Example

```
background: white
style node: fill: {gradient: [lightsteelblue, white]} shadow

a: rect "Start" 100x50 style node corners: {size: 10, round}
b: diamond "Check?" with .w at a.e + (60,0) fill: {color: gold, opacity: 0.6}
arrow from a.* to b.*
```

is the same as

```yaml
background: white
styles:
  node: {fill: {gradient: [lightsteelblue, white]}, shadow: true}
elements:
  - {name: a, type: rect, text: Start, size: [100, 50], style: node, corners: {size: 10, style: round}}
  - {name: b, type: diamond, text: "Check?", anchor: w, at: a.e + (60;0), fill: {color: gold, opacity: 0.6}}
  - {type: arrow, from: a.*, to: b.*}
```

All examples of the main README are also available in this format, next
to their YAML version. They are generated from the YAML description by
`go generate` (with a marker in the first line) and render exactly the
same picture as their YAML version (checked by the tests and `make
check`). The examples in [examples/pic](../../../examples/pic) are
written in this format by hand ([align.pic](../../../examples/pic/align.pic),
[components.pic](../../../examples/pic/components.pic),
[showcase.pic](../../../examples/pic/showcase.pic),
[table.pic](../../../examples/pic/table.pic)): `go generate` renders
them, and the tests check that they render the picture of the YAML
example with the same name.

<!-- examples -->
| example | PIC like | YAML | picture | described in |
|---|---|---|---|---|
| align | [align.pic](../../../examples/align.pic) | [align.yaml](../../../examples/align.yaml) | [align.png](../../../examples/align.png) | [Align]({{align}}) |
| anchorbase | [anchorbase.pic](../../../examples/anchorbase.pic) | [anchorbase.yaml](../../../examples/anchorbase.yaml) | [anchorbase.png](../../../examples/anchorbase.png) | [Anchors of warped and distorted elements]({{anchor-base}}) |
| anchors | [anchors.pic](../../../examples/anchors.pic) | [anchors.yaml](../../../examples/anchors.yaml) | [anchors.png](../../../examples/anchors.png) | [Anchors]({{anchors}}) |
| arcs | [arcs.pic](../../../examples/arcs.pic) | [arcs.yaml](../../../examples/arcs.yaml) | [arcs.png](../../../examples/arcs.png) | [Arcs]({{arcs}}) |
| autosize | [autosize.pic](../../../examples/autosize.pic) | [autosize.yaml](../../../examples/autosize.yaml) | [autosize.png](../../../examples/autosize.png) | [Size from the label]({{autosize}}) |
| between | [between.pic](../../../examples/between.pic) | [between.yaml](../../../examples/between.yaml) | [between.png](../../../examples/between.png) | [Shapes between two points]({{shapes-between}}) |
| blockarrows | [blockarrows.pic](../../../examples/blockarrows.pic) | [blockarrows.yaml](../../../examples/blockarrows.yaml) | [blockarrows.png](../../../examples/blockarrows.png) | [Block arrows]({{block-arrows}}) |
| blockclip | [blockclip.pic](../../../examples/blockclip.pic) | [blockclip.yaml](../../../examples/blockclip.yaml) | [blockclip.png](../../../examples/blockclip.png) | [Block arrows]({{block-arrows}}) |
| blur | [blur.pic](../../../examples/blur.pic) | [blur.yaml](../../../examples/blur.yaml) | [blur.png](../../../examples/blur.png) | [Blur]({{blur}}) |
| blurs | [blurs.pic](../../../examples/blurs.pic) | [blurs.yaml](../../../examples/blurs.yaml) | [blurs.png](../../../examples/blurs.png) | [Blur gradients]({{blur-gradients}}) |
| border | [border.pic](../../../examples/border.pic) | [border.yaml](../../../examples/border.yaml) | [border.png](../../../examples/border.png) | [Points]({{points}}) |
| bows | [bows.pic](../../../examples/bows.pic) | [bows.yaml](../../../examples/bows.yaml) | [bows.png](../../../examples/bows.png) | [Bowed lines]({{bowed-lines}}) |
| branches | [branches.pic](../../../examples/branches.pic) | [branches.yaml](../../../examples/branches.yaml) | [branches.png](../../../examples/branches.png) | [Branched lines]({{branched-lines}}) |
| captionorient | [captionorient.pic](../../../examples/captionorient.pic) | [captionorient.yaml](../../../examples/captionorient.yaml) | [captionorient.png](../../../examples/captionorient.png) | [Captions]({{captions}}) |
| classes | [classes.pic](../../../examples/classes.pic) | [classes.yaml](../../../examples/classes.yaml) | [classes.png](../../../examples/classes.png) | [Classes]({{classes}}) |
| clip | [clip.pic](../../../examples/clip.pic) | [clip.yaml](../../../examples/clip.yaml) | [clip.png](../../../examples/clip.png) | [Clipping]({{clipping}}), [Points]({{points}}) |
| compass | [compass.pic](../../../examples/compass.pic) | [compass.yaml](../../../examples/compass.yaml) | [compass.png](../../../examples/compass.png) | [Anchors of rotated elements]({{anchors-of-rotated-elements}}) |
| components | [components.pic](../../../examples/components.pic) | [components.yaml](../../../examples/components.yaml) | [components.png](../../../examples/components.png) |  |
| conditions | [conditions.pic](../../../examples/conditions.pic) | [conditions.yaml](../../../examples/conditions.yaml) | [conditions.png](../../../examples/conditions.png) | [Repeat and conditions]({{repeat-and-conditions}}) |
| conicfades | [conicfades.pic](../../../examples/conicfades.pic) | [conicfades.yaml](../../../examples/conicfades.yaml) | [conicfades.png](../../../examples/conicfades.png) | [Gradient geometry]({{gradient-geometry}}) |
| connectors | [connectors.pic](../../../examples/connectors.pic) | [connectors.yaml](../../../examples/connectors.yaml) | [connectors.png](../../../examples/connectors.png) | [Block arrows]({{block-arrows}}) |
| crop | [crop.pic](../../../examples/crop.pic) | [crop.yaml](../../../examples/crop.yaml) | [crop.png](../../../examples/crop.png) | [Crop]({{crop}}) |
| curvedtext | [curvedtext.pic](../../../examples/curvedtext.pic) | [curvedtext.yaml](../../../examples/curvedtext.yaml) | [curvedtext.png](../../../examples/curvedtext.png) | [Curved text]({{curved-text}}) |
| cutcrop | [cutcrop.pic](../../../examples/cutcrop.pic) | [cutcrop.yaml](../../../examples/cutcrop.yaml) | [cutcrop.png](../../../examples/cutcrop.png) | [Cut and intersection]({{cut}}) |
| elementlabels | [elementlabels.pic](../../../examples/elementlabels.pic) | [elementlabels.yaml](../../../examples/elementlabels.yaml) | [elementlabels.png](../../../examples/elementlabels.png) | [Elements as labels]({{elements-as-labels}}) |
| elements/arrow | [arrow.pic](../../../examples/elements/arrow.pic) | [arrow.yaml](../../../examples/elements/arrow.yaml) | [arrow.png](../../../examples/elements/arrow.png) | [Arrow]({{arrow}}) |
| elements/circle | [circle.pic](../../../examples/elements/circle.pic) | [circle.yaml](../../../examples/elements/circle.yaml) | [circle.png](../../../examples/elements/circle.png) | [Circle]({{circle}}) |
| elements/component | [component.pic](../../../examples/elements/component.pic) | [component.yaml](../../../examples/elements/component.yaml) | [component.png](../../../examples/elements/component.png) | [Components]({{components}}) |
| elements/cut | [cut.pic](../../../examples/elements/cut.pic) | [cut.yaml](../../../examples/elements/cut.yaml) | [cut.png](../../../examples/elements/cut.png) | [Cut and intersection]({{cut}}) |
| elements/diamond | [diamond.pic](../../../examples/elements/diamond.pic) | [diamond.yaml](../../../examples/elements/diamond.yaml) | [diamond.png](../../../examples/elements/diamond.png) | [Diamond]({{diamond}}) |
| elements/ellipse | [ellipse.pic](../../../examples/elements/ellipse.pic) | [ellipse.yaml](../../../examples/elements/ellipse.yaml) | [ellipse.png](../../../examples/elements/ellipse.png) | [Ellipse]({{ellipse}}) |
| elements/group | [group.pic](../../../examples/elements/group.pic) | [group.yaml](../../../examples/elements/group.yaml) | [group.png](../../../examples/elements/group.png) | [Group]({{group}}) |
| elements/image | [image.pic](../../../examples/elements/image.pic) | [image.yaml](../../../examples/elements/image.yaml) | [image.png](../../../examples/elements/image.png) | [Image]({{image}}) |
| elements/line | [line.pic](../../../examples/elements/line.pic) | [line.yaml](../../../examples/elements/line.yaml) | [line.png](../../../examples/elements/line.png) | [Bowed lines]({{bowed-lines}}) |
| elements/path | [path.pic](../../../examples/elements/path.pic) | [path.yaml](../../../examples/elements/path.yaml) | [path.png](../../../examples/elements/path.png) | [Path]({{path}}) |
| elements/point | [point.pic](../../../examples/elements/point.pic) | [point.yaml](../../../examples/elements/point.yaml) | [point.png](../../../examples/elements/point.png) | [Point]({{point}}) |
| elements/polygon | [polygon.pic](../../../examples/elements/polygon.pic) | [polygon.yaml](../../../examples/elements/polygon.yaml) | [polygon.png](../../../examples/elements/polygon.png) | [Polygon]({{polygon}}) |
| elements/rect | [rect.pic](../../../examples/elements/rect.pic) | [rect.yaml](../../../examples/elements/rect.yaml) | [rect.png](../../../examples/elements/rect.png) | [Rectangle]({{rectangle}}) |
| elements/sector | [sector.pic](../../../examples/elements/sector.pic) | [sector.yaml](../../../examples/elements/sector.yaml) | [sector.png](../../../examples/elements/sector.png) | [Sectors]({{sectors}}) |
| elements/smooth | [smooth.pic](../../../examples/elements/smooth.pic) | [smooth.yaml](../../../examples/elements/smooth.yaml) | [smooth.png](../../../examples/elements/smooth.png) | [Smooth outlines]({{smooth-outlines}}) |
| elements/square | [square.pic](../../../examples/elements/square.pic) | [square.yaml](../../../examples/elements/square.yaml) | [square.png](../../../examples/elements/square.png) | [Square]({{square}}) |
| elements/star | [star.pic](../../../examples/elements/star.pic) | [star.yaml](../../../examples/elements/star.yaml) | [star.png](../../../examples/elements/star.png) | [Star]({{star}}) |
| elements/text | [text.pic](../../../examples/elements/text.pic) | [text.yaml](../../../examples/elements/text.yaml) | [text.png](../../../examples/elements/text.png) | [Text element]({{text-element}}) |
| elements/trapezoid | [trapezoid.pic](../../../examples/elements/trapezoid.pic) | [trapezoid.yaml](../../../examples/elements/trapezoid.yaml) | [trapezoid.png](../../../examples/elements/trapezoid.png) | [Trapezoid]({{trapezoid}}) |
| elements/triangle | [triangle.pic](../../../examples/elements/triangle.pic) | [triangle.yaml](../../../examples/elements/triangle.yaml) | [triangle.png](../../../examples/elements/triangle.png) | [Triangle]({{triangle}}) |
| elements/union | [union.pic](../../../examples/elements/union.pic) | [union.yaml](../../../examples/elements/union.yaml) | [union.png](../../../examples/elements/union.png) | [Union]({{union}}) |
| ends | [ends.pic](../../../examples/ends.pic) | [ends.yaml](../../../examples/ends.yaml) | [ends.png](../../../examples/ends.png) | [Components between two points]({{components-between}}) |
| expressions | [expressions.pic](../../../examples/expressions.pic) | [expressions.yaml](../../../examples/expressions.yaml) | [expressions.png](../../../examples/expressions.png) | [Repeat and conditions]({{repeat-and-conditions}}) |
| fades | [fades.pic](../../../examples/fades.pic) | [fades.yaml](../../../examples/fades.yaml) | [fades.png](../../../examples/fades.png) | [Gradients along lines and fades]({{gradients-along-lines}}) |
| fit | [fit.pic](../../../examples/fit.pic) | [fit.yaml](../../../examples/fit.yaml) | [fit.png](../../../examples/fit.png) | [Who adapts]({{fit}}) |
| flash | [flash.pic](../../../examples/flash.pic) | [flash.yaml](../../../examples/flash.yaml) | [flash.png](../../../examples/flash.png) | [Flash lines]({{flash-lines}}) |
| flip | [flip.pic](../../../examples/flip.pic) | [flip.yaml](../../../examples/flip.yaml) | [flip.png](../../../examples/flip.png) | [Mirroring]({{flip}}) |
| follow | [follow.pic](../../../examples/follow.pic) | [follow.yaml](../../../examples/follow.yaml) | [follow.png](../../../examples/follow.png) | [Texts following lines]({{texts-following-lines}}) |
| followlabels | [followlabels.pic](../../../examples/followlabels.pic) | [followlabels.yaml](../../../examples/followlabels.yaml) | [followlabels.png](../../../examples/followlabels.png) | [Texts following lines]({{texts-following-lines}}) |
| fonts | [fonts.pic](../../../examples/fonts.pic) | [fonts.yaml](../../../examples/fonts.yaml) | [fonts.png](../../../examples/fonts.png) |  |
| formulas | [formulas.pic](../../../examples/formulas.pic) | [formulas.yaml](../../../examples/formulas.yaml) | [formulas.png](../../../examples/formulas.png) | [Formulas]({{formulas}}) |
| fourier | [fourier.pic](../../../examples/fourier.pic) | [fourier.yaml](../../../examples/fourier.yaml) | [fourier.png](../../../examples/fourier.png) | [Formulas]({{formulas}}) |
| glow | [glow.pic](../../../examples/glow.pic) | [glow.yaml](../../../examples/glow.yaml) | [glow.png](../../../examples/glow.png) | [Shadow, glow and opacity]({{shadow-and-opacity}}) |
| gofonts | [gofonts.pic](../../../examples/gofonts.pic) | [gofonts.yaml](../../../examples/gofonts.yaml) | [gofonts.png](../../../examples/gofonts.png) | [Fonts]({{fonts}}) |
| gradientkinds | [gradientkinds.pic](../../../examples/gradientkinds.pic) | [gradientkinds.yaml](../../../examples/gradientkinds.yaml) | [gradientkinds.png](../../../examples/gradientkinds.png) | [Gradient geometry]({{gradient-geometry}}) |
| gradients | [gradients.pic](../../../examples/gradients.pic) | [gradients.yaml](../../../examples/gradients.yaml) | [gradients.png](../../../examples/gradients.png) | [Fill]({{fill}}) |
| graph | [graph.pic](../../../examples/graph.pic) | [graph.yaml](../../../examples/graph.yaml) | [graph.png](../../../examples/graph.png) | [Graph]({{graph}}) |
| graphcollapsed | [graphcollapsed.pic](../../../examples/graphcollapsed.pic) | [graphcollapsed.yaml](../../../examples/graphcollapsed.yaml) | [graphcollapsed.png](../../../examples/graphcollapsed.png) | [Closed groups]({{closed-groups}}) |
| graphgroups | [graphgroups.pic](../../../examples/graphgroups.pic) | [graphgroups.yaml](../../../examples/graphgroups.yaml) | [graphgroups.png](../../../examples/graphgroups.png) | [Groups of nodes]({{groups-of-nodes}}) |
| graphnested | [graphnested.pic](../../../examples/graphnested.pic) | [graphnested.yaml](../../../examples/graphnested.yaml) | [graphnested.png](../../../examples/graphnested.png) | [Nested groups]({{nested-groups}}) |
| graphsplit | [graphsplit.pic](../../../examples/graphsplit.pic) | [graphsplit.yaml](../../../examples/graphsplit.yaml) | [graphsplit.png](../../../examples/graphsplit.png) | [Groups of nodes]({{groups-of-nodes}}) |
| groupframes | [groupframes.pic](../../../examples/groupframes.pic) | [groupframes.yaml](../../../examples/groupframes.yaml) | [groupframes.png](../../../examples/groupframes.png) | [Group]({{group}}) |
| halfarrows | [halfarrows.pic](../../../examples/halfarrows.pic) | [halfarrows.yaml](../../../examples/halfarrows.yaml) | [halfarrows.png](../../../examples/halfarrows.png) | [Connectors]({{connectors}}) |
| intro | [intro.pic](../../../examples/intro.pic) | [intro.yaml](../../../examples/intro.yaml) | [intro.png](../../../examples/intro.png) |  |
| kits | [kits.pic](../../../examples/kits.pic) | [kits.yaml](../../../examples/kits.yaml) | [kits.png](../../../examples/kits.png) | [Scopes from components]({{scopes-from-components}}) |
| lanes | [lanes.pic](../../../examples/lanes.pic) | [lanes.yaml](../../../examples/lanes.yaml) | [lanes.png](../../../examples/lanes.png) | [Lanes]({{lanes}}) |
| layout | [layout.pic](../../../examples/layout.pic) | [layout.yaml](../../../examples/layout.yaml) | [layout.png](../../../examples/layout.png) |  |
| lengths | [lengths.pic](../../../examples/lengths.pic) | [lengths.yaml](../../../examples/lengths.yaml) | [lengths.png](../../../examples/lengths.png) | [Lengths]({{lengths}}) |
| lens | [lens.pic](../../../examples/lens.pic) | [lens.yaml](../../../examples/lens.yaml) | [lens.png](../../../examples/lens.png) | [Lens]({{lens}}) |
| lib/actor | [actor.pic](../../../examples/lib/actor.pic) | [actor.yaml](../../../examples/lib/actor.yaml) | [actor.png](../../../examples/lib/actor.png) | [Library: `actor`]({{library-actor}}) |
| lib/actoranchors | [actoranchors.pic](../../../examples/lib/actoranchors.pic) | [actoranchors.yaml](../../../examples/lib/actoranchors.yaml) | [actoranchors.png](../../../examples/lib/actoranchors.png) | [Library: `actor`]({{library-actor}}) |
| lib/bulb | [bulb.pic](../../../examples/lib/bulb.pic) | [bulb.yaml](../../../examples/lib/bulb.yaml) | [bulb.png](../../../examples/lib/bulb.png) | [Library: `bulb`]({{library-bulb}}) |
| lib/bulbanchors | [bulbanchors.pic](../../../examples/lib/bulbanchors.pic) | [bulbanchors.yaml](../../../examples/lib/bulbanchors.yaml) | [bulbanchors.png](../../../examples/lib/bulbanchors.png) | [Library: `bulb`]({{library-bulb}}) |
| lib/callout | [callout.pic](../../../examples/lib/callout.pic) | [callout.yaml](../../../examples/lib/callout.yaml) | [callout.png](../../../examples/lib/callout.png) | [Library: `callout`]({{library-callout}}) |
| lib/calloutanchors | [calloutanchors.pic](../../../examples/lib/calloutanchors.pic) | [calloutanchors.yaml](../../../examples/lib/calloutanchors.yaml) | [calloutanchors.png](../../../examples/lib/calloutanchors.png) | [Library: `callout`]({{library-callout}}) |
| lib/calloutbody | [calloutbody.pic](../../../examples/lib/calloutbody.pic) | [calloutbody.yaml](../../../examples/lib/calloutbody.yaml) | [calloutbody.png](../../../examples/lib/calloutbody.png) | [Library: `callout`]({{library-callout}}) |
| lib/chevron | [chevron.pic](../../../examples/lib/chevron.pic) | [chevron.yaml](../../../examples/lib/chevron.yaml) | [chevron.png](../../../examples/lib/chevron.png) | [Library: `chevron`]({{library-chevron}}) |
| lib/chevronanchors | [chevronanchors.pic](../../../examples/lib/chevronanchors.pic) | [chevronanchors.yaml](../../../examples/lib/chevronanchors.yaml) | [chevronanchors.png](../../../examples/lib/chevronanchors.png) | [Library: `chevron`]({{library-chevron}}) |
| lib/cloud | [cloud.pic](../../../examples/lib/cloud.pic) | [cloud.yaml](../../../examples/lib/cloud.yaml) | [cloud.png](../../../examples/lib/cloud.png) | [Library: `cloud`]({{library-cloud}}) |
| lib/cloudanchors | [cloudanchors.pic](../../../examples/lib/cloudanchors.pic) | [cloudanchors.yaml](../../../examples/lib/cloudanchors.yaml) | [cloudanchors.png](../../../examples/lib/cloudanchors.png) | [Library: `cloud`]({{library-cloud}}) |
| lib/cloudlooks | [cloudlooks.pic](../../../examples/lib/cloudlooks.pic) | [cloudlooks.yaml](../../../examples/lib/cloudlooks.yaml) | [cloudlooks.png](../../../examples/lib/cloudlooks.png) | [Library: `cloud`]({{library-cloud}}) |
| lib/countries | [countries.pic](../../../examples/lib/countries.pic) | [countries.yaml](../../../examples/lib/countries.yaml) | [countries.png](../../../examples/lib/countries.png) | [Library: `countries`]({{library-countries}}) |
| lib/countriesanchors | [countriesanchors.pic](../../../examples/lib/countriesanchors.pic) | [countriesanchors.yaml](../../../examples/lib/countriesanchors.yaml) | [countriesanchors.png](../../../examples/lib/countriesanchors.png) | [Library: `countries`]({{library-countries}}) |
| lib/database | [database.pic](../../../examples/lib/database.pic) | [database.yaml](../../../examples/lib/database.yaml) | [database.png](../../../examples/lib/database.png) | [Library: `database`]({{library-database}}) |
| lib/databaseanchors | [databaseanchors.pic](../../../examples/lib/databaseanchors.pic) | [databaseanchors.yaml](../../../examples/lib/databaseanchors.yaml) | [databaseanchors.png](../../../examples/lib/databaseanchors.png) | [Library: `database`]({{library-database}}) |
| lib/document | [document.pic](../../../examples/lib/document.pic) | [document.yaml](../../../examples/lib/document.yaml) | [document.png](../../../examples/lib/document.png) | [Library: `document`]({{library-document}}) |
| lib/documentanchors | [documentanchors.pic](../../../examples/lib/documentanchors.pic) | [documentanchors.yaml](../../../examples/lib/documentanchors.yaml) | [documentanchors.png](../../../examples/lib/documentanchors.png) | [Library: `document`]({{library-document}}) |
| lib/flag | [flag.pic](../../../examples/lib/flag.pic) | [flag.yaml](../../../examples/lib/flag.yaml) | [flag.png](../../../examples/lib/flag.png) | [Library: `flag`]({{library-flag}}) |
| lib/flaganchors | [flaganchors.pic](../../../examples/lib/flaganchors.pic) | [flaganchors.yaml](../../../examples/lib/flaganchors.yaml) | [flaganchors.png](../../../examples/lib/flaganchors.png) | [Library: `flag`]({{library-flag}}) |
| lib/flagicons | [flagicons.pic](../../../examples/lib/flagicons.pic) | [flagicons.yaml](../../../examples/lib/flagicons.yaml) | [flagicons.png](../../../examples/lib/flagicons.png) |  |
| lib/flags | [flags.pic](../../../examples/lib/flags.pic) | [flags.yaml](../../../examples/lib/flags.yaml) | [flags.png](../../../examples/lib/flags.png) | [Library: `flags`]({{library-flags}}) |
| lib/flagsanchors | [flagsanchors.pic](../../../examples/lib/flagsanchors.pic) | [flagsanchors.yaml](../../../examples/lib/flagsanchors.yaml) | [flagsanchors.png](../../../examples/lib/flagsanchors.png) | [Library: `flags`]({{library-flags}}) |
| lib/flat | [flat.pic](../../../examples/lib/flat.pic) | [flat.yaml](../../../examples/lib/flat.yaml) | [flat.png](../../../examples/lib/flat.png) | [Libraries and search roots]({{libraries-and-search-roots}}) |
| lib/globe | [globe.pic](../../../examples/lib/globe.pic) | [globe.yaml](../../../examples/lib/globe.yaml) | [globe.png](../../../examples/lib/globe.png) | [Library: `globe`]({{library-globe}}) |
| lib/globeanchors | [globeanchors.pic](../../../examples/lib/globeanchors.pic) | [globeanchors.yaml](../../../examples/lib/globeanchors.yaml) | [globeanchors.png](../../../examples/lib/globeanchors.png) | [Library: `globe`]({{library-globe}}) |
| lib/globefocus | [globefocus.pic](../../../examples/lib/globefocus.pic) | [globefocus.yaml](../../../examples/lib/globefocus.yaml) | [globefocus.png](../../../examples/lib/globefocus.png) | [Library: `globe`]({{library-globe}}) |
| lib/heart | [heart.pic](../../../examples/lib/heart.pic) | [heart.yaml](../../../examples/lib/heart.yaml) | [heart.png](../../../examples/lib/heart.png) | [Library: `heart`]({{library-heart}}) |
| lib/heartanchors | [heartanchors.pic](../../../examples/lib/heartanchors.pic) | [heartanchors.yaml](../../../examples/lib/heartanchors.yaml) | [heartanchors.png](../../../examples/lib/heartanchors.png) | [Library: `heart`]({{library-heart}}) |
| lib/hierarchy | [hierarchy.pic](../../../examples/lib/hierarchy.pic) | [hierarchy.yaml](../../../examples/lib/hierarchy.yaml) | [hierarchy.png](../../../examples/lib/hierarchy.png) | [Library: `hierarchy`]({{library-hierarchy}}) |
| lib/hierarchyanchors | [hierarchyanchors.pic](../../../examples/lib/hierarchyanchors.pic) | [hierarchyanchors.yaml](../../../examples/lib/hierarchyanchors.yaml) | [hierarchyanchors.png](../../../examples/lib/hierarchyanchors.png) | [Library: `hierarchy`]({{library-hierarchy}}) |
| lib/k8s | [k8s.pic](../../../examples/lib/k8s.pic) | [k8s.yaml](../../../examples/lib/k8s.yaml) | [k8s.png](../../../examples/lib/k8s.png) | [Library: `k8s`]({{library-k8s}}) |
| lib/k8sanchors | [k8sanchors.pic](../../../examples/lib/k8sanchors.pic) | [k8sanchors.yaml](../../../examples/lib/k8sanchors.yaml) | [k8sanchors.png](../../../examples/lib/k8sanchors.png) | [Library: `k8s`]({{library-k8s}}) |
| lib/magnifier | [magnifier.pic](../../../examples/lib/magnifier.pic) | [magnifier.yaml](../../../examples/lib/magnifier.yaml) | [magnifier.png](../../../examples/lib/magnifier.png) | [Library: `magnifier`]({{library-magnifier}}) |
| lib/magnifieranchors | [magnifieranchors.pic](../../../examples/lib/magnifieranchors.pic) | [magnifieranchors.yaml](../../../examples/lib/magnifieranchors.yaml) | [magnifieranchors.png](../../../examples/lib/magnifieranchors.png) | [Library: `magnifier`]({{library-magnifier}}) |
| lib/nationalflags | [nationalflags.pic](../../../examples/lib/nationalflags.pic) | [nationalflags.yaml](../../../examples/lib/nationalflags.yaml) | [nationalflags.png](../../../examples/lib/nationalflags.png) |  |
| lib/note | [note.pic](../../../examples/lib/note.pic) | [note.yaml](../../../examples/lib/note.yaml) | [note.png](../../../examples/lib/note.png) | [Library: `note`]({{library-note}}) |
| lib/noteanchors | [noteanchors.pic](../../../examples/lib/noteanchors.pic) | [noteanchors.yaml](../../../examples/lib/noteanchors.yaml) | [noteanchors.png](../../../examples/lib/noteanchors.png) | [Library: `note`]({{library-note}}) |
| lib/paperclip | [paperclip.pic](../../../examples/lib/paperclip.pic) | [paperclip.yaml](../../../examples/lib/paperclip.yaml) | [paperclip.png](../../../examples/lib/paperclip.png) | [Library: `paperclip`]({{library-paperclip}}) |
| lib/paperclipanchors | [paperclipanchors.pic](../../../examples/lib/paperclipanchors.pic) | [paperclipanchors.yaml](../../../examples/lib/paperclipanchors.yaml) | [paperclipanchors.png](../../../examples/lib/paperclipanchors.png) | [Library: `paperclip`]({{library-paperclip}}) |
| lib/pictureicon | [pictureicon.pic](../../../examples/lib/pictureicon.pic) | [pictureicon.yaml](../../../examples/lib/pictureicon.yaml) | [pictureicon.png](../../../examples/lib/pictureicon.png) | [Library: `pictureicon`]({{library-pictureicon}}) |
| lib/pictureiconanchors | [pictureiconanchors.pic](../../../examples/lib/pictureiconanchors.pic) | [pictureiconanchors.yaml](../../../examples/lib/pictureiconanchors.yaml) | [pictureiconanchors.png](../../../examples/lib/pictureiconanchors.png) | [Library: `pictureicon`]({{library-pictureicon}}) |
| lib/prohibition | [prohibition.pic](../../../examples/lib/prohibition.pic) | [prohibition.yaml](../../../examples/lib/prohibition.yaml) | [prohibition.png](../../../examples/lib/prohibition.png) | [Library: `prohibition`]({{library-prohibition}}) |
| lib/puzzle | [puzzle.pic](../../../examples/lib/puzzle.pic) | [puzzle.yaml](../../../examples/lib/puzzle.yaml) | [puzzle.png](../../../examples/lib/puzzle.png) | [Library: `puzzle`]({{library-puzzle}}) |
| lib/puzzleanchors | [puzzleanchors.pic](../../../examples/lib/puzzleanchors.pic) | [puzzleanchors.yaml](../../../examples/lib/puzzleanchors.yaml) | [puzzleanchors.png](../../../examples/lib/puzzleanchors.png) | [Library: `puzzle`]({{library-puzzle}}) |
| lib/scroll | [scroll.pic](../../../examples/lib/scroll.pic) | [scroll.yaml](../../../examples/lib/scroll.yaml) | [scroll.png](../../../examples/lib/scroll.png) | [Library: `scroll`]({{library-scroll}}) |
| lib/scrollanchors | [scrollanchors.pic](../../../examples/lib/scrollanchors.pic) | [scrollanchors.yaml](../../../examples/lib/scrollanchors.yaml) | [scrollanchors.png](../../../examples/lib/scrollanchors.png) | [Library: `scroll`]({{library-scroll}}) |
| lib/seal | [seal.pic](../../../examples/lib/seal.pic) | [seal.yaml](../../../examples/lib/seal.yaml) | [seal.png](../../../examples/lib/seal.png) | [Library: `seal`]({{library-seal}}) |
| lib/sealanchors | [sealanchors.pic](../../../examples/lib/sealanchors.pic) | [sealanchors.yaml](../../../examples/lib/sealanchors.yaml) | [sealanchors.png](../../../examples/lib/sealanchors.png) | [Library: `seal`]({{library-seal}}) |
| lineends | [lineends.pic](../../../examples/lineends.pic) | [lineends.yaml](../../../examples/lineends.yaml) | [lineends.png](../../../examples/lineends.png) | [Hotspot and clipping]({{hotspot-and-clipping}}) |
| linelabels | [linelabels.pic](../../../examples/linelabels.pic) | [linelabels.yaml](../../../examples/linelabels.yaml) | [linelabels.png](../../../examples/linelabels.png) | [Texts of lines]({{texts-of-lines}}) |
| loops | [loops.pic](../../../examples/loops.pic) | [loops.yaml](../../../examples/loops.yaml) | [loops.png](../../../examples/loops.png) | [Loops]({{loops}}) |
| multilines | [multilines.pic](../../../examples/multilines.pic) | [multilines.yaml](../../../examples/multilines.yaml) | [multilines.png](../../../examples/multilines.png) | [Gradients along lines and fades]({{gradients-along-lines}}) |
| order | [order.pic](../../../examples/order.pic) | [order.yaml](../../../examples/order.yaml) | [order.png](../../../examples/order.png) | [Drawing order]({{drawing-order}}) |
| outlines | [outlines.pic](../../../examples/outlines.pic) | [outlines.yaml](../../../examples/outlines.yaml) | [outlines.png](../../../examples/outlines.png) | [Gradients along lines and fades]({{gradients-along-lines}}) |
| params | [params.pic](../../../examples/params.pic) | [params.yaml](../../../examples/params.yaml) | [params.png](../../../examples/params.png) | [Typed parameters]({{typed-parameters}}) |
| patternrotate | [patternrotate.pic](../../../examples/patternrotate.pic) | [patternrotate.yaml](../../../examples/patternrotate.yaml) | [patternrotate.png](../../../examples/patternrotate.png) | [Fill]({{fill}}) |
| patterns | [patterns.pic](../../../examples/patterns.pic) | [patterns.yaml](../../../examples/patterns.yaml) | [patterns.png](../../../examples/patterns.png) |  |
| project | [project.pic](../../../examples/project.pic) | [project.yaml](../../../examples/project.yaml) | [project.png](../../../examples/project.png) | [Projections]({{projections}}) |
| pull | [pull.pic](../../../examples/pull.pic) | [pull.yaml](../../../examples/pull.yaml) | [pull.png](../../../examples/pull.png) | [Distorted shapes]({{distorted-shapes}}) |
| qualified | [qualified.pic](../../../examples/qualified.pic) | [qualified.yaml](../../../examples/qualified.yaml) | [qualified.png](../../../examples/qualified.png) | [Include and library]({{include-and-library}}) |
| refs | [refs.pic](../../../examples/refs.pic) | [refs.yaml](../../../examples/refs.yaml) | [refs.png](../../../examples/refs.png) | [Element references]({{element-references}}) |
| resizable | [resizable.pic](../../../examples/resizable.pic) | [resizable.yaml](../../../examples/resizable.yaml) | [resizable.png](../../../examples/resizable.png) | [Resizable elements]({{resizable-elements}}) |
| richtext | [richtext.pic](../../../examples/richtext.pic) | [richtext.yaml](../../../examples/richtext.yaml) | [richtext.png](../../../examples/richtext.png) | [Formatted texts]({{formatted-texts}}) |
| routes | [routes.pic](../../../examples/routes.pic) | [routes.yaml](../../../examples/routes.yaml) | [routes.png](../../../examples/routes.png) | [Line]({{line}}) |
| scopes | [scopes.pic](../../../examples/scopes.pic) | [scopes.yaml](../../../examples/scopes.yaml) | [scopes.png](../../../examples/scopes.png) | [Scopes]({{scopes}}) |
| sectoredges | [sectoredges.pic](../../../examples/sectoredges.pic) | [sectoredges.yaml](../../../examples/sectoredges.yaml) | [sectoredges.png](../../../examples/sectoredges.png) | [Sectors]({{sectors}}) |
| showcase | [showcase.pic](../../../examples/showcase.pic) | [showcase.yaml](../../../examples/showcase.yaml) | [showcase.png](../../../examples/showcase.png) |  |
| squareends | [squareends.pic](../../../examples/squareends.pic) | [squareends.yaml](../../../examples/squareends.yaml) | [squareends.png](../../../examples/squareends.png) | [Hotspot and clipping]({{hotspot-and-clipping}}) |
| strokealign | [strokealign.pic](../../../examples/strokealign.pic) | [strokealign.yaml](../../../examples/strokealign.yaml) | [strokealign.png](../../../examples/strokealign.png) | [Gradients along lines and fades]({{gradients-along-lines}}) |
| strokepaint | [strokepaint.pic](../../../examples/strokepaint.pic) | [strokepaint.yaml](../../../examples/strokepaint.yaml) | [strokepaint.png](../../../examples/strokepaint.png) | [Stroke]({{stroke}}) |
| styles | [styles.pic](../../../examples/styles.pic) | [styles.yaml](../../../examples/styles.yaml) | [styles.png](../../../examples/styles.png) | [Types]({{types}}) |
| table | [table.pic](../../../examples/table.pic) | [table.yaml](../../../examples/table.yaml) | [table.png](../../../examples/table.png) | [Table]({{table}}) |
| taper | [taper.pic](../../../examples/taper.pic) | [taper.yaml](../../../examples/taper.yaml) | [taper.png](../../../examples/taper.png) | [Tapered lines]({{tapered-lines}}) |
| text | [text.pic](../../../examples/text.pic) | [text.yaml](../../../examples/text.yaml) | [text.png](../../../examples/text.png) |  |
| textparts | [textparts.pic](../../../examples/textparts.pic) | [textparts.yaml](../../../examples/textparts.yaml) | [textparts.png](../../../examples/textparts.png) | [Formatted texts]({{formatted-texts}}) |
| tiles | [tiles.pic](../../../examples/tiles.pic) | [tiles.yaml](../../../examples/tiles.yaml) | [tiles.png](../../../examples/tiles.png) | [Element patterns]({{element-patterns}}) |
| tree | [tree.pic](../../../examples/tree.pic) | [tree.yaml](../../../examples/tree.yaml) | [tree.png](../../../examples/tree.png) | [Tree]({{tree}}) |
| units | [units.pic](../../../examples/units.pic) | [units.yaml](../../../examples/units.yaml) | [units.png](../../../examples/units.png) | [Numbers, ratios, lengths and angles]({{value-types}}) |
| upright | [upright.pic](../../../examples/upright.pic) | [upright.yaml](../../../examples/upright.yaml) | [upright.png](../../../examples/upright.png) | [Upright elements]({{upright-elements}}) |
| uprightends | [uprightends.pic](../../../examples/uprightends.pic) | [uprightends.yaml](../../../examples/uprightends.yaml) | [uprightends.png](../../../examples/uprightends.png) | [Hotspot and clipping]({{hotspot-and-clipping}}) |
| warp | [warp.pic](../../../examples/warp.pic) | [warp.yaml](../../../examples/warp.yaml) | [warp.png](../../../examples/warp.png) | [Warped shapes]({{warped-shapes}}) |
| warpable | [warpable.pic](../../../examples/warpable.pic) | [warpable.yaml](../../../examples/warpable.yaml) | [warpable.png](../../../examples/warpable.png) | [Not warpable elements]({{warpable-elements}}) |
| warpdiamond | [warpdiamond.pic](../../../examples/warpdiamond.pic) | [warpdiamond.yaml](../../../examples/warpdiamond.yaml) | [warpdiamond.png](../../../examples/warpdiamond.png) | [Warped shapes]({{warped-shapes}}) |
| warptexts | [warptexts.pic](../../../examples/warptexts.pic) | [warptexts.yaml](../../../examples/warptexts.yaml) | [warptexts.png](../../../examples/warptexts.png) | [Texts of warped and distorted shapes]({{texts-of-warped-shapes}}) |
| wave | [wave.pic](../../../examples/wave.pic) | [wave.yaml](../../../examples/wave.yaml) | [wave.png](../../../examples/wave.png) | [Gradients along lines and fades]({{gradients-along-lines}}) |
| wrap | [wrap.pic](../../../examples/wrap.pic) | [wrap.yaml](../../../examples/wrap.yaml) | [wrap.png](../../../examples/wrap.png) | [Text]({{text}}) |
<!-- /examples -->

<p align="center"><img src="../../../examples/showcase.png" alt="showcase"></p>

{{pic-usage}}
## Usage

The format is registered as [frontend](../frontends.go) `pic` (`pic.Frontend`).
The command `picture` reads files with the extension `.pic` in this format,
`-input pic` selects it for other files and stdin:

```
picture drawing.pic                  # writes drawing.svg
picture -input pic < drawing.txt > drawing.svg
```

In Go:

```go
doc, err := pic.Parse(src)          // *spec.Document
svg, err := renderer.Render(doc)

node, err := pic.ToYAML(src)        // the YAML node of the document
text, err := pic.YAML(src)          // the YAML text
src, err := pic.FromYAML(node)      // the PIC like format of a YAML node
```

{{pic-statements}}
## Statements

A description is a sequence of statements, one per line or separated by
`;`. A backslash at the end of a line continues the statement on the next
line, also within values (for example after a comma of a flow collection
or in an expression); within brackets a value may continue on the next
line without it. `#` followed by a space starts a comment (at the
beginning of a line any `#`).

See [Syntax]({{pic-syntax}}) for the complete grammar.

| Statement | Meaning |
|---|---|
| `[name:] type ...` | an element, see [Elements]({{pic-elements}}) |
| `[name:] [ statements ] ...` | a group |
| `edges [ statements ]`, `groups [ statements ]` | the edges and groups of nodes in the block of a graph |
| `setting: value` | a document setting, e.g. `background: white`; `version: 1` states the format version (like in YAML) |
| `let name = value` | a variable |
| `func name(args) = expression` | a user defined function |
| `style name: attributes` | a named style (top level, components, groups) |
| `type name: type attributes` | a named type (top level, components, groups) |
| `component name(params) { statements }` | a component (top level only) |
| `repeat ... { statements }` | a repetition |

{{pic-elements}}
## Elements

An element is written as

```
[name:] type ["text" ...] [WxH] {attribute}
```

- `name:` names the element (quoted for templates, e.g. `"b${i}":`). A
  space follows the colon: a colon between names without spaces joins
  them to one qualified name (`net:cloud`, the definitions of a named
  include). Names that are attributes or settings are quoted
  (`"text": box`).
- `type` is an element type (`rect`, `box`, `circle`, `line`, `arrow`,
  `text`, ...) or the name of a component. Without type the element is a
  plain element of the default type (for example with `use`).
- Quoted strings are the text of the element; several strings are lines.
- `WxH` is the size with numbers, e.g. `100x50` (with expressions:
  `size: (130, h)`).
- Attributes are the fields of YAML elements with their names: `fill`,
  `stroke`, `corners`, `radius`, `rotate`, `text`, ... For component
  instances, the parameters of the component are attributes as well (they
  become the `params` of the element). An attribute is

  - `key: value`: `fill: gold`, `width: 2 * w`, `text: title`,
  - a flag without value, which is `true`: `shadow`, `smooth`,
  - a word of the fixed set of values of exactly one field, which implies
    the field: `down` is `flow: down`, `pack` is `cell: pack`,
  - a part of a sentence: `with anchor`, `at point`, `from point`,
    `to point`, `via points`, `around points`, `style name`, `above
    name`, `below name`, `use element`, `if condition`,
  - an arrow: `->`, `<-`, `<->`.

A quoted text and a `text` attribute with a mapping are merged: `box "Done"
text: {bold}` is `text: {value: Done, bold: true}`.

{{pic-values}}
### Values

The value of an attribute after `key:` is

- an [expression]({{pic-expressions}}): `fill: lighten(c, 20%)`,
  `width: 2 * w`, `text: title`; a literal (`12`, `5mm`, `50%`,
  `gold`) is a value as well,
- a quoted string, which is always a text: `stroke: "2 dashed darkorange"`,
  `font: "sans-serif"`, `fill: "#ff0000"`, also `"5mm"`; `${...}`
  composes texts: `label: "${name} 1"`,
- a word of the fixed set of values of the field: `flow: down`,
  `cellAnchor: s`,
- a flow collection: `{color: red, opacity: 50%}` or `[1, 2]`. Its
  values follow the same rules for the fields of their type, keys
  without value are flags (`text: {value: "hello", follow, bold}` is
  `follow: true, bold: true`) or words implying their field
  (`corners: {size: 10, round}` is `style: round`),
- a point for the fields with points (`at`, `from`, `to`, `junction`,
  `anchors`, parameters of type `point`): `at a.e + (60,0)`.

The value ends where the expression ends; what follows must be the next
attribute or the end of the statement. A text that is not quoted is
reported: `stroke: 1 dashed gray` is an error, `stroke: "1 dashed gray"` is
the shorthand.

`via` and `around` take comma separated lists: `via a.e + (0, 20), b.w`.

Vectors in points are written with a comma as usual: `(60, -10)`. In the
YAML format their components are separated by `;`, the translation
rewrites the commas of parentheses that are no function calls: `at
(x(mid(a, b)), y(c.n))` is `at: (x(mid(a, b)); y(c.n))`. Quoted strings
and `${...}` are kept. In expressions `(a, b)` is a dimension
(`size: (w, 50)`).

{{pic-placement}}
### Placement

`with .anchor at point` places the element with its anchor at the point
(PIC style), it is `anchor: anchor` and `at: point`:

```
b: diamond "Check?" with .w at a.e + (60,0)
```

`at` alone places the reference point of the element, its centroid (the
center for symmetric shapes and instances); without `at` the element is
placed by the flow of its container. The anchor may also be given without
dot: `with w`.

{{pic-lines-and-arrows}}
### Lines and arrows

Lines use `from`, `to` and `via`; `->`, `<-` and `<->` set the arrow heads
(`arrow end`, `arrow start`, `arrow both`):

```
line from b.s to d.n <->
line "go" from a.e to b.w ->
```

{{pic-groups}}
### Groups

`[ statements ]` is a group; its statements may name and place elements
relative to each other. Attributes after the `]` belong to the group:

```
g: [ x: circle radius: 5; y: box 20x20 with .n at x.s ] with .nw at a.sw - (0, 40)
```

{{pic-align-and-tables}}
### Align and tables

`align [ statements ]` aligns and distributes its elements like a group
([align]({{align}})), `table [ rows ]` arranges elements in
rows and columns ([table]({{table}})). A row is `[ cells ]`;
a cell is an element, a single quoted string (a text element) or `~` (an
empty cell). `repeat` is possible for rows (its body are rows) and for
cells (its body are cells):

```
align [ square size: 30; circle radius: 25; rect 20x70 ] gap: {x: 10} cellAnchor: s

table [
  [ ~; repeat s in shapes { ${s} size: 40 } ]
  [ "shape"; repeat s in shapes { "${s}" } ]
  repeat k in [1, 2] {
    [ "× ${k}"; repeat r in [5, 10] { circle radius: r * k } ]
  }
] gap: {x: 20, y: 10} cell: {x: max}
```

The examples [align.pic](../../../examples/pic/align.pic) and
[table.pic](../../../examples/pic/table.pic) are the translations of
[align.yaml](../../../examples/align.yaml) and
[table.yaml](../../../examples/table.yaml).

<p align="center"><img src="../../../examples/table.png" alt="table"></p>

{{pic-lists}}
### Graphs, trees and lists of elements

A field taking a list of elements (`nodes`, `edges`, `groups`, `children`,
`lanes`, ...) is given as a block `key [ statements ]` without colon: each
statement is an entry of the list, one per line or separated by `;`. The
statements are those of a group (names, types, texts, attributes and
`repeat`), declarations (`let`, `func`, `style name:`, `type name:`) are not possible.
The flow form `key: [{...}, ...]` of the YAML format is possible as well.

The statements of the block of a graph, `graph [ statements ]`, are its
nodes; in this block `edges [ ... ]` and `groups [ ... ]` give the edges
and the groups of nodes of the graph. An edge is a line statement with
`from` and `to` (without type it takes the type of `edgeDefaults`), the
arrows set its heads. Like for groups, the attributes of the graph follow
the `]`:

```
g: graph [
  a: box "a" 60x26
  b: circle "b"
  repeat i count 3 { circle "n${i}" }
  edges [
    from a.* to b.*
    from b.* to a.* <-> stroke: {color: crimson} minLength: 90
  ]
  groups [ members: ["a", "b"] caption: "team" ]
] edgeLength: 80 edgeDefaults: {type: arrow}

tree [
  "Root" children [
    "A" children [ "A1"; "A2" ]
    "B"
  ]
] edges: {manhattan}
```

Each node and edge has its own line: in the editor a click on a node or
an edge of the picture shows its statement. The examples
[graph.pic](../../../examples/graph.pic) and
[tree.pic](../../../examples/tree.pic) are the translations of
[graph.yaml](../../../examples/graph.yaml) and
[tree.yaml](../../../examples/tree.yaml).

{{pic-document-settings}}
## Document settings

Fields of the document are written as `field: value`: `background: white`,
`margin: 20`, `gap: 10`, `flow: right`, `defaults: {stroke: {width: 1.5}}`, ...
Boolean settings without value are `true` (`fontCheck`).

{{pic-variables-and-functions}}
## Variables and functions

```
let main = steelblue
func shade(i) = mix(main, white, i * 20%)
```

are `vars: {main: steelblue}` and `functions: {"shade(i)": "mix(main, white, i * 20%)"}`.
The value of a variable is an [expression]({{pic-expressions}}): `let h = 34 + len(items) * 20`,
`let t = "hello"`.
Variables and functions in components, groups and repetitions are local to
them.

{{pic-styles}}
## Styles and types

```
style look: fill: gold stroke: "1 black" shadow
type node: box 80x30 style look
type warn: node stroke: "2 red"

a: node "A"
warn "B" at a.e + (60,0)
```

The attributes of a style are those of elements, without a type: a style
only sets the look. A type starts with the type it is based on (a
built-in type, a component or another type), followed by the attributes
like an element; it is used like a built-in type. `restyle` is an
attribute (of the document a setting, of components a statement of the
body), element paths are quoted: `c: card restyle: {look: {corners: 4}, ".box": {fill: gold}}`. See
[Styles]({{styles}}), [Types]({{types}}) and [Restyle]({{restyle}}) of the
YAML format.

{{pic-components}}
## Components

```
component card(title: string, icon: element = {type: circle}, items: elements = [], color = steelblue) {
  let h = 34 + len(items) * 20
  frame: rect size: (130, h) fill: lighten(color, 85%) stroke: color
  head:  rect 130x24 text: title with .n at frame.n fill: color
  icon:  use icon with .w at head.w + (6, 0)
}

c1: card title: "Services" icon: {type: star, radius: 8} at (0, 0)
```

A parameter is `name`, `name = default`, `name: type` or `name: type =
default` (types as for YAML components, e.g. `string`, `color`, `point`,
`element`, `elementref`). Component settings like `gap`, `flow`, `anchors`
or `restyle` are statements of the body; styles, types, variables and
functions are local to the component. Components can only be declared at
the top level, before or after their use. Parameters take precedence over element
fields of the same name: `card size: 30` sets the parameter `size` of a
component `card(size)`. A parameter without value is `true`.

{{pic-expressions}}
## Expressions

Every value after `key:` is an expression of the [expression
language]({{expressions}}) (and points are [point expressions]({{points}})),
there is no `${...}` needed:

```
let c = steelblue
box fill: c size: 2 * 30 stroke: "1 ${c}"
box fill: lighten(gold, 20%) text: {font: "sans-serif"}
repeat s, k in [20, 40] { square size: s at (k * 50, 0) text: "size ${s}" }
```

is

```yaml
vars: {c: steelblue}
elements:
  - {type: box, fill: "${c}", size: "${2 * 30}", stroke: "1 ${c}"}
  - {type: box, fill: "${lighten(gold, 20%)}", text: {font: sans-serif}}
  - repeat: {var: s, index: k, values: [20, 40]}
    elements:
      - {type: square, size: "${s}", at: "(${k} * 50; 0)", text: "size ${s}"}
```

- Literals are expressions with their own value: numbers (`12`, `50%`,
  `5mm`), colors (`gold`) and `true`, `false`, `none`. They are kept in
  YAML, other expressions become `${...}` templates.
- `${...}` composes names: `circle "n${i}"`, `dot at x.joint${k}`. It is
  part of one word (the lexer keeps it as a whole), in a point expression
  a part of a name or an operand inserted as a whole, as in the YAML
  format (see [variables and expressions]({{variables-and-expressions}})).
  The name of a variable gives its value in an expression (`at (k * 50,
  0)`), a `${...}` next to a name makes its value part of the name.
- The names of an expression are variables (`let`), functions (`func`),
  parameters of the enclosing components, variables of the enclosing
  repetitions, built-in functions, colors and constants.
- Quoted strings are texts, also `"5mm"` (a value is written without
  quotes: `width: 5mm`); `${...}` composes texts: `"size ${s}"`. Texts
  that are no expression are quoted: the shorthands `stroke: "1 dashed
  gray"`, fonts `font: "sans-serif"`, colors `"#ff0000"`, names of
  patterns or arrow heads.
- Fields with a fixed set of values take the values as words:
  `flow: down`, `cell: pack`, `cellAnchor: s`, `type: circle`.
- In point expressions the variables and parameters are inserted:
  `at (k * 50, 0)` is `(${k} * 50; 0)`.
- Variables are visible in their block (document, group, component,
  repetition) and its nested blocks, also before their declaration. A
  variable hides a color with the same name: with `let red = 3`,
  `fill: red` is 3.
- Names after a dot are anchors or fields: in `a.e` the `e` is no variable.

{{pic-repetitions}}
## Repetitions

```
repeat 3 { circle }
repeat i from 0 to 4 step 2 { box text: str(i) }
repeat item, k in items { use item at (0, -k * 20) }
repeat v in ["a", "b"] if show { box "value ${v}" }
```

`repeat [var [, index]]` is followed by a count (`3` or `count 3`),
`from A to B [step S]` or `in values`, optionally `if condition`, and the
repeated statements in braces. A single name before the braces is the count
if it is a declared variable (`let n = 3; repeat n { circle }`), otherwise
the loop variable. The count, the bounds, the values and the condition are
expressions.

{{pic-syntax}}
## Syntax

The complete grammar in EBNF (`{ x }`: any number, `[ x ]`: optional,
`|`: alternative, quoted: literal tokens):

```ebnf
description = { statement } ;
statement   = element
            | "let" name "=" value
            | "func" name "(" [ name { "," name } ] ")" "=" expression
            | "style" name ":" element
            | "component" name [ "(" [ param { "," param } ] ")" ] "{" { statement } "}"
            | "repeat" spec "{" { statement } "}"
            | setting ":" value | flag ;

element     = [ ( name | string ) ":" ] [ kind ] { string } [ size ] { attribute } ;
kind        = type                                   (* element type or component *)
            | "[" { statement } "]"                  (* group *)
            | "align" "[" { statement } "]"
            | "table" "[" { row } "]"
            | ( "tree" | "graph" ) "[" { statement } "]" ;  (* graph: nodes, edges [...], groups [...] *)
attribute   = ( field | parameter ) ":" value     (* key: value *)
            | flag | parameter                     (* true *)
            | word                                 (* implies its field *)
            | sentence text                        (* at p, style s, ... *)
            | "with" anchor | arrow
            | listfield "[" { statement } "]" ;      (* nodes [ ... ], children [ ... ] *)
listfield   = "nodes" | "edges" | "groups" | "children" | "lanes" | "elements" ;
sentence    = "at" | "from" | "to" | "via" | "around" | "style" | "above"
            | "below" | "use" | "if" ;
arrow       = "->" | "<-" | "<->" ;
size        = dimension "x" dimension ;              (* one word: 100x50 *)
dimension   = number | "${" expression "}" ;
value       = expression | string | word | point | flow ;
flow        = "{" [ entry { "," entry } ] "}" | "[" [ value { "," value } ] "]" ;
entry       = key ":" value | flag | word ;

row         = "[" { cell } "]" | "repeat" spec "{" { row } "}" ;
cell        = element | string | "~" | "repeat" spec "{" { cell } "}" ;

spec        = [ name [ "," name ] ]
              ( count | "count" value | "from" value "to" value [ "step" value ] | "in" value )
              [ "if" expression ] ;
param       = name [ ":" ptype ] [ "=" value ] ;
expression  = (* the expression language, ends where it cannot be continued *) ;
```

Statements and cells are separated by line ends or `;`.

Tokens:

- A **name** consists of letters, digits and `_`. A quoted string before
  `:` names an element by a template (`"b${i}":`).
- A **string** is enclosed in `"` or `'` and ends on the same line. Only
  double quoted strings have escapes: `\n`, `\t`, `\"`, `\`. A `\` at the
  end of a line in a double quoted string continues the string on the next
  line: the line break and the indentation of the next line are not part of
  the string (`"a long \` and `  text"` is `a long text`).
- A **word** ends at a space, a quote or one of `: ; , = ( ) [ ] { }`;
  `${...}` belongs to the word, also with spaces inside. Expressions are
  read by the parser of the expression language, which ends at the first
  token that cannot continue the expression.
- `#` followed by a space, or at the beginning of a line, starts a comment
  up to the end of the line. A `\` at the end of a line continues the
  statement.

Rules beyond the grammar:

- **type**: the first word of an element is its type if it is an element
  type, a component (also declared later) or no attribute name, flag or
  word of a field (and no `:` follows). So a misspelled attribute at the
  beginning of a statement is reported as an unknown element type.
- **attribute**: for instances of components the parameters take
  precedence over element fields of the same name: with
  `component c(size = 10) { ... }`, `c size: 30` sets the parameter.
- **value**: see [Values]({{pic-values}}). The text of a sentence part
  ends at the next attribute (a key with `:`, a flag, a word of a field,
  a sentence word or a parameter), an arrow or the end of the statement.
  `via` and `around` take comma separated lists.
- **word**: a word of the fixed set of values of a field (`flow`, `cell`,
  `group`, `route`, ...) implies the field if exactly one field of the
  element has it; other words need the key (`cellAnchor: s`).
- **anchor**: any anchor, with or without leading dot: `with .sw`,
  `with sw`, `with centroid`, `with v1`, `with @30`.
- **string** as cell: a cell is a text cell only if the string stands
  alone; `"a" fill: red` is an element with a text.
- **spec**: a name directly followed by `{` is the count if it is a
  declared variable or parameter, otherwise the loop variable (and the
  count is missing).
- **setting**: document settings at the top level (`background`, `margin`,
  `gap`, `defaults`, ...), component settings (`gap`, `flow`, `anchors`,
  `restyle`, `description`) in component bodies.
- Where statements may appear: `component` only at the top level; `style`
  at the top level and in components and groups; `let`, `func` and
  elements everywhere (also in repetitions, `align` and table cells:
  elements only).

{{pic-translation-to-yaml}}
## Translation to YAML

`pic.YAML` returns the YAML representation of a description, the base for
learning the correspondence or for moving a drawing to YAML:

| PIC like | YAML |
|---|---|
| `a: box "x" 10x20` | `{name: a, type: box, text: x, size: [10, 20]}` |
| `with .w at p` | `anchor: w, at: p` |
| `shadow` | `shadow: true` |
| `->`, `<-`, `<->` | `arrow: end`, `arrow: start`, `arrow: both` |
| `via p1, p2` | `via: [p1, p2]` |
| `(60, -10)` | `(60;-10)` |
| `down` | `flow: down` |
| `card title: "X"` | `{type: card, params: {title: X}}` |
| `fill: c` (variable `c`) | `fill: ${c}` |
| `width: 2cm` | `width: 2cm` |
| `stroke: "1 ${c}"` | `stroke: 1 ${c}` |
| `at (k * 50, 0)` | `at: (${k} * 50; 0)` |
| `[ ... ]` | `elements: [...]` |
| `graph [ a: box; edges [ from a.* to b.* ] ]` | `{type: graph, nodes: [{name: a, type: box}], edges: [{from: a.*, to: b.*}]}` |
| `"r" children [ "a"; "b" ]` | `{text: r, children: [{text: a}, {text: b}]}` |

{{pic-translation-from-yaml}}
## Translation from YAML

`pic.FromYAML` (`pic.FromYAMLText` for a YAML text) is the reverse: it
writes a description in this format. Every value is written in its most
readable form that is translated back into the same YAML value:
expressions without `${...}`, literals, words of fields, flags and
vectors with a comma where possible, otherwise quoted strings. Comments are kept. The fields
of an element without type are ordered such that the first one is not read
as type, statement or setting (`"A" style node`, `style node gap: 10`);
a field with its key is never read as type (`text: {bold} style node`). Lists of elements (nodes, edges, children, ...) are written as
blocks with one statement per line, if all entries are elements. Statements longer than 100 characters are continued on the next
lines (a `\` at the end of the line, the continuation lines indented),
preferably after commas and between the attributes, else at blanks in
double quoted strings (continued on the next line, see
[Syntax]({{pic-syntax}})).

```go
src, err := pic.FromYAMLText(yamlText)
src, err := pic.FromYAML(node)      // a *yaml.Node of the document
```

The command converts with `-format yaml|pic` (or the extension of the
output file):

```
picture -format pic drawing.yaml     # writes drawing.pic
picture -o drawing.yaml drawing.pic
picture -o - -format pic drawing.pic # normalized
```

Descriptions that cannot be expressed in this format are reported as
errors: element lists given by an expression (`- ${items}`), unknown
fields, fields of a component instance named like a parameter of the
component, and parameter defaults spanning several lines. The test of
[internal/descriptions](../../../internal/descriptions/descriptions_test.go)
checks for all examples that they render the same SVG after the conversion
from YAML to this format and back.
