// Package urlload loads included descriptions and images given by URLs
// (spec.URLLoader): for the command line tool and the generators.
package urlload

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mandelsoft/picture/pkg/spec"
)

// cache keeps the loaded URLs: an image used repeatedly is loaded once.
var (
	cache = map[string][]byte{}
	lock  sync.Mutex
)

// Load loads an included description or an image given by a URL: a
// file:// URL or by HTTP.
func Load(u string) ([]byte, error) {
	lock.Lock()
	defer lock.Unlock()
	if b, ok := cache[u]; ok {
		return b, nil
	}
	b, err := fetch(u)
	if err == nil {
		cache[u] = b
	}
	return b, err
}

func fetch(u string) ([]byte, error) {
	if p, ok := strings.CutPrefix(u, "file://"); ok {
		if pu, err := url.PathUnescape(p); err == nil {
			p = pu
		}
		// file:///C:/dir on Windows
		if len(p) > 2 && p[0] == '/' && p[2] == ':' {
			p = p[1:]
		}
		return os.ReadFile(filepath.FromSlash(p))
	}
	client := http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		// the next possible file is tried (the index of a library, its description)
		return nil, fmt.Errorf("%s: %s: %w", u, resp.Status, spec.ErrNotFound)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", u, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// Placeholder is a loader for tests without network: file:// URLs are
// read, images given by http(s) URLs are a gray SVG of 4:3.
func Placeholder(u string) ([]byte, error) {
	if strings.HasPrefix(u, "file://") {
		return fetch(u)
	}
	if strings.HasSuffix(strings.SplitN(u, "?", 2)[0], ".svg") {
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 480"><rect width="640" height="480" fill="#ccc"/></svg>`), nil
	}
	return nil, fmt.Errorf("%s: no network in tests", u)
}
