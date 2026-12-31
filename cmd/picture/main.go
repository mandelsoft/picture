// Command picture renders a picture description to an output format (SVG,
// PNG, JPEG, PPTX) or converts it into another description format (YAML, PIC
// like, JSON; with -resolve self-contained). The formats are the frontends and backends registered by the
// imported packages: the option values are checked against their
// registries.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mandelsoft/picture/internal/urlload"
	"github.com/mandelsoft/picture/pkg/backends"
	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/frontends"
	"github.com/mandelsoft/picture/pkg/help"
	"github.com/mandelsoft/picture/pkg/registry"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"

	// the backends
	_ "github.com/mandelsoft/picture/pkg/backends/pptx"
	_ "github.com/mandelsoft/picture/pkg/backends/raster"
	_ "github.com/mandelsoft/picture/pkg/backends/svg"

	// the frontends
	"github.com/mandelsoft/picture/internal/gogen"
	_ "github.com/mandelsoft/picture/pkg/frontends/json"
	_ "github.com/mandelsoft/picture/pkg/frontends/pic"
	_ "github.com/mandelsoft/picture/pkg/frontends/pptx"
	_ "github.com/mandelsoft/picture/pkg/frontends/yaml"
	yamlfe "github.com/mandelsoft/picture/pkg/frontends/yaml"
)

const (
	defaultInput  = "yaml"
	defaultOutput = "svg"
)

// output describes the requested output.
type output struct {
	file    string
	format  string
	scale   float64
	quality int
	// input is the input format (default: by the extension)
	input string
	// settings are the options of the backend (-O name=value)
	settings map[string]string
	// inputSettings are the options of the frontend (-I name=value)
	inputSettings map[string]string
	// resolve resolves the description for a conversion (see
	// frontends.Resolve)
	resolve bool
}

// target is the output format: a backend, or a frontend for a conversion.
type target struct {
	backend  backends.Backend
	frontend frontends.Frontend
	golang   bool // Go code: a component
}

func (t target) format() registry.Format {
	switch {
	case t.backend != nil:
		return t.backend
	case t.golang:
		return goFormat{}
	}
	return t.frontend
}

// goFormat is the output format go: the description as a Go component
// (package composer), to be composed further.
type goFormat struct{}

func (goFormat) Name() string         { return "go" }
func (goFormat) Extensions() []string { return []string{".go"} }

// goOptions are the options of the output format go.
var goOptions = []registry.Option{
	{Name: "package", Usage: "the package of the Go code (default: the name of the directory of the output file)"},
	{Name: "name", Usage: "the name of the component (for a description of components: of the function defining them; default: the name of the output file, else of the input file)"},
	{Name: "outline", Usage: "the element whose outline is the outline of the instances"},
}

// goComponent translates a description into a Go component.
func goComponent(data []byte, in frontends.Frontend, o output, args []string, settings map[string]string) ([]byte, error) {
	for k := range settings {
		if k != "package" && k != "name" && k != "outline" {
			return nil, fmt.Errorf("unknown option %q of the output format go (package, name, outline)", k)
		}
	}
	n, err := frontends.ToYAML(in, data, o.inputSettings)
	if err != nil {
		return nil, err
	}
	src, err := yamlfe.Frontend.FromYAML(n)
	if err != nil {
		return nil, err
	}
	base := func(f string) string { return strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)) }
	co := gogen.ComponentOptions{Package: settings["package"], Name: settings["name"], Outline: settings["outline"]}
	if len(args) == 1 {
		co.Source = filepath.Base(args[0])
	}
	if co.Name == "" {
		switch {
		case o.file != "" && o.file != "-":
			co.Name = base(o.file)
		case len(args) == 1:
			co.Name = base(args[0])
		default:
			return nil, fmt.Errorf("the name of the component is required (-O name=...)")
		}
	}
	if co.Package == "" {
		dir := "."
		if o.file != "" && o.file != "-" {
			dir = filepath.Dir(o.file)
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		co.Package = strings.ReplaceAll(filepath.Base(abs), "-", "_")
	}
	return gogen.Component(src, co)
}

