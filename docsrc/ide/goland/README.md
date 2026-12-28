# picture in GoLand

A plugin for GoLand (and the other IDEs of the IntelliJ platform, 2025.1
and later) with a split editor for picture descriptions: the text on the
left, the rendered picture on the right, updated while typing.

{{goland-build}}
## Build and install

The plugin uses the renderer of the browser version
([web](../../web/README.md)), so build it first:

```
make goland     # make web, then the plugin with Gradle
```

Gradle needs a JDK 17 or later: by default the runtime of the GoLand
given by `localPlatform` (its directory `jbr`), else the one of
`JAVA_HOME`, or one given with `make goland JDK=<dir>`. The plugin is
compiled with Java 21 (found by Gradle among the installed JDKs, or the one
Gradle runs with).

Gradle builds against the GoLand given by `localPlatform` in
[gradle.properties](gradle.properties) (a local installation, nothing is
downloaded), else it downloads GoLand `platformVersion`. The plugin is
`ide/goland/build/distributions/picture-goland-<version>.zip`: install it
in GoLand with *Settings › Plugins › ⚙ › Install Plugin from Disk…*.

The icons are rendered by picture from [icons/plugin.yaml](icons/plugin.yaml)
(`src/main/resources/META-INF/pluginIcon.svg`, 40×40) and
[icons/file.yaml](icons/file.yaml) (`src/main/resources/icons/picture.svg`,
16×16): `go run ./cmd/picture -o <svg> <yaml>`, then set the width and
height of the `svg` element to the size.

{{goland-usage}}
## Usage

The split editor is offered for picture descriptions:

- `.pic` files: the plugin registers the file type *Picture PIC*.
- YAML (`.yaml`, `.yml`) and JSON files with one of the top level keys
  `elements`, `include`, `components` or `types`. Files of other formats
  with these keys are not taken: Kubernetes resources (`apiVersion`,
  `kind`) and OpenAPI, AsyncAPI and Swagger specifications. Other YAML and
  JSON files keep their usual editor.

Descriptions get the icon of picture in the project view and the editor
tabs. The buttons in the upper right corner of the editor switch between
the text, the split and the preview.

- **Errors**: below the picture, a click goes to the line. The divider
  between the picture and the errors is dragged to resize. The errors of
  the description are also marked in the text (underlined, in the error
  stripe, the message as tooltip, *F2* goes to the next one), in PIC, YAML
  and JSON files; they are checked by the renderer while typing.
- **PIC files** are highlighted: comments, strings, `${...}` templates,
  numbers and colors, keywords, built-in element types, attributes, names
  (`a:`) and arrows; *Ctrl+/* comments lines, brackets are matched. The
  words are generated from the Go code by `go generate`
  (`src/main/resources/picture-pic/words.txt`).
- **Help**: below the picture, beside the errors (the divider between
  them can be dragged), the help for the word at the caret is shown; its
  link shows the section of the documentation in the pane (README.md as
  page, bundled; *← help* goes back, *open in the browser* and Ctrl+click
  open it online). *Ctrl+Q* (Quick Documentation) and hovering a word also show its
  documentation, like the help of the editor in the browser: element
  types, fields (keys), functions and values, with a link to the section
  of the online help. It works in `.pic` files and in YAML and JSON
  descriptions; the help index is written by `make web`
  (`gen/web/dist/help.json`) and bundled into the plugin.
- **Picture → text**: a click on an element of the picture selects its
  description. The nesting of the element is shown below the picture
  (instances, groups and parts of components): an entry selects the
  description of that frame and highlights its elements in the picture,
  only in the enclosing instance.
- **Included descriptions**: parts defined in included descriptions
  (dashed entries), of the library or included by relative paths, open
  those files in editor tabs at the definition of the part, also over
  several levels of includes.
- **Text → picture**: the caret in the description, or in an included
  description open in another tab, highlights the elements of its line
  (the parts of all instances for a line of a component).
- **Updates**: included descriptions are read by the IDE, the unsaved
  texts of open editors included, and changes of them render the picture
  again.

The library is the first directory of the environment variable
`PICTURE_LIB` (a search path, as for the command `picture`), else the
directory `lib` of the project.
