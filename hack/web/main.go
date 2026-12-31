// Command web builds picture for the browser into gen/web (see
// web/README.md): it is run by make web in the root of the module. It copies
// the pages and picture.js of web, the standard library (lib/std/*/*.yaml and the images lib/std/*/svg/* into lib, as in
// the repository: lib/std/cloud/piclib.yaml, lib/std/flags/svg/de.svg; picture.wasm
// embeds no library, it loads the entries from there by URL) and writes into dist
// (the generated files are not checked in):
//
//   - picture.wasm: the renderer (cmd/picture-wasm) as WebAssembly,
//
//   - picture.wasm.js: the module as base64 for pages opened as files
//     (file:// URLs cannot fetch the module),
//
//   - wasm_exec.js: the JavaScript support of Go for WebAssembly,
//
//   - doc.html (in dir): the documentation (README.md) as HTML page for
//     the documentation view of the editor,
//
//   - examples.js: the examples (examples/*.yaml, examples/*/*.yaml)
//     resolved (picture -resolve -format json) for the example page, and as
//     written if they include only entries of the library (shown in the
//     editors, the library is loaded by URL),
//
//   - help.json: the help index (package help) for the GoLand plugin.
//
//     go run ./hack/web [-o gen/web] [-max size]
package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/mandelsoft/picture/pkg/spec"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/mandelsoft/picture/pkg/frontends"
	jsonfe "github.com/mandelsoft/picture/pkg/frontends/json"
	yamlfe "github.com/mandelsoft/picture/pkg/frontends/yaml"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/internal/web"
)

// example is an example of the example page.
type example struct {
	Name  string `json:"name"`
	Group string `json:"group"`
	Title string `json:"title"`
	// Description is the resolved description (JSON).
	Description string `json:"description"`
	// Source is the description as written (YAML), if it includes only
	// entries of the library (the pages load them by URL): it is shown in the
	// editor instead of the resolved description.
	Source string `json:"source,omitempty"`
}

// libraryOnly tells whether all includes of a description (also of its
// scopes) are libraries of the standard library (std/<name>: lib/std/<name>/piclib.yaml).
func libraryOnly(n *yaml.Node) bool {
	ok := true
	var walk func(n *yaml.Node)
	entry := func(v *yaml.Node) {
		name := v.Value
		if v.Kind == yaml.MappingNode {
			name = ""
			for i := 0; i+1 < len(v.Content); i += 2 {
				// {name: label, ref: path} or label: path
				if k := v.Content[i].Value; k == "ref" || len(v.Content) == 2 && k != "name" {
					name = v.Content[i+1].Value
				}
			}
		}
		if i := strings.LastIndex(name, "@"); i >= 0 {
			name = name[:i]
		}
		base, found := strings.CutPrefix(name, "std/")
		if !found || base == "" || strings.ContainsAny(base, "/\\.:") {
			ok = false
			return
		}
		if _, err := os.Stat(filepath.Join("lib", "std", base, "piclib.yaml")); err != nil {
			ok = false
		}
	}
	walk = func(n *yaml.Node) {
		if n == nil || !ok {
			return
		}
		if n.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(n.Content); i += 2 {
				if n.Content[i].Value == "include" {
					v := n.Content[i+1]
					if v.Kind == yaml.SequenceNode {
						for _, e := range v.Content {
							entry(e)
						}
					} else {
						entry(v)
					}
				}
			}
		}
		for _, c := range n.Content {
			walk(c)
		}
	}
	walk(n)
	return ok
}

var groups = []struct{ pattern, group string }{
	{"examples/*.yaml", "examples"},
	{"examples/elements/*.yaml", "elements"},
	{"examples/lib/*.yaml", "library"},
}