func main() {
	var o output
	outputs := strings.Join(append(append(backends.Names(), frontends.Names()...), "go"), "|")
	inputs := strings.Join(frontends.Names(), "|")
	flag.StringVar(&o.file, "o", "", "output file ('-' for stdout; default: input file with the extension of the format, stdout for stdin)")
	flag.StringVar(&o.format, "format", "", fmt.Sprintf("output format: a backend %s, or a description format %s to convert the description (default: by the extension of the output file, else %s)",
		strings.Join(backends.Names(), ", "), strings.Join(frontends.Names(), ", "), defaultOutput))
	flag.Float64Var(&o.scale, "scale", 1, "scale factor of raster images (pixels per unit)")
	flag.IntVar(&o.quality, "quality", 90, "JPEG quality (1-100)")
	o.settings, o.inputSettings = map[string]string{}, map[string]string{}
	flag.Func("O", "option of the backend: name=value, or name for a flag (repeatable, see the options below)", settingFlag(o.settings))
	flag.Func("I", "option of the frontend: name=value, or name for a flag (repeatable, see the options below)", settingFlag(o.inputSettings))
	flag.StringVar(&o.input, "input", "", fmt.Sprintf("input format %s (default: by the extension of the input file, else %s)", strings.Join(frontends.Names(), ", "), defaultInput))
	patterns := flag.Bool("patterns", false, "list the predefined fill patterns")
	flag.BoolVar(&o.resolve, "resolve", false, "convert into a self-contained description: includes merged, images and font files as data URIs (for example for the browser: -resolve -format json)")
	fontCheck := flag.Bool("fontcheck", false, "embed a script that reports texts whose rendered size differs from the computed size")
	functions := flag.Bool("functions", false, "list the functions of expressions (markdown tables)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: %s [-o output] [-format %s] [-scale f] [-quality q] [-input %s] [-I name=value]... [-O name=value]... [-fontcheck] [-resolve] [input]\n", filepath.Base(os.Args[0]), outputs, inputs)
		fmt.Fprintf(os.Stderr, "       %s --help topic\n\n", filepath.Base(os.Args[0]))
		fmt.Fprintf(os.Stderr, "Renders a picture description to an output format or converts it into another description format. Without input file stdin is read.\n")
		fmt.Fprintf(os.Stderr, "PNG and JPEG need a Chrome, Chromium or Edge browser (or the environment variable CHROME).\n\n")
		flag.PrintDefaults()
		printOptions()
		fmt.Fprintf(os.Stderr, "\n%s\n", help.Topics)
	}
	spec.URLLoader = urlload.Load
	// the standard library of the project, if no copy is given
	if os.Getenv(spec.StandardLibraryEnv) == "" && len(spec.LibraryDirs) == 0 {
		spec.LibraryURL = spec.StandardLibraryURL
	}
	if topic, ok := helpTopic(os.Args[1:]); ok {
		text, err := help.Text(topic)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err)
			os.Exit(1)
		}
		fmt.Print(text)
		return
	}
	flag.Parse()
	if *patterns {
		fmt.Println(strings.Join(renderer.PatternNames(), "\n"))
		return
	}
	if *functions {
		printFunctions()
		return
	}
	opts := backends.Options{Options: renderer.Options{FontCheck: *fontCheck}, Scale: o.scale, Quality: o.quality, Settings: o.settings}
	if err := run(flag.Args(), o, opts); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run(args []string, o output, opts backends.Options) error {
	if len(args) > 1 {
		return fmt.Errorf("at most one input file expected")
	}
	in, err := inputFormat(o, args)
	if err != nil {
		return err
	}
	out, err := outputFormat(o)
	if err != nil {
		return err
	}
	var data []byte
	if len(args) == 0 {
		data, err = io.ReadAll(os.Stdin)
		if o.file == "" {
			o.file = "-"
		}
	} else {
		data, err = os.ReadFile(args[0])
		opts.BaseDir = filepath.Dir(args[0])
		if o.file == "" {
			o.file = strings.TrimSuffix(args[0], filepath.Ext(args[0])) + registry.Ext(out.format())
			if o.file == args[0] {
				return fmt.Errorf("the output file would be the input file: use -o")
			}
		}
	}
	if err != nil {
		return err
	}
	if o.resolve && out.frontend == nil {
		return fmt.Errorf("-resolve is only possible for the conversion into a description format (%s)", strings.Join(frontends.Names(), ", "))
	}
	if out.golang {
		result, err := goComponent(data, in, o, args, opts.Settings)
		if err != nil {
			if len(args) == 1 {
				spec.SetFile(err, args[0])
			}
			return err
		}
		if o.file == "-" {
			_, err = os.Stdout.Write(result)
			return err
		}
		return os.WriteFile(o.file, result, 0o644)
	}
	if out.frontend != nil && len(opts.Settings) > 0 {
		return fmt.Errorf("backend options (-O) are not used for the conversion to %s", out.frontend.Name())
	}
	var result []byte
	if out.frontend != nil {
		if o.resolve {
			result, err = frontends.ResolveWith(data, in, o.inputSettings, opts.BaseDir, out.frontend)
		} else {
			result, err = frontends.ConvertWith(data, in, o.inputSettings, out.frontend)
		}
	} else {
		var doc *spec.Document
		if doc, err = frontends.ParseIn(in, data, o.inputSettings, opts.BaseDir); err == nil {
			result, err = out.backend.Render(doc, opts)
		}
	}
	if err != nil {
		if len(args) == 1 {
			spec.SetFile(err, args[0])
		}
		return err
	}
	if o.file == "-" {
		_, err = os.Stdout.Write(result)
		return err
	}
	return os.WriteFile(o.file, result, 0o644)
}

