# picture in the browser

The renderer of picture runs in the browser: the Go code is compiled to
WebAssembly ([cmd/picture-wasm](../cmd/picture-wasm)), [picture.js](picture.js)
loads it and offers it as the global object `Picture`.

{{web-build}}
## Build

```
make web        # builds into gen/web (not checked in)
make web-test   # checks the build with Node (all examples, conversions, includes, help)
```

`make web` (`go run ./hack/web`) writes:

| file | content |
|------|---------|
| `gen/web/index.html` | example page: the examples, an editor with preview and a gallery |
| `gen/web/editor.html` | split screen editor |
| `gen/web/minimal.html` | descriptions in place (`<script type="text/x-picture">`) |
| `gen/web/doc.html` | the documentation (README.md) for the documentation view of the editor |
| `gen/web/lib/std/*/README.html` | the documentation of the libraries for the documentation view |
| `gen/web/picture.js` | the JavaScript API |
| `gen/web/lib/std/*/*.yaml` | the standard library as in the repository (`lib/std/cloud/piclib.yaml`, `lib/std/flags/piclib.yaml`, the images `lib/std/flags/svg/*.svg`): `picture.wasm` embeds none, it loads the libraries included by name (`include: [std/cloud]`) from `lib/` relative to the page (option `library` of `render`; first the index `piclib.versions.yaml`, a missing one is fine) |
| `gen/web/dist/picture.wasm` | the renderer (WebAssembly) |
| `gen/web/dist/picture.wasm.js` | the renderer as base64 (loaded by the pages only as `file://`, else `picture.wasm` is fetched) |
| `gen/web/dist/wasm_exec.js` | the runtime of Go for WebAssembly |
| `gen/web/dist/examples.js` | the examples, resolved to JSON and as written (the editors show them as written, with the includes of the library loaded by URL; pages opened as files show them resolved) (optional, for the pages) |

The pages work as files (`file://`), but without the library. To load the
library and included descriptions by URLs the pages must be served
(browsers do not fetch `file://` URLs): `make serve` builds and serves
them at http://localhost:8080/ ([hack/serve](../hack/serve/main.go), `go run
./hack/serve [-addr host:port] [dir]` serves any directory).

{{web-local-editor}}
## Local editor

The editor edits local description files: `make edit FILE=diagram.yaml`
(or `go run ./hack/serve -edit diagram.yaml` after `make web`) opens the
editor in the browser with the file. `-edit` takes a file (also a new one)
or a directory.

- **Save** (button or Ctrl+S) writes into the file; the name of the file
  is marked with ● while it has changes that are not saved.
- **open …** lists the description files (`.yaml`, `.yml`, `.pic`,
  `.json`) of the directory and below, and creates a new file. The format
  follows the extension.
- Relative includes and images (`include: [parts/b.yaml]`, `src: logo.png`)
  are those of the file; they are shown in tabs like the library entries.
- A file changed on the disk (another editor) is loaded again if there are
  no changes in the editor, else a message tells it.

The server listens on `localhost` only, the file access needs the token of
the URL it opens, and it writes only description files below the
directory.

{{web-github-pages}}
## GitHub Pages

The browser version is published as playground on GitHub Pages
(https://mandelsoft.github.io/picture/editor.html) by the workflow
[pages](../.github/workflows/pages.yaml): on every push to `main` (or
started by hand) it runs `make web-test` and deploys `gen/web` (without
`picture.wasm.js`, the pages fetch `picture.wasm`). Nothing generated is
checked in. GitHub Pages must be configured with the source GitHub Actions
(Settings, Pages, Source).

{{web-editor}}
## Editor

`editor.html` renders the description while typing (YAML, PIC like format or
JSON, converted when the format is switched), errors are shown below and
link to their line.

- A click on an element of the picture selects its description. For
  instances of components the nesting is shown below the editor (the
  stack); its entries select the description of the instance or of the part
  in the component. Parts of components of included descriptions are
  selected in their tab.
- The included descriptions used by the picture (libraries like
  `std/flags`, descriptions included by URL) are shown read only in tabs above
  the editor. The cursor in such a tab highlights the elements of its line
  in the picture (the parts of all instances of its components).
- The menu "include a library …" lists the entries of the library with
  their descriptions, the included ones checked (✓). An entry chosen is
  added to the `include` of the description (to its list, or as new
  `include` after the leading comments, with the default label:
  `std/cloud` for `cloud:cloud`), with the libraries its example needs,
  like `std/scroll` for `std/seal`), and the elements of its example (of the
  comment of the entry) are added to the `elements` (names in use get a
  number: `g2`). A checked entry chosen again is removed from the
  `include` (its elements remain). A message below the editor tells what
  was done. In PIC and JSON the description is converted for it. The list
  is `dist/libraries.js`, built by `make web`.
- The elements described at the line of the cursor are highlighted.
- Hovering a word shows its help (element types with their example, fields,
  functions, values; the entries of the context first, like the fields of
  the type of the element) with a link to the documentation: it is shown in
  the documentation view beside the picture (`doc.html`, the README with its
  explicit anchors; closable, button Documentation), Ctrl+click opens it on
  GitHub. The view also shows the documentation of the library entries the
  description uses (selected in its bar: `lib/std/<name>/README.html`, built
  by `make web` from `lib/std/<name>/README.md`, beside the description of the
  entry, also for libraries given by URLs).
- `name.` completes the parts and anchors of the element, `type:` the
  element types and components, Ctrl+Space the names and fields.
- Ctrl+Z undoes, Ctrl+Y or Ctrl+Shift+Z redoes the changes of the text:
  typing within a second is one step, every change made by the editor
  (examples, library menu, conversion to another format, completions, a
  file loaded again after a change on the disk) one more. Opening another
  file or reloading the page starts a new history.

The text is kept in the local storage of the browser.

{{web-api}}
## API

```html
<script src="dist/wasm_exec.js"></script>
<script src="dist/picture.wasm.js"></script> <!-- optional, for file:// -->
<script src="picture.js"></script>
<script>
  Picture.load().then(async (picture) => {
    const svg = await picture.renderAsync(yamlText, { input: "yaml" });
    ...
  });
