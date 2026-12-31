# Library: `k8s`

<!-- --- begin doc --- -->
Component `k8s`: the Kubernetes logo (the helm wheel on a blue heptagon),
with an optional label below it.

```yaml
include: [std/k8s]
elements:
  - {name: k, type: k8s:k8s, params: {label: cluster}}
```

The outline of the instances is the heptagon; the label is a caption below
it. The outlines are those of the logo of the Kubernetes project
([Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Kubernetes_logo_without_workmark.svg),
Apache License 2.0); Kubernetes is a registered trademark of the Linux
Foundation.
The parts have [classes]({{classes}}) to change them from outside with
restyle (`restyle: {"~plate": {...}}`): `plate` (the heptagon), `wheel` (the wheel).

<!-- components -->
**Components**

| component | description |
|---|---|
| `k8s:k8s` | the Kubernetes logo |

**`k8s:k8s`**: the Kubernetes logo

| parameter | type | default | description |
|---|---|---|---|
| `size` | length | `60` | width of the heptagon |
| `color` | color | `#326CE5` | color of the heptagon |
| `wheel` | color | `white` | color of the wheel and the border |
| `label` | string | `""` | a label below the logo |
<!-- /components -->
<!-- --- end doc --- -->

See also: [elements as labels]({{elements-as-labels}}), [styles]({{styles}}),
[include and library]({{include-and-library}}).

<p align="center"><img src="../../../examples/lib/k8s.png" alt="k8s"></p>

```yaml
{{include}{../../../../examples/lib/k8s.yaml}}
```

The anchors of an instance: the compass anchors on the outline and `c`
(red):

<p align="center"><img src="../../../examples/lib/k8sanchors.png" alt="k8s anchors"></p>

```yaml
{{include}{../../../../examples/lib/k8sanchors.yaml}}
```

## Go

Package [pkg/library](../../../pkg/library/k8s.go) offers the component for
the Go API ([composer](../../../pkg/frontends/composer/README.md)), including
`k8s` of the library into the document:

- `library.K8s(d, name...)` adds an instance to the document `d`, `library.NewK8s(d, name...)`
  returns one for groups and components (`Append`); `*library.K8sInstance` has a
  setter per parameter: `Size`, `Color`, `Wheel`, `Label`.

All setters accept values and expressions (`composer.MustEval("w * 2")`), see
[Go API]({{go-api}}). The example above in Go:

```go
{{include}{../../../../examples/lib/k8s.go}}
```