// settingFlag returns a flag collecting option values (name=value, name
// for true).
func settingFlag(settings map[string]string) func(string) error {
	return func(s string) error {
		n, v, ok := strings.Cut(s, "=")
		if !ok {
			v = "true"
		}
		if n == "" {
			return fmt.Errorf("option name expected")
		}
		settings[n] = v
		return nil
	}
}

// printOptions lists the options of the frontends and backends.
func printOptions() {
	for _, n := range frontends.Names() {
		f, _ := frontends.Lookup(n)
		printOptionList("frontend", n, "-I", frontends.OptionsOf(f))
	}
	for _, n := range backends.Names() {
		b, _ := backends.Lookup(n)
		printOptionList("backend", n, "-O", backends.OptionsOf(b))
	}
	printOptionList("output format", "go", "-O", goOptions)
}

func printOptionList(kind, name, flag string, opts []registry.Option) {
	if len(opts) == 0 {
		return
	}
	fmt.Fprintf(os.Stderr, "\nOptions of %s %s (%s name=value):\n", kind, name, flag)
	for _, o := range opts {
		arg := "=value"
		if o.Bool {
			arg = ""
		}
		fmt.Fprintf(os.Stderr, "  %s%s\n    \t%s\n", o.Name, arg, o.Usage)
	}
}

// inputFormat determines the frontend: the -input option, else the
// extension of the input file, else yaml.
func inputFormat(o output, args []string) (frontends.Frontend, error) {
	if o.input != "" {
		return frontends.Frontends.Check(o.input)
	}
	if len(args) == 1 {
		if f, ok := frontends.ForFile(args[0]); ok {
			return f, nil
		}
	}
	return frontends.Frontends.Check(defaultInput)
}

// lookupTarget returns the backend or frontend of a name or extension.
func lookupTarget(name string) (target, bool) {
	if name == "go" {
		return target{golang: true}, true
	}
	if b, ok := backends.Lookup(name); ok {
		return target{backend: b}, true
	}
	if f, ok := frontends.Lookup(name); ok {
		return target{frontend: f}, true
	}
	return target{}, false
}

// targetOf returns the backend or frontend of a file by its extension.
func targetOf(file string) (target, bool) {
	if file == "" || file == "-" || filepath.Ext(file) == "" {
		return target{}, false
	}
	return lookupTarget(filepath.Ext(file)[1:])
}

// outputFormat determines the output format: the -format option, else the
// extension of the output file, else svg.
func outputFormat(o output) (target, error) {
	if o.format != "" {
		t, ok := lookupTarget(o.format)
		if !ok {
			return t, fmt.Errorf("unknown output format %q (backends %s, description formats %s)", o.format,
				strings.Join(backends.Names(), ", "), strings.Join(frontends.Names(), ", "))
		}
		if f, ok := targetOf(o.file); ok && f.format().Name() != t.format().Name() {
			return t, fmt.Errorf("output file %q does not match format %s", o.file, t.format().Name())
		}
		return t, nil
	}
	if t, ok := targetOf(o.file); ok {
		return t, nil
	}
	t, ok := lookupTarget(defaultOutput)
	if !ok {
		return t, fmt.Errorf("no backend %s", defaultOutput)
	}
	return t, nil
}

func printFunctions() {
	fmt.Println("Functions of `${...}` expressions (✓: also in point expressions):")
	fmt.Println()
	fmt.Println("| function | description | points |")
	fmt.Println("|----------|-------------|:------:|")
	for _, n := range expr.Builtins() {
		mark := ""
		if expr.IsNumeric(n) {
			mark = "✓"
		}
		fmt.Printf("| `%s` | %s | %s |\n", n, expr.Doc(n), mark)
	}
	fmt.Println()
	fmt.Println("Functions of point expressions:")
	fmt.Println()
	fmt.Println("| function | description |")
	fmt.Println("|----------|-------------|")
	for _, f := range renderer.PointFunctions() {
		fmt.Printf("| `%s` | %s |\n", f[0], f[1])
	}
}

// helpTopic returns the topic of a help request: -help, --help or -h with
// a topic (--help topic, --help=topic). Without topic flag.Parse shows the
// usage.
func helpTopic(args []string) (string, bool) {
	for i, a := range args {
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name, value, eq := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if name != "help" && name != "h" {
			continue
		}
		if eq {
			return value, true
		}
		if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
			return args[i+1], true
		}
	}
	return "", false
}
