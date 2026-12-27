// Command serve serves a directory by HTTP, by default the web pages
// (gen/web, built by make web) at http://localhost:8080/: browsers load the
// library and included descriptions only from served pages, not from
// file:// URLs.
//
//	go run ./hack/serve [-addr localhost:8080] [dir]
//	go run ./hack/serve -edit diagram.yaml [-addr localhost:8080] [dir]
//
// With -edit it is a local editor: the editor page is opened in the browser
// with the description file given (or with the files of the directory
// given), it saves into the file (Save, Ctrl+S) and opens the other
// description files of its directory and below (Open). The files of that
// directory are served at /files/ for the relative includes and images of
// the descriptions, the library at /lib/ of the pages. The file access
// needs the token of the URL opened (only this browser page writes files).
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	edit := flag.String("edit", "", "a description file (or a directory) to edit: opens the editor with it, it saves into the file")
	open := flag.Bool("open", true, "with -edit: open the editor in the browser")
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
	mux := http.NewServeMux()
	mux.Handle("/", noCache(files))
	if *edit == "" {
		fmt.Printf("serving %s at http://%s/ (editor: http://%s/editor.html)\n", dir, *addr, *addr)
		log.Fatal(http.ListenAndServe(*addr, mux))
	}

	ws, err := newWorkspace(*edit)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
	ws.routes(mux)
	url := fmt.Sprintf("http://%s/editor.html?token=%s", *addr, ws.token)
	fmt.Printf("editing %s (files of %s) at %s\n", ws.displayName(), ws.root, url)
	if *open {
		openBrowser(url)
	}
	log.Fatal(http.ListenAndServe(*addr, mux))
}

// noCache serves always the current files (the pages are rebuilt while
// serving).
func noCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		h.ServeHTTP(w, r)
	})
}

// workspace is the directory of the edited files.
type workspace struct {
	root  string // absolute
	file  string // the file to open first (slash separated, relative to root), or ""
	token string
}

// descriptionExt are the extensions of the description files offered.
var descriptionExt = map[string]bool{".yaml": true, ".yml": true, ".pic": true, ".json": true}

func newWorkspace(p string) (*workspace, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return nil, err
	}
	ws := &workspace{root: abs}
	st, err := os.Stat(abs)
	switch {
	case err == nil && st.IsDir():
	case err == nil || errors.Is(err, fs.ErrNotExist):
		// a file, also a new one
		if !descriptionExt[strings.ToLower(filepath.Ext(abs))] {
			return nil, fmt.Errorf("%s: a description file (.yaml, .yml, .pic, .json) expected", p)
		}
		if d, err := os.Stat(filepath.Dir(abs)); err != nil || !d.IsDir() {
			return nil, fmt.Errorf("%s: the directory does not exist", p)
		}
		ws.root, ws.file = filepath.Dir(abs), filepath.Base(abs)
	default:
		return nil, err
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	ws.token = hex.EncodeToString(b)
	return ws, nil
}

func (ws *workspace) displayName() string {
	if ws.file == "" {
		return ws.root
	}
	return filepath.Join(ws.root, filepath.FromSlash(ws.file))
}

// resolve returns the file of a relative slash separated path in the
// workspace, an error for paths outside of it.
func (ws *workspace) resolve(rel string) (string, error) {
	if rel == "" || strings.Contains(rel, "\\") || path.IsAbs(rel) {
		return "", fmt.Errorf("invalid path %q", rel)
	}
	clean := path.Clean(rel)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("path %q is outside of the directory", rel)
	}
	f := filepath.Join(ws.root, filepath.FromSlash(clean))
	if r, err := filepath.Rel(ws.root, f); err != nil || strings.HasPrefix(r, "..") {
		return "", fmt.Errorf("path %q is outside of the directory", rel)
	}
	return f, nil
}

func (ws *workspace) routes(mux *http.ServeMux) {
	// the files of the workspace: relative includes and images
	files := noCache(http.StripPrefix("/files/", http.FileServer(http.Dir(ws.root))))
	mux.HandleFunc("/files/", func(w http.ResponseWriter, r *http.Request) {
		// not for other sites (the browser tells where a request comes from)
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		files.ServeHTTP(w, r)
	})
	mux.HandleFunc("/api/", ws.api)
}

func (ws *workspace) api(w http.ResponseWriter, r *http.Request) {
	// only the page opened with the token (other pages of the browser
	// cannot read or write the files)
	if r.Header.Get("X-Picture-Token") != ws.token {
		http.Error(w, "invalid token", http.StatusForbidden)
		return
	}
	switch strings.TrimPrefix(r.URL.Path, "/api/") {
	case "info":
		writeJSON(w, map[string]any{"root": ws.root, "file": ws.file, "separator": string(filepath.Separator)})
	case "files":
		list, err := ws.list()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, list)
	case "file":
		ws.fileAPI(w, r)
	default:
		http.NotFound(w, r)
	}
}

// list returns the description files of the workspace (without hidden
// directories and generated ones).
func (ws *workspace) list() ([]string, error) {
	var res []string
	err := filepath.WalkDir(ws.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			n := d.Name()
			if p != ws.root && (strings.HasPrefix(n, ".") || n == "node_modules" || n == "gen") {
				return filepath.SkipDir
			}
			return nil
		}
		if descriptionExt[strings.ToLower(filepath.Ext(p))] {
			if r, err := filepath.Rel(ws.root, p); err == nil {
				res = append(res, filepath.ToSlash(r))
			}
		}
		if len(res) >= 5000 {
			return fs.SkipAll
		}
		return nil
	})
	sort.Strings(res)
	return res, err
}

// fileAPI reads (GET), writes (PUT) or stats (GET with stat) a file.
func (ws *workspace) fileAPI(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("path")
	f, err := ws.resolve(rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		st, err := os.Stat(f)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				writeJSON(w, map[string]any{"path": rel, "exists": false})
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		res := map[string]any{"path": rel, "exists": true, "mtime": st.ModTime().UnixMilli()}
		if r.URL.Query().Get("stat") == "" {
			b, err := os.ReadFile(f)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			res["text"] = string(b)
		}
		writeJSON(w, res)
	case http.MethodPut:
		if !descriptionExt[strings.ToLower(filepath.Ext(f))] {
			http.Error(w, "only description files (.yaml, .yml, .pic, .json) are written", http.StatusBadRequest)
			return
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(f, b, 0o644); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		st, err := os.Stat(f)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		log.Printf("saved %s", f)
		writeJSON(w, map[string]any{"path": rel, "exists": true, "mtime": st.ModTime().UnixMilli()})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	_ = json.NewEncoder(w).Encode(v)
}

// openBrowser opens a URL in the default browser.
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("cannot open the browser: %s", err)
	}
}