func main() {
	// the library of the repository (run in its root)
	spec.LibraryDirs = append(spec.LibraryDirs, "lib")
	dir := flag.String("o", "gen/web", "output directory")
	maxSize := flag.Int("max", 2<<20, "maximal size of a resolved example (bytes): larger ones (with system fonts) are skipped")
	flag.Parse()
	d := filepath.Join(*dir, "dist")
	out := &d
	for _, sub := range []string{*out, filepath.Join(*dir, "lib")} {
		if err := os.MkdirAll(sub, 0o755); err != nil {
			fail(err)
		}
	}
	// the documentation for the documentation view of the editor
	if err := writeDoc("README.md", *dir, "doc.html"); err != nil {
		fail(err)
	}
	// the documentation of the library entries (for the documentation view
	// of the entries used by a description)
	docs, err := filepath.Glob("lib/std/*/README.md")
	if err != nil {
		fail(err)
	}
	for _, f := range docs {
		f = filepath.ToSlash(f)
		if err := writeDoc(f, *dir, strings.TrimSuffix(f, ".md")+".html"); err != nil {
			fail(err)
		}
	}
	// the pages, picture.js and the library
	for _, c := range []struct{ pattern, to string }{{"web/*.html", *dir}, {"web/*.js", *dir}, {"lib/std/*/*.yaml", *dir}, {"lib/std/*/*.pic", *dir}, {"lib/std/*/svg/*", *dir}} {
		files, err := filepath.Glob(c.pattern)
		if err != nil {
			fail(err)
		}
		for _, f := range files {
			data, err := os.ReadFile(f)
			if err != nil {
				fail(err)
			}
			to := filepath.Join(c.to, filepath.Base(f))
			if strings.HasPrefix(c.pattern, "lib/") {
				// the library as in the repository: lib/std/<name>/piclib.yaml
				// and the images of the libraries (lib/std/flags/svg/de.svg)
				to = filepath.Join(c.to, f)
			}
			write(to, data)
		}
	}

	wasm := filepath.Join(*out, "picture.wasm")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", wasm, "./cmd/picture-wasm")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fail(fmt.Errorf("build of picture.wasm: %w", err))
	}
	data, err := os.ReadFile(wasm)
	if err != nil {
		fail(err)
	}
	b64 := "// picture.wasm as base64 (generated by hack/web), for pages opened as files\n" +
		"globalThis.pictureWasmBase64 = \"" + base64.StdEncoding.EncodeToString(data) + "\";\n"
	write(filepath.Join(*out, "picture.wasm.js"), []byte(b64))

	goroot := runtime.GOROOT()
	if o, err := exec.Command("go", "env", "GOROOT").Output(); err == nil {
		goroot = strings.TrimSpace(string(o))
	}
	var exe []byte
	for _, p := range []string{"lib/wasm/wasm_exec.js", "misc/wasm/wasm_exec.js"} {
		if exe, err = os.ReadFile(filepath.Join(goroot, p)); err == nil {
			break
		}
	}
	if err != nil {
		fail(fmt.Errorf("wasm_exec.js of Go not found in %s", goroot))
	}
	write(filepath.Join(*out, "wasm_exec.js"), exe)

	var list []example
	skipped := 0
	for _, g := range groups {
		files, err := filepath.Glob(g.pattern)
		if err != nil {
			fail(err)
		}
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				fail(err)
			}
			n, err := yamlfe.Node(src)
			if err != nil {
				fail(fmt.Errorf("%s: %w", f, err))
			}
			source := ""
			if libraryOnly(n) {
				source = string(src)
			}
			// the fonts of the operating system differ between machines (the
			// examples are also built on Linux): the pictures would differ
			if systemFonts(n) {
				fmt.Fprintf(os.Stderr, "web: %s skipped: uses the system fonts\n", f)
				skipped++
				continue
			}
			if n, err = frontends.Resolve(n, filepath.Dir(f)); err != nil {
				fail(fmt.Errorf("%s: %w", f, err))
			}
			desc, err := jsonfe.Encode(n)
			if err != nil {
				fail(fmt.Errorf("%s: %w", f, err))
			}
			if len(desc) > *maxSize {
				skipped++
				continue
			}
			// the resolution depends on the machine (system fonts): the
			// resolved description must render without files
			if _, err := web.Render(desc, web.Options{}); err != nil {
				fmt.Fprintf(os.Stderr, "web: %s skipped: %s\n", f, err)
				skipped++
				continue
			}
			list = append(list, example{Name: strings.TrimSuffix(filepath.Base(f), ".yaml"), Group: g.group, Title: title(src), Description: string(desc), Source: source})
		}
	}
	js, err := json.Marshal(list)
	if err != nil {
		fail(err)
	}
	write(filepath.Join(*out, "examples.js"), []byte("// the examples, resolved (generated by hack/web)\nglobalThis.pictureExamples = "+string(js)+";\n"))
	libs, err := libraries()
	if err != nil {
		fail(err)
	}
	if js, err = json.Marshal(libs); err != nil {
		fail(err)
	}
	write(filepath.Join(*out, "libraries.js"), []byte("// the entries of the library (generated by hack/web)\nglobalThis.pictureLibraries = "+string(js)+";\n"))
	write(filepath.Join(*out, "help.json"), web.Help())
	fmt.Printf("web: picture.wasm (%d KB), %d examples (%d skipped) written to %s\n", len(data)>>10, len(list), skipped, *out)
}

