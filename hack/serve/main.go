// Command serve serves a directory by HTTP, by default the web pages
// (gen/web, built by make web) at http://localhost:8080/: browsers load the
// library and included descriptions only from served pages, not from
// file:// URLs.
//
//	go run ./hack/serve [-addr localhost:8080] [dir]
package main

import (
	"flag"
	"fmt"
	"log"
	"mime"
	"net/http"
	"os"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	flag.Parse()
	dir := "gen/web"
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: %s is no directory (run make web first)\n", dir)
		os.Exit(1)
	}
	// the type of picture.wasm for WebAssembly.instantiateStreaming
	_ = mime.AddExtensionType(".wasm", "application/wasm")
	files := http.FileServer(http.Dir(dir))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// always the current files (the pages are rebuilt while serving)
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
	fmt.Printf("serving %s at http://%s/ (editor: http://%s/editor.html)\n", dir, *addr, *addr)
	log.Fatal(http.ListenAndServe(*addr, handler))
}
