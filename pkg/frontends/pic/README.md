# PIC like format

<!-- toc -->
- [Example](#example)
- [Usage](#usage)
- [Statements](#statements)
- [Elements](#elements)
  - [Values](#values)
  - [Placement](#placement)
  - [Lines and arrows](#lines-and-arrows)
  - [Groups](#groups)
  - [Align and tables](#align-and-tables)
- [Document settings](#document-settings)
- [Variables and functions](#variables-and-functions)
- [Styles](#styles)
- [Components](#components)
- [Expressions](#expressions)
- [Repetitions](#repetitions)
- [Syntax](#syntax)
- [Translation to YAML](#translation-to-yaml)
- [Translation from YAML](#translation-from-yaml)
<!-- /toc -->

The package `github.com/mandelsoft/picture/pkg/frontends/pic` implements a compact
text format for picture descriptions, inspired by the classic Unix tool PIC.
It is an alternative notation for the [YAML format](../../../README.md): a
description is translated into the YAML representation, so every feature
(element types, points, anchors, components, styles, expressions,
repetitions) is available and works the same way. Error messages refer to
the lines and columns of the `.pic` source.

## Example

```
background white
style node: fill {gradient: [lightsteelblue, white]} shadow

a: rect "Start" 100x50 style node corners {size: 10, style: round}
b: diamond "Check?" with .w at a.e + (60,0) fill {color: gold, opacity: 0.6}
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
to their YAML version. Most of them are generated from the YAML
description by `go generate` (with a marker in the first line), the ones
marked "by hand" are written in this format directly and use its compact
forms. All of them render exactly the same picture as their YAML version
(checked by the tests and `make check`):

<!-- examples -->
| example | PIC like | YAML | picture |
|---|---|---|---|
| align (by hand) | [align.pic](../../../examples/align.pic) | [align.yaml](../../../examples/align.yaml) | [align.png](../../../examples/align.png) |
| blockarrows | [blockarrows.pic](../../../examples/blockarrows.pic) | [blockarrows.yaml](../../../examples/blockarrows.yaml) | [blockarrows.png](../../../examples/blockarrows.png) |
| border | [border.pic](../../../examples/border.pic) | [border.yaml](../../../examples/border.yaml) | [border.png](../../../examples/border.png) |
| captionorient | [captionorient.pic](../../../examples/captionorient.pic) | [captionorient.yaml](../../../examples/captionorient.yaml) | [captionorient.png](../../../examples/captionorient.png) |
| clip | [clip.pic](../../../examples/clip.pic) | [clip.yaml](../../../examples/clip.yaml) | [clip.png](../../../examples/clip.png) |
| compass | [compass.pic](../../../examples/compass.pic) | [compass.yaml](../../../examples/compass.yaml) | [compass.png](../../../examples/compass.png) |
| components (by hand) | [components.pic](../../../examples/components.pic) | [components.yaml](../../../examples/components.yaml) | [components.png](../../../examples/components.png) |
| connectors | [connectors.pic](../../../examples/connectors.pic) | [connectors.yaml](../../../examples/connectors.yaml) | [connectors.png](../../../examples/connectors.png) |
| elementlabels | [elementlabels.pic](../../../examples/elementlabels.pic) | [elementlabels.yaml](../../../examples/elementlabels.yaml) | [elementlabels.png](../../../examples/elementlabels.png) |
| elements/arrow | [arrow.pic](../../../examples/elements/arrow.pic) | [arrow.yaml](../../../examples/elements/arrow.yaml) | [arrow.png](../../../examples/elements/arrow.png) |
| elements/circle | [circle.pic](../../../examples/elements/circle.pic) | [circle.yaml](../../../examples/elements/circle.yaml) | [circle.png](../../../examples/elements/circle.png) |
| elements/component | [component.pic](../../../examples/elements/component.pic) | [component.yaml](../../../examples/elements/component.yaml) | [component.png](../../../examples/elements/component.png) |
| elements/diamond | [diamond.pic](../../../examples/elements/diamond.pic) | [diamond.yaml](../../../examples/elements/diamond.yaml) | [diamond.png](../../../examples/elements/diamond.png) |
| elements/ellipse | [ellipse.pic](../../../examples/elements/ellipse.pic) | [ellipse.yaml](../../../examples/elements/ellipse.yaml) | [ellipse.png](../../../examples/elements/ellipse.png) |
| elements/group | [group.pic](../../../examples/elements/group.pic) | [group.yaml](../../../examples/elements/group.yaml) | [group.png](../../../examples/elements/group.png) |
| elements/image | [image.pic](../../../examples/elements/image.pic) | [image.yaml](../../../examples/elements/image.yaml) | [image.png](../../../examples/elements/image.png) |
| elements/line | [line.pic](../../../examples/elements/line.pic) | [line.yaml](../../../examples/elements/line.yaml) | [line.png](../../../examples/elements/line.png) |
| elements/path | [path.pic](../../../examples/elements/path.pic) | [path.yaml](../../../examples/elements/path.yaml) | [path.png](../../../examples/elements/path.png) |
| elements/point | [point.pic](../../../examples/elements/point.pic) | [point.yaml](../../../examples/elements/point.yaml) | [point.png](../../../examples/elements/point.png) |
| elements/polygon | [polygon.pic](../../../examples/elements/polygon.pic) | [polygon.yaml](../../../examples/elements/polygon.yaml) | [polygon.png](../../../examples/elements/polygon.png) |
| elements/rect | [rect.pic](../../../examples/elements/rect.pic) | [rect.yaml](../../../examples/elements/rect.yaml) | [rect.png](../../../examples/elements/rect.png) |
| elements/sector | [sector.pic](../../../examples/elements/sector.pic) | [sector.yaml](../../../examples/elements/sector.yaml) | [sector.png](../../../examples/elements/sector.png) |
| elements/smooth | [smooth.pic](../../../examples/elements/smooth.pic) | [smooth.yaml](../../../examples/elements/smooth.yaml) | [smooth.png](../../../examples/elements/smooth.png) |
| elements/square | [square.pic](../../../examples/elements/square.pic) | [square.yaml](../../../examples/elements/square.yaml) | [square.png](../../../examples/elements/square.png) |
| elements/star | [star.pic](../../../examples/elements/star.pic) | [star.yaml](../../../examples/elements/star.yaml) | [star.png](../../../examples/elements/star.png) |
| elements/text | [text.pic](../../../examples/elements/text.pic) | [text.yaml](../../../examples/elements/text.yaml) | [text.png](../../../examples/elements/text.png) |
| elements/triangle | [triangle.pic](../../../examples/elements/triangle.pic) | [triangle.yaml](../../../examples/elements/triangle.yaml) | [triangle.png](../../../examples/elements/triangle.png) |
| expressions | [expressions.pic](../../../examples/expressions.pic) | [expressions.yaml](../../../examples/expressions.yaml) | [expressions.png](../../../examples/expressions.png) |
| fonts | [fonts.pic](../../../examples/fonts.pic) | [fonts.yaml](../../../examples/fonts.yaml) | [fonts.png](../../../examples/fonts.png) |
| gofonts | [gofonts.pic](../../../examples/gofonts.pic) | [gofonts.yaml](../../../examples/gofonts.yaml) | [gofonts.png](../../../examples/gofonts.png) |
| gradients | [gradients.pic](../../../examples/gradients.pic) | [gradients.yaml](../../../examples/gradients.yaml) | [gradients.png](../../../examples/gradients.png) |
| graph | [graph.pic](../../../examples/graph.pic) | [graph.yaml](../../../examples/graph.yaml) | [graph.png](../../../examples/graph.png) |
| graphcollapsed | [graphcollapsed.pic](../../../examples/graphcollapsed.pic) | [graphcollapsed.yaml](../../../examples/graphcollapsed.yaml) | [graphcollapsed.png](../../../examples/graphcollapsed.png) |
| graphgroups | [graphgroups.pic](../../../examples/graphgroups.pic) | [graphgroups.yaml](../../../examples/graphgroups.yaml) | [graphgroups.png](../../../examples/graphgroups.png) |
| graphnested | [graphnested.pic](../../../examples/graphnested.pic) | [graphnested.yaml](../../../examples/graphnested.yaml) | [graphnested.png](../../../examples/graphnested.png) |
| graphsplit | [graphsplit.pic](../../../examples/graphsplit.pic) | [graphsplit.yaml](../../../examples/graphsplit.yaml) | [graphsplit.png](../../../examples/graphsplit.png) |
| halfarrows | [halfarrows.pic](../../../examples/halfarrows.pic) | [halfarrows.yaml](../../../examples/halfarrows.yaml) | [halfarrows.png](../../../examples/halfarrows.png) |
| layout | [layout.pic](../../../examples/layout.pic) | [layout.yaml](../../../examples/layout.yaml) | [layout.png](../../../examples/layout.png) |
| lib/actor | [actor.pic](../../../examples/lib/actor.pic) | [actor.yaml](../../../examples/lib/actor.yaml) | [actor.png](../../../examples/lib/actor.png) |
| lib/callout | [callout.pic](../../../examples/lib/callout.pic) | [callout.yaml](../../../examples/lib/callout.yaml) | [callout.png](../../../examples/lib/callout.png) |
| lib/chevron | [chevron.pic](../../../examples/lib/chevron.pic) | [chevron.yaml](../../../examples/lib/chevron.yaml) | [chevron.png](../../../examples/lib/chevron.png) |
| lib/cloud | [cloud.pic](../../../examples/lib/cloud.pic) | [cloud.yaml](../../../examples/lib/cloud.yaml) | [cloud.png](../../../examples/lib/cloud.png) |
| lib/database | [database.pic](../../../examples/lib/database.pic) | [database.yaml](../../../examples/lib/database.yaml) | [database.png](../../../examples/lib/database.png) |
| lib/document | [document.pic](../../../examples/lib/document.pic) | [document.yaml](../../../examples/lib/document.yaml) | [document.png](../../../examples/lib/document.png) |
| lib/heart | [heart.pic](../../../examples/lib/heart.pic) | [heart.yaml](../../../examples/lib/heart.yaml) | [heart.png](../../../examples/lib/heart.png) |
| lib/hierarchy | [hierarchy.pic](../../../examples/lib/hierarchy.pic) | [hierarchy.yaml](../../../examples/lib/hierarchy.yaml) | [hierarchy.png](../../../examples/lib/hierarchy.png) |
| lib/note | [note.pic](../../../examples/lib/note.pic) | [note.yaml](../../../examples/lib/note.yaml) | [note.png](../../../examples/lib/note.png) |
| lineends | [lineends.pic](../../../examples/lineends.pic) | [lineends.yaml](../../../examples/lineends.yaml) | [lineends.png](../../../examples/lineends.png) |
| linelabels | [linelabels.pic](../../../examples/linelabels.pic) | [linelabels.yaml](../../../examples/linelabels.yaml) | [linelabels.png](../../../examples/linelabels.png) |
| loops | [loops.pic](../../../examples/loops.pic) | [loops.yaml](../../../examples/loops.yaml) | [loops.png](../../../examples/loops.png) |
| multilines | [multilines.pic](../../../examples/multilines.pic) | [multilines.yaml](../../../examples/multilines.yaml) | [multilines.png](../../../examples/multilines.png) |
| outlines | [outlines.pic](../../../examples/outlines.pic) | [outlines.yaml](../../../examples/outlines.yaml) | [outlines.png](../../../examples/outlines.png) |
| params | [params.pic](../../../examples/params.pic) | [params.yaml](../../../examples/params.yaml) | [params.png](../../../examples/params.png) |
| patterns | [patterns.pic](../../../examples/patterns.pic) | [patterns.yaml](../../../examples/patterns.yaml) | [patterns.png](../../../examples/patterns.png) |
| qualified | [qualified.pic](../../../examples/qualified.pic) | [qualified.yaml](../../../examples/qualified.yaml) | [qualified.png](../../../examples/qualified.png) |
| refs | [refs.pic](../../../examples/refs.pic) | [refs.yaml](../../../examples/refs.yaml) | [refs.png](../../../examples/refs.png) |
| resizable | [resizable.pic](../../../examples/resizable.pic) | [resizable.yaml](../../../examples/resizable.yaml) | [resizable.png](../../../examples/resizable.png) |
| richtext | [richtext.pic](../../../examples/richtext.pic) | [richtext.yaml](../../../examples/richtext.yaml) | [richtext.png](../../../examples/richtext.png) |
| routes | [routes.pic](../../../examples/routes.pic) | [routes.yaml](../../../examples/routes.yaml) | [routes.png](../../../examples/routes.png) |
| showcase (by hand) | [showcase.pic](../../../examples/showcase.pic) | [showcase.yaml](../../../examples/showcase.yaml) | [showcase.png](../../../examples/showcase.png) |
| squareends | [squareends.pic](../../../examples/squareends.pic) | [squareends.yaml](../../../examples/squareends.yaml) | [squareends.png](../../../examples/squareends.png) |
| strokealign | [strokealign.pic](../../../examples/strokealign.pic) | [strokealign.yaml](../../../examples/strokealign.yaml) | [strokealign.png](../../../examples/strokealign.png) |
| strokepaint | [strokepaint.pic](../../../examples/strokepaint.pic) | [strokepaint.yaml](../../../examples/strokepaint.yaml) | [strokepaint.png](../../../examples/strokepaint.png) |
| styles | [styles.pic](../../../examples/styles.pic) | [styles.yaml](../../../examples/styles.yaml) | [styles.png](../../../examples/styles.png) |
| table (by hand) | [table.pic](../../../examples/table.pic) | [table.yaml](../../../examples/table.yaml) | [table.png](../../../examples/table.png) |
| text | [text.pic](../../../examples/text.pic) | [text.yaml](../../../examples/text.yaml) | [text.png](../../../examples/text.png) |
| textparts | [textparts.pic](../../../examples/textparts.pic) | [textparts.yaml](../../../examples/textparts.yaml) | [textparts.png](../../../examples/textparts.png) |
| tree | [tree.pic](../../../examples/tree.pic) | [tree.yaml](../../../examples/tree.yaml) | [tree.png](../../../examples/tree.png) |
| upright | [upright.pic](../../../examples/upright.pic) | [upright.yaml](../../../examples/upright.yaml) | [upright.png](../../../examples/upright.png) |
| uprightends | [uprightends.pic](../../../examples/uprightends.pic) | [uprightends.yaml](../../../examples/uprightends.yaml) | [uprightends.png](../../../examples/uprightends.png) |
| wrap | [wrap.pic](../../../examples/wrap.pic) | [wrap.yaml](../../../examples/wrap.yaml) | [wrap.png](../../../examples/wrap.png) |
<!-- /examples -->

![showcase](../../../examples/showcase.png)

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

## Statements

A description is a sequence of statements, one per line or separated by
`;`. A backslash at the end of a line continues the statement on the next
line. `#` followed by a space starts a comment (at the beginning of a line
any `#`), so `#ff0000` is still a color.

See [Syntax](#syntax) for the complete grammar.

| Statement | Meaning |
|---|---|
| `[name:] type ...` | an element, see [Elements](#elements) |
| `[name:] [ statements ] ...` | a group |
| `setting value` | a document setting, e.g. `background white` |
| `let name = value` | a variable |
| `func name(args) = expression` | a user defined function |
| `style name: attributes` | a named style (top level, components, groups) |
| `component name(params) { statements }` | a component (top level only) |
| `repeat ... { statements }` | a repetition |

## Elements

An element is written as

```
[name:] type ["text" ...] [WxH] {attribute [value]}
```

- `name:` names the element (quoted for templates, e.g. `"b${i}":`). A
  space follows the colon: a colon between names without spaces joins
  them to one qualified name (`net:cloud`, the definitions of a named
  include).
- `type` is an element type (`rect`, `box`, `circle`, `line`, `arrow`,
  `text`, ...) or the name of a component. Without type the element is a
  plain element of the default type (for example with `use`).
- Quoted strings are the text of the element; several strings are lines.
- `WxH` is the size with numbers, e.g. `100x50` (with expressions:
  `size [130, h]`).
- Attributes are the fields of YAML elements with their names: `fill`,
  `stroke`, `corners`, `radius`, `rotate`, `style`, `text`, `use`, `if`,
  ... For component instances, the parameters of the component are
  attributes as well (they become the `params` of the element).

A quoted text and a `text` attribute with a mapping are merged: `box "Done"
text {bold: true}` is `text: {value: Done, bold: true}`.

### Values

The value of an attribute is

- a flow collection in YAML syntax: `{color: red, opacity: 50%}` or
  `[1, blue]` (its values are [expressions](#expressions) as well),
- a quoted string: `stroke "2 dashed darkorange"`,
- otherwise the text up to the next attribute name, arrow or the end of
  the statement: `at a.e + (60,0)`, `stroke 1 gray`,
- nothing: an attribute without value is `true` (`shadow`).

`via` and `around` take comma separated lists: `via a.e + (0, 20), b.w`.

Vectors are written with a comma as usual: `(60, -10)`. In the YAML format
their components are separated by `;`, the translation rewrites the commas
of parentheses that are no function calls: `at (x(mid(a, b)), y(c.n))` is
`at: (x(mid(a, b)); y(c.n))`. Quoted strings and `${...}` are kept.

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

### Lines and arrows

Lines use `from`, `to` and `via`; `->`, `<-` and `<->` set the arrow heads
(`arrow end`, `arrow start`, `arrow both`):

```
line from b.s to d.n <->
line "go" from a.e to b.w ->
```

### Groups

`[ statements ]` is a group; its statements may name and place elements
relative to each other. Attributes after the `]` belong to the group:

```
g: [ x: circle radius 5; y: box 20x20 with .n at x.s ] with .nw at a.sw - (0, 40)
```

### Align and tables

`align [ statements ]` aligns and distributes its elements like a group
([align](../../../README.md#align)), `table [ rows ]` arranges elements in
rows and columns ([table](../../../README.md#table)). A row is `[ cells ]`;
a cell is an element, a single quoted string (a text element) or `~` (an
empty cell). `repeat` is possible for rows (its body are rows) and for
cells (its body are cells):

```
align [ square size 30; circle radius 25; rect 20x70 ] gap {x: 10} cellAnchor s

table [
  [ ~; repeat s in shapes { ${s} size 40 } ]
  [ "shape"; repeat s in shapes { "${s}" } ]
  repeat k in [1, 2] {
    [ "× ${k}"; repeat r in [5, 10] { circle radius r * k } ]
  }
] gap {x: 20, y: 10} cell {x: max}
```

The examples [align.pic](../../../examples/align.pic) and
[table.pic](../../../examples/table.pic) are the translations of
[align.yaml](../../../examples/align.yaml) and
[table.yaml](../../../examples/table.yaml).

![table](../../../examples/table.png)

## Document settings

Fields of the document are written as `field value`: `background white`,
`margin 20`, `gap 10`, `flow right`, `defaults {stroke: {width: 1.5}}`, ...

## Variables and functions

```
let main = steelblue
func shade(i) = mix(main, white, i * 20%)
```

are `vars: {main: steelblue}` and `functions: {"shade(i)": "mix(main, white, i * 20%)"}`.
The value of a variable is an [expression](#expressions): `let h = 34 + len(items) * 20`.
Variables and functions in components, groups and repetitions are local to
them.

## Styles

```
style node: fill gold stroke "1 black" shadow
```

The attributes are those of elements, including a `type`.

## Components

```
component card(title: string, icon: element = circle, items: elements = [], color = steelblue) {
  let h = 34 + len(items) * 20
  frame: rect size [130, h] fill lighten(color, 85%) stroke color
  head:  rect 130x24 text title with .n at frame.n fill color
  icon:  use icon with .w at head.w + (6, 0)
}

c1: card title Services icon {type: star, radius: 8} at (0, 0)
```

A parameter is `name`, `name = default`, `name: type` or `name: type =
default` (types as for YAML components, e.g. `string`, `color`, `point`,
`element`, `elementref`). Component settings like `gap`, `flow`, `anchors`
or `styleScope` are statements of the body; styles, variables and
functions are local to the component. Components can only be declared at
the top level, before or after their use. Parameters take precedence over element
fields of the same name: `card size 30` sets the parameter `size` of a
component `card(size)`.

## Expressions

Every value is an expression of the [expression language](../../../README.md#expressions)
(and points are [point expressions](../../../README.md#points)), there is no
`${...}` needed:

```
let c = steelblue
box fill c size 2 * 30 stroke 1 c
box fill lighten(gold, 20%) text {font: sans-serif}
repeat s, k in [20, 40] { square size s at (k * 50, 0) text "size ${s}" }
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

- Literals are expressions with their own value: numbers (`12`, `50%`),
  colors (`gold`, `#ff0000`) and names (`round`, `dashed`). Colors are
  values like `rgb(255, 215, 0)`.
- A value that is a valid expression is evaluated, also without variables:
  `2 * 30`, `lighten(gold, 20%)`. Its names must be known: variables
  (`let`), functions (`func`), parameters of the enclosing components and
  variables of the enclosing repetitions, built-in functions, colors and
  `true`, `false`, `null`, `pi`.
- Other values are texts, for example the shorthands `stroke 1 dashed c`
  or the font `sans-serif`; their variables and parameters are inserted:
  `1 dashed ${c}`.
- In point expressions the variables and parameters are inserted:
  `at (k * 50, 0)` is `(${k} * 50; 0)`.
- Quoted strings are texts; `${...}` composes texts: `"size ${s}"`.
  Explicit `${...}` is still possible.
- Variables are visible in their block (document, group, component,
  repetition) and its nested blocks, also before their declaration. A
  variable hides a color or name with the same name: with `let red = 3`,
  `fill red` is 3.
- Names after a dot are anchors or fields: in `a.e` the `e` is no variable.

## Repetitions

```
repeat 3 { circle }
repeat i from 0 to 4 step 2 { box text i }
repeat item, k in items { use item at (0, -k * 20) }
repeat v in [a, b] if show { box "value ${v}" }
```

`repeat [var [, index]]` is followed by a count (`3` or `count 3`),
`from A to B [step S]` or `in values`, optionally `if condition`, and the
repeated statements in braces. A single name before the braces is the count
if it is a declared variable (`let n = 3; repeat n { circle }`), otherwise
the loop variable.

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
            | setting value ;

element     = [ ( name | string ) ":" ] [ kind ] { string } [ size ] { attribute } ;
kind        = type                                   (* element type or component *)
            | "[" { statement } "]"                  (* group *)
            | "align" "[" { statement } "]"
            | "table" "[" { row } "]" ;
attribute   = "with" anchor | arrow | parameter [ value ] | field [ value ] ;
arrow       = "->" | "<-" | "<->" ;
size        = dimension "x" dimension ;              (* one word: 100x50 *)
dimension   = number | "${" expression "}" ;
value       = flow | string | text ;

row         = "[" { cell } "]" | "repeat" spec "{" { row } "}" ;
cell        = element | string | "~" | "repeat" spec "{" { cell } "}" ;

spec        = [ name [ "," name ] ]
              ( count | "count" value | "from" value "to" value [ "step" value ] | "in" value )
              [ "if" value ] ;
param       = name [ ":" ptype ] [ "=" value ] ;
```

Statements and cells are separated by line ends or `;`.

Tokens:

- A **name** consists of letters, digits and `_`. A quoted string before
  `:` names an element by a template (`"b${i}":`).
- A **string** is enclosed in `"` or `'` and ends on the same line. Only
  double quoted strings have escapes: `\n`, `\t`, `\"`, `\`.
- A **word** ends at a space, a quote or one of `: ; , = ( ) [ ] { }`;
  `${...}` belongs to the word, also with spaces inside.
- `#` followed by a space, or at the beginning of a line, starts a comment
  up to the end of the line. A `\` at the end of a line continues the
  statement.

Rules beyond the grammar:

- **type**: the first word of an element is its type if it is an element
  type, a component (also declared later) or no attribute name. So a
  misspelled attribute at the beginning of a statement is reported as an
  unknown element type.
- **attribute**: for instances of components the parameters take
  precedence over element fields of the same name: with
  `component c(size = 10) { ... }`, `c size 30` sets the parameter.
- **value**: a flow collection (`{...}`, `[...]` in YAML flow syntax), a
  quoted string or the text up to the next attribute name or parameter, an
  arrow or the end of the statement. An attribute without value is
  `true`. `via` and `around` take comma separated lists. Values are
  [expressions](#expressions).
- **anchor**: any anchor, with or without leading dot: `with .sw`,
  `with sw`, `with centroid`, `with v1`, `with @30`.
- **string** as cell: a cell is a text cell only if the string stands
  alone; `"a" fill red` is an element with a text.
- **spec**: a name directly followed by `{` is the count if it is a
  declared variable or parameter, otherwise the loop variable (and the
  count is missing).
- **setting**: document settings at the top level (`background`, `margin`,
  `gap`, `defaults`, ...), component settings (`gap`, `flow`, `anchors`,
  `styleScope`, `description`) in component bodies.
- Where statements may appear: `component` only at the top level; `style`
  at the top level and in components and groups; `let`, `func` and
  elements everywhere (also in repetitions, `align` and table cells:
  elements only).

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
| `card title X` | `{type: card, params: {title: X}}` |
| `fill c` (variable `c`) | `fill: ${c}` |
| `stroke 1 c` | `stroke: 1 ${c}` |
| `at (k * 50, 0)` | `at: (${k} * 50; 0)` |
| `[ ... ]` | `elements: [...]` |

## Translation from YAML

`pic.FromYAML` (`pic.FromYAMLText` for a YAML text) is the reverse: it
writes a description in this format. Every value is written in its most
readable form that is translated back into the same YAML value: plain,
expressions without `${...}` and vectors with a comma where possible,
otherwise quoted or as YAML flow collection. Comments are kept. The fields
of an element without type are ordered such that the first one is not read
as type, statement or setting (`"A" style node`, `style node text {bold:
true}`).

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