</script>
```

| function | result |
|----------|--------|
| `Picture.load(options)` | Promise of the renderer; `options.wasm` (URL) or `options.wasmBytes` |
| `picture.render(description, options)` | the picture (SVG text, else `Uint8Array`); throws an `Error` (with `missing`: the URLs of includes and images not yet loaded) |
| `picture.renderAsync(description, options)` | like `render`, loads included descriptions and images by URLs (binary images as data URIs) |
| `picture.renderInto(element, description, options)` | renders the SVG into an element |
| `picture.convert(description, {input, output})` | the description in another format (`yaml`, `pic`, `json`) |
| `picture.help()` | the help index: fields, terms, functions, types, examples (SVG), URL |
| `picture.formats()` | the input and output formats |
| `Picture.renderPage(root)` | renders all `<script type="text/x-picture" data-input="yaml">` |
| `Picture.sourceOf(node)` | the source position `{line, column, element}` of a node of the picture |
| `Picture.elementsAt(root, line)` | the elements described at a line |
| `Picture.stackOf(element)` | the nesting of an element: frames with `line`, `column`, `id`, `type`, `component`, `anchors`, `isLine`, `in` (the include) |

The options of `render`:

| option | meaning |
|--------|---------|
| `input` | the description format: `json` (default), `yaml`, `pic` |
| `format` | the output format: `svg` (default), `pptx`, ... |
| `sourcePositions` | add the source positions to the SVG (for `sourceOf`, `elementsAt`, `stackOf`) |
| `fontCheck` | embed a check of the text sizes |
| `settings` | settings of the document (object) |
| `base` | the URL relative to which includes are loaded (default: the page) |
| `library` | the URL of the library (a copy of the directory `lib`; default: `lib/` relative to `base`): the entries included by name are loaded from it |

Images and fonts of a description must be given as data URIs: `picture
-resolve -format json drawing.yaml` writes a self-contained description.
Included descriptions are taken from the library (`include: [std/cloud]`,
loaded from `lib/std/cloud/piclib.yaml` relative to the page, see the option
`library`) or loaded by URLs (`include: [cloud: ./lib/std/cloud/piclib.yaml]`, relative
to the page; includes of loaded descriptions are relative to them).
