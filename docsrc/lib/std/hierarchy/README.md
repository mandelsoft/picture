# Library: `hierarchy`

<!-- --- begin doc --- -->
Component `hierarchy`: a tree given by parameters, a node and its
children. Each child is an element or again a tree (an instance of
`hierarchy`), so subtrees are passed as element arguments:

```yaml
include: [std/hierarchy]
elements:
  - type: hierarchy:hierarchy
    params:
      node: {type: box, text: Root}
      children:
        - {type: box, text: A}
        - {type: hierarchy:hierarchy, params: {node: {type: box, text: B}, children: [{type: box, text: B1}]}}
```

All nodes of a depth lie on one level over all subtrees. The subtrees are
measured before they are built (`width`, `height` and `exports` of element
specifications), the root computes the extent of each level as the
maximum over the whole tree and passes it down to the subtrees (the
parameters `ups` and `downs`). A node is centered over the roots of its
children. A subtree with another `flow` (for example `right` in a tree
growing down) is built in crosswise: it is one block on the level of its
root, the root lies on the level line, the length of the subtree counts as
its width. Subtrees inherit `edges`, `gap` and `level` if they do not set
them.

Exports (`t.lines.1`, see exports):

| export | meaning |
|--------|---------|
| `lines` | the positions of the center lines of the levels, from the start corner (`origin`, top left) |
| `span` | the extent across the levels |
| `rootc` | the position of the root across the levels |
| `ups`, `downs` | the extent of the levels before and after their center lines |
| `length` | the extent along the levels |

The children are named `c0`, `c1`, ..., the node `n`: `t.c1.n` is the root of
the second subtree. The built-in element type `tree` offers the same
layout with a shorter notation (`children` at the nodes).

<!-- components -->
**Components**

| component | description |
|---|---|
| `hierarchy:hierarchy` | a tree of elements, each child an element or again a tree |

**`hierarchy:hierarchy`**: a tree of elements, each child an element or again a tree

| parameter | type | default | description |
|---|---|---|---|
| `node` | element | `~` | the element of the node |
| `children` | elements | `[]` | the children: elements or trees (type hierarchy) |
| `flow` | string | `down` | the direction of growth: down or right |
| `gap` | length | `20` | distance of siblings |
| `level` | length | `40` | distance of the levels |
| `edges` | style | `[]` | a style for the edges (stroke, arrow, route, ...), default: manhattan routes |
| `ups` | list | `[]` | the extent of the levels above their center lines (set by the parent tree) |
| `downs` | list | `[]` | the extent of the levels below their center lines (set by the parent tree) |
<!-- /components -->
<!-- --- end doc --- -->

See also: [tree]({{tree}}), [exports]({{exports}}),
[measuring elements]({{measuring-elements}}), [recursion]({{recursion}}).

<p align="center"><img src="../../../examples/lib/hierarchy.png" alt="hierarchy"></p>

```yaml
{{include}{../../../../examples/lib/hierarchy.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red), the node `n` and the children `c0`, `c1`, … (of subtrees: `c0.n`) (blue):

<p align="center"><img src="../../../examples/lib/hierarchyanchors.png" alt="hierarchy anchors"></p>

```yaml
{{include}{../../../../examples/lib/hierarchyanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/hierarchy.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`hierarchy` of the library into the document:

- `library.Hierarchy(d, name...)` adds an instance to the document `d`, `library.NewHierarchy(d, name...)`
  returns one for groups and components (`Append`); `*library.HierarchyInstance` has a
  setter per parameter: `Node`, `Children`, `Flow`, `Gap`, `Level`, `Edges`, `Ups`, `Downs`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/hierarchy.go}}
```
