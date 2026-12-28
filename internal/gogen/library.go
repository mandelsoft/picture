package gogen

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/lib"
)

// libFS is the library of the repository (yaml2go runs in its root).
var libFS = os.DirFS("lib")

// libraryComponents returns the components of the included library
// entries (not hidden by components of the description).
func libraryComponents(include *yaml.Node, own map[string]bool) map[string]bool {
	res := map[string]bool{}
	if include == nil || include.Kind != yaml.SequenceNode {
		return res
	}
	for _, r := range include.Content {
		if r.Kind != yaml.ScalarNode {
			continue // named includes: the components are qualified
		}
		if strings.ContainsAny(r.Value, `/\`) || filepath.Ext(r.Value) != "" {
			continue
		}
		p, ok := lib.Find(libFS, r.Value, ".yaml")
		if !ok {
			continue
		}
		data, err := fs.ReadFile(libFS, p)
		if err != nil {
			continue
		}
		var n yaml.Node
		if yaml.Unmarshal(data, &n) != nil || len(n.Content) == 0 {
			continue
		}
		if c := mapGet(n.Content[0], "components"); c != nil {
			for i := 0; i+1 < len(c.Content); i += 2 {
				if name := c.Content[i].Value; !own[name] {
					res[name] = true
				}
			}
		}
	}
	return res
}

// libName returns the Go name of a library component or parameter (as
// hack/lib2go).
func libName(s string) string {
	var b strings.Builder
	up := true
	for _, r := range s {
		if r == '_' || r == '-' || r == ' ' {
			up = true
			continue
		}
		if up {
			r = unicode.ToUpper(r)
			up = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

// libInstance writes an instance of a library component with the
// functions of package library: the parameters by their setters.
func (g *gen) libInstance(c, typ, name string, e *yaml.Node) {
	g.usesLib = true
	var params strings.Builder
	if p := mapGet(e, "params"); p != nil && p.Kind == yaml.MappingNode {
		for j := 0; j+1 < len(p.Content); j += 2 {
			fmt.Fprintf(&params, ".%s(%s)", libName(p.Content[j].Value), val(p.Content[j+1]))
		}
	}
	rest := g.setters(e, kindInstance, false, map[string]bool{"params": true, "type": true, "name": true})
	args := names(name, "d")
	if c == "d" {
		g.line("library.%s(%s)%s%s", libName(typ), args, params.String(), rest)
		return
	}
	g.line("%s.Append(library.New%s(%s)%s%s)", c, libName(typ), args, params.String(), rest)
}
