//go:build js && wasm

// Command picture-wasm is picture for the browser (WebAssembly): it renders
// descriptions (JSON, YAML or PIC like) to SVG or PPTX in JavaScript. It is
// loaded by web/picture.js (see web/README.md):
//
//	GOOS=js GOARCH=wasm go build -o web/dist/picture.wasm ./cmd/picture-wasm
//
// On start it passes its API to the JavaScript function __pictureReady
// (set by picture.js): an object with
//
//	render(description: string, options?: object): {result, error}
//	convert(description: string, options?: object): {result, error}
//	formats(): {inputs: string[], outputs: string[]}
//	help(): string (the help index as JSON, see package help)
//
// options are input (json, yaml, pic), format (svg, pptx), fontCheck,
// base (the URL of the description: relative includes are
// URLs relative to it), library (the URL of the copy of the library
// directory, default lib/ relative to base: library entries are loaded
// from it like includes by URL), includes (the loaded included descriptions by URL;
// missing ones are reported by the field missing of the result, the used
// ones by the field loaded),
// sourcePositions (data-src="line:column", data-stack and more at the elements of
// the SVG, see renderer.Options.SourcePositions) and
// settings (the backend options). The result is a string for SVG, a
// Uint8Array for other formats. convert takes the options input and
// output (description formats, default json and yaml).
package main

import (
	"fmt"
	"syscall/js"

	"github.com/mandelsoft/picture/internal/web"
)

func main() {
	api := js.Global().Get("Object").New()
	api.Set("render", js.FuncOf(render))
	api.Set("convert", js.FuncOf(convert))
	api.Set("help", js.FuncOf(func(js.Value, []js.Value) any { return string(web.Help()) }))
	api.Set("formats", js.FuncOf(func(js.Value, []js.Value) any {
		in, out := web.Formats()
		return map[string]any{"inputs": strings(in), "outputs": strings(out)}
	}))
	ready := js.Global().Get("__pictureReady")
	if ready.Type() == js.TypeFunction {
		ready.Invoke(api)
	} else {
		js.Global().Set("pictureWasm", api)
	}
	select {}
}

func strings(list []string) []any {
	res := make([]any, len(list))
	for i, s := range list {
		res[i] = s
	}
	return res
}

func render(_ js.Value, args []js.Value) (res any) {
	defer func() {
		if r := recover(); r != nil {
			res = map[string]any{"error": fmt.Sprint("internal error: ", r)}
		}
	}()
	if len(args) == 0 || args[0].Type() != js.TypeString {
		return map[string]any{"error": "description (string) expected"}
	}
	var o web.Options
	if len(args) > 1 && args[1].Type() == js.TypeObject {
		opts := args[1]
		str := func(k string) string {
			if v := opts.Get(k); v.Type() == js.TypeString {
				return v.String()
			}
			return ""
		}
		o.Input, o.Format = str("input"), str("format")
		o.FontCheck = opts.Get("fontCheck").Truthy()
		o.SourcePositions = opts.Get("sourcePositions").Truthy()
		o.Base = str("base")
		o.Library = str("library")
		if inc := opts.Get("includes"); inc.Type() == js.TypeObject {
			keys := js.Global().Get("Object").Call("keys", inc)
			o.Includes = map[string]string{}
			for i := 0; i < keys.Length(); i++ {
				k := keys.Index(i).String()
				o.Includes[k] = inc.Get(k).String()
			}
		}
		if a := opts.Get("absent"); a.Type() == js.TypeObject {
			for i := 0; i < a.Length(); i++ {
				o.Absent = append(o.Absent, a.Index(i).String())
			}
		}
		if s := opts.Get("settings"); s.Type() == js.TypeObject {
			keys := js.Global().Get("Object").Call("keys", s)
			o.Settings = map[string]string{}
			for i := 0; i < keys.Length(); i++ {
				k := keys.Index(i).String()
				o.Settings[k] = s.Get(k).String()
			}
		}
	}
	var loaded []string
	o.Loaded = &loaded
	data, err := web.Render([]byte(args[0].String()), o)
	if m, ok := err.(*web.MissingError); ok {
		return map[string]any{"error": err.Error(), "missing": strings(m.URLs), "loaded": strings(loaded)}
	}
	if err != nil {
		return map[string]any{"error": err.Error(), "loaded": strings(loaded)}
	}
	if o.Format == "" || o.Format == "svg" {
		return map[string]any{"result": string(data), "loaded": strings(loaded)}
	}
	arr := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(arr, data)
	return map[string]any{"result": arr, "loaded": strings(loaded)}
}

func convert(_ js.Value, args []js.Value) (res any) {
	defer func() {
		if r := recover(); r != nil {
			res = map[string]any{"error": fmt.Sprint("internal error: ", r)}
		}
	}()
	if len(args) == 0 || args[0].Type() != js.TypeString {
		return map[string]any{"error": "description (string) expected"}
	}
	var in, out string
	if len(args) > 1 && args[1].Type() == js.TypeObject {
		if v := args[1].Get("input"); v.Type() == js.TypeString {
			in = v.String()
		}
		if v := args[1].Get("output"); v.Type() == js.TypeString {
			out = v.String()
		}
	}
	data, err := web.Convert([]byte(args[0].String()), in, out)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"result": string(data)}
}