// library is an entry of the library for the editor: its name, its
// description (of the table of the documentation) and whether it is
// included with a name (its components are named like those of others),
// the elements of its example (of its leading comment) and the other entries
// they need.
type library struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Sample      []string `json:"sample,omitempty"`
	Needs       []string `json:"needs,omitempty"`
}

// sample returns the elements of the example in the leading comment of a
// library entry (the items below "#   elements:", their indentation relative
// to the first) and the other entries of its include.
func sample(name, data string) ([]string, []string) {
	var items, needs []string
	lines := strings.Split(data, "\n")
	for i, l := range lines {
		if !strings.HasPrefix(l, "#") {
			break
		}
		if m := strings.TrimSpace(strings.TrimPrefix(l, "#")); strings.HasPrefix(m, "include:") && needs == nil {
			v := strings.Trim(strings.TrimSpace(strings.TrimPrefix(m, "include:")), "[]")
			for _, e := range strings.Split(regexp.MustCompile(`\{name: (\w+)[^}]*\}`).ReplaceAllString(v, "$1"), ",") {
				if e = strings.TrimSpace(e); e != "" && e != name {
					needs = append(needs, e)
				}
			}
			if needs == nil {
				needs = []string{}
			}
		}
		if strings.TrimRight(l, " ") != "#   elements:" {
			continue
		}
		indent := -1
		for _, x := range lines[i+1:] {
			if !strings.HasPrefix(x, "#     ") {
				break
			}
			t := x[1:]
			if indent < 0 {
				indent = len(t) - len(strings.TrimLeft(t, " "))
			}
			items = append(items, t[indent:])
		}
		break
	}
	return items, needs
}

// libraries returns the libraries of the standard library
// (lib/std/<name>/piclib.yaml).
func libraries() ([]library, error) {
	files, err := filepath.Glob("lib/std/*/piclib.yaml")
	if err != nil {
		return nil, err
	}
	doc, err := os.ReadFile("docsrc/README.md")
	if err != nil {
		return nil, err
	}
	var list []library
	for _, f := range files {
		name := "std/" + filepath.Base(filepath.Dir(f))
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		l := library{Name: name}
		l.Sample, l.Needs = sample(name, string(data))
		row := "| [`" + name + "`](lib/" + name + "/README.md) | "
		if i := strings.Index(string(doc), row); i >= 0 {
			d := string(doc)[i+len(row):]
			l.Description = strings.ReplaceAll(strings.TrimSpace(strings.TrimSuffix(d[:strings.Index(d, "\n")], "|")), "`", "")
			// links: their texts
			l.Description = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`).ReplaceAllString(l.Description, "$1")
		}
		list = append(list, l)
	}
	return list, nil
}

// title returns the leading comment of a description.
func title(src []byte) string {
	var lines []string
	for _, l := range strings.Split(string(src), "\n") {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "#") {
			break
		}
		lines = append(lines, strings.TrimSpace(strings.TrimPrefix(l, "#")))
	}
	return strings.Join(lines, " ")
}

func write(file string, data []byte) {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	os.Exit(1)
}

// systemFonts reports whether a description uses the fonts of the operating
// system (systemFonts: true).
func systemFonts(n *yaml.Node) bool {
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		n = n.Content[0]
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == "systemFonts" {
			return n.Content[i+1].Value == "true"
		}
	}
	return false
}
